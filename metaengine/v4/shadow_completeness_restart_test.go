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

// restartItemsQuery is the one collection of the restart scenario.
func restartItemsQuery() metaengine.QueryDecl[restartFindItem, restartItem] {
	return metaengine.Query[restartFindItem, restartItem](
		"restart_items",
		metaengine.OnRecord(restartItemCreated{}, func(_ record.Record, e restartItemCreated) (string, restartItem) {
			return e.ID, restartItem{Name: e.Name}
		}),
	)
}

// TestShadowCompleteness_ReopenedPrimaryMakesAReaddedMirrorIncomplete is the
// restart leg of GitHub issue #188 on a persistent engine: the primary keeps
// its records across the restart, the new store starts with a fresh EventLog,
// and a mirror added there starts incomplete and is refused promotion.
func TestShadowCompleteness_ReopenedPrimaryMakesAReaddedMirrorIncomplete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "primary.sqlite")

	applyRestartRecords(t, path)

	store := reopenedRestartStore(t, path)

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

// applyRestartRecords lives the first life of the primary at path: it applies
// three records, then closes the store and the database.
func applyRestartRecords(t *testing.T, path string) {
	t.Helper()

	primary, db := newSQLiteEngineForPath(path)

	store, err := metaengine.Plan([]metaengine.Engine{primary}, restartItemsQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	for number := 1; number <= 3; number++ {
		event := restartItemCreated{ID: fmt.Sprintf("item-%d", number), Name: fmt.Sprintf("n%d", number)}
		rec := record.Record{ID: fmt.Sprintf("rec-%d", number), Type: "restartItemCreated"}

		if err := store.ApplyRecord(context.Background(), rec, event); err != nil {
			t.Fatalf("apply record %d: %v", number, err)
		}
	}

	if err := store.Close(); err != nil {
		t.Fatalf("close the first store: %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close the first database: %v", err)
	}
}

// reopenedRestartStore lives the second life: a new store over the same file,
// with a fresh EventLog attached.
func reopenedRestartStore(t *testing.T, path string) *metaengine.Store {
	t.Helper()

	primary, db := newSQLiteEngineForPath(path)
	t.Cleanup(func() { _ = db.Close() })

	store, err := metaengine.Plan([]metaengine.Engine{primary}, restartItemsQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { _ = store.Close() })

	metaengine.WithEventLog(store, metaengine.NewEventLog())

	return store
}
