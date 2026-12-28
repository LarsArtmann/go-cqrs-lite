package analyzer

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// scorecardStubs lists the go-cqrs-lite import paths the scorecard fixture
// stubs locally (require + replace to a dependency-free module), so a real
// packages.Load resolves them with GOPROXY=off. The dgraph engine path is the
// exact catalog spelling the Metaengine row matches (hint
// go-cqrs-lite/metaengine, see metaengineEngineFromImport).
var scorecardStubs = []struct{ path, dir, pkg string }{ //nolint:gochecknoglobals // constant fixture table
	{"github.com/larsartmann/go-cqrs-lite/otel/v4", "otel", "otel"},
	{"github.com/larsartmann/go-cqrs-lite/metaengine/dgraphengine/v4", "dgraphengine", "dgraphengine"},
	{"github.com/larsartmann/go-cqrs-lite/systemscenario/v4", "systemscenario", "systemscenario"},
}

const (
	stubDgraphPath   = "github.com/larsartmann/go-cqrs-lite/metaengine/dgraphengine/v4"
	stubScenarioPath = "github.com/larsartmann/go-cqrs-lite/systemscenario/v4"
)

// scorecardFixture is a consumer tree: an application module at Root whose only
// go-cqrs-lite import is otel, plus a nested benchmarks module with its own
// go.mod (no go.work) that imports the dgraph engine in production code and
// systemscenario from a _test.go file. Control is the same application without
// the nested module: the root scorecard must equal it row for row.
type scorecardFixture struct {
	Root, Nested, Control string
}

func writeScorecardFixture(t *testing.T) scorecardFixture {
	t.Helper()

	stubs := t.TempDir()
	for _, stub := range scorecardStubs {
		writeStubModule(t, filepath.Join(stubs, stub.dir), stub.path, stub.pkg)
	}

	fx := scorecardFixture{Root: t.TempDir(), Control: t.TempDir()}
	fx.Nested = filepath.Join(fx.Root, "benchmarks")
	for _, app := range []string{fx.Root, fx.Control} {
		writeTestTree(t, app, map[string]string{
			"go.mod":  stubRequireGoMod(stubs, "test.example/app"),
			"main.go": "package main\n\nimport _ \"" + scorecardStubs[0].path + "\"\n\nfunc main() {}\n",
		})
	}
	writeTestTree(t, fx.Nested, map[string]string{
		"go.mod":        stubRequireGoMod(stubs, "test.example/app/benchmarks"),
		"bench.go":      "package benchmarks\n\nimport _ \"" + stubDgraphPath + "\"\n",
		"bench_test.go": "package benchmarks\n\nimport _ \"" + stubScenarioPath + "\"\n",
	})

	return fx
}

// writeStubModule writes a dependency-free module exposing one package at its
// root under the given import path.
func writeStubModule(t *testing.T, dir, modulePath, pkg string) {
	t.Helper()

	writeTestTree(t, dir, map[string]string{
		"go.mod": "module " + modulePath + "\n\ngo 1.26\n",
		"pkg.go": "package " + pkg + "\n\n// Name marks the stub as a real package.\nconst Name = \"" + pkg + "\"\n",
	})
}

// stubRequireGoMod renders a go.mod that requires every stubbed go-cqrs-lite
// module and replaces each with its local copy.
func stubRequireGoMod(stubs, module string) string {
	lines := []string{"module " + module, "", "go 1.26", "", "require ("}
	for _, stub := range scorecardStubs {
		lines = append(lines, "\t"+stub.path+" v4.0.0")
	}
	lines = append(lines, ")")
	for _, stub := range scorecardStubs {
		lines = append(lines, "", "replace "+stub.path+" => "+filepath.Join(stubs, stub.dir))
	}

	return strings.Join(lines, "\n") + "\n"
}

// loadScorecardContext builds the real loader context for dir under the fixture
// environment (module mode, no network). Load errors fail the test: a broken
// fixture must never read as "nothing detected".
func loadScorecardContext(t *testing.T, dir string) *AnalysisContext {
	t.Helper()

	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "-mod=mod")

	ctx, err := BuildContext(dir)
	if err != nil {
		t.Fatalf("BuildContext(%s): %v", dir, err)
	}
	if len(ctx.LoadErrors) != 0 {
		t.Fatalf("BuildContext(%s): load errors: %+v", dir, ctx.LoadErrors)
	}

	return ctx
}

// scorecardUsageFor runs the scorecard's evidence pipeline for ctx (the scoped
// packages, files and profiles plus the in-scope test imports) through
// DetectUsedModules, the way runScorecard does.
func scorecardUsageFor(t *testing.T, ctx *AnalysisContext) (map[ModuleKey]ModuleUsage, []string) {
	t.Helper()

	evidence, testImports, err := ctx.ScorecardEvidence()
	if err != nil {
		t.Fatalf("ScorecardEvidence(%s): %v", ctx.ProjectRoot, err)
	}

	return DetectUsedModules(evidence.Packages, evidence.GoFiles, testImports, DefaultCatalog), testImports
}

