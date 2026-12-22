package architecture

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// e024JournalFoldFragments are callee-name fragments that mark a journal
// fold: the sanctioned way for a write path to decide.
var e024JournalFoldFragments = []string{"StateFromJournal", "FromJournal"} //nolint:gochecknoglobals // read-only vocabulary

// e024RefusalFragments are substrings (matched case-insensitively) of the
// names of functions that answer a request with a refusal.
var e024RefusalFragments = []string{"fail", "writeerror", "responderror", "respond"} //nolint:gochecknoglobals // read-only vocabulary

// e024ErrorFamilyRefusals are the go-error-family constructors that express
// a refusal to the requester.
var e024ErrorFamilyRefusals = []string{"NewConflict", "NewRejection"} //nolint:gochecknoglobals // read-only vocabulary

// e024MessageFormat is the finding message; its verbs name the function and
// the projection read.
const e024MessageFormat = "write path %q decides from projection %q before it dispatches: " +
	"a projection is eventually consistent, so the guard can pass on stale data or refuse on data that is already there"

// e024Suggestion names the four sanctioned ways to decide.
const e024Suggestion = "Decide from the journal instead: (1) fold the invariant in the decider " +
	"(a StateFromJournal load), (2) claim the unique key through the engine (DedupCheckAndRecord " +
	"or an insert with a unique key), (3) let the domain decide in the command handler, or " +
	"(4) only when the business accepts a race, document it as a convergence check with an inline ignore."

// E024: a write path decides from a projection before it dispatches.
// A command must decide from journal truth, the event stream of the entity
// it changes, never from a projection: the projection is eventually
// consistent, so a guard raised on it passes on stale data (the fact is not
// projected yet) or refuses on data that is already there (a uniqueness scan
// over rows that lag the journal). The rule reads lintutil's write-path
// picture of every non-test function: a read whose result selects between
// refusing and continuing, or a uniqueness scan over its rows, is a guard
// when a dispatch follows it in source order. Three shapes stay silent: a
// journal fold (a read named ...FromJournal), a guard with no dispatch after
// it (a GET handler checking existence before rendering), and plain error
// propagation or command fields copied from a read, which belong to other
// rules.
//
//nolint:ireturn // factory returns public interface
func NewE024Detector(ctx *analyzer.AnalysisContext) finding.Detector {
	return finding.NamedDetectorFunc(
		"E024-write-guard-reads-projection",
		func(_ context.Context) ([]finding.Finding, error) {
			var findings []finding.Finding

			for _, gf := range ctx.GoFiles {
				if gf.IsTest || gf.Pkg == nil || gf.AST == nil {
					continue
				}

				e024ReportFile(ctx, gf, &findings)
			}

			return findings, nil
		},
	)
}

// e024ReportFile appends the findings of the write paths of one file.
func e024ReportFile(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile, findings *[]finding.Finding) {
	for _, path := range lintutil.AnalyzeWritePaths(ctx, gf) {
		if len(path.Dispatches) == 0 {
			continue
		}

		for _, read := range path.Reads {
			e024ReportRead(ctx, gf, path, read, findings)
		}
	}
}

// e024ReportRead appends the finding for one read site when it guards a
// dispatch that follows it.
func e024ReportRead(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	path lintutil.WritePath,
	read lintutil.ReadSite,
	findings *[]finding.Finding,
) {
	scan := e024IsUniquenessScan(gf, path.Body, read)
	if !scan && !e024HasGuardUse(read) {
		return
	}

	if e024IsJournalFold(read.Callee) || !e024HasDispatchAfter(path, read.Pos) {
		return
	}

	confidence := finding.ConfidenceMedium
	if scan || path.IsHandler {
		confidence = finding.ConfidenceHigh
	}

	f, err := e024Finding(ctx, gf, path, read, confidence)
	lintutil.AppendBuild(findings, f, err)
}

// e024Finding builds the finding for one guarding read, anchored at the
// read site.
func e024Finding(
	ctx *analyzer.AnalysisContext,
	gf *analyzer.GoFile,
	path lintutil.WritePath,
	read lintutil.ReadSite,
	confidence finding.Confidence,
) (finding.Finding, error) {
	pos := ctx.Fset.Position(read.Pos)

	return findingTemplate.Builder(
		"E024",
		fmt.Sprintf(e024MessageFormat, path.Name, read.Callee),
		finding.SeverityWarning,
		finding.Pos(finding.FilePath(gf.Path), pos.Line, pos.Column),
	).
		WithCategory(finding.CategoryStructure).
		WithConfidence(confidence).
		WithSuggestion(e024Suggestion).
		WithSnippet(ctx.SourceLine(gf.Path, pos.Line)).
		Build()
}

