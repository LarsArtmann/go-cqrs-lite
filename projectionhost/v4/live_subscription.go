package projectionhost

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

// liveSubscription is one registration of a worker's live handler with the
// subscriber, plus the latch that retires it. event.Subscriber has no
// unsubscribe, so a registered handler outlives the live phase that created
// it: without the latch every restart left the previous handler active, and
// a worker that exhausted its restart budget kept applying events while
// reporting WorkerFailed.
//
// The catch-up gate (armed by [WithLiveDeliveryAfterCatchUp]) holds live
// events until this phase's catch-up drain returned, so a newer live event
// cannot be applied before an older drained one. The drain reports every
// event it settles (see noteApplied): the held handler cannot rely on the
// worker's seen ring for that, because a drain of more than
// dedup.DefaultCapacity events evicts the held event from it, and the
// handler applied the old event a second time, after newer state.
type liveSubscription struct {
	active atomic.Bool

	// catchUpDone is closed once this phase's catch-up drain returned; nil
	// when delivery is not ordered behind the drain.
	catchUpDone chan struct{}

	// heldMu guards held and gateOpen.
	heldMu sync.Mutex
	// held lists the events waiting at the gate; the flag turns true for each
	// one the catch-up drain applied. nil unless the gate is armed.
	held map[id.EventID]bool
	// gateOpen is set under heldMu before catchUpDone closes, so an event
	// that arrives after the drain never registers as held.
	gateOpen bool
}

func newLiveSubscription() *liveSubscription {
	s := &liveSubscription{} //nolint:exhaustruct_v5 // armed below
	s.active.Store(true)

	return s
}

// retire turns the registered handler into a no-op. Called when the live
// phase that registered it ends in an error; the journal keeps every event
// the retired handler skips, so the next live phase's catch-up drain (or the
// next Start) picks them up from the checkpoint.
func (s *liveSubscription) retire() { s.active.Store(false) }

// armCatchUpGate orders live delivery behind the catch-up drain: handlers
// wait at catchUpDone until finishCatchUp opens it. The hold registry is
// allocated in the same step, so a handler can register a hold only once the
// gate exists.
func (s *liveSubscription) armCatchUpGate() {
	s.catchUpDone = make(chan struct{})
	s.held = make(map[id.EventID]bool)
}

// finishCatchUp opens the catch-up gate: every handler waiting at it is
// released. processLive calls it once the catch-up drain returned, completed
// or not, because a cancelled or stopped drain returns nil as well. An open
// gate is therefore no proof of a completed catch-up, which is why the
// handler rechecks the worker context and stop channel after its wait.
//
// gateOpen is set under heldMu before catchUpDone closes, so a handler that
// asks to hold from this point on sees the open gate and never registers.
// The same flag makes a repeated call a no-op instead of a double close.
//
// Lock order, shared with hold: the worker goroutine never holds handleMu
// while taking heldMu, and a handler never holds heldMu while taking handleMu.
func (s *liveSubscription) finishCatchUp() {
	if s.catchUpDone == nil {
		return
	}

	s.heldMu.Lock()
	defer s.heldMu.Unlock()

	if s.gateOpen {
		return
	}

	s.gateOpen = true
	close(s.catchUpDone)
}

// hold registers eventID as waiting at the gate and reports whether it did.
// It reports false, registering nothing, when the gate is not armed or is
// already open: an event that arrives after the drain never registers as
// held. An event that is already waiting keeps its entry, so a repeated
// delivery cannot wipe the verdict the drain recorded for the first one.
//
// Lock order, shared with finishCatchUp: the worker goroutine never holds
// handleMu while taking heldMu (drainCatchUp reports an applied event only
// after releasing it), and a handler never holds heldMu while taking
// handleMu (hold, appliedWhileHeld and unhold return before the handler
// locks it). Taking the two locks in opposite orders would deadlock the
// catch-up drain against the live handler.
func (s *liveSubscription) hold(eventID id.EventID) bool {
	s.heldMu.Lock()
	defer s.heldMu.Unlock()

	if s.held == nil || s.gateOpen {
		return false
	}

	if _, waiting := s.held[eventID]; !waiting {
		s.held[eventID] = false
	}

	return true
}

// noteApplied records that the catch-up drain settled eventID, so a handler
// holding that event skips it once the gate opens. No-op unless the gate is
// armed and a handler holds the event: an event nobody waits for needs no
// verdict. The drain calls it for every event it processed without an error,
// and never while handleMu is held (see the lock order on hold).
func (s *liveSubscription) noteApplied(eventID id.EventID) {
	s.heldMu.Lock()
	defer s.heldMu.Unlock()

	if _, waiting := s.held[eventID]; waiting {
		s.held[eventID] = true
	}
}

