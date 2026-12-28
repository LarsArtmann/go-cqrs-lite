package analyzer

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// scanUnresolved parses sources the way BuildContextFromSource does but runs
// no resolve pass: the registry carries what the scan recorded alone, so a
// post-pass can be run by hand and its effect observed.
func scanUnresolved(t *testing.T, sources map[string]string) *AnalysisContext {
	t.Helper()

	return scanSources(t, sources, func(filename string) string {
		return "test.example/" + strings.TrimSuffix(filename, ".go")
	})
}

// pushdownResolveQuerySrc declares the fixture's single sorted Query over
// "tasks": only a read that applies the sort or filter makes it live. The
// qualifier is literally `metaengine` because the syntax-only load has no
// type information, so the package match falls back to the name.
const pushdownResolveQuerySrc = `package app

import metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"

type findTasks struct{}
type TaskView struct{}

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"tasks",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}
`

// pushdownResolveFindSrc reads "tasks" through system.Find with options.
func pushdownResolveFindSrc(options string) string {
	return `package app

import (
	"context"

	system "github.com/larsartmann/go-cqrs-lite/system/v4"
)

type TaskView struct{}

func tasks(ctx context.Context, sys *system.System) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, "tasks", ` + options + `)
}
`
}

// pushdownResolveByNameSrc sorts a collection the caller names: a parameter
// is no collection, so the read keys nothing although it sorts.
const pushdownResolveByNameSrc = `package app

import (
	"context"

	system "github.com/larsartmann/go-cqrs-lite/system/v4"
)

type TaskView struct{}

func byName(ctx context.Context, sys *system.System, collection string) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, collection, system.OrderBy("priority", true))
}
`

// pushdownResolveHelperSrc is the parametrized read: the helper spreads its
// option slice parameter into the read, so the read applies nothing where
// it sits and only its callers decide.
const pushdownResolveHelperSrc = `package app

import (
	"context"

	system "github.com/larsartmann/go-cqrs-lite/system/v4"
)

type TaskView struct{}

func held(ctx context.Context, sys *system.System, opts []system.FindOption) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, "tasks", opts...)
}
`

// pushdownResolveCallerSrc calls the helper with the given options. The
// caller sits in b_caller.go, scanned before the helper's z_helper.go, so
// its call site can only be replayed by the post-pass.
func pushdownResolveCallerSrc(options string) string {
	return `package app

import (
	"context"

	system "github.com/larsartmann/go-cqrs-lite/system/v4"
)

func caller(ctx context.Context, sys *system.System) {
	_, _ = held(ctx, sys, []system.FindOption{` + options + `})
}
`
}

// appliedPushdownResolveCase is one read shape and the keys the post-pass
// must publish for it.
type appliedPushdownResolveCase struct {
	name    string
	sources map[string]string
	want    []string
	applied bool // HasAppliedPushdownRead on the declaration afterwards
}

// appliedPushdownResolveCases are the read shapes the post-pass keys: a read
// applying its option directly, a helper's caller applying it (the helper
// scanned after the caller), and the reads that key nothing.
var appliedPushdownResolveCases = []appliedPushdownResolveCase{ //nolint:gochecknoglobals // constant fixture table
	{
		name: "read applying its sort keys the collection",
		sources: map[string]string{
			"app/a_query.go": pushdownResolveQuerySrc,
			"app/b_read.go":  pushdownResolveFindSrc(`system.OrderBy("priority", true)`),
		},
		want:    []string{"tasks"},
		applied: true,
	},
	{
		name: "read with a limit only keys nothing",
		sources: map[string]string{
			"app/a_query.go": pushdownResolveQuerySrc,
			"app/b_read.go":  pushdownResolveFindSrc(`system.Limit(10)`),
		},
	},
	{
		name: "caller applying the filter keys the helper's read",
		sources: map[string]string{
			"app/a_query.go":  pushdownResolveQuerySrc,
			"app/b_caller.go": pushdownResolveCallerSrc(`system.Where("status", "open")`),
			"app/z_helper.go": pushdownResolveHelperSrc,
		},
		want:    []string{"tasks"},
		applied: true,
	},
	{
		name: "caller passing a limit only keys nothing",
		sources: map[string]string{
			"app/a_query.go":  pushdownResolveQuerySrc,
			"app/b_caller.go": pushdownResolveCallerSrc(`system.Limit(10)`),
			"app/z_helper.go": pushdownResolveHelperSrc,
		},
	},
	{
		name: "collection named by a parameter keys nothing",
		sources: map[string]string{
			"app/a_query.go": pushdownResolveQuerySrc,
			"app/b_read.go":  pushdownResolveByNameSrc,
		},
	},
}

// TestResolveAppliedPushdownReads pins the post-pass on a scanned, unresolved
// registry: the scan alone publishes no key; the pass publishes exactly the
// keys of the reads that apply a sort or filter, directly or through a
// caller of a parametrized helper scanned after it, which turns the declared
// Query live; it drains its pending lists, and a second run changes nothing.
func TestResolveAppliedPushdownReads(t *testing.T) {
	t.Parallel()

	for _, tt := range appliedPushdownResolveCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			reg := scanUnresolved(t, tt.sources).Registry
			if len(reg.MetaengineQueries) != 1 {
				t.Fatalf("scan recorded %d Query declarations, want 1", len(reg.MetaengineQueries))
			}

			assertAppliedPushdownKeys(t, reg, nil)

			ResolveAppliedPushdownReads(reg)

			assertAppliedPushdownKeys(t, reg, tt.want)
			if got := reg.HasAppliedPushdownRead(reg.MetaengineQueries[0]); got != tt.applied {
				t.Errorf("HasAppliedPushdownRead = %t, want %t (keys %v)", got, tt.applied, reg.AppliedPushdownKeys)
			}

			if reg.pendingAppliedPushdownReads != nil || reg.pendingPushdownCallSites != nil {
				t.Errorf("the pass must drain its pending lists: %d reads, %d call sites left",
					len(reg.pendingAppliedPushdownReads), len(reg.pendingPushdownCallSites))
			}

			ResolveAppliedPushdownReads(reg)
			assertAppliedPushdownKeys(t, reg, tt.want)
		})
	}
}

// assertAppliedPushdownKeys fails unless the registry's applied keys are
// exactly want (sorted).
func assertAppliedPushdownKeys(t *testing.T, reg *CQRSRegistry, want []string) {
	t.Helper()

	if got := slices.Sorted(maps.Keys(reg.AppliedPushdownKeys)); !slices.Equal(got, want) {
		t.Errorf("AppliedPushdownKeys = %v, want exactly %v", got, want)
	}
}