// assertSameUsage fails when the two usage maps differ on any row (status,
// evidence or test-only provenance).
func assertSameUsage(t *testing.T, got, want map[ModuleKey]ModuleUsage) {
	t.Helper()

	for key, wantUsage := range want {
		if got[key] != wantUsage {
			t.Errorf("row %q: got %+v, want %+v", key, got[key], wantUsage)
		}
	}
}

// TestScorecardEvidence_NestedModuleScoresAlone pins the evidence scope: a
// nested module with its own go.mod and no go.work membership contributes
// nothing to the enclosing application's scorecard (its rows equal a tree
// without the nested module), while its own run credits what it imports.
func TestScorecardEvidence_NestedModuleScoresAlone(t *testing.T) {
	fx := writeScorecardFixture(t)

	full, fullImports := scorecardUsageFor(t, loadScorecardContext(t, fx.Root))
	control, controlImports := scorecardUsageFor(t, loadScorecardContext(t, fx.Control))

	if u := full["metaengine"]; u.Status != UsageAbsent {
		t.Errorf("root scorecard credits Metaengine through the nested module: status %s (evidence %q)",
			u.Status, u.Evidence)
	}
	assertSameUsage(t, full, control)
	if !slices.Equal(fullImports, controlImports) {
		t.Errorf("root test imports %v, want the control tree's %v", fullImports, controlImports)
	}
	checkStatus(t, full, "otel", UsageImported)

	nested, _ := scorecardUsageFor(t, loadScorecardContext(t, fx.Nested))
	checkStatus(t, nested, "metaengine", UsageImported)
	checkStatus(t, nested, "systemscenario", UsageImported)
}

// TestScorecardEvidence_ScopesProfilesAndTestImports pins the two inputs a
// usage map alone cannot show: the evidence view drops the nested module's
// per-module feature profile (the raw context carries it) and never walks the
// nested module's _test.go files.
func TestScorecardEvidence_ScopesProfilesAndTestImports(t *testing.T) {
	fx := writeScorecardFixture(t)

	ctx := loadScorecardContext(t, fx.Root)
	if !ctx.FeatureProfiles[fx.Nested].HasMetaengine {
		t.Fatalf("fixture: the raw context must carry the nested module's metaengine profile")
	}

	evidence, testImports, err := ctx.ScorecardEvidence()
	if err != nil {
		t.Fatalf("ScorecardEvidence: %v", err)
	}
	if _, leaked := evidence.FeatureProfiles[fx.Nested]; leaked {
		t.Errorf("evidence view keeps the nested module's feature profile (keys %v)",
			slices.Sorted(maps.Keys(evidence.FeatureProfiles)))
	}
	if len(evidence.GoFiles) != 1 || evidence.GoFiles[0].ModuleDir != fx.Root {
		t.Errorf("evidence view must hold only the root module's file, got %d files", len(evidence.GoFiles))
	}
	if slices.Contains(testImports, stubScenarioPath) {
		t.Errorf("nested module's _test.go import collected: %v", testImports)
	}
}

// TestScorecardEvidence_WorkspaceMemberKeepsCredit pins the workspace half of
// the rule: a go.work at the analyzed root listing the nested module makes it a
// member, so the root scorecard keeps the credit, test-only imports included.
func TestScorecardEvidence_WorkspaceMemberKeepsCredit(t *testing.T) {
	fx := writeScorecardFixture(t)
	writeTestTree(t, fx.Root, map[string]string{
		"go.work": "go 1.26\n\nuse (\n\t.\n\t./benchmarks\n)\n",
	})

	usage, testImports := scorecardUsageFor(t, loadScorecardContext(t, fx.Root))

	if u := usage["metaengine"]; u.Status != UsageImported || u.Evidence != stubDgraphPath {
		t.Errorf("workspace member must keep the credit: got %+v", u)
	}
	if u := usage["systemscenario"]; u.Status != UsageImported || !u.TestOnly {
		t.Errorf("member's _test.go import must count as test-only adoption: got %+v", u)
	}
	if !slices.Contains(testImports, stubScenarioPath) {
		t.Errorf("member's _test.go import not collected: %v", testImports)
	}
}

// workspaceUseBlock is the go.work shape `go work use` writes: the root plus
// the benchmarks module, never tools.
const workspaceUseBlock = "go 1.26\n\nuse (\n\t.\n\t./benchmarks\n)\n"