// appliedWhileHeld reports whether the catch-up drain applied eventID while
// it was waiting at the gate, and forgets the hold either way: every hold is
// settled exactly once, so the registry never outgrows one catch-up window.
func (s *liveSubscription) appliedWhileHeld(eventID id.EventID) bool {
	s.heldMu.Lock()
	defer s.heldMu.Unlock()

	applied := s.held[eventID]
	delete(s.held, eventID)

	return applied
}

// unhold forgets the hold on eventID without a verdict. Used when the
// handler leaves the gate on an error and will not ask whether the drain
// applied the event.
func (s *liveSubscription) unhold(eventID id.EventID) {
	s.heldMu.Lock()
	defer s.heldMu.Unlock()

	delete(s.held, eventID)
}

// heldCount reports how many events are registered at the gate. Test seam:
// the gate is a bare channel, so polling this is the only way for a test to
// observe that a handler has passed hold.
func (s *liveSubscription) heldCount() int {
	s.heldMu.Lock()
	defer s.heldMu.Unlock()

	return len(s.held)
}

// awaitCatchUp blocks until the catch-up drain completed, or the worker's
// context or stop channel ends the live phase.
func (s *liveSubscription) awaitCatchUp(ctx context.Context, stop <-chan struct{}) error {
	if s.catchUpDone == nil {
		return nil
	}

	select {
	case <-s.catchUpDone:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-stop:
		return nil
	}
}

// handler returns the event.Handler for the live subscriber.
// The handler acquires handleMu to serialize with any concurrent catch-up
// drain processing, and marks applied events as seen so the subsequent (or
// concurrent) catch-up drain skips them instead of double-applying.
//
// Behind an armed catch-up gate the handler first registers the event as
// held and waits for the drain, so a newer live event cannot be applied
// before an older drained one.
func (s *liveSubscription) handler(w *worker, ctx context.Context) event.Handler {
	return func(_ context.Context, evt event.Event) error {
		if !s.active.Load() {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-w.stop:
			return nil
		default:
		}

		held := s.hold(evt.ID())

		if err := s.awaitCatchUp(ctx, w.stop); err != nil {
			if held {
				s.unhold(evt.ID())
			}

			return err
		}

		// The drain applied this event while it waited at the gate. Applying
		// it again would put an older event after the newer state the drain
		// built up since. The seen ring cannot tell: a long drain evicted the
		// event from it.
		if held && s.appliedWhileHeld(evt.ID()) {
			return nil
		}

		// The gate also opens after a cancelled or stopped drain (both make
		// drainCatchUp return nil), so an open gate is no proof of a
		// completed catch-up. Leaving the event unapplied loses nothing: the
		// journal keeps it for the next catch-up.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-w.stop:
			return nil
		default:
		}

		if !s.active.Load() {
			return nil
		}

		w.handleMu.Lock()
		defer w.handleMu.Unlock()

		if w.wasSeen(evt.ID()) {
			return nil
		}

		if !w.shouldHandle(evt) {
			w.markSeen(evt.ID())
			w.lastProcessedNs.Store(time.Now().UnixNano())

			return nil
		}

		start := time.Now()
		handleErr := w.applyWithRetry(ctx, evt)
		duration := time.Since(start)

		if handleErr != nil {
			if e := w.handleProcessEventError(ctx, evt, handleErr); e != nil {
				return e
			}
		} else {
			w.recordMetric(func(m MetricsRecorder) {
				m.EventProcessed(w.name, string(evt.Type()), duration)
			})
		}

		if saveErr := w.recordLiveCheckpoint(ctx, evt); saveErr != nil {
			w.warnLiveCheckpoint(evt, saveErr)
		}

		w.markSeen(evt.ID())
		w.processed.Add(1)
		w.lastProcessedNs.Store(time.Now().UnixNano())

		return nil
	}
}

// warnLiveCheckpoint reports a failed live-phase checkpoint save. The event
// is already journaled and applied; the checkpoint is bookkeeping that only
// bounds reprocessing. Failing the handler here would fail the publisher's
// dispatch (in-process buses run handlers synchronously; EventBus sets
// BlockPublishUntilSubscriberAck) for a write that IS durable.
// recordLiveCheckpoint staged the checkpoint before flushing, so cpHasPending
// stays set: the next live event retries the save and Stop's
// flushPendingCheckpoint gives the final retry (issue #128).
func (w *worker) warnLiveCheckpoint(evt event.Event, saveErr error) {
	w.logger.Warn("live checkpoint save failed; will retry on next event",
		"projection", w.name,
		"event_id", evt.ID().String(),
		"error", saveErr)
}
