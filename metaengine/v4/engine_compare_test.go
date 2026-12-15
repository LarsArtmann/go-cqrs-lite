package metaengine

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/record/v4"
)

// keyScanEngine is a memory engine that can also enumerate a collection's keys, the
// capability the SQL engines have and the row-by-row comparison needs on its left engine.
type keyScanEngine struct {
	*renamedEngine
}

func (scanner *keyScanEngine) MapScanKeyValues(
	_ context.Context,
	collection string,
	_ any,
	_ int,
) ([]any, []any, bool, error) {
	scanner.mu.RLock()
	defer scanner.mu.RUnlock()

	rows := scanner.data.maps[collection]
	keys := slices.SortedFunc(maps.Keys(rows), func(left, right any) int {
		return cmp.Compare(fmt.Sprint(left), fmt.Sprint(right))
	})
	values := make([]any, 0, len(keys))
	for _, key := range keys {
		values = append(values, rows[key])
	}

	return keys, values, false, nil
}

// compareStore plans queries on a key-scanning engine "memory" and registers a plain
// memory engine "mirror" as its backup shadow: the primary/shadow pair CompareEngines mirrors.
func compareStore(t *testing.T, queries ...any) (*Store, Engine, Engine) {
	t.Helper()

	primary := &keyScanEngine{renamedEngine: &renamedEngine{
		memoryEngine: NewMemoryEngine().(*memoryEngine), name: "memory",
	}}
	store, err := Plan([]Engine{primary}, queries...)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = store.Close() })

	mirror := renamed("mirror")
	if err := store.AddEngine(
		context.Background(),
		mirror,
		WithEngineRole(RoleBackup),
	); err != nil {
		t.Fatal(err)
	}

	return store, primary, mirror
}

// roleTagQuery is the set of role item names: a collection type the comparison does not handle.
func roleTagQuery() any {
	return Query[struct{}, bool](
		"role_tags",
		OnRecord(
			roleItemCreated{},
			func(_ record.Record, event roleItemCreated) string { return event.Name },
		),
	)
}

// writeRoleItem writes one role_items row straight onto engine, so no replication job runs.
func writeRoleItem(t *testing.T, eng Engine, key, name string) {
	t.Helper()

	writer, ok := eng.(MapBackend)
	if !ok {
		t.Fatalf("engine %s is not a MapBackend", eng.Profile().Name)
	}

	if err := writer.MapSet(
		context.Background(),
		"role_items",
		key,
		roleItem{Name: name},
	); err != nil {
		t.Fatalf("MapSet(%s): %v", key, err)
	}
}

// countRoleCreated adds value to the created key of the role_counts counter on engine.
func countRoleCreated(t *testing.T, eng Engine, key string, value int64) {
	t.Helper()

	counter, ok := eng.(CounterBackend)
	if !ok {
		t.Fatalf("engine %s is not a CounterBackend", eng.Profile().Name)
	}

	if err := counter.CounterIncrement(
		context.Background(),
		"role_counts",
		Delta{key: value},
	); err != nil {
		t.Fatalf("CounterIncrement(%s): %v", key, err)
	}
}

// compareEngines runs CompareEngines and fails the test on an error.
func compareEngines(t *testing.T, store *Store, left, right string) EngineComparison {
	t.Helper()

	got, err := store.CompareEngines(context.Background(), left, right)
	if err != nil {
		t.Fatalf("CompareEngines(%s, %s): %v", left, right, err)
	}

	return got
}

// compareOnly runs CompareEngines and returns the comparison of the single planned collection.
func compareOnly(t *testing.T, store *Store, left, right string) CollectionComparison {
	t.Helper()

	got := compareEngines(t, store, left, right)
	if len(got.Collections) != 1 {
		t.Fatalf(
			"CompareEngines(%s, %s) compared %d collections, want 1",
			left,
			right,
			len(got.Collections),
		)
	}

	return got.Collections[0]
}

// collectionNamed returns the comparison of the named collection.
func collectionNamed(t *testing.T, got EngineComparison, query string) CollectionComparison {
	t.Helper()

	for _, collection := range got.Collections {
		if collection.Query == query {
			return collection
		}
	}

	t.Fatalf("no comparison of %q in %+v", query, got)

	return CollectionComparison{}
}

