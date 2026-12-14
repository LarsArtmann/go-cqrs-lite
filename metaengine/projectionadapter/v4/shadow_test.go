package projectionadapter_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

const shadowReplayedEvents = 3

// shadowMirrorEngine is a map-only test engine with a profile name of its own.
type shadowMirrorEngine struct {
	mu   sync.Mutex
	name string
	rows map[string]map[any]any
}

// shadowReplayFixture holds a store whose empty mirror catches up behind a primary that ate the history.
type shadowReplayFixture struct {
	adapter *projectionadapter.Adapter
	store   *metaengine.Store
	mirror  *shadowMirrorEngine
	history []event.Event
	items   []benchItem
}

func newShadowMirrorEngine(name string) *shadowMirrorEngine {
	return &shadowMirrorEngine{name: name, rows: make(map[string]map[any]any)}
}

func (engine *shadowMirrorEngine) Profile() metaengine.EngineProfile {
	return metaengine.EngineProfile{
		Name:     engine.name,
		Supports: map[metaengine.ADT]metaengine.Complexity{metaengine.ADTMap: metaengine.ComplexityO1},
	}
}

func (engine *shadowMirrorEngine) Close() error { return nil }

func (engine *shadowMirrorEngine) MapSet(
	_ context.Context,
	collection string,
	key any,
	value any,
) error {
	engine.mu.Lock()
	defer engine.mu.Unlock()

	if engine.rows[collection] == nil {
		engine.rows[collection] = make(map[any]any)
	}

	engine.rows[collection][key] = value

	return nil
}

func (engine *shadowMirrorEngine) MapGet(_ context.Context, collection string, key any) (any, bool, error) {
	engine.mu.Lock()
	defer engine.mu.Unlock()

	value, found := engine.rows[collection][key]

	return value, found, nil
}

func (engine *shadowMirrorEngine) MapDelete(_ context.Context, collection string, key any) error {
	engine.mu.Lock()
	defer engine.mu.Unlock()

	delete(engine.rows[collection], key)

	return nil
}

// count returns the number of rows the engine holds in a collection.
func (engine *shadowMirrorEngine) count(collection string) int {
	engine.mu.Lock()
	defer engine.mu.Unlock()

	return len(engine.rows[collection])
}

// shadowAdapterStore plans the item query on a memory primary and wraps the store with the decoder.
func shadowAdapterStore(t *testing.T, decoder projectionadapter.PayloadDecoder) (
	*projectionadapter.Adapter,
	*metaengine.Store,
) {
	t.Helper()

	store, err := metaengine.Plan([]metaengine.Engine{metaengine.NewMemoryEngine()}, itemQuery())
	if err != nil {
		t.Fatalf("metaengine.Plan: %v", err)
	}

	t.Cleanup(func() { _ = store.Close() })

	return projectionadapter.New("items", store, decoder), store
}

// shadowHistory builds recorded item events the adapter can handle and replay, with the items they carry.
func shadowHistory(t *testing.T, count int) ([]event.Event, []benchItem) {
	t.Helper()

	events := make([]event.Event, 0, count)
	items := make([]benchItem, 0, count)

	for number := 1; number <= count; number++ {
		item := benchItem{ID: fmt.Sprintf("item-%d", number), Name: fmt.Sprintf("name %d", number)}
		events = append(events, makeEvent(t, "benchItem", item))
		items = append(items, item)
	}

	return events, items
}

// addShadowMirror registers the mirror engine as a RoleBackup shadow on the store.
func addShadowMirror(t *testing.T, store *metaengine.Store, mirror *shadowMirrorEngine) {
	t.Helper()

	role := metaengine.WithEngineRole(metaengine.RoleBackup)

	if err := store.AddEngine(context.Background(), mirror, role); err != nil {
		t.Fatalf("AddEngine: %v", err)
	}
}

// arrangeMirrorBehindPrimary feeds the history to the primary, then re-adds an empty mirror and suspends it.
func arrangeMirrorBehindPrimary(t *testing.T, decoder projectionadapter.PayloadDecoder) shadowReplayFixture {
	t.Helper()

	adapter, store := shadowAdapterStore(t, decoder)
	history, items := shadowHistory(t, shadowReplayedEvents)

	for _, evt := range history {
		if err := adapter.Handle(context.Background(), evt); err != nil {
			t.Fatalf("Handle: %v", err)
		}
	}

	mirror := newShadowMirrorEngine("mirror")
	addShadowMirror(t, store, mirror)

	if err := store.BeginShadowCatchUp(context.Background(), "mirror"); err != nil {
		t.Fatalf("BeginShadowCatchUp: %v", err)
	}

	return shadowReplayFixture{
		adapter: adapter, store: store, mirror: mirror, history: history, items: items,
	}
}

// assertMirrorAnswersPrimary fails when the mirror's answer differs from the primary's.
func assertMirrorAnswersPrimary(t *testing.T, fixture shadowReplayFixture) {
	t.Helper()

	ctx := context.Background()

	for _, item := range fixture.items {
		primary, err := fixture.store.Execute(findItem{ID: item.ID})
		if err != nil {
			t.Fatalf("primary read %s: %v", item.ID, err)
		}

		mirror, err := fixture.store.ExecuteQueryOn(ctx, "mirror", findItem{ID: item.ID})
		if err != nil {
			t.Fatalf("mirror read %s: %v", item.ID, err)
		}

		if mirror != primary {
			t.Fatalf("item %s: mirror = %v, primary = %v", item.ID, mirror, primary)
		}
	}
}

