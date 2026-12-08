package watermill_test

// SCRATCH FILE (zz_wedge_scratch_test.go) — probes the publish-vs-Close drain
// of CommandBus/EventBus. NOT part of the suite; delete after the session.

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	gochannel "github.com/ThreeDotsLabs/watermill/pubsub/gochannel"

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

var (
	zzDumpCount  atomic.Int32
	zzPubCount   atomic.Int64
	zzProbeAtPub int64
)

// zzWatchdogFor returns the per-iteration watchdog (env ZZ_WATCHDOG_MS overrides).
func zzWatchdogFor() time.Duration {
	if v := os.Getenv("ZZ_WATCHDOG_MS"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil && ms > 0 {
			return time.Duration(ms) * time.Millisecond
		}
	}

	return 5 * time.Second
}

// zzRun drives ONE publish-vs-close iteration of `run` under a watchdog,
// classifying a slow iteration as STARVATION (finishes late) or DEADLOCK.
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
	wd := zzWatchdogFor()

	select {
	case <-done:
	case <-time.After(wd):
		at := time.Since(start)
		if zzDumpCount.Add(1) <= 3 {
			zzDump(fmt.Sprintf("iter %d slow>%s", i, at.Round(time.Millisecond)))
		}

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

// zzChainProbe measures how long goroutines that sit in the local run queue
// BEHIND a single publisher<->loop ping-pong chain (runnext hand-off) starve
// under GOMAXPROCS=1. probes goroutines are created before the publisher, so
// they are queued ahead of it; the test goroutine then sleeps `hold` and
// stops the publisher. If sysmon preemption broke the chain the probes would
// run after ~10ms; if the chain is unbreakable they run only when the sleep
// timer wakes the test goroutine (≈ hold).
func zzChainProbe(t *testing.T, hold time.Duration, useBus bool) (maxProbe time.Duration) {
	t.Helper()

	start := time.Now()
	zzPubCount.Store(0)
	zzProbeAtPub = 0

	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			d := time.Since(start)
			n := zzPubCount.Load()

			mu.Lock()
			if d > maxProbe {
				maxProbe = d
			}

			if n > zzProbeAtPub {
				zzProbeAtPub = n
			}
			mu.Unlock()
		})
	}

	stop := make(chan struct{})
	pdone := make(chan struct{})

	if useBus {
		bus := cqrswatermill.NewCommandBus()
		_ = bus.Subscribe("probe.cmd", func(_ context.Context, _ command.Command) error { return nil })

		go func() {
			defer close(pdone)

			for {
				select {
				case <-stop:
					return
				default:
				}

				cmd, _ := command.New("probe.cmd", id.NewStreamID())
				zzPubCount.Add(1)

				_ = bus.Publish(context.Background(), cmd)
			}
		}()

		time.Sleep(hold)
		close(stop)
		<-pdone

		wg.Wait()

		_ = bus.Close()

		return maxProbe
	}

	gc := gochannel.NewGoChannel(gochannel.Config{BlockPublishUntilSubscriberAck: true}, watermill.NopLogger{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	msgs, err := gc.Subscribe(ctx, "probe")
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	go func() {
		for msg := range msgs {
			msg.Ack()
		}
	}()

	go func() {
		defer close(pdone)

		for {
			select {
			case <-stop:
				return
			default:
			}

			zzPubCount.Add(1)

			_ = gc.Publish("probe", message.NewMessage("p", nil))
		}
	}()

	time.Sleep(hold)
	close(stop)
	<-pdone

	wg.Wait()

	_ = gc.Close()

	return maxProbe
}

func TestZZScratchChainProbe(t *testing.T) {
	t.Parallel()

	const iters = 40

	t.Logf("GOMAXPROCS=%d", runtime.GOMAXPROCS(0))

	for _, useBus := range []bool{false, true} {
		var worst time.Duration

		var over20ms, overHalf int

		for range iters {
			d := zzChainProbe(t, 300*time.Millisecond, useBus)
			if d > worst {
				worst = d
			}

			if d > 20*time.Millisecond {
				over20ms++
			}

			if d > 150*time.Millisecond {
				overHalf++
			}
		}

		t.Logf("useBus=%v: worst probe starvation=%s iters>20ms=%d/%d iters>150ms(=unbroken chain)=%d/%d maxPublishesBeforeLastProbeRan=%d",
			useBus, worst, over20ms, iters, overHalf, iters, zzProbeAtPub)
	}
}

// TestZZScratchPingPong: the pure "ping-pong pair" the runtime's runqput
// comment talks about. Two goroutines hand off through one unbuffered channel
// (each readies exactly one successor before parking); a third goroutine is
// queued AHEAD of them in the local run queue. With GOMAXPROCS=1 sysmon is
// supposed to preempt the pair after ~10ms; the third goroutine's first-run
// delay shows whether that happens.
func TestZZScratchPingPong(t *testing.T) {
	t.Parallel()

	t.Logf("GOMAXPROCS=%d", runtime.GOMAXPROCS(0))

	var worst time.Duration

	for range 10 {
		start := time.Now()

		var thirdNs atomic.Int64

		var once sync.Once

		go func() {
			ns := int64(time.Since(start))

			once.Do(func() { thirdNs.Store(ns) })
		}()

		a, b := make(chan struct{}), make(chan struct{})
		stop := make(chan struct{})

		var wg sync.WaitGroup

		wg.Add(2)

		go func() {
			defer wg.Done()

			for {
				select {
				case <-stop:
					return
				default:
				}

				a <- struct{}{}

				<-b
			}
		}()

		go func() {
			defer wg.Done()

			for range a {
				select {
				case <-stop:
					return
				default:
				}

				b <- struct{}{}
			}
		}()

		time.Sleep(100 * time.Millisecond)
		close(stop)
		wg.Wait()

		if d := time.Duration(thirdNs.Load()); d > worst {
			worst = d
		}
	}

	t.Logf("ping-pong: third goroutine worst first-run delay = %s (≈10ms ⇒ sysmon preemption works; ≈100ms ⇒ pair starves it until the timer)", worst)
}
