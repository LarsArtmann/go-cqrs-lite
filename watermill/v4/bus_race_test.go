package watermill_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

const (
	// raceCloseAfterDeliveries is the delivered-message count at which the
	// first hammer to observe it closes the bus, mid-flight for every other
	// hammer.
	raceCloseAfterDeliveries = 64

	// raceTestDeadline bounds one whole racing test, 300 iterations.
	raceTestDeadline = 30 * time.Second
)

// runPublishVsCloseRace hammers publish from six goroutines, closes the bus
// mid-flight, and asserts that no publish failed with anything but the typed
// event.ErrBusClosed. delivered counts completed handler calls.
//
// A hammer issues the close, not a goroutine woken on a timer. Measured
// 2026-12-14 under GOMAXPROCS=1 (go test -cpu=1, the command and event
// racing tests in one process): with the timer shape the iteration goroutine
// slept 200us, was woken runnable, and then stayed unscheduled for 1.4s to
// 108s while publishes kept flowing (schedtrace: schedtick +1300/s, runqsize
// constant, the goroutine in status=1 (sleep)). Every goroutine this race
// needs is now woken by another goroutine of the same race.
func runPublishVsCloseRace(
	t *testing.T,
	iteration int,
	expired <-chan time.Time,
	publish func() error,
	closeBus func() error,
	delivered *atomic.Int64,
) {
	t.Helper()

	var hammers sync.WaitGroup
	rawErr := make(chan error, 1)

	for range 6 {
		hammers.Go(func() {
			racePublishUntilClosed(t, iteration, publish, closeBus, delivered, rawErr)
		})
	}

	settled := make(chan struct{})
	go func() {
		defer close(settled)
		hammers.Wait()
	}()

	select {
	case <-settled:
	case <-expired:
		t.Fatalf(
			"iteration %d: the publish-vs-close race outlived the %s test deadline (the D9 repeat-leg hang)",
			iteration,
			raceTestDeadline,
		)
	}

	select {
	case err := <-rawErr:
		t.Fatalf(
			"iteration %d: publish leaked a raw transport error (want nil or typed ErrBusClosed): %v",
			iteration,
			err,
		)
	default:
	}
}

// racePublishUntilClosed publishes until it closes the bus itself or the bus
// fails the publish, reporting any NON-typed publish error on rawErr (once).
func racePublishUntilClosed(
	t *testing.T,
	iteration int,
	publish func() error,
	closeBus func() error,
	delivered *atomic.Int64,
	rawErr chan<- error,
) {
	for {
		if delivered.Load() >= raceCloseAfterDeliveries {
			if err := closeBus(); err != nil {
				t.Errorf("iteration %d: close: %v", iteration, err)
			}

			return
		}

		if pubErr := publish(); pubErr != nil {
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
