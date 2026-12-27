package main

import (
	"context"
	"fmt"
	"os"

	cmdguard "github.com/larsartmann/cmdguard/v5/pkg/cmdguard/v5"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// errScorecardBelowThreshold signals that the scorecard coverage is below the
// --scorecard-threshold gate. Returned so cmdguard sets a non-zero exit code.
var errScorecardBelowThreshold error = errorfamily.NewRejection(
	"cqrs_lint.scorecard_command_below_threshold", "scorecard coverage below threshold",
)

// scorecardFlags adds --scorecard-threshold to the scorecard subcommand.
// --format/-o and --color are inherited from the root command (and the config
// file) so every command honors the SAME output knobs — no per-subcommand
// shadow copies with divergent defaults.
type scorecardFlags struct {
	Threshold int `default:"0" flag:"scorecard-threshold" help:"Exit non-zero if coverage is below N% (CI gate)"`
}

func setupScorecardCommand(cli *cmdguard.CLI[AppConfig]) error {
	cmd, err := cmdguard.NewCommand(
		"scorecard",
		scorecardFlags{},
		func(ctx context.Context, cfg *AppConfig, flags scorecardFlags) error {
			if err := validateFormatFlag(cfg.Format, formatsScorecard...); err != nil {
				return err
			}

			actx, err := analyzer.BuildContext(cfg.Path)
			if err != nil {
				return errorfamily.WrapInfrastructuref(
					err,
					"cqrs_lint.scorecard_command_load_packages",
					"load packages",
				)
			}

			if err := resolveScorecardPreset(cfg); err != nil {
				return err
			}
			applyConfigOverrides(cfg, actx)

			return runScorecardThenPolicy(cfg, func() error {
				return runScorecard(ctx, cfg, actx, flags.Threshold)
			})
		},
		cmdguard.WithShort(
			withFormatsSuffix(
				"Show module adoption scorecard (used/missing/coverage)",
				formatsScorecard,
			),
		),
		cmdguard.WithNoArgs(),
	)
	return registerCommand(cli, "scorecard", cmd, err)
}

// runScorecardThenPolicy renders the scorecard first and reports the owner
// policy afterwards. The policy verdict keeps the last word (the exit code is
// non-zero on any violation), but the table is already on screen: an expired
// waiver shows its EXPIRED row above the line that names it, and a JSON
// consumer receives the expired_waivers array beside the error.
func runScorecardThenPolicy(cfg *AppConfig, render func() error) error {
	if err := render(); err != nil {
		return err
	}
	return checkOwnerPolicy(cfg)
}

// resolveScorecardPreset fixes the effective preset to the scored project's
// own config before feature overrides resolve: a preset recorded in
// <path>/.cqrs-lint.json wins, and the operator's cwd config (cmdguard
// loader) fills only when the project records none. Without this,
// `scorecard --path X` run from a config-carrying cwd scores X against the
// operator's preset instead of its own. The waivers follow the same
// convention (resolveScorecardWaivers).
func resolveScorecardPreset(cfg *AppConfig) error {
	project, found, err := analyzer.LoadProjectConfig(cfg.Path)
	if err != nil {
		return errorfamily.WrapRejectionf(err, "cqrs_lint.scorecard_command_preset", "scorecard")
	}
	if found && project.Preset != "" && project.Preset != analyzer.PresetNone {
		cfg.Preset = project.Preset
	}
	return nil
}

// runScorecard is the single scorecard entry point shared by the root
// --scorecard flag and the scorecard subcommand. Both compute the same result
// (including the deprecated-modules panel) and render with the shared
// --format/--color. Only the subcommand passes a non-zero threshold to arm
// the CI coverage gate.
func runScorecard(
	ctx context.Context,
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
	threshold int,
) error {
	result, err := computeScorecardResult(ctx, cfg, actx)
	if err != nil {
		return err
	}

	out, err := renderScorecard(result, cfg.Format, parseColorMode(cfg.Color))
	if err != nil {
		return errorfamily.WrapRejectionf(err, "cqrs_lint.scorecard_command_render", "render scorecard")
	}

	fmt.Print(out)

	if threshold > 0 && result.Summary.CoveragePercent < threshold {
		fmt.Fprintf(os.Stderr,
			"scorecard coverage %d%% is below threshold %d%%\n",
			result.Summary.CoveragePercent, threshold)
		return errorfamily.WrapRejectionf(
			errScorecardBelowThreshold, "cqrs_lint.scorecard_command_below_threshold_gate",
			"%d%% < %d%%",
			result.Summary.CoveragePercent, threshold)
	}

	return nil
}

// computeScorecardResult builds the scorecard from the analyzed module's own
// evidence (analyzer.ScorecardEvidence: the module's packages plus its go.work
// members; a nested non-member module scores alone), the config's module pins
// and waivers, and the deprecated-surface panel. The panel keeps reading the
// whole run like the lint detectors it shares: only the adoption evidence is
// scoped, the lint run is untouched.
func computeScorecardResult(
	ctx context.Context,
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
) (ScorecardResult, error) {
	evidence, testImports, err := actx.ScorecardEvidence()
	if err != nil {
		return ScorecardResult{}, errorfamily.WrapRejectionf(
			err, "cqrs_lint.scorecard_command_evidence_scope", "scorecard: resolve evidence scope",
		)
	}
	// Test-only modules (systemscenario, scenario, stack/memory) reach the
	// scorecard ONLY through _test.go imports: the typed load runs with
	// Tests: false, so the evidence walk supplies the missing pass (issue #69).
	usage, err := scorecardUsage(cfg, evidence, testImports)
	if err != nil {
		return ScorecardResult{}, err
	}

	waivers, err := resolveScorecardWaivers(cfg)
	if err != nil {
		return ScorecardResult{}, errorfamily.WrapRejectionf(err, "cqrs_lint.scorecard_command_waivers", "scorecard")
	}
	fp := compositionWideProfile(evidence)
	result, err := ComputeScorecardWithWaivers(
		analyzer.DefaultCatalog, usage, fp, cfg.Preset, waivers,
	)
	if err != nil {
		return ScorecardResult{}, errorfamily.WrapRejectionf(err, "cqrs_lint.scorecard_command_compute", "scorecard")
	}
	result.Deprecated = ComputeDeprecatedPanel(ctx, actx)
	result.Summary.ModernityGrade = ModernityGrade(result.Deprecated, fp)

	return result, nil
}

// scorecardUsage detects module usage from the scoped evidence and overlays
// the project's explicit scorecard.modules pins (config pins beat detection).
func scorecardUsage(
	cfg *AppConfig,
	evidence *analyzer.AnalysisContext,
	testImports []string,
) (map[analyzer.ModuleKey]analyzer.ModuleUsage, error) {
	usage := analyzer.DetectUsedModules(
		evidence.Packages, evidence.GoFiles, testImports, analyzer.DefaultCatalog,
	)
	pins, err := resolveScorecardModulePins(cfg)
	if err != nil {
		return nil, errorfamily.WrapRejectionf(err, "cqrs_lint.scorecard_command_module_pins", "scorecard")
	}
	if err := analyzer.ApplyModulePins(usage, pins); err != nil {
		return nil, errorfamily.WrapRejectionf(err, "cqrs_lint.scorecard_command_module_pins_apply", "scorecard")
	}

	return usage, nil
}
