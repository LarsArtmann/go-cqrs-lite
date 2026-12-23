package analyzer

import (
	"go/ast"
	"go/token"
)

// spreadOptionCheck reports whether call builds an option that applies a
// pushdown for the read being scanned: the reader and the system.Find paths
// supply their own verdicts.
type spreadOptionCheck func(gf *GoFile, call *ast.CallExpr) bool

// optionArgOrSpread reports whether the read's argument i applies a
// pushdown: an option call passed directly, or a locally built option slice
// spread in (opts...).
func optionArgOrSpread(gf *GoFile, call *ast.CallExpr, i int, applies spreadOptionCheck) bool {
	if direct, ok := call.Args[i].(*ast.CallExpr); ok && applies(gf, direct) {
		return true
	}

	return spreadPushdown(gf, call, i, applies)
}

// spreadPushdown reports whether the read's trailing argument is a spread
// (opts...) of a plain identifier whose option slice the enclosing function
// body builds itself: the slice literal's elements and every append chained
// onto the identifier count like direct arguments. A spread of anything
// else (a function parameter, a field, a package-level variable, a call
// result, a slice built in another function) stays unknown and applies
// nothing.
func spreadPushdown(gf *GoFile, call *ast.CallExpr, i int, applies spreadOptionCheck) bool {
	if i != len(call.Args)-1 || call.Ellipsis == token.NoPos {
		return false
	}

	ident, ok := call.Args[i].(*ast.Ident)
	if !ok {
		return false
	}

	body := enclosingBody(gf, ident.Pos())
	if body == nil {
		return false
	}

	return bodySpreadsPushdown(gf, body, ident.Name, applies)
}

// optionArgOrSpread reports whether the read's argument applies a pushdown:
// an option call passed directly, or a locally built option slice spread in
// (opts...).
func optionArgOrSpread(gf *GoFile, arg ast.Expr, applies spreadOptionCheck) bool {
	if call, ok := arg.(*ast.CallExpr); ok && applies(gf, call) {
		return true
	}

	return spreadPushdown(gf, arg, applies)
}

// optionArgOrSpread reports whether the read's argument i applies a
// pushdown: an option call passed directly, or a locally built option slice
// spread in (opts...).
func optionArgOrSpread(gf *GoFile, call *ast.CallExpr, i int, applies spreadOptionCheck) bool {
	if direct, ok := call.Args[i].(*ast.CallExpr); ok && applies(gf, direct) {
		return true
	}

	return spreadPushdown(gf, call, i, applies)
}

// enclosingBody returns the function body containing pos: the innermost of
// the file's function declarations and function literals whose extent
// covers it, so a read inside a closure resolves the closure's own locals.
// Nil for a read with no enclosing body (a package-level variable).
func enclosingBody(gf *GoFile, pos token.Pos) *ast.BlockStmt {
	if gf == nil || gf.AST == nil {
		return nil
	}

	var best *ast.BlockStmt

	ast.Inspect(gf.AST, func(n ast.Node) bool {
		var body *ast.BlockStmt
		switch node := n.(type) {
		case *ast.FuncDecl:
			body = node.Body
		case *ast.FuncLit:
			body = node.Body
		}

		if body == nil || !(body.Pos() <= pos && pos < body.End()) {
			return true
		}

		if best == nil || body.Pos() > best.Pos() {
			best = body
		}

		return true
	})

	return best
}

// bodySpreadsPushdown reports whether the body gives name an option slice
// that applies a pushdown: every short declaration, assignment or var
// declaration of the identifier in the body is inspected, literals and
// appends alike.
func bodySpreadsPushdown(gf *GoFile, body *ast.BlockStmt, name string, applies spreadOptionCheck) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			found = found || assignSpreadsPushdown(gf, node, name, applies)
		case *ast.GenDecl:
			found = found || varSpreadsPushdown(gf, node, name, applies)
		}

		return !found
	})

	return found
}

// assignSpreadsPushdown reports whether the assignment gives name an option
// slice (a composite literal) or appends options onto it (an append call).
func assignSpreadsPushdown(gf *GoFile, stmt *ast.AssignStmt, name string, applies spreadOptionCheck) bool {
	if !assignsIdent(stmt.Lhs, name) {
		return false
	}

	for _, rhs := range stmt.Rhs {
		if literal, ok := rhs.(*ast.CompositeLit); ok && literalAppliesPushdown(gf, literal, applies) {
			return true
		}

		if appended := appendCall(rhs); appended != nil &&
			optionCallsApplyPushdown(gf, appended.Args[1:], applies) {
			return true
		}
	}

	return false
}

// varSpreadsPushdown reports whether the var declaration gives name an
// option slice value: var opts = []metaengine.ScanOption{...}.
func varSpreadsPushdown(gf *GoFile, decl *ast.GenDecl, name string, applies spreadOptionCheck) bool {
	if decl.Tok != token.VAR {
		return false
	}

	for _, spec := range decl.Specs {
		valueSpec, ok := spec.(*ast.ValueSpec)
		if !ok || !namesInclude(valueSpec.Names, name) {
			continue
		}

		for _, value := range valueSpec.Values {
			if literal, ok := value.(*ast.CompositeLit); ok && literalAppliesPushdown(gf, literal, applies) {
				return true
			}
		}
	}

	return false
}

// literalAppliesPushdown reports whether the composite literal is an array
// or slice of options (element type irrelevant) with one that applies a
// pushdown.
func literalAppliesPushdown(gf *GoFile, literal *ast.CompositeLit, applies spreadOptionCheck) bool {
	if _, ok := literal.Type.(*ast.ArrayType); !ok {
		return false
	}

	return optionCallsApplyPushdown(gf, literal.Elts, applies)
}

// optionCallsApplyPushdown reports whether one of the expressions is an
// option call that applies a pushdown.
func optionCallsApplyPushdown(gf *GoFile, exprs []ast.Expr, applies spreadOptionCheck) bool {
	for _, expr := range exprs {
		if call, ok := expr.(*ast.CallExpr); ok && applies(gf, call) {
			return true
		}
	}

	return false
}

// assignsIdent reports whether one of the lhs expressions is the bare
// identifier name (the option slice variable, not a field or an index).
func assignsIdent(lhs []ast.Expr, name string) bool {
	for _, expr := range lhs {
		if ident, ok := expr.(*ast.Ident); ok && ident.Name == name {
			return true
		}
	}

	return false
}

// namesInclude reports whether one of the declared names is name.
func namesInclude(names []*ast.Ident, name string) bool {
	for _, declared := range names {
		if declared.Name == name {
			return true
		}
	}

	return false
}

// appendCall returns the call when expr is an append(...) call, else nil.
func appendCall(expr ast.Expr) *ast.CallExpr {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return nil
	}

	if ident, ok := call.Fun.(*ast.Ident); !ok || ident.Name != "append" {
		return nil
	}

	return call
}
