package metaengine

import (
	"context"
	"strings"
	"testing"
	"time"
)

// completeStore plans a memory primary with both role item queries, attaches
// a still-empty EventLog and closes the store on cleanup.
func completeStore(t *testing.T) *Store {
	t.Helper()

	store, err := Plan([]Engine{NewMemoryEngine()}, roleItemQuery(), roleItemListQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	WithEventLog(store, NewEventLog())
	t.Cleanup(func() { shadowCloseStore(t, store) })

	return store
}

// assertShadowCompleteness fails unless the named shadow reports the given completeness on an otherwise healthy status.
func assertShadowCompleteness(t *testing.T, store *Store, name string, want bool) {
	t.Helper()

	status, ok := store.ReplicationStatus(name)
	if !ok || status.Complete != want || status.Stale || status.LastError != "" {
		t.Fatalf("status = %+v (ok = %v), want Complete = %v on a shadow that is neither stale nor failing", status, ok, want)
	}
}

// assertPromotionRefusedAsIncomplete fails unless PromoteEngine refuses the named shadow as incomplete, names the fix and leaves it a shadow.
func assertPromotionRefusedAsIncomplete(t *testing.T, store *Store, name string) {
	t.Helper()

	err := store.PromoteEngine(context.Background(), name)
	if err == nil {
		t.Fatalf("PromoteEngine(%s) promoted an incomplete shadow", name)
	}

	for _, want := range []string{"incomplete", "BeginShadowCatchUp", "Backfill"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("PromoteEngine(%s) = %q, want the incomplete refusal to name %q", name, err, want)
		}
	}

	if role, _ := store.EngineRole(name); !role.IsShadow() {
		t.Fatalf("role = %s, a refused promotion must leave the shadow in its role", role)
	}
}

// shadowResumeAtHead ends the catch-up of the named shadow through the at-head gate.
func shadowResumeAtHead(t *testing.T, store *Store, name, watermark string) {
	t.Helper()

	source := shadowGate{watermark: watermark, atHead: true}

	resumed, err := store.ResumeShadowWhenCaughtUp(context.Background(), name, source.decide)
	if err != nil || !resumed {
		t.Fatalf("ResumeShadowWhenCaughtUp(%s) = %v, %v; want true, nil at head", name, resumed, err)
	}
}

// TestShadowCompleteness_MirrorAddedAfterRecordsIsIncompleteUntilBackfill is
// the leg of GitHub issue #188: a mirror re-added behind a primary that
// holds records replicates healthily (Applied counts, no error, never stale)
// while it holds none of the history, so the status must say so and
// promotion must refuse until a Backfill delivered the history.
func TestShadowCompleteness_MirrorAddedAfterRecordsIsIncompleteUntilBackfill(t *testing.T) {
	t.Parallel()

	store := completeStore(t)
	mirror := renamed("mirror")
	ctx := context.Background()

	repApply(t, store, 5)
	shadowAdd(t, store, mirror, RoleBackup)

	assertShadowCompleteness(t, store, "mirror", false)
	assertPromotionRefusedAsIncomplete(t, store, "mirror")
	assertLiveJobsKeepTheMirrorIncomplete(t, store)

	if err := store.Backfill(ctx); err != nil {
		t.Fatalf("Backfill: %v", err)
	}

	assertMirrorRows(t, mirror, 7)
	assertShadowCompleteness(t, store, "mirror", true)

	if err := store.PromoteEngine(ctx, "mirror"); err != nil {
		t.Fatalf("promote the backfilled mirror: %v", err)
	}
}

// assertLiveJobsKeepTheMirrorIncomplete applies two live jobs and checks that
// they count as applied while the mirror stays incomplete.
func assertLiveJobsKeepTheMirrorIncomplete(t *testing.T, store *Store) {
	t.Helper()

	repApplyFrom(t, store, 5, 2)

	if !waitFor(t, 10*time.Second, func() bool {
		status, _ := store.ReplicationStatus("mirror")

		return status.Applied == 2
	}) {
		t.Fatal("the two live jobs were never applied to the mirror")
	}

	assertShadowCompleteness(t, store, "mirror", false)
}

