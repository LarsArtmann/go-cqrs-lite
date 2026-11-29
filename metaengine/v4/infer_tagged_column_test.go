package metaengine_test

import (
	"context"
	"slices"
	"testing"
	"time"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// The view's json tags differ from its Go field names, as they do in most
// models: engines address the stored document, so auto-inferred columns must
// be the json names.
type taggedCreated struct {
	ID        string
	Status    string
	Score     int
	CreatedAt time.Time
}

type taggedView struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	Score     int       `json:"score"`
	CreatedAt time.Time `json:"created_at"`
}

type listTagged struct {
	Status   string
	MinScore int
}

type taggedList struct {
	Items []taggedView
}

func taggedQuery() metaengine.QueryDecl[listTagged, taggedList] {
	return metaengine.Query[listTagged, taggedList]("tagged_items",
		metaengine.Infer(taggedCreated{}),
	)
}

// capturingScanEngine records what a raw-scan engine is asked to filter and
// sort on; its map side is the memory engine's.
type capturingScanEngine struct {
	*orAggEngine

	filters []metaengine.FilterSpec
	sort    *metaengine.SortSpec
}

func (e *capturingScanEngine) ScanRawValues(
	_ context.Context, _ string, filters []metaengine.FilterSpec, sort *metaengine.SortSpec, _ any, _ int,
) (metaengine.RawScanResult, error) {
	e.filters, e.sort = filters, sort

	return metaengine.RawScanResult{}, nil
}

// TestInfer_TaggedColumnsUseJSONNames runs one auto-inferred query (filter
// on two fields, sort on the timestamp) and checks the columns handed to the
// engine: they address the stored JSON document, so they must be the json
// names. The memory engine must still filter and sort correctly on structs.
func TestInfer_TaggedColumnsUseJSONNames(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	events := []taggedCreated{
		{ID: "1", Status: "open", Score: 1, CreatedAt: base},
		{ID: "2", Status: "open", Score: 5, CreatedAt: base.Add(time.Hour)},
		{ID: "3", Status: "open", Score: 9, CreatedAt: base.Add(2 * time.Hour)},
		{ID: "4", Status: "done", Score: 9, CreatedAt: base.Add(3 * time.Hour)},
	}
	want := []string{"3", "2"}

	execute := func(t *testing.T, store *metaengine.Store) []string {
		t.Helper()

		ctx := context.Background()
		for _, e := range events {
			if err := store.Apply(ctx, "taggedCreated", e); err != nil {
				t.Fatalf("Apply %s: %v", e.ID, err)
			}
		}

		got, err := metaengine.ExecuteTyped[listTagged, taggedList](ctx, store, listTagged{Status: "open", MinScore: 5})
		if err != nil {
			t.Fatalf("ExecuteTyped: %v", err)
		}

		ids := make([]string, 0, len(got.Items))
		for _, item := range got.Items {
			ids = append(ids, item.ID)
		}

		return ids
	}

	t.Run("memory", func(t *testing.T) {
		if ids := execute(t, mustPlanFromMemory(t, taggedQuery())); !slices.Equal(ids, want) {
			t.Errorf("ids = %v, want %v", ids, want)
		}
	})

	t.Run("engine_columns", func(t *testing.T) {
		eng := &capturingScanEngine{orAggEngine: &orAggEngine{Engine: metaengine.NewMemoryEngine()}}

		store, err := metaengine.Plan([]metaengine.Engine{eng}, taggedQuery())
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}

		t.Cleanup(func() { _ = store.Close() })

		execute(t, store)

		wantFilters := []metaengine.FilterSpec{
			{Column: "status", Op: metaengine.FilterEq, Value: "open"},
			{Column: "score", Op: metaengine.FilterGe, Value: 5},
		}
		if !slices.EqualFunc(eng.filters, wantFilters, func(a, b metaengine.FilterSpec) bool {
			return a.Column == b.Column && a.Op == b.Op && a.Value == b.Value
		}) {
			t.Errorf("engine filters = %+v, want %+v", eng.filters, wantFilters)
		}

		if eng.sort == nil || eng.sort.Column != "created_at" || !eng.sort.Desc {
			t.Errorf("engine sort = %+v, want created_at DESC", eng.sort)
		}
	})
}
