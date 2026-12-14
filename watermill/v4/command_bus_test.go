package watermill_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	cqrswatermill "github.com/larsartmann/go-cqrs-lite/watermill/v4"
)

func TestCommandBusPublishSubscribe(t *testing.T) {
	t.Parallel()

	bus := cqrswatermill.NewCommandBus()
	defer bus.Close()

	var received atomic.Int32

	err := bus.Subscribe("user.create", func(_ context.Context, _ command.Command) error {
		received.Add(1)

		return nil
	})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	streamID := id.NewStreamID()
	cmd, err := command.New("user.create", streamID)
	if err != nil {
		t.Fatalf("create command: %v", err)
	}

	err = bus.Publish(context.Background(), cmd)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}

	waitFor(t, func() bool { return received.Load() > 0 }, 2*time.Second)
	if received.Load() != 1 {
		t.Fatalf("expected 1 command received, got %d", received.Load())
	}
}

func TestCommandBusSubscribeAll(t *testing.T) {
	t.Parallel()

	bus := cqrswatermill.NewCommandBus()
	defer bus.Close()

	var received atomic.Int32

	err := bus.SubscribeAll(func(_ context.Context, _ command.Command) error {
		received.Add(1)

		return nil
	})
	if err != nil {
		t.Fatalf("subscribeAll: %v", err)
	}

	streamID := id.NewStreamID()
	for _, ct := range []command.Type{"a.b", "c.d"} {
		cmd, _ := command.New(ct, streamID)
		_ = bus.Publish(context.Background(), cmd)
	}

	waitFor(t, func() bool { return received.Load() >= 2 }, 2*time.Second)
	if received.Load() != 2 {
		t.Fatalf("expected 2 commands, got %d", received.Load())
	}
}

func TestCommandBusPublishEmpty(t *testing.T) {
	t.Parallel()

	bus := cqrswatermill.NewCommandBus()
	defer bus.Close()

	err := bus.Publish(context.Background())
	if err != nil {
		t.Fatalf("publish empty: %v", err)
	}
}

func TestCommandBusCloseIdempotent(t *testing.T) {
	t.Parallel()

	bus := cqrswatermill.NewCommandBus()

	if err := bus.Close(); err != nil {
		t.Fatalf("first close: %v", err)
	}
	if err := bus.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}

func TestCommandBusPublishAfterClose(t *testing.T) {
	t.Parallel()

	bus := cqrswatermill.NewCommandBus()
	_ = bus.Close()

	streamID := id.NewStreamID()
	cmd, _ := command.New("user.create", streamID)
	err := bus.Publish(context.Background(), cmd)
	if err == nil {
		t.Fatal("expected error publishing after close")
	}
}

func TestCommandBusMiddleware(t *testing.T) {
	t.Parallel()

	bus := cqrswatermill.NewCommandBus()
	defer bus.Close()

	var order []string
	var mu sync.Mutex

	appendOrder := func(s string) {
		mu.Lock()
		order = append(order, s)
		mu.Unlock()
	}

	_ = bus.Use(
		func(next command.Handler) command.Handler {
			return func(ctx context.Context, cmd command.Command) error {
				appendOrder("mw1-before")
				err := next(ctx, cmd)
				appendOrder("mw1-after")

				return err
			}
		},
		func(next command.Handler) command.Handler {
			return func(ctx context.Context, cmd command.Command) error {
				appendOrder("mw2-before")
				err := next(ctx, cmd)
				appendOrder("mw2-after")

				return err
			}
		},
	)

	var received atomic.Int32
	_ = bus.Subscribe("test.cmd", func(_ context.Context, _ command.Command) error {
		appendOrder("handler")
		received.Add(1)

		return nil
	})

	streamID := id.NewStreamID()
	cmd, _ := command.New("test.cmd", streamID)
	_ = bus.Publish(context.Background(), cmd)

	waitFor(t, func() bool { return received.Load() > 0 }, 2*time.Second)

	expected := []string{"mw1-before", "mw2-before", "handler", "mw2-after", "mw1-after"}
	if len(order) != len(expected) {
		t.Fatalf("order length: got %d, want %d (%v)", len(order), len(expected), order)
	}
	for i, s := range expected {
		if order[i] != s {
			t.Fatalf("order[%d]: got %q, want %q (full: %v)", i, order[i], s, order)
		}
	}
}

func TestCommandBusMetadataRoundTrip(t *testing.T) {
	t.Parallel()

	bus := cqrswatermill.NewCommandBus()
	defer bus.Close()

	correlationID := id.NewCorrelationID()
	userID := id.NewUserID()

	var receivedCmd *command.BasicCommand
	var done atomic.Bool

	_ = bus.Subscribe("user.create", func(_ context.Context, cmd command.Command) error {
		if bc, ok := cmd.(*command.BasicCommand); ok {
			receivedCmd = bc
		}
		done.Store(true)

		return nil
	})

	streamID := id.NewStreamID()
	original, _ := command.New(
		"user.create", streamID,
		command.WithCorrelationID(correlationID),
		command.WithUserID(userID),
		command.WithCustomMetadata("tenant", "acme"),
	)
	_ = bus.Publish(context.Background(), original)

	waitFor(t, done.Load, 2*time.Second)

	if receivedCmd == nil {
		t.Fatal("command not received")
	}
	md := receivedCmd.Metadata()
	if md.CorrelationID != correlationID {
		t.Fatalf("correlation_id mismatch: got %s, want %s",
			md.CorrelationID, correlationID)
	}
	if md.UserID != userID {
		t.Fatalf("user_id mismatch")
	}
	if md.Custom["tenant"] != "acme" {
		t.Fatalf("custom.tenant mismatch")
	}
}

