package analyzer

import (
	"go/ast"
)

// scanSchemaEventCall records event types the domain declares through the
// go-cqrs-lite system module's schema-registration helper:
//
//	system.SchemaEvent[Payload](set, eventLegalPartyOpened, currentVersion)
//
// Such a call is a DECLARATION, not an emission: the domain states the event
// type exists (wire name, schema version, payload type), so the type counts
// as provided for E018 exactly like a catalog.Event entry. It is recorded in
// Registry.SchemaEventTypes and deliberately NOT in EventTypesEmitted — the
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
	// currentVersion event.SchemaVersion, ops ...schema.Op) — the event type
	// is the SECOND argument; argument 0 is the set the call appends to.
	if len(call.Args) < 2 {
		return
	}

	if eventTypeStr := schemaEventTypeArg(ctx, call.Args[1]); eventTypeStr != "" {
		if ctx.Registry.SchemaEventTypes == nil {
			ctx.Registry.SchemaEventTypes = make(map[string]bool)
		}

		ctx.Registry.SchemaEventTypes[eventTypeStr] = true
	}
}

// schemaEventTypeArg resolves a schema helper's event-type argument: a string
// literal, or a constant identifier (bare or package-qualified) looked up in
// TypeConstValues — directly or through a string(...) conversion. Returns ""
// when the argument carries no resolvable type string.
func schemaEventTypeArg(ctx *AnalysisContext, expr ast.Expr) string {
	expr = unwrapStringConv(unparenExpr(expr))

	if val := StringLit(expr); val != "" {
		return val
	}

	if name := ExprIdentName(expr); name != "" {
		return ctx.Registry.TypeConstValues[name]
	}

	return ""
}
