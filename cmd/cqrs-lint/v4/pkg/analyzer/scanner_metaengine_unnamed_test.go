package analyzer_test

import (
	"slices"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// The tests in this file pin the unnamed-result declarations: a
// metaengine.Query[I, R] whose R is not a named type (a map, a slice, a
// pointer, a basic type) must still be registered and published as a
// projection, named after the identifier the call is assigned to, so its
// fold arms reach the coeffect rules (E006, E018, C038, C040). Typed stubs
// through BuildContextWithTypes, pattern of scanner_metaengine_test.go.

func unnamedResultContext(t *testing.T, projectionsSrc string) (*analyzer.AnalysisContext, func()) {
	t.Helper()

	return analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"go-cqrs-lite/metaengine/fold.go": metaengineStubSrc,
		"app/projections.go":              projectionsSrc,
	})
}

// (a) A package-level var assignment names the declaration: the entry is
// registered with an empty ResultType and published under the assigned
// identifier, its arms resolved like any named-result declaration.
func TestMetaengineQuery_UnnamedResultTypeRegistersUnderAssignedVar(t *testing.T) {
	t.Parallel()

	ctx, cleanup := unnamedResultContext(t, `package app

import metaengine "test.example/go-cqrs-lite/metaengine"

type In struct{}

func fold() {}

var RetryCount = metaengine.Query[In, map[string]int64]("col",
	metaengine.OnTyped("command.retried", In{}, fold))
`)
	defer cleanup()

	query := soleMetaengineQuery(t, ctx)
	if query.ResultType != "" {
		t.Errorf("ResultType = %q, want empty for the unnamed map result type", query.ResultType)
	}

	if query.Collection != "col" {
		t.Errorf("Collection = %q, want the collection argument, not the identifier", query.Collection)
	}

	assertFoldArms(t, query, 1, []string{"command.retried"})

	proj := soleMetaengineProjection(t, ctx)
	if proj.Name != "RetryCount" {
		t.Errorf("projection Name = %q, want the assigned identifier RetryCount", proj.Name)
	}

	if !slices.Equal(proj.EventTypes, []string{"command.retried"}) {
		t.Errorf("projection EventTypes = %v, want [command.retried]", proj.EventTypes)
	}
}

// (b) A local var assignment names the declaration too: a slice result type
// declared inside a function is published under the local's name.
func TestMetaengineQuery_UnnamedLocalSliceVarRegistersUnderLocalName(t *testing.T) {
	t.Parallel()

	ctx, cleanup := unnamedResultContext(t, `package app

import metaengine "test.example/go-cqrs-lite/metaengine"

type In struct{}
type FailedRow struct{}

func declareLocal() {
	failureLog := metaengine.Query[In, []FailedRow]("col_failures",
		metaengine.OnTyped("command.failed", FailedRow{}, nil))
	_ = failureLog
}
`)
	defer cleanup()

	query := soleMetaengineQuery(t, ctx)
	if query.ResultType != "" {
		t.Errorf("ResultType = %q, want empty for the slice result type", query.ResultType)
	}

	assertFoldArms(t, query, 1, []string{"command.failed"})

	proj := soleMetaengineProjection(t, ctx)
	if proj.Name != "failureLog" {
		t.Errorf("projection Name = %q, want the local's name failureLog", proj.Name)
	}
}

// (c) An unnamed result type the call site assigns to nothing usable (a
// plain call argument, a blank var) still yields entries, named by the
// fallback the named case uses (the collection), and no panic.
func TestMetaengineQuery_UnassignedUnnamedResultUsesFallbackName(t *testing.T) {
	t.Parallel()

	ctx, cleanup := unnamedResultContext(t, `package app

import metaengine "test.example/go-cqrs-lite/metaengine"

type In struct{}

func register(q metaengine.QueryDecl[In, map[string]int64]) {}

func init() {
	register(metaengine.Query[In, map[string]int64]("col_rejections",
		metaengine.OnTyped("command.rejected", In{}, nil)))

	var _ = metaengine.Query[In, map[string]int64]("col_retried",
		metaengine.OnTyped("command.retried", In{}, nil))
}
`)
	defer cleanup()

	if len(ctx.Registry.MetaengineQueries) != 2 {
		t.Fatalf("MetaengineQueries has %d entries, want 2", len(ctx.Registry.MetaengineQueries))
	}

	if n := len(ctx.Registry.MetaengineProjections); n != 2 {
		t.Fatalf("MetaengineProjections has %d entries, want 2", n)
	}

	for _, proj := range ctx.Registry.MetaengineProjections {
		if proj.Name != "col_rejections" && proj.Name != "col_retried" {
			t.Errorf("projection Name = %q, want the collection fallback", proj.Name)
		}
	}
}

// (d) An unnamed-result declaration adds no pushdown evidence: the applied
// reads stay empty (no empty-string key from the empty result-type name) and
// the declaration earns no pushdown credit.
func TestMetaengineQuery_UnnamedResultAddsNoPushdownKey(t *testing.T) {
	t.Parallel()

	ctx, cleanup := unnamedResultContext(t, `package app

import metaengine "test.example/go-cqrs-lite/metaengine"

type In struct{}

var RetryCount = metaengine.Query[In, map[string]int64]("col",
	metaengine.OnTyped("command.retried", In{}, nil))
`)
	defer cleanup()

	if len(ctx.Registry.MetaengineQueries) != 1 {
		t.Fatalf("MetaengineQueries has %d entries, want 1", len(ctx.Registry.MetaengineQueries))
	}

	if ctx.Registry.AppliedPushdownKeys[""] {
		t.Error("AppliedPushdownKeys holds the empty key")
	}

	if ctx.Registry.AppliedPushdownKeys != nil && len(ctx.Registry.AppliedPushdownKeys) != 0 {
		t.Errorf("AppliedPushdownKeys = %v, want no keys from the declaration", ctx.Registry.AppliedPushdownKeys)
	}

	if ctx.Registry.HasAppliedPushdownRead(ctx.Registry.MetaengineQueries[0]) {
		t.Error("HasAppliedPushdownRead = true for a declaration no read applies")
	}
}
