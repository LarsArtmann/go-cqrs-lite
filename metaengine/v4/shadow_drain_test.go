package metaengine

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

const shadowDrainJobs = 40

func TestDrainShadows_WithoutShadows_ReturnsAtOnce(t *testing.T) {
	t.Parallel()

	if err := shadowStore(t).DrainShadows(context.Background()); err != nil {
		t.Fatalf("DrainShadows without shadows: %v", err)
	}
}

func TestDrainShadows_ReturnsAfterInFlightWorkSettled(t *testing.T) {
	t.Parallel()

	store, gated, applier := arrangeGatedShadow(t)
	done := startShadowDrain(store, context.Background())

	assertDrainStillWaiting(t, done)

	gated.release()

	if err := shadowAwait(t, done); err != nil {
		t.Fatalf("DrainShadows: %v", err)
	}

	assertShadowApplierExited(t, applier)
	assertMirrorRows(t, gated, 5)
}

// assertDrainStillWaiting fails when DrainShadows returned while the gated write was still in flight.
func assertDrainStillWaiting(t *testing.T, done <-chan error) {
	t.Helper()

	select {
	case err := <-done:
		t.Fatalf("DrainShadows returned while a write was in flight: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestDrainShadows_SettlesEveryRoleAndEndsLiveReplication(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	ctx := context.Background()

	mirror := shadowAddMirror(t, store)
	migrating := renamed("migrating")
	shadowAdd(t, store, migrating, RoleMigration)
	shadowApply(t, store, shadowJournal(1, shadowDrainJobs)...)

	if err := store.DrainShadows(ctx); err != nil {
		t.Fatalf("DrainShadows: %v", err)
	}

	assertMirrorRows(t, mirror, shadowDrainJobs)
	assertMirrorRows(t, migrating, shadowDrainJobs)

	status, ok := store.ReplicationStatus("mirror")
	if !ok || status.Applied != shadowDrainJobs || status.Stale {
		t.Fatalf("status = %+v, want every accepted job applied and nothing stale", status)
	}

	assertNoShadowTakesLiveJobsAfterDrain(t, store, mirror)
}

// assertNoShadowTakesLiveJobsAfterDrain checks that the drained mirror ignores a later live event.
func assertNoShadowTakesLiveJobsAfterDrain(t *testing.T, store *Store, mirror Engine) {
	t.Helper()

	shadowApply(t, store, shadowEvent(shadowDrainJobs+1))

	if err := store.DrainShadows(context.Background()); err != nil {
		t.Fatalf("second DrainShadows: %v", err)
	}

	assertMirrorRows(t, mirror, shadowDrainJobs)
}

func TestDrainShadows_HonorsTheContextWhileAWriteIsInFlight(t *testing.T) {
	t.Parallel()

	store, gated, applier := arrangeGatedShadow(t)
	drainCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := startShadowDrain(store, drainCtx)

	assertDrainStillWaiting(t, done)

	cancel()

	err := shadowAwait(t, done)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "metaengine.DrainShadows: gated") {
		t.Fatalf("DrainShadows = %v, want the context error under the shadow's name", err)
	}

	gated.release()
	assertShadowApplierSettles(t, applier)
	assertMirrorRows(t, gated, 5)
}

func TestDrainShadows_ReportsAStaleShadow(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	mirror := shadowAddMirror(t, store)
	broken := &failingShadowEngine{memoryEngine: NewMemoryEngine().(*memoryEngine), name: "broken"}
	shadowAdd(t, store, broken, RoleBackup)
	shadowApply(t, store, shadowJournal(1, 3)...)

	shadowWaitStale(t, store, "broken")

	err := store.DrainShadows(context.Background())
	if err == nil || !strings.Contains(err.Error(), "metaengine.DrainShadows: broken") {
		t.Fatalf("DrainShadows = %v, want the stale shadow reported", err)
	}

	assertMirrorRows(t, mirror, 3)
}

// startShadowDrain runs DrainShadows in the background and returns the channel that delivers its error.
func startShadowDrain(store *Store, ctx context.Context) <-chan error {
	done := make(chan error, 1)

	go func() { done <- store.DrainShadows(ctx) }()

	return done
}

// assertShadowApplierSettles waits until the replicator goroutine exited.
func assertShadowApplierSettles(t *testing.T, applier *replicator) {
	t.Helper()

	select {
	case <-applier.doneCh:
	case <-time.After(10 * time.Second):
		t.Fatalf("replicator %q did not settle", applier.name)
	}
}
