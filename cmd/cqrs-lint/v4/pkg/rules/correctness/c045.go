package correctness

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// C045: non-idempotent fold in a metaengine.Query declaration.
// Event-sourced projections are re-applied (replay, catch-up, rebuild), so a
// fold must be idempotent: applying the same event twice must yield the same
// state. Two shapes break that and are invisible to the other rules:
//
//  1. (confidence high) the fold handler returns the RELATIVE types
//     metaengine.Delta (a counter increment) or metaengine.Append (a log
//     append); under replay the counter counts twice and the log gets a
//     duplicate entry.
//  2. (confidence medium) the fold handler increments or decrements a field
//     of its input state (or a captured non-local value) instead of
//     assigning an absolute value: s.Count++, s.Count--, s.Count += 1,
//     s.Count = s.Count + 1.
//
// One finding per metaengine.Query declaration, anchored at the first
// offending fold arm. Local accumulators declared inside the handler
// (total := 0; total++) are replay-safe and never flagged.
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

func (r foldRisk) total() int {
	return r.deltas + r.appends + r.mutations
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
// which the plain selector-based call walk cannot see, hence this dedicated
// shape check (same pattern as the Query-decl registry scanner).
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

	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	if !ok {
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

// armHandler extracts the last argument of a fold arm: the handler func
// literal (all four arm constructors pass the handler last).
func armHandler(arm *ast.CallExpr) *ast.FuncLit {
	if len(arm.Args) == 0 {
		return nil
	}

	lit, ok := arm.Args[len(arm.Args)-1].(*ast.FuncLit)
	if !ok {
		return nil
	}

	return lit
}

// c045Finding inspects every fold arm of one Query declaration and builds a
// single finding anchored at the first offending arm, when any.
func c045Finding(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	call *ast.CallExpr,
) (finding.Finding, bool) {
	risk, firstArm := scanFoldArms(gf, call)
	if risk.total() == 0 {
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
		c045Message(collectionName(call), risk),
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

// applyArmRisk classifies one fold arm into the per-kind counters and
// reports whether the arm offended at all.
func applyArmRisk(gf *analyzer.GoFile, arm *ast.CallExpr, risk *foldRisk) bool {
	handler := armHandler(arm)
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
// or "" when the handler returns absolute state. Both the qualified form
// (metaengine.Delta) and a bare Delta identifier in a file linked to the
// metaengine package resolve.
func relativeResultKind(gf *analyzer.GoFile, handler *ast.FuncLit) string {
	results := handler.Type.Results
	if results == nil {
		return ""
	}

	for _, field := range results.List {
		if name, ok := relativeTypeName(gf, field.Type); ok {
			return name
		}
	}

	return ""
}

// relativeTypeName reports whether a result-type expression denotes the
// metaengine Delta/Append types: a selector qualified by the metaengine
// package, or a bare identifier whose type object lives in metaengine
// (falling back to a file-level metaengine link when types are silent).
func relativeTypeName(gf *analyzer.GoFile, expr ast.Expr) (string, bool) {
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
// non-local state: an IncDecStmt or a relative assignment (+=, -=, or
// x = x + n) whose target escapes the handler's local scope.
func hasNonLocalMutation(gf *analyzer.GoFile, handler *ast.FuncLit) bool {
	locals := collectLocalIdents(gf, handler)

	found := false

	ast.Inspect(handler.Body, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.IncDecStmt:
			found = found || isNonLocalTarget(locals, stmt.X)
		case *ast.AssignStmt:
			found = found || nonLocalAssignTarget(locals, stmt)
		}

		return true
	})

	return found
}

// collectLocalIdents gathers the names of every variable declared inside
// the handler body (:=, var, range vars, nested literals): the accumulators
// whose updates are replay-safe and must never flag. Handler parameters are
// declared in the literal's Type, not its Body, so they stay out.
func collectLocalIdents(gf *analyzer.GoFile, handler *ast.FuncLit) map[string]bool {
	locals := make(map[string]bool)

	ast.Inspect(handler.Body, func(n ast.Node) {
		ident, ok := n.(*ast.Ident)
		if !ok {
			return
		}

		if gf.Pkg.TypesInfo.Defs[ident] != nil {
			locals[ident.Name] = true
		}
	})

	return locals
}

// isNonLocalTarget reports whether a mutation target escapes the handler's
// local scope: a selector rooted outside the handler (s.Count, a field of
// the input state) or a bare identifier not declared inside the handler
// (a captured non-local). Non-selector, non-identifier shapes (index
// expressions, pointers) are conservatively ignored.
func isNonLocalTarget(locals map[string]bool, expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		return !rootedInLocal(locals, e)
	case *ast.Ident:
		return !locals[e.Name]
	default:
		return false
	}
}

// rootedInLocal reports whether a selector chain bottoms out at an
// identifier declared inside the handler (a local accumulator).
func rootedInLocal(locals map[string]bool, expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return locals[e.Name]
	case *ast.SelectorExpr:
		return rootedInLocal(locals, e.X)
	default:
		return false
	}
}

// nonLocalAssignTarget reports whether an assignment mutates non-local state
// relative-style: +=, -=, or x = x ± n on a target outside the handler.
func nonLocalAssignTarget(locals map[string]bool, stmt *ast.AssignStmt) bool {
	switch stmt.Tok {
	case token.ADD_ASSIGN, token.SUB_ASSIGN:
		for _, lhs := range stmt.Lhs {
			if isNonLocalTarget(locals, lhs) {
				return true
			}
		}

		return false
	case token.ASSIGN:
		return selfReferentialAssign(locals, stmt)
	default:
		return false
	}
}

// selfReferentialAssign reports an x = x ± n assignment: the target and one
// operand of the RHS binary expression name the same non-local state.
func selfReferentialAssign(locals map[string]bool, stmt *ast.AssignStmt) bool {
	if len(stmt.Rhs) != 1 {
		return false
	}

	bin, ok := stmt.Rhs[0].(*ast.BinaryExpr)
	if !ok || (bin.Op != token.ADD && bin.Op != token.SUB) {
		return false
	}

	for _, lhs := range stmt.Lhs {
		if isNonLocalTarget(locals, lhs) && (exprsEqual(lhs, bin.X) || exprsEqual(lhs, bin.Y)) {
			return true
		}
	}

	return false
}

// exprsEqual reports whether two expressions name the same state:
// identifiers by name, selectors by (base, field) pair.
func exprsEqual(a, b ast.Expr) bool {
	if ai, ok := a.(*ast.Ident); ok {
		bi, ok := b.(*ast.Ident)
		return ok && ai.Name == bi.Name
	}

	if as, ok := a.(*ast.SelectorExpr); ok {
		bs, ok := b.(*ast.SelectorExpr)
		return ok && as.Sel.Name == bs.Sel.Name && exprsEqual(as.X, bs.X)
	}

	return false
}

// collectionName resolves the Query declaration's collection literal (the
// first argument), falling back to an identifier name, then "(unnamed)".
func collectionName(call *ast.CallExpr) string {
	if len(call.Args) == 0 {
		return "(unnamed)"
	}

	if lit := analyzer.StringLit(call.Args[0]); lit != "" {
		return lit
	}

	if name := analyzer.ExprIdentName(call.Args[0]); name != "" {
		return name
	}

	return "(unnamed)"
}

// c045Message renders the finding message: the collection, the per-kind
// counts, the replay consequence, and the absolute-value remedy.
func c045Message(name string, risk foldRisk) string {
	var kinds []string

	if risk.deltas > 0 {
		kinds = append(kinds, plural(risk.deltas, "Delta counter return"))
	}

	if risk.appends > 0 {
		kinds = append(kinds, plural(risk.appends, "Append log return"))
	}

	if risk.mutations > 0 {
		kinds = append(kinds, plural(risk.mutations, "relative state update"))
	}

	return fmt.Sprintf(
		"collection %q: %d non-idempotent fold arm(s) (%s) under replay: projections are "+
			"re-applied on replay, catch-up, and rebuild, so each relative update applies twice; "+
			"return an absolute value: one row per entity keyed by entity ID (read it back with "+
			"GroupedCount), or key log entries by event ID",
		name, risk.total(), strings.Join(kinds, ", "),
	)
}

// plural renders a count with a pluralized noun when the count exceeds one.
func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, noun)
	}

	return fmt.Sprintf("%d %ss", n, noun)
}

// fileHasMetaengineLink reports whether the file plausibly references the
// metaengine package: it either lives inside a go-cqrs-lite/metaengine
// package or imports one. Syntactic fallback for a bare Delta/Append result
// identifier when the type object cannot resolve the origin package.
func fileHasMetaengineLink(gf *analyzer.GoFile) bool {
	if gf.Pkg != nil && analyzer.PathContainsFragment(gf.Pkg.PkgPath, "go-cqrs-lite/metaengine") {
		return true
	}

	for _, imp := range gf.AST.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err == nil && analyzer.PathContainsFragment(path, "go-cqrs-lite/metaengine") {
			return true
		}
	}

	return false
}