// e024HasGuardUse reports whether the read's result selects between
// refusing and continuing.
func e024HasGuardUse(read lintutil.ReadSite) bool {
	return slices.ContainsFunc(read.Uses, func(use lintutil.ReadUse) bool {
		return use.Kind == lintutil.ReadUseGuard
	})
}

// e024HasDispatchAfter reports whether a dispatch site comes after pos.
func e024HasDispatchAfter(path lintutil.WritePath, pos token.Pos) bool {
	return slices.ContainsFunc(path.Dispatches, func(site lintutil.DispatchSite) bool {
		return site.Pos > pos
	})
}

// e024IsJournalFold reports whether the read's name marks a journal fold.
func e024IsJournalFold(callee string) bool {
	return slices.ContainsFunc(e024JournalFoldFragments, func(fragment string) bool {
		return strings.Contains(callee, fragment)
	})
}

// e024IsUniquenessScan reports whether the function ranges over the read's
// result and exits or refuses inside the loop once a field of a row matches.
func e024IsUniquenessScan(gf *analyzer.GoFile, body *ast.BlockStmt, read lintutil.ReadSite) bool {
	if body == nil {
		return false
	}

	results := e024ReadResults(body, read.Pos)
	if len(results) == 0 {
		return false
	}

	return slices.ContainsFunc(e024RangeStmts(body), func(loop *ast.RangeStmt) bool {
		return e024RangesOver(gf, loop.X, results) && e024LoopRefuses(gf, loop)
	})
}

// e024ReadResults returns the variables the call at pos assigns: the names
// on the left of the := or var that receives it.
func e024ReadResults(body *ast.BlockStmt, pos token.Pos) []*ast.Ident {
	var idents []*ast.Ident

	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			idents = append(idents, e024Assigned(node.Lhs, node.Rhs, pos)...)
		case *ast.ValueSpec:
			idents = append(idents, e024Assigned(e024Exprs(node.Names), node.Values, pos)...)
		}

		return true
	})

	return idents
}

// e024Assigned returns the left-hand identifiers that receive the call at
// pos: all of them when the statement has one right-hand side, else the one
// at the call's index.
func e024Assigned(lhs, rhs []ast.Expr, pos token.Pos) []*ast.Ident {
	index := slices.IndexFunc(rhs, func(expr ast.Expr) bool { return expr.Pos() == pos })
	if index < 0 || index >= len(lhs) {
		return nil
	}

	if len(rhs) > 1 {
		lhs = lhs[index : index+1]
	}

	var idents []*ast.Ident

	for _, expr := range lhs {
		if ident, ok := expr.(*ast.Ident); ok && ident.Name != "_" {
			idents = append(idents, ident)
		}
	}

	return idents
}

// e024Exprs wraps identifiers as expressions.
func e024Exprs(idents []*ast.Ident) []ast.Expr {
	exprs := make([]ast.Expr, 0, len(idents))

	for _, ident := range idents {
		exprs = append(exprs, ident)
	}

	return exprs
}

// e024RangeStmts returns the range statements of the body, closures
// excluded.
func e024RangeStmts(body *ast.BlockStmt) []*ast.RangeStmt {
	var loops []*ast.RangeStmt

	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.RangeStmt:
			loops = append(loops, node)
		}

		return true
	})

	return loops
}

// e024RangesOver reports whether the range expression is one of the result
// variables, or a field chain rooted at one.
func e024RangesOver(gf *analyzer.GoFile, expr ast.Expr, results []*ast.Ident) bool {
	root := e024RootIdent(expr)
	if root == nil {
		return false
	}

	return slices.ContainsFunc(results, func(result *ast.Ident) bool {
		return e024SameVariable(gf, result, root)
	})
}

// e024RootIdent returns the variable at the root of an expression.
func e024RootIdent(expr ast.Expr) *ast.Ident {
	switch e := expr.(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e024RootIdent(e.X)
	case *ast.ParenExpr:
		return e024RootIdent(e.X)
	}

	return nil
}

// e024SameVariable reports whether a and b denote the same variable: by the
// type checker's object when both resolve, else by name.
func e024SameVariable(gf *analyzer.GoFile, a, b *ast.Ident) bool {
	oa, ob := e024Variable(gf, a), e024Variable(gf, b)
	if oa != nil && ob != nil {
		return oa == ob
	}

	return a.Name == b.Name
}