func TestCommandBusCustomTopic(t *testing.T) {
	t.Parallel()

	bus := cqrswatermill.NewCommandBus(
		cqrswatermill.WithCommandBusTopic("my-commands"),
	)
	defer bus.Close()

	var received atomic.Int32

	_ = bus.Subscribe("test.cmd", func(_ context.Context, _ command.Command) error {
		received.Add(1)

		return nil
	})

	streamID := id.NewStreamID()
	cmd, _ := command.New("test.cmd", streamID)
	_ = bus.Publish(context.Background(), cmd)

	waitFor(t, func() bool { return received.Load() > 0 }, 2*time.Second)
	if received.Load() != 1 {
		t.Fatalf("expected 1 command, got %d", received.Load())
	}
}

// TestCommandBusPublishRacingCloseNeverLeaksRawTransportError is a contract
// pin for the publish/close drain; the leak itself was proven at the consumer
// level (nsfw-classifier's rooms stress repro, 2026-10-07 — a publish
// straddling the bus close matched neither ErrBusClosed nor ErrStoreClosed).
// Concurrent Publish calls hammering the bus while Close runs must never
// observe the backend's RAW closed error (watermill's "Pub/Sub closed") —
// every publish either succeeds or fails with the typed event.ErrBusClosed
// the dispatch tolerance in consumers matches on. Note this single-shot shape
// cannot deterministically reproduce the guard straddle; it pins the
// contract, the consumer repro proves the leak.
func TestCommandBusPublishRacingCloseNeverLeaksRawTransportError(t *testing.T) {
	t.Parallel()

	// Per-iteration watchdog (D9, 2026-11-15): the watchdog stays as the
	// detector. The 2026-12-07 scheduler trace of the nightly wedge showed
	// the cancellation of the subscription context readied the GoChannel
	// unsubscriber and the bus's own consumer loop (a second waiter on
	// ctx.Done) back to back into one P's run queue, where the publish
	// drain then starved. Since 2026-12-07 both consumer loops
	// (command_bus_internals.go runCommandLoop, event_bus_internals.go
	// runEventLoop) have a single exit path, the output channel closing,
	// which the Watermill Subscriber contract guarantees on cancellation.
	// The 5s per-iteration budget stays; a wedge fails FAST naming the
	// iteration instead of burning the package timeout.
	for i := range 300 {
		done := make(chan struct{})
		go func() {
			defer close(done)
			commandBusPublishRacingCloseIteration(t, i)
		}()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatalf("iteration %d wedged >5s in the publish-vs-close drain (the D9 repeat-leg hang)", i)
		}
	}
}

// commandBusPublishRacingCloseIteration runs ONE publish-vs-close race
// iteration: subscribe, hammer Publish from 6 goroutines, Close mid-flight,
// then assert no raw transport error leaked past the typed ErrBusClosed.
func commandBusPublishRacingCloseIteration(t *testing.T, i int) {
	t.Helper()

	bus := cqrswatermill.NewCommandBus()

	err := bus.Subscribe("race.cmd", func(_ context.Context, _ command.Command) error {
		return nil
	})
	if err != nil {
		t.Fatalf("iteration %d: subscribe: %v", i, err)
	}

	var wg sync.WaitGroup
	rawErr := make(chan error, 1)
	stop := make(chan struct{})

	for range 6 {
		wg.Go(func() {
			racePublishCommands(t, i, bus, stop, rawErr)
		})
	}

	time.Sleep(200 * time.Microsecond)
	closeErr := bus.Close()
	close(stop)
	wg.Wait()

	if closeErr != nil {
		t.Fatalf("iteration %d: close: %v", i, closeErr)
	}

	select {
	case err := <-rawErr:
		t.Fatalf(
			"iteration %d: publish leaked a raw transport error (want nil or typed ErrBusClosed): %v",
			i,
			err,
		)
	default:
	}
}

// racePublishCommands publishes freshly minted commands until the bus errors
// or stop closes, reporting any NON-typed publish error on rawErr (once).
func racePublishCommands(
	t *testing.T,
	i int,
	bus *cqrswatermill.CommandBus,
	stop <-chan struct{},
	rawErr chan<- error,
) {
	for {
		select {
		case <-stop:
			return
		default:
		}

		cmd, err := command.New("race.cmd", id.NewStreamID())
		if err != nil {
			t.Errorf("iteration %d: create command: %v", i, err)

			return
		}

		if pubErr := bus.Publish(context.Background(), cmd); pubErr != nil {
			if !errors.Is(pubErr, event.ErrBusClosed) {
				select {
				case rawErr <- pubErr:
				default:
				}
			}

			return
		}
	}
}
