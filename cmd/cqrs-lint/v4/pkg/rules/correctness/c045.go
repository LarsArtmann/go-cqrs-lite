package correctness

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// C045: non-idempotent fold in a metaengine.Query declaration.
// Event-sourced projections are re-applied (replay, catch-up, rebuild), so a
// fold must be idempotent: applying the same event twice must yield the same
// state. Two shapes break that: (1, confidence high) the handler returns the
// RELATIVE types metaengine.Delta (counter increment) or metaengine.Append
// (log append), so replay counts twice or duplicates a log entry; (2,
// confidence medium) the handler increments or decrements non-local state
// (s.Count++, s.Count += 1, s.Count = s.Count + 1) instead of assigning an
// absolute value. One finding per declaration, anchored at the first
// offending fold arm; local accumulators (total := 0; total++) never flag.
//
//nolint:ireturn // factory returns public interface
func NewC045Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"C045-non-idempotent-fold",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			for _, gf := range ctx.GoFiles {
				if gf.IsTest {
					continue
				}

				if gf.Pkg == nil || gf.Pkg.TypesInfo == nil || gf.AST == nil {
					continue
				}

				findings = append(findings, detectNonIdempotentFolds(ctx, gf)...)
			}

			return findings, nil
		},
	)
}

// foldRisk counts the offending fold arms of one Query declaration per
// relative-update kind.
type foldRisk struct {
	deltas    int // handlers returning metaengine.Delta (relative counter)
	appends   int // handlers returning metaengine.Append (log append)
	mutations int // in-place inc/dec on non-local state
}

// detectNonIdempotentFolds scans one file for metaengine.Query declarations
// whose fold arms break replay idempotence; one finding per declaration.
func detectNonIdempotentFolds(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
) []finding.Finding {
	var findings []finding.Finding

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isMetaengineQueryDecl(gf, call) {
			return true
		}
		if f, ok := c045Finding(ctx, gf, call); ok {
			findings = append(findings, f)
		}

		return true
	})

	return findings
}

// isMetaengineQueryDecl reports whether call is a metaengine.Query[Q, R]
// generic instantiation. The instantiation's Fun is an *ast.IndexListExpr,
// which a plain selector call walk cannot see (same shape as the
// Query-decl registry scanner).
func isMetaengineQueryDecl(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	idxList, ok := call.Fun.(*ast.IndexListExpr)
	if !ok || len(idxList.Indices) != 2 {
		return false
	}

	sel, ok := analyzer.SelectorFromExpr(idxList.X)
	if !ok || sel.Sel.Name != "Query" {
		return false
	}

	return analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine")
}

// isMetaengineFoldArm reports whether arg is a fold-arm constructor call
// (On, OnTyped, OnRecord, OnRecordTyped) with the metaengine qualifier.
func isMetaengineFoldArm(gf *analyzer.GoFile, arg ast.Expr) (*ast.CallExpr, bool) {
	call, ok := arg.(*ast.CallExpr)
	if !ok {
		return nil, false
	}

	sel, _ := analyzer.SelectorFromExpr(call.Fun)
	if sel == nil {
		return nil, false
	}

	switch sel.Sel.Name {
	case "On", "OnTyped", "OnRecord", "OnRecordTyped":
		if analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine") {
			return call, true
		}
	}

	return nil, false
}

// c045Finding inspects every fold arm of one Query declaration and builds a
// single finding anchored at the first offending arm, when any.
func c045Finding(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	call *ast.CallExpr,
) (finding.Finding, bool) {
	risk, firstArm := scanFoldArms(gf, call)
	if risk.deltas+risk.appends+risk.mutations == 0 {
		return finding.Finding{}, false
	}

	f, err := buildC045Finding(ctx, call, risk, firstArm)
	if err != nil {
		return finding.Finding{}, false
	}

	return f, true
}

