package metaengine

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestBeginShadowCatchUp_CatchesUpAShadowThatMissedRecords(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name          string
		opts          []ShadowCatchUpOption
		ghostSurvives bool
	}{
		{name: "replays from the last position", ghostSurvives: true},
		{name: "WithShadowReset empties the shadow first", opts: []ShadowCatchUpOption{WithShadowReset()}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			runShadowCatchUp(t, testCase.opts, testCase.ghostSurvives)
		})
	}
}

// runShadowCatchUp catches a mirror up that missed the primary's history and checks its answers.
func runShadowCatchUp(t *testing.T, opts []ShadowCatchUpOption, ghostSurvives bool) {
	t.Helper()

	store, mirror := arrangeMissedMirror(t)

	shadowBegin(t, store, "mirror", opts...)

	rowsAfterBegin := 0
	if ghostSurvives {
		rowsAfterBegin = 2
	}

	assertSuspendedShadowDropsLiveJobs(t, store, mirror, rowsAfterBegin)
	finishShadowCatchUp(t, store)
	assertShadowMirrorRowsEqual(t, store, shadowItemIDs(5)...)

	if ghostSurvives {
		assertUnknownRowSurvived(t, store)

		return
	}

	assertShadowMirrorMatchesPrimary(t, store)
	assertShadowMirrorRowsEqual(t, store, append(shadowItemIDs(5), "ghost")...)
}

// assertUnknownRowSurvived checks that the mirror still answers with its row of unknown origin.
func assertUnknownRowSurvived(t *testing.T, store *Store) {
	t.Helper()

	answer, err := store.ExecuteQueryOn(context.Background(), "mirror", roleFindItem{ID: "ghost"})
	if err != nil || answer != any(roleItem{Name: "only-on-mirror"}) {
		t.Fatalf("mirror answer = %v, %v; without a reset the row of unknown origin survives", answer, err)
	}
}

// arrangeMissedMirror returns a store whose mirror was re-added empty behind a primary that holds records.
func arrangeMissedMirror(t *testing.T) (*Store, Engine) {
	t.Helper()

	store := shadowStore(t)

	shadowApply(t, store, shadowJournal(1, 3)...)

	mirror := shadowAddMirror(t, store)

	shadowApply(t, store, shadowEvent(4))
	shadowWaitRows(t, mirror, 1)

	backend, ok := mirror.(MapBackend)
	if !ok {
		t.Fatal("mirror engine is not a MapBackend")
	}

	ghost := roleItem{Name: "only-on-mirror"}
	if err := backend.MapSet(context.Background(), "role_items", "ghost", ghost); err != nil {
		t.Fatalf("write the mirror's row of unknown origin: %v", err)
	}

	return store, mirror
}

// assertSuspendedShadowDropsLiveJobs checks the catching-up state and that a live event is dropped.
func assertSuspendedShadowDropsLiveJobs(t *testing.T, store *Store, mirror Engine, wantRows int) {
	t.Helper()

	assertShadowState(t, store, ShadowCatchingUp)

	if got := mirrorRows(t, mirror, "role_items"); got != wantRows {
		t.Fatalf("shadow holds %d rows, want %d", got, wantRows)
	}

	shadowApply(t, store, shadowEvent(5))

	if got := mirrorRows(t, mirror, "role_items"); got != wantRows {
		t.Fatalf("a live job reached the suspended shadow: %d rows, want %d", got, wantRows)
	}
}

// finishShadowCatchUp replays the whole journal into the mirror and resumes it at head.
func finishShadowCatchUp(t *testing.T, store *Store) {
	t.Helper()

	if replayed := shadowReplay(t, store, "mirror", shadowJournal(1, 5)...); replayed != 5 {
		t.Fatalf("replayed %d events, want 5", replayed)
	}

	resumed, err := store.ResumeShadowWhenCaughtUp(context.Background(), "mirror", func() (string, bool, error) {
		return shadowRecordID(5), true, nil
	})
	if err != nil || !resumed {
		t.Fatalf("resume at head = %v, %v; want true, nil", resumed, err)
	}

	assertShadowState(t, store, ShadowReplicating)
}

func TestBeginShadowCatchUp_ReturnsOnlyAfterTheOldApplierExited(t *testing.T) {
	t.Parallel()

	store, gated, old := arrangeGatedShadow(t)
	ctx := context.Background()

	done := shadowStartCatchUp(store, ctx)

	select {
	case err := <-done:
		t.Fatalf("BeginShadowCatchUp returned while a write was in flight: %v", err)
	case <-time.After(200 * time.Millisecond):
	}

	gated.release()

	if err := shadowAwait(t, done); err != nil {
		t.Fatalf("BeginShadowCatchUp: %v", err)
	}

	assertShadowApplierExited(t, old)

	if got := mirrorRows(t, gated, "role_items"); got != 5 {
		t.Fatalf("shadow holds %d rows, want the 5 its old applier settled first", got)
	}
}

