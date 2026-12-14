package metaengine

import (
	"context"
	"errors"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

// shadowGate answers the at-head decision of ResumeShadowWhenCaughtUp and counts its calls.
type shadowGate struct {
	calls     int
	watermark string
	atHead    bool
}

// arrangeCaughtUpMirror returns a store whose suspended mirror holds the first three replayed events.
func arrangeCaughtUpMirror(t *testing.T) (*Store, Engine) {
	t.Helper()

	store := shadowStore(t)
	mirror := shadowAddMirror(t, store)

	shadowBegin(t, store, "mirror")
	shadowReplay(t, store, "mirror", shadowJournal(1, 3)...)

	return store, mirror
}

// liveShadowStore returns a store whose mirror was never suspended and replicates live traffic.
func liveShadowStore(t *testing.T) (*Store, Engine) {
	store := shadowStore(t)

	return store, shadowAddMirror(t, store)
}

// resumedShadowStore returns a store whose mirror ended a catch-up without a replay and replicates again.
func resumedShadowStore(t *testing.T) (*Store, Engine) {
	t.Helper()

	store, mirror := liveShadowStore(t)
	shadowBegin(t, store, "mirror")
	shadowResume(t, store, "mirror", shadowRecordID(3))

	return store, mirror
}

func TestReplayShadow_AppliesToTheShadowOnlyAndReturnsTheCount(t *testing.T) {
	t.Parallel()

	store, mirror := liveShadowStore(t)

	shadowBegin(t, store, "mirror")

	if replayed := shadowReplay(t, store, "mirror", shadowJournal(1, 3)...); replayed != 3 {
		t.Fatalf("replayed %d events, want 3", replayed)
	}

	assertReplayStayedOnTheMirror(t, store, mirror)
	assertUnlistenedEventsStillCount(t, store, mirror)
}

// assertReplayStayedOnTheMirror checks that the replay filled the mirror and bypassed the primary.
func assertReplayStayedOnTheMirror(t *testing.T, store *Store, mirror Engine) {
	t.Helper()

	ctx := context.Background()

	planned, err := store.ExecuteCtx(ctx, listRoleItems{})
	if err != nil || len(scanItemNames(t, planned)) != 0 {
		t.Fatalf("the replay reached the primary: %v, %v", planned, err)
	}

	assertMirrorRows(t, mirror, 3)

	answer, err := store.ExecuteQueryOn(ctx, "mirror", roleFindItem{ID: "item-2"})
	if err != nil || answer != any(roleItem{Name: "n2"}) {
		t.Fatalf("mirror answer = %v, %v; want the replayed row", answer, err)
	}
}

// assertUnlistenedEventsStillCount checks that an event no query listens to counts without a write.
func assertUnlistenedEventsStillCount(t *testing.T, store *Store, mirror Engine) {
	t.Helper()

	unlistened := EventInput{Type: "roleItemArchived", Payload: struct{}{}}

	if replayed := shadowReplay(t, store, "mirror", unlistened); replayed != 1 {
		t.Fatalf("replayed %d events, want the unlistened event to count", replayed)
	}

	if replayed := shadowReplay(t, store, "mirror"); replayed != 0 {
		t.Fatalf("replayed %d events from an empty journal, want 0", replayed)
	}

	assertMirrorRows(t, mirror, 3)

	status, ok := store.ReplicationStatus("mirror")
	if !ok || status.Applied != 4 {
		t.Fatalf("applied = %d, want 4 (ok = %v)", status.Applied, ok)
	}
}

func TestReplayShadow_StopsAtTheFailingEventAndReportsTheAppliedCount(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	mirror := newShadowKeyFailingEngine("mirror", "item-2")
	shadowAdd(t, store, mirror, RoleBackup)

	shadowBegin(t, store, "mirror")

	applied, err := store.ReplayShadow(context.Background(), "mirror", shadowJournal(1, 3))
	if applied != 1 || err == nil {
		t.Fatalf("ReplayShadow = %d, %v; want the event before the failure, then the engine's error", applied, err)
	}

	assertReplayFailure(t, err)
	assertMirrorRows(t, mirror, 1)

	mirror.heal()

	if replayed := shadowReplay(t, store, "mirror", shadowJournal(2, 2)...); replayed != 2 {
		t.Fatalf("replayed %d events from the reported count, want 2", replayed)
	}

	assertMirrorRows(t, mirror, 3)
}

// assertReplayFailure asserts that a replay error carries the engine's cause under the replay call.
func assertReplayFailure(t *testing.T, err error) {
	t.Helper()

	if !strings.Contains(err.Error(), "shadow disk full") {
		t.Fatalf("error = %q, want the engine's error", err)
	}

	if !strings.Contains(err.Error(), "metaengine.ReplayShadow(mirror)") {
		t.Fatalf("error = %q, want it under the replay call", err)
	}
}

func TestReplayShadow_RefusesAShadowThatIsNotCatchingUp(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		arrange func(t *testing.T) (*Store, Engine)
	}{
		{name: "never began a catch-up", arrange: liveShadowStore},
		{name: "already resumed", arrange: resumedShadowStore},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			store, mirror := testCase.arrange(t)

			applied, err := store.ReplayShadow(context.Background(), "mirror", shadowJournal(1, 2))

			assertLiveShadowRefusal(t, applied, err)
			assertMirrorRows(t, mirror, 0)
		})
	}
}

