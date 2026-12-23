package architecture

import (
	"context"
	"fmt"
	"go/token"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// e026MessageFormat is the finding message; its verbs name the function and
// the number of dispatches on the worst-case request path, followed by the
// loop part (empty when no dispatch on that path sits inside a loop).
const e026MessageFormat = "write path %q runs a multi-command process in the delivery layer (up to %d dispatches on one request path%s): " +
	"the rule lives in an HTTP handler, so a CLI, a job or an import cannot reuse it"

// e026LoopPartFormat is the message part that counts the dispatches on the
// counted path that sit inside a loop; it is only rendered when at least one
// dispatch is in one.
const e026LoopPartFormat = ", %d inside a loop"

// e026Suggestion names the two sanctioned shapes.
const e026Suggestion = "Move the sequence into an application process (a method on the application system that takes the intent " +
	"and performs the dispatches) and let the handler only parse and call it; for multi-step rules prefer a saga (deriver) " +
	"so every step is an event reaction."

// E026: a multi-command process lives in the delivery layer. A sequence of
// several commands (create this, update that, link them) is a process, and
// when it lives inside an HTTP handler it exists once per delivery channel:
// the CLI, a job or an import cannot reuse it, the handler grows, and every
// step is dispatched on its own with no atomic boundary. The rule reads
// lintutil's write-path picture of every non-test function: a handler (a
// parameter of type *http.Request or http.ResponseWriter) with two or more
// dispatch sites on one execution path, direct or through a same-package
// wrapper, runs such a process, and it reports one finding per handler,
// anchored at the first dispatch site on that path. Sibling branches do not
// add up (a switch that picks one helper per request dispatches once) and a
// loop of independent single commands is a batch, not a process, so only a
// loop that chains several commands per iteration counts. Three shapes
// stay silent: a handler with at most one dispatch on every path (the
// plain command forwarder, a switch over sibling helpers, a batch loop), a
// function without handler parameters (an application process may dispatch
// as often as the business needs), and test files.
//
//nolint:ireturn // factory returns public interface
func NewE026Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E026-process-in-delivery-layer",
		42,
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			for _, gf := range ctx.GoFiles {
				if gf.IsTest || gf.Pkg == nil || gf.AST == nil {
					continue
				}

				e026ReportFile(ctx, gf, &findings)
			}

			return findings, nil
		},
	)
}

// e026ReportFile appends the findings of the write paths of one file: one
// per handler that runs a multi-command process.
func e026ReportFile(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile, findings *[]finding.Finding) {
	for _, path := range lintutil.AnalyzeWritePaths(ctx, gf) {
		e026ReportPath(ctx, gf, path, findings)
	}
}

// e026ReportPath appends the finding for one write path when it is a
// handler whose worst-case execution path has two or more dispatch sites.
func e026ReportPath(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	path lintutil.WritePath,
	findings *[]finding.Finding,
) {
	if !path.IsHandler {
		return
	}

	tally := e026WorstCasePath(path)
	if tally.count < 2 {
		return
	}

	f, err := e026Finding(ctx, gf, path, tally)
	lintutil.AppendBuild(findings, f, err)
}

// e026LoopPart returns the message part that counts the dispatches inside a
// loop, or "" when no loop is involved.
func e026LoopPart(inLoop int) string {
	if inLoop == 0 {
		return ""
	}

	return fmt.Sprintf(e026LoopPartFormat, inLoop)
}

// e026Finding builds the finding for one handler, anchored at the first
// dispatch site of the counted path.
func e026Finding(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	path lintutil.WritePath,
	tally e026PathTally,
) (finding.Finding, error) {
	pos := e026Anchor(ctx, path, tally)
	message := fmt.Sprintf(e026MessageFormat, path.Name, tally.count, e026LoopPart(tally.inLoop))

	return findingTemplate.Builder(
		"E026",
		message,
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(gf.Path), pos.Line, pos.Column),
	).
		WithCategory(finding.CategoryStructure).
		WithConfidence(finding.ConfidenceHigh).
		WithSuggestion(e026Suggestion).
		WithSnippet(ctx.SourceLine(gf.Path, pos.Line)).
		Build()
}

// e026Anchor returns the position of the first dispatch site on the counted
// path; the first site of the body stands in when the worst case is
// ambiguous and the path names none. Tied worst cases resolve to the first
// branch in source order, so the two agree.
func e026Anchor(ctx *analyzer.AnalysisContext, path lintutil.WritePath, tally e026PathTally) token.Position {
	first := path.Dispatches[0].Pos
	if tally.first != token.NoPos {
		first = tally.first
	}

	return ctx.Fset.Position(first)
}
