package analyzer

import (
	"go/ast"
	"go/types"
)

// scanSchemaEventCall records event types the domain declares through the
// go-cqrs-lite system module's schema-registration helper:
//
//	system.SchemaEvent[Payload](set, eventLegalPartyOpened, currentVersion)
//
// Such a call is a DECLARATION, not an emission: the domain states the event
// type exists (wire name, schema version, payload type), so the type counts
// as provided for E018 exactly like a catalog.Event entry. It is recorded in
// Registry.SchemaEventTypes and deliberately NOT in EventTypesEmitted: the
// emission-parity rules (E006, C038, E004) must not read it as an emission.
// A call whose type argument cannot be resolved records nothing.
func scanSchemaEventCall(ctx *AnalysisContext, gf *GoFile, call *ast.CallExpr) {
	sel, ok := SelectorFromExpr(call.Fun)
	if !ok || sel.Sel.Name != "SchemaEvent" {
		return
	}

	if !IsQualifierFor(gf, sel, "go-cqrs-lite/system") {
		return
	}

	// Signature: SchemaEvent[T any](s *SchemaSet, eventType event.Type,
	// currentVersion event.SchemaVersion, ops ...schema.Op): the event type
	// is the SECOND argument; argument 0 is the set the call appends to.
	if len(call.Args) < 2 {
		return
	}

	if eventTypeStr := schemaEventTypeArg(ctx, gf, call.Args[1]); eventTypeStr != "" {
		if ctx.Registry.SchemaEventTypes == nil {
			ctx.Registry.SchemaEventTypes = make(map[string]bool)
		}

		ctx.Registry.SchemaEventTypes[eventTypeStr] = true
	}
}

// schemaEventTypeArg resolves a schema helper's event-type argument in
// precedence order: a string literal first, then a constant identifier (bare
// or package-qualified) known to TypeConstValues, then the type checker's own
// string value of the referenced constant through go/types; every tier
// applies directly or through a string(...) / event.Type(...) conversion.
// Returns "" when the argument carries no resolvable type string.
func schemaEventTypeArg(ctx *AnalysisContext, gf *GoFile, expr ast.Expr) string {
	expr = unwrapStringConv(unparenExpr(expr))

	if val := StringLit(expr); val != "" {
		return val
	}

	if name := ExprIdentName(expr); name != "" {
		if val := ctx.Registry.TypeConstValues[name]; val != "" {
			return val
		}
	}

	return typedEventConstString(gf, unparenExpr(expr))
}

// typedEventConstString resolves expr through go/types: the string value of a
// type-checked constant the expression denotes (a bare identifier or a
// package-qualified selector, possibly behind a string-typed conversion like
// string(x) or event.Type(x)), or "" when it denotes no constant; a variable,
// a function call or nil stays unknown. Works regardless of declaration
// order and across package boundaries, so a constant of a dependency package
// resolves without being in TypeConstValues.
func typedEventConstString(gf *GoFile, expr ast.Expr) string {
	if obj := typedConstObject(gf, expr); obj != nil {
		return typedConstString(obj)
	}

	arg, ok := stringConversionArg(gf, expr)
	if !ok {
		return ""
	}

	return typedEventConstString(gf, unparenExpr(arg))
}

// typedConstObject returns the type-checked object an identifier or
// package-qualified selector denotes, or nil when the file carries no type
// information (syntax-only loads keep the pre-typed behavior). Field and
// method selections return nil: they denote no package-level constant.
func typedConstObject(gf *GoFile, expr ast.Expr) types.Object {
	if gf == nil || gf.Pkg == nil || gf.Pkg.TypesInfo == nil {
		return nil
	}

	switch e := expr.(type) {
	case *ast.Ident:
		return gf.Pkg.TypesInfo.Uses[e]
	case *ast.SelectorExpr:
		return gf.Pkg.TypesInfo.Uses[e.Sel]
	}

	return nil
}

// stringConversionArg returns the argument of a one-argument conversion whose
// callee denotes a string type name (string(x), event.Type(x)); ok is false
// for anything else, notably a genuine function call, whose callee denotes a
// non-type object.
func stringConversionArg(gf *GoFile, expr ast.Expr) (ast.Expr, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || gf == nil || gf.Pkg == nil || gf.Pkg.TypesInfo == nil {
		return nil, false
	}

	fun := unparenExpr(call.Fun)

	switch f := fun.(type) {
	case *ast.Ident:
		return convArgIfStringType(gf.Pkg.TypesInfo.ObjectOf(f), call.Args[0])
	case *ast.SelectorExpr:
		return convArgIfStringType(gf.Pkg.TypesInfo.ObjectOf(f.Sel), call.Args[0])
	}

	return nil, false
}

// convArgIfStringType returns arg when obj is a type name whose underlying
// type is string, the shape of a conversion's callee.
func convArgIfStringType(obj types.Object, arg ast.Expr) (ast.Expr, bool) {
	tn, ok := obj.(*types.TypeName)
	if !ok {
		return nil, false
	}

	basic, ok := tn.Type().Underlying().(*types.Basic)
	if !ok || basic.Kind() != types.String {
		return nil, false
	}

	return arg, true
}
