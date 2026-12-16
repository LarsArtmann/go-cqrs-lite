package metaengine

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// shadowGateEngine is a shadow engine whose write transactions wait for its gate and ignore ctx like a stuck driver.
type shadowGateEngine struct {
	*memoryEngine

	name        string
	gate        chan struct{}
	entered     chan struct{}
	enteredOnce sync.Once
	releaseOnce sync.Once
}

func newShadowGateEngine(name string) *shadowGateEngine {
	return &shadowGateEngine{
		memoryEngine: NewMemoryEngine().(*memoryEngine),
		name:         name,
		gate:         make(chan struct{}),
		entered:      make(chan struct{}),
	}
}

func (engine *shadowGateEngine) Profile() EngineProfile {
	profile := engine.memoryEngine.Profile()
	profile.Name = engine.name

	return profile
}

func (engine *shadowGateEngine) RunInTx(ctx context.Context, fn func(context.Context) error) error {
	engine.enteredOnce.Do(func() { close(engine.entered) })
	<-engine.gate

	return engine.memoryEngine.RunInTx(ctx, fn)
}

// release opens the gate once, letting every blocked and later write through.
func (engine *shadowGateEngine) release() {
	engine.releaseOnce.Do(func() { close(engine.gate) })
}

// shadowKeyFailingEngine is a shadow engine that refuses every write of its blocked key until healed.
type shadowKeyFailingEngine struct {
	*memoryEngine

	name    string
	blocked string
}

func newShadowKeyFailingEngine(name, blocked string) *shadowKeyFailingEngine {
	return &shadowKeyFailingEngine{
		memoryEngine: NewMemoryEngine().(*memoryEngine),
		name:         name,
		blocked:      blocked,
	}
}

func (engine *shadowKeyFailingEngine) Profile() EngineProfile {
	profile := engine.memoryEngine.Profile()
	profile.Name = engine.name

	return profile
}

func (engine *shadowKeyFailingEngine) MapSet(
	ctx context.Context,
	collection string,
	key any,
	value any,
) error {
	if key == engine.blocked {
		return errors.New("shadow disk full")
	}

	return engine.memoryEngine.MapSet(ctx, collection, key, value)
}

// heal lifts the write refusal.
func (engine *shadowKeyFailingEngine) heal() { engine.blocked = "" }

// shadowUnresettableEngine is a map-backed shadow engine that cannot drop its materialized state.
type shadowUnresettableEngine struct {
	Engine

	backend MapBackend
	name    string
}

func newShadowUnresettableEngine(name string) *shadowUnresettableEngine {
	inner := NewMemoryEngine()

	return &shadowUnresettableEngine{Engine: inner, backend: inner.(MapBackend), name: name}
}

func (engine *shadowUnresettableEngine) Profile() EngineProfile {
	profile := engine.Engine.Profile()
	profile.Name = engine.name

	return profile
}

func (engine *shadowUnresettableEngine) MapSet(
	ctx context.Context,
	collection string,
	key any,
	value any,
) error {
	return engine.backend.MapSet(ctx, collection, key, value)
}

func (engine *shadowUnresettableEngine) MapGet(
	ctx context.Context,
	collection string,
	key any,
) (any, bool, error) {
	return engine.backend.MapGet(ctx, collection, key)
}

func (engine *shadowUnresettableEngine) MapDelete(ctx context.Context, collection string, key any) error {
	return engine.backend.MapDelete(ctx, collection, key)
}

// assertShadowState fails when the mirror is not in the given replication lifecycle state.
func assertShadowState(t *testing.T, store *Store, want ShadowState) {
	t.Helper()

	if got := shadowStateOf(store, "mirror"); got != want {
		t.Fatalf("shadow is %s, want %s", got, want)
	}
}

// arrangeGatedShadow returns a store whose gated shadow has its first write in flight and four jobs queued behind it.
func arrangeGatedShadow(t *testing.T) (*Store, *shadowGateEngine, *replicator) {
	t.Helper()

	store := shadowStore(t)
	gated := newShadowGateEngine("gated")
	shadowAdd(t, store, gated, RoleBackup)
	t.Cleanup(gated.release)

	shadowApply(t, store, shadowJournal(1, 5)...)

	select {
	case <-gated.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the shadow applier never reached its write")
	}

	return store, gated, shadowApplierOf(store, "gated")
}

