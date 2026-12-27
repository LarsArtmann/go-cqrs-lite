package boilerplate

import (
	"go/ast"
	"go/token"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// seamSkipper decides, for one run, whether a command constructor reaches
// the declared dispatch seam (rules.dispatch-seam): in the function that
// builds it, through a same-package wrapper that reaches the seam, or by
// living in a sealed package (every dispatch site of which reaches the
// seam). Without a declared seam it answers no for everything, so the rule
// behaves exactly as before.
type seamSkipper struct {
	seam     analyzer.DispatchSeam
	wrappers *wrapperAnalyzer
	sealed   *sealedPackages
}

// newSeamSkipper returns the skipper of a run.
func newSeamSkipper(ctx *analyzer.AnalysisContext) *seamSkipper {
	seam, ok := ctx.RulesConfig.DeclaredSeam()
	if !ok {
		return &seamSkipper{}
	}

	wrappers := newWrapperAnalyzer(ctx, seam)

	return &seamSkipper{seam: seam, wrappers: wrappers, sealed: newSealedPackages(ctx, seam, wrappers)}
}

// reachesSeam reports whether the command built by ctor reaches the
// declared seam: by living in a sealed package (see sealedPackages), or
// inside the function that builds it, where the constructor's value,
// directly or through ONE local variable, is an argument of a call that
// resolves to the seam (or the value of a field of a composite literal
// passed to it), or of a call of a same-package wrapper that reaches the
// seam (see wrapperAnalyzer). A constructor outside any function in an
// unsealed package reaches nothing.
func (s *seamSkipper) reachesSeam(gf *analyzer.GoFile, ctor *ast.CallExpr) bool {
	if s.wrappers == nil {
		return false
	}

	if s.sealed.sealed(gf) {
		return true
	}

	body := enclosingFunctionBody(gf.AST, ctor.Pos())
	if body == nil {
		return false
	}

	reach := &seamReach{gf: gf, skipper: s, ctor: ctor, carrier: commandCarrier(body, ctor)}
	ast.Inspect(body, reach.visit)

	return reach.reached
}

// seamReach walks one function body looking for a call that carries the
// command built in that body to the seam or to a wrapper of it.
type seamReach struct {
	gf      *analyzer.GoFile
	skipper *seamSkipper
	ctor    *ast.CallExpr
	carrier *ast.Ident
	reached bool
}

// visit is the ast.Inspect callback; it stops at the first call that
// carries the command to the seam or to a wrapper reaching it.
func (r *seamReach) visit(n ast.Node) bool {
	if r.reached {
		return false
	}

	call, ok := n.(*ast.CallExpr)
	if ok && r.callCarriesCommand(call) && r.calleeReachesSeam(call) {
		r.reached = true

		return false
	}

	return true
}

// calleeReachesSeam reports whether call resolves to the seam or to a
// same-package wrapper whose body reaches the seam.
func (r *seamReach) calleeReachesSeam(call *ast.CallExpr) bool {
	if analyzer.CallTargetsSeam(r.gf, call, r.skipper.seam) {
		return true
	}

	return r.skipper.wrappers.callReachesSeam(r.gf, call)
}

// callCarriesCommand reports whether an argument of call is the built
// command itself, the variable bound to it, or a composite literal with
// either as a field value.
func (r *seamReach) callCarriesCommand(call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		arg = seamUnwrap(arg)
		if r.isCommand(arg) {
			return true
		}

		if lit, ok := arg.(*ast.CompositeLit); ok && r.literalCarriesCommand(lit) {
			return true
		}
	}

	return false
}

// literalCarriesCommand reports whether a field value of lit is the built
// command or the variable bound to it.
func (r *seamReach) literalCarriesCommand(lit *ast.CompositeLit) bool {
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			elt = kv.Value
		}

		if r.isCommand(seamUnwrap(elt)) {
			return true
		}
	}

	return false
}

// isCommand reports whether expr is the constructor call or the local
// variable its value was bound to.
func (r *seamReach) isCommand(expr ast.Expr) bool {
	if expr == ast.Expr(r.ctor) {
		return true
	}

	id, ok := expr.(*ast.Ident)

	return ok && r.carrier != nil && r.sameVariable(id)
}

// sameVariable reports whether id names the carrier variable: by the
// checker's objects where it recorded them, else by name.
func (r *seamReach) sameVariable(id *ast.Ident) bool {
	if r.gf.Pkg != nil && r.gf.Pkg.TypesInfo != nil {
		def, hasDef := r.gf.Pkg.TypesInfo.Defs[r.carrier]
		use, hasUse := r.gf.Pkg.TypesInfo.Uses[id]
		if hasDef && hasUse {
			return def == use
		}
	}

	return id.Name == r.carrier.Name
}

// seamUnwrap strips the parentheses and the address-of around an
// expression, so &Cmd{...} and (cmd) read like Cmd{...} and cmd.
func seamUnwrap(expr ast.Expr) ast.Expr {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.UnaryExpr:
			if e.Op != token.AND {
				return expr
			}

			expr = e.X
		default:
			return expr
		}
	}
}

// enclosingFunctionBody returns the body of the innermost function of file
// whose range contains pos, or nil when no function does.
func enclosingFunctionBody(file *ast.File, pos token.Pos) *ast.BlockStmt {
	var body *ast.BlockStmt

	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil || n.Pos() > pos || n.End() < pos {
			return false
		}

		switch fn := n.(type) {
		case *ast.FuncDecl:
			body = fn.Body
		case *ast.FuncLit:
			body = fn.Body
		}

		return true
	})

	return body
}

// commandCarrier returns the local variable the constructor's value is
// bound to inside body: the name on the left of the assignment or var
// declaration whose right side names the constructor at the same index. A
// blank name binds nothing.
func commandCarrier(body *ast.BlockStmt, ctor *ast.CallExpr) *ast.Ident {
	var carrier *ast.Ident

	ast.Inspect(body, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			if id := boundIdent(stmt.Lhs, stmt.Rhs, ctor); id != nil {
				carrier = id
			}
		case *ast.DeclStmt:
			if id := declarationCarrier(stmt.Decl, ctor); id != nil {
				carrier = id
			}
		}

		return carrier == nil
	})

	return carrier
}

// declarationCarrier returns the name a var declaration binds the
// constructor's value to.
func declarationCarrier(decl ast.Decl, ctor *ast.CallExpr) *ast.Ident {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR {
		return nil
	}

	for _, spec := range gen.Specs {
		if vs, ok := spec.(*ast.ValueSpec); ok {
			if id := boundIdent(specToExprs(vs.Names), vs.Values, ctor); id != nil {
				return id
			}
		}
	}

	return nil
}

// boundIdent returns the non-blank identifier at the constructor's index
// on the left side of an assignment.
func boundIdent(lhs, rhs []ast.Expr, ctor *ast.CallExpr) *ast.Ident {
	index := expressionIndex(rhs, ctor)
	if index < 0 || index >= len(lhs) {
		return nil
	}

	id, ok := lhs[index].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}

	return id
}

// specToExprs reads a ValueSpec's names as expressions.
func specToExprs(names []*ast.Ident) []ast.Expr {
	exprs := make([]ast.Expr, len(names))
	for i, name := range names {
		exprs[i] = name
	}

	return exprs
}

// expressionIndex returns the index of target in exprs, or -1.
func expressionIndex(exprs []ast.Expr, target ast.Expr) int {
	for i, expr := range exprs {
		if expr == target {
			return i
		}
	}

	return -1
}
