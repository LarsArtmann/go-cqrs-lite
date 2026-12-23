package adoption_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/adoption"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// f034TypedContext builds a typed context over the stub packages plus the
// given app sources, so receiver static types and import paths resolve.
func f034TypedContext(t *testing.T, sources map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	stubs := map[string]string{
		"go-cqrs-lite/metaengine/pushdown.go": f034MetaengineStubSrc,
		"go-cqrs-lite/system/runtime.go":      f034SystemStubSrc,
		"findx/find.go":                       f034LookalikeStubSrc,
	}
	maps.Copy(stubs, sources)

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", stubs)
	t.Cleanup(cleanup)

	return ctx
}

// f034Findings runs the detector on ctx and asserts exactly want findings.
func f034Findings(t *testing.T, ctx *analyzer.AnalysisContext, want int) []finding.Finding {
	t.Helper()

	findings := ruletest.RunDetector(t, adoption.NewF034Detector(ctx))
	ruletest.AssertRule(t, findings, "F034", want)

	if len(findings) != want {
		t.Fatalf("expected exactly %d finding(s), got %d", want, len(findings))
	}

	return findings
}

// f034AssertRegistered checks that the registry recorded want Query
// declarations: a silent run must be the rule's verdict, not a fixture the
// scanner never saw.
func f034AssertRegistered(t *testing.T, ctx *analyzer.AnalysisContext, want int) {
	t.Helper()

	if got := len(ctx.Registry.MetaengineQueries); got != want {
		t.Fatalf("registry recorded %d Query declarations, want %d", got, want)
	}
}

// f034Line returns the 1-indexed line of needle in src.
func f034Line(t *testing.T, src, needle string) int {
	t.Helper()

	for i, line := range strings.Split(src, "\n") {
		if strings.Contains(line, needle) {
			return i + 1
		}
	}

	t.Fatalf("f034 fixture: %q not found", needle)

	return 0
}

// f034AssertAnchorAndClass checks the finding's anchor (the Query
// declaration's file, line and column), its severity and its confidence.
func f034AssertAnchorAndClass(
	t *testing.T,
	f finding.Finding,
	src string,
) {
	t.Helper()

	if f.Severity != finding.SeverityInfo {
		t.Errorf("severity = %s, want info (the code is correct; only the declaration is unused)",
			f.Severity)
	}

	if f.Confidence != finding.ConfidenceMedium {
		t.Errorf("confidence = %s, want medium (an option spread into a read is invisible)",
			f.Confidence)
	}

	if !strings.HasSuffix(string(f.Position.File), "app/tasks.go") {
		t.Errorf("anchored in %q, want app/tasks.go (the declaration)", f.Position.File)
	}

	wantLine := f034Line(t, src, "metaengine.Query[findTasks, TaskView]")
	if f.Position.Line != wantLine {
		t.Errorf("line = %d, want %d (the Query call)", f.Position.Line, wantLine)
	}

	rawLine := strings.Split(src, "\n")[wantLine-1]
	if want := strings.Index(rawLine, "metaengine.Query") + 1; f.Position.Column != want {
		t.Errorf("column = %d, want %d (the Query call's column)", f.Position.Column, want)
	}
}

// TestF034_AppliedOrderByStaysSilent: a read of the collection that passes
// system.OrderBy applies the declared sort.
func TestF034_AppliedOrderByStaysSilent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/tasks.go": f034SyntaxSrc(f034SortDecl, `system.OrderBy("priority", true)`),
	})
	f034AssertRegistered(t, ctx, 1)

	f034Findings(t, ctx, 0)
}

// TestF034_FindWithLimitOnlyFires: the same declaration read with a limit
// alone is dead configuration; the finding names the collection.
func TestF034_FindWithLimitOnlyFires(t *testing.T) {
	t.Parallel()

	src := f034SyntaxSrc(f034SortDecl, "system.Limit(10)")
	ctx := analyzer.BuildContextFromSource(t, map[string]string{"app/tasks.go": src})
	f034AssertRegistered(t, ctx, 1)

	f := f034Findings(t, ctx, 1)[0]

	if want := `Declared sort/filter on "tasks" is never applied: no read of the ` +
		`collection passes system.OrderBy/Where or a reader WithSort/WithFilter, ` +
		`so the planned index or ordering is unused`; f.Message != want {
		t.Errorf("message = %q\nwant %q", f.Message, want)
	}

	if want := `Pass system.OrderBy(field, system.Asc) or system.Where on the ` +
		`system.Find that reads "tasks", or metaengine.WithSort/WithFilter on the ` +
		`typed reader; or drop the declaration and sort in Go.`; f.Suggestion != want {
		t.Errorf("suggestion = %q\nwant %q", f.Suggestion, want)
	}

	f034AssertAnchorAndClass(t, f, src)
}

