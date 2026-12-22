package performance

import (
	"go/ast"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// p016SortedAfterTruncation reports whether the Find call's first result
// variable is passed to an in-Go sort helper (sort.Slice, sort.SliceStable,
// slices.SortFunc, slices.SortStableFunc or slices.SortedFunc) later in the
// same function: the sort then only orders the arbitrary truncated subset.
func p016SortedAfterTruncation(gf *analyzer.GoFile, fn ast.Node, call *ast.CallExpr) bool {
	result := p016ResultIdent(fn, call)
	if result == "" {
		return false
	}

	return p016SortOverResult(gf, fn, call, result)
}

// p016SortOverResult scans the enclosing function for a sort helper that
// consumes the result variable after the capped Find call. Nested closures
// are skipped: a sort there is a different function.
func p016SortOverResult(
	gf *analyzer.GoFile,
	fn ast.Node,
	call *ast.CallExpr,
	result string,
) bool {
	sorted := false
	root := true

	ast.Inspect(fn, func(n ast.Node) bool {
		if root {
			root = false

			return true
		}

		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}

		if p016SortsResult(gf, n, call, result) {
			sorted = true
		}

		return true
	})

	return sorted
}

// p016SortsResult reports whether the node is a sort helper call that sorts
// the result variable after the capped Find call (strictly later in source).
func p016SortsResult(gf *analyzer.GoFile, n ast.Node, call *ast.CallExpr, result string) bool {
	sortCall, ok := n.(*ast.CallExpr)
	if !ok || sortCall.Pos() <= call.Pos() || !p016IsSortCall(gf, sortCall) {
		return false
	}

	arg, ok := p016FirstArgIdent(sortCall)

	return ok && arg == result
}

// p016IsSortCall reports whether the call is one of the in-Go sort helpers
// P016 recognizes: sort.Slice, sort.SliceStable, slices.SortFunc,
// slices.SortStableFunc or slices.SortedFunc.
func p016IsSortCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	sel, ok := analyzer.SelectorFromExpr(call.Fun)
	if !ok {
		return false
	}

	switch sel.Sel.Name {
	case "Slice", "SliceStable":
		return analyzer.IsQualifierFor(gf, sel, "sort")
	case "SortFunc", "SortStableFunc", "SortedFunc":
		return analyzer.IsQualifierFor(gf, sel, "slices")
	default:
		return false
	}
}

// p016FirstArgIdent names the call's first argument when it is a plain
// identifier, the sorted slice variable.
func p016FirstArgIdent(call *ast.CallExpr) (string, bool) {
	if len(call.Args) == 0 {
		return "", false
	}

	ident, ok := call.Args[0].(*ast.Ident)
	if !ok {
		return "", false
	}

	return ident.Name, true
}

// p016ResultIdent names the variable the Find call's first result is
// assigned to (tasks, err := system.Find[...] gives "tasks"), or "" when
// the call does not sit in a plain assignment of a named variable.
func p016ResultIdent(fn ast.Node, call *ast.CallExpr) string {
	assign := p016EnclosingAssign(fn, call)
	if assign == nil || len(assign.Lhs) == 0 {
		return ""
	}

	ident, ok := assign.Lhs[0].(*ast.Ident)
	if !ok || ident.Name == "_" {
		return ""
	}

	return ident.Name
}

// p016EnclosingAssign finds the assignment statement that directly contains
// the call, scanning the enclosing function for innermost position
// containment (the last match in pre-order is the deepest ancestor).
func p016EnclosingAssign(fn ast.Node, call *ast.CallExpr) *ast.AssignStmt {
	body := p016FuncBody(fn)
	if body == nil {
		return nil
	}

	var inner *ast.AssignStmt

	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if ok && assign.Pos() <= call.Pos() && call.End() <= assign.End() {
			inner = assign
		}

		return true
	})

	return inner
}

// p016FuncBody returns the body block of a function node (declaration or
// literal), or nil for anything else.
func p016FuncBody(fn ast.Node) *ast.BlockStmt {
	switch node := fn.(type) {
	case *ast.FuncDecl:
		return node.Body
	case *ast.FuncLit:
		return node.Body
	default:
		return nil
	}
}