// buildC045Finding stamps the C045 finding at the first offending arm.
// Delta/Append returns are the precisely typed signal and carry high
// confidence; in-place mutations alone carry medium.
func buildC045Finding(
	ctx *analyzer.AnalysisContext,
	call *ast.CallExpr,
	risk foldRisk,
	firstArm *ast.CallExpr,
) (finding.Finding, error) {
	pos := ctx.Fset.Position(firstArm.Pos())

	confidence := finding.ConfidenceMedium
	if risk.deltas > 0 || risk.appends > 0 {
		confidence = finding.ConfidenceHigh
	}

	return findingTemplate.Builder(
		"C045",
		c045Message(queryCollectionName(call), risk),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(pos.Filename), pos.Line, pos.Column),
	).
		WithConfidence(confidence).
		WithSuggestion("Return an absolute value from every fold: one row per entity " +
			"keyed by entity ID (read it back with GroupedCount), or key log entries " +
			"by event ID.").
		WithSnippet(ctx.SourceLine(pos.Filename, pos.Line)).
		Build()
}

// scanFoldArms classifies every fold arm of a Query declaration, recording
// the per-kind counts and the first offending arm (argument order).
func scanFoldArms(gf *analyzer.GoFile, call *ast.CallExpr) (foldRisk, *ast.CallExpr) {
	var risk foldRisk

	var firstArm *ast.CallExpr

	for _, arg := range call.Args {
		arm, ok := isMetaengineFoldArm(gf, arg)
		if !ok {
			continue
		}
		if applyArmRisk(gf, arm, &risk) && firstArm == nil {
			firstArm = arm
		}
	}

	return risk, firstArm
}

// applyArmRisk classifies one fold arm (the handler is its last argument, a
// func literal) into the per-kind counters; it reports whether it offended.
func applyArmRisk(gf *analyzer.GoFile, arm *ast.CallExpr, risk *foldRisk) bool {
	if len(arm.Args) == 0 {
		return false
	}

	handler, _ := arm.Args[len(arm.Args)-1].(*ast.FuncLit)
	if handler == nil {
		return false
	}

	offended := false

	switch relativeResultKind(gf, handler) {
	case "Delta":
		risk.deltas++
		offended = true
	case "Append":
		risk.appends++
		offended = true
	}

	if hasNonLocalMutation(gf, handler) {
		risk.mutations++
		offended = true
	}

	return offended
}

// relativeResultKind reports the metaengine relative-return type a fold
// handler declares: "Delta" (relative counter) or "Append" (log append),
// or "" for absolute state.
func relativeResultKind(gf *analyzer.GoFile, handler *ast.FuncLit) string {
	if handler.Type.Results == nil {
		return ""
	}

	for _, field := range handler.Type.Results.List {
		if name, ok := relativeResultName(gf, field.Type); ok {
			return name
		}
	}

	return ""
}

// relativeResultName classifies one result-type expression: the qualified
// metaengine form checks the package qualifier; a bare identifier resolves
// through its type object, falling back to a file-level metaengine link
// when types are silent.
func relativeResultName(gf *analyzer.GoFile, expr ast.Expr) (string, bool) {
	if sel, ok := expr.(*ast.SelectorExpr); ok &&
		(sel.Sel.Name == "Delta" || sel.Sel.Name == "Append") &&
		analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine") {
		return sel.Sel.Name, true
	}

	ident, ok := expr.(*ast.Ident)
	if !ok || (ident.Name != "Delta" && ident.Name != "Append") {
		return "", false
	}

	if obj, ok := gf.Pkg.TypesInfo.Uses[ident].(*types.TypeName); ok && obj.Pkg() != nil {
		return ident.Name, analyzer.PathContainsFragment(obj.Pkg().Path(), "go-cqrs-lite/metaengine")
	}

	return ident.Name, fileHasMetaengineLink(gf)
}

// hasNonLocalMutation reports whether the handler increments or decrements
// non-local state (IncDecStmt, or +=/-=/x = x + n assignment): targets
// rooted in a body-declared local accumulator are replay-safe; handler
// parameters (declared in Type, not Body) stay non-local.
func hasNonLocalMutation(gf *analyzer.GoFile, handler *ast.FuncLit) bool {
	locals := make(map[string]bool)

	ast.Inspect(handler.Body, func(n ast.Node) {
		if ident, ok := n.(*ast.Ident); ok && gf.Pkg.TypesInfo.Defs[ident] != nil {
			locals[ident.Name] = true
		}
	})

	found := false

	ast.Inspect(handler.Body, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.IncDecStmt:
			found = found || isNonLocalTarget(locals, stmt.X)
		case *ast.AssignStmt:
			found = found || relativeAssign(locals, stmt)
		}

		return true
	})

	return found
}

