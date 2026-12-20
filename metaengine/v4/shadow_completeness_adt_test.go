package metaengine

import (
	"context"
	"errors"
	"testing"
)

// TestShadowCompleteness_BoundedReadsSeeTheRecordsOfEveryReadableADT checks the
// durable leg ADT by ADT on an engine that holds every kind of record: the
// read is empty before the record and sees it after.
func TestShadowCompleteness_BoundedReadsSeeTheRecordsOfEveryReadableADT(t *testing.T) {
	t.Parallel()

	for _, kind := range readableRecordKinds() {
		t.Run(string(kind.collection.adt), func(t *testing.T) {
			assertRecordProbe(t, kind, true)
		})
	}
}

// TestShadowCompleteness_CollectionsWithoutABoundedReadStayUnanswerable checks
// that no ADT the durable leg cannot read is mistaken for an empty one.
func TestShadowCompleteness_CollectionsWithoutABoundedReadStayUnanswerable(t *testing.T) {
	t.Parallel()

	for _, kind := range unreadableRecordKinds() {
		t.Run(string(kind.collection.adt), func(t *testing.T) {
			assertRecordProbe(t, kind, false)
		})
	}
}

// recordKind is one collection ADT with the write that puts a record on a memory engine.
type recordKind struct {
	collection plannedCollection
	write      func(ctx context.Context, eng Engine) error
}

// readableRecordKinds lists the collections the durable leg reads, each under its own name.
func readableRecordKinds() []recordKind {
	return []recordKind{
		{collection: plannedCollection{name: "probe_items", adt: ADTMap}, write: writeProbeItem},
		{collection: plannedCollection{name: "probe_sorted", adt: ADTSortedMap}, write: writeProbeSorted},
		{collection: plannedCollection{name: "probe_counts", adt: ADTCounter}, write: writeProbeCount},
		{collection: plannedCollection{name: "probe_log", adt: ADTLog}, write: writeProbeLog},
		{collection: plannedCollection{name: "probe_vectors", adt: ADTVector}, write: writeProbeVector},
	}
}

// unreadableRecordKinds lists collections whose capability offers no bounded read.
func unreadableRecordKinds() []recordKind {
	return []recordKind{
		{collection: plannedCollection{name: "probe_tags", adt: ADTSet}, write: writeProbeTag},
		{collection: plannedCollection{name: "probe_graph", adt: ADTGraph}, write: writeProbeEdge},
		{collection: plannedCollection{name: "probe_multi", adt: ADTMultimap}, write: writeProbeMulti},
	}
}

func writeProbeItem(ctx context.Context, eng Engine) error {
	return eng.(MapBackend).MapSet(ctx, "probe_items", "item-1", roleItem{Name: "n1"})
}

func writeProbeSorted(ctx context.Context, eng Engine) error {
	return eng.(MapBackend).MapSet(ctx, "probe_sorted", "item-1", roleItem{Name: "n1"})
}

func writeProbeCount(ctx context.Context, eng Engine) error {
	return eng.(CounterBackend).CounterIncrement(ctx, "probe_counts", Delta{"created": 1})
}

func writeProbeLog(ctx context.Context, eng Engine) error {
	return eng.(LogBackend).LogAppend(ctx, "probe_log", "entry")
}

func writeProbeVector(ctx context.Context, eng Engine) error {
	return eng.(VectorBackend).VectorInsert(ctx, "probe_vectors", Embedding{ID: "v1", Values: []float32{1, 0}})
}

func writeProbeTag(ctx context.Context, eng Engine) error {
	return eng.(SetBackend).SetAdd(ctx, "probe_tags", "member")
}

func writeProbeEdge(ctx context.Context, eng Engine) error {
	return eng.(graphBackend).GraphAddEdge(ctx, "probe_graph", Edge{From: "a", To: "b"})
}

func writeProbeMulti(ctx context.Context, eng Engine) error {
	return eng.(MultimapBackend).MultiAdd(ctx, "probe_multi", "key", "value")
}

// assertRecordProbe writes one record of the kind on a fresh memory engine and
// checks what the durable leg reads: nothing before the write, then the record
// for a readable ADT and errRecordProbeUnsupported throughout otherwise.
func assertRecordProbe(t *testing.T, kind recordKind, readable bool) {
	t.Helper()

	ctx := context.Background()
	eng := NewMemoryEngine()

	holds, err := collectionHoldsRecord(ctx, eng, kind.collection)
	assertProbeAnswer(t, kind, readable, false, holds, err)

	if err := kind.write(ctx, eng); err != nil {
		t.Fatalf("write the record of %s: %v", kind.collection.name, err)
	}

	holds, err = collectionHoldsRecord(ctx, eng, kind.collection)
	assertProbeAnswer(t, kind, readable, readable, holds, err)
}

// assertProbeAnswer fails unless a readable ADT answered wantHolds without an
// error and any other ADT answered errRecordProbeUnsupported, whatever it holds.
func assertProbeAnswer(
	t *testing.T,
	kind recordKind,
	readable, wantHolds bool,
	holds bool,
	err error,
) {
	t.Helper()

	if !readable {
		if !errors.Is(err, errRecordProbeUnsupported) {
			t.Fatalf("%s: answered %v, %v; want %v", kind.collection.name, holds, err, errRecordProbeUnsupported)
		}

		return
	}

	if err != nil || holds != wantHolds {
		t.Fatalf("%s: answered %v, %v; want %v, nil", kind.collection.name, holds, err, wantHolds)
	}
}
