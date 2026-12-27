package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// The evidence-scope tests run the real runScorecard pipeline over a consumer
// tree whose module LAYOUT is real (go.mod files, a go.work, _test.go files)
// while its packages are hand-built and attributed to those module directories
// the way the loader attributes them (GoFile.ModuleDir, one profile per
// module). The loader-driven behavior lives in pkg/analyzer.

const (
	evidenceOtelPath   = "github.com/larsartmann/go-cqrs-lite/otel/v4"
	evidenceDgraphPath = "github.com/larsartmann/go-cqrs-lite/metaengine/dgraphengine/v4"
	evidenceScenario   = "github.com/larsartmann/go-cqrs-lite/systemscenario/v4"
)

// writeEvidenceTree writes a consumer tree: an application module at root whose
// only go-cqrs-lite import is otel, plus a nested benchmarks module (own
// go.mod, no go.work) that imports the dgraph engine and systemscenario from a
// test file.
func writeEvidenceTree(t *testing.T) (root, nested string) {
	t.Helper()

	root = t.TempDir()
	nested = filepath.Join(root, "benchmarks")
	for _, module := range []struct{ dir, path string }{
		{root, "test.example/app"},
		{nested, "test.example/app/benchmarks"},
	} {
		if err := os.MkdirAll(module.dir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(module.dir, "go.mod"), "module "+module.path+"\n\ngo 1.26\n")
	}
	writeFile(t, filepath.Join(nested, "bench_test.go"),
		"package benchmarks\n\nimport _ \""+evidenceScenario+"\"\n")

	return root, nested
}

// appEvidenceContext hand-builds the application's analysis context the way
// the loader shapes a multi-module run: every file attributed to its module,
// one feature profile per module, the primary profile the root module's own.
func appEvidenceContext(t *testing.T, root, nested string) *analyzer.AnalysisContext {
	t.Helper()

	appSrc := "package main\n\nimport _ \"" + evidenceOtelPath + "\"\n\nfunc main() {}\n"
	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go":  appSrc,
		"bench.go": "package benchmarks\n\nimport _ \"" + evidenceDgraphPath + "\"\n",
	})
	ctx.ProjectRoot = root
	for _, gf := range ctx.GoFiles {
		gf.ModuleDir = root
		if gf.Path == "bench.go" {
			gf.ModuleDir = nested
		}
	}

	// The primary profile is the root module's own (DetectFeaturesPerModule
	// never merges the nested module into it).
	ctx.FeatureProfile = analyzer.BuildContextFromSource(t, map[string]string{"main.go": appSrc}).FeatureProfile
	ctx.FeatureProfiles = map[string]analyzer.FeatureProfile{
		root:   ctx.FeatureProfile,
		nested: {HasMetaengine: true, MetaengineEngines: []string{"dgraph"}},
	}

	return ctx
}

// nestedEvidenceContext hand-builds the nested module's own run.
func nestedEvidenceContext(t *testing.T, nested string) *analyzer.AnalysisContext {
	t.Helper()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"bench.go": "package benchmarks\n\nimport _ \"" + evidenceDgraphPath + "\"\n",
	})
	ctx.ProjectRoot = nested
	for _, gf := range ctx.GoFiles {
		gf.ModuleDir = nested
	}
	ctx.FeatureProfiles = map[string]analyzer.FeatureProfile{nested: ctx.FeatureProfile}

	return ctx
}

// runScorecardJSON runs the scorecard command body and decodes its JSON.
func runScorecardJSON(t *testing.T, cfg *AppConfig, actx *analyzer.AnalysisContext) ScorecardResult {
	t.Helper()

	var err error
	out := captureStdout(t, func() { err = runScorecard(context.Background(), cfg, actx, 0) })
	if err != nil {
		t.Fatalf("runScorecard: %v", err)
	}

	var result ScorecardResult
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("decode scorecard JSON %q: %v", out, err)
	}

	return result
}

// scorecardRowStatus returns the partition status of one catalog row.
func scorecardRowStatus(result ScorecardResult, key string) string {
	for _, partition := range [][]ScorecardModule{result.Used, result.Missing, result.Waived, result.Irrelevant} {
		for _, row := range partition {
			if row.Key == key {
				return row.Status
			}
		}
	}

	return "absent"
}

// TestRunScorecard_NestedModuleScoresAlone pins the scorecard wiring: the
// command reads the analyzed module's own evidence, so a nested module's
// imports (production, test and composition profile alike) never credit the
// enclosing application, while the nested module's own run credits them.
func TestRunScorecard_NestedModuleScoresAlone(t *testing.T) {
	root, nested := writeEvidenceTree(t)

	app := runScorecardJSON(t, &AppConfig{Path: root, Format: "json"}, appEvidenceContext(t, root, nested))
	for key, want := range map[string]string{
		"otel":           "used",
		"metaengine":     "missing",
		"systemscenario": "missing",
	} {
		if got := scorecardRowStatus(app, key); got != want {
			t.Errorf("root scorecard row %q = %q, want %q", key, got, want)
		}
	}
	if app.Metaengine != nil {
		t.Error("root scorecard must not carry the nested module's metaengine section")
	}

	own := runScorecardJSON(t, &AppConfig{Path: nested, Format: "json"}, nestedEvidenceContext(t, nested))
	if got := scorecardRowStatus(own, "metaengine"); got != "used" {
		t.Errorf("nested module's own scorecard row %q = %q, want used", "metaengine", got)
	}
	if own.Metaengine == nil || !own.Metaengine.Detected {
		t.Error("nested module's own scorecard must detect its metaengine usage")
	}
}

// TestRunScorecard_WorkspaceMemberKeepsCredit pins the go.work half: listing
// the nested module as a workspace member keeps its credit in the root
// scorecard, composition profile and test-only import included.
func TestRunScorecard_WorkspaceMemberKeepsCredit(t *testing.T) {
	root, nested := writeEvidenceTree(t)
	writeFile(t, filepath.Join(root, "go.work"), "go 1.26\n\nuse (\n\t.\n\t./benchmarks\n)\n")

	app := runScorecardJSON(t, &AppConfig{Path: root, Format: "json"}, appEvidenceContext(t, root, nested))

	for key, want := range map[string]string{
		"metaengine":     "used",
		"systemscenario": "used",
	} {
		if got := scorecardRowStatus(app, key); got != want {
			t.Errorf("root scorecard row %q = %q, want %q for a workspace member", key, got, want)
		}
	}
	if app.Metaengine == nil || !app.Metaengine.Detected {
		t.Error("workspace member's composition wiring must reach the root scorecard")
	}
}

// TestRunScorecard_MalformedGoWorkFails pins the failure shape: a go.work that
// cannot be parsed refuses the scorecard instead of guessing the member set.
func TestRunScorecard_MalformedGoWorkFails(t *testing.T) {
	root, nested := writeEvidenceTree(t)
	writeFile(t, filepath.Join(root, "go.work"), "go 1.26\n\nuse (\n\t./benchmarks\n")

	err := runScorecard(
		context.Background(), &AppConfig{Path: root, Format: "text"}, appEvidenceContext(t, root, nested), 0,
	)
	assertCode(t, err, "cqrs_lint.scorecard_command_evidence_scope", errorfamily.Rejection)
}
