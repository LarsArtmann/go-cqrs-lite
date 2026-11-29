package metaengine_test

import (
	"context"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// orAggEngine stands in for a SQL engine: every aggregate interface is
// implemented, but none of them receives OR groups, so like the real engines
// it would answer over all rows of the collection.
type orAggEngine struct {
	metaengine.Engine // the memory engine: ScanBackend for the in-Go path

	aggCalls atomic.Int32
}

func (e *orAggEngine) MapSet(c context.Context, col string, key, value any) error {
	return e.Engine.(metaengine.MapBackend).MapSet(c, col, key, value) //nolint:wrapcheck
}

func (e *orAggEngine) MapGet(c context.Context, col string, key any) (any, bool, error) {
	return e.Engine.(metaengine.MapBackend).MapGet(c, col, key)
}

func (e *orAggEngine) MapDelete(c context.Context, col string, key any) error {
	return e.Engine.(metaengine.MapBackend).MapDelete(c, col, key) //nolint:wrapcheck
}

func (e *orAggEngine) MapScan(
	c context.Context,
	col string,
	filterFn func(item any) bool,
	sortFunc func(a, b any) int,
	cursor any,
	limit int,
) (metaengine.ScanResult, error) {
	return e.Engine.(metaengine.ScanBackend).MapScan(c, col, filterFn, sortFunc, cursor, limit)
}

func (e *orAggEngine) Aggregate(
	_ context.Context, _ string, _ metaengine.AggregateFn, column string, _ []metaengine.FilterSpec,
) (float64, error) {
	e.aggCalls.Add(1)

	return map[string]float64{"": 3, "Price": 60, "Priority": 6}[column], nil
}

func (e *orAggEngine) DistinctValues(
	_ context.Context, _, _ string, _ []metaengine.FilterSpec,
) ([]any, error) {
	e.aggCalls.Add(1)

	return []any{"open", "archived"}, nil
}

func (e *orAggEngine) GroupedAggregate(
	_ context.Context, _ string, _ metaengine.AggregateFn, _, _ string, _ []metaengine.FilterSpec,
) (map[string]float64, error) {
	e.aggCalls.Add(1)

	return map[string]float64{"open": 2, "archived": 1}, nil
}

func (e *orAggEngine) MultiAggregate(
	_ context.Context, _ string, specs []metaengine.AggregateSpec, _ []metaengine.FilterSpec,
) (map[string]float64, error) {
	e.aggCalls.Add(1)

	return map[string]float64{specs[0].AliasOr(): 60}, nil
}

func (e *orAggEngine) MultiGroupedAggregate(
	_ context.Context, _ string, _ []metaengine.AggregateSpec, _ string, _ []metaengine.FilterSpec,
) ([]metaengine.GroupedAggregateRow, error) {
	e.aggCalls.Add(1)

	return []metaengine.GroupedAggregateRow{{Group: "open", Values: map[string]float64{"sum": 60}}}, nil
}

func (e *orAggEngine) ExplainScanQuery(
	_ context.Context, _ string, _ metaengine.ExplainOptions,
) (string, []any) {
	return "SELECT 1", nil
}

var (
	_ metaengine.AggregateReader             = (*orAggEngine)(nil)
	_ metaengine.DistinctReader              = (*orAggEngine)(nil)
	_ metaengine.GroupedAggregateReader      = (*orAggEngine)(nil)
	_ metaengine.MultiAggregateReader        = (*orAggEngine)(nil)
	_ metaengine.MultiGroupedAggregateReader = (*orAggEngine)(nil)
	_ metaengine.ExplainableScan             = (*orAggEngine)(nil)
)

// orAggNoScanEngine offers every aggregate interface but no closure scan.
type orAggNoScanEngine struct {
	*recordingAggregateEngine
}

// TestTypedReader_AggregateWithOrGroupsWithoutClosureScanRejected pins that
// an engine which can neither take OR groups nor scan with a closure gets no
// query at all: the call fails with a classified Rejection, not a wrong number.
func TestTypedReader_AggregateWithOrGroupsWithoutClosureScanRejected(t *testing.T) {
	t.Parallel()

	eng := &orAggNoScanEngine{recordingAggregateEngine: &recordingAggregateEngine{fakeEngine: &fakeEngine{
		profile: metaengine.EngineProfile{
			Name: "agg-only",
			Supports: map[metaengine.ADT]metaengine.Complexity{
				metaengine.ADTMap: metaengine.ComplexityO1,
			},
		},
	}}}

	store, err := metaengine.Plan([]metaengine.Engine{eng}, findTaskQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { _ = store.Close() })

	reader := metaengine.NewReader[FindTaskResult](store, "find_task")
	orOpen := metaengine.WithOr(metaengine.FilterSpec{Column: "Status", Op: metaengine.FilterEq, Value: "open"})

	for name, call := range aggregateCalls(reader) {
		err := call(context.Background(), []metaengine.ScanOption{orOpen}...)
		if err == nil || !strings.Contains(err.Error(), "OR groups") {
			t.Errorf("%s with OR groups on a scan-less engine: err = %v, want an OR-groups rejection", name, err)
		}

		if got := errorfamily.Classify(err); got != errorfamily.Rejection {
			t.Errorf("%s: error family = %v, want Rejection", name, got)
		}
	}

	if n := eng.calls.Load(); n != 0 {
		t.Errorf("engine was called %d times", n)
	}
}

// TestTypedReader_AggregateWithOrGroupsHonoured pins that no aggregate entry
// point pushes a call carrying WithOr groups to the engine: the engine sees
// only the AND filters and would aggregate over excluded rows.
func TestTypedReader_AggregateWithOrGroupsHonoured(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	eng := &orAggEngine{Engine: metaengine.NewMemoryEngine()}
	sqlLike, err := metaengine.Plan([]metaengine.Engine{eng}, aggItemQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { _ = sqlLike.Close() })

	mem, err := metaengine.Plan([]metaengine.Engine{metaengine.NewMemoryEngine()}, aggItemQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { _ = mem.Close() })

	items := []aggItem{
		{ID: "a", Status: "open", Price: 10},
		{ID: "b", Status: "open", Price: 20},
		{ID: "c", Status: "archived", Price: 30},
	}

	for _, item := range items {
		if err := sqlLike.Apply(ctx, "aggItem", item); err != nil {
			t.Fatalf("Apply %s: %v", item.ID, err)
		}

		if err := mem.Apply(ctx, "aggItem", item); err != nil {
			t.Fatalf("Apply %s: %v", item.ID, err)
		}
	}

	onSQL := metaengine.NewReader[aggItem](sqlLike, "agg_items")
	onMem := metaengine.NewReader[aggItem](mem, "agg_items")

	// Selects two of the three rows; the engines above answer 3 / 60.
	orOpen := metaengine.WithOr(
		metaengine.FilterSpec{Column: "Status", Op: metaengine.FilterEq, Value: "open"},
		metaengine.FilterSpec{Column: "Price", Op: metaengine.FilterEq, Value: float64(10)},
	)

	type result struct {
		scalar float64
		dist   []any
		groups map[string]float64
		rows   []metaengine.GroupedAggregateRow
	}

	run := func(r *metaengine.TypedReader[aggItem]) (result, error) {
		var out result

		n, err := r.Count(ctx, orOpen)
		if err != nil {
			return out, err
		}

		out.scalar = float64(n)

		var got float64

		for _, fn := range []struct {
			name string
			call func(context.Context, string, ...metaengine.ScanOption) (float64, error)
			want float64
		}{
			{"Sum", r.Sum, 30},
			{"Min", r.Min, 10},
			{"Max", r.Max, 20},
			{"Avg", r.Avg, 15},
		} {
			if got, err = fn.call(ctx, "Price", orOpen); err != nil {
				return out, err
			}

			if got != fn.want {
				t.Errorf("%T.%s with OR groups = %v, want %v", r, fn.name, got, fn.want)
			}
		}

		if out.dist, err = r.Distinct(ctx, "Status", orOpen); err != nil {
			return out, err
		}

		if out.groups, err = r.GroupedCount(ctx, "Status", orOpen); err != nil {
			return out, err
		}

		specs := []metaengine.AggregateSpec{{Fn: metaengine.AggregateSum, Column: "Price", Alias: "sum"}}

		multi, err := r.MultiAggregate(ctx, specs, orOpen)
		if err != nil {
			return out, err
		}

		out.rows = []metaengine.GroupedAggregateRow{{Group: "sum", Values: multi}}

		if out.rows, err = r.MultiGroupedAggregate(ctx, specs, "Status", orOpen); err != nil {
			return out, err
		}

		return out, nil
	}

	gotSQL, err := run(onSQL)
	if err != nil {
		t.Fatalf("aggregate engine with OR groups: %v", err)
	}

	gotMem, err := run(onMem)
	if err != nil {
		t.Fatalf("memory engine with OR groups: %v", err)
	}

	if gotSQL.scalar != 2 {
		t.Errorf("Count with OR groups = %v on an aggregate engine, want 2 (memory: %v)", gotSQL.scalar, gotMem.scalar)
	}

	if !slices.Equal(gotSQL.dist, gotMem.dist) || len(gotSQL.dist) != 1 {
		t.Errorf("Distinct with OR groups = %v, want %v", gotSQL.dist, gotMem.dist)
	}

	if !maps.Equal(gotSQL.groups, gotMem.groups) || !maps.Equal(gotSQL.groups, map[string]float64{"open": 2}) {
		t.Errorf("GroupedCount with OR groups = %v, want %v", gotSQL.groups, gotMem.groups)
	}

	if len(gotSQL.rows) != 1 || gotSQL.rows[0].Group != "open" || gotSQL.rows[0].Values["sum"] != 30 {
		t.Errorf("MultiGroupedAggregate with OR groups = %+v, want one open group summing 30", gotSQL.rows)
	}

	if n := eng.aggCalls.Load(); n != 0 {
		t.Errorf("engine aggregate interfaces were called %d times although OR groups were present", n)
	}

	// Without OR groups the pushdown is still taken (the engines answer 3 / 60).
	n, err := onSQL.Count(ctx)
	if err != nil || n != 3 {
		t.Errorf("Count without OR groups = %d, %v; want 3 from the pushed-down engine", n, err)
	}

	if sql, _ := onSQL.Explain(ctx, orOpen); !strings.Contains(sql, "evaluated in Go") {
		t.Errorf("Explain with OR groups = %q, want it to say the scan runs in Go", sql)
	}
}
