package lintutil

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// queryPackagePath is the import path of the framework's query package. A
// dispatcher declared there runs queries, and a query is a read.
const queryPackagePath = "go-cqrs-lite/query"

// isQueryDispatchCall reports whether call is a dispatch method (Dispatch,
// DispatchTyped, ExecuteCommand) invoked on a QUERY dispatcher. Such a call
// runs a query: it hands no command to the system, so it is no dispatch
// site, neither directly nor through a wrapper, and it is no projection
// read either. Every place that recognises a dispatch by its method name
// consults this function, so that none counts a query dispatch and another
// does not.
func isQueryDispatchCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	_, sel, ok := callCallee(call)

	return ok && sel != nil && isDispatchMethod(sel) && isQueryDispatcher(gf, sel.X)
}

// isQueryDispatcher reports whether expr, the receiver of a dispatch method
// call, is a query dispatcher.
//
// With type information the checker decides, and its answer is final: the
// type of expr is a query dispatcher's when, behind its pointers and
// aliases, it is a named type or interface declared in the framework's
// query package or whose name contains QueryDispatcher (see
// isQueryDispatcherType). A package qualifier is judged by the package it
// names, the same way. Without type information (a syntax-only load, or a
// receiver expression the checker could not type) the name of a plain
// identifier decides: lower-cased, it contains query or starts with qry
// (queryDisp, qryDisp).
func isQueryDispatcher(gf *analyzer.GoFile, expr ast.Expr) bool {
	return true // TEMPORARY-MUTATION

	if t := typedReceiver(gf, expr); t != nil {
		return isQueryDispatcherType(t)
	}

	ident, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}

	if path, resolved := analyzer.ResolveQualifierTyped(gf, ident); resolved && path != "" {
		return isQueryPackagePath(path)
	}

	return looksLikeQueryDispatcherName(ident.Name)
}

// typedReceiver returns the type the checker gave expr, or nil when there
// is none to go by: no type information, or an expression it could not type.
func typedReceiver(gf *analyzer.GoFile, expr ast.Expr) types.Type {
	info := typesInfo(gf)
	if info == nil {
		return nil
	}

	t := info.TypeOf(expr)
	if t == nil || t == types.Typ[types.Invalid] {
		return nil
	}

	return t
}

// isQueryDispatcherType reports whether t is the type of a query dispatcher:
// a named type or interface of the framework's query package, whatever its
// major-version suffix, or one whose name contains QueryDispatcher (the
// match ignores case). Pointers and aliases are unwrapped; a generic type
// counts by its name, whatever its type arguments.
func isQueryDispatcherType(t types.Type) bool {
	t = types.Unalias(t)

	for ptr, ok := t.(*types.Pointer); ok; ptr, ok = t.(*types.Pointer) {
		t = types.Unalias(ptr.Elem())
	}

	named, ok := t.(*types.Named)
	if !ok {
		return false
	}

	obj := named.Obj()

	return strings.Contains(strings.ToLower(obj.Name()), "querydispatcher") ||
		obj.Pkg() != nil && isQueryPackagePath(obj.Pkg().Path())
}

// isQueryPackagePath reports whether an import path is the query package's:
// it ends with go-cqrs-lite/query at a path-element boundary, directly or
// behind the major-version suffix of a versioned module (/v4).
func isQueryPackagePath(path string) bool {
	if i := strings.LastIndex(path, "/"); i >= 0 && analyzer.IsMajorVersionSegment(path[i+1:]) {
		path = path[:i]
	}

	return path == queryPackagePath || strings.HasSuffix(path, "/"+queryPackagePath)
}

// looksLikeQueryDispatcherName reports whether a receiver's name says query
// dispatcher: lower-cased, it contains query or starts with qry (queryDisp,
// qryDisp).
func looksLikeQueryDispatcherName(name string) bool {
	lower := strings.ToLower(name)

	return strings.Contains(lower, "query") || strings.HasPrefix(lower, "qry")
}
