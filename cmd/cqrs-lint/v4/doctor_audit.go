package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-finding"
	"github.com/larsartmann/go-finding/pipeline"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/suppression"
)

var errSuppressionAudit error = errorfamily.NewRejection(
	"cqrs_lint.suppression_audit",
	"suppression audit",
)

// runSuppressionAudit runs the full lint pipeline, collects all inline
// suppressions, cross-references them with findings, and renders an audit
// report showing each suppression's status (active, stale, unknown-rule).
// When fix is set, stale whole-line suppressions are removed from disk first
// and the report reflects the post-fix state; with dryRun the fix is only
// planned and no file changes.
func runSuppressionAudit(
	ctx context.Context,
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
	fix bool,
	dryRun bool,
) error {
	entries, err := computeSuppressionAudit(ctx, cfg, actx)
	if err != nil {
		return err
	}

	if fix {
		fixResult := applyOrPlanFix(entries, dryRun)
		renderFixSummary(os.Stdout, fixResult, dryRun)
		entries = dropRemovedEntries(entries, fixResult.Removed)

		// Belt-and-braces for false-stale verdicts (issue #126): re-run
		// detection over the post-prune tree — a directive whose rule now
		// fires was NOT stale, and failing loudly beats leaving a live
		// finding unsuppressed. Dry-runs change no files, so only real
		// prunes need the guard.
		if !dryRun {
			if err := verifyPruneRemovedNothingLive(ctx, cfg, actx, fixResult.Removed); err != nil {
				return err
			}
		}
	}

	renderSuppressionAudit(os.Stdout, entries)

	return nil
}

// computeSuppressionAudit runs the lint pipeline and classifies every inline
// suppression in the target tree. Shared by the text and JSON doctor paths.
func computeSuppressionAudit(
	ctx context.Context,
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
) ([]suppression.SuppressionAuditEntry, error) {
	applyConfigOverrides(cfg, actx)

	detectors := rules.RegisterAll(actx)

	result, _, err := runPipeline(ctx, cfg, detectors)
	if err != nil {
		return nil, errorfamily.WrapInfrastructuref(
			err, "cqrs_lint.suppression_audit_pipeline", "pipeline")
	}

	allFindings := collectFindings(result)

	goFilePaths := staleAuditGoFiles(actx)

	knownRuleIDs := make(map[string]bool, 200)
	for _, r := range rules.AllRules() {
		knownRuleIDs[r.ID] = true
	}

	return suppression.AuditSuppressions(goFilePaths, allFindings, knownRuleIDs), nil
}

// verifyPruneRemovedNothingLive re-runs the detection pipeline after a
// real prune and fails when any removed directive's rule fires at (or
// around) its old position: the stale verdict those removals rode on was
// wrong, and the working-tree now carries unsuppressed findings the user
// never asked for.
func verifyPruneRemovedNothingLive(
	ctx context.Context,
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
	removed []suppression.SuppressionAuditEntry,
) error {
	if len(removed) == 0 {
		return nil
	}

	verifyCfg := *cfg
	verifyCfg.Fix = false
	verifyCfg.DryRun = false

	result, _, err := runPipeline(ctx, &verifyCfg, rules.RegisterAll(actx))
	if err != nil {
		return errorfamily.WrapInfrastructuref(
			err, "cqrs_lint.suppression_audit_prune_verify_rerun", "prune verification re-run")
	}

	findings := collectFindings(result)

	var revived []string
	for _, entry := range removed {
		if suppression.WouldSuppress(findings, entry.File, entry.Line, entry.Rule) {
			revived = append(revived, fmt.Sprintf("%s:%d [%s]",
				shortenPath(entry.File), entry.Line, entry.Rule))
		}
	}

	if len(revived) > 0 {
		return errorfamily.WrapRejectionf(
			errSuppressionAudit,
			"cqrs_lint.pruned_suppressions_still_live",
			"suppression audit: pruned suppressions whose rules still fire -- RESTORE these directives, the stale verdict was wrong: %s",
			strings.Join(revived, ", "),
		)
	}

	return nil
}

// applyOrPlanFix removes stale directives from disk, or — with dryRun — only
// plans the removal and reports what WOULD change.
func applyOrPlanFix(
	entries []suppression.SuppressionAuditEntry,
	dryRun bool,
) suppression.FixResult {
	if dryRun {
		return suppression.PlanStaleInlineSuppressions(entries)
	}

	return suppression.RemoveStaleInlineSuppressions(entries)
}

// dropRemovedEntries filters audit entries whose (file, line) was rewritten
// by the fixer, so the rendered audit reflects the post-fix file state.
func dropRemovedEntries(
	entries []suppression.SuppressionAuditEntry,
	removed []suppression.SuppressionAuditEntry,
) []suppression.SuppressionAuditEntry {
	gone := make(map[string]bool, len(removed))
	for _, e := range removed {
		gone[fmt.Sprintf("%s:%d", e.File, e.Line)] = true
	}

	kept := make([]suppression.SuppressionAuditEntry, 0, len(entries))
	for _, e := range entries {
		if !gone[fmt.Sprintf("%s:%d", e.File, e.Line)] {
			kept = append(kept, e)
		}
	}

	return kept
}