// assertLiveShadowRefusal asserts the refusal of a replay beside a running applier.
func assertLiveShadowRefusal(t *testing.T, applied int, err error, mirror *shadowMirrorEngine) {
	t.Helper()

	if applied != 0 {
		t.Fatalf("applied = %d, want 0", applied)
	}

	if !errors.Is(err, metaengine.ErrShadowNotSuspended) {
		t.Fatalf("ReplayShadow beside a live applier = %v, want ErrShadowNotSuspended", err)
	}

	if !strings.Contains(err.Error(), `projectionadapter: replay into shadow "mirror":`) {
		t.Fatalf("error = %q, want the adapter's context around the store's refusal", err)
	}

	if got := errorfamily.Code(err); got != "metaengine.shadow_not_suspended" {
		t.Fatalf("code = %q, want the store's code through the adapter's wrapping", got)
	}

	if got := mirror.count("find-item"); got != 0 {
		t.Fatalf("the refused replay wrote %d rows", got)
	}
}

func TestReplayShadow_AppliesEventsIntoTheShadowAndReturnsTheCount(t *testing.T) {
	t.Parallel()

	fixture := arrangeMirrorBehindPrimary(t, decodeBenchItem)

	applied, err := fixture.adapter.ReplayShadow(context.Background(), "mirror", fixture.history)
	if err != nil {
		t.Fatalf("ReplayShadow: %v", err)
	}

	if applied != len(fixture.history) {
		t.Fatalf("applied = %d, want %d", applied, len(fixture.history))
	}

	if got := fixture.mirror.count("find-item"); got != len(fixture.history) {
		t.Fatalf("mirror holds %d rows, want %d", got, len(fixture.history))
	}

	assertMirrorAnswersPrimary(t, fixture)
}

func TestReplayShadow_BypassesThePrimary(t *testing.T) {
	t.Parallel()

	fixture := arrangeMirrorBehindPrimary(t, decodeBenchItem)
	ctx := context.Background()

	replayed := benchItem{ID: "replay-only", Name: "replayed"}

	applied, err := fixture.adapter.ReplayShadow(ctx, "mirror", []event.Event{makeEvent(t, "benchItem", replayed)})
	if err != nil || applied != 1 {
		t.Fatalf("ReplayShadow = %d, %v; want 1, nil", applied, err)
	}

	mirror, err := fixture.store.ExecuteQueryOn(ctx, "mirror", findItem{ID: replayed.ID})
	if err != nil || mirror != any(replayed) {
		t.Fatalf("mirror answer = %v, %v; want the replayed row", mirror, err)
	}

	primary, err := fixture.store.Execute(findItem{ID: replayed.ID})
	if err != nil || primary != nil {
		t.Fatalf("primary answer = %v, %v; the replay must bypass the primary", primary, err)
	}
}

func TestReplayShadow_RefusesAShadowThatIsNotCatchingUp(t *testing.T) {
	t.Parallel()

	adapter, store := shadowAdapterStore(t, decodeBenchItem)
	mirror := newShadowMirrorEngine("mirror")
	addShadowMirror(t, store, mirror)

	history, _ := shadowHistory(t, 2)

	applied, err := adapter.ReplayShadow(context.Background(), "mirror", history)

	assertLiveShadowRefusal(t, applied, err, mirror)
}

func TestReplayShadow_EmptySliceAppliesNothing(t *testing.T) {
	t.Parallel()

	decoder := func(string, []byte) (any, error) {
		t.Error("the decoder ran for an empty replay")

		return nil, errors.New("nothing to decode")
	}

	adapter, store := shadowAdapterStore(t, decoder)
	addShadowMirror(t, store, newShadowMirrorEngine("mirror"))

	applied, err := adapter.ReplayShadow(context.Background(), "mirror", nil)
	if err != nil || applied != 0 {
		t.Fatalf("ReplayShadow of no events = %d, %v; want 0, nil", applied, err)
	}
}

func TestReplayShadow_DecodeFailureSurfacesUnchanged(t *testing.T) {
	t.Parallel()

	decoderErr := errors.New("simulated decode failure")
	decoder := func(string, []byte) (any, error) { return nil, decoderErr }

	fixture := arrangeMirrorBehindPrimary(t, decoder)
	history, _ := shadowHistory(t, 2)

	applied, err := fixture.adapter.ReplayShadow(context.Background(), "mirror", history)
	if applied != 0 || !errors.Is(err, decoderErr) {
		t.Fatalf("ReplayShadow = %d, %v; want 0 and the decoder error", applied, err)
	}

	if got := errorfamily.Code(err); got != "projectionadapter.decode_payload" {
		t.Fatalf("code = %q, want the decode code", got)
	}

	if got := errorfamily.Classify(err); got != errorfamily.Corruption {
		t.Fatalf("family = %v, want the decoded-payload corruption family", got)
	}

	if got := fixture.mirror.count("find-item"); got != 0 {
		t.Fatalf("the failed replay wrote %d rows", got)
	}
}

func TestReplayShadow_UnsupportedSentinelIsBranchable(t *testing.T) {
	t.Parallel()

	unsupported := fmt.Errorf("fallback: %w", projectionadapter.ErrShadowReplayUnsupported)

	if !errors.Is(unsupported, projectionadapter.ErrShadowReplayUnsupported) {
		t.Fatalf("wrapped = %v, want it to match the sentinel through errors.Is", unsupported)
	}

	if got := errorfamily.Code(unsupported); got != "projectionadapter.shadow_replay_unsupported" {
		t.Fatalf("code = %q, want the shadow replay code", got)
	}

	if got := errorfamily.Classify(unsupported); got != errorfamily.Rejection {
		t.Fatalf("family = %v, want a rejection: retrying cannot make the linked store replay", got)
	}

	if errorfamily.Classify(unsupported).IsRetryable() {
		t.Fatal("an unsupported shadow replay must not look retryable")
	}
}