// e024Variable returns the variable ident denotes, or nil when the type
// checker did not resolve it to one.
func e024Variable(gf *analyzer.GoFile, ident *ast.Ident) *types.Var {
	if gf == nil || gf.Pkg == nil || gf.Pkg.TypesInfo == nil {
		return nil
	}

	obj := gf.Pkg.TypesInfo.Defs[ident]
	if obj == nil {
		obj = gf.Pkg.TypesInfo.Uses[ident]
	}

	v, _ := obj.(*types.Var)

	return v
}

// e024LoopRefuses reports whether the loop body holds an if that reads a
// field of the row variable and then exits or refuses.
func e024LoopRefuses(gf *analyzer.GoFile, loop *ast.RangeStmt) bool {
	row := e024RowVariable(loop)
	if row == nil {
		return false
	}

	found := false

	ast.Inspect(loop.Body, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, isClosure := n.(*ast.FuncLit); isClosure {
			return false
		}

		ifStmt, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}

		found = e024ReadsFieldOf(ifStmt.Cond, row) && e024ExitsOrRefuses(gf, ifStmt.Body)

		return !found
	})

	return found
}

// e024RowVariable returns the variable bound to each row of the range: the
// value variable, or the key when the range binds one only.
func e024RowVariable(loop *ast.RangeStmt) *ast.Ident {
	if value := e024NamedIdent(loop.Value); value != nil {
		return value
	}

	return e024NamedIdent(loop.Key)
}

// e024NamedIdent returns expr as an identifier that names a variable (the
// blank identifier names none).
func e024NamedIdent(expr ast.Expr) *ast.Ident {
	ident, ok := expr.(*ast.Ident)
	if !ok || ident.Name == "_" {
		return nil
	}

	return ident
}

// e024ReadsFieldOf reports whether the condition reads a field of the row
// variable: c.Email == email, strings.EqualFold(c.Email, email), c.ID != id.
func e024ReadsFieldOf(cond ast.Expr, row *ast.Ident) bool {
	found := false

	ast.Inspect(cond, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		ident, isIdent := sel.X.(*ast.Ident)
		found = isIdent && ident.Name == row.Name

		return !found
	})

	return found
}

// e024ExitsOrRefuses reports whether the branch leaves the function or the
// loop (return, break) or answers with a refusal call. Closures inside the
// branch are not looked into.
func e024ExitsOrRefuses(gf *analyzer.GoFile, body *ast.BlockStmt) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		case *ast.BranchStmt:
			found = node.Tok == token.BREAK
		case *ast.CallExpr:
			found = e024IsRefusalCall(gf, node)
		}

		return !found
	})

	return found
}

// e024IsRefusalCall reports whether call answers the requester with a
// refusal: a function whose name contains fail, writeError, respondError or
// respond, http.Error, or a go-error-family NewConflict or NewRejection.
func e024IsRefusalCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	name, sel, ok := e024Callee(call)
	if !ok {
		return false
	}

	if e024HasRefusalFragment(name) {
		return true
	}

	if sel == nil {
		return false
	}

	qualifier, isIdent := sel.X.(*ast.Ident)
	if !isIdent {
		return false
	}

	switch {
	case slices.Contains(e024ErrorFamilyRefusals, name):
		return lintutil.QualifierTargetsModule(gf, qualifier, "go-error-family")
	case name == "Error":
		return lintutil.QualifierTargetsModule(gf, qualifier, "net/http")
	}

	return false
}

// e024HasRefusalFragment reports whether the callee name contains one of
// the refusal fragments, case-insensitively.
func e024HasRefusalFragment(name string) bool {
	lower := strings.ToLower(name)

	return slices.ContainsFunc(e024RefusalFragments, func(fragment string) bool {
		return strings.Contains(lower, fragment)
	})
}

// e024Callee returns the name of the function a call invokes and its
// selector expression (nil for a plain identifier call). Generic
// instantiation and parentheses around the callee are unwrapped.
func e024Callee(call *ast.CallExpr) (name string, sel *ast.SelectorExpr, ok bool) {
	switch target := e024Unwrap(call.Fun).(type) {
	case *ast.Ident:
		return target.Name, nil, true
	case *ast.SelectorExpr:
		return target.Sel.Name, target, true
	}

	return "", nil, false
}

// e024Unwrap strips the parentheses and type-argument wrappers around an
// expression.
func e024Unwrap(expr ast.Expr) ast.Expr {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		default:
			return expr
		}
	}
}
