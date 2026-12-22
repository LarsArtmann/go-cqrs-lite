package adoption_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/adoption"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// buildScanFixtureContext loads the committed scanfixture module (real go.mod,
// metaengine replace) so Scan receivers carry genuine static types — the
// typed-path harness BuildContextFromSource cannot provide (empty types.Info).
func buildScanFixtureContext(t *testing.T) *analyzer.AnalysisContext {
	t.Helper()

	t.Setenv("GOWORK", "off")

	fixture, err := filepath.Abs("../../../testdata/scanfixture")
	if err != nil {
		t.Fatalf("abs fixture path: %v", err)
	}
	if _, err := os.Stat(filepath.Join(fixture, "go.mod")); err != nil {
		t.Fatalf("scan fixture missing (expected committed testdata): %v", err)
	}

	ctx, err := analyzer.BuildContext(fixture)
	if err != nil {
		t.Fatalf("BuildContext(scanfixture): %v", err)
	}
	if len(ctx.LoadErrors) > 0 {
		t.Fatalf("scan fixture loaded with errors: %v", ctx.LoadErrors)
	}

	return ctx
}

// scanFixtureAnchorLine returns the 1-indexed line of the coached
// TypedReader scan (`r.Scan(ctx)` inside readAll) in the committed
// scanfixture — derived at runtime so these tests pin by receiver TYPE,
// not by line proximity: editing the fixture above the loops must not
// break them.
func scanFixtureAnchorLine(t *testing.T) int {
	t.Helper()

	src, err := os.ReadFile(filepath.Join("../../../testdata/scanfixture/main.go"))
	if err != nil {
		t.Fatalf("read scanfixture: %v", err)
	}
	for i, line := range strings.Split(string(src), "\n") {
		if strings.Contains(line, "r.Scan(ctx)") {
			return i + 1
		}
	}
	t.Fatalf("scanfixture: coached TypedReader scan (r.Scan(ctx)) not found")
	return 0
}

func TestF031_ScanWithoutLimitFires(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import (
	"context"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

func readAll(ctx context.Context, r *metaengine.TypedReader[int]) {
	_, _ = r.Scan(ctx)
}
`,
	})

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 1)
}

func TestF031_BufioScannerScanDoesNotFire(t *testing.T) {
	// Not parallel: buildScanFixtureContext sets GOWORK via t.Setenv.

	// Typed-path proof: real static types from the committed fixture module.
	// The bufio loop and the TypedReader Scan live in the same file — exactly
	// one finding (the reader scan) may fire, proving the bufio receiver was
	// excluded by type, not by absence of Scan calls. The anchor line is
	// derived from the fixture source, not hard-coded.
	ctx := buildScanFixtureContext(t)

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 1)

	if len(findings) != 1 {
		t.Fatalf("expected exactly 1 finding, got %d", len(findings))
	}
	if want := "main.go"; filepath.Base(string(findings[0].Position.File)) != want {
		t.Errorf("finding anchored at %s, want %s (the TypedReader scan, not the bufio loop)",
			findings[0].Position.File, want)
	}
	if want := scanFixtureAnchorLine(t); findings[0].Position.Line != want {
		t.Errorf(
			"finding anchored at line %d, want %d (the readAll body) — the bufio loop must be excluded by type",
			findings[0].Position.Line,
			want,
		)
	}
}

func TestF031_SqlRowsScanDoesNotFire(t *testing.T) {
	// Not parallel: buildScanFixtureContext sets GOWORK via t.Setenv.

	// Typed-path proof: the database/sql iteration loop (the CV sqlite event
	// store shape) lives in the same fixture file as the coached TypedReader
	// Scan — exactly one finding may fire, and it must anchor at the reader
	// scan (located at runtime), proving the *sql.Rows receiver was excluded
	// by type, not by absence of Scan calls.
	ctx := buildScanFixtureContext(t)

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 1)

	if len(findings) != 1 {
		t.Fatalf("expected exactly 1 finding, got %d", len(findings))
	}
	if want := scanFixtureAnchorLine(t); findings[0].Position.Line != want {
		t.Errorf(
			"finding anchored at line %d, want %d (the readAll body) — the *sql.Rows loop must be excluded by type",
			findings[0].Position.Line,
			want,
		)
	}
}

func TestF031_WithLimitPresentStaysSilent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import (
	"context"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

func readPage(ctx context.Context, r *metaengine.TypedReader[int]) {
	_, _ = r.Scan(ctx, metaengine.WithLimit(50))
}
`,
	})

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 0)
}

