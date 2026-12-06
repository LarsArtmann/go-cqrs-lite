package analyzer

import (
	"go/ast"
	"maps"
	"slices"
	"strings"
)

// scanGenericHandlerCall detects generic type-instantiation calls whose type
// argument is a command or query struct — e.g.
//
//	requireCommandType[*MyCommand](cmd)
//	requireQueryType[*MyQuery](q)
//
// These calls appear inside handler method bodies and unambiguously identify
// which struct the handler processes. This suppresses E005/E007 even when
// registration uses a string-typed API (dispatcher.Register with
// command.Type constants whose value is an event-style string like
// "browser_history.extract_history") because the handler→struct link is
// recovered from the generic type argument, not from the const value.
//
// The match is intentionally general — any generic instantiation X[*T](...)
// or X[T](...) where T ends in "Command" or "Query" is treated as evidence
// that T is handled. This avoids hard-coding consumer-specific helper names
// (requireCommandType, mustCommand, castQuery, …) while keeping the false
// positive risk negligible: a Command/Query-suffixed type used as a generic
// argument is overwhelmingly a handler type assertion.
func scanGenericHandlerCall(ctx *AnalysisContext, call *ast.CallExpr) {
	var typeArgs []ast.Expr

	switch fn := call.Fun.(type) {
	case *ast.IndexExpr:
		typeArgs = []ast.Expr{fn.Index}
	case *ast.IndexListExpr:
		typeArgs = fn.Indices
	default:
		return
	}

	for _, ta := range typeArgs {
		name := typeNameFromGenericArg(ta)
		if name == "" {
			continue
		}

		if strings.HasSuffix(name, "Command") || strings.HasSuffix(name, "Query") {
			ctx.Registry.CommandTypesRegistered[name] = true
		}
	}
}

// typeNameFromGenericArg extracts the struct name from a generic type argument
// expression, stripping a leading pointer indirection and any package
// qualifier: *MyCommand → MyCommand, deal.LoseCmd → LoseCmd.
func typeNameFromGenericArg(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}

	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}

	// Package-qualified type argument: the composition root usually lives in a
	// different package than the domain (the ADR-0123 layout), so
	// system.RegisterCommand[deal.LoseCmd, deal.State] must resolve to
	// "LoseCmd" rather than "".
	if sel, ok := expr.(*ast.SelectorExpr); ok {
		return sel.Sel.Name
	}

	return ""
}

// scanSystemCommandRegistration records the command type of a
// system.RegisterCommand[Cmd, State](sys, name, handler) call. When Cmd is a
// type parameter of the enclosing generic helper, the helper is recorded as
// pending instead: its call sites name the concrete commands (issue #174).
func scanSystemCommandRegistration(ctx *AnalysisContext, gf *GoFile, call *ast.CallExpr) {
	name := commandTypeFromSystemRegisterCommand(call)
	if name == "" {
		return
	}

	recordHandlerTypeName(ctx, gf, call, name)
}

// recordHandlerTypeName marks name as registered unless it is a type
// parameter of an enclosing generic function, in which case that function is
// recorded as a generic registration helper for post-pass resolution.
func recordHandlerTypeName(ctx *AnalysisContext, gf *GoFile, call *ast.CallExpr, name string) {
	owner, index := enclosingTypeParamOwner(gf, call, name)
	if owner != "" {
		ctx.Registry.pendingGenericTypeParamRegs[owner] = index
		return
	}

	ctx.Registry.CommandTypesRegistered[name] = true
}

// enclosingTypeParamOwner reports the name and index of the generic function
// whose type parameter is named name and whose body contains call. Returns
// "" when name is not such a type parameter.
func enclosingTypeParamOwner(gf *GoFile, call *ast.CallExpr, name string) (string, int) {
	if gf == nil || gf.AST == nil || name == "" {
		return "", -1
	}

	for _, decl := range gf.AST.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name == nil || fn.Type == nil || fn.Type.TypeParams == nil {
			continue
		}

		if fn.Pos() > call.Pos() || fn.End() < call.End() {
			continue
		}

		if index := typeParamIndex(fn.Type.TypeParams, name); index >= 0 {
			return fn.Name.Name, index
		}
	}

	return "", -1
}