func TestCompareEngines_IdenticalEnginesAreEqual(t *testing.T) {
	t.Parallel()

	store, primary, mirror := compareStore(t, roleItemQuery(), roleCountQuery())
	writeRoleItem(t, primary, "item-a", "n1")
	writeRoleItem(t, mirror, "item-a", "n1")
	countRoleCreated(t, primary, "created", 3)
	countRoleCreated(t, mirror, "created", 3)

	got := compareEngines(t, store, "memory", "mirror")
	if !got.Equal || got.Compared != 2 || got.Skipped != 0 || got.Left == got.Right {
		t.Fatalf("identical engines: %+v, want both collections equal", got)
	}

	for _, collection := range got.Collections {
		wantKeys := collection.Query == "role_items"
		if !collection.Equal || !collection.Comparable || collection.Reason != "" ||
			collection.KeysCompared != wantKeys || collection.LeftRows != 1 || collection.RightRows != 1 {
			t.Fatalf("identical %s: %+v, want equal, keys compared %v, one row per side",
				collection.Query, collection, wantKeys)
		}
	}
}

func TestCompareEngines_MapDriftIsReportedByKey(t *testing.T) {
	t.Parallel()

	store, primary, mirror := compareStore(t, roleItemQuery())
	writeRoleItem(t, primary, "item-a", "n1")
	writeRoleItem(t, primary, "item-b", "n2")
	writeRoleItem(t, mirror, "item-a", "n1")
	writeRoleItem(t, mirror, "item-b", "drifted")

	items := compareOnly(t, store, "memory", "mirror")
	if items.Query != "role_items" || items.ADT != ADTMap || !items.Comparable ||
		!items.KeysCompared {
		t.Fatalf("map comparison header = %+v", items)
	}

	if items.Equal || !slices.Equal(items.Changed, []string{"item-b"}) || len(items.LeftOnly) != 0 {
		t.Fatalf("map drift = %+v, want exactly item-b changed", items)
	}

	if items.LeftRows != 2 || items.RightRows != 2 || items.RightExtra != 0 {
		t.Fatalf("row counts = %+v, want 2 rows on each side", items)
	}
}

func TestCompareEngines_RowsOnOneSideOnly(t *testing.T) {
	t.Parallel()

	store, primary, mirror := compareStore(t, roleItemQuery())
	writeRoleItem(t, primary, "item-a", "n1")
	writeRoleItem(t, mirror, "item-b", "n2")

	byKey := compareOnly(t, store, "memory", "mirror")
	if byKey.Equal || !slices.Equal(byKey.LeftOnly, []string{"item-a"}) || len(byKey.Changed) != 0 {
		t.Fatalf("left-only row by key = %+v, want item-a in LeftOnly", byKey)
	}

	if byKey.RightExtra != 1 || byKey.LeftRows != 1 || byKey.RightRows != 1 {
		t.Fatalf("right-only row by key = %+v, want RightExtra 1", byKey)
	}

	byValue := compareOnly(t, store, "mirror", "memory")
	if byValue.Equal || byValue.KeysCompared || len(byValue.LeftOnly) != 1 || len(byValue.RightOnly) != 1 {
		t.Fatalf("rows on one side by value = %+v, want one value on each side only", byValue)
	}

	if !strings.Contains(byValue.LeftOnly[0], "n2") || !strings.Contains(byValue.RightOnly[0], "n1") {
		t.Fatalf("value lists = %v / %v, want the canonical values", byValue.LeftOnly, byValue.RightOnly)
	}
}

func TestCompareEngines_CounterDriftIsReportedPerKey(t *testing.T) {
	t.Parallel()

	store, primary, mirror := compareStore(t, roleCountQuery())
	countRoleCreated(t, primary, "created", 3)
	countRoleCreated(t, primary, "renamed", 1)
	countRoleCreated(t, mirror, "created", 4)

	counters := compareOnly(t, store, "memory", "mirror")
	want := []CounterDiff{{Key: "created", Left: 3, Right: 4}, {Key: "renamed", Left: 1, Right: 0}}
	if counters.ADT != ADTCounter || counters.Equal || !slices.Equal(counters.CounterDiffs, want) {
		t.Fatalf("counter drift = %+v, want differences %v", counters, want)
	}

	if counters.LeftRows != 2 || counters.RightRows != 1 || counters.KeysCompared {
		t.Fatalf("counter key counts = %+v, want 2 left and 1 right", counters)
	}
}

