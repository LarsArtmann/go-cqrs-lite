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

// TestShadowCompleteness_AnUnanswerableCollectionCountsByTheEnginesPersistence
// pins both sides of a collection without a bounded read (a set here) on the
// only active engine: on a volatile engine, which lost everything at process
// exit, it counts as empty; on a persistent engine it counts as holding
// records, so the mirror is incomplete and is refused promotion.
func TestShadowCompleteness_AnUnanswerableCollectionCountsByTheEnginesPersistence(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		persistent bool
		complete   bool
	}{
		{name: "volatile engine", complete: true},
		{name: "persistent engine", persistent: true, complete: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := setStoreOn(t, persistenceDeclared(tc.persistent))
			addRoleTag(t, store.engines[0])

			shadowAddMirror(t, store)

			assertShadowCompleteness(t, store, "mirror", tc.complete)

			if !tc.complete {
				assertPromotionRefusedAsIncomplete(t, store, "mirror")
			}
		})
	}
}

// TestShadowCompleteness_AnEngineAnswerFollowsItsPersistence pins the
// per-engine answer of the durable leg: a collection without a bounded read
// counts as empty on a volatile engine and as holding records on a persistent
// one, whatever else the engine holds.
func TestShadowCompleteness_AnEngineAnswerFollowsItsPersistence(t *testing.T) {
	t.Parallel()

	for _, tc := range persistenceProbeCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			eng := persistenceDeclared(tc.persistent)
			if tc.write != nil {
				if err := tc.write(context.Background(), eng); err != nil {
					t.Fatalf("write the record: %v", err)
				}
			}

			probe := recordProbe{engine: eng, collections: tc.collections}

			if got := probe.recordHolding(context.Background()); got != tc.want {
				t.Fatalf("recordHolding = %d, want %d", got, tc.want)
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

// persistenceEngine is a memory engine that declares itself persistent on
// request, like a file-backed engine whose collections cannot be read cheaply.
type persistenceEngine struct {
	*memoryEngine

	persistent bool
}

func (engine *persistenceEngine) Profile() EngineProfile {
	profile := engine.memoryEngine.Profile()

	if engine.persistent {
		profile.Persistence = PersistencePersistent
	}

	return profile
}

// persistenceDeclared returns a memory engine whose profile declares the given persistence.
func persistenceDeclared(persistent bool) Engine {
	return &persistenceEngine{memoryEngine: NewMemoryEngine().(*memoryEngine), persistent: persistent}
}

// setStoreOn plans only the role_tags set on the given engine.
func setStoreOn(t *testing.T, primary Engine) *Store {
	t.Helper()

	store, err := Plan([]Engine{primary}, roleTagQuery())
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

// probeCase is one per-engine answer of the durable leg.
type probeCase struct {
	name        string
	persistent  bool
	collections []plannedCollection
	write       func(ctx context.Context, eng Engine) error
	want        recordHolding
}

// persistenceProbeCases lists how an engine answers by its declared persistence.
func persistenceProbeCases() []probeCase {
	tags := plannedCollection{name: "probe_tags", adt: ADTSet}
	items := plannedCollection{name: "probe_items", adt: ADTMap}

	return []probeCase{
		{
			name:        "volatile engine",
			collections: []plannedCollection{tags},
			want:        holdingNone,
		},
		{
			name:        "persistent engine",
			persistent:  true,
			collections: []plannedCollection{tags},
			want:        holdingUnanswerable,
		},
		{
			name:        "persistent engine beside an empty readable collection",
			persistent:  true,
			collections: []plannedCollection{items, tags},
			want:        holdingUnanswerable,
		},
		{
			name:        "volatile engine holding a record it can read",
			collections: []plannedCollection{tags, items},
			write:       writeProbeItem,
			want:        holdingSome,
		},
	}
}
