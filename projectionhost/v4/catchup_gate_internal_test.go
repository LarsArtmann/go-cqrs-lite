package projectionhost

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/projection/v4"
	memory "github.com/larsartmann/go-cqrs-lite/storage/memory/v4"
)

// White-box tests for the catch-up gate of liveSubscription. They drive the
// real live handler and the real catch-up drain loop. Every wait is a
// channel receive or a mutex-protected poll; time only bounds hangs.

const (
	// gateFillerCount is how many events follow the held one in a long
	// drain. It is more than the worker's seen ring keeps, so by the time
	// the gate opens the ring no longer remembers the held event.
	gateFillerCount = 1100

	// gatePollInterval is how often a test checks that a handler registered
	// its event at the gate.
	gatePollInterval = time.Millisecond

	// gateHangGuard bounds every wait in this file. It only fires on a bug:
	// a handler that never reaches the gate, or a gate that never opens.
	gateHangGuard = 5 * time.Second
)

var _ projection.Projection = (*gateProjection)(nil)

// gateProjection records the ID of every event it handles, in order, so a
// test can tell which events were applied and which one came last.
type gateProjection struct {
	mu      sync.Mutex
	handled []id.EventID
}

// gatePageJournal is a scripted journal. ReadFrom returns the events after
// afterID, at most limit, the way a position-based journal pages through a
// catch-up.
type gatePageJournal struct {
	events []event.Event
}

func (p *gateProjection) Name() string { return "gate" }

func (p *gateProjection) EventTypes() []event.Type { return nil }

func (p *gateProjection) Handle(_ context.Context, evt event.Event) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.handled = append(p.handled, evt.ID())

	return nil
}

func (p *gateProjection) handledIDs() []id.EventID {
	p.mu.Lock()
	defer p.mu.Unlock()

	return append([]id.EventID(nil), p.handled...)
}

func (j *gatePageJournal) ReadAll(context.Context) ([]event.Event, error) {
	return append([]event.Event(nil), j.events...), nil
}

func (j *gatePageJournal) ReadFrom(
	_ context.Context,
	afterID id.EventID,
	limit int,
) ([]event.Event, error) {
	start := 0

	for i, evt := range j.events {
		if evt.ID() == afterID {
			start = i + 1

			break
		}
	}

	end := len(j.events)
	if limit > 0 && start+limit < end {
		end = start + limit
	}

	return append([]event.Event(nil), j.events[start:end]...), nil
}

// newGateWorker builds a worker the way Host.Register does, backed by the
// production option defaults. They matter here: a zero dlqThreshold makes
// applyWithRetry skip projection.Handle, a zero batchSize leaves the drain's
// last-page check unsatisfiable, and the worker saves checkpoints as it
// goes, so a nil store would panic.
func newGateWorker(journal event.SeekableJournal, proj *gateProjection) *worker {
	return newWorker(
		"gate",
		proj,
		journal,
		memory.NewMemoryCheckpointStore(),
		defaultOptions(),
	)
}

// gateEvent builds a fresh event. Event IDs grow monotonically, so a page
// assembled from them keeps the order of the slice.
func gateEvent(t *testing.T) event.Event {
	t.Helper()

	evt, err := event.New(
		event.Type("gate.probed"),
		id.NewStreamID(),
		"GateStream",
		1,
		map[string]any{"ok": true},
	)
	if err != nil {
		t.Fatalf("build event: %v", err)
	}

	return evt
}

// gateLongDrain builds the page of a long drain: the held event first, then
// enough fillers to evict it from the seen ring. It returns the page and the
// held event.
func gateLongDrain(t *testing.T) ([]event.Event, event.Event) {
	t.Helper()

	heldEvent := gateEvent(t)
	page := make([]event.Event, 0, gateFillerCount+1)
	page = append(page, heldEvent)

	for range gateFillerCount {
		page = append(page, gateEvent(t))
	}

	return page, heldEvent
}