// assertLiveShadowRefusal asserts the refusal of a replay beside a running applier.
func assertLiveShadowRefusal(t *testing.T, applied int, err error) {
	t.Helper()

	if applied != 0 {
		t.Fatalf("applied = %d, want 0", applied)
	}

	assertShadowError(t, err, ErrShadowNotSuspended, "metaengine.shadow_not_suspended", errorfamily.Conflict)

	if !strings.Contains(err.Error(), `engine "mirror" is replicating`) {
		t.Fatalf("error = %q, want it to name the live state %s", err, ShadowReplicating)
	}
}

func TestResumeShadow_SuspendedShadowResumesWithTheWatermark(t *testing.T) {
	t.Parallel()

	store, mirror := arrangeCaughtUpMirror(t)
	ctx := context.Background()

	shadowResume(t, store, "mirror", shadowRecordID(3))
	assertShadowState(t, store, ShadowReplicating)

	shadowApply(t, store, shadowLateEvent(3, "renamed after the replay"), shadowEvent(4))
	shadowWaitRows(t, mirror, 4)

	answer, err := store.ExecuteQueryOn(ctx, "mirror", roleFindItem{ID: "item-3"})
	if err != nil || answer != any(roleItem{Name: "n3"}) {
		t.Fatalf("mirror answer = %v, %v; the live job behind the watermark must stay skipped", answer, err)
	}

	planned, err := store.ExecuteCtx(ctx, roleFindItem{ID: "item-3"})
	if err != nil || planned != any(roleItem{Name: "renamed after the replay"}) {
		t.Fatalf("planned answer = %v, %v; want the late job applied on the primary", planned, err)
	}
}

func TestResumeShadow_LeavesAReplicatingShadowAlone(t *testing.T) {
	t.Parallel()

	store, mirror := arrangeCaughtUpMirror(t)

	shadowResume(t, store, "mirror", shadowRecordID(2))
	shadowResume(t, store, "mirror", shadowRecordID(9))
	assertShadowState(t, store, ShadowReplicating)

	shadowApply(t, store, shadowEvent(5))
	shadowWaitRows(t, mirror, 4)
}

func TestResumeShadow_UnknownShadowAndCancelledContext(t *testing.T) {
	t.Parallel()

	store, _ := arrangeCaughtUpMirror(t)
	ctx := context.Background()

	err := store.ResumeShadow(ctx, "ghost", shadowRecordID(1))
	assertShadowError(t, err, ErrShadowUnknown, "metaengine.shadow_unknown", errorfamily.Rejection)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	err = store.ResumeShadow(cancelled, "mirror", shadowRecordID(1))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ResumeShadow with a cancelled context = %v, want the context error", err)
	}

	assertShadowState(t, store, ShadowCatchingUp)
}

