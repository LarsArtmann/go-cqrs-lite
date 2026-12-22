package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// TestGettingStarted_CounterSurvivesReplay is the regression test for the
// running total this example used to teach. A relative fold adds its amount
// on EVERY delivery, so a replay (a catch-up after a lost checkpoint, an
// at-least-once redelivery, a rebuild) counted every event twice. The
// counter_increments fold writes one absolute row per event, keyed by the
// event's ID, so re-applying the very same journal events on top of the
// live read model must leave the total and the rows untouched: still one
// row per event.
func TestGettingStarted_CounterSurvivesReplay(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	sys := bootSystem(t, ctx)

	counterID := id.NewStreamID()

	if _, err := runPipeline(ctx, sys, counterID); err != nil {
		t.Fatalf("runPipeline: %v", err)
	}

	replay := journalReplay(t, sys, ctx, counterID)

	// Two passes over the same sequence, as an at-least-once pipeline would.
	for range 2 {
		if err := sys.MetaEngine().ApplyBatch(ctx, replay); err != nil {
			t.Fatalf("replay journal events: %v", err)
		}

		assertCounterTotal(t, sys, ctx, counterID)
	}

	assertOneRowPerEvent(t, sys, ctx, counterID, len(replay))
}

// bootSystem builds the example system on a fresh SQLite file and closes
// it when the test ends.
func bootSystem(t *testing.T, ctx context.Context) *system.System {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "counter-replay.db")

	sys, err := buildSystem(ctx, dbPath)
	if err != nil {
		t.Fatalf("buildSystem: %v", err)
	}

	t.Cleanup(func() { _ = sys.Close() })

	return sys
}

// journalReplay loads the counter's persisted events and shapes each as the
// EventInput the projection adapter builds (event.AsRecord plus the
// TypeDecoder of counterProjection), so ApplyBatch runs the very folds a
// catch-up replay would.
func journalReplay(
	t *testing.T,
	sys *system.System,
	ctx context.Context,
	counterID id.StreamID,
) []metaengine.EventInput {
	t.Helper()

	_, decoder := counterProjection()

	events := loadCounterEvents(t, sys, ctx, counterID)

	inputs := make([]metaengine.EventInput, 0, len(events))

	for _, evt := range events {
		payload, err := decoder.Decode(evt)
		if err != nil {
			t.Fatalf("decode %s: %v", evt.Type(), err)
		}

		inputs = append(inputs, metaengine.EventInput{
			Type:    string(evt.Type()),
			Payload: payload,
			Record:  event.AsRecord(evt),
		})
	}

	return inputs
}

// loadCounterEvents returns the counter's persisted events: the three
// increments runPipeline dispatched (+5, +3, +2). A shorter replay would
// make the no-doubling assertion vacuous.
func loadCounterEvents(
	t *testing.T,
	sys *system.System,
	ctx context.Context,
	counterID id.StreamID,
) []event.Event {
	t.Helper()

	events, err := sys.EventStore().Load(ctx, id.NewStreamRef(streamType, counterID))
	if err != nil {
		t.Fatalf("load events: %v", err)
	}

	if len(events) != 3 {
		t.Fatalf("journal replay: got %d events, want 3", len(events))
	}

	return events
}

// assertCounterTotal fails unless the counter still reads 10.
func assertCounterTotal(t *testing.T, sys *system.System, ctx context.Context, counterID id.StreamID) {
	t.Helper()

	view, found, err := counterTotal(ctx, sys.MetaEngine(), counterID)
	if err != nil {
		t.Fatalf("read counter total: %v", err)
	}

	if !found || view.Value != 10 {
		t.Fatalf("counter total after replay: got %d (found=%t), want 10 (a relative fold doubled it)", view.Value, found)
	}
}

// assertOneRowPerEvent fails unless counter_increments holds exactly want
// rows, all tagged with the counter: one per event, none duplicated.
func assertOneRowPerEvent(
	t *testing.T,
	sys *system.System,
	ctx context.Context,
	counterID id.StreamID,
	want int,
) {
	t.Helper()

	reader := metaengine.NewReader[CounterRow](sys.MetaEngine(), counterCollection)

	groups, err := reader.GroupBy(ctx, jsonKeyCounter, metaengine.WithLimit(0))
	if err != nil {
		t.Fatalf("group counter rows: %v", err)
	}

	rows := groups[counterID.Get()]

	if len(groups) != 1 || len(rows) != want {
		t.Fatalf("counter rows after replay: got %d in %d group(s) for %d events; rows: %+v",
			len(rows), len(groups), want, rows)
	}
}