// shadowWaitStale fails the test unless the named shadow goes stale within the deadline.
func shadowWaitStale(t *testing.T, store *Store, name string) {
	t.Helper()

	if !waitFor(t, 30*time.Second, func() bool {
		status, _ := store.ReplicationStatus(name)

		return status.Stale
	}) {
		t.Fatalf("shadow %q never went stale", name)
	}
}

// arrangeStaleMirror returns a store whose mirror went stale on its first replicated write.
func arrangeStaleMirror(t *testing.T) (*Store, *shadowKeyFailingEngine) {
	t.Helper()

	store := shadowStore(t)
	mirror := newShadowKeyFailingEngine("mirror", "item-1")
	shadowAdd(t, store, mirror, RoleBackup)
	shadowApply(t, store, shadowEvent(1))
	shadowWaitStale(t, store, "mirror")

	return store, mirror
}

// beginStaleCatchUp begins the catch-up of the stale mirror and checks that the halt is lifted.
func beginStaleCatchUp(t *testing.T, store *Store) {
	t.Helper()

	shadowBegin(t, store, "mirror")
	assertShadowState(t, store, ShadowCatchingUp)

	if status, _ := store.ReplicationStatus("mirror"); status.Stale {
		t.Fatalf("status = %+v, the begun catch-up must replace the halted replicator", status)
	}
}

func TestShadowState_FollowsTheCatchUpLifecycle(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	shadowAddMirror(t, store)
	ctx := context.Background()

	assertShadowState(t, store, ShadowReplicating)

	shadowBegin(t, store, "mirror")
	assertShadowState(t, store, ShadowCatchingUp)

	if err := store.ResumeShadow(ctx, "mirror", shadowRecordID(1)); err != nil {
		t.Fatalf("ResumeShadow: %v", err)
	}

	assertShadowState(t, store, ShadowReplicating)

	_, err := store.ReplayShadow(ctx, "mirror", []EventInput{shadowEvent(2)})
	if !errors.Is(err, ErrShadowNotSuspended) || !strings.Contains(err.Error(), string(ShadowReplicating)) {
		t.Fatalf("replay on a live shadow = %v, want a refusal that names the %s state", err, ShadowReplicating)
	}
}

func TestShadowState_FailedShadowIsStaleAndNotPromotable(t *testing.T) {
	t.Parallel()

	store, _ := arrangeStaleMirror(t)

	assertShadowState(t, store, ShadowStale)

	status, ok := store.ReplicationStatus("mirror")
	if !ok || !status.Stale {
		t.Fatalf("status = %+v, want the failed shadow reported stale", status)
	}

	err := store.PromoteEngine(context.Background(), "mirror")
	if err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("PromoteEngine on a stale shadow = %v, want a refusal that names the stale state", err)
	}

	if role, _ := store.EngineRole("mirror"); role != RoleBackup {
		t.Fatalf("role = %s, a refused promotion must leave the shadow in its role", role)
	}
}

func TestShadowState_CatchingUpShadowIsNotPromotable(t *testing.T) {
	t.Parallel()

	store, _ := arrangeStaleMirror(t)
	beginStaleCatchUp(t, store)

	err := store.PromoteEngine(context.Background(), "mirror")
	if err == nil || !strings.Contains(err.Error(), "catching up") {
		t.Fatalf("PromoteEngine on a catching-up shadow = %v, want a refusal that names the catching-up state", err)
	}

	if role, _ := store.EngineRole("mirror"); role != RoleBackup {
		t.Fatalf("role = %s, a refused promotion must leave the shadow in its role", role)
	}
}

func TestShadowState_StaleShadowRecoversThroughCatchUp(t *testing.T) {
	t.Parallel()

	store, mirror := arrangeStaleMirror(t)

	beginStaleCatchUp(t, store)

	shadowApply(t, store, shadowJournal(2, 2)...)
	mirror.heal()
	shadowReplay(t, store, "mirror", shadowJournal(1, 3)...)

	// The store keeps no EventLog, so only the at-head gate proves that the
	// catch-up reached the head and completes the mirror.
	shadowResumeAtHead(t, store, "mirror", shadowRecordID(3))
	assertShadowCompleteness(t, store, "mirror", true)

	assertShadowState(t, store, ShadowReplicating)
	assertShadowMirrorMatchesPrimary(t, store)
	assertShadowMirrorRowsEqual(t, store, shadowItemIDs(3)...)

	if err := store.PromoteEngine(context.Background(), "mirror"); err != nil {
		t.Fatalf("promote the caught-up shadow: %v", err)
	}

	if role, _ := store.EngineRole("mirror"); role != RoleActive {
		t.Fatalf("role = %s, want %s", role, RoleActive)
	}
}
