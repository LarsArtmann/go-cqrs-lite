package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

// The example pipeline runs end-to-end against a real SQLite engine —
// proving the "swap one EngineConfig line" deployment story: the domain
// code (events, decider, folds) is identical to the in-memory main().
func TestGettingStarted_CounterValue(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "counter.db")

	sys, err := buildSystem(ctx, dbPath)
	if err != nil {
		t.Fatalf("buildSystem: %v", err)
	}

	defer func() { _ = sys.Close() }()

	counterID := id.NewStreamID()

	view, err := runPipeline(ctx, sys, counterID)
	if err != nil {
		t.Fatalf("runPipeline: %v", err)
	}

	// The at-least-once canary (see README): delivery is at-least-once, so the
	// read model keeps one absolute row per event and a re-delivered event
	// rewrites that same row instead of adding up. The two wrong directions
	// name different seams.
	switch {
	case view.Value > 10:
		t.Errorf(
			"counter value: got %d, want 10: the read model holds more rows than the 3 events, so rows are keyed by anything but the event's ID and a re-delivery could add up (see counterProjection in main.go)",
			view.Value,
		)
	case view.Value < 10:
		t.Errorf(
			"counter value: got %d, want 10 — events lost between journal and projection: a replay/checkpoint gap (pin drift or a missed journal segment), not a fold bug (folds are pure and total)",
			view.Value,
		)
	}
}
