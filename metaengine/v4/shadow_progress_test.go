package metaengine

import (
	"context"
	"errors"
	"strings"
	"testing"
)

var errShadowReadFailed = errors.New("shadow read failed")

// shadowBareEngine is a shadow engine that holds no map backend at all.
type shadowBareEngine struct {
	name string
}

func (engine *shadowBareEngine) Profile() EngineProfile {
	return EngineProfile{
		Name:     engine.name,
		Supports: map[ADT]Complexity{ADTMap: ComplexityO1},
	}
}

func (engine *shadowBareEngine) Close() error { return nil }

// shadowUnreadableEngine is a shadow engine whose map reads always fail.
type shadowUnreadableEngine struct {
	*memoryEngine

	name string
}

// decodeProgressCase is one stored shape of a progress row and the decode it must produce.
type decodeProgressCase struct {
	name    string
	stored  any
	want    ShadowProgress
	errText string
}

func newShadowUnreadableEngine(name string) *shadowUnreadableEngine {
	return &shadowUnreadableEngine{memoryEngine: NewMemoryEngine().(*memoryEngine), name: name}
}

func (engine *shadowUnreadableEngine) Profile() EngineProfile {
	profile := engine.memoryEngine.Profile()
	profile.Name = engine.name

	return profile
}

func (engine *shadowUnreadableEngine) MapGet(_ context.Context, _ string, _ any) (any, bool, error) {
	return nil, false, errShadowReadFailed
}

func TestShadowProgress_NothingRecorded_ReadsTheZeroValue(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	mirror := shadowAddMirror(t, store)
	ctx := context.Background()

	if ShadowProgressCollection != "meta_shadow_progress" {
		t.Fatalf("progress collection = %q, want the reserved name", ShadowProgressCollection)
	}

	progress, err := store.ShadowProgress(ctx, "mirror")
	if err != nil || progress != (ShadowProgress{}) {
		t.Fatalf("progress = %+v, %v; want the zero value", progress, err)
	}

	backend, ok := mirror.(MapBackend)
	if !ok {
		t.Fatal("mirror engine is not a MapBackend")
	}

	if _, found, err := backend.MapGet(ctx, ShadowProgressCollection, shadowProgressKey); err != nil || found {
		t.Fatalf("a fresh shadow holds a progress row (found = %v, err = %v)", found, err)
	}
}

func TestShadowProgress_ReplayAdvancesTheAppliedCounterAndThePosition(t *testing.T) {
	t.Parallel()

	store, _ := arrangeCaughtUpMirror(t)

	assertShadowMarkers(t, store, shadowRecordID(3), "")

	progress, err := store.ShadowProgress(context.Background(), "mirror")
	if err != nil {
		t.Fatalf("ShadowProgress: %v", err)
	}

	if want := (ShadowProgress{RecordID: shadowRecordID(3), Applied: 3}); progress != want {
		t.Fatalf("progress = %+v, want the replay's final record with all 3 jobs counted", progress)
	}

	status, ok := store.ReplicationStatus("mirror")
	if !ok || status.Applied != 3 {
		t.Fatalf("applied = %d, want the 3 replayed events (ok = %v)", status.Applied, ok)
	}

	source := shadowGate{watermark: shadowRecordID(3), atHead: true}

	resumed, err := store.ResumeShadowWhenCaughtUp(context.Background(), "mirror", source.decide)

	assertShadowGateAnswer(t, resumed, err, &source, true, 1)
	assertShadowMarkers(t, store, shadowRecordID(3), shadowRecordID(3))
}

func TestShadowProgress_ReadsTheRowTheApplierRecords(t *testing.T) {
	t.Parallel()

	store, mirror := arrangeCaughtUpMirror(t)

	want := ShadowProgress{RecordID: shadowRecordID(4), Applied: 4}
	if got := recordThenSettle(t, store, shadowEvent(4)); got != want {
		t.Fatalf("progress = %+v, want %+v: the row already counts the job being settled", got, want)
	}

	if got := shadowApplierOf(store, "mirror").appliedCount(); got != want.Applied {
		t.Fatalf("applied counter = %d, want %d once the job settled", got, want.Applied)
	}

	assertProgressRowLivesInItsOwnCollection(t, mirror, want)
	assertProgressIgnoresJobsWithoutRecordID(t, store, want)
}

// recordThenSettle records the progress row of a settling job the way the applier does, then settles it.
func recordThenSettle(t *testing.T, store *Store, event EventInput) ShadowProgress {
	t.Helper()

	applier := shadowApplierOf(store, "mirror")
	job := repJobFor(event)

	if err := applier.recordProgress(context.Background(), job); err != nil {
		t.Fatalf("recordProgress: %v", err)
	}

	progress, err := store.ShadowProgress(context.Background(), "mirror")
	if err != nil {
		t.Fatalf("ShadowProgress: %v", err)
	}

	applier.settled(job)

	return progress
}

// assertProgressRowLivesInItsOwnCollection checks the reserved collection and key of the progress row.
func assertProgressRowLivesInItsOwnCollection(t *testing.T, mirror Engine, want ShadowProgress) {
	t.Helper()

	backend, ok := mirror.(MapBackend)
	if !ok {
		t.Fatal("mirror engine is not a MapBackend")
	}

	ctx := context.Background()

	raw, found, err := backend.MapGet(ctx, ShadowProgressCollection, shadowProgressKey)
	if err != nil || !found {
		t.Fatalf("progress row not found in %s (err = %v)", ShadowProgressCollection, err)
	}

	got, err := decodeShadowProgress(raw)
	if err != nil || got != want {
		t.Fatalf("stored row %#v = %+v, %v; want %+v", raw, got, err, want)
	}

	if _, found, err := backend.MapGet(ctx, "role_items", shadowProgressKey); err != nil || found {
		t.Fatalf("the progress row leaked into a fold collection (found = %v, err = %v)", found, err)
	}
}