func TestCompareEngines_IdenticalValueRowsAreEqual(t *testing.T) {
	t.Parallel()

	store, primary, mirror := compareStore(t, roleItemQuery())
	writeRoleItem(t, primary, "item-a", "n1")
	writeRoleItem(t, mirror, "item-a", "n1")

	byValue := compareOnly(t, store, "mirror", "memory")
	if !byValue.Equal || byValue.KeysCompared || len(byValue.LeftOnly) != 0 || len(byValue.RightOnly) != 0 {
		t.Fatalf("identical rows by value = %+v, want equal with empty diff lists", byValue)
	}

	if byValue.LeftRows != 1 || byValue.RightRows != 1 {
		t.Fatalf("row counts = %+v, want one row per side", byValue)
	}
}

func TestCompareEngines_DiffListsStopAtCompareDiffLimit(t *testing.T) {
	t.Parallel()

	store, primary, mirror := compareStore(t, roleItemQuery(), roleCountQuery())
	for index := range CompareDiffLimit + 5 {
		key := fmt.Sprintf("key-%02d", index)
		writeRoleItem(t, primary, key, "same")
		writeRoleItem(t, mirror, key, fmt.Sprintf("drift-%02d", index))
		countRoleCreated(t, primary, key, 1)
		countRoleCreated(t, mirror, key, 2)
	}

	got := compareEngines(t, store, "memory", "mirror")
	items, counters := collectionNamed(t, got, "role_items"), collectionNamed(t, got, "role_counts")
	if got.Equal || items.LeftRows != CompareDiffLimit+5 || len(items.Changed) != CompareDiffLimit {
		t.Fatalf("drifted engines %+v: changed list = %d of %d rows, want exactly CompareDiffLimit entries",
			got, len(items.Changed), items.LeftRows)
	}

	if first, last := items.Changed[0], items.Changed[CompareDiffLimit-1]; first != "key-00" ||
		last != "key-19" {
		t.Fatalf("changed list = %v, want the smallest CompareDiffLimit keys key-00..key-19", items.Changed)
	}

	if len(counters.CounterDiffs) != CompareDiffLimit || counters.CounterDiffs[0].Key != "key-00" {
		t.Fatalf("counter differences = %d, want the first CompareDiffLimit keys", len(counters.CounterDiffs))
	}
}

func TestCompareEngines_UnknownEngineWrapsSentinel(t *testing.T) {
	t.Parallel()

	store, _, _ := compareStore(t, roleItemQuery())

	for _, names := range [][2]string{{"memory", "no-such-engine"}, {"no-such-engine", "memory"}} {
		got, err := store.CompareEngines(context.Background(), names[0], names[1])
		if !errors.Is(err, ErrUnknownEngine) || !strings.Contains(err.Error(), `"no-such-engine"`) {
			t.Fatalf(
				"CompareEngines(%s, %s) error = %v, want ErrUnknownEngine naming the engine",
				names[0],
				names[1],
				err,
			)
		}

		if got.Equal || len(got.Collections) != 0 {
			t.Fatalf("unknown engine answered %+v, want an empty comparison", got)
		}
	}
}

func TestCompareEngines_UnhandledCollectionIsSkipped(t *testing.T) {
	t.Parallel()

	store, _, _ := compareStore(t, roleTagQuery())
	got := compareEngines(t, store, "memory", "mirror")

	if got.Equal || got.Compared != 0 || got.Skipped != 1 {
		t.Fatalf("set-only store: %+v, want nothing compared and one skipped collection", got)
	}

	tags := got.Collections[0]
	want := "adt set: content comparison is not implemented"
	if tags.Query != "role_tags" || tags.ADT != ADTSet || tags.Comparable || tags.Equal ||
		tags.Reason != want {
		t.Fatalf("set collection = %+v, want it skipped with reason %q", tags, want)
	}
}
