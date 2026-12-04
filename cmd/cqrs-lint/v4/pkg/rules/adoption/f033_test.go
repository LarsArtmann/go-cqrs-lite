package adoption_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/adoption"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

const f033SystemSource = `package app

import "github.com/larsartmann/go-cqrs-lite/system/v4"

var _ = system.New
`

const f033SimpleCatalogSource = `package app

import "github.com/larsartmann/go-cqrs-lite/catalog/v4/simple"

func docs() *simple.Builder { return simple.New("app", "1.0.0") }
`

const f033BuilderCatalogSource = `package app

import "github.com/larsartmann/go-cqrs-lite/catalog/v4"

func docs() { _ = catalog.NewBuilder("app", "1.0.0") }
`

const f033DeriveSource = `package app

import "github.com/larsartmann/go-cqrs-lite/systemcatalog/v4"

var _ = systemcatalog.DeriveInto
`

// f033Context builds a context whose files all belong to ONE package:
// BuildContextFromSource fabricates a unique PkgPath per file, which would
// split a module-level signal across as many scopes as there are files.
func f033Context(t *testing.T, files map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	ctx := analyzer.BuildContextFromSource(t, files)
	for _, gf := range ctx.GoFiles {
		gf.Pkg.PkgPath = "example.com/app"
	}

	return ctx
}

func f033Line(t *testing.T, src, needle string) int {
	t.Helper()

	for i, line := range strings.Split(src, "\n") {
		if strings.Contains(line, needle) {
			return i + 1
		}
	}

	t.Fatalf("f033 fixture: %q not found", needle)
	return 0
}

func TestF033_SimpleCatalogBesideSystemFiresOnce(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"app.go":   f033SystemSource,
		"docs.go":  f033SimpleCatalogSource,
		"docs2.go": f033BuilderCatalogSource,
	})

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 1)

	f := findings[0]
	if f.Severity != finding.SeverityWarning {
		t.Errorf("severity = %s, want warning (advisory: the catalog still works)", f.Severity)
	}

	if f.Confidence != finding.ConfidenceMedium {
		t.Errorf("confidence = %s, want medium", f.Confidence)
	}

	if !strings.Contains(string(f.Position.File), "docs.go") {
		t.Errorf("anchored in %q, want docs.go (the first hand-registered site)", f.Position.File)
	}

	if want := f033Line(t, f033SimpleCatalogSource, "catalog/v4/simple"); f.Position.Line != want {
		t.Errorf("line = %d, want %d (the catalog/simple import)", f.Position.Line, want)
	}

	for _, want := range []string{"systemcatalog.DeriveInto", "cqrs-lint:ignore(F033)", "disable-reasons"} {
		if !strings.Contains(f.Suggestion, want) {
			t.Errorf("suggestion lacks %q: %s", want, f.Suggestion)
		}
	}
}

func TestF033_NewBuilderBesideSystemFires(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"app.go":  f033SystemSource,
		"docs.go": f033BuilderCatalogSource,
	})

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 1)

	if want := f033Line(t, f033BuilderCatalogSource, "catalog.NewBuilder"); findings[0].Position.Line != want {
		t.Errorf("line = %d, want %d (the NewBuilder call)", findings[0].Position.Line, want)
	}
}

func TestF033_DerivedCatalogSilences(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"app.go":    f033SystemSource,
		"docs.go":   f033SimpleCatalogSource,
		"derive.go": f033DeriveSource,
	})

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 0)
}

func TestF033_TestOnlyCatalogUsageSilences(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"app.go":       f033SystemSource,
		"docs_test.go": f033SimpleCatalogSource,
	})

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 0)
}

func TestF033_HandCatalogWithoutSystemSilences(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"docs.go": f033SimpleCatalogSource,
	})

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 0)
}

func TestF033_SystemTestImportDoesNotBringModuleInScope(t *testing.T) {
	t.Parallel()

	ctx := f033Context(t, map[string]string{
		"app_test.go": f033SystemSource,
		"docs.go":     f033SimpleCatalogSource,
	})

	findings := ruletest.RunDetector(t, adoption.NewF033Detector(ctx))
	ruletest.AssertRule(t, findings, "F033", 0)
}
