package decider_test

import (
	"math"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

// pointerState is the adversarial shape for cache isolation: a POINTER state
// carrying reference-bearing fields. Before the codec-cloned Get (owner
// ruling 2026-11-08, brutal-episode7 B1), concurrent Get-and-mutate on one
// entry data-raced on the shared instance.
type pointerState struct {
	Items []string
	Tags  map[string]int
}

func TestStateCache_GetIsolatesCallers(t *testing.T) {
	t.Parallel()

	cache := decider.NewStateCache[*pointerState](10)
	ref := id.NewStreamRef("Order", id.NewStreamID())

	cache.Put(ref, &pointerState{
		Items: []string{"a", "b"},
		Tags:  map[string]int{"x": 1},
	}, event.Version(3))

	first, _, ok := cache.Get(ref)
	if !ok {
		t.Fatal("expected hit after Put")
	}

	first.Items[0] = "MUTATED"
	first.Tags["x"] = 999
	first.Items = append(first.Items, "grown")

	second, _, ok := cache.Get(ref)
	if !ok {
		t.Fatal("expected second hit")
	}

	if second.Items[0] != "a" || len(second.Items) != 2 {
		t.Errorf("cached Items aliased the caller's mutation: %v", second.Items)
	}

	if second.Tags["x"] != 1 {
		t.Errorf("cached Tags aliased the caller's mutation: %v", second.Tags)
	}
}

func TestStateCache_UncloneableStateFallsBackToMiss(t *testing.T) {
	t.Parallel()

	cache := decider.NewStateCache[uncloneableState](10)
	ref := id.NewStreamRef("Fn", id.NewStreamID())

	cache.Put(ref, uncloneableState{Fn: func() {}}, event.Version(1))

	if _, _, ok := cache.Get(ref); ok {
		t.Fatal("uncloneable state must miss, never return a shared instance")
	}

	// The entry is dropped, not retried forever.
	if _, _, ok := cache.Get(ref); ok {
		t.Fatal("uncloneable entry must be invalidated after the first miss")
	}
}

type uncloneableState struct {
	Fn func()
}

// TestStateCache_ConcurrentGetMutateNoRace pins the B1 fix: many goroutines
// Get the same entry and mutate their result. Under -race this fails on the
// pre-fix shared-instance Get (verified by the episode-7 audit).
func TestStateCache_ConcurrentGetMutateNoRace(t *testing.T) {
	t.Parallel()

	cache := decider.NewStateCache[*pointerState](4)
	ref := id.NewStreamRef("Hot", id.NewStreamID())

	cache.Put(ref, &pointerState{
		Items: make([]string, 8),
		Tags:  map[string]int{"n": 0},
	}, event.Version(1))

	var wg sync.WaitGroup

	for i := range 32 {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			state, version, ok := cache.Get(ref)
			if !ok {
				t.Error("unexpected miss under load")

				return
			}

			state.Items[0] = "writer"
			state.Tags["n"] = i
			_ = version
		}(i)
	}

	wg.Wait()
}

// TestStateCache_PutIsolatesCacheFromCaller pins the intake side of the
// clone contract (audit finding 2026-11-09): the caller keeps a reference
// to the state it hands over — LoadRef returns the very instance it Put —
// so mutating it after Put must never poison the cached entry or the
// states later callers receive.
func TestStateCache_PutIsolatesCacheFromCaller(t *testing.T) {
	cache := decider.NewStateCache[*pointerState](8)
	ref := id.NewStreamRef("Put", id.NewStreamID())

	state := &pointerState{Items: []string{"journal-true"}, Tags: map[string]int{"n": 1}}
	cache.Put(ref, state, event.Version(1))

	// Caller mutates its own instance afterwards.
	state.Items[0] = "mutated"
	state.Tags["n"] = 99

	got, version, ok := cache.Get(ref)
	if !ok {
		t.Fatal("expected hit after Put")
	}

	if got.Items[0] != "journal-true" || got.Tags["n"] != 1 {
		t.Fatalf("cache was poisoned by caller mutation: items=%v tags=%v", got.Items, got.Tags)
	}

	if version != event.Version(1) {
		t.Fatalf("version: want 1, got %d", version)
	}
}

// partyState is the shape from issue #209: a folded state that holds a
// time.Time.
type partyState struct {
	Name     string
	OpenedAt time.Time
}