func TestF031_OperatorCeilingSuppresses(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import (
	"context"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

func compose() {
	_, _ = metaengine.Plan(nil, metaengine.WithDefaultLimit(500))
}

func readAll(ctx context.Context, r *metaengine.TypedReader[int]) {
	_, _ = r.Scan(ctx)
}
`,
	})

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 0)
}

func TestF031_ScanSecondArgPositionWithLimitSilences(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import (
	"context"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

func readFiltered(ctx context.Context, r *metaengine.TypedReader[int]) {
	_, _ = r.Scan(ctx, metaengine.WithFilter("status", metaengine.FilterEq, "open"), metaengine.WithLimit(0))
}
`,
	})

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 0)
}

// systemFindFixtureSource renders a main.go importing both stubs F031 gates
// on: metaengine (scope activation) and system (the canonical Find read).
// The first body line lands on fixture line 10.
func systemFindFixtureSource(body string) map[string]string {
	return map[string]string{"main.go": `package main

import (
	"context"

	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

` + body}
}

func TestF031_SystemFindWithoutLimitFires(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, systemFindFixtureSource(
		`func findTasks(ctx context.Context, sys *system.System) {
	_, _ = system.Find[int](ctx, sys, "tasks")
}
`,
	))

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 1)

	if want := 11; findings[0].Position.Line != want {
		t.Errorf("finding anchored at line %d, want %d (the system.Find call)",
			findings[0].Position.Line, want)
	}
}

func TestF031_SystemFindWithLimitStaysSilent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, systemFindFixtureSource(
		`func findTasks(ctx context.Context, sys *system.System) {
	_, _ = system.Find[int](ctx, sys, "tasks", system.Limit(10))
}
`,
	))

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 0)
}

func TestF031_SystemFindUnlimitedStaysSilent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, systemFindFixtureSource(
		`func findAllTasks(ctx context.Context, sys *system.System) {
	_, _ = system.Find[int](ctx, sys, "tasks", system.Unlimited())
}
`,
	))

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 0)
}

func TestF031_SystemFindExactStaysSilent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, systemFindFixtureSource(
		`func findExactly(ctx context.Context, sys *system.System) {
	_, _ = system.Find[int](ctx, sys, "tasks", system.Exact())
}
`,
	))

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 0)
}

func TestF031_OtherPackageFindDoesNotFire(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, systemFindFixtureSource(
		`func findCached(ctx context.Context, c *cache.Cache, k string) {
	_, _ = cache.Find[int](ctx, c, k)
}
`,
	))

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 0)
}

func TestF031_SystemFindOptionSpreadStaysSilent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, systemFindFixtureSource(
		`func findTasks(ctx context.Context, sys *system.System, opts ...system.FindOption) {
	_, _ = system.Find[int](ctx, sys, "tasks", opts...)
}
`,
	))

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 0)
}

func TestF031_ReportsOnlyFirstUncappedReadPerScope(t *testing.T) {
	t.Parallel()

	// The detector reports the FIRST hit per module scope: the Scan fires,
	// the system.Find after it stays unreported (both are uncapped).
	ctx := analyzer.BuildContextFromSource(t, systemFindFixtureSource(
		`func readAll(ctx context.Context, r *metaengine.TypedReader[int]) {
	_, _ = r.Scan(ctx)
}

func findTasks(ctx context.Context, sys *system.System) {
	_, _ = system.Find[int](ctx, sys, "tasks")
}
`,
	))

	findings := ruletest.RunDetector(t, adoption.NewF031Detector(ctx))
	ruletest.AssertRule(t, findings, "F031", 1)

	if want := 11; findings[0].Position.Line != want {
		t.Errorf("finding anchored at line %d, want %d (the first hit, the Scan)",
			findings[0].Position.Line, want)
	}
}
