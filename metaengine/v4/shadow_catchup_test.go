package metaengine

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/record/v4"
)

// shadowRecordID returns the journal record ID of the n-th shadow test event, ordered like a journal.
func shadowRecordID(number int) string {
	return fmt.Sprintf("rec-%04d", number)
}

// shadowEvent builds the n-th recorded roleItemCreated event of a shadow test journal.
func shadowEvent(number int) EventInput {
	return EventInput{
		Type:   "roleItemCreated",
		Record: record.Record{ID: shadowRecordID(number), Type: "roleItemCreated"},
		Payload: roleItemCreated{
			ID: fmt.Sprintf("item-%d", number), Name: fmt.Sprintf("n%d", number),
		},
	}
}

// shadowJournal builds count recorded events, numbered from first.
func shadowJournal(first, count int) []EventInput {
	events := make([]EventInput, 0, count)

	for number := first; number < first+count; number++ {
		events = append(events, shadowEvent(number))
	}

	return events
}

// shadowItemIDs lists the item IDs of the first count shadow test events.
func shadowItemIDs(count int) []string {
	itemIDs := make([]string, 0, count)

	for number := 1; number <= count; number++ {
		itemIDs = append(itemIDs, fmt.Sprintf("item-%d", number))
	}

	return itemIDs
}

// shadowStore plans a memory primary with both role item queries and closes it on cleanup.
func shadowStore(t *testing.T) *Store {
	t.Helper()

	store, err := Plan([]Engine{NewMemoryEngine()}, roleItemQuery(), roleItemListQuery())
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}

	t.Cleanup(func() { shadowCloseStore(t, store) })

	return store
}

// shadowCloseStore closes the store and waits until every shadow applier goroutine exited.
func shadowCloseStore(t *testing.T, store *Store) {
	t.Helper()

	store.mu.RLock()
	appliers := slices.Collect(maps.Values(store.replicas))
	store.mu.RUnlock()

	_ = store.Close()

	for _, applier := range appliers {
		select {
		case <-applier.doneCh:
		case <-time.After(30 * time.Second):
			t.Errorf("shadow applier %q still runs after Close", applier.name)
		}
	}
}

// shadowAdd registers engine on the store with the given shadow role.
func shadowAdd(t *testing.T, store *Store, engine Engine, role ProjectionRole) {
	t.Helper()

	if err := store.AddEngine(context.Background(), engine, WithEngineRole(role)); err != nil {
		t.Fatalf("AddEngine(%s): %v", engine.Profile().Name, err)
	}
}

// shadowAddMirror registers a memory engine named mirror on the store as a RoleBackup shadow.
func shadowAddMirror(t *testing.T, store *Store) Engine {
	t.Helper()

	mirror := renamed("mirror")
	shadowAdd(t, store, mirror, RoleBackup)

	return mirror
}

// shadowApply applies recorded events to the primary like a live feed would.
func shadowApply(t *testing.T, store *Store, events ...EventInput) {
	t.Helper()

	for _, evt := range events {
		if err := store.ApplyRecord(context.Background(), evt.Record, evt.Payload); err != nil {
			t.Fatalf("apply %s: %v", evt.Record.ID, err)
		}
	}
}

// shadowBegin starts a catch-up on the named shadow or fails the test.
func shadowBegin(t *testing.T, store *Store, name string, opts ...ShadowCatchUpOption) {
	t.Helper()

	if err := store.BeginShadowCatchUp(context.Background(), name, opts...); err != nil {
		t.Fatalf("BeginShadowCatchUp(%s): %v", name, err)
	}
}

// shadowReplay replays events into the named shadow and returns the applied count.
func shadowReplay(t *testing.T, store *Store, name string, events ...EventInput) int {
	t.Helper()

	applied, err := store.ReplayShadow(context.Background(), name, events)
	if err != nil {
		t.Fatalf("ReplayShadow(%s): %v", name, err)
	}

	return applied
}

// shadowApplierOf returns the replicator of the named shadow.
func shadowApplierOf(store *Store, name string) *replicator {
	store.mu.RLock()
	defer store.mu.RUnlock()

	return store.replicas[name]
}

// shadowStateOf reads the replication lifecycle state of the named shadow.
func shadowStateOf(store *Store, name string) ShadowState {
	return shadowApplierOf(store, name).state()
}

// shadowWaitRows fails the test unless the engine holds want rows within the deadline.
func shadowWaitRows(t *testing.T, engine Engine, want int) {
	t.Helper()

	if !waitFor(t, 10*time.Second, func() bool { return mirrorRows(t, engine, "role_items") == want }) {
		t.Fatalf("shadow holds %d rows, want %d", mirrorRows(t, engine, "role_items"), want)
	}
}