// startGateTest arms the gate on a fresh worker, starts the real live
// handler for heldEvent on its own goroutine and waits until the handler
// holds that event. It returns the worker, the recording projection, the
// subscription and where the handler's result lands.
func startGateTest(
	t *testing.T,
	ctx context.Context,
	heldEvent event.Event,
) (*worker, *gateProjection, *liveSubscription, <-chan error) {
	t.Helper()

	proj := &gateProjection{}
	w := newGateWorker(nil, proj)
	sub := newLiveSubscription()
	sub.armCatchUpGate()

	results := startHeldHandler(sub, w, ctx, heldEvent)
	awaitHeld(t, sub)

	return w, proj, sub, results
}

// startHeldHandler runs the real live handler for evt on its own goroutine
// and returns where its result lands.
func startHeldHandler(
	sub *liveSubscription,
	w *worker,
	ctx context.Context,
	evt event.Event,
) <-chan error {
	results := make(chan error, 1)
	handler := sub.handler(w, ctx)

	go func() {
		results <- handler(ctx, evt)
	}()

	return results
}

// startAwait runs awaitCatchUp on its own goroutine and returns where its
// result lands, so the test can open the gate or end the live phase while
// the wait is in flight.
func startAwait(sub *liveSubscription, ctx context.Context, stop <-chan struct{}) <-chan error {
	results := make(chan error, 1)

	go func() {
		results <- sub.awaitCatchUp(ctx, stop)
	}()

	return results
}

// awaitHeld waits until exactly one event is registered at the gate.
// Polling is the only observation point: nothing signals that a handler
// passed hold.
func awaitHeld(t *testing.T, sub *liveSubscription) {
	t.Helper()

	ticker := time.NewTicker(gatePollInterval)
	defer ticker.Stop()

	guard := time.NewTimer(gateHangGuard)
	defer guard.Stop()

	for sub.heldCount() != 1 {
		select {
		case <-ticker.C:
		case <-guard.C:
			t.Fatalf("the live handler did not register at the gate within %v", gateHangGuard)
		}
	}
}

// requireResult waits for a goroutine started by startHeldHandler or
// startAwait and fails the test unless its error matches want (nil
// included).
func requireResult(t *testing.T, results <-chan error, want error) {
	t.Helper()

	guard := time.NewTimer(gateHangGuard)
	defer guard.Stop()

	select {
	case err := <-results:
		if !errors.Is(err, want) {
			t.Fatalf("got error %v, want %v", err, want)
		}
	case <-guard.C:
		t.Fatalf("no result within %v", gateHangGuard)
	}
}

// gateIsOpen reports whether the catch-up gate was opened.
func gateIsOpen(sub *liveSubscription) bool {
	select {
	case <-sub.catchUpDone:
		return true
	default:
		return false
	}
}

// ringRemembers reports whether the worker's seen ring still holds eventID.
func ringRemembers(w *worker, eventID id.EventID) bool {
	w.handleMu.Lock()
	defer w.handleMu.Unlock()

	return w.wasSeen(eventID)
}

// requireDrainOrder fails unless the projection handled exactly the drained
// page: the same events in the same order. That rules out a second pass over
// the held event as well as anything applied after the last filler.
func requireDrainOrder(t *testing.T, proj *gateProjection, page []event.Event) {
	t.Helper()

	handled := proj.handledIDs()

	if len(handled) != len(page) {
		t.Fatalf("the projection handled %d events, want the %d drained ones", len(handled), len(page))
	}

	for i, eventID := range handled {
		if eventID != page[i].ID() {
			t.Fatalf("event %d applied by the projection is %s, want the drained %s",
				i, eventID.String(), page[i].ID().String())
		}
	}
}

// requireNothingHandled fails if the projection handled any event.
func requireNothingHandled(t *testing.T, proj *gateProjection) {
	t.Helper()

	if handled := proj.handledIDs(); len(handled) != 0 {
		t.Fatalf("the projection handled %d event(s), want 0", len(handled))
	}
}