// decide answers the at-head decision and counts the call.
func (gate *shadowGate) decide() (string, bool, error) {
	gate.calls++

	return gate.watermark, gate.atHead, nil
}

// assertShadowGateAnswer checks the outcome of ResumeShadowWhenCaughtUp against the gate's call count.
func assertShadowGateAnswer(t *testing.T, resumed bool, err error, gate *shadowGate, wantResumed bool, wantCalls int) {
	t.Helper()

	if err != nil || resumed != wantResumed || gate.calls != wantCalls {
		t.Fatalf(
			"resume = %v, %v after %d gate calls; want %v after %d",
			resumed,
			err,
			gate.calls,
			wantResumed,
			wantCalls,
		)
	}
}

func TestResumeShadowWhenCaughtUp_ResumesOnlyOnceTheSourceIsAtHead(t *testing.T) {
	t.Parallel()

	store, mirror := arrangeCaughtUpMirror(t)
	ctx := context.Background()
	source := shadowGate{watermark: shadowRecordID(4)}

	resumed, err := store.ResumeShadowWhenCaughtUp(ctx, "mirror", source.decide)

	assertShadowGateAnswer(t, resumed, err, &source, false, 1)
	assertShadowState(t, store, ShadowCatchingUp)

	shadowApply(t, store, shadowEvent(4))
	assertMirrorRows(t, mirror, 3)

	shadowReplay(t, store, "mirror", shadowEvent(4))
	source.atHead = true

	resumed, err = store.ResumeShadowWhenCaughtUp(ctx, "mirror", source.decide)

	assertShadowGateAnswer(t, resumed, err, &source, true, 2)
	assertShadowState(t, store, ShadowReplicating)
	assertShadowMarkers(t, store, shadowRecordID(4), shadowRecordID(4))
}

func TestResumeShadowWhenCaughtUp_LeavesAReplicatingShadowAlone(t *testing.T) {
	t.Parallel()

	store, mirror := arrangeCaughtUpMirror(t)
	ctx := context.Background()
	source := shadowGate{watermark: shadowRecordID(3), atHead: true}

	resumed, err := store.ResumeShadowWhenCaughtUp(ctx, "mirror", source.decide)

	assertShadowGateAnswer(t, resumed, err, &source, true, 1)

	claimed := shadowGate{watermark: shadowRecordID(9), atHead: true}

	resumed, err = store.ResumeShadowWhenCaughtUp(ctx, "mirror", claimed.decide)

	assertShadowGateAnswer(t, resumed, err, &claimed, true, 0)

	shadowApply(t, store, shadowEvent(5))
	shadowWaitRows(t, mirror, 4)
}

func TestResumeShadowWhenCaughtUp_ReportsGateContextAndUnknownErrors(t *testing.T) {
	t.Parallel()

	store, _ := arrangeCaughtUpMirror(t)
	ctx := context.Background()
	cause := errors.New("journal unreadable")
	failing := func() (string, bool, error) { return "", false, cause }

	resumed, err := store.ResumeShadowWhenCaughtUp(ctx, "mirror", failing)
	if resumed || !errors.Is(err, cause) {
		t.Fatalf("failing gate = %v, %v; want false and the gate's error", resumed, err)
	}

	assertShadowState(t, store, ShadowCatchingUp)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	resumed, err = store.ResumeShadowWhenCaughtUp(cancelled, "mirror", mustNotDecide(t))
	if resumed || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context = %v, %v; want false and the context error", resumed, err)
	}

	_, err = store.ResumeShadowWhenCaughtUp(ctx, "ghost", failing)
	assertShadowError(t, err, ErrShadowUnknown, "metaengine.shadow_unknown", errorfamily.Rejection)
}

// mustNotDecide answers the at-head decision of a gate that must never run.
func mustNotDecide(t *testing.T) func() (string, bool, error) {
	return func() (string, bool, error) {
		t.Error("the gate ran although the call had to stop before it")

		return shadowRecordID(1), true, nil
	}
}
