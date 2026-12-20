package metaengine_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/record/v4"
)

type restartItemCreated struct{ ID, Name string }

type restartItem struct{ Name string }

type restartFindItem struct{ ID string }

type restartFollowed struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type restartNeighbors struct {
	Node  string `json:"node"`
	Depth int    `json:"depth"`
}

// restartItemsQuery is the collection of the map-shaped restart scenario.
func restartItemsQuery() metaengine.QueryDecl[restartFindItem, restartItem] {
	return metaengine.Query[restartFindItem, restartItem](
		"restart_items",
		metaengine.OnRecord(restartItemCreated{}, func(_ record.Record, e restartItemCreated) (string, restartItem) {
			return e.ID, restartItem{Name: e.Name}
		}),
	)
}

// restartEdgesQuery is the collection of the graph-only restart scenario: the
// shape of the primary in GitHub issue #188, edges no bounded read can list.
func restartEdgesQuery() metaengine.QueryDecl[restartNeighbors, []string] {
	return metaengine.Query[restartNeighbors, []string](
		"restart_edges",
		metaengine.OnRecord(restartFollowed{}, func(_ record.Record, e restartFollowed) metaengine.Edge {
			return metaengine.Edge{From: e.From, To: e.To}
		}),
	)
}

// TestShadowCompleteness_ReopenedPrimaryMakesAReaddedMirrorIncomplete is the
// restart leg of GitHub issue #188 on a persistent engine: the primary keeps
// its records across the restart, the new store starts with a fresh EventLog,
// and a mirror added there starts incomplete and is refused promotion.
func TestShadowCompleteness_ReopenedPrimaryMakesAReaddedMirrorIncomplete(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "primary.sqlite")

	liveRestartPrimary(t, path, restartItemsQuery(), applyRestartItems)

	assertReaddedMirrorIncomplete(t, reopenedRestartStore(t, path, restartItemsQuery()))
}

// TestShadowCompleteness_ReopenedGraphOnlyPrimaryMakesAReaddedMirrorIncomplete
// is the issue's own shape: the persistent primary keeps only edges, which no
// bounded read can list. Declared persistent, it counts as holding records,
// so the mirror added after the restart starts incomplete as well.
func TestShadowCompleteness_ReopenedGraphOnlyPrimaryMakesAReaddedMirrorIncomplete(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "edges.sqlite")

	liveRestartPrimary(t, path, restartEdgesQuery(), applyRestartEdges)

	assertReaddedMirrorIncomplete(t, reopenedRestartStore(t, path, restartEdgesQuery()))
}

// assertReaddedMirrorIncomplete adds a backup mirror to store and checks that
// it starts incomplete and is refused promotion.
func assertReaddedMirrorIncomplete(t *testing.T, store *metaengine.Store) {
	t.Helper()

	ctx := context.Background()

	mirror := metaengine.NewMemoryEngine()
	if err := store.AddEngine(ctx, mirror, metaengine.WithEngineRole(metaengine.RoleBackup)); err != nil {
		t.Fatalf("AddEngine(mirror): %v", err)
	}

	status, ok := store.ReplicationStatus("memory")
	if !ok || status.Complete || status.Stale || status.LastError != "" {
		t.Fatalf("status = %+v (ok = %v), want an incomplete shadow that is neither stale nor failing", status, ok)
	}

	err := store.PromoteEngine(ctx, "memory")
	if err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("PromoteEngine on the re-added mirror = %v, want the incomplete refusal", err)
	}
}

// applyRestartItems applies three item records through the store.
func applyRestartItems(store *metaengine.Store) error {
	for number := 1; number <= 3; number++ {
		event := restartItemCreated{ID: fmt.Sprintf("item-%d", number), Name: fmt.Sprintf("n%d", number)}
		rec := record.Record{ID: fmt.Sprintf("rec-%d", number), Type: "restartItemCreated"}

		if err := store.ApplyRecord(context.Background(), rec, event); err != nil {
			return fmt.Errorf("apply record %d: %w", number, err)
		}
	}

	return nil
}

// applyRestartEdges applies three edge records through the store.
func applyRestartEdges(store *metaengine.Store) error {
	for number := 1; number <= 3; number++ {
		event := restartFollowed{From: "root", To: fmt.Sprintf("node-%d", number)}
		rec := record.Record{ID: fmt.Sprintf("edge-%d", number), Type: "restartFollowed"}

		if err := store.ApplyRecord(context.Background(), rec, event); err != nil {
			return fmt.Errorf("apply edge %d: %w", number, err)
		}
	}

	return nil
}

// liveRestartPrimary lives the first life of a persistent primary at path: it
// plans query on a fresh engine, runs fill, then closes the store and the
// database.
func liveRestartPrimary(t *testing.T, path string, query any, fill func(store *metaengine.Store) error) {
	t.Helper()

	primary, db := newSQLiteEngineForPath(path)
	t.Cleanup(func() { _ = db.Close() })

	if !primary.Profile().IsPersistent() {
		t.Fatalf("the primary at %s declares persistence %q, want a persistent engine", path, primary.Profile().Persistence)
	}

	store, err := metaengine.Plan([]metaengine.Engine{primary}, query)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	if err := fill(store); err != nil {
		t.Fatalf("fill the first store: %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close the first store: %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close the first database: %v", err)
	}
}

// reopenedRestartStore lives the second life: a new store over the same file
// with query planned, and a fresh EventLog attached.
func reopenedRestartStore(t *testing.T, path string, query any) *metaengine.Store {
	t.Helper()

	primary, db := newSQLiteEngineForPath(path)
	t.Cleanup(func() { _ = db.Close() })

	store, err := metaengine.Plan([]metaengine.Engine{primary}, query)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { _ = store.Close() })

	metaengine.WithEventLog(store, metaengine.NewEventLog())

	return store
}
