package analyzer_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// findReadSrc declares a sorted Query over "tasks" and reads the collection
// through system.Find with the given options. The qualifiers are literally
// `metaengine`/`system` because BuildContextFromSource has no type
// information, so the package match falls back to the name.
func findReadSrc(options string) string {
	return `package app

import (
	"context"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	system "github.com/larsartmann/go-cqrs-lite/system/v4"
)

type findTasks struct{}
type TaskView struct{}

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"tasks",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func tasks(ctx context.Context, sys *system.System) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, "tasks", ` + options + `)
}
`
}

// Stub packages for the typed fixtures. BuildContextWithTypes writes them
// under the temp module test.example, so their full import paths contain the
// go-cqrs-lite fragment and the typed qualifier resolution accepts them
// exactly as it accepts the real ones (the fold-arm stubs' trick).
const (
	pushdownSystemStubSrc = `package system

import "context"

type System struct{}

type SortOrder bool

type FindOption func()

func OrderBy(field string, order SortOrder) FindOption { return nil }

func Where(field string, value any) FindOption { return nil }

func Limit(n int) FindOption { return nil }

func Find[R any](ctx context.Context, sys *System, name string, opts ...FindOption) ([]R, error) {
	return nil, nil
}
`
	pushdownMetaengineStubSrc = `package metaengine

import "context"

type Store struct{}

type QueryDecl[Q, R any] struct{}

type Fold struct{}

type ScanOption func()

func Query[Q, R any](name string, args ...any) QueryDecl[Q, R] {
	return QueryDecl[Q, R]{}
}

func SortOnField[R any](column string, desc bool) Fold { return Fold{} }

func WithSort(column string, desc bool) ScanOption { return nil }

func WithSortColumns(cols ...SortColumn) ScanOption { return nil }

func WithFilter(column string, op string, value any) ScanOption { return nil }

type SortColumn struct {
	Column string
	Desc   bool
}

type TypedReader[V any] struct{}

func NewReader[V any](store *Store, collection string) *TypedReader[V] {
	return &TypedReader[V]{}
}

func (r *TypedReader[V]) Scan(ctx context.Context, opts ...ScanOption) ([]V, error) {
	return nil, nil
}

func (r *TypedReader[V]) Count(ctx context.Context, opts ...ScanOption) (int, error) {
	return 0, nil
}
`
	// lookalikeStubSrc mirrors the system and reader surface in ANOTHER
	// package: its Find and its TypedReader are not the pushdown-reading
	// ones, whatever name the consumer imports them under.
	lookalikeStubSrc = `package findx

import "context"

type System struct{}

type FindOption func()

func OrderBy(field string, desc bool) FindOption { return nil }

func Find[R any](ctx context.Context, sys *System, name string, opts ...FindOption) ([]R, error) {
	return nil, nil
}

type TypedReader[V any] struct{}

func (r *TypedReader[V]) Scan(ctx context.Context, opts ...any) {}
`
)

// constCollectionReadSrc names the collection through an untyped string
// constant on both sides: only the type checker knows its value (the
// scanner's const table carries typed command/query/event constants alone).
// byName is the negative control: a parameter is never a key.
const constCollectionReadSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
	"test.example/go-cqrs-lite/system"
)

type findTasks struct{}
type TaskView struct{}

const tasksCollection = "tasks"

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		tasksCollection,
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func tasks(ctx context.Context, sys *system.System) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, string(tasksCollection), system.OrderBy("priority", true))
}

func byName(ctx context.Context, sys *system.System, collection string) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, collection, system.OrderBy("priority", true))
}
`

// readerScanSrc reads through typed readers only: nothing names the
// collection "task_views" at a read, so the evidence is the value type name.
const readerScanSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
)

type findTasks struct{}
type TaskView struct{}

func taskViewsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"task_views",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func openTaskViews(ctx context.Context, store *metaengine.Store) {
	reader := metaengine.NewReader[TaskView](store, "task_views")
	_, _ = reader.Scan(ctx, metaengine.WithSort("priority", false))

	// The chained NewReader receiver carries the same static type.
	_, _ = metaengine.NewReader[TaskView](store, "task_views").Count(
		ctx, metaengine.WithFilter("status", "eq", "open"))
}
`

// lookalikeFindSrc reads through another package's Find imported under the
// name `system`, next to the real system package under an alias: the typed
// qualifier resolution must follow the import path, not the name.
const lookalikeFindSrc = `package app

import (
	"context"

	system "test.example/findx"
	cqrssystem "test.example/go-cqrs-lite/system"
)

type TaskView struct{}

func reads(ctx context.Context, sys *cqrssystem.System, other *system.System) {
	_, _ = system.Find[TaskView](ctx, other, "lookalike_tasks", system.OrderBy("priority", true))
	_, _ = cqrssystem.Find[TaskView](ctx, sys, "aliased_tasks", cqrssystem.OrderBy("priority", true))
}
`

// detachedWithSortSrc declares a sorted Query but never applies the option
// at a read: the option is spread in from a slice, called bare, or passed to
// a Scan whose receiver is not a metaengine.TypedReader.
const detachedWithSortSrc = `package app

import (
	"context"

	"test.example/findx"
	"test.example/go-cqrs-lite/metaengine"
)

type findTasks struct{}
type TaskView struct{}

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"tasks",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

// fakeReader has a Scan method but is no metaengine.TypedReader.
type fakeReader struct{}

func (fakeReader) Scan(ctx context.Context, opts ...metaengine.ScanOption) {}

func reads(ctx context.Context, store *metaengine.Store, other *findx.TypedReader[TaskView]) {
	reader := metaengine.NewReader[TaskView](store, "tasks")

	// Options built elsewhere and spread in are not arguments of the read.
	opts := []metaengine.ScanOption{metaengine.WithSort("priority", false)}
	_, _ = reader.Scan(ctx, opts...)

	// A bare option call applies nothing.
	_ = metaengine.WithSort("priority", false)

	// Same method name and option, receiver of another package's TypedReader.
	other.Scan(ctx, metaengine.WithSort("priority", false))

	// Same method name and option, receiver that is no TypedReader at all.
	fakeReader{}.Scan(ctx, metaengine.WithSort("priority", false))
}
`

