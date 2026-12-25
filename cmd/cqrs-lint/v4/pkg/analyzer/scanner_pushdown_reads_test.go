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

// spreadReaderSrc declares a sorted Query over "task_views" and reads it
// through a typed reader whose options arrive as a spread (opts...):
// optsParam is the reader function's spread parameter ("" without one) and
// optsStmt is the statement that builds the slice before the read.
func spreadReaderSrc(optsParam, optsStmt string) string {
	return `package app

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

func taskViews(ctx context.Context, store *metaengine.Store` + optsParam + `) {
	reader := metaengine.NewReader[TaskView](store, "task_views")

` + optsStmt + `
	_, _ = reader.Scan(ctx, opts...)
}
`
}

// assertAppliedKeys checks that the registry's applied-pushdown key set is
// exactly want.
func assertAppliedKeys(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	got := slices.Sorted(maps.Keys(ctx.Registry.AppliedPushdownKeys))
	slices.Sort(want)
	if !slices.Equal(got, want) {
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

// TestAppliedPushdownReads_SpreadOfLocalSliceKeysTheValueType: a reader read
// whose options arrive as a spread of a slice the same function builds
// itself is keyed like a direct option argument.
func TestAppliedPushdownReads_SpreadOfLocalSliceKeysTheValueType(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": spreadReaderSrc("",
			`opts := []metaengine.ScanOption{metaengine.WithSort("score", false)}`),
	})

	assertAppliedKeys(t, ctx, "TaskView")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_SpreadOfVarSliceKeysTheValueType: the same
// resolution through a var declaration of the option slice.
func TestAppliedPushdownReads_SpreadOfVarSliceKeysTheValueType(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": spreadReaderSrc("",
			`var opts = []metaengine.ScanOption{metaengine.WithFilter("room_id", "eq", "x")}`),
	})

	assertAppliedKeys(t, ctx, "TaskView")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_FindSpreadOfLocalSliceKeysTheCollection: a
// system.Find whose options arrive as a spread of a locally built slice is
// keyed by its collection like a direct OrderBy.
func TestAppliedPushdownReads_FindSpreadOfLocalSliceKeysTheCollection(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": spreadFindSrc,
	})

	assertAppliedKeys(t, ctx, "items")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_SpreadOfLocalSliceWithoutPushdownKeysNothing: a
// locally built slice whose options apply no sort or filter keys nothing,
// resolved or not.
func TestAppliedPushdownReads_SpreadOfLocalSliceWithoutPushdownKeysNothing(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": spreadReaderSrc("",
			`opts := []metaengine.ScanOption{metaengine.WithLimit(10)}`),
	})

	assertAppliedKeys(t, ctx)
	assertSoleQueryApplied(t, ctx, false)
	assertPushdownCredit(t, ctx, false)
}

// TestAppliedPushdownReads_SpreadOfParameterKeysNothing: a spread of the
// enclosing function's parameter stays unknown; only the body's own slice
// resolves.
func TestAppliedPushdownReads_SpreadOfParameterKeysNothing(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": spreadReaderSrc(", opts ...metaengine.ScanOption", ""),
	})

	assertAppliedKeys(t, ctx)
	assertSoleQueryApplied(t, ctx, false)
	assertPushdownCredit(t, ctx, false)
}

// TestAppliedPushdownReads_AppendChainKeysTheValueType: an append on the
// spread slice counts like the literal's own elements.
func TestAppliedPushdownReads_AppendChainKeysTheValueType(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": spreadReaderSrc("",
			`opts := []metaengine.ScanOption{metaengine.WithLimit(10)}
	opts = append(opts, metaengine.WithSort("score", false))`),
	})

	assertAppliedKeys(t, ctx, "TaskView")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_AppendDefinitionKeysTheCollection: the local is
// assigned the result of an append call whose slice literal carries the
// option, so the collection is keyed like a direct OrderBy.
func TestAppliedPushdownReads_AppendDefinitionKeysTheCollection(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": appendOrderedFindSrc,
	})

	assertAppliedKeys(t, ctx, "items")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_AppendSpreadKeysTheValueType: the read's spread
// argument is an append call carrying the option, so the reader's value type
// name is keyed like a direct WithFilter.
func TestAppliedPushdownReads_AppendSpreadKeysTheValueType(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": appendSpreadReaderSrc,
	})

	assertAppliedKeys(t, ctx, "TaskView")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_AppendSpreadWithoutPushdownKeysNothing: an append
// spread whose slice literal carries a limit and whose spread is a parameter
// applies no sort or filter.
func TestAppliedPushdownReads_AppendSpreadWithoutPushdownKeysNothing(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": appendSpreadWithoutPushdownSrc,
	})

	assertAppliedKeys(t, ctx)
	assertSoleQueryApplied(t, ctx, false)
	assertPushdownCredit(t, ctx, false)
}

// TestAppliedPushdownReads_AppendOfParameterKeysTheCollection: the local is
// assigned an append onto the enclosing function's parameter, and the
// append's second argument carries the option.
func TestAppliedPushdownReads_AppendOfParameterKeysTheCollection(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": appendOfParameterFindSrc,
	})

	assertAppliedKeys(t, ctx, "items")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_AppendSpreadOfParameterKeysTheCollection: the
// read's spread argument is an append onto the enclosing function's
// parameter, and the append's second argument carries the option.
func TestAppliedPushdownReads_AppendSpreadOfParameterKeysTheCollection(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": appendSpreadOfParameterFindSrc,
	})

	assertAppliedKeys(t, ctx, "items")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_AppendOfUnknownArgumentsKeysNothing: an append
// whose arguments are all unknown (two parameters) carries no option the
// scanner can name.
func TestAppliedPushdownReads_AppendOfUnknownArgumentsKeysNothing(t *testing.T) {
	t.Parallel()

	ctx := typedPushdownContext(t, map[string]string{
		"app/tasks.go": appendUnknownArgsReaderSrc,
	})

	assertAppliedKeys(t, ctx)
	assertSoleQueryApplied(t, ctx, false)
	assertPushdownCredit(t, ctx, false)
}
