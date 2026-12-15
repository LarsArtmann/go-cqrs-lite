package otelobserver_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/larsartmann/go-cqrs-lite/metaengine/otelobserver/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// histogramPoints returns the data points of a histogram metric, failing
// when the metric was never collected or is not a float64 histogram.
func histogramPoints(
	t *testing.T,
	rm *metricdata.ResourceMetrics,
	name string,
) []metricdata.HistogramDataPoint[float64] {
	t.Helper()

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != name {
				continue
			}

			data, ok := m.Data.(metricdata.Histogram[float64])
			if !ok {
				t.Fatalf("metric %q is %T, want metricdata.Histogram[float64]", name, m.Data)
			}

			return data.DataPoints
		}
	}

	t.Fatalf("metric %q not collected", name)

	return nil
}

// histogramUnit returns the declared unit of a collected metric.
func histogramUnit(t *testing.T, rm *metricdata.ResourceMetrics, name string) string {
	t.Helper()

	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name == name {
				return m.Unit
			}
		}
	}

	t.Fatalf("metric %q not collected", name)

	return ""
}

// matchesAttrs reports whether a data point's attributes contain every
// key/value in want.
func matchesAttrs(
	dp metricdata.HistogramDataPoint[float64],
	want map[string]string,
) bool {
	for k, v := range want {
		got, ok := dp.Attributes.Value(attribute.Key(k))
		if !ok || got.String() != v {
			return false
		}
	}

	return true
}

// pointFor returns the first data point whose attributes match want,
// failing when none does.
func pointFor(
	t *testing.T,
	points []metricdata.HistogramDataPoint[float64],
	want map[string]string,
) metricdata.HistogramDataPoint[float64] {
	t.Helper()

	for _, dp := range points {
		if matchesAttrs(dp, want) {
			return dp
		}
	}

	t.Fatalf("no data point with attributes %v", want)

	return metricdata.HistogramDataPoint[float64]{}
}

// The fold/execute latency histograms record one data point per hook call
// with the documented attribute sets (outcome ok|fail), and the health
// counters keep firing from the same merged hook set.
func TestObserver_HistogramsRecordFoldAndExecute(t *testing.T) {
	t.Parallel()

	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })

	obs, err := otelobserver.New(provider.Meter("cqrs"))
	if err != nil {
		t.Fatal(err)
	}

	hooks := obs.Hooks()

	hooks.OnFold("items", "itemCreated", metaengine.FoldInsert, 5*time.Millisecond, nil)
	hooks.OnFold("items", "itemRemoved", metaengine.FoldRemove, 12*time.Millisecond, errors.New("boom"))
	hooks.OnExecute("items", metaengine.ReadPointLookup, 3*time.Millisecond, nil)
	hooks.OnExecute("items", metaengine.ReadScan, 8*time.Millisecond, errors.New("down"))
	hooks.OnQuarantined("primary", 3, "backend unreachable")

	rm := collect(t, reader)

	if unit := histogramUnit(t, &rm, "cqrs.metaengine.fold"); unit != "ms" {
		t.Fatalf("cqrs.metaengine.fold unit = %q, want ms", unit)
	}

	if unit := histogramUnit(t, &rm, "cqrs.metaengine.execute"); unit != "ms" {
		t.Fatalf("cqrs.metaengine.execute unit = %q, want ms", unit)
	}

	foldPoints := histogramPoints(t, &rm, "cqrs.metaengine.fold")
	if len(foldPoints) != 2 {
		t.Fatalf("cqrs.metaengine.fold has %d data points, want 2", len(foldPoints))
	}

	if got := pointFor(t, foldPoints, map[string]string{
		"collection": "items", "event_type": "itemCreated",
		"kind": "insert", "outcome": "ok",
	}).Sum; got != 5 {
		t.Fatalf("fold(items, itemCreated, insert, ok) sum = %v, want 5", got)
	}

	if got := pointFor(t, foldPoints, map[string]string{
		"collection": "items", "event_type": "itemRemoved",
		"kind": "remove", "outcome": "fail",
	}).Sum; got != 12 {
		t.Fatalf("fold(items, itemRemoved, remove, fail) sum = %v, want 12", got)
	}

	executePoints := histogramPoints(t, &rm, "cqrs.metaengine.execute")
	if len(executePoints) != 2 {
		t.Fatalf("cqrs.metaengine.execute has %d data points, want 2", len(executePoints))
	}

	if got := pointFor(t, executePoints, map[string]string{
		"collection": "items", "pattern": "point_lookup", "outcome": "ok",
	}).Sum; got != 3 {
		t.Fatalf("execute(items, point_lookup, ok) sum = %v, want 3", got)
	}

	if got := pointFor(t, executePoints, map[string]string{
		"collection": "items", "pattern": "scan", "outcome": "fail",
	}).Sum; got != 8 {
		t.Fatalf("execute(items, scan, fail) sum = %v, want 8", got)
	}

	if got := counterValue(t, &rm, "cqrs.metaengine.quarantine.total",
		map[string]string{"engine": "primary"}); got != 1 {
		t.Fatalf("quarantine.total = %d, want 1 (health hooks must survive the merge)", got)
	}
}

// Attach wires the histograms into a real store: one Apply and one
// successful Execute each leave an ok data point on the store's collection.
func TestObserver_HistogramsFireThroughStore(t *testing.T) {
	t.Parallel()

	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })

	store, _, _ := observerTestStore(t)

	if _, err := otelobserver.Attach(store, provider.Meter("cqrs")); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	if err := store.Apply(ctx, "itemCreated", itemCreated{ID: "i1", Name: "n1"}); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Execute(findItem{ID: "i1"}); err != nil {
		t.Fatal(err)
	}

	rm := collect(t, reader)

	pointFor(t, histogramPoints(t, &rm, "cqrs.metaengine.fold"), map[string]string{
		"collection": "items", "event_type": "itemCreated", "outcome": "ok",
	})

	pointFor(t, histogramPoints(t, &rm, "cqrs.metaengine.execute"), map[string]string{
		"collection": "items", "outcome": "ok",
	})
}