// partyOpenedAt is a fixed instant with a nanosecond fraction. The clone
// codec writes such a time as a float64 of epoch seconds, which resolves
// about 240 ns at this epoch, and reads it back in the machine's local zone.
func partyOpenedAt() time.Time {
	return time.Date(2026, 12, 18, 19, 45, 11, 43159273, time.UTC)
}

func partyDecider(opened time.Time) decider.Decider[partyState] {
	return decider.Decider[partyState]{
		Apply: func(state partyState, evt event.Event) (partyState, error) {
			if evt.Type() == "PartyOpened" {
				return partyState{Name: "Acme", OpenedAt: opened}, nil
			}

			return state, nil
		},
	}
}

// TestStateCache_TimeStateIsNotCached pins issue #209. The clone codec
// writes a time with a nanosecond fraction as a float64 of epoch seconds and
// reads it back in the machine's local zone. Before the fix Put cached that
// altered clone and Get answered a hit with a different instant in a
// different zone, and no call reported it. A clone that differs from its
// original is refused: the stream is not cached and the journal stays the
// source of truth.
func TestStateCache_TimeStateIsNotCached(t *testing.T) {
	t.Parallel()

	cache := decider.NewStateCache[partyState](10)
	ref := id.NewStreamRef("Party", id.NewStreamID())

	cache.Put(ref, partyState{Name: "Acme", OpenedAt: partyOpenedAt()}, event.Version(1))

	got, version, ok := cache.Get(ref)
	if ok {
		t.Fatalf("a state holding time.Time must not be cached: hit at version %d with OpenedAt %s",
			version, got.OpenedAt)
	}
}

// TestRepository_StateCache_TimeStateAgreesAcrossReads pins the consumer
// symptom of issue #209: two reads of one stream returned two different
// facts about the same field. The first Load folds from the journal, the
// second used to answer from the cache with OpenedAt cut by a few hundred
// nanoseconds and moved into the local zone.
func TestRepository_StateCache_TimeStateAgreesAcrossReads(t *testing.T) {
	t.Parallel()

	opened := partyOpenedAt()
	store := eventtest.NewFakeStore()

	repo, err := decider.NewRepository(
		store, eventtest.NewFakeBus(), partyDecider(opened),
		decider.WithStateCache[partyState](decider.NewStateCache[partyState](10)),
	)
	if err != nil {
		t.Fatalf("NewRepository: %v", err)
	}

	ref := id.NewStreamRef("Party", id.NewStreamID())
	evt, err := event.NewEvent(event.Type("PartyOpened"), ref.ID, "Party", 1, []byte("{}"))
	if err != nil {
		t.Fatalf("NewEvent: %v", err)
	}

	if err := store.AppendBatch(t.Context(), ref, []event.Event{evt}); err != nil {
		t.Fatalf("AppendBatch: %v", err)
	}

	want := partyState{Name: "Acme", OpenedAt: opened}

	first, version, err := repo.LoadRef(t.Context(), ref)
	if err != nil {
		t.Fatalf("LoadRef (first): %v", err)
	}

	if version != 1 || first != want {
		t.Fatalf("first read = {%s %s} v%d, want {%s %s} v1",
			first.Name, first.OpenedAt, version, want.Name, want.OpenedAt)
	}

	second, _, err := repo.LoadRef(t.Context(), ref)
	if err != nil {
		t.Fatalf("LoadRef (second): %v", err)
	}

	if second != want {
		t.Fatalf("second read returned a different state: OpenedAt %s, want %s (off by %s)",
			second.OpenedAt, want.OpenedAt, second.OpenedAt.Sub(want.OpenedAt))
	}
}

// TestStateCache_InstantStateIsCached shows the way out of the time.Time
// rule: event.Instant is an integer nanosecond count on the wire, so a
// moment kept in it survives the clone and the state stays cacheable.
func TestStateCache_InstantStateIsCached(t *testing.T) {
	t.Parallel()

	type instantState struct {
		Name     string
		OpenedAt event.Instant
	}

	cache := decider.NewStateCache[instantState](10)
	ref := id.NewStreamRef("Party", id.NewStreamID())
	want := instantState{Name: "Acme", OpenedAt: event.NewInstant(partyOpenedAt())}

	cache.Put(ref, want, event.Version(1))

	got, version, ok := cache.Get(ref)
	if !ok {
		t.Fatal("a state holding event.Instant must be cached, got a miss")
	}

	if version != 1 || got != want {
		t.Fatalf("cached = {%s %s} v%d, want {%s %s} v1",
			got.Name, got.OpenedAt, version, want.Name, want.OpenedAt)
	}
}

