package metaengine

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/record/v4"
)

// listRoleItems has no fields, which makes the read pattern of its query a full scan of the collection.
type listRoleItems struct{}

// roleItemListQuery is the role item projection under a query name whose read pattern is a full scan.
func roleItemListQuery() any {
	return Query[listRoleItems, roleItem](
		"role_items_list",
		OnRecord(roleItemCreated{}, func(_ record.Record, e roleItemCreated) (string, roleItem) {
			return e.ID, roleItem{Name: e.Name}
		}),
	)
}

// scanItemNames returns the sorted names in a full-scan answer, so two engines' row sets compare exactly.
func scanItemNames(t *testing.T, res any) []string {
	t.Helper()

	sr, ok := res.(ScanResult)
	if !ok {
		t.Fatalf("scan answer has type %T, want ScanResult", res)
	}

	names := make([]string, 0, len(sr.Items))

	for _, item := range sr.Items {
		row, ok := item.(roleItem)
		if !ok {
			t.Fatalf("scan row has type %T, want roleItem", item)
		}

		names = append(names, row.Name)
	}

	slices.Sort(names)

	return names
}

// TestExecuteQueryOn_AnswersFromTheNamedShadow pins that both entry points answer from the named
// shadow engine: next to the planned read they differ exactly by the rows only the shadow holds.
func TestExecuteQueryOn_AnswersFromTheNamedShadow(t *testing.T) {
	t.Parallel()

	store, err := Plan([]Engine{NewMemoryEngine()}, roleItemQuery(), roleItemListQuery())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	ctx := context.Background()
	mirror := renamed("mirror")

	if err := store.AddEngine(ctx, mirror, WithEngineRole(RoleBackup)); err != nil {
		t.Fatal(err)
	}

	repApply(t, store, 3)

	inSync := func() bool {
		return mirrorRows(t, mirror, "role_items") == 3 &&
			mirrorRows(t, mirror, "role_items_list") == 3
	}

	if !waitFor(t, 5*time.Second, inSync) {
		t.Fatalf(
			"mirror did not receive the replicated rows: role_items=%d role_items_list=%d",
			mirrorRows(t, mirror, "role_items"), mirrorRows(t, mirror, "role_items_list"),
		)
	}

	// Rows that exist on the mirror only, written straight onto the engine: the primary never sees
	// them and no replication job follows that could overwrite them.
	mb, ok := mirror.(MapBackend)
	if !ok {
		t.Fatal("mirror engine is not a MapBackend")
	}

	for _, col := range []string{"role_items", "role_items_list"} {
		if err := mb.MapSet(ctx, col, "mirror-only", roleItem{Name: "only-on-mirror"}); err != nil {
			t.Fatal(err)
		}
	}

	// A row both engines hold: the planned read and both execute-on reads agree.
	shared := roleFindItem{ID: "item-1"}

	plannedShared, err := store.ExecuteCtx(ctx, shared)
	if err != nil {
		t.Fatalf("planned read: %v", err)
	}

	byNameShared, err := store.ExecuteQueryByNameOn(ctx, "mirror", "role_items", shared)
	if err != nil {
		t.Fatalf("ExecuteQueryByNameOn: %v", err)
	}

	byTypeShared, err := store.ExecuteQueryOn(ctx, "mirror", shared)
	if err != nil {
		t.Fatalf("ExecuteQueryOn: %v", err)
	}

	if byNameShared != plannedShared || byTypeShared != plannedShared {
		t.Fatalf("shared row: planned=%v byName=%v byType=%v", plannedShared, byNameShared, byTypeShared)
	}

	// A row only the mirror holds: the planned read finds nothing, both execute-on reads return it.
	only := roleFindItem{ID: "mirror-only"}
	want := any(roleItem{Name: "only-on-mirror"})

	plannedOnly, err := store.ExecuteCtx(ctx, only)
	if err != nil || plannedOnly != nil {
		t.Fatalf("planned read must not see a mirror-only row: got %v, %v", plannedOnly, err)
	}

	byName, err := store.ExecuteQueryByNameOn(ctx, "mirror", "role_items", only)
	if err != nil || byName != want {
		t.Fatalf("ExecuteQueryByNameOn must answer with the mirror-only row: got %v, %v", byName, err)
	}

	byType, err := store.ExecuteQueryOn(ctx, "mirror", only)
	if err != nil || byType != want {
		t.Fatalf("ExecuteQueryOn must answer with the mirror-only row: got %v, %v", byType, err)
	}

	// Whole row sets: the mirror's scan answer is the planned answer plus exactly the mirror-only row.
	plannedList, err := store.ExecuteCtx(ctx, listRoleItems{})
	if err != nil {
		t.Fatalf("planned scan: %v", err)
	}

	wantNames := scanItemNames(t, plannedList)
	if slices.Contains(wantNames, "only-on-mirror") {
		t.Fatalf("planned scan must not see the mirror-only row: %v", wantNames)
	}

	wantNames = append(wantNames, "only-on-mirror")

	slices.Sort(wantNames)

	byNameList, err := store.ExecuteQueryByNameOn(ctx, "mirror", "role_items_list", listRoleItems{})
	if err != nil {
		t.Fatalf("ExecuteQueryByNameOn scan: %v", err)
	}

	byTypeList, err := store.ExecuteQueryOn(ctx, "mirror", listRoleItems{})
	if err != nil {
		t.Fatalf("ExecuteQueryOn scan: %v", err)
	}

	if got := scanItemNames(t, byNameList); !slices.Equal(got, wantNames) {
		t.Fatalf("ExecuteQueryByNameOn scan = %v, want %v", got, wantNames)
	}

	if got := scanItemNames(t, byTypeList); !slices.Equal(got, wantNames) {
		t.Fatalf("ExecuteQueryOn scan = %v, want %v", got, wantNames)
	}
}

