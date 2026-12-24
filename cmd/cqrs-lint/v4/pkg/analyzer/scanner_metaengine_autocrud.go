package analyzer

import (
	"go/ast"
	"go/token"
)

// scanMetaengineAutoCRUD records calls to metaengine's sample-taking
// auto-projection constructors, AutoCRUDByConvention[V](keyField, samples...)
// and AutoCRUDByNamedEvents[V](keyField, samples...), as one projection
// entry. The samples declare exactly which event types the auto-generated
// projection handles (metaengine derives each fold's event type from its
// sample's Go type name), yet nothing else recorded them, so E006/C038
// reported auto-handled events as emitted but unhandled (the
// metaengine-quickstart example). Each call is published like an explicit
// Query declaration's arms (ResolveMetaengineFoldArms): a
// Registry.MetaengineProjections entry named "AutoCRUD:<view>" with empty
// EventTypes, plus the Registry.MetaengineQueries QueryDeclInfo whose
// SampleTypes the rules read. Only a composite-literal argument is a sample
// (TaskCreated{}, &TaskCreated{}): a string argument, a variable or a
// conversion names no Go type and is not recorded. Only call sites whose
// package qualifier resolves to the metaengine module count, exactly like
// the fold arms do.
func scanMetaengineAutoCRUD(ctx *AnalysisContext, gf *GoFile, call *ast.CallExpr) {
	view, samples, ok := classifyMetaengineAutoCRUD(gf, call)
	if !ok {
		return
	}

	pos := ctx.Fset.Position(call.Pos())
	query := QueryDeclInfo{
		ResultType:  view,
		SampleTypes: samples,
		File:        gf.Path,
		Line:        pos.Line,
		pkgPath:     filePackagePath(gf),
		pos:         pos,
	}

	ctx.Registry.MetaengineQueries = append(ctx.Registry.MetaengineQueries, query)
	ctx.Registry.MetaengineProjections = append(ctx.Registry.MetaengineProjections, ProjectionInfo{
		Name:    "AutoCRUD:" + view,
		Package: query.pkgPath,
		File:    query.File,
		Pos:     pos,
	})
}

// classifyMetaengineAutoCRUD reports whether call invokes one of metaengine's
// sample-taking auto-projection constructors and returns the view type's name
// and the samples' type names in source order. The view type is the explicit
// type argument: both constructors infer R from nothing else in the call.
func classifyMetaengineAutoCRUD(gf *GoFile, call *ast.CallExpr) (string, []string, bool) {
	idx, ok := call.Fun.(*ast.IndexExpr)
	if !ok {
		return "", nil, false
	}

	sel, ok := SelectorFromExpr(idx.X)
	if !ok || !metaengineAutoCRUDConstructor(sel.Sel.Name) {
		return "", nil, false
	}

	if !IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine") {
		return "", nil, false
	}

	view := typeNameFromGenericArg(idx.Index)
	if view == "" {
		return "", nil, false
	}

	return view, metaengineAutoCRUDSamples(gf, sel.Sel.Name, call.Args), true
}

// metaengineAutoCRUDConstructor reports whether name is one of metaengine's
// sample-taking auto-projection constructors. The other Auto constructors
// name their events without samples (AutoCRUD's and AutoCRUDTyped's type
// parameters, AutoCRUDTyped's string arguments) and are not recorded here.
func metaengineAutoCRUDConstructor(name string) bool {
	switch name {
	case "AutoCRUDByConvention", "AutoCRUDByNamedEvents":
		return true
	}

	return false
}

// metaengineAutoCRUDSamples collects the samples' type names from the
// arguments after the key field. AutoCRUDByNamedEvents wraps each sample in
// a metaengine.NamedEvent(eventType, sample); its second argument carries
// the sample.
func metaengineAutoCRUDSamples(gf *GoFile, constructor string, args []ast.Expr) []string {
	if len(args) < 2 {
		return nil
	}

	var samples []string

	for _, arg := range args[1:] {
		if named, ok := arg.(*ast.CallExpr); ok && constructor == "AutoCRUDByNamedEvents" {
			arg = namedEventSample(gf, named)
		}

		if name := metaengineSampleArgName(arg); name != "" {
			samples = append(samples, name)
		}
	}

	return samples
}

// namedEventSample returns the sample argument of a metaengine.NamedEvent
// call, or nil when the argument is no such call.
func namedEventSample(gf *GoFile, call *ast.CallExpr) ast.Expr {
	if len(call.Args) < 2 {
		return nil
	}

	sel, ok := SelectorFromExpr(call.Fun)
	if !ok || sel.Sel.Name != "NamedEvent" || !IsQualifierFor(gf, sel, "go-cqrs-lite/metaengine") {
		return nil
	}

	return call.Args[1]
}

// metaengineSampleArgName returns the type name when arg is a struct-sample
// composite literal (TaskCreated{}, &TaskCreated{}): a string argument, a
// variable or a conversion (event.Type("x")) names no sample type and is
// not recorded.
func metaengineSampleArgName(arg ast.Expr) string {
	if and, ok := arg.(*ast.UnaryExpr); ok && and.Op == token.AND {
		arg = and.X
	}

	lit, ok := arg.(*ast.CompositeLit)
	if !ok {
		return ""
	}

	return sampleTypeName(lit.Type)
}
