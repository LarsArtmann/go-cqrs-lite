package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/suppression"
)

// fileExists reports whether path exists (any entry type).
func fileExists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}

// doctorJSONReport is the machine-readable `doctor --format json` surface:
// the resolved configuration, the detected feature profile, and — with
// --audit-suppressions / --prune-suppressions / --fail-on-stale-suppressions —
// the suppression audit and fix outcome.
// sortedOverrideMap renders a severity-override map with SORTED keys.
// encoding/json/v2 emits map iteration order (unlike v1, which sorted),
// so an unsorted map made `doctor --format json` byte-nondeterministic —
// the shape golden flaked on exactly this. Same determinism class as the
// T20-3/T21-3 map-order fixes.
type sortedOverrideMap map[string]string

// MarshalJSON implements json.Marshaler with deterministic key order.
// Keys are validated rule IDs and values validated severities by the time
// they reach the report (mergeSeverityOverrides normalizes), so %q escaping
// is JSON-safe here.
func (m sortedOverrideMap) MarshalJSON() ([]byte, error) {
	var sb strings.Builder
	sb.WriteByte('{')
	for i, k := range slices.Sorted(maps.Keys(m)) {
		if i > 0 {
			sb.WriteByte(',')
		}

		if _, err := fmt.Fprintf(&sb, "%q:%q", k, m[k]); err != nil {
			return nil, err
		}
	}
	sb.WriteByte('}')

	return []byte(sb.String()), nil
}

type doctorJSONReport struct {
	Path               string                  `json:"path"`
	ConfigFile         string                  `json:"configFile,omitempty"`
	ConfigFound        bool                    `json:"configFound"`
	ParentConfigs      []string                `json:"parentConfigs,omitempty"`
	Preset             string                  `json:"preset,omitempty"`
	SeverityFloor      string                  `json:"severityFloor"`
	MinConfidence      string                  `json:"minConfidence"`
	RulesTotal         int                     `json:"rulesTotal"`
	RulesActive        int                     `json:"rulesActive"`
	RulesDisabled      int                     `json:"rulesDisabled"`
	DisabledFromPreset []string                `json:"disabledFromPreset,omitempty"`
	DisabledFromConfig []string                `json:"disabledFromConfig,omitempty"`
	SeverityOverrides  sortedOverrideMap       `json:"severityOverrides,omitempty"`
	Features           analyzer.FeatureProfile `json:"features"`
	Modules            []moduleProfileJSON     `json:"modules,omitempty"`
	Audit              *suppressionAuditJSON   `json:"audit,omitempty"`
	// DispatchSeam is present only when rules.dispatch-seam is declared.
	DispatchSeam *dispatchSeamJSON `json:"dispatchSeam,omitempty"`
}

type moduleProfileJSON struct {
	Module  string                  `json:"module"`
	Profile analyzer.FeatureProfile `json:"profile"`
}

type suppressionAuditJSON struct {
	Total       int                                 `json:"total"`
	Active      int                                 `json:"active"`
	Stale       int                                 `json:"stale"`
	UnknownRule int                                 `json:"unknownRule"`
	Entries     []suppression.SuppressionAuditEntry `json:"entries"`
	Fix         *suppressionFixJSON                 `json:"fix,omitempty"`
}

type suppressionFixJSON struct {
	DryRun  bool                                `json:"dryRun"`
	Removed []suppression.SuppressionAuditEntry `json:"removed"`
	Skipped []suppression.SuppressionAuditEntry `json:"skipped"`
	Files   []string                            `json:"files,omitempty"`
}

// runDoctorJSON renders the full doctor report as JSON.
func runDoctorJSON(
	ctx context.Context,
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
	flags doctorFlags,
) error {
	// --fail-on-stale-suppressions implies the audit on the JSON path too. The
	// report is printed BEFORE the verdict so a failing CI gate still leaves
	// the audit (the evidence) on stdout; the error carries the exit code.
	if flags.AuditSuppressions || flags.Prune || flags.FailOnStale {
		audit, err := buildSuppressionAuditJSON(ctx, cfg, actx, flags.Prune, flags.DryRun)
		if err != nil {
			return err
		}

		if err := printDoctorJSON(withAudit(cfg, actx, audit)); err != nil {
			return err
		}

		if flags.FailOnStale {
			return staleSuppressionError(audit.Stale, audit.UnknownRule)
		}

		return nil
	}

	return printDoctorJSON(buildDoctorJSONReport(cfg, actx))
}

func withAudit(
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
	audit *suppressionAuditJSON,
) doctorJSONReport {
	report := buildDoctorJSONReport(cfg, actx)
	report.Audit = audit

	return report
}