// TestLiveSubscription_HeldEventIsNotAppliedTwiceAfterALongDrain is the
// regression test for a held event that outlives the seen ring. The drain
// applied the held event and then more events than the ring keeps, so once
// the gate opened only the subscription still knew that the event was
// applied. The handler trusted the ring and applied the old event again,
// after newer state.
func TestLiveSubscription_HeldEventIsNotAppliedTwiceAfterALongDrain(t *testing.T) {
	t.Parallel()

	page, heldEvent := gateLongDrain(t)
	ctx := t.Context()
	w, proj, sub, results := startGateTest(t, ctx, heldEvent)

	// The catch-up drain loop, event by event: process under handleMu, then
	// report the settled event to the subscription.
	for _, evt := range page {
		w.handleMu.Lock()
		err := w.processEvent(ctx, evt)
		w.handleMu.Unlock()

		if err != nil {
			t.Fatalf("drain of %s: %v", evt.ID().String(), err)
		}

		sub.noteApplied(evt.ID())
	}

	// Precondition of the defect: the seen ring no longer remembers the
	// held event, so the handler cannot learn from it that the drain applied
	// the event.
	if ringRemembers(w, heldEvent.ID()) {
		t.Fatalf("the drain was too short: the seen ring still holds the held event")
	}

	sub.finishCatchUp()

	requireResult(t, results, nil)
	requireDrainOrder(t, proj, page)
}

// TestLiveSubscription_CancelledDrainDoesNotApplyAHeldEvent is the
// regression test for the other side of the gate: drainCatchUp returns nil
// when the worker context is cancelled or the worker stops, so processLive
// opens the gate afterwards. The held handler used to take the open gate
// for a completed catch-up.
func TestLiveSubscription_CancelledDrainDoesNotApplyAHeldEvent(t *testing.T) {
	t.Parallel()

	t.Run("cancelled context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		_, proj, sub, results := startGateTest(t, ctx, gateEvent(t))

		cancel()
		sub.finishCatchUp()

		requireResult(t, results, context.Canceled)
		requireNothingHandled(t, proj)
	})

	t.Run("stopped worker", func(t *testing.T) {
		t.Parallel()

		w, proj, sub, results := startGateTest(t, t.Context(), gateEvent(t))

		w.signalStop()
		sub.finishCatchUp()

		requireResult(t, results, nil)
		requireNothingHandled(t, proj)
	})
}

