package watermill_test

// SCRATCH FILE (zz_wedge_scratch_test.go) — probes the publish-vs-Close drain
// of CommandBus/EventBus. NOT part of the suite; delete after the session.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	cqrswatermill "github.com/larsartmann/go-cqrs-lite/watermill/v4"
)

type zzPhase struct {
	mu    sync.Mutex
	where string
}

func (p *zzPhase) set(s string) {
	p.mu.Lock()
	p.where = s
	p.mu.Unlock()
}

func (p *zzPhase) get() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.where
}

func zzDump(tag string) {
	buf := make([]byte, 1<<20)

	n := runtime.Stack(buf, true)
	fmt.Fprintf(os.Stderr, "==== %s goroutine dump (%d bytes) ====\n%s\n==== end dump ====\n", tag, n, buf[:n])
}

func zzPublishCmd(bus *cqrswatermill.CommandBus, stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		default:
		}

		cmd, err := command.New("race.cmd", id.NewStreamID())
		if err != nil {
			return
		}

		if pubErr := bus.Publish(context.Background(), cmd); pubErr != nil {
			return
		}
	}
}

func zzPublishEvt(bus *cqrswatermill.EventBus, evt event.Event, stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			return
		default:
		}

		if pubErr := bus.Publish(context.Background(), evt); pubErr != nil {
			return
		}
	}
}

// zzRun drives ONE publish-vs-close iteration of `run` under a watchdog,
// classifying a >5s iteration as STARVATION (finishes late) or DEADLOCK.
// Returns (total duration, duration of the Close call, classification).
func zzRun(t *testing.T, i int, run func() (string, time.Duration)) (time.Duration, time.Duration, string) {
	t.Helper()

	done := make(chan struct{})
	var phase string
	var closeTook time.Duration

	go func() {
		defer close(done)

		phase, closeTook = run()
	}()

	start := time.Now()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		at := time.Since(start)
		zzDump(fmt.Sprintf("iter %d slow>%s", i, at.Round(time.Millisecond)))

		select {
		case <-done:
			late := time.Since(start)
			t.Logf("iter %d: STARVATION — finished late at %s (close took %s, phase %q)", i, late, closeTook, phase)

			return late, closeTook, "STARVATION"
		case <-time.After(45 * time.Second):
			zzDump(fmt.Sprintf("iter %d DEADLOCK still stuck 45s later", i))
			t.Logf("iter %d: DEADLOCK — still unfinished 45s after the 5s watchdog (phase %q)", i, phase)

			return time.Since(start), closeTook, "DEADLOCK"
		}
	}

	total := time.Since(start)

	return total, closeTook, ""
}

func zzStats(name string, xs []time.Duration) {
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })

	var sum time.Duration
	for _, d := range xs {
		sum += d
	}

	fmt.Fprintf(os.Stderr, "ZZSTATS %s n=%d sum=%s max=%s p50=%s p99=%s p999=%s\n",
		name, len(xs), sum.Round(time.Millisecond), xs[len(xs)-1],
		xs[len(xs)/2], xs[len(xs)*99/100], xs[(len(xs)*999)/1000])
}

func TestZZScratchCommandRacingCloseTiming(t *testing.T) {
	t.Parallel()

	const iters = 300

	totals := make([]time.Duration, 0, iters)
	closes := make([]time.Duration, 0, iters)
	classes := map[string]int{}

	for i := range iters {
		total, closeTook, class := zzRun(t, i, func() (string, time.Duration) {
			bus := cqrswatermill.NewCommandBus()

			err := bus.Subscribe("race.cmd", func(_ context.Context, _ command.Command) error {
				return nil
			})
			if err != nil {
				t.Errorf("iter %d subscribe: %v", i, err)

				return "subscribe-failed", 0
			}

			var wg sync.WaitGroup
			stop := make(chan struct{})

			for range 6 {
				wg.Go(func() { zzPublishCmd(bus, stop) })
			}

			time.Sleep(200 * time.Microsecond)

			t0 := time.Now()
			closeErr := bus.Close()
			took := time.Since(t0)

			close(stop)
			wg.Wait()

			if closeErr != nil {
				t.Errorf("iter %d close: %v", i, closeErr)
			}

			return "done", took
		})
		if class != "" {
			classes[class]++
		}

		totals = append(totals, total)
		closes = append(closes, closeTook)
	}

	zzStats("command-total", totals)
	zzStats("command-close", closes)
	t.Logf("classes=%v GOMAXPROCS=%d", classes, runtime.GOMAXPROCS(0))
}

func TestZZScratchEventRacingCloseTiming(t *testing.T) {
	t.Parallel()

	const iters = 300

	totals := make([]time.Duration, 0, iters)
	closes := make([]time.Duration, 0, iters)
	classes := map[string]int{}

	for i := range iters {
		evt, err := event.NewEvent("race.evt", id.NewStreamID(), "Race", event.Version(1), []byte(`{"n":1}`))
		if err != nil {
			t.Fatalf("iter %d NewEvent: %v", i, err)
		}

		total, closeTook, class := zzRun(t, i, func() (string, time.Duration) {
			bus := cqrswatermill.NewEventBus()

			err := bus.Subscribe("race.evt", func(_ context.Context, _ event.Event) error {
				return nil
			})
			if err != nil {
				t.Errorf("iter %d subscribe: %v", i, err)

				return "subscribe-failed", 0
			}

			var wg sync.WaitGroup
			stop := make(chan struct{})

			for range 6 {
				wg.Go(func() { zzPublishEvt(bus, evt, stop) })
			}

			time.Sleep(200 * time.Microsecond)

			t0 := time.Now()
			closeErr := bus.Close()
			took := time.Since(t0)

			close(stop)
			wg.Wait()

			if closeErr != nil {
				t.Errorf("iter %d close: %v", i, closeErr)
			}

			return "done", took
		})
		if class != "" {
			classes[class]++
		}

		totals = append(totals, total)
		closes = append(closes, closeTook)
	}

	zzStats("event-total", totals)
	zzStats("event-close", closes)
	t.Logf("classes=%v GOMAXPROCS=%d", classes, runtime.GOMAXPROCS(0))
}

var _ = errors.Is // keep errors imported for parity with the real test shape
