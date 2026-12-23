package correctness

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// c046DurableNames are the call-name fragments of a durable replay guard.
// A function that reaches one of them claims the key in the store, so its
// map is only a cache in front of it.
var c046DurableNames = []string{ //nolint:gochecknoglobals // read-only vocabulary
	"DedupCheckAndRecord", "CheckAndRecord", "Record", "Seen", "Idempotent", "Idempotency", "Dedup",
}

// c046LookupGuards reports whether the lookup's result selects between
// continuing and refusing: it feeds the condition of an if or switch whose
// branch refuses, or it is bound to variables that such a decision tests.
func c046LookupGuards(
	gf *analyzer.GoFile,
	unit c046Unit,
	idx *ast.IndexExpr,
	ancestors []ast.Node,
) bool {
	if decision, ok := c046DecisionAround(idx, ancestors); ok {
		return c046DecisionRefuses(gf, decision)
	}

	bound, after := c046BoundIdents(idx, ancestors)
	if len(bound) == 0 {
		return false
	}

	return c046BoundVarGuards(gf, unit, bound, after)
}

// c046DecisionAround returns the if or switch whose init statement,
// condition, tag, or case expressions hold the lookup directly. The search
// stops at a closure boundary: a condition outside it does not read the lookup.
func c046DecisionAround(idx *ast.IndexExpr, ancestors []ast.Node) (ast.Stmt, bool) {
	for i := len(ancestors) - 1; i >= 0; i-- {
		switch anc := ancestors[i].(type) {
		case *ast.FuncLit:
			return nil, false
		case *ast.IfStmt:
			if c046Contains(anc.Init, idx) || c046Contains(anc.Cond, idx) {
				return anc, true
			}
		case *ast.SwitchStmt:
			if c046InSwitchCondition(anc, idx) {
				return anc, true
			}
		}
	}

	return nil, false
}

// c046InSwitchCondition reports whether the lookup sits in the switch's
// init statement, tag, or case expressions.
func c046InSwitchCondition(sw *ast.SwitchStmt, idx *ast.IndexExpr) bool {
	if c046Contains(sw.Init, idx) || c046Contains(sw.Tag, idx) {
		return true
	}

	for _, clause := range c046CaseClauses(sw) {
		if slices.ContainsFunc(clause.List, func(expr ast.Expr) bool { return c046Contains(expr, idx) }) {
			return true
		}
	}

	return false
}

// c046CaseClauses returns the case clauses of a switch body.
func c046CaseClauses(sw *ast.SwitchStmt) []*ast.CaseClause {
	var clauses []*ast.CaseClause

	if sw.Body == nil {
		return clauses
	}

	for _, st := range sw.Body.List {
		clause, ok := st.(*ast.CaseClause)
		if ok {
			clauses = append(clauses, clause)
		}
	}

	return clauses
}

// c046Contains reports whether node holds the lookup.
func c046Contains(node ast.Node, idx *ast.IndexExpr) bool {
	return node != nil && node.Pos() <= idx.Pos() && idx.End() <= node.End()
}

// c046DecisionRefuses reports whether a branch of the if or switch refuses:
// it returns, or stores or plays a refusal.
func c046DecisionRefuses(gf *analyzer.GoFile, decision ast.Stmt) bool {
	switch s := decision.(type) {
	case *ast.IfStmt:
		return c046RefusesIn(gf, s.Body) || (s.Else != nil && c046RefusesIn(gf, s.Else))
	case *ast.SwitchStmt:
		return c046RefusesAny(gf, s.Body.List)
	}

	return false
}

// c046RefusesAny reports whether any statement of the list refuses.
func c046RefusesAny(gf *analyzer.GoFile, list []ast.Stmt) bool {
	return slices.ContainsFunc(list, func(st ast.Stmt) bool { return c046RefusesIn(gf, st) })
}