// TestExecuteQueryOn_DiagnosticReadIsNotAHealthSignal pins that a failing diagnostic read is not a
// health signal: its error surfaces, but the engine's failure record and state stay as they were.
func TestExecuteQueryOn_DiagnosticReadIsNotAHealthSignal(t *testing.T) {
	t.Parallel()

	mirror := &flakyHealthEngine{memoryEngine: NewMemoryEngine().(*memoryEngine), name: "mirror"}

	store, err := Plan([]Engine{NewMemoryEngine()}, roleItemQuery())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	ctx := context.Background()

	if err := store.AddEngine(ctx, mirror, WithEngineRole(RoleBackup)); err != nil {
		t.Fatal(err)
	}

	if err := store.Apply(ctx, "roleItemCreated", roleItemCreated{ID: "i1", Name: "n1"}); err != nil {
		t.Fatal(err)
	}

	if !waitFor(t, 5*time.Second, func() bool { return mirrorRows(t, mirror, "role_items") == 1 }) {
		t.Fatalf("mirror did not receive the replicated row: %d", mirrorRows(t, mirror, "role_items"))
	}

	before := store.HealthSnapshot()["mirror"]

	// More failing diagnostic reads than it takes to quarantine an engine.
	mirror.armed.Store(true)

	for i := range DefaultEngineFailureThreshold + 1 {
		_, err := store.ExecuteQueryOn(ctx, "mirror", roleFindItem{ID: "i1"})
		if err == nil || !strings.Contains(err.Error(), "backend unreachable") {
			t.Fatalf("diagnostic read %d: want the engine's own error, got %v", i, err)
		}
	}

	after := store.HealthSnapshot()["mirror"]

	if after.State != before.State || after.ConsecutiveFailures != before.ConsecutiveFailures ||
		after.LastError != before.LastError {
		t.Fatalf("diagnostic read changed the engine's health record: before %+v, after %+v", before, after)
	}

	// The read still reaches the same engine once it is healed, so nothing was rerouted away.
	mirror.armed.Store(false)

	got, err := store.ExecuteQueryOn(ctx, "mirror", roleFindItem{ID: "i1"})
	if err != nil || got != any(roleItem{Name: "n1"}) {
		t.Fatalf("healed diagnostic read: got %v, %v; want the mirror's row", got, err)
	}
}

// TestExecuteQueryOn_UnknownEngineAndQuery pins the unknown engine and query sentinels, and that
// every one of those error paths hands the store lock back.
func TestExecuteQueryOn_UnknownEngineAndQuery(t *testing.T) {
	t.Parallel()

	store, _ := roleTestStore(t)

	ctx := context.Background()
	in := roleFindItem{ID: "a"}

	_, err := store.ExecuteQueryByNameOn(ctx, "no-such-engine", "role_items", in)
	if !errors.Is(err, ErrUnknownEngine) {
		t.Fatalf("ExecuteQueryByNameOn: got %v, want ErrUnknownEngine", err)
	}

	// The message names the engine and lists the registered ones.
	if !strings.Contains(err.Error(), `"no-such-engine" (engines: [memory])`) {
		t.Fatalf("unknown engine error = %q, want the engine name and the registered engines", err)
	}

	_, err = store.ExecuteQueryOn(ctx, "no-such-engine", in)
	if !errors.Is(err, ErrUnknownEngine) {
		t.Fatalf("ExecuteQueryOn: got %v, want ErrUnknownEngine", err)
	}

	_, err = store.ExecuteQueryByNameOn(ctx, "memory", "no-such-query", in)
	if !errors.Is(err, ErrNoQueryForName) {
		t.Fatalf("unknown query name: got %v, want ErrNoQueryForName", err)
	}

	_, err = store.ExecuteQueryOn(ctx, "memory", struct{ Unregistered int }{})
	if !errors.Is(err, ErrNoQueryForInputType) {
		t.Fatalf("unknown input type: got %v, want ErrNoQueryForInputType", err)
	}

	// A leaked read lock would block every writer: a write-locked call must still complete.
	added := make(chan error, 1)

	go func() { added <- store.AddEngine(ctx, renamed("late"), WithEngineRole(RoleBackup)) }()

	if !waitFor(t, 5*time.Second, func() bool {
		select {
		case err := <-added:
			if err != nil {
				t.Errorf("write-locked AddEngine after the execute-on errors: %v", err)
			}

			return true
		default:
			return false
		}
	}) {
		t.Fatal("store write lock never became free after the execute-on errors: read lock leaked")
	}

	// And the query is readable again through the planned path.
	if _, err := store.ExecuteQueryByName(ctx, "role_items", in); err != nil {
		t.Fatalf("read after the execute-on errors: %v", err)
	}
}

