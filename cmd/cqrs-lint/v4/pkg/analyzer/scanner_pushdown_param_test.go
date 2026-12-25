package analyzer_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// paramQuerySrc declares the fixture's single Query over "task_views",
// sorted on a field: only a read that applies a sort or filter makes the
// declaration live.
const paramQuerySrc = `package app

import "test.example/go-cqrs-lite/metaengine"

type findTasks struct{}
type TaskView struct{}

func taskViewsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"task_views",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}
`

// paramAppSrc wraps body in a file of package app that imports context and
// the metaengine stub.
func paramAppSrc(body string) string {
	return `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
)

` + body
}

// The package-level helper under test: the option slice is its third
// parameter (the variadic shape forwards single options instead).
const (
	paramHeldDecl         = `func held(ctx context.Context, store *metaengine.Store, opts []metaengine.ScanOption) ([]TaskView, error)`
	paramHeldVariadicDecl = `func held(ctx context.Context, store *metaengine.Store, opts ...metaengine.ScanOption) ([]TaskView, error)`
)

// paramHelperSrc is the function helper: it opens the typed reader and
// spreads its option parameter into the Scan.
func paramHelperSrc(decl string) string {
	return paramAppSrc(decl + ` {
	reader := metaengine.NewReader[TaskView](store, "task_views")
	return reader.Scan(ctx, opts...)
}
`)
}

// paramMethodSrc is the method helper (s *OwnershipService) heldWhere. With a
// seed, the read's options are an append container seeded with that option
// which spreads the helper's option parameter (the consumer shape); without
// one, a bare spread.
func paramMethodSrc(seed string) string {
	read := `opts...`
	if seed != "" {
		read = `append([]metaengine.ScanOption{` + seed + `}, opts...)...`
	}

	return paramAppSrc(`type OwnershipService struct{ store *metaengine.Store }

func (s *OwnershipService) heldWhere(
	ctx context.Context,
	opts []metaengine.ScanOption,
) ([]TaskView, error) {
	reader := metaengine.NewReader[TaskView](s.store, "task_views")
	return reader.Scan(ctx, ` + read + `)
}
`)
}

// paramHelperContext builds the typed fixture: the Query declaration, the
// helper in helperFile and its callers in "app/b_caller.go" (none when
// callerSrc is empty). A helper in "app/z_helper.go" is scanned after them.
func paramHelperContext(
	t *testing.T,
	helperFile, helperSrc, callerSrc string,
) *analyzer.AnalysisContext {
	t.Helper()

	sources := map[string]string{"app/a_query.go": paramQuerySrc, helperFile: helperSrc}
	if callerSrc != "" {
		sources["app/b_caller.go"] = paramAppSrc(callerSrc)
	}

	return typedPushdownContext(t, sources)
}