// TestF034_ReportsOnlyTheUnappliedDeclarations: two declarations, one read
// applying its filter and one applying nothing: exactly the dead one fires.
func TestF034_ReportsOnlyTheUnappliedDeclarations(t *testing.T) {
	t.Parallel()

	src := f034TwoCollectionsSrc()
	ctx := analyzer.BuildContextFromSource(t, map[string]string{"app/tasks.go": src})
	f034AssertRegistered(t, ctx, 2)

	f := f034Findings(t, ctx, 1)[0]

	if !strings.Contains(f.Message, `on "tasks" is never applied`) {
		t.Errorf("message = %q, want it to name the unapplied collection %q", f.Message, "tasks")
	}

	if want := f034Line(t, src, `metaengine.Query[findTasks, TaskView]`); f.Position.Line != want {
		t.Errorf("line = %d, want %d (the tasks declaration)", f.Position.Line, want)
	}
}

// TestF034_ConstantCollection: the collection named through a constant on
// both sides resolves; a read applying nothing fires, a Where silences.
func TestF034_ConstantCollection(t *testing.T) {
	t.Parallel()

	t.Run("limit only fires", func(t *testing.T) {
		t.Parallel()

		ctx := f034TypedContext(t, map[string]string{
			"app/tasks.go": f034ConstCollectionSrc("system.Limit(10)"),
		})
		f034AssertRegistered(t, ctx, 1)

		f := f034Findings(t, ctx, 1)[0]
		if !strings.Contains(f.Message, `Declared sort/filter on "tasksCollection" is never applied`) {
			t.Errorf("message = %q, want it to name the declared collection %q",
				f.Message, "tasksCollection")
		}
	})

	t.Run("where silences", func(t *testing.T) {
		t.Parallel()

		ctx := f034TypedContext(t, map[string]string{
			"app/tasks.go": f034ConstCollectionSrc(`system.Where("status", "open")`),
		})
		f034AssertRegistered(t, ctx, 1)

		f034Findings(t, ctx, 0)
	})
}

// TestF034_TypedReaderApplyingSortStaysSilent: a typed reader whose value
// type is the Query's result type applies the pushdown; a reader of another
// type reads another collection's rows and leaves the declaration unapplied.
func TestF034_TypedReaderApplyingSortStaysSilent(t *testing.T) {
	t.Parallel()

	t.Run("matching value type silences", func(t *testing.T) {
		t.Parallel()

		ctx := f034TypedContext(t, map[string]string{
			"app/tasks.go": f034ReaderScanSrc("TaskView"),
		})
		f034AssertRegistered(t, ctx, 1)

		f034Findings(t, ctx, 0)
	})

	t.Run("other value type fires", func(t *testing.T) {
		t.Parallel()

		ctx := f034TypedContext(t, map[string]string{
			"app/tasks.go": f034ReaderScanSrc("OtherView"),
		})
		f034AssertRegistered(t, ctx, 1)

		f034Findings(t, ctx, 1)
	})
}

// TestF034_QueryWithoutPushdownStaysSilent: a Query that declares neither
// SortOnField nor FilterOnField asks the planner for nothing and cannot go
// unused.
func TestF034_QueryWithoutPushdownStaysSilent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/tasks.go": f034SyntaxSrc("", "system.Limit(10)"),
	})
	f034AssertRegistered(t, ctx, 1)

	if q := ctx.Registry.MetaengineQueries[0]; q.HasSortOnField || q.HasFilterOnField {
		t.Fatalf("fixture declares a pushdown option (%+v); the case needs a plain Query", q)
	}

	f034Findings(t, ctx, 0)
}

// TestF034_FindOfAnotherPackageLeavesDeclarationUnapplied: another
// package's Find imported under the name `system` is told apart by import
// path and applies nothing; the real package under an alias applies it.
func TestF034_FindOfAnotherPackageLeavesDeclarationUnapplied(t *testing.T) {
	t.Parallel()

	t.Run("lookalike fires", func(t *testing.T) {
		t.Parallel()

		ctx := f034TypedContext(t, map[string]string{
			"app/tasks.go": f034LookalikeFindSrc("", ""),
		})
		f034AssertRegistered(t, ctx, 1)

		f034Findings(t, ctx, 1)
	})

	t.Run("real package under an alias silences", func(t *testing.T) {
		t.Parallel()

		src := f034LookalikeFindSrc(f034RealSystemImport, f034RealSystemRead)
		ctx := f034TypedContext(t, map[string]string{"app/tasks.go": src})
		f034AssertRegistered(t, ctx, 1)

		f034Findings(t, ctx, 0)
	})
}

// TestF034_TestFileOnlyStaysSilent: test files are never scanned into the
// registry, so a declaration that exists only in a _test.go is out of scope.
// The control (the same source as a production file) proves the zero is the
// test-file scope, not a fixture that never registers.
func TestF034_TestFileOnlyStaysSilent(t *testing.T) {
	t.Parallel()

	src := f034SyntaxSrc(f034SortDecl, "")

	testCtx := analyzer.BuildContextFromSource(t, map[string]string{"app/tasks_test.go": src})
	f034AssertRegistered(t, testCtx, 0)
	f034Findings(t, testCtx, 0)

	prodCtx := analyzer.BuildContextFromSource(t, map[string]string{"app/tasks.go": src})
	f034AssertRegistered(t, prodCtx, 1)
	f034Findings(t, prodCtx, 1)
}
