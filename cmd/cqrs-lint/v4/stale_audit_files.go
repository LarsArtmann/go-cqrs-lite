package main

import (
	"fmt"
	"os"

	"github.com/larsartmann/go-finding"
	"github.com/larsartmann/go-finding/pipeline"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/suppression"
)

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

	return fmt.Errorf("%d %w", len(stale)+len(unknown), errStaleSuppressions)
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
