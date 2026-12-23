package adoption

import (
	"context"
	"fmt"
	"go/ast"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// F034 detects a declared sort or filter that no read applies: a
// metaengine.Query[I, R](collection, metaengine.SortOnField[R](...)) or
// FilterOnField declaration, the shape that asks the planner for an ordered
// layout or an index, with no read of that collection passing the sort or
// the filter. The declaration only pays off when a read applies it: a
// system.Find with system.OrderBy/system.Where, or a typed reader method
// with metaengine.WithSort/WithSortColumns/WithFilter. A declaration no read
// applies is dead configuration: the application sorts or filters in Go and
// the planned index is never used.
//
// The verdict is the registry's (CQRSRegistry.HasAppliedPushdownRead), the
// same evidence the adoption credit FeatureProfile.MetaenginePushdown is
// computed from, so the rule and the credit cannot disagree on what
// "applied" means. Every unapplied declaration gets its own finding,
// anchored at its Query call. Severity info: the code is correct, only the
// declaration is unused. Confidence medium: an option built elsewhere and
// spread into a read (opts...) is invisible to the scan; waive such a site
// with //cqrs-lint:ignore(F034) plus a reason.
//
//nolint:ireturn // factory returns public interface
func NewF034Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"F034-declared-sort-never-applied",
		func(_ context.Context) ([]finding.Finding, error) {
			return f034Findings(ctx)
		},
	)
}

// f034MessageFormat is the finding message; its argument is the collection.
const f034MessageFormat = "Declared sort/filter on %q is never applied: no read of the " +
	"collection passes system.OrderBy/Where or a reader WithSort/WithFilter, " +
	"so the planned index or ordering is unused"

// f034SuggestionFormat is the fix suggestion; its argument is the collection.
const f034SuggestionFormat = "Pass system.OrderBy(field, system.Asc) or system.Where on " +
	"the system.Find that reads %q, or metaengine.WithSort/WithFilter on the typed " +
	"reader; or drop the declaration and sort in Go."

// f034Findings returns one finding per declared Query whose SortOnField or
// FilterOnField no read applies. A finding that fails to build is a detector
// defect; it is surfaced instead of silently dropping the report.
func f034Findings(ctx *analyzer.AnalysisContext) ([]finding.Finding, error) {
	var out []finding.Finding

	for _, query := range ctx.Registry.MetaengineQueries {
		if !f034DeclaresPushdown(query) || ctx.Registry.HasAppliedPushdownRead(query) {
			continue
		}

		f, err := f034Finding(ctx, query)
		if err != nil {
			return nil, err
		}

		out = append(out, f)
	}

	return out, nil
}

// f034DeclaresPushdown reports whether the declaration asks the planner for
// a sort or a filter: only such a declaration can go unused.
func f034DeclaresPushdown(query analyzer.QueryDeclInfo) bool {
	return query.HasSortOnField || query.HasFilterOnField
}

// f034Finding builds the finding for one unapplied declaration, anchored at
// the Query call the registry recorded.
func f034Finding(ctx *analyzer.AnalysisContext, query analyzer.QueryDeclInfo) (finding.Finding, error) {
	// A collection the call site does not name falls back to the result
	// type, which the reader path keys its reads by (F022 does the same).
	collection := query.Collection
	if collection == "" {
		collection = query.ResultType
	}

	return findingTemplate.Builder(
		"F034",
		fmt.Sprintf(f034MessageFormat, collection),
		finding.SeverityInfo,
		f034Position(ctx, query),
	).
		WithConfidence(finding.ConfidenceMedium).
		WithFixStrategy(finding.FixStrategySuggest).
		WithSuggestion(fmt.Sprintf(f034SuggestionFormat, collection)).
		WithSnippet(ctx.SourceLine(query.File, query.Line)).
		Build()
}

// f034Position locates the declaration for the finding: the file and line
// the registry recorded, plus the column of the Query call on that line when
// the parsed file is at hand (0 otherwise: a line-anchored position).
func f034Position(ctx *analyzer.AnalysisContext, query analyzer.QueryDeclInfo) finding.Position {
	return finding.Pos(finding.FilePath(query.File), query.Line, f034Column(ctx, query))
}

// f034Column returns the column of the metaengine.Query call declared on
// query.Line of query.File, or 0 when no parsed file or call matches.
func f034Column(ctx *analyzer.AnalysisContext, query analyzer.QueryDeclInfo) int {
	for _, gf := range ctx.GoFiles {
		if gf == nil || gf.AST == nil || gf.Path != query.File {
			continue
		}

		column, _ := f034CallColumn(ctx, gf, query.Line)

		return column
	}

	return 0
}

// f034CallColumn returns the column of the first metaengine.Query call in gf
// that starts on line; ok is false when the file holds no such call.
func f034CallColumn(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile, line int) (int, bool) {
	var column int

	found := false

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		if found {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := analyzer.SelectorFromExpr(call.Fun)
		if !ok || sel.Sel.Name != "Query" ||
			!analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine") {
			return true
		}

		if pos := ctx.Fset.Position(call.Pos()); pos.Line == line {
			column, found = pos.Column, true
		}

		return !found
	})

	return column, found
}