// c046BoundIdents returns the identifiers a statement around the lookup binds
// its result to (the ok of "_, ok := seen[key]", the boolean of
// "dup := seen[key]"), with the end of that statement. Nothing is bound
// when the lookup is consumed in place (a return, an argument): it then
// guards nothing.
func c046BoundIdents(idx *ast.IndexExpr, ancestors []ast.Node) ([]*ast.Ident, token.Pos) {
	for i := len(ancestors) - 1; i >= 0; i-- {
		switch anc := ancestors[i].(type) {
		case *ast.FuncLit:
			return nil, token.NoPos
		case *ast.AssignStmt:
			return c046AssignedIdents(anc.Lhs, anc.Rhs, idx), anc.End()
		case *ast.ValueSpec:
			return c046AssignedIdents(c046NameExprs(anc.Names), anc.Values, idx), anc.End()
		}
	}

	return nil, token.NoPos
}

// c046AssignedIdents returns the left-hand identifiers that receive the
// right-hand side holding the lookup: all of them for a single-value
// statement ("v, ok := seen[key]"), else the one at its index. Blanks are
// dropped.
func c046AssignedIdents(lhs, rhs []ast.Expr, idx *ast.IndexExpr) []*ast.Ident {
	index := slices.IndexFunc(rhs, func(expr ast.Expr) bool { return c046Contains(expr, idx) })
	if index < 0 || index >= len(lhs) {
		return nil
	}

	if len(rhs) > 1 {
		lhs = lhs[index : index+1]
	}

	var idents []*ast.Ident

	for _, expr := range lhs {
		ident, ok := expr.(*ast.Ident)
		if ok && ident.Name != "_" {
			idents = append(idents, ident)
		}
	}

	return idents
}

// c046NameExprs renders value-spec names as expressions.
func c046NameExprs(names []*ast.Ident) []ast.Expr {
	exprs := make([]ast.Expr, len(names))

	for i, name := range names {
		exprs[i] = name
	}

	return exprs
}

// c046BoundVarGuards reports whether an if or switch after the binding
// statement tests one of the bound variables in its condition and refuses.
func c046BoundVarGuards(
	gf *analyzer.GoFile,
	unit c046Unit,
	bound []*ast.Ident,
	after token.Pos,
) bool {
	guards := false

	ast.Inspect(unit.body, func(n ast.Node) bool {
		if guards {
			return false
		}

		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt, *ast.SwitchStmt:
			decision := n.(ast.Stmt)
			guards = decision.Pos() >= after && c046TestsAny(gf, decision, bound) &&
				c046DecisionRefuses(gf, decision)
		}

		return !guards
	})

	return guards
}

// c046TestsAny reports whether the if or switch tests one of the bound
// variables: in its init statement, condition, tag, or case expressions.
func c046TestsAny(gf *analyzer.GoFile, decision ast.Stmt, bound []*ast.Ident) bool {
	switch s := decision.(type) {
	case *ast.IfStmt:
		return c046ReferencesAny(gf, s.Init, bound) || c046ReferencesAny(gf, s.Cond, bound)
	case *ast.SwitchStmt:
		return c046SwitchTestsAny(gf, s, bound)
	}

	return false
}

// c046SwitchTestsAny is c046TestsAny for a switch.
func c046SwitchTestsAny(gf *analyzer.GoFile, sw *ast.SwitchStmt, bound []*ast.Ident) bool {
	if c046ReferencesAny(gf, sw.Init, bound) || c046ReferencesAny(gf, sw.Tag, bound) {
		return true
	}

	for _, clause := range c046CaseClauses(sw) {
		for _, expr := range clause.List {
			if c046ReferencesAny(gf, expr, bound) {
				return true
			}
		}
	}

	return false
}

// c046ReferencesAny reports whether node names one of the bound variables.
func c046ReferencesAny(gf *analyzer.GoFile, node ast.Node, bound []*ast.Ident) bool {
	if node == nil {
		return false
	}

	found := false

	ast.Inspect(node, func(n ast.Node) bool {
		if found {
			return false
		}

		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}

		ident, ok := n.(*ast.Ident)
		if ok {
			found = slices.ContainsFunc(bound, func(b *ast.Ident) bool { return c046SameVar(gf, b, ident) })
		}

		return !found
	})

	return found
}

