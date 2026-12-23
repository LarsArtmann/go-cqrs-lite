package architecture

import (
	"context"
	"fmt"
	"go/token"
	"slices"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// e025MessageFormat is the finding message; its verbs name the function, the
// projection read and the number of command fields copied from it.
const e025MessageFormat = "write path %q builds a command from projection %q (%d field(s) copied): " +
	"a snapshot command carries projection state, so a concurrent write between the read and the dispatch is silently overwritten"

// e025Suggestion names the two sanctioned shapes.
const e025Suggestion = "Send the intent, not the snapshot: a narrow command with only the fields the caller changes " +
	"(the decider applies them to journal truth), or fold the current state in the decider (a StateFromJournal load)."

// e025HighConfidenceFields is the number of command fields one read sources
// at which the finding is reported with high confidence; two report medium.
const e025HighConfidenceFields = 3

// e025MinCopiedFields is the smallest number of command fields one read
// sources at which the finding is reported; a single field is reference
// resolution (an ID the command needs), not a snapshot.
const e025MinCopiedFields = 2

// E025: a write path builds a whole-state command from a projection read.
// A command is an intent: it carries the fields the caller wants to change,
// and the decider applies them to journal truth. A command that carries a
// snapshot copied from a projection ("read the view, change one field,
// dispatch the view back") overwrites a concurrent write that landed between
// the read and the dispatch, because projections are eventually consistent.
// The rule reads lintutil's write-path picture of every non-test function: a
// read whose result fields are copied into a command literal is a snapshot
// source when a dispatch follows it in source order, and it reports one
// finding per such read, anchored at the read site. A read that is also a
// guard (its result selects between refusing and continuing) stays silent:
// rule E024 owns that read, and the two rules report one finding per read
// site. A read that sources a single command field stays silent: one copied
// field is reference resolution (an ID the command needs), not a snapshot.
// Three further shapes stay silent: a journal fold (a read named
// ...FromJournal; the folded state is truth), a read that no dispatch
// follows (the command is built after the write), and a read whose result
// reaches no command literal.
//
//nolint:ireturn // factory returns public interface
func NewE025Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E025-whole-state-command-from-read",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			for _, gf := range ctx.GoFiles {
				if gf.IsTest || gf.Pkg == nil || gf.AST == nil {
					continue
				}

				e025ReportFile(ctx, gf, &findings)
			}

			return findings, nil
		},
	)
}

// e025ReportFile appends the findings of the write paths of one file: one
// per snapshot read of a path that dispatches.
func e025ReportFile(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile, findings *[]finding.Finding) {
	for _, path := range lintutil.AnalyzeWritePaths(ctx, gf) {
		if len(path.Dispatches) == 0 {
			continue
		}

		for _, read := range path.Reads {
			e025ReportRead(ctx, gf, path, read, findings)
		}
	}
}

// e025ReportRead appends the finding for one read site when it is no guard,
// sources at least two command fields and a dispatch site follows it.
func e025ReportRead(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile, path lintutil.WritePath,
	read lintutil.ReadSite, findings *[]finding.Finding,
) {
	copied := e025CopiedFields(read)
	if copied < e025MinCopiedFields || e025IsGuard(read) {
		return
	}

	if e025IsJournalFold(read.Callee) || !e025HasDispatchAfter(path, read.Pos) {
		return
	}

	confidence := finding.ConfidenceMedium
	if copied >= e025HighConfidenceFields {
		confidence = finding.ConfidenceHigh
	}

	f, err := e025Finding(ctx, gf, path, read, copied, confidence)
	lintutil.AppendBuild(findings, f, err)
}

// e025CopiedFields returns the number of command fields the read sources.
// lintutil records one ReadUseCmdField per occurrence of the read's result
// inside a command literal (a type named ...Cmd or ...Input), and the shape
// Field: view.Field yields exactly one per field.
func e025CopiedFields(read lintutil.ReadSite) int {
	count := 0

	for _, use := range read.Uses {
		if use.Kind == lintutil.ReadUseCmdField {
			count++
		}
	}

	return count
}

// e025IsGuard reports whether the read is a guard: its result selects
// between refusing and continuing. Rule E024 owns that read and reports it,
// so E025 skips it and the two rules keep one finding per read site.
func e025IsGuard(read lintutil.ReadSite) bool {
	return slices.ContainsFunc(read.Uses, func(use lintutil.ReadUse) bool {
		return use.Kind == lintutil.ReadUseGuard
	})
}

// e025IsJournalFold reports whether the read's callee is a journal fold
// (...StateFromJournal or any other ...FromJournal): folded data is truth.
func e025IsJournalFold(callee string) bool {
	return strings.Contains(callee, "FromJournal")
}

// e025HasDispatchAfter reports whether a dispatch site comes after pos.
func e025HasDispatchAfter(path lintutil.WritePath, pos token.Pos) bool {
	return slices.ContainsFunc(path.Dispatches, func(site lintutil.DispatchSite) bool {
		return site.Pos > pos
	})
}

// e025Finding builds the finding for one snapshot read, anchored at the
// read site.
func e025Finding(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile, path lintutil.WritePath,
	read lintutil.ReadSite, copied int, confidence finding.Confidence,
) (finding.Finding, error) {
	pos := ctx.Fset.Position(read.Pos)

	return findingTemplate.Builder(
		"E025",
		fmt.Sprintf(e025MessageFormat, path.Name, read.Callee, copied),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(gf.Path), pos.Line, pos.Column),
	).
		WithCategory(finding.CategoryStructure).
		WithConfidence(confidence).
		WithSuggestion(e025Suggestion).
		WithSnippet(ctx.SourceLine(gf.Path, pos.Line)).
		Build()
}