// TestExecuteQueryOn_RecursiveReadLockSafe pins that unknown-engine reads cannot deadlock against
// a concurrent store writer, which the unlock before listing the engines guarantees.
func TestExecuteQueryOn_RecursiveReadLockSafe(t *testing.T) {
	t.Parallel()

	store, _ := roleTestStore(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stop := make(chan struct{})
	writerDone := make(chan struct{})

	go func() {
		defer close(writerDone)

		for {
			select {
			case <-stop:
				return
			default:
				store.mu.Lock()
				store.mu.Unlock()

				runtime.Gosched()
			}
		}
	}()

	const (
		callers = 8
		rounds  = 200
	)

	var wg sync.WaitGroup

	errs := make(chan error, callers)

	wg.Add(callers)

	for range callers {
		go func() {
			defer wg.Done()

			for range rounds {
				_, err := store.ExecuteQueryByNameOn(ctx, "no-such-engine", "role_items", roleFindItem{ID: "x"})
				if !errors.Is(err, ErrUnknownEngine) {
					errs <- fmt.Errorf("got %v, want ErrUnknownEngine", err)

					return
				}
			}
		}()
	}

	callersDone := make(chan struct{})

	go func() {
		wg.Wait()
		close(callersDone)
	}()

	// A deadlocked caller never finishes: the wait turns that into a failure instead of a hang.
	if !waitFor(t, 30*time.Second, func() bool {
		select {
		case <-callersDone:
			return true
		default:
			return false
		}
	}) {
		t.Fatal("execute-on reads deadlocked against a concurrent store writer")
	}

	close(stop)

	if !waitFor(t, 5*time.Second, func() bool {
		select {
		case <-writerDone:
			return true
		default:
			return false
		}
	}) {
		t.Fatal("store writer goroutine did not stop")
	}

	select {
	case err := <-errs:
		t.Fatal(err)
	default:
	}
}

// TestExecuteQueryOn_QuarantinedEngineIsStillRead pins that the read is not rerouted around a
// quarantined engine: it still runs there, so that engine's error or its own row surfaces.
func TestExecuteQueryOn_QuarantinedEngineIsStillRead(t *testing.T) {
	t.Parallel()

	store, primary, spare := healthTestStore(t)
	ctx := context.Background()

	if err := store.Apply(ctx, "roleItemCreated", roleItemCreated{ID: "i1", Name: "n1"}); err != nil {
		t.Fatal(err)
	}

	// Only the quarantined engine holds the row, so the row identifies which engine answered.
	if _, found, err := spare.MapGet(ctx, "role_items", "i1"); err != nil || found {
		t.Fatalf("precondition: reroute target holds the row (found=%v, err=%v)", found, err)
	}

	quarantinePrimary(t, store, primary)

	// Control: the planned read is rerouted around the quarantined engine and therefore succeeds.
	if _, err := store.Execute(roleFindItem{ID: "i1"}); err != nil {
		t.Fatalf("planned read should reroute around the quarantined engine, got: %v", err)
	}

	// The diagnostic read is not rerouted: on the still failing engine its own error surfaces.
	_, err := store.ExecuteQueryByNameOn(ctx, "primary", "role_items", roleFindItem{ID: "i1"})
	if err == nil || !strings.Contains(err.Error(), "backend unreachable") {
		t.Fatalf("ExecuteQueryByNameOn was rerouted around the quarantined engine: got %v", err)
	}

	// Healing the engine does not lift the quarantine, and the read still comes from that engine.
	primary.armed.Store(false)

	if h := store.HealthSnapshot()["primary"]; h.State != EngineQuarantined {
		t.Fatalf("precondition: primary state = %q, want still quarantined", h.State)
	}

	byName, err := store.ExecuteQueryByNameOn(ctx, "primary", "role_items", roleFindItem{ID: "i1"})
	if err != nil || byName != any(roleItem{Name: "n1"}) {
		t.Fatalf("ExecuteQueryByNameOn: got %v, %v; want the quarantined engine's own row", byName, err)
	}

	byType, err := store.ExecuteQueryOn(ctx, "primary", roleFindItem{ID: "i1"})
	if err != nil || byType != any(roleItem{Name: "n1"}) {
		t.Fatalf("ExecuteQueryOn: got %v, %v; want the quarantined engine's own row", byType, err)
	}
}
