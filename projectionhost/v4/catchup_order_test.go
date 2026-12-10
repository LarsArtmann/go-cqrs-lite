package projectionhost_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
)

// overtakeJournal is a scripted SeekableJournal. The first read after a live
// subscriber is registered (the catch-up drain's read) appends an older gap
// event and a newer event, publishes the NEWER one from a publisher goroutine
// (what an in-process bus does for a dispatch that lands right after
// SubscribeAll) while the read is still blocked, and then returns only the
// gap event (the first catch-up page). The drain therefore applies the gap event while the live event
// is already waiting at the handler.
type overtakeJournal struct {
	mu       sync.Mutex
	events   []event.Event
	sub      *overtakeSubscriber
	gap      event.Event
	newer    event.Event
	catching bool
}

func (j *overtakeJournal) ReadAll(context.Context) ([]event.Event, error) {
	j.mu.Lock()
	defer j.mu.Unlock()

	return append([]event.Event(nil), j.events...), nil
}

func (j *overtakeJournal) ReadFrom(
	_ context.Context,
	afterID id.EventID,
	limit int,
) ([]event.Event, error) {
	j.mu.Lock()

	if j.sub != nil && j.sub.handler != nil && !j.catching {
		j.catching = true
		j.events = append(j.events, j.gap, j.newer)
		newer, handler := j.newer, j.sub.handler
		j.mu.Unlock()

		published := make(chan struct{})
		go func() {
			close(published)
			_ = handler(context.Background(), newer)
		}()
		<-published
		time.Sleep(50 * time.Millisecond)

		j.mu.Lock()
	}

	start := 0

	for i, evt := range j.events {
		if evt.ID() == afterID {
			start = i + 1

			break
		}
	}

	end := len(j.events)
	if j.catching && afterID.IsZero() {
		end = 2
	}

	out := append([]event.Event(nil), j.events[start:end]...)
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}

	j.mu.Unlock()

	return out, nil
}

type overtakeSubscriber struct{ handler event.Handler }

func (s *overtakeSubscriber) Subscribe(event.Type, event.Handler) error { return nil }

func (s *overtakeSubscriber) SubscribeAll(h event.Handler) error {
	s.handler = h

	return nil
}

// overtakeProjection mimics an overwrite-style fold: the older event replaces
// the row, the newer one merges onto it.
type overtakeProjection struct {
	mu    sync.Mutex
	row   string
	order []string
}

func (p *overtakeProjection) Name() string             { return "overtake" }
func (p *overtakeProjection) EventTypes() []event.Type { return nil }
func (p *overtakeProjection) Handle(_ context.Context, evt event.Event) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	switch evt.Type() {
	case "row.replaced":
		p.order = append(p.order, "replace")
		p.row = "inventory"
	case "row.merged":
		p.order = append(p.order, "merge")
		p.row += "+coords"
	}

	return nil
}

func (p *overtakeProjection) snapshot() (string, []string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.row, append([]string(nil), p.order...)
}

// TestHost_LiveDeliveryWaitsForCatchUpDrain is the regression test for the
// ordering gap: handleMu serializes the live handler and the catch-up drain
// but does not order them, so a newer live event could be applied before an
// older drained one and an overwrite-style fold lost the newer state.
func TestHost_LiveDeliveryWaitsForCatchUpDrain(t *testing.T) {
	t.Parallel()

	seed, gap, newer := makeEvent("row.seeded"), makeEvent("row.replaced"), makeEvent("row.merged")
	sub := &overtakeSubscriber{}
	journal := &overtakeJournal{events: []event.Event{seed}, sub: sub, gap: gap, newer: newer}
	proj := &overtakeProjection{}

	host, err := projectionhost.New(
		journal, newMemoryCheckpointStore(),
		projectionhost.WithSubscriber(sub),
		projectionhost.WithLiveDeliveryAfterCatchUp(),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := host.Register(proj); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if err := host.Start(t.Context()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	defer func() { _ = host.Stop() }()

	deadline := time.Now().Add(5 * time.Second)

	for {
		row, order := proj.snapshot()
		if len(order) == 2 {
			if row != "inventory+coords" || order[0] != "replace" || order[1] != "merge" {
				t.Fatalf("newer live event was applied before the drained gap: %v -> %q", order, row)
			}

			return
		}

		if time.Now().After(deadline) {
			t.Fatalf("worker never applied both events: row=%q order=%v", row, order)
		}

		time.Sleep(5 * time.Millisecond)
	}
}
