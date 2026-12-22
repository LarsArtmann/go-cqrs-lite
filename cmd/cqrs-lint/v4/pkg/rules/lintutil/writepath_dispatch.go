package lintutil

import (
	"go/ast"
	"slices"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// Import-path fragments of the packages that own the surfaces the resolver
// recognises: the system read API, the metaengine query API, and the
// go-error-family refusal constructors.
const (
	metaenginePath  = "go-cqrs-lite/metaengine"
	systemPath      = "go-cqrs-lite/system"
	errorFamilyPath = "go-error-family"
)

// dispatchMethodNames are the method names that hand a command to the
// system; they are matched on any receiver.
var dispatchMethodNames = []string{ //nolint:gochecknoglobals // read-only vocabulary
	"Dispatch", "DispatchTyped", "ExecuteCommand",
}

// callCallee returns the name of the function a call invokes and its selector
// expression (nil for a plain identifier call). Generic instantiation
// (Find[T](...)) and parentheses around the callee are unwrapped.
func callCallee(call *ast.CallExpr) (name string, sel *ast.SelectorExpr, ok bool) {
	switch target := unwrapCallee(call.Fun).(type) {
	case *ast.Ident:
		return target.Name, nil, true
	case *ast.SelectorExpr:
		return target.Sel.Name, target, true
	}

	return "", nil, false
}

// unwrapCallee strips the parentheses and type-argument wrappers around a
// called expression.
func unwrapCallee(expr ast.Expr) ast.Expr {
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

// isDirectDispatchCall reports whether call hands a command straight to the
// system: a selector named Dispatch, DispatchTyped or ExecuteCommand on any
// receiver, or Execute off the metaengine qualifier.
func isDirectDispatchCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	_, sel, ok := callCallee(call)
	if !ok || sel == nil {
		return false
	}

	if slices.Contains(dispatchMethodNames, sel.Sel.Name) {
		return true
	}

	return sel.Sel.Name == "Execute" && analyzer.IsQualifierFor(gf, sel, metaenginePath)
}

// dispatchSite classifies call as a dispatch site of the analyzed function:
// a direct dispatch, or a call to a same-package wrapper (by name; the
// receiver is not resolved).
func (w *bodyWalk) dispatchSite(call *ast.CallExpr) (DispatchSite, bool) {
	name, _, ok := callCallee(call)
	if !ok {
		return DispatchSite{}, false
	}

	direct := isDirectDispatchCall(w.gf, call)
	if !direct && !w.wrappers[name] {
		return DispatchSite{}, false
	}

	return DispatchSite{Callee: name, Pos: call.Pos(), Direct: direct}, true
}