// typedPushdownContext builds a typed context over the stub packages plus the
// given app sources.
func typedPushdownContext(t *testing.T, sources map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	stubs := map[string]string{
		"go-cqrs-lite/metaengine/pushdown.go": pushdownMetaengineStubSrc,
		"go-cqrs-lite/system/runtime.go":      pushdownSystemStubSrc,
		"findx/find.go":                       lookalikeStubSrc,
	}
	maps.Copy(stubs, sources)

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", stubs)
	t.Cleanup(cleanup)

	return ctx
}

// assertAppliedKeys checks that the registry's applied-pushdown key set is
// exactly want.
func assertAppliedKeys(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	got := slices.Sorted(maps.Keys(ctx.Registry.AppliedPushdownKeys))
	if !slices.Equal(got, slices.Sorted(slices.Clone(want))) {
		t.Errorf("AppliedPushdownKeys = %v, want exactly %v", got, want)
	}
}

// assertSoleQueryApplied checks the applied-read verdict on the registry's
// single Query declaration.
func assertSoleQueryApplied(t *testing.T, ctx *analyzer.AnalysisContext, want bool) {
	t.Helper()

	query := soleMetaengineQuery(t, ctx)
	if got := ctx.Registry.HasAppliedPushdownRead(query); got != want {
		t.Errorf("HasAppliedPushdownRead(%s) = %t, want %t", query.Collection, got, want)
	}
}

// assertPushdownCredit checks the profile's pushdown credit.
func assertPushdownCredit(t *testing.T, ctx *analyzer.AnalysisContext, want bool) {
	t.Helper()

	if ctx.FeatureProfile.MetaenginePushdown != want {
		t.Errorf("MetaenginePushdown = %t, want %t (keys %v)",
			ctx.FeatureProfile.MetaenginePushdown, want, ctx.Registry.AppliedPushdownKeys)
	}
}

// TestAppliedPushdownReads_FindApplyingSortOrFilterKeysTheCollection: a
// declaration plus a system.Find that applies the sort or the filter earns
// the credit.
func TestAppliedPushdownReads_FindApplyingSortOrFilterKeysTheCollection(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		options string
	}{
		{name: "order by", options: `system.OrderBy("priority", true)`},
		{name: "where", options: `system.Where("status", "open")`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := analyzer.BuildContextFromSource(t, map[string]string{
				"app/tasks.go": findReadSrc(tc.options),
			})

			assertAppliedKeys(t, ctx, "tasks")
			assertSoleQueryApplied(t, ctx, true)
			assertPushdownCredit(t, ctx, true)
		})
	}
}

// TestAppliedPushdownReads_FindWithoutSortOrFilterKeysNothing: the same
// declaration read with a limit only is dead configuration.
func TestAppliedPushdownReads_FindWithoutSortOrFilterKeysNothing(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/tasks.go": findReadSrc("system.Limit(10)"),
	})

	assertAppliedKeys(t, ctx)
	assertSoleQueryApplied(t, ctx, false)
	assertPushdownCredit(t, ctx, false)

	// The census still sees the declaration: only the credit needs the read.
	if ctx.FeatureProfile.MetaengineDeclarativeQueries != 1 {
		t.Errorf("MetaengineDeclarativeQueries = %d, want 1",
			ctx.FeatureProfile.MetaengineDeclarativeQueries)
	}
}

// TestAppliedPushdownReads_ConstantCollectionResolvesToItsValue: the
// collection constant resolves through the type checker on both sides; a
// parameter never becomes a key.
func TestAppliedPushdownReads_ConstantCollectionResolvesToItsValue(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": constCollectionReadSrc,
	})

	// Keys are collection values, never constant names.
	assertAppliedKeys(t, ctx, "tasks")
	if query := soleMetaengineQuery(t, ctx); query.Collection != "tasksCollection" {
		t.Errorf("Collection = %q, want the constant's name kept as declared", query.Collection)
	}

	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_TypedReaderKeysItsValueTypeName: a reader read
// is keyed by the value type name, and a Query whose RESULT type has that
// name gets the credit.
func TestAppliedPushdownReads_TypedReaderKeysItsValueTypeName(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": readerScanSrc,
	})

	assertAppliedKeys(t, ctx, "TaskView")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_FindOfAnotherPackageKeysNothing: the qualifier
// is resolved by import path, so a look-alike Find imported as `system`
// counts for nothing while the real package counts under any alias.
func TestAppliedPushdownReads_FindOfAnotherPackageKeysNothing(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/reads.go": lookalikeFindSrc,
	})

	assertAppliedKeys(t, ctx, "aliased_tasks")
	assertPushdownCredit(t, ctx, false)
}

// TestAppliedPushdownReads_DetachedWithSortKeysNothing: a WithSort call
// that is not an argument of a metaengine.TypedReader read applies nothing.
func TestAppliedPushdownReads_DetachedWithSortKeysNothing(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": detachedWithSortSrc,
	})

	assertAppliedKeys(t, ctx)
	assertSoleQueryApplied(t, ctx, false)
	assertPushdownCredit(t, ctx, false)
}