// cachedShape runs one shape as a subtest: the state must be cached and
// come back indistinguishable from what went in.
func cachedShape[State any](t *testing.T, shape string, state State) {
	t.Helper()

	t.Run(shape, func(t *testing.T) {
		cache := decider.NewStateCache[State](4)
		ref := id.NewStreamRef("Shape", id.NewStreamID())

		cache.Put(ref, state, event.Version(7))

		got, version, ok := cache.Get(ref)
		if !ok {
			t.Fatal("a state that survives the clone must be cached, got a miss")
		}

		if version != event.Version(7) {
			t.Errorf("version = %d, want 7", version)
		}

		if !reflect.DeepEqual(got, state) {
			t.Errorf("cached state differs from the original: got %#v, want %#v", got, state)
		}
	})
}

// refusedShape runs one shape as a subtest: the cache must decline the
// state, so no later Get can hand out a state that differs from the fold.
func refusedShape[State any](t *testing.T, shape string, state State) {
	t.Helper()

	t.Run(shape, func(t *testing.T) {
		cache := decider.NewStateCache[State](4)
		ref := id.NewStreamRef("Shape", id.NewStreamID())

		cache.Put(ref, state, event.Version(7))

		if got, _, ok := cache.Get(ref); ok {
			t.Fatalf("a state the clone changes must not be cached, got a hit with %#v", got)
		}
	})
}

// TestStateCache_CloneComparisonKeepsLosslessShapesCacheable guards the
// other side of the lossy-clone rule: the comparison in cloneState must not
// turn an ordinary data-only state into a permanent miss. nil and empty
// collections, pointers (shared or not), nested values, event.Instant and
// branded IDs all come back from the CBOR round trip unchanged.
func TestStateCache_CloneComparisonKeepsLosslessShapesCacheable(t *testing.T) {
	t.Parallel()

	type item struct {
		Key   string
		Count int64
	}

	shared := &item{Key: "shared"}

	cachedShape(t, "scalars", struct {
		Name   string
		Count  int
		Big    uint64
		Ratio  float64
		Flag   bool
		Signed int8
	}{Name: "Acme", Count: -3, Big: math.MaxUint64, Ratio: 1.5, Flag: true, Signed: -2})
	cachedShape(t, "nil and empty collections", struct {
		Nil       []string
		Empty     []string
		NilMap    map[string]int
		EmptyMap  map[string]int
		NilBytes  []byte
		ZeroBytes []byte
		Array     [2]int64
	}{Empty: []string{}, EmptyMap: map[string]int{}, ZeroBytes: []byte{}, Array: [2]int64{1, -2}})
	cachedShape(t, "pointers, shared and nil", struct {
		A     *item
		B     *item
		Nil   *item
		ByMap map[string]*item
	}{A: shared, B: shared, ByMap: map[string]*item{"k": shared}})
	cachedShape(t, "nested values", struct {
		Items []item
		Index map[string][]item
	}{
		Items: []item{{Key: "a", Count: 1}},
		Index: map[string][]item{"a": {{Key: "b"}}},
	})
	cachedShape(t, "event.Instant and branded IDs", struct {
		At    event.Instant
		Wall  event.WallTime
		Owner id.StreamID
	}{
		At:    event.NewInstant(time.Now()),
		Wall:  event.WallTime{Hour: 9, Minute: 30, Location: "Europe/Berlin"},
		Owner: id.NewStreamID(),
	})
}

// TestStateCache_CloneComparisonRefusesChangedShapes lists what the clone
// changes besides a time.Time. Each of these used to be cached and served
// back as a different value than the fold produced, without any error.
func TestStateCache_CloneComparisonRefusesChangedShapes(t *testing.T) {
	t.Parallel()

	type unexportedState struct {
		hidden int
		Shown  int
	}

	refusedShape(t, "time.Time", struct{ At time.Time }{At: partyOpenedAt()})
	refusedShape(t, "time.Time from time.Now()", struct{ At time.Time }{At: time.Now()})
	// An any field comes back with its dynamic type widened: an int as an
	// int64, a struct as a map[string]any.
	refusedShape(t, "any field holding an int", struct{ V any }{V: 1})
	// An unexported field is invisible to the codec and comes back zero.
	refusedShape(t, "unexported field", unexportedState{hidden: 5, Shown: 5})
	// NaN never compares equal to itself, so the comparison cannot tell a
	// preserved NaN from a lost one: the state is refused, which costs the
	// hit and never the truth.
	refusedShape(t, "NaN", struct{ Ratio float64 }{Ratio: math.NaN()})
}