func printDoctorJSON(report doctorJSONReport) error {
	// json.Deterministic: json/v2 emits map keys in iteration order (v1
	// sorted); belt-and-suspenders alongside sortedOverrideMap so any future
	// map field in the report cannot regress byte-determinism.
	data, err := json.Marshal(report, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return fmt.Errorf("marshal doctor report: %w", err)
	}

	if _, err := fmt.Fprintln(os.Stdout, string(data)); err != nil {
		return fmt.Errorf("write doctor report: %w", err)
	}

	return nil
}

// buildDoctorJSONReport captures the same resolved state the text renderer
// shows: config file discovery, preset, effective settings with the
// preset-vs-config disabled-rule breakdown, and the feature profile.
func buildDoctorJSONReport(cfg *AppConfig, actx *analyzer.AnalysisContext) doctorJSONReport {
	presetDef := analyzer.ResolvePresetDefinition(cfg.Preset)

	report := doctorJSONReport{
		Path:          cfg.Path,
		SeverityFloor: resolveMinSeverity(presetDef.MinSeverity, cfg.MinSeverity),
		MinConfidence: cfg.MinConfidence,
		Features:      actx.FeatureProfile,
	}

	if configPath := filepath.Join(cfg.Path, ".cqrs-lint.json"); fileExists(configPath) {
		report.ConfigFile = configPath
		report.ConfigFound = true
	}

	report.ParentConfigs = findParentConfigs(cfg.Path)

	if cfg.Preset != "" {
		report.Preset = string(cfg.Preset)
	}

	report.RulesTotal = len(rules.AllRules())
	report.RulesDisabled = len(cfg.Rules.Disable)
	report.RulesActive = report.RulesTotal - report.RulesDisabled
	splitDisabledRules(&report, presetDef.Rules.Disable, cfg.Rules.Disable)
	report.SeverityOverrides = sortedOverrideMap(mergeSeverityOverrides(
		presetDef.Rules.SeverityOverrides, cfg.Rules.SeverityOverrides,
	))
	report.DispatchSeam = seamFactJSON(collectDispatchSeamFacts(cfg, actx))

	for dir, profile := range actx.FeatureProfiles {
		report.Modules = append(report.Modules, moduleProfileJSON{Module: dir, Profile: profile})
	}

	// Map iteration is unordered — sort by module dir so the JSON output is
	// byte-stable across runs (same determinism class as T20-3/T21-3).
	slices.SortFunc(report.Modules, func(a, b moduleProfileJSON) int {
		return strings.Compare(a.Module, b.Module)
	})

	return report
}

// splitDisabledRules breaks the effective disable list into preset-pinned and
// config-supplied rule IDs, mirroring the text renderer's source breakdown.
func splitDisabledRules(report *doctorJSONReport, presetDisabled, disabled []string) {
	presetSet := make(map[string]bool, len(presetDisabled))
	for _, r := range presetDisabled {
		presetSet[r] = true
	}

	for _, r := range disabled {
		if presetSet[r] {
			report.DisabledFromPreset = append(report.DisabledFromPreset, r)
		} else {
			report.DisabledFromConfig = append(report.DisabledFromConfig, r)
		}
	}
}

// buildSuppressionAuditJSON runs the suppression audit pipeline and shapes
// the outcome for JSON output, including the fix plan/result when --prune-suppressions.
func buildSuppressionAuditJSON(
	ctx context.Context,
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
	fix bool,
	dryRun bool,
) (*suppressionAuditJSON, error) {
	entries, err := computeSuppressionAudit(ctx, cfg, actx)
	if err != nil {
		return nil, err
	}

	audit := &suppressionAuditJSON{Total: len(entries), Entries: entries}
	for _, e := range entries {
		switch e.Status {
		case suppression.AuditActive:
			audit.Active++
		case suppression.AuditStale:
			audit.Stale++
		case suppression.AuditUnknownRule:
			audit.UnknownRule++
		}
	}

	if fix {
		fixResult := applyOrPlanFix(entries, dryRun)
		audit.Fix = &suppressionFixJSON{
			DryRun:  dryRun,
			Removed: fixResult.Removed,
			Skipped: fixResult.Skipped,
			Files:   fixResult.Files,
		}

		// Same belt-and-braces guard as the text path (issue #126): a real
		// prune re-runs detection over the post-prune tree and fails loudly
		// when a removed directive's rule still fires — the JSON path must
		// not report success while the tree carries unsuppressed findings.
		if !dryRun {
			if err := verifyPruneRemovedNothingLive(ctx, cfg, actx, fixResult.Removed); err != nil {
				return nil, err
			}
		}
	}

	return audit, nil
}
