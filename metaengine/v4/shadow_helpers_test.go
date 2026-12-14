package metaengine

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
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

// shadowLateEvent builds the n-th journal event with a newer value than its replay carried.
func shadowLateEvent(number int, name string) EventInput {
	late := shadowEvent(number)
	late.Payload = roleItemCreated{ID: fmt.Sprintf("item-%d", number), Name: name}

	return late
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

// shadowResume ends the catch-up of the named shadow at the given watermark or fails the test.
func shadowResume(t *testing.T, store *Store, name, watermark string) {
	t.Helper()

	if err := store.ResumeShadow(context.Background(), name, watermark); err != nil {
		t.Fatalf("ResumeShadow(%s): %v", name, err)
	}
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

// assertShadowMarkers fails when the mirror's position or watermark differ from the given record IDs.
func assertShadowMarkers(t *testing.T, store *Store, position, watermark string) {
	t.Helper()

	gotPosition, gotWatermark := shadowApplierOf(store, "mirror").markers()
	if gotPosition != position || gotWatermark != watermark {
		t.Fatalf("position, watermark = %q, %q; want %q, %q", gotPosition, gotWatermark, position, watermark)
	}
}

// assertMirrorRows fails when the engine's item rows differ from want.
func assertMirrorRows(t *testing.T, engine Engine, want int) {
	t.Helper()

	if got := mirrorRows(t, engine, "role_items"); got != want {
		t.Fatalf("shadow holds %d rows, want %d", got, want)
	}
}
