package lintutil

import (
	"go/ast"
	"slices"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// systemReadNames are the package-level read functions of the system package.
var systemReadNames = []string{"Get", "Find", "GetCount"} //nolint:gochecknoglobals // read-only vocabulary

// metaengineReadNames are the package-level query functions of the
// metaengine package; they execute a registered query, so they read.
var metaengineReadNames = []string{ //nolint:gochecknoglobals // read-only vocabulary
	"ExecuteTyped", "Execute", "ExecuteRaw",
}

// isDirectReadCall reports whether call is a projection read API called
// package-qualified: system.Get, system.Find, system.GetCount, or
// metaengine.ExecuteTyped, metaengine.Execute, metaengine.ExecuteRaw.
func isDirectReadCall(gf *analyzer.GoFile, call *ast.CallExpr) bool {
	_, sel, ok := callCallee(call)
	if !ok || sel == nil {
		return false
	}

	switch {
	case slices.Contains(systemReadNames, sel.Sel.Name):
		return analyzer.IsQualifierFor(gf, sel, systemPath)
	case slices.Contains(metaengineReadNames, sel.Sel.Name):
		return analyzer.IsQualifierFor(gf, sel, metaenginePath)
	}

	return false
}

// isDirectSystemFind reports whether sel is the package-qualified system.Find.
func isDirectSystemFind(gf *analyzer.GoFile, sel *ast.SelectorExpr) bool {
	return sel.Sel.Name == "Find" && analyzer.IsQualifierFor(gf, sel, systemPath)
}

// findArgsOf reads the options of a system.Find call off its arguments,
// recognising the option calls by name. A spread argument (opts...) leaves
// every option unset: none of them is certain.
func findArgsOf(call *ast.CallExpr) FindArgs {
	var args FindArgs

	for _, arg := range call.Args {
		name, _, called := callCalleeOf(arg)
		if !called {
			continue
		}

		switch name {
		case "OrderBy":
			args.OrderBy = true
		case "Limit":
			args.Limit = true
		case "Unlimited":
			args.Unlimited = true
		case "Exact":
			args.Exact = true
		case "Where":
			args.Where = true
		}
	}

	return args
}

// callCalleeOf returns the callee name when expr is a call, so that the
// argument loop can skip plain values and spreads.
func callCalleeOf(expr ast.Expr) (string, *ast.SelectorExpr, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return "", nil, false
	}

	return callCallee(call)
}
