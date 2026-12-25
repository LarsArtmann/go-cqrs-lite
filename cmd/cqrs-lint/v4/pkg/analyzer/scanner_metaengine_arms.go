package analyzer

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

// metaengineFoldArm is one fold arm's FIRST argument, classified at scan
// time. The type-checked object of a constant reference is captured there
// too, while the file's type info is at hand, for ResolveMetaengineFoldArms.
type metaengineFoldArm struct {
	literal   string       // string literal value
	sample    string       // struct sample: the composite literal's type name
	constName string       // constant reference: the bare identifier or Sel name
	obj       types.Object // the reference's type-checked object; nil without type info
}

// scanMetaengineFoldArms counts the declaration's fold arms and classifies
// each arm's FIRST argument: the event type for OnTyped/OnRecordTyped, the
// struct sample for On/OnRecord. An arm is any argument that calls one of
// the metaengine fold constructors; another package's On/OnRecord of the
// same name is not one. The arms await ResolveMetaengineFoldArms, which
// lists the event types in QueryDeclInfo.EventTypes and the struct samples'
// type names apart from them, in QueryDeclInfo.SampleTypes.
func scanMetaengineFoldArms(gf *GoFile, call *ast.CallExpr, info *QueryDeclInfo) {
	for _, arg := range call.Args {
		arm, ok := arg.(*ast.CallExpr)
		if !ok || !isMetaengineFoldArm(gf, arm) {
			continue
		}

		info.FoldArms++
		info.foldArms = append(info.foldArms, newMetaengineFoldArm(gf, arm))
	}
}

// isMetaengineFoldArm reports whether call invokes one of metaengine's fold
// constructors: On, OnTyped, OnRecord or OnRecordTyped, generic
// instantiation unwrapped and the package qualifier resolved.
func isMetaengineFoldArm(gf *GoFile, call *ast.CallExpr) bool {
	sel, ok := SelectorFromExpr(call.Fun)
	if !ok || !metaengineFoldArmName(sel.Sel.Name) {
		return false
	}

	return IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine")
}

// metaengineFoldArmName reports whether name is a metaengine fold constructor.
func metaengineFoldArmName(name string) bool {
	switch name {
	case "On", "OnTyped", "OnRecord", "OnRecordTyped":
		return true
	}

	return false
}

// newMetaengineFoldArm classifies the arm's first argument. Value-preserving
// conversions (string(c), event.Type(c)) are unwrapped first; any other
// shape (a call, a field access, an index) classifies as nothing.
func newMetaengineFoldArm(gf *GoFile, call *ast.CallExpr) metaengineFoldArm {
	if len(call.Args) == 0 {
		return metaengineFoldArm{}
	}

	switch e := unwrapIdConversions(gf, call.Args[0]).(type) {
	case *ast.BasicLit:
		return metaengineFoldArm{literal: StringLit(e)}
	case *ast.CompositeLit:
		return metaengineFoldArm{sample: sampleTypeName(e.Type)}
	case *ast.UnaryExpr: // &TaskCreated{}
		if lit, ok := e.X.(*ast.CompositeLit); ok && e.Op == token.AND {
			return metaengineFoldArm{sample: sampleTypeName(lit.Type)}
		}
	case *ast.Ident:
		return newMetaengineFoldArmRef(gf, e.Name, e)
	case *ast.SelectorExpr:
		return newMetaengineFoldArmRef(gf, e.Sel.Name, e.Sel)
	}

	return metaengineFoldArm{}
}

// newMetaengineFoldArmRef records a constant reference together with its
// type-checked object, which tells the post-pass a variable from a constant.
func newMetaengineFoldArmRef(gf *GoFile, name string, ident *ast.Ident) metaengineFoldArm {
	arm := metaengineFoldArm{constName: name}
	if gf.Pkg != nil && gf.Pkg.TypesInfo != nil {
		arm.obj = gf.Pkg.TypesInfo.Uses[ident]
	}

	return arm
}

// sampleTypeName returns the type name of a struct-sample composite literal
// (TaskCreated{}, events.TaskCreated{}, EventWithID[P]{}), or "" when the
// literal's type names none ([]Task{}, map[string]any{}).
func sampleTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.StarExpr:
		return sampleTypeName(t.X)
	case *ast.IndexExpr:
		return sampleTypeName(t.X)
	case *ast.IndexListExpr:
		return sampleTypeName(t.X)
	}

	return ""
}