// TestShadowCompleteness_MirrorAddedBeforeTheFirstRecordIsComplete checks the
// other side: a mirror that saw every record live misses nothing and
// promotes without a backfill.
func TestShadowCompleteness_MirrorAddedBeforeTheFirstRecordIsComplete(t *testing.T) {
	t.Parallel()

	store := completeStore(t)
	mirror := shadowAddMirror(t, store)

	assertShadowCompleteness(t, store, "mirror", true)

	repApply(t, store, 5)
	shadowWaitRows(t, mirror, 5)
	assertShadowCompleteness(t, store, "mirror", true)

	if err := store.PromoteEngine(context.Background(), "mirror"); err != nil {
		t.Fatalf("promote the mirror without a backfill: %v", err)
	}
}

// TestShadowCompleteness_StoreWithoutAppliedRecordsProvesAMirrorComplete
// checks the in-memory leg with and without an EventLog: over engines that
// hold nothing, a store that applied nothing proves an early mirror complete,
// and the EventLog plays no part in it.
func TestShadowCompleteness_StoreWithoutAppliedRecordsProvesAMirrorComplete(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		arrange func(t *testing.T) *Store
	}{
		{name: "with an empty EventLog", arrange: completeStore},
		{name: "without an EventLog", arrange: shadowStore},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := tc.arrange(t)
			shadowAddMirror(t, store)

			assertShadowCompleteness(t, store, "mirror", true)
		})
	}
}

// TestShadowCompleteness_AppliedRecordMakesALaterMirrorIncompleteWithoutAnEventLog
// checks the in-memory leg alone: one record applied through ApplyRecord
// makes a mirror added afterwards incomplete, with no EventLog attached that
// would record it.
func TestShadowCompleteness_AppliedRecordMakesALaterMirrorIncompleteWithoutAnEventLog(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)

	shadowApply(t, store, shadowEvent(1))
	shadowAddMirror(t, store)

	assertShadowCompleteness(t, store, "mirror", false)
	assertPromotionRefusedAsIncomplete(t, store, "mirror")
}

// TestShadowCompleteness_StaleMirrorKeepsItsStaleRefusal checks that
// staleness keeps its meaning: a stale mirror is refused as stale, whether
// or not it is complete.
func TestShadowCompleteness_StaleMirrorKeepsItsStaleRefusal(t *testing.T) {
	t.Parallel()

	store, _ := arrangeStaleMirror(t)

	err := store.PromoteEngine(context.Background(), "mirror")
	if err == nil || !strings.Contains(err.Error(), "engine is stale") {
		t.Fatalf("PromoteEngine on a stale mirror = %v, want the stale refusal", err)
	}

	if strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("PromoteEngine on a stale mirror = %v, want only the stale state named", err)
	}
}

// TestShadowCompleteness_ResetCatchUpStartsIncompleteUntilTheReplayReachesTheHead
// checks the reset path: the emptied mirror is incomplete, a plain
// ResumeShadow does not change that, and a replay up to the journal's head does.
func TestShadowCompleteness_ResetCatchUpStartsIncompleteUntilTheReplayReachesTheHead(t *testing.T) {
	t.Parallel()

	store := completeStore(t)
	mirror := shadowAddMirror(t, store)

	shadowApply(t, store, shadowJournal(1, 3)...)
	shadowWaitRows(t, mirror, 3)
	assertShadowCompleteness(t, store, "mirror", true)

	shadowBegin(t, store, "mirror", WithShadowReset())
	assertShadowCompleteness(t, store, "mirror", false)

	shadowResume(t, store, "mirror", shadowRecordID(3))
	assertPromotionRefusedAsIncomplete(t, store, "mirror")

	shadowBegin(t, store, "mirror")
	shadowReplay(t, store, "mirror", shadowJournal(1, 3)...)
	assertShadowCompleteness(t, store, "mirror", true)

	shadowResume(t, store, "mirror", shadowRecordID(3))

	if err := store.PromoteEngine(context.Background(), "mirror"); err != nil {
		t.Fatalf("promote the mirror after its replay reached the head: %v", err)
	}
}

