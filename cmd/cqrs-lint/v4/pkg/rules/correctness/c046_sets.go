package correctness

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// c046Set is a resolved seen-keys set at a lookup site.
type c046Set struct {
	name    string         // the set's identifier (the field or the variable)
	expr    string         // the rendered expression, e.g. "s.seen"
	written c046WrittenSet // the identity the module's written-set index is keyed by
}

// c046WrittenSet identifies a set-shaped map object across the module: the
// name it is written or read under (a receiver field's name, or a
// package-level variable's name) together with its package path.
type c046WrittenSet struct {
	pkg  string
	name string
}

// c046GuardingLookups returns the seen-keys lookups of one request path that
// select between continuing and refusing, in source order. A set the module
// never writes is a lookup table, not a guard, and contributes nothing.
func c046GuardingLookups(gf *analyzer.GoFile, unit c046Unit, written map[c046WrittenSet]struct{}) []c046Lookup {
	if unit.body == nil {
		return nil
	}

	var lookups []c046Lookup

	c046WalkIndexExprs(unit.body, func(idx *ast.IndexExpr, ancestors []ast.Node) {
		if c046IsWriteTarget(idx, ancestors) {
			return
		}

		set, ok := c046ResolveSet(gf, unit, idx.X)
		if !ok || !c046IsWritten(written, set.written) || !c046LookupGuards(gf, unit, idx, ancestors) {
			return
		}

		lookups = append(lookups, c046Lookup{idx: idx, expr: set.expr})
	})

	return lookups
}

// c046WalkIndexExprs visits every index expression below root together with
// its ancestors, outermost first; the root itself is not included. The
// ancestor slice is only valid during the visit.
func c046WalkIndexExprs(root ast.Node, visit func(idx *ast.IndexExpr, ancestors []ast.Node)) {
	var ancestors []ast.Node

	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			ancestors = ancestors[:len(ancestors)-1]

			return false
		}

		if idx, ok := n.(*ast.IndexExpr); ok {
			visit(idx, ancestors)
		}

		ancestors = append(ancestors, n)

		return true
	})
}

// c046IsWriteTarget reports whether the index expression is assigned to
// (s.seen[key] = struct{}{}) instead of read.
func c046IsWriteTarget(idx *ast.IndexExpr, ancestors []ast.Node) bool {
	if len(ancestors) == 0 {
		return false
	}

	switch parent := ancestors[len(ancestors)-1].(type) {
	case *ast.AssignStmt:
		return slices.ContainsFunc(parent.Lhs, func(lhs ast.Expr) bool { return lhs == idx })
	case *ast.IncDecStmt:
		return true
	}

	return false
}

// c046ResolveSet reports whether x, the indexed expression of a lookup, is a
// seen-keys set of this module: a field of the request path's receiver or a
// package-level variable declared as map[string]struct{} or
// map[string]bool. A set named after a rate limiter ("limit") is not one.
func c046ResolveSet(gf *analyzer.GoFile, unit c046Unit, x ast.Expr) (c046Set, bool) {
	var set c046Set

	switch e := x.(type) {
	case *ast.SelectorExpr:
		if !c046RootIsReceiver(gf, unit, e) || !c046IsSeenSetIdent(gf, e.Sel) {
			return set, false
		}

		set = c046Set{name: e.Sel.Name, expr: analyzer.ExprString(e), written: c046SetKey(gf, e.Sel.Name)}
	case *ast.Ident:
		if !c046IsSeenSetVar(gf, e) {
			return set, false
		}

		set = c046Set{name: e.Name, expr: e.Name, written: c046SetKey(gf, e.Name)}
	default:
		return set, false
	}

	return set, !strings.Contains(strings.ToLower(set.name), "limit")
}

// c046RootIsReceiver reports whether the leftmost identifier of the selector
// chain sel is the request path's receiver variable (s.seen, s.deps.seen).
// The variables are compared as type objects; names only when the type
// checker did not place them.
func c046RootIsReceiver(gf *analyzer.GoFile, unit c046Unit, sel *ast.SelectorExpr) bool {
	root := c046RootIdent(sel)
	if root == nil || unit.recv == nil {
		return false
	}

	info := gf.Pkg.TypesInfo
	if use, def := info.Uses[root], info.Defs[unit.recv]; use != nil && def != nil {
		return use == def
	}

	return root.Name == unit.recv.Name
}

// c046RootIdent returns the leftmost identifier of a selector chain.
func c046RootIdent(expr ast.Expr) *ast.Ident {
	for {
		sel, ok := expr.(*ast.SelectorExpr)
		if !ok {
			break
		}

		expr = sel.X
	}

	ident, _ := expr.(*ast.Ident)

	return ident
}

// c046IsSeenSetIdent reports whether ident names a seen-keys field: its
// declared type must be map[string]struct{} or map[string]bool. A name the
// type checker cannot place is trusted only when it spells seen, dedup, or
// idempot.
func c046IsSeenSetIdent(gf *analyzer.GoFile, ident *ast.Ident) bool {
	obj := gf.Pkg.TypesInfo.ObjectOf(ident)
	if c046Unresolved(obj) {
		return c046NameLooksLikeSeenSet(ident.Name)
	}

	return c046IsSeenSetType(obj.Type())
}

// c046IsSeenSetVar is c046IsSeenSetIdent for a package-level variable: a
// local set dies with the call and never guards a replay across requests.
func c046IsSeenSetVar(gf *analyzer.GoFile, ident *ast.Ident) bool {
	obj := gf.Pkg.TypesInfo.ObjectOf(ident)
	if c046Unresolved(obj) {
		return c046NameLooksLikeSeenSet(ident.Name)
	}

	v, ok := obj.(*types.Var)

	return ok && v.Pkg() != nil && v.Parent() == v.Pkg().Scope() && c046IsSeenSetType(v.Type())
}

// c046Unresolved reports whether the type checker could not reach the
// declaration of obj (a syntax-only load, or a type error at the site).
func c046Unresolved(obj types.Object) bool {
	return obj == nil || obj.Type() == nil || obj.Type() == types.Typ[types.Invalid]
}

// c046IsSeenSetType reports whether t is a string-keyed set,
// map[string]struct{} or map[string]bool, through aliases and named types.
func c046IsSeenSetType(t types.Type) bool {
	m, ok := types.Unalias(t).Underlying().(*types.Map)
	if !ok || !types.Identical(types.Unalias(m.Key()).Underlying(), types.Typ[types.String]) {
		return false
	}

	switch v := types.Unalias(m.Elem()).Underlying().(type) {
	case *types.Struct:
		return v.NumFields() == 0
	case *types.Basic:
		return v.Kind() == types.Bool
	}

	return false
}

// c046NameLooksLikeSeenSet is the name-only fallback for a set whose
// declaration cannot be reached.
func c046NameLooksLikeSeenSet(name string) bool {
	lower := strings.ToLower(name)

	return strings.Contains(lower, "seen") || strings.Contains(lower, "dedup") ||
		strings.Contains(lower, "idempot")
}