// ResolveMetaengineFoldArms resolves every metaengine.Query declaration's
// fold arms into QueryDeclInfo.EventTypes (event-type strings) and
// QueryDeclInfo.SampleTypes (the struct samples' Go type names) and
// publishes each declaration that has at least one arm as a
// Registry.MetaengineProjections entry, whose EventTypes therefore carry
// event-type strings only. Must run AFTER all files are scanned and after
// ResolveEmittedEventTypeConsts expanded the alias chains: an arm's constant
// usually lives in another file or package, scanned after the declaration.
// Idempotent.
func ResolveMetaengineFoldArms(reg *CQRSRegistry) {
	for i := range reg.MetaengineQueries {
		query := &reg.MetaengineQueries[i]
		if query.foldArms == nil {
			continue
		}

		query.EventTypes, query.SampleTypes = resolveFoldArms(reg, query.foldArms)
		query.foldArms = nil
		reg.MetaengineProjections = append(reg.MetaengineProjections, metaengineProjectionOf(query))
	}
}

// resolveFoldArms walks the arms in source order and returns the event types
// that resolve and, apart from them, the struct samples' type names. A
// sample names a Go type, not an event-type string, and the mapping between
// the two is not visible to the scanner: it must never be read as the event
// type the arm handles.
func resolveFoldArms(reg *CQRSRegistry, arms []metaengineFoldArm) (eventTypes, sampleTypes []string) {
	for _, arm := range arms {
		if arm.sample != "" {
			sampleTypes = append(sampleTypes, arm.sample)
			continue
		}

		if name, ok := arm.eventType(reg); ok {
			eventTypes = append(eventTypes, name)
		}
	}

	return eventTypes, sampleTypes
}

// metaengineProjectionOf renders an armed declaration as the projection it
// is, with its own copy of the event types. An unnamed result type names its
// entry after the assigned identifier (see QueryDeclInfo.projectionName).
func metaengineProjectionOf(query *QueryDeclInfo) ProjectionInfo {
	return ProjectionInfo{
		Name:       query.projectionName(),
		Package:    query.pkgPath,
		File:       query.File,
		Pos:        query.pos,
		EventTypes: slices.Clone(query.EventTypes),
	}
}

// eventType resolves the arm's event type: the literal's value or the
// constant's value (see resolveConstRef). A struct sample is not an event
// type: resolveFoldArms lists it in SampleTypes instead, so only a sample
// whose literal names no type ([]Task{}) gets here and resolves to nothing.
// A constant reference that resolves to nothing falls back to its own name
// so the arm stays visible. A reference the type checker knows to be a
// variable resolves to nothing; without type info a variable is
// indistinguishable from an unscanned constant and is recorded by name.
func (arm metaengineFoldArm) eventType(reg *CQRSRegistry) (string, bool) {
	switch {
	case arm.literal != "":
		return arm.literal, true
	case arm.constName == "":
		return "", false
	case isTypedVariable(arm.obj):
		return "", false
	}

	if value := resolveConstRef(reg, arm.constName, arm.obj); value != "" {
		return value, true
	}

	return arm.constName, true
}

// resolveConstRef returns the string value a constant reference resolves to
// through TypeConstValues first, exactly like an emission of the same
// constant, then through its type-checked value: "" when neither knows it.
// The caller decides what an unresolved reference means; a type-checked
// variable is never a constant (isTypedVariable).
func resolveConstRef(reg *CQRSRegistry, name string, obj types.Object) string {
	if value, ok := reg.TypeConstValues[name]; ok && value != "" {
		return value
	}

	return typedConstString(obj)
}

// isTypedVariable reports whether obj is a type-checked variable: a
// parameter, a local, a package-level var or a struct field.
func isTypedVariable(obj types.Object) bool {
	_, ok := obj.(*types.Var)

	return ok
}

// typedConstString returns the string value of a type-checked string
// constant, or "" when obj is not one.
func typedConstString(obj types.Object) string {
	con, ok := obj.(*types.Const)
	if !ok || con.Val().Kind() != constant.String {
		return ""
	}

	return constant.StringVal(con.Val())
}
