package analyzer

import (
	"go/ast"
	"go/token"
)

// spreadOptionCheck reports whether call builds an option that applies a
// pushdown for the read being scanned: the reader and the system.Find paths
// supply their own verdicts.
type spreadOptionCheck func(gf *GoFile, call *ast.CallExpr) bool

// maxSpreadResolutionDepth bounds how many spread resolutions a container
// chain may nest: an append's spread may resolve to a definition whose
// append spreads another identifier, and a chain that closes on itself (a
// = append(b...), b = append(a...)) stays unknown instead of recursing
// forever.
const maxSpreadResolutionDepth = 8

// optionArgOrSpread reports whether the read's argument i applies a
// pushdown: an option call passed directly, an append call carrying one, or
// a locally built option slice spread in (opts...).
func optionArgOrSpread(gf *GoFile, call *ast.CallExpr, i int, applies spreadOptionCheck) bool {
	return argumentAppliesPushdown(gf, call.Args[i],
		i == len(call.Args)-1 && call.Ellipsis != token.NoPos, applies, 0)
}

// argumentAppliesPushdown reports whether expr carries a pushdown option
// where a read takes it as an argument: an option call, an append call
// whose arguments carry one, or, as a trailing spread, a slice the
// enclosing function body builds itself. A spread of an identifier the body
// never defines (a parameter, a field, a package-level variable) stays
// unknown and applies nothing.
func argumentAppliesPushdown(gf *GoFile, expr ast.Expr, spread bool, applies spreadOptionCheck, depth int) bool {
	switch e := expr.(type) {
	case *ast.CallExpr:
		if appended := appendCall(e); appended != nil {
			return appendContainerAppliesPushdown(gf, appended, applies, depth)
		}

		return applies(gf, e)
	case *ast.Ident:
		return spread && spreadIdentAppliesPushdown(gf, e, applies, depth)
	}

	return false
}

// appendContainerAppliesPushdown reports whether the append call carries a
// pushdown option: an append call is a container of options, so every
// argument is examined like an argument of the read itself, the slice the
// call extends like any other argument. A spread inside the container
// resolves only an identifier the enclosing function body defines: the
// spread of a parameter, a field or a package-level variable stays unknown
// and applies nothing.
func appendContainerAppliesPushdown(gf *GoFile, appended *ast.CallExpr, applies spreadOptionCheck, depth int) bool {
	for i, arg := range appended.Args {
		if containerArgumentAppliesPushdown(gf, arg,
			i == len(appended.Args)-1 && appended.Ellipsis != token.NoPos, applies, depth) {
			return true
		}
	}

	return false
}

// containerArgumentAppliesPushdown reports whether expr carries a pushdown
// option where an append container takes it: like an argument of the read
// itself, plus the slice literal that seeds the append.
func containerArgumentAppliesPushdown(gf *GoFile, expr ast.Expr, spread bool, applies spreadOptionCheck, depth int) bool {
	if literal, ok := expr.(*ast.CompositeLit); ok {
		return literalAppliesPushdown(gf, literal, applies)
	}

	return argumentAppliesPushdown(gf, expr, spread, applies, depth)
}

// spreadIdentAppliesPushdown resolves a spread of an identifier the way a
// read's own spread resolves it: the option slice the enclosing function
// body builds for the name, one body lookup per resolution, literals and
// append chains alike. Nothing beyond the depth bound, which keeps a
// resolution chain that closes on itself finite.
func spreadIdentAppliesPushdown(gf *GoFile, ident *ast.Ident, applies spreadOptionCheck, depth int) bool {
	if depth >= maxSpreadResolutionDepth {
		return false
	}

	body := enclosingBody(gf, ident.Pos())
	if body == nil {
		return false
	}

	return bodySpreadsPushdown(gf, body, ident.Name, applies, depth+1)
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
func bodySpreadsPushdown(gf *GoFile, body *ast.BlockStmt, name string, applies spreadOptionCheck, depth int) bool {
	found := false

	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			found = found || assignSpreadsPushdown(gf, node, name, applies, depth)
		case *ast.GenDecl:
			found = found || varSpreadsPushdown(gf, node, name, applies, depth)
		}

		return !found
	})

	return found
}

// definitionValueAppliesPushdown reports whether the value a definition
// gives the spread identifier carries a pushdown option: a slice literal of
// options or an append container of them.
func definitionValueAppliesPushdown(gf *GoFile, value ast.Expr, applies spreadOptionCheck, depth int) bool {
	if literal, ok := value.(*ast.CompositeLit); ok {
		return literalAppliesPushdown(gf, literal, applies)
	}

	if appended := appendCall(value); appended != nil {
		return appendContainerAppliesPushdown(gf, appended, applies, depth)
	}

	return false
}

// assignSpreadsPushdown reports whether the assignment gives name an option
// slice (a composite literal) or appends options onto it (an append call,
// all of whose arguments are examined like the read's own).
func assignSpreadsPushdown(gf *GoFile, stmt *ast.AssignStmt, name string, applies spreadOptionCheck, depth int) bool {
	if !assignsIdent(stmt.Lhs, name) {
		return false
	}

	for _, rhs := range stmt.Rhs {
		if definitionValueAppliesPushdown(gf, rhs, applies, depth) {
			return true
		}
	}

	return false
}

// varSpreadsPushdown reports whether the var declaration gives name an
// option slice value: var opts = []metaengine.ScanOption{...} or an append
// container of options.
func varSpreadsPushdown(gf *GoFile, decl *ast.GenDecl, name string, applies spreadOptionCheck, depth int) bool {
	if decl.Tok != token.VAR {
		return false
	}

	for _, spec := range decl.Specs {
		valueSpec, ok := spec.(*ast.ValueSpec)
		if !ok || !namesInclude(valueSpec.Names, name) {
			continue
		}

		for _, value := range valueSpec.Values {
			if definitionValueAppliesPushdown(gf, value, applies, depth) {
				return true
			}
		}
	}

	return false
}

// spreadOptionIdents returns the identifiers an option argument spreads in:
// the argument itself when it is a trailing spread of an identifier (opts...),
// and every such spread inside an append container (append(seed, opts...)).
// A slice literal seeds options only and spreads nothing. The parametrized
// read scan asks which of them are parameters of the enclosing function.
func spreadOptionIdents(expr ast.Expr, spread bool) []*ast.Ident {
	switch e := expr.(type) {
	case *ast.Ident:
		if spread {
			return []*ast.Ident{e}
		}
	case *ast.CallExpr:
		if appended := appendCall(e); appended != nil {
			return containerSpreadIdents(appended)
		}
	}

	return nil
}

// containerSpreadIdents returns the identifiers an append container spreads
// in: every argument is examined like an argument of the read itself, so the
// slice the call extends counts like the others.
func containerSpreadIdents(appended *ast.CallExpr) []*ast.Ident {
	var idents []*ast.Ident

	for i, arg := range appended.Args {
		last := i == len(appended.Args)-1 && appended.Ellipsis != token.NoPos
		idents = append(idents, spreadOptionIdents(arg, last)...)
	}

	return idents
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