// failOnStaleSuppressions re-runs the suppression classification and returns
// a non-nil error when stale or unknown-rule inline suppressions exist. It
// backs `doctor --fail-on-stale-suppressions` (the CI gate); the audit has
// already rendered the human-readable breakdown by the time this runs.
func failOnStaleSuppressions(
	ctx context.Context,
	cfg *AppConfig,
	actx *analyzer.AnalysisContext,
) error {
	entries, err := computeSuppressionAudit(ctx, cfg, actx)
	if err != nil {
		return err
	}

	var stale, unknown int
	for _, e := range entries {
		switch e.Status {
		case suppression.AuditStale:
			stale++
		case suppression.AuditUnknownRule:
			unknown++
		case suppression.AuditActive:
			// active suppressions are neither stale nor unknown
		}
	}

	return staleSuppressionError(stale, unknown)
}

// staleSuppressionError is the ONE fail-on-stale verdict, shared by the text
// and the JSON doctor paths: nil when nothing is stale or unknown-rule.
func staleSuppressionError(stale, unknown int) error {
	if stale == 0 && unknown == 0 {
		return nil
	}

	return errorfamily.WrapRejectionf(
		errSuppressionAudit,
		"cqrs_lint.stale_suppressions_found_doctor",
		"suppression audit: %d stale and %d unknown-rule suppressions found -- remove them or fix the rule IDs (see the audit above)",
		stale,
		unknown,
	)
}

// staleAuditGoFiles builds the audit scope for the stale-suppression checks:
// everything the analyzer attributed PLUS every file of every package the
// loader loaded. actx.GoFiles only covers packages importing go-cqrs-lite
// (the loader skips the rest), so a stale directive in a package without a
// cqrs import would never reach --fail-on-stale-suppressions or
// doctor --audit-suppressions. The loaded set comes from the same
// go/packages run the analyzer uses, so build constraints, vendor/ and
// testdata exclusions stay exactly the tool's existing ones. Test files of
// test packages remain outside: the loader runs with Tests:false.
func staleAuditGoFiles(actx *analyzer.AnalysisContext) []string {
	analyzed := make([]string, 0, len(actx.GoFiles))
	for _, gf := range actx.GoFiles {
		analyzed = append(analyzed, gf.Path)
	}

	loaded := make([][]string, 0, len(actx.Packages))
	for _, pkg := range actx.Packages {
		loaded = append(loaded, pkg.GoFiles)
	}

	return suppression.AuditScopeFiles(analyzed, loaded, actx.ProjectRoot)
}

// failRunOnStaleSuppressions is the `--fail-on-stale-suppressions` verdict for
// a lint run: non-nil when a stale or unknown-rule directive exists anywhere
// in the audit scope.
func failRunOnStaleSuppressions(
	actx *analyzer.AnalysisContext,
	result *pipeline.PipelineResult,
) error {
	files := staleAuditGoFiles(actx)
	allFindings := collectFindings(result)

	stale := suppression.DetectStaleSuppressions(files, allFindings)

	knownRuleIDs := make(map[string]bool, 200)
	for _, r := range rules.AllRules() {
		knownRuleIDs[r.ID] = true
	}

	unknown := suppression.DetectUnknownRuleSuppressions(files, knownRuleIDs)
	if len(stale) == 0 && len(unknown) == 0 {
		return nil
	}

	return errorfamily.WrapRejectionf(
		errStaleSuppressions, "cqrs_lint.stale_suppressions_found",
		"%d stale or unknown suppression directive(s) found", len(stale)+len(unknown),
	)
}

// warnStaleSuppressions prints warnings for stale inline suppressions (no
// finding fires at the comment's location) and suppressions referencing
// unknown rule IDs (typos or removed rules). Runs on every non-quiet lint run
// regardless of output format — the warnings go to stderr.
func warnStaleSuppressions(actx *analyzer.AnalysisContext, allFindings []finding.Finding) {
	files := staleAuditGoFiles(actx)

	for _, s := range suppression.DetectStaleSuppressions(files, allFindings) {
		fmt.Fprintln(os.Stderr, suppression.FormatStaleWarning(s))
	}

	knownRuleIDs := make(map[string]bool, 200)
	for _, r := range rules.AllRules() {
		knownRuleIDs[r.ID] = true
	}

	for _, s := range suppression.DetectUnknownRuleSuppressions(files, knownRuleIDs) {
		fmt.Fprintln(os.Stderr, suppression.FormatStaleWarning(s))
	}
}