// evidenceScopeCases are directory shapes and the modules they must keep in
// scope (relative to the analyzed root). A container without any module of its
// own keeps every discovered module: the historical union.
var evidenceScopeCases = []struct { //nolint:gochecknoglobals // constant fixture table
	name                string
	files               map[string]string
	inScope, outOfScope []string
}{
	{
		name: "single module", files: map[string]string{"go.mod": "module a\n"},
		inScope: []string{"."}, outOfScope: []string{"/elsewhere/module"},
	},
	{
		name: "nested module without go.work",
		files: map[string]string{
			"go.mod": "module a\n", "benchmarks/go.mod": "module b\n",
		},
		inScope: []string{"."}, outOfScope: []string{"benchmarks"},
	},
	{
		name: "workspace members by block",
		files: map[string]string{
			"go.mod": "module a\n", "go.work": workspaceUseBlock,
			"benchmarks/go.mod": "module b\n", "tools/go.mod": "module c\n",
		},
		inScope: []string{".", "benchmarks"}, outOfScope: []string{"tools"},
	},
	{
		name: "workspace member by single-line use",
		files: map[string]string{
			"go.mod": "module a\n", "go.work": "go 1.26\n\nuse ./benchmarks // harness\n",
			"benchmarks/go.mod": "module b\n", "tools/go.mod": "module c\n",
		},
		inScope: []string{".", "benchmarks"}, outOfScope: []string{"tools"},
	},
	{
		name: "workspace folder without its own module",
		files: map[string]string{
			"go.work":           workspaceUseBlock,
			"benchmarks/go.mod": "module b\n", "tools/go.mod": "module c\n",
		},
		inScope: []string{"benchmarks"}, outOfScope: []string{"tools"},
	},
	{
		name:    "container without module or go.work keeps everything",
		files:   map[string]string{"a/go.mod": "module a\n", "b/go.mod": "module b\n"},
		inScope: []string{"a", "b"},
	},
}

// TestResolveEvidenceScope pins the scope rule on directory shape alone: the
// module at the analyzed root plus its go.work members are in scope, a nested
// go.mod outside the workspace is not, and a container without any module of
// its own keeps every discovered module.
func TestResolveEvidenceScope(t *testing.T) {
	t.Parallel()

	for _, tt := range evidenceScopeCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			writeTestTree(t, root, tt.files)
			scope, err := ResolveEvidenceScope(root)
			if err != nil {
				t.Fatalf("ResolveEvidenceScope: %v", err)
			}
			for _, rel := range tt.inScope {
				if dir := filepath.Join(root, rel); !scope.includes(dir) {
					t.Errorf("%s must be in scope", rel)
				}
			}
			for _, rel := range tt.outOfScope {
				if dir := filepath.Join(root, rel); scope.includes(dir) {
					t.Errorf("%s must be out of scope", rel)
				}
			}
		})
	}
}

// TestResolveEvidenceScope_SubtreeAttributesEnclosingModule pins the subtree
// run: a root inside a module (no go.mod at or under it) scores as that
// enclosing module, so its packages stay in scope.
func TestResolveEvidenceScope_SubtreeAttributesEnclosingModule(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeTestTree(t, root, map[string]string{
		"go.mod":          "module a\n",
		"internal/x/x.go": "package x\n",
	})

	scope, err := ResolveEvidenceScope(filepath.Join(root, "internal", "x"))
	if err != nil {
		t.Fatalf("ResolveEvidenceScope: %v", err)
	}
	if !scope.includes(root) {
		t.Errorf("enclosing module %s must be in scope for a subtree run", root)
	}
}

// TestResolveEvidenceScope_MalformedGoWorkFails pins the failure shape: a
// go.work that cannot be parsed is an error, never a silent guess of the
// member set (guesses move scorecard rows).
func TestResolveEvidenceScope_MalformedGoWorkFails(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeTestTree(t, root, map[string]string{
		"go.mod":  "module a\n",
		"go.work": "go 1.26\n\nuse (\n\t./benchmarks\n",
	})

	if _, err := ResolveEvidenceScope(root); err == nil {
		t.Fatal("ResolveEvidenceScope must fail on an unterminated use block, got nil")
	}
}

// TestResolveEvidenceScope_EmptyRootKeepsEverything pins the hand-built
// contexts (BuildContextFromSource leaves ProjectRoot empty): no module can be
// attributed, so nothing is filtered.
func TestResolveEvidenceScope_EmptyRootKeepsEverything(t *testing.T) {
	t.Parallel()

	scope, err := ResolveEvidenceScope("")
	if err != nil {
		t.Fatalf("ResolveEvidenceScope(\"\"): %v", err)
	}
	if !scope.includes(os.Getenv("HOME")) {
		t.Error("an empty root must keep every module in scope")
	}
}
