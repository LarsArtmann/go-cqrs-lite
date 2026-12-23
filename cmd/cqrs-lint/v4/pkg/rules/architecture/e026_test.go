package architecture_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// --- E026: a multi-command process lives in the delivery layer ---

// e026Context builds a typed analysis of the stub packages, the shared
// facade, the E026 command declarations, and the given application files.
func e026Context(t *testing.T, appFiles map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	sources := map[string]string{
		"stub/go-cqrs-lite/system/system.go":              e024SystemStub,
		"stub/go-cqrs-lite/metaengine/metaengine.go":      e024MetaengineStub,
		"stub/go-error-family/errorfamily/errorfamily.go": e024ErrorFamilyStub,
		"sys.go":      e024SupportSrc,
		"commands.go": e026SupportSrc,
	}
	maps.Copy(sources, appFiles)

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	t.Cleanup(cleanup)

	return ctx
}

// e026Findings runs the detector over the application files.
func e026Findings(t *testing.T, appFiles map[string]string) []finding.Finding {
	t.Helper()

	return ruletest.RunDetector(t, architecture.NewE026Detector(e026Context(t, appFiles)))
}

// e026AssertMessage fails when the finding's message lacks a fragment.
func e026AssertMessage(t *testing.T, f finding.Finding, fragments ...string) {
	t.Helper()

	for _, fragment := range fragments {
		if !strings.Contains(f.Message, fragment) {
			t.Errorf("message must contain %q: %s", fragment, f.Message)
		}
	}
}

// e026AssertAnchor fails when the finding is not anchored at the first line
// of src holding site.
func e026AssertAnchor(t *testing.T, f finding.Finding, src, site string) {
	t.Helper()

	if got, want := f.Position.Line, e024Line(src, site); got != want {
		t.Errorf("finding is anchored at line %d, want the dispatch site at line %d", got, want)
	}
}

// e026AssertShape fails when the finding does not carry the rule's fixed
// metadata: warning severity, high confidence, the process suggestion.
func e026AssertShape(t *testing.T, f finding.Finding) {
	t.Helper()

	if f.Severity != finding.SeverityWarning {
		t.Errorf("severity is %s, want warning", f.Severity)
	}

	if f.Confidence != finding.ConfidenceHigh {
		t.Errorf("confidence is %s, want high", f.Confidence)
	}

	if !strings.Contains(f.Suggestion, "application process") {
		t.Errorf("suggestion must name the application process: %s", f.Suggestion)
	}
}

// e026WritePath returns the write path of the function fn of the loaded file
// name.
func e026WritePath(t *testing.T, ctx *analyzer.AnalysisContext, name, fn string) lintutil.WritePath {
	t.Helper()

	for _, path := range lintutil.AnalyzeWritePaths(ctx, e024File(t, ctx, name)) {
		if path.Name == fn {
			return path
		}
	}

	t.Fatalf("file %s has no write path named %q", name, fn)

	return lintutil.WritePath{}
}

// e026AssertFlatSites fails unless the write path of fn has exactly want
// dispatch sites. The tests that stay silent pin the flat count with it, so
// they are not vacuous: that count is what a call-site sum would report.
func e026AssertFlatSites(t *testing.T, ctx *analyzer.AnalysisContext, name, fn string, want int) {
	t.Helper()

	if got := len(e026WritePath(t, ctx, name, fn).Dispatches); got != want {
		t.Errorf("%s has %d dispatch sites, want %d", fn, got, want)
	}
}

func TestE026_FiresOnTwoDirectDispatches(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"create.go": e026TwoDirectSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	// One finding per handler, anchored at the first dispatch site.
	e026AssertAnchor(t, findings[0], e026TwoDirectSrc, "a.sys.Dispatch(r.Context(), CreateDealCmd{")
	e026AssertShape(t, findings[0])

	e026AssertMessage(t, findings[0],
		`write path "createDeal" runs a multi-command process in the delivery layer (up to 2 dispatches on one request path): `+
			"the rule lives in an HTTP handler, so a CLI, a job or an import cannot reuse it",
	)

	if strings.Contains(findings[0].Message, "inside a loop") {
		t.Errorf("no loop is involved, so the message must not name one: %s", findings[0].Message)
	}
}

// A loop that chains two commands per iteration (create, then link) is a
// process per item: the message names the loop.
func TestE026_FiresOnLoopWithTwoDispatchesPerIteration(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"legs.go": e026ProcessLoopSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026ProcessLoopSrc, "a.sys.Dispatch(r.Context(), CreateDealCmd{Name: name})")
	e026AssertMessage(t, findings[0],
		`write path "importLegs" runs a multi-command process in the delivery layer (up to 2 dispatches on one request path, 2 inside a loop)`,
	)
}

