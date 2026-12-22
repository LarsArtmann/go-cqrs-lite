package architecture_test

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// --- E024: a write path decides from a projection before it dispatches ---

// e024Context builds a typed analysis of the stub packages, the shared
// facade, and the given application files.
func e024Context(t *testing.T, appFiles map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	sources := map[string]string{
		"stub/go-cqrs-lite/system/system.go":              e024SystemStub,
		"stub/go-cqrs-lite/metaengine/metaengine.go":      e024MetaengineStub,
		"stub/go-error-family/errorfamily/errorfamily.go": e024ErrorFamilyStub,
		"sys.go": e024SupportSrc,
	}
	maps.Copy(sources, appFiles)

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	t.Cleanup(cleanup)

	return ctx
}

// e024Findings runs the detector over the application files.
func e024Findings(t *testing.T, appFiles map[string]string) []finding.Finding {
	t.Helper()

	return ruletest.RunDetector(t, architecture.NewE024Detector(e024Context(t, appFiles)))
}

// e024Line returns the 1-based number of the first line of src holding substr.
func e024Line(src, substr string) int {
	before, _, _ := strings.Cut(src, substr)

	return strings.Count(before, "\n") + 1
}

// e024File returns the loaded file with the given base name.
func e024File(t *testing.T, ctx *analyzer.AnalysisContext, name string) *analyzer.GoFile {
	t.Helper()

	for _, gf := range ctx.GoFiles {
		if filepath.Base(gf.Path) == name {
			return gf
		}
	}

	t.Fatalf("file %s was not loaded", name)

	return nil
}

func TestE024_FiresOnHandlerGuardAtReadSite(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"guard.go": e024GuardSrc})
	ruletest.AssertRule(t, findings, "E024", 1)

	if len(findings) != 1 {
		return
	}

	// Anchored at the read, not at the guard or the dispatch; a handler
	// guard is reported with high confidence.
	if got, want := findings[0].Position.Line, e024Line(e024GuardSrc, "a.sys.GetContact("); got != want {
		t.Errorf("finding is anchored at line %d, want the read site at line %d", got, want)
	}

	if findings[0].Confidence != finding.ConfidenceHigh {
		t.Errorf("handler guard confidence is %s, want high", findings[0].Confidence)
	}

	if !strings.Contains(findings[0].Message, `write path "addContact" decides from projection "GetContact"`) {
		t.Errorf("message must name the function and the projection: %s", findings[0].Message)
	}
}

func TestE024_FiresOnUniquenessScan(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"scan.go": e024ScanSrc})
	ruletest.AssertRule(t, findings, "E024", 1)

	// The plain error propagation is no guard; the scan alone reports.
	if len(findings) == 1 && !strings.Contains(findings[0].Message, `"FindContacts"`) {
		t.Errorf("message must name the scanned projection: %s", findings[0].Message)
	}
}

// The break form is invisible to the use classification: only the scan
// shape (a loop over the rows that stops at a match) reports it.
func TestE024_FiresOnUniquenessScanWithBreak(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"scan.go": e024ScanBreakSrc})
	ruletest.AssertRule(t, findings, "E024", 1)

	if len(findings) == 1 && findings[0].Confidence != finding.ConfidenceHigh {
		t.Errorf("uniqueness scan confidence is %s, want high", findings[0].Confidence)
	}
}

func TestE024_SilentOnPlainErrorPropagation(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e024Findings(t, map[string]string{"update.go": e024PropagateSrc}), "E024", 0)
}

func TestE024_SilentOnReadAfterDispatch(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e024Findings(t, map[string]string{"show.go": e024ReadAfterDispatchSrc}), "E024", 0)
}

func TestE024_SilentOnJournalFold(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e024Findings(t, map[string]string{"journal.go": e024JournalSrc}), "E024", 0)
}

func TestE024_SilentOnGuardWithoutDispatchAfter(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e024Findings(t, map[string]string{"show.go": e024ShowSrc}), "E024", 0)
}

// A value guard outside a handler is neither a scan nor a handler shape:
// it is reported, with medium confidence.
func TestE024_MediumConfidenceOutsideHandler(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"ensure.go": e024ValueGuardSrc})
	ruletest.AssertRule(t, findings, "E024", 1)

	if len(findings) == 1 && findings[0].Confidence != finding.ConfidenceMedium {
		t.Errorf("non-handler guard confidence is %s, want medium", findings[0].Confidence)
	}
}

func TestE024_FiresPerGuardRead(t *testing.T) {
	t.Parallel()

	findings := e024Findings(t, map[string]string{"both.go": e024TwoGuardsSrc})
	ruletest.AssertRule(t, findings, "E024", 2)

	if len(findings) == 2 && findings[0].Position.Line >= findings[1].Position.Line {
		t.Error("the findings must follow the reads in source order")
	}
}

// The same source is a finding as production code, so the test-file flag,
// not the fixture, is what silences it.
func TestE024_SilentOnTestFileSource(t *testing.T) {
	t.Parallel()

	ctx := e024Context(t, map[string]string{"guard.go": e024GuardSrc})
	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE024Detector(ctx)), "E024", 1)

	e024File(t, ctx, "guard.go").IsTest = true
	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE024Detector(ctx)), "E024", 0)
}
