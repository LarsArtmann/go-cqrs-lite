package performance

import (
	"context"
	"go/ast"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// P016: system.Find with system.Limit but no system.OrderBy.
//
// A capped read (system.Limit(n)) whose options carry no sort order returns
// an arbitrary subset: without system.OrderBy the engine's row order is
// undefined, so which rows land in the page differs across runs and
// engines. The library documents this on Limit itself. Sort before capping
// (system.OrderBy(field, system.Asc)) or read the whole collection
// (system.Unlimited) and sort in Go. Unlimited or Exact next to Limit does
// not silence the rule: the subset stays arbitrary. An opts... spread keeps
// the rule silent because the option set is unknown at the call site.
//
// When the truncated result is sorted afterwards (sort.Slice, slices.SortFunc
// and friends), the finding notes that the sort only orders the arbitrary
// subset; see p016_sort.go.
//
//nolint:ireturn // factory returns public interface
func NewP016Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"P016-limit-without-order",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			for _, gf := range ctx.GoFiles {
				if gf.IsTest || gf.Pkg == nil || gf.AST == nil {
					continue
				}

				findings = append(findings, p016ScanFile(ctx, gf)...)
			}

			return findings, nil
		},
	)
}

// p016ScanFile reports capped Find calls without a sort order in one file,
// walking every top-level function declaration.
func p016ScanFile(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile) []finding.Finding {
	var findings []finding.Finding

	for _, decl := range gf.AST.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		findings = append(findings, p016ScanFunc(ctx, gf, fn, fn.Body)...)
	}

	return findings
}

// p016ScanFunc scans one function body for capped Find calls, recursing into
// closures so each call is attributed to its innermost enclosing function.
func p016ScanFunc(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	fn ast.Node,
	body *ast.BlockStmt,
) []finding.Finding {
	var findings []finding.Finding

	ast.Inspect(body, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			findings = append(findings, p016ScanFunc(ctx, gf, lit, lit.Body)...)

			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok || !p016IsSystemFind(gf, call) {
			return true
		}

		if f, ok := p016Finding(ctx, gf, call, fn); ok {
			findings = append(findings, f)
		}

		return true
	})

	return findings
}

// p016IsSystemFind reports whether the call instantiates the system package's
// projection read: the callee is a generic instantiation (IndexExpr for one
// type argument, IndexListExpr for several) of a Find selector whose
// qualifier resolves to the system package. A non-generic Find (plain call
// or method) never matches.
func p016IsSystemFind(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	switch call.Fun.(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
	default:
		return false
	}

	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	if !ok || sel.Sel.Name != "Find" {
		return false
	}

	return analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/system")
}

// p016Finding builds the P016 finding for a capped Find call without a sort
// order. The sort-after-truncation note is appended when the result variable
// feeds a sort helper later in the same function.
func p016Finding(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	call *ast.CallExpr,
	fn ast.Node,
) (finding.Finding, bool) {
	if !p016CappedUnsorted(call.Args) {
		return finding.Finding{}, false
	}

	pos := ctx.Fset.Position(call.Pos())

	f, err := findingTemplate.Builder(
		"P016",
		p016Message(gf, call, fn),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(pos.Filename), pos.Line, pos.Column),
	).
		WithConfidence(finding.ConfidenceHigh).
		WithFixStrategy(finding.FixStrategySuggest).
		WithSuggestion("Pass system.OrderBy(field, system.Asc) before system.Limit, " +
			"or read the whole collection with system.Unlimited and sort in Go.").
		WithSnippet(ctx.SourceLine(pos.Filename, pos.Line)).
		Build()
	if err != nil {
		return finding.Finding{}, false
	}

	return f, true
}

// p016Message assembles the P016 message: the collection read, the missing
// sort order, and the sort-after-truncation note when one is detected.
func p016Message(gf *analyzer.GoFile, call *ast.CallExpr, fn ast.Node) string {
	message := "capped read " + p016CollectionText(call) +
		" (system.Limit without system.OrderBy): the engine returns an " +
		"arbitrary subset, so the page content is not stable across runs or engines"

	if p016SortedAfterTruncation(gf, fn, call) {
		message += " (the result is sorted after truncation, so the sort only orders an arbitrary subset)"
	}

	return message
}

// p016CollectionText renders the collection argument as it appears in the
// source: a string literal with its quotes, or the bare identifier.
func p016CollectionText(call *ast.CallExpr) string {
	if len(call.Args) < 3 {
		return "?"
	}

	switch expr := call.Args[2].(type) {
	case *ast.BasicLit:
		return expr.Value
	case *ast.Ident:
		return expr.Name
	default:
		return analyzer.ExprString(expr)
	}
}

// p016CappedUnsorted reports whether the Find options cap the read
// (system.Limit) without sorting it (system.OrderBy). Unlimited or Exact
// alongside Limit does not silence the rule, and an opts... spread returns
// false because the option set is unknown.
func p016CappedUnsorted(args []ast.Expr) bool {
	if len(args) < 4 {
		return false
	}

	hasLimit, hasOrderBy := false, false

	for _, arg := range args[3:] {
		if _, spread := arg.(*ast.Ellipsis); spread {
			return false
		}

		opt, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}

		switch p016OptionName(opt) {
		case "Limit":
			hasLimit = true
		case "OrderBy":
			hasOrderBy = true
		}
	}

	return hasLimit && !hasOrderBy
}

// p016OptionName renders a Find option call's function name, unwrapping
// generic instantiation wrappers the way the metaengine scanner does. A
// bare identifier (an unqualified option) yields "".
func p016OptionName(opt *ast.CallExpr) string {
	sel, ok := analyzer.SelectorFromExpr(opt.Fun)
	if !ok {
		return ""
	}

	return sel.Sel.Name
}