// A dispatch in the then-branch and one after the if sit on the same path:
// two dispatches, anchored at the one in the branch.
func TestE026_FiresOnBranchDispatchPlusOne(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"link.go": e026BranchPlusOneSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026BranchPlusOneSrc, `a.dispatch(w, r, LinkDealCmd{DealID: r.PathValue("id"), ContactID: contact})`)
	e026AssertMessage(t, findings[0], `write path "linkThenImportDeal"`, "(up to 2 dispatches on one request path): ")
}

// Sibling branches do not add up: the export handler runs one switch case
// per request, and each helper dispatches one command.
func TestE026_SilentOnSiblingBranches(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"export.go": e026SiblingBranchesSrc})
	e026AssertFlatSites(t, ctx, "export.go", "exportDeals", 3)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// A batch loop dispatches one command per item and nothing else: not a
// process, so the handler stays silent although its one site is in a loop.
func TestE026_SilentOnBatchLoop(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"import.go": e026BatchLoopSrc})

	// Not vacuous: the flat picture is one dispatch site inside a loop.
	path := e026WritePath(t, ctx, "import.go", "importRows")
	if len(path.Dispatches) != 1 || !path.Dispatches[0].InLoop {
		t.Errorf("the batch loop must be one dispatch site inside a loop, got %+v", path.Dispatches)
	}

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// An if/else with one dispatch per branch runs one branch per request.
func TestE026_SilentOnIfElseWithOneDispatchPerBranch(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"rename.go": e026IfElseOneEachSrc})
	e026AssertFlatSites(t, ctx, "rename.go", "renameOrLinkDeal", 2)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// The dispatch wrapper is reached twice with different commands: wrapper
// sites count like direct ones.
func TestE026_FiresOnWrapperCalledTwice(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"link.go": e026WrapperTwiceSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026WrapperTwiceSrc, "a.dispatch(w, r, CreateContactCmd{")
	e026AssertMessage(t, findings[0], `write path "createAndLinkDeal"`, "(up to 2 dispatches on one request path): ")
}

func TestE026_SilentOnSingleDispatch(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e026Findings(t, map[string]string{"add.go": e026SingleDispatchSrc}), "E026", 0)
}

// No handler parameters: an application process may dispatch as often as
// it likes, loops included. (The dispatch wrapper, a handler with exactly
// one site, is in every fixture's package and never reports either.)
func TestE026_SilentOnApplicationProcess(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, e026Findings(t, map[string]string{"process.go": e026ProcessSrc}), "E026", 0)
}

// The shape the suggestion prescribes: the handler parses and calls the
// application process once.
func TestE026_SilentWhenHandlerCallsProcessOnce(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"process.go": e026ProcessSrc, "routes.go": e026ProcessRouteSrc})

	// Not vacuous: the process call is a dispatch site reached through the
	// wrapper, exactly one, and outside any loop.
	sites := e026WritePath(t, ctx, "routes.go", "importDealsThroughProcess").Dispatches
	if len(sites) != 1 || sites[0].Direct || sites[0].InLoop || sites[0].Callee != "ImportDeals" {
		t.Errorf("the process call must be one indirect dispatch site outside a loop, got %+v", sites)
	}

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// A top-level function literal with handler parameters is a handler too.
func TestE026_FiresOnTopLevelHandlerLiteral(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"routes.go": e026LiteralSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026LiteralSrc, "api.sys.Dispatch(r.Context(), CreateDealCmd{")

	e026AssertMessage(t, findings[0], "runs a multi-command process in the delivery layer (up to 2 dispatches on one request path)")
}

// The same source is a finding as production code, so the test-file flag,
// not the fixture, is what silences it.
func TestE026_SilentOnTestFileSource(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"create.go": e026TwoDirectSrc})
	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 1)

	e024File(t, ctx, "create.go").IsTest = true
	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// The import shape: up to four dispatches per row, all of them in the loop.
func TestE026_FiresOnImportLoopWithFourCommandsPerRow(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"import.go": e026ImportRowsSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertMessage(t, findings[0], `write path "importDeals"`, "(up to 4 dispatches on one request path, 4 inside a loop)")
}

// The PATCH shape: one dispatch before the leg loop, three per leg.
func TestE026_FiresOnPatchLegLoop(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"patch.go": e026PatchLegsSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026PatchLegsSrc, "a.dispatch(w, r, RenameDealCmd{")

	e026AssertMessage(t, findings[0], `write path "patchDeal"`, "(up to 4 dispatches on one request path, 3 inside a loop)")
}

// Two handlers that each run a process report one finding each.
func TestE026_FiresOncePerHandler(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"create.go": e026TwoDirectSrc, "import.go": e026ImportRowsSrc})
	ruletest.AssertRule(t, findings, "E026", 2)

	for _, name := range []string{`"createDeal"`, `"importDeals"`} {
		named := slices.ContainsFunc(findings, func(f finding.Finding) bool {
			return strings.Contains(f.Message, name)
		})
		if !named {
			t.Errorf("no finding names the handler %s", name)
		}
	}
}