// typeParamIndex returns the position of name in a function's type parameter
// list, counting every name of a grouped field (C, D any) so the index
// matches the position in a call's type argument list. -1 when absent.
func typeParamIndex(params *ast.FieldList, name string) int {
	index := 0

	for _, field := range params.List {
		for _, id := range field.Names {
			if id.Name == name {
				return index
			}

			index++
		}
	}

	return -1
}

// genericCalleeTypeArgs returns the callee name and the type argument list of
// a generic call expression (helper[T](...), pkg.helper[T, U](...)). ok is
// false for non-generic calls and for calls through anything but a plain
// identifier or package selector.
func genericCalleeTypeArgs(call *ast.CallExpr) (string, []ast.Expr, bool) {
	var target ast.Expr

	var typeArgs []ast.Expr

	switch fn := call.Fun.(type) {
	case *ast.IndexExpr:
		target, typeArgs = fn.X, []ast.Expr{fn.Index}
	case *ast.IndexListExpr:
		target, typeArgs = fn.X, fn.Indices
	default:
		return "", nil, false
	}

	switch target.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return calleeName(target), typeArgs, true
	}

	return "", nil, false
}

func calleeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	}

	return ""
}

// ResolveGenericTypeParamRegistrations marks every concrete command type that
// a generic registration helper receives at its call sites as registered. A
// call site that itself passes a type parameter of another generic function
// chains to that function's call sites. Must run after all files are scanned.
func ResolveGenericTypeParamRegistrations(ctx *AnalysisContext) {
	reg := ctx.Registry
	seen := map[string]bool{}
	queue := slices.Sorted(maps.Keys(reg.pendingGenericTypeParamRegs))

	for len(queue) > 0 {
		helper := queue[0]
		queue = queue[1:]
		if seen[helper] {
			continue
		}

		seen[helper] = true
		queue = append(queue, resolveHelperCallSites(ctx, reg, helper, seen)...)
	}
}

func resolveHelperCallSites(
	ctx *AnalysisContext,
	reg *CQRSRegistry,
	helper string,
	seen map[string]bool,
) []string {
	var chained []string

	for _, site := range helperCallSites(ctx, helper, reg.pendingGenericTypeParamRegs[helper]) {
		name := typeNameFromGenericArg(site.arg)
		if name == "" {
			continue
		}

		owner, index := enclosingTypeParamOwner(site.gf, site.call, name)
		if owner == "" {
			reg.CommandTypesRegistered[name] = true

			continue
		}

		if !seen[owner] {
			reg.pendingGenericTypeParamRegs[owner] = index
			chained = append(chained, owner)
		}
	}

	return chained
}

type helperCallSite struct {
	gf   *GoFile
	call *ast.CallExpr
	arg  ast.Expr
}

func helperCallSites(ctx *AnalysisContext, helper string, index int) []helperCallSite {
	var sites []helperCallSite

	for _, gf := range ctx.GoFiles {
		if gf.IsTest || gf.AST == nil {
			continue
		}

		for _, call := range genericCallsIn(gf) {
			callee, typeArgs, ok := genericCalleeTypeArgs(call)
			if ok && callee == helper && index < len(typeArgs) {
				sites = append(sites, helperCallSite{gf: gf, call: call, arg: typeArgs[index]})
			}
		}
	}

	return sites
}

func genericCallsIn(gf *GoFile) []*ast.CallExpr {
	var calls []*ast.CallExpr

	for _, decl := range gf.AST.Decls {
		ast.Inspect(decl, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				calls = append(calls, call)
			}

			return true
		})
	}

	return calls
}