// c046SameVar reports whether two identifiers denote the same variable: by
// type object when the checker placed both, else by name.
func c046SameVar(gf *analyzer.GoFile, a, b *ast.Ident) bool {
	info := gf.Pkg.TypesInfo
	if objA, objB := info.ObjectOf(a), info.ObjectOf(b); objA != nil && objB != nil {
		return objA == objB
	}

	return a.Name == b.Name
}

// c046Callee is a call site's callee: its name and whether it is a member.
type c046Callee struct {
	name   string
	member bool
}

// key returns the callee's name in the package function index: a method is
// keyed with a leading dot, apart from same-named plain functions.
func (c c046Callee) key() string {
	if c.member {
		return "." + c.name
	}

	return c.name
}

// c046HasDurableGuard reports whether the request path reaches a durable
// claim: a call named after one of c046DurableNames, in its own body or in
// a same-package function it calls directly by name.
func c046HasDurableGuard(index map[string][]*ast.FuncDecl, unit c046Unit) bool {
	durable, callees := c046UnitCallees(unit.body)
	if durable {
		return true
	}

	return slices.ContainsFunc(callees, func(callee c046Callee) bool {
		return slices.ContainsFunc(index[callee.key()], func(fn *ast.FuncDecl) bool {
			reached, _ := c046UnitCallees(fn.Body)

			return reached
		})
	})
}

// c046UnitCallees returns the callees of one function body, closures
// included, and whether one of them is itself a durable guard.
func c046UnitCallees(body *ast.BlockStmt) (bool, []c046Callee) {
	var callees []c046Callee

	durable := false

	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		name, ok := c046CalleeName(call)
		if !ok {
			return true
		}

		if c046IsDurableName(name) {
			durable = true

			return false
		}

		_, member := analyzer.SelectorFromExpr(call.Fun)
		callees = append(callees, c046Callee{name: name, member: member})

		return true
	})

	return durable, callees
}

// c046CalleeName returns the called function's name: the member of a
// selector (s.sys.DedupCheckAndRecord), or a bare identifier.
func c046CalleeName(call *ast.CallExpr) (string, bool) {
	if sel, ok := analyzer.SelectorFromExpr(call.Fun); ok {
		return sel.Sel.Name, true
	}

	ident, ok := call.Fun.(*ast.Ident)
	if !ok {
		return "", false
	}

	return ident.Name, true
}

// c046IsDurableName reports whether a callee name is or contains one of the
// durable-guard names.
func c046IsDurableName(name string) bool {
	return slices.ContainsFunc(c046DurableNames, func(fragment string) bool {
		return strings.Contains(name, fragment)
	})
}

// c046PackageFuncs indexes the function declarations with a body of gf's
// package, once per file: a plain function by name, a method by ".name".
func c046PackageFuncs(ctx *analyzer.AnalysisContext, gf *analyzer.GoFile) map[string][]*ast.FuncDecl {
	index := map[string][]*ast.FuncDecl{}

	for _, file := range ctx.GoFiles {
		if file.IsTest || file.AST == nil || !c046SamePackage(gf, file) {
			continue
		}

		index = c046IndexFile(index, file)
	}

	return index
}

// c046IndexFile adds the function declarations of one file to the index.
func c046IndexFile(index map[string][]*ast.FuncDecl, file *analyzer.GoFile) map[string][]*ast.FuncDecl {
	for _, decl := range file.AST.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		key := fn.Name.Name
		if fn.Recv != nil {
			key = "." + key
		}

		index[key] = append(index[key], fn)
	}

	return index
}

// c046SamePackage reports whether both files belong to one package.
func c046SamePackage(a, b *analyzer.GoFile) bool {
	if a.Pkg == b.Pkg {
		return true
	}

	return a.Pkg != nil && b.Pkg != nil && a.Pkg.PkgPath != "" && a.Pkg.PkgPath == b.Pkg.PkgPath
}