// shadowMirrorScan reads the mirror's whole item list through the execute-on path.
func shadowMirrorScan(t *testing.T, store *Store) any {
	t.Helper()

	scan, err := store.ExecuteQueryByNameOn(context.Background(), "mirror", "role_items_list", listRoleItems{})
	if err != nil {
		t.Fatalf("mirror scan: %v", err)
	}

	return scan
}

// assertShadowError asserts that err wraps sentinel and carries code in the given family.
func assertShadowError(t *testing.T, err error, sentinel error, code string, family errorfamily.Family) {
	t.Helper()

	if !errors.Is(err, sentinel) {
		t.Fatalf("got %v, want an error that wraps %v", err, sentinel)
	}

	if got := errorfamily.Code(err); got != code {
		t.Errorf("code = %q, want %q (err: %v)", got, code, err)
	}

	if got := errorfamily.Classify(err); got != family {
		t.Errorf("family = %v, want %v (err: %v)", got, family, err)
	}
}

// assertShadowMirrorMatchesPrimary fails when the mirror's item list differs from the planned one.
func assertShadowMirrorMatchesPrimary(t *testing.T, store *Store) {
	t.Helper()

	planned, err := store.ExecuteCtx(context.Background(), listRoleItems{})
	if err != nil {
		t.Fatalf("planned scan: %v", err)
	}

	got, want := scanItemNames(t, shadowMirrorScan(t, store)), scanItemNames(t, planned)
	if !slices.Equal(got, want) {
		t.Fatalf("mirror scan = %v, want the planned answer %v", got, want)
	}
}

// assertShadowMirrorRowsEqual fails when a mirror row differs from the planned row.
func assertShadowMirrorRowsEqual(t *testing.T, store *Store, itemIDs ...string) {
	t.Helper()

	ctx := context.Background()

	for _, itemID := range itemIDs {
		planned, err := store.ExecuteCtx(ctx, roleFindItem{ID: itemID})
		if err != nil {
			t.Fatalf("planned read %s: %v", itemID, err)
		}

		mirror, err := store.ExecuteQueryOn(ctx, "mirror", roleFindItem{ID: itemID})
		if err != nil {
			t.Fatalf("mirror read %s: %v", itemID, err)
		}

		if mirror != planned {
			t.Fatalf("row %s: mirror = %v, planned = %v", itemID, mirror, planned)
		}
	}
}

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

	rowsAfterBegin := 1
	if ghostSurvives {
		rowsAfterBegin = 2
	}

	assertSuspendedShadowDropsLiveJobs(t, store, mirror, rowsAfterBegin)
	finishShadowCatchUp(t, store)
	assertShadowMirrorRowsEqual(t, store, shadowItemIDs(5)...)

	if ghostSurvives {
		if names := scanItemNames(t, shadowMirrorScan(t, store)); !slices.Contains(names, "only-on-mirror") {
			t.Fatalf("scan = %v, want the row of unknown origin to survive a catch-up without reset", names)
		}

		return
	}

	assertShadowMirrorMatchesPrimary(t, store)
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

	if got := shadowStateOf(store, "mirror"); got != ShadowCatchingUp {
		t.Fatalf("state = %s, want %s", got, ShadowCatchingUp)
	}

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

	if got := shadowStateOf(store, "mirror"); got != ShadowReplicating {
		t.Fatalf("state = %s, want %s", got, ShadowReplicating)
	}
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

	if got := shadowStateOf(store, "mirror"); got != ShadowReplicating {
		t.Fatalf("a refused catch-up changed the shadow: state = %s", got)
	}
}

func TestBeginShadowCatchUp_ResetOnAnEngineWithoutResetter_ErrShadowCatchUpUnsupported(t *testing.T) {
	t.Parallel()

	store := shadowStore(t)
	shadowAdd(t, store, newUnresettableShadowEngine("mirror"), RoleBackup)
	ctx := context.Background()

	err := store.BeginShadowCatchUp(ctx, "mirror", WithShadowReset())
	assertShadowError(t, err, ErrShadowCatchUpUnsupported, "metaengine.shadow_catch_up_unsupported", errorfamily.Rejection)

	_, err = store.ReplayShadow(ctx, "mirror", shadowJournal(1, 1))
	assertShadowError(t, err, ErrShadowNotSuspended, "metaengine.shadow_not_suspended", errorfamily.Conflict)

	if got := shadowStateOf(store, "mirror"); got != ShadowReplicating {
		t.Fatalf("state = %s, a refused reset must leave the shadow live", got)
	}

	shadowBegin(t, store, "mirror")

	if replayed := shadowReplay(t, store, "mirror", shadowJournal(1, 2)...); replayed != 2 {
		t.Fatalf("replayed %d events without a reset, want 2", replayed)
	}

	answer, err := store.ExecuteQueryOn(ctx, "mirror", roleFindItem{ID: "item-1"})
	if err != nil || answer != any(roleItem{Name: "n1"}) {
		t.Fatalf("mirror answer = %v, %v; want the replayed row", answer, err)
	}
}
