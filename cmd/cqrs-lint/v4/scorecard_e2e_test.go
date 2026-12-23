package main

import (
	"strings"
	"testing"

	output "github.com/larsartmann/go-output"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// TestScorecard_E2E_FromSource builds an AnalysisContext from Go source
// with known imports and verifies the full scorecard pipeline: detect →
// compute → render. This is the integration test for the scorecard feature.
func TestScorecard_E2E_FromSource(t *testing.T) {
	t.Parallel()

	// Source simulating a project that imports several go-cqrs-lite modules.
	src := map[string]string{
		"main.go": `package main

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/otel/v4"
	"github.com/larsartmann/go-cqrs-lite/signing/v4"
	"github.com/larsartmann/go-cqrs-lite/scheduling/v4"
	"github.com/larsartmann/go-cqrs-lite/kv/v4"
	"github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
	"github.com/larsartmann/go-codec"
)

func main() {}
`,
	}

	actx := analyzer.BuildContextFromSource(t, src)

	usage := analyzer.DetectUsedModules(actx.Packages, actx.GoFiles, nil, analyzer.DefaultCatalog)

	result := ComputeScorecard(
		analyzer.DefaultCatalog, usage,
		actx.FeatureProfile, analyzer.PresetNone,
	)

	// Verify used modules: otel, signing, scheduling, kv, projectionhost, codec
	// (event, command, decider, id are Core — excluded from scoring).
	usedKeys := make(map[string]bool)
	for _, m := range result.Used {
		usedKeys[m.Key] = true
	}

	expectedUsed := []string{"otel", "signing", "scheduling", "kv", "projectionhost", "codec"}
	for _, k := range expectedUsed {
		if !usedKeys[k] {
			t.Errorf("expected module %s in Used, but it's missing. Used: %v", k, usedKeys)
		}
	}

	// Core modules should NOT appear in Used (they're not scored).
	if usedKeys["event"] {
		t.Error("core module 'event' should not appear in Used (it's excluded from scoring)")
	}

	// Verify summary math: UsedCount + len(Missing) + len(Irrelevant) == total scored.
	total := len(analyzer.DefaultCatalog.Scored())
	got := result.Summary.UsedCount + len(result.Missing) + len(result.Irrelevant)
	if got != total {
		t.Errorf("Used(%d) + Missing(%d) + Irrelevant(%d) = %d, want %d",
			result.Summary.UsedCount, len(result.Missing), len(result.Irrelevant), got, total)
	}

	// Verify coverage math.
	expected := len(expectedUsed) * 100 / result.Summary.RelevantTotal
	if result.Summary.CoveragePercent != expected {
		t.Errorf("expected %d%% coverage, got %d%%", expected, result.Summary.CoveragePercent)
	}

	// Render text and verify output shape.
	textOut := renderScorecardText(result, output.ColorModeNever)
	if !strings.Contains(textOut, "Adoption:") {
		t.Error("text output should contain 'Adoption:' summary line")
	}
	for _, k := range expectedUsed {
		entry, _ := analyzer.DefaultCatalog.Get(analyzer.ModuleKey(k))
		if !strings.Contains(textOut, entry.DisplayName) {
			t.Errorf("text output should contain '%s' in Used table", entry.DisplayName)
		}
	}

	// Render JSON and verify round-trip.
	jsonOut, err := renderScorecardJSON(result)
	if err != nil {
		t.Fatalf("JSON render error: %v", err)
	}
	if !strings.HasPrefix(strings.TrimSpace(jsonOut), "{") {
		t.Error("JSON output should start with '{'")
	}
}

// TestScorecard_E2E_LocalCLIProfile verifies that a local-CLI project
// (no server) gets transport/server modules excluded from its denominator.
func TestScorecard_E2E_LocalCLIProfile(t *testing.T) {
	t.Parallel()

	src := map[string]string{
		"main.go": `package main

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/kv/v4"
	"github.com/larsartmann/go-codec"
)

func main() {}
`,
	}

	actx := analyzer.BuildContextFromSource(t, src)

	usage := analyzer.DetectUsedModules(actx.Packages, actx.GoFiles, nil, analyzer.DefaultCatalog)

	result := ComputeScorecard(
		analyzer.DefaultCatalog, usage,
		analyzer.FeatureProfile{HasServer: false, ServerLocal: false},
		analyzer.PresetLocalCLI,
	)

	// Server-infra modules should be Irrelevant.
	irrelevantKeys := make(map[string]bool)
	for _, m := range result.Irrelevant {
		irrelevantKeys[m.Key] = true
	}
	for _, k := range []string{"prometheus", "watermill"} {
		if !irrelevantKeys[k] {
			t.Errorf("module %s should be Irrelevant for local-cli profile", k)
		}
	}

	// The denominator should NOT include irrelevant modules.
	// So: UsedCount + len(Missing) == RelevantTotal.
	if result.Summary.UsedCount+len(result.Missing) != result.Summary.RelevantTotal {
		t.Errorf("UsedCount(%d) + Missing(%d) != RelevantTotal(%d)",
			result.Summary.UsedCount, len(result.Missing), result.Summary.RelevantTotal)
	}

	// Denominator should be less than total scored (since some are irrelevant).
	if result.Summary.RelevantTotal >= len(analyzer.DefaultCatalog.Scored()) {
		t.Errorf("local-cli denominator (%d) should be < total scored (%d) — server-infra excluded",
			result.Summary.RelevantTotal, len(analyzer.DefaultCatalog.Scored()))
	}
}

// TestScorecard_E2E_ProductionProfile verifies that a production server
// project includes transport modules in its denominator.
func TestScorecard_E2E_ProductionProfile(t *testing.T) {
	t.Parallel()

	src := map[string]string{
		"main.go": `package main

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/watermill/v4"
	"github.com/larsartmann/go-cqrs-lite/otel/v4"
	"github.com/larsartmann/go-cqrs-lite/prometheus/v4"
)

func main() {}
`,
	}

	actx := analyzer.BuildContextFromSource(t, src)

	usage := analyzer.DetectUsedModules(actx.Packages, actx.GoFiles, nil, analyzer.DefaultCatalog)

	result := ComputeScorecard(
		analyzer.DefaultCatalog, usage,
		analyzer.FeatureProfile{HasServer: true, ServerLocal: false},
		analyzer.PresetProduction,
	)

	// Watermill and prometheus should be in Used, not Irrelevant.
	usedKeys := make(map[string]bool)
	for _, m := range result.Used {
		usedKeys[m.Key] = true
	}
	if !usedKeys["watermill"] {
		t.Error("watermill should be Used for production profile with watermill import")
	}
	if !usedKeys["prometheus"] {
		t.Error("prometheus should be Used for production profile with prometheus import")
	}

	// No server-infra modules should be Irrelevant.
	irrelevantKeys := make(map[string]bool)
	for _, m := range result.Irrelevant {
		irrelevantKeys[m.Key] = true
	}
	if irrelevantKeys["watermill"] {
		t.Error("watermill should NOT be Irrelevant for production profile")
	}
}

// TestScorecard_E2E_EmptyProject verifies the scorecard for a project with
// no go-cqrs-lite imports at all.
func TestScorecard_E2E_EmptyProject(t *testing.T) {
	t.Parallel()

	src := map[string]string{
		"main.go": `package main

import "fmt"

func main() { fmt.Println("hello") }
`,
	}

	actx := analyzer.BuildContextFromSource(t, src)

	usage := analyzer.DetectUsedModules(actx.Packages, actx.GoFiles, nil, analyzer.DefaultCatalog)

	result := ComputeScorecard(
		analyzer.DefaultCatalog, usage,
		actx.FeatureProfile, analyzer.PresetNone,
	)

	if result.Summary.UsedCount != 0 {
		t.Errorf("expected 0 used modules for empty project, got %d", result.Summary.UsedCount)
	}
	if result.Summary.CoveragePercent != 0 {
		t.Errorf(
			"expected 0%% coverage for empty project, got %d%%",
			result.Summary.CoveragePercent,
		)
	}
	if len(result.Recommendations) == 0 {
		t.Error("empty project should have recommendations")
	}
}

// TestScorecard_E2E_MetaengineDetected verifies that a project importing the
// metaengine module with pushdown usage triggers the METAENGINE section in
// the scorecard. The credit needs an APPLIED read (a system.Find with a
// sort or filter over the declared collection), not the declaration alone.
func TestScorecard_E2E_MetaengineDetected(t *testing.T) {
	t.Parallel()

	src := map[string]string{
		"main.go": `package main

import (
	"context"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

type itemRow struct{}

var itemsQuery = metaengine.Query[any, itemRow]("items",
	metaengine.FilterOnField[itemRow]("status", metaengine.FilterEq))

func load(ctx context.Context, sys *system.System) {
	_, _ = system.Find[itemRow](ctx, sys, "items", system.Where("status", system.WhereEq, "open"))
}

func main() {
	_ = metaengine.FilterOnField[any]("status", metaengine.FilterEq)
}
`,
	}

	actx := analyzer.BuildContextFromSource(t, src)

	if !actx.FeatureProfile.HasMetaengine {
		t.Fatal("expected HasMetaengine to be true")
	}
	if !actx.FeatureProfile.MetaenginePushdown {
		t.Fatal("expected MetaenginePushdown to be true")
	}

	usage := analyzer.DetectUsedModules(actx.Packages, actx.GoFiles, nil, analyzer.DefaultCatalog)

	result := ComputeScorecard(
		analyzer.DefaultCatalog, usage,
		actx.FeatureProfile, analyzer.PresetNone,
	)

	if result.Metaengine == nil {
		t.Fatal("expected Metaengine section to be non-nil")
	}
	if !result.Metaengine.Detected {
		t.Error("expected Metaengine.Detected to be true")
	}
	if !result.Metaengine.PushdownAdopted {
		t.Error("expected Metaengine.PushdownAdopted to be true")
	}

	textOut := renderScorecardText(result, output.ColorModeNever)
	if !strings.Contains(textOut, "METAENGINE") {
		t.Error("text output should contain METAENGINE section")
	}
	if !strings.Contains(textOut, "Pushdown: adopted") {
		t.Error("text output should show 'Pushdown: adopted'")
	}
}

// TestScorecard_E2E_MetaengineWithoutPushdown verifies that metaengine
// detection without pushdown generates a suggestion.
func TestScorecard_E2E_MetaengineWithoutPushdown(t *testing.T) {
	t.Parallel()

	src := map[string]string{
		"main.go": `package main

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

func main() {
	_ = metaengine.NewMemoryEngine()
}
`,
	}

	actx := analyzer.BuildContextFromSource(t, src)

	if !actx.FeatureProfile.HasMetaengine {
		t.Fatal("expected HasMetaengine to be true")
	}
	if actx.FeatureProfile.MetaenginePushdown {
		t.Fatal("expected MetaenginePushdown to be false")
	}

	usage := analyzer.DetectUsedModules(actx.Packages, actx.GoFiles, nil, analyzer.DefaultCatalog)

	result := ComputeScorecard(
		analyzer.DefaultCatalog, usage,
		actx.FeatureProfile, analyzer.PresetNone,
	)

	if result.Metaengine == nil {
		t.Fatal("expected Metaengine section to be non-nil")
	}
	if result.Metaengine.PushdownAdopted {
		t.Error("expected PushdownAdopted to be false")
	}
	if result.Metaengine.Suggestion == "" {
		t.Error("expected non-empty suggestion when pushdown not adopted")
	}
}
