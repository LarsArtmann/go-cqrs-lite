package metaengine

import (
	"context"
	"errors"
	"testing"
)

// TestShadowCompleteness_RecordsAnEngineKeptFromAnEarlierRunMakeAMirrorIncomplete
// is the restart leg of GitHub issue #188: the EventLog is fresh and empty, as
// after a restart, while the primary still holds records from an earlier run.
// The store applied nothing, so only reading the engine can show it.
func TestShadowCompleteness_RecordsAnEngineKeptFromAnEarlierRunMakeAMirrorIncomplete(t *testing.T) {
	t.Parallel()

	store := completeStore(t)
	primary := store.engines[0]
	writeRoleItem(t, primary, "kept-1", "kept from an earlier run")

	shadowAddMirror(t, store)

	assertShadowCompleteness(t, store, "mirror", false)
	assertPromotionRefusedAsIncomplete(t, store, "mirror")

	shadowBegin(t, store, "mirror")
	shadowReplay(t, store, "mirror", shadowJournal(1, 2)...)
	shadowResumeAtHead(t, store, "mirror", shadowRecordID(2))

	assertShadowCompleteness(t, store, "mirror", true)

	if err := store.PromoteEngine(context.Background(), "mirror"); err != nil {
		t.Fatalf("promote the caught-up mirror: %v", err)
	}
}

// TestShadowCompleteness_AnUnanswerableEngineAloneCountsAsEmpty pins the
// allowance for collections without a bounded read (a set here): when no
// active engine can answer, the engine counts as empty.
func TestShadowCompleteness_AnUnanswerableEngineAloneCountsAsEmpty(t *testing.T) {
	t.Parallel()

	store := setStore(t)
	addRoleTag(t, store.engines[0])

	shadowAddMirror(t, store)

	assertShadowCompleteness(t, store, "mirror", true)
}

// TestShadowCompleteness_CombiningTheEnginesAnswers pins how the durable leg
// combines the active engines' answers: the allowance for an engine that
// cannot answer ends where another engine gave a definite answer.
func TestShadowCompleteness_CombiningTheEnginesAnswers(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		holdings []recordHolding
		empty    bool
	}{
		{name: "no active engine", empty: true},
		{name: "every engine was read, none holds a record", holdings: []recordHolding{holdingNone}, empty: true},
		{name: "an engine holds a record", holdings: []recordHolding{holdingNone, holdingSome}, empty: false},
		{name: "a read failed", holdings: []recordHolding{holdingNone, holdingUnreadable}, empty: false},
		{name: "only engines that cannot answer", holdings: []recordHolding{holdingUnanswerable}, empty: true},
		{
			name:     "an engine that cannot answer beside one that answered",
			holdings: []recordHolding{holdingNone, holdingUnanswerable},
			empty:    false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := nothingHeld(tc.holdings); got != tc.empty {
				t.Fatalf("nothingHeld(%v) = %v, want %v", tc.holdings, got, tc.empty)
			}
		})
	}
}

// TestShadowCompleteness_AFailedReadProvesNothing checks that an engine whose
// read fails is not taken for an empty one, even when it is the only engine.
func TestShadowCompleteness_AFailedReadProvesNothing(t *testing.T) {
	t.Parallel()

	primary := &unreadableEngine{memoryEngine: NewMemoryEngine().(*memoryEngine), name: "primary"}

	store, err := Plan([]Engine{primary}, roleItemQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { shadowCloseStore(t, store) })

	shadowAddMirror(t, store)

	assertShadowCompleteness(t, store, "mirror", false)
	assertPromotionRefusedAsIncomplete(t, store, "mirror")
}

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

// unreadableEngine is an engine whose row reads fail.
type unreadableEngine struct {
	*memoryEngine

	name string
}

func (engine *unreadableEngine) Profile() EngineProfile {
	profile := engine.memoryEngine.Profile()
	profile.Name = engine.name

	return profile
}

func (engine *unreadableEngine) MapScan(
	context.Context,
	string,
	func(item any) bool,
	func(a, b any) int,
	any,
	int,
) (ScanResult, error) {
	return ScanResult{}, errors.New("disk unreadable")
}

// setStore plans only the role_tags set on one memory engine.
func setStore(t *testing.T) *Store {
	t.Helper()

	store, err := Plan([]Engine{NewMemoryEngine()}, roleTagQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { shadowCloseStore(t, store) })

	return store
}

// addRoleTag puts one member into the role_tags set of engine, outside the store.
func addRoleTag(t *testing.T, eng Engine) {
	t.Helper()

	members, ok := eng.(SetBackend)
	if !ok {
		t.Fatalf("engine %s is not a SetBackend", eng.Profile().Name)
	}

	if err := members.SetAdd(context.Background(), "role_tags", "kept"); err != nil {
		t.Fatalf("SetAdd: %v", err)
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