// TestShadowCompleteness_ReplayBelowTheHeadProvesNothing checks that only a
// replay whose last event is the journal's newest record completes a mirror.
func TestShadowCompleteness_ReplayBelowTheHeadProvesNothing(t *testing.T) {
	t.Parallel()

	store := completeStore(t)
	mirror := renamed("mirror")

	shadowApply(t, store, shadowJournal(1, 3)...)
	shadowAdd(t, store, mirror, RoleBackup)
	shadowBegin(t, store, "mirror")

	shadowReplay(t, store, "mirror", shadowJournal(1, 2)...)
	assertShadowCompleteness(t, store, "mirror", false)

	shadowReplay(t, store, "mirror", shadowEvent(3))
	assertShadowCompleteness(t, store, "mirror", true)
	assertMirrorRows(t, mirror, 3)
}

// TestShadowCompleteness_ResumeAtHeadCompletesTheCatchUp checks the gate of
// ResumeShadowWhenCaughtUp in a store without an EventLog: below head it
// proves nothing, at head it completes the mirror.
func TestShadowCompleteness_ResumeAtHeadCompletesTheCatchUp(t *testing.T) {
	t.Parallel()

	store, _ := arrangeMissedMirror(t)

	assertShadowCompleteness(t, store, "mirror", false)

	shadowBegin(t, store, "mirror", WithShadowReset())
	shadowApply(t, store, shadowEvent(5))
	shadowReplay(t, store, "mirror", shadowJournal(1, 5)...)

	source := shadowGate{watermark: shadowRecordID(5)}

	resumed, err := store.ResumeShadowWhenCaughtUp(context.Background(), "mirror", source.decide)
	if err != nil || resumed {
		t.Fatalf("resume below head = %v, %v; want false, nil", resumed, err)
	}

	assertShadowCompleteness(t, store, "mirror", false)

	shadowResumeAtHead(t, store, "mirror", shadowRecordID(5))
	assertShadowCompleteness(t, store, "mirror", true)

	if err := store.PromoteEngine(context.Background(), "mirror"); err != nil {
		t.Fatalf("promote the caught-up mirror: %v", err)
	}

	assertShadowMirrorMatchesPrimary(t, store)
	assertShadowMirrorRowsEqual(t, store, shadowItemIDs(5)...)
}

// TestShadowCompleteness_CatchUpWithoutResetKeepsACompleteMirrorComplete
// checks that a catch-up which leaves the engine's content alone leaves the
// flag alone as well.
func TestShadowCompleteness_CatchUpWithoutResetKeepsACompleteMirrorComplete(t *testing.T) {
	t.Parallel()

	store := completeStore(t)
	shadowAddMirror(t, store)

	shadowBegin(t, store, "mirror")
	assertShadowCompleteness(t, store, "mirror", true)

	shadowResume(t, store, "mirror", shadowRecordID(1))

	if err := store.PromoteEngine(context.Background(), "mirror"); err != nil {
		t.Fatalf("promote after a catch-up without a reset: %v", err)
	}
}

// TestShadowCompleteness_DemotedEngineIsCompleteAndPromotesBack checks that
// a demotion completes the mirror it creates, so promote-back still works.
func TestShadowCompleteness_DemotedEngineIsCompleteAndPromotesBack(t *testing.T) {
	t.Parallel()

	store, _, _ := demoteTestStore(t)
	ctx := context.Background()

	repApply(t, store, 5)

	if err := store.DemoteEngine(ctx, "items"); err != nil {
		t.Fatalf("demote: %v", err)
	}

	assertShadowCompleteness(t, store, "items", true)

	if err := store.PromoteEngine(ctx, "items"); err != nil {
		t.Fatalf("promote the demoted engine back: %v", err)
	}
}

// TestShadowCompleteness_FailedBackfillLeavesTheMirrorIncomplete checks that
// only a Backfill that replayed the whole history into the mirror completes it.
func TestShadowCompleteness_FailedBackfillLeavesTheMirrorIncomplete(t *testing.T) {
	t.Parallel()

	store := completeStore(t)
	repApply(t, store, 3)

	shadowAdd(t, store, newShadowKeyFailingEngine("mirror", "item-2"), RoleBackup)

	if err := store.Backfill(context.Background()); err == nil {
		t.Fatal("Backfill must fail on a mirror that refuses a write")
	}

	assertShadowCompleteness(t, store, "mirror", false)
}