// assertProgressIgnoresJobsWithoutRecordID checks that a job carrying no record ID records nothing.
func assertProgressIgnoresJobsWithoutRecordID(t *testing.T, store *Store, want ShadowProgress) {
	t.Helper()

	applier := shadowApplierOf(store, "mirror")

	if err := applier.recordProgress(context.Background(), repJob{eventType: "roleItemCreated"}); err != nil {
		t.Fatalf("recordProgress of a job without record ID: %v", err)
	}

	progress, err := store.ShadowProgress(context.Background(), "mirror")
	if err != nil || progress != want {
		t.Fatalf("progress = %+v, %v; a job without record ID must not move it (want %+v)", progress, err, want)
	}
}

func TestShadowProgress_ResetClearsTheRecordedRow(t *testing.T) {
	t.Parallel()

	store, _ := arrangeCaughtUpMirror(t)

	recordThenSettle(t, store, shadowEvent(4))

	shadowBegin(t, store, "mirror", WithShadowReset())

	progress, err := store.ShadowProgress(context.Background(), "mirror")
	if err != nil || progress != (ShadowProgress{}) {
		t.Fatalf("progress = %+v, %v; a reset shadow has no position", progress, err)
	}
}

func TestShadowProgress_EngineWithoutMapBackend_ReadsTheZeroValue(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	shadowAdd(t, store, &shadowBareEngine{name: "mirror"}, RoleBackup)

	progress, err := store.ShadowProgress(context.Background(), "mirror")
	if err != nil || progress != (ShadowProgress{}) {
		t.Fatalf("progress = %+v, %v; an engine that cannot hold the row has no position", progress, err)
	}
}

func TestShadowProgress_UnreadableRow_IsAnErrorNotAPosition(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	shadowAdd(t, store, newShadowUnreadableEngine("mirror"), RoleBackup)

	_, err := store.ShadowProgress(context.Background(), "mirror")
	if !errors.Is(err, errShadowReadFailed) || !strings.Contains(err.Error(), "metaengine.ShadowProgress(mirror)") {
		t.Fatalf("ShadowProgress = %v, want the engine's read error under the call", err)
	}
}

func TestShadowProgress_CorruptRow_IsAnErrorNotAPosition(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	mirror := shadowAddMirror(t, store)
	backend, ok := mirror.(MapBackend)
	if !ok {
		t.Fatal("mirror engine is not a MapBackend")
	}

	ctx := context.Background()

	if err := backend.MapSet(ctx, ShadowProgressCollection, shadowProgressKey, "{not json"); err != nil {
		t.Fatalf("write the corrupt progress row: %v", err)
	}

	_, err := store.ShadowProgress(ctx, "mirror")
	if err == nil || !strings.Contains(err.Error(), "decode stored progress row") {
		t.Fatalf("ShadowProgress on a corrupt row = %v, want a decode error", err)
	}
}

// decodeShadowProgressCases lists every shape an engine may return for a stored progress row.
func decodeShadowProgressCases() []decodeProgressCase {
	recorded := ShadowProgress{RecordID: shadowRecordID(1), Applied: 3}

	return []decodeProgressCase{
		{name: "json text", stored: `{"record_id":"rec-0001","applied":3}`, want: recorded},
		{name: "json bytes", stored: []byte(`{"record_id":"rec-0001","applied":3}`), want: recorded},
		{name: "parsed map", stored: map[string]any{"record_id": shadowRecordID(1), "applied": 3}, want: recorded},
		{name: "struct", stored: recorded, want: recorded},
		{name: "nil row", stored: nil, want: ShadowProgress{}},
		{name: "undecodable text", stored: "{not json", errText: "decode stored progress row"},
		{name: "wrong field type", stored: map[string]any{"applied": "many"}, errText: "decode stored progress row"},
		{name: "unencodable value", stored: make(chan int), errText: "re-encode stored progress row"},
	}
}

func TestDecodeShadowProgress_RoundTripsEveryStoredShape(t *testing.T) {
	t.Parallel()

	for _, testCase := range decodeShadowProgressCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertDecodeShadowProgress(t, testCase.stored, testCase.want, testCase.errText)
		})
	}
}

// assertDecodeShadowProgress checks the decode of a stored row directly and through its JSON bytes.
func assertDecodeShadowProgress(t *testing.T, stored any, want ShadowProgress, errText string) {
	t.Helper()

	got, err := decodeShadowProgress(stored)

	if errText != "" {
		if err == nil || !strings.Contains(err.Error(), errText) {
			t.Fatalf("decode error = %v, want one that says %q", err, errText)
		}

		return
	}

	if err != nil || got != want {
		t.Fatalf("decode = %+v, %v; want %+v", got, err, want)
	}

	data, err := shadowProgressJSON(stored)
	if err != nil {
		t.Fatalf("shadowProgressJSON: %v", err)
	}

	if again, err := decodeShadowProgress(data); err != nil || again != want {
		t.Fatalf("decode of the encoded row %s = %+v, %v; want %+v", data, again, err, want)
	}
}