// isNonLocalTarget reports whether a mutation target escapes the handler's
// local scope: a selector chain rooted outside the handler (s.Count, a
// field of the input state) or a bare captured identifier. Index and
// pointer targets are conservatively ignored.
func isNonLocalTarget(locals map[string]bool, expr ast.Expr) bool {
	e := expr

	for {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			break
		}

		e = sel.X
	}

	ident, ok := e.(*ast.Ident)

	return ok && !locals[ident.Name]
}

// relativeAssign reports whether an assignment updates a non-local target
// relative-style: +=, -=, or x = x ± n. For plain = the RHS must be a
// +/- binary expression naming the target as an operand.
func relativeAssign(locals map[string]bool, stmt *ast.AssignStmt) bool {
	if stmt.Tok != token.ADD_ASSIGN && stmt.Tok != token.SUB_ASSIGN && stmt.Tok != token.ASSIGN {
		return false
	}

	var bin *ast.BinaryExpr

	if len(stmt.Rhs) == 1 {
		bin, _ = stmt.Rhs[0].(*ast.BinaryExpr)
	}

	for _, lhs := range stmt.Lhs {
		if !isNonLocalTarget(locals, lhs) {
			continue
		}
		if stmt.Tok != token.ASSIGN || operandMatches(bin, lhs) {
			return true
		}
	}

	return false
}

// operandMatches reports whether lhs appears as an operand of the RHS
// +/- binary expression (same identifier, or same selector base and field).
func operandMatches(bin *ast.BinaryExpr, lhs ast.Expr) bool {
	if bin == nil || (bin.Op != token.ADD && bin.Op != token.SUB) {
		return false
	}

	return exprsEqual(lhs, bin.X) || exprsEqual(lhs, bin.Y)
}

// exprsEqual reports whether two expressions name the same state:
// identifiers by name, selectors by base and field name.
func exprsEqual(a, b ast.Expr) bool {
	ai, aIdent := a.(*ast.Ident)
	bi, bIdent := b.(*ast.Ident)
	if aIdent && bIdent {
		return ai.Name == bi.Name
	}

	as, aSel := a.(*ast.SelectorExpr)
	bs, bSel := b.(*ast.SelectorExpr)

	return aSel && bSel && as.Sel.Name == bs.Sel.Name && exprsEqual(as.X, bs.X)
}

// queryCollectionName extracts the collection argument of a Query call
// (string literal or identifier), falling back to "(unnamed)".
func queryCollectionName(call *ast.CallExpr) string {
	if len(call.Args) > 0 {
		if lit := analyzer.StringLit(call.Args[0]); lit != "" {
			return lit
		}
		if name := analyzer.ExprIdentName(call.Args[0]); name != "" {
			return name
		}
	}

	return "(unnamed)"
}

// c045Message renders the finding message: the collection, the per-kind
// counts, the replay consequence, and the absolute-value remedy.
func c045Message(name string, risk foldRisk) string {
	var kinds []string
	if risk.deltas > 0 {
		kinds = append(kinds, fmt.Sprintf("%d Delta counter return(s)", risk.deltas))
	}
	if risk.appends > 0 {
		kinds = append(kinds, fmt.Sprintf("%d Append log return(s)", risk.appends))
	}
	if risk.mutations > 0 {
		kinds = append(kinds, fmt.Sprintf("%d relative state update(s)", risk.mutations))
	}

	return fmt.Sprintf(
		"collection %q: %d non-idempotent fold arm(s) (%s): projections are re-applied on "+
			"replay, catch-up, and rebuild, so each relative update applies twice; return an "+
			"absolute value: one row per entity keyed by entity ID (read it back with "+
			"GroupedCount), or key log entries by event ID",
		name, risk.deltas+risk.appends+risk.mutations, strings.Join(kinds, ", "),
	)
}

// fileHasMetaengineLink reports whether the file imports (or lives inside)
// a go-cqrs-lite/metaengine package: the syntactic fallback for a bare
// Delta/Append result identifier whose type object cannot resolve.
func fileHasMetaengineLink(gf *analyzer.GoFile) bool {
	if gf.Pkg != nil && analyzer.PathContainsFragment(gf.Pkg.PkgPath, "go-cqrs-lite/metaengine") {
		return true
	}

	for _, imp := range gf.AST.Imports {
		if analyzer.PathContainsFragment(analyzer.StringLit(imp.Path), "go-cqrs-lite/metaengine") {
			return true
		}
	}

	return false
}