// TestAppliedPushdownReads_ParamHelperCallerPassingFilterKeysTheValueType:
// the helper spreads its option slice parameter into the read, so the read
// applies nothing where it sits; the caller passing a WithFilter applies the
// pushdown, and the reader's value type is keyed.
func TestAppliedPushdownReads_ParamHelperCallerPassingFilterKeysTheValueType(t *testing.T) {
	t.Parallel()

	ctx := paramHelperContext(t, "app/b_helper.go", paramHelperSrc(paramHeldDecl), `
func caller(ctx context.Context, store *metaengine.Store) {
	_, _ = held(ctx, store, []metaengine.ScanOption{metaengine.WithFilter("owner", "eq", "x")})
}
`)

	assertAppliedKeys(t, ctx, "TaskView")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_ParamHelperMethodCallerBuildingOptsKeysTheValueType:
// the method form. The call is matched by receiver type and method name, and
// the argument is an identifier the caller's body builds.
func TestAppliedPushdownReads_ParamHelperMethodCallerBuildingOptsKeysTheValueType(t *testing.T) {
	t.Parallel()

	ctx := paramHelperContext(t, "app/b_helper.go", paramMethodSrc(""), `
func caller(ctx context.Context, s *OwnershipService) {
	opts := []metaengine.ScanOption{metaengine.WithFilter("owner", "eq", "x")}
	_, _ = s.heldWhere(ctx, opts)
}
`)

	assertAppliedKeys(t, ctx, "TaskView")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_ParamHelperAppendContainerScannedAfterCallerKeysTheValueType:
// the consumer shape. The helper's read spreads an append container seeded
// with a limit, the caller passes a filter, and the helper lives in a file
// scanned after the caller.
func TestAppliedPushdownReads_ParamHelperAppendContainerScannedAfterCallerKeysTheValueType(
	t *testing.T,
) {
	t.Parallel()

	ctx := paramHelperContext(t, "app/z_helper.go",
		paramMethodSrc("metaengine.WithLimit(0)"), `
func caller(ctx context.Context, s *OwnershipService) ([]TaskView, error) {
	return s.heldWhere(ctx, []metaengine.ScanOption{metaengine.WithFilter("OwnerPartyID", "eq", "party")})
}
`)

	assertAppliedKeys(t, ctx, "TaskView")
	assertSoleQueryApplied(t, ctx, true)
	assertPushdownCredit(t, ctx, true)
}

// TestAppliedPushdownReads_ParamHelperWithoutEvidenceKeysNothing: the call
// site decides, so a caller passing no pushdown option, passing its own
// parameter on, or a method of the helper's name on another receiver type
// keys nothing; nor does a helper nobody calls or a variadic parameter.
func TestAppliedPushdownReads_ParamHelperWithoutEvidenceKeysNothing(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		helperSrc string
		callerSrc string
	}{
		{
			name:      "caller passes a limit only",
			helperSrc: paramHelperSrc(paramHeldDecl),
			callerSrc: `
func caller(ctx context.Context, store *metaengine.Store) {
	_, _ = held(ctx, store, []metaengine.ScanOption{metaengine.WithLimit(10)})
}`,
		},
		{
			name:      "caller passes its own parameter on",
			helperSrc: paramHelperSrc(paramHeldDecl),
			callerSrc: `
func caller(ctx context.Context, store *metaengine.Store, opts []metaengine.ScanOption) {
	_, _ = held(ctx, store, opts)
}`,
		},
		{name: "helper is never called", helperSrc: paramHelperSrc(paramHeldDecl)},
		{
			name:      "method of the helper's name on another receiver",
			helperSrc: paramHelperSrc(paramHeldDecl),
			callerSrc: `
type OtherService struct{}

func (o *OtherService) held(_ context.Context, _ []metaengine.ScanOption) {}

func caller(ctx context.Context, store *metaengine.Store, o *OtherService) {
	_, _ = held(ctx, store, nil)
	o.held(ctx, []metaengine.ScanOption{metaengine.WithFilter("owner", "eq", "x")})
}`,
		},
		{
			name:      "variadic parameter forwards single options",
			helperSrc: paramHelperSrc(paramHeldVariadicDecl),
			callerSrc: `
func caller(ctx context.Context, store *metaengine.Store) {
	_, _ = held(ctx, store, metaengine.WithFilter("owner", "eq", "x"))
}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := paramHelperContext(t, "app/b_helper.go", tc.helperSrc, tc.callerSrc)

			assertAppliedKeys(t, ctx)
			assertSoleQueryApplied(t, ctx, false)
			assertPushdownCredit(t, ctx, false)
		})
	}
}

// paramFindHelperSrc is the system.Find form: the helper takes the Find
// options as a slice parameter and the caller passes an OrderBy, so the
// collection is keyed. The qualifiers are the given import lines: the stub
// paths for a typed context, the real module paths for the syntax-only one.
func paramFindHelperSrc(metaengineImport, systemImport string) string {
	return `package app

import (
	"context"

	` + metaengineImport + `
	` + systemImport + `
)

type findTasks struct{}
type TaskView struct{}

func itemsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"items",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func items(ctx context.Context, sys *system.System, opts []system.FindOption) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, "items", opts...)
}

func caller(ctx context.Context, sys *system.System) {
	_, _ = items(ctx, sys, []system.FindOption{system.OrderBy("score", true)})
}
`
}

// TestAppliedPushdownReads_ParamHelperFindCallerPassingOrderByKeysTheCollection:
// the system.Find form keys the collection, in a typed context and in a
// syntax-only one, where a function call still resolves by name.
func TestAppliedPushdownReads_ParamHelperFindCallerPassingOrderByKeysTheCollection(t *testing.T) {
	t.Parallel()

	const (
		stubMetaengine = `"test.example/go-cqrs-lite/metaengine"`
		stubSystem     = `"test.example/go-cqrs-lite/system"`
		realMetaengine = `metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"`
		realSystem     = `system "github.com/larsartmann/go-cqrs-lite/system/v4"`
	)

	typed := typedPushdownContext(t, map[string]string{
		"app/items.go": paramFindHelperSrc(stubMetaengine, stubSystem),
	})
	assertAppliedKeys(t, typed, "items")
	assertSoleQueryApplied(t, typed, true)
	assertPushdownCredit(t, typed, true)

	syntax := analyzer.BuildContextFromSource(t, map[string]string{
		"app/items.go": paramFindHelperSrc(realMetaengine, realSystem),
	})
	assertAppliedKeys(t, syntax, "items")
	assertSoleQueryApplied(t, syntax, true)
	assertPushdownCredit(t, syntax, true)
}