func TestBeginShadowCatchUp_HonorsContextCancellation(t *testing.T) {
	t.Parallel()

	store, gated, old := arrangeGatedShadow(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := shadowStartCatchUp(store, ctx)
	cancel()

	err := shadowAwait(t, done)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("BeginShadowCatchUp = %v, want the context error", err)
	}

	if !strings.Contains(err.Error(), "metaengine.BeginShadowCatchUp(gated)") {
		t.Fatalf("error = %q, want it to name the waiting call", err)
	}

	gated.release()

	select {
	case <-old.doneCh:
	case <-time.After(10 * time.Second):
		t.Fatal("the halted old applier never exited once its write could proceed")
	}

	if got := shadowStateOf(store, "gated"); got != ShadowStale {
		t.Fatalf("shadow is %s, want the cancelled begin to leave the shadow loudly stale", got)
	}

	status, ok := store.ReplicationStatus("gated")
	if !ok || !status.Stale || status.LastError == "" {
		t.Fatalf("status = %+v, want the cancelled begin reported stale with its error", status)
	}
}

// shadowStartCatchUp runs BeginShadowCatchUp on the gated shadow in the background.
func shadowStartCatchUp(store *Store, ctx context.Context) <-chan error {
	done := make(chan error, 1)

	go func() { done <- store.BeginShadowCatchUp(ctx, "gated") }()

	return done
}

// shadowAwait waits for a store call started in the background and returns its error.
func shadowAwait(t *testing.T, done <-chan error) error {
	t.Helper()

	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("the background store call did not return")

		return nil
	}
}

// assertShadowApplierExited fails when the replicator goroutine still runs.
func assertShadowApplierExited(t *testing.T, applier *replicator) {
	t.Helper()

	select {
	case <-applier.doneCh:
	default:
		t.Fatalf("replicator %q still runs", applier.name)
	}
}

func TestBeginShadowCatchUp_UnknownShadow_ErrShadowUnknown(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	shadowAddMirror(t, store)
	ctx := context.Background()

	cases := []struct{ name, engine, hint string }{
		{name: "unregistered name", engine: "ghost", hint: `"ghost"`},
		{name: "routable role", engine: "memory", hint: "has role Active"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := store.BeginShadowCatchUp(ctx, testCase.engine)
			assertShadowError(t, err, ErrShadowUnknown, "metaengine.shadow_unknown", errorfamily.Rejection)

			if !strings.Contains(err.Error(), testCase.hint) {
				t.Fatalf("error = %q, want it to name %s", err, testCase.hint)
			}
		})
	}

	assertShadowState(t, store, ShadowReplicating)
}

func TestBeginShadowCatchUp_ResetOnAnEngineWithoutResetter_ErrShadowCatchUpUnsupported(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	shadowAdd(t, store, newShadowUnresettableEngine("mirror"), RoleBackup)
	ctx := context.Background()

	err := store.BeginShadowCatchUp(ctx, "mirror", WithShadowReset())
	assertShadowError(
		t,
		err,
		ErrShadowCatchUpUnsupported,
		"metaengine.shadow_catch_up_unsupported",
		errorfamily.Rejection,
	)

	_, err = store.ReplayShadow(ctx, "mirror", shadowJournal(1, 1))
	assertShadowError(t, err, ErrShadowNotSuspended, "metaengine.shadow_not_suspended", errorfamily.Conflict)

	assertShadowState(t, store, ShadowReplicating)
}

func TestBeginShadowCatchUp_CatchesUpWithoutResetWhenTheEngineCannotReset(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	shadowAdd(t, store, newShadowUnresettableEngine("mirror"), RoleBackup)
	ctx := context.Background()

	shadowBegin(t, store, "mirror")

	if replayed := shadowReplay(t, store, "mirror", shadowJournal(1, 2)...); replayed != 2 {
		t.Fatalf("replayed %d events without a reset, want 2", replayed)
	}

	answer, err := store.ExecuteQueryOn(ctx, "mirror", roleFindItem{ID: "item-1"})
	if err != nil || answer != any(roleItem{Name: "n1"}) {
		t.Fatalf("mirror answer = %v, %v; want the replayed row", answer, err)
	}
}
