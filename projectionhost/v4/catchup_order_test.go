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
// event and a newer event, starts the live delivery of the NEWER one (what an
// in-process bus does for a dispatch that lands right after SubscribeAll) and
// returns only once that delivery has started, while the read is still
// blocked. The drain therefore applies the gap event while the newer live
// event is already on its way into the handler.
type overtakeJournal struct {
	mu          sync.Mutex
	events      []event.Event
	sub         *overtakeSubscriber
	gap         event.Event
	newer       event.Event
	catching    bool
	liveEntered chan struct{}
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

		go func() {
			close(j.liveEntered)
			_ = handler(context.Background(), newer)
		}()

		// A handshake, not a sleep: the live delivery has started and is one
		// statement away from the handler while the drain is still in here.
		<-j.liveEntered

		j.mu.Lock()
	}

	start := 0

	for i, evt := range j.events {
		if evt.ID() == afterID {
			start = i + 1

			break
		}
	}

	out := append([]event.Event(nil), j.events[start:]...)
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

	// applied is closed once both events were handled.
	applied chan struct{}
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

	if len(p.order) == 2 {
		close(p.applied)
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
	journal := &overtakeJournal{
		events:      []event.Event{seed},
		sub:         sub,
		gap:         gap,
		newer:       newer,
		liveEntered: make(chan struct{}),
	}
	proj := &overtakeProjection{applied: make(chan struct{})}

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

	// The projection signals; the timeout only turns a hang into a failure.
	select {
	case <-proj.applied:
	case <-time.After(5 * time.Second):
		row, order := proj.snapshot()
		t.Fatalf("worker never applied both events: row=%q order=%v", row, order)
	}

	row, order := proj.snapshot()
	if row != "inventory+coords" || len(order) != 2 || order[0] != "replace" || order[1] != "merge" {
		t.Fatalf("newer live event was applied before the drained gap: %v -> %q", order, row)
	}
}