// TestLiveSubscription_GatePrimitives pins the gate on its own, without a
// drain: what each wait ends on, and what the hold registry keeps.
func TestLiveSubscription_GatePrimitives(t *testing.T) {
	t.Parallel()

	t.Run("unarmed subscription", func(t *testing.T) {
		t.Parallel()

		sub := newLiveSubscription()
		eventID := gateEvent(t).ID()

		if sub.hold(eventID) {
			t.Fatalf("an unarmed subscription held an event")
		}

		requireResult(t, startAwait(sub, t.Context(), nil), nil)

		// None of these may touch a gate that was never armed.
		sub.noteApplied(eventID)
		sub.unhold(eventID)
		sub.finishCatchUp()

		if sub.appliedWhileHeld(eventID) {
			t.Fatalf("an unarmed subscription reported an applied event")
		}
	})

	t.Run("armed gate waits for finishCatchUp", func(t *testing.T) {
		t.Parallel()

		sub := newLiveSubscription()
		sub.armCatchUpGate()

		if gateIsOpen(sub) {
			t.Fatalf("a freshly armed gate is open")
		}

		results := startAwait(sub, t.Context(), nil)

		sub.finishCatchUp()

		requireResult(t, results, nil)

		if !gateIsOpen(sub) {
			t.Fatalf("finishCatchUp did not open the gate")
		}

		// processLive calls finishCatchUp once; a repeated call stays harmless.
		sub.finishCatchUp()
	})

	t.Run("stop ends the wait", func(t *testing.T) {
		t.Parallel()

		sub := newLiveSubscription()
		sub.armCatchUpGate()

		stop := make(chan struct{})
		results := startAwait(sub, t.Context(), stop)

		close(stop)

		requireResult(t, results, nil)

		if gateIsOpen(sub) {
			t.Fatalf("the stop channel opened the catch-up gate")
		}
	})

	t.Run("cancelled context ends the wait", func(t *testing.T) {
		t.Parallel()

		sub := newLiveSubscription()
		sub.armCatchUpGate()

		ctx, cancel := context.WithCancel(t.Context())
		results := startAwait(sub, ctx, nil)

		cancel()

		requireResult(t, results, context.Canceled)

		if gateIsOpen(sub) {
			t.Fatalf("a cancelled context opened the catch-up gate")
		}
	})

	t.Run("hold behind an open gate", func(t *testing.T) {
		t.Parallel()

		sub := newLiveSubscription()
		sub.armCatchUpGate()
		sub.finishCatchUp()

		if sub.hold(gateEvent(t).ID()) {
			t.Fatalf("a handler held an event behind an open gate")
		}

		if got := sub.heldCount(); got != 0 {
			t.Fatalf("%d event(s) registered behind an open gate, want 0", got)
		}
	})

	t.Run("verdicts", func(t *testing.T) {
		t.Parallel()

		sub := newLiveSubscription()
		sub.armCatchUpGate()

		applied := gateEvent(t).ID()
		skipped := gateEvent(t).ID()

		if !sub.hold(applied) || !sub.hold(skipped) {
			t.Fatalf("the armed gate did not hold an event")
		}

		sub.noteApplied(applied)

		// A repeated delivery of the same event must not wipe the verdict.
		if !sub.hold(applied) {
			t.Fatalf("the armed gate dropped an event it already holds")
		}

		// A verdict for an event nobody holds registers nothing.
		sub.noteApplied(gateEvent(t).ID())

		if got := sub.heldCount(); got != 2 {
			t.Fatalf("%d event(s) registered at the gate, want 2", got)
		}

		if !sub.appliedWhileHeld(applied) {
			t.Fatalf("the verdict the drain recorded for the held event is gone")
		}

		if sub.appliedWhileHeld(applied) {
			t.Fatalf("one hold reported a verdict twice")
		}

		sub.unhold(skipped)

		if sub.appliedWhileHeld(skipped) {
			t.Fatalf("an unheld event was reported as applied")
		}

		if got := sub.heldCount(); got != 0 {
			t.Fatalf("%d event(s) stay registered at the gate, want 0", got)
		}
	})
}

// TestWorker_CatchUpDrainNotesHeldEvents runs the real drain loop over a
// page that starts with the held event and is longer than the seen ring:
// the subscription must still carry the verdict for the held event.
func TestWorker_CatchUpDrainNotesHeldEvents(t *testing.T) {
	t.Parallel()

	page, heldEvent := gateLongDrain(t)
	proj := &gateProjection{}
	w := newGateWorker(&gatePageJournal{events: page}, proj)

	sub := newLiveSubscription()
	sub.armCatchUpGate()

	if !sub.hold(heldEvent.ID()) {
		t.Fatalf("the armed gate did not hold the event")
	}

	var afterID id.EventID

	if err := w.drainCatchUp(t.Context(), afterID, sub); err != nil {
		t.Fatalf("drainCatchUp: %v", err)
	}

	sub.finishCatchUp()

	if ringRemembers(w, heldEvent.ID()) {
		t.Fatalf("the drain was too short: the seen ring still holds the held event")
	}

	if !sub.appliedWhileHeld(heldEvent.ID()) {
		t.Fatalf("the drain settled the held event but did not note it")
	}

	requireDrainOrder(t, proj, page)

	if got := sub.heldCount(); got != 0 {
		t.Fatalf("%d event(s) stay registered at the open gate, want 0", got)
	}
}
