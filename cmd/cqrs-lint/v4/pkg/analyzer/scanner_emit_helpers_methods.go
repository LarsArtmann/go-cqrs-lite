package analyzer

import (
	"go/ast"
	"go/types"
)

// emitHelperKey is the registry key of an emit helper declaration: the bare
// name of a package-level function ("newRoomEvent"), or
// "<ReceiverType>.<method>" for a method ("Recorder.emit"). A pointer and a
// value receiver give the same key and generic receiver type parameters are
// dropped (Cache[T] and Cache[K, V] both give "Cache"), matching what
// methodHelperKey derives from the type checker at call sites. "" for a
// method whose receiver type has no name (never registered).
func emitHelperKey(fn *ast.FuncDecl) string {
	if fn.Recv == nil {
		return fn.Name.Name
	}

	if len(fn.Recv.List) == 0 {
		return ""
	}

	recv := receiverTypeExprName(fn.Recv.List[0].Type)
	if recv == "" {
		return ""
	}

	return recv + "." + fn.Name.Name
}

// receiverTypeExprName returns the type name at the core of a receiver type
// expression: identifiers, pointers, parentheses and generic instantiations.
func receiverTypeExprName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return receiverTypeExprName(t.X)
	case *ast.ParenExpr:
		return receiverTypeExprName(t.X)
	case *ast.IndexExpr:
		return receiverTypeExprName(t.X)
	case *ast.IndexListExpr:
		return receiverTypeExprName(t.X)
	default:
		return ""
	}
}

// emitHelperCallParamIndex looks the callee of call up in helpers and returns
// the index of the helper parameter that carries the event type. A bare or
// parenthesized identifier call (helper(...), helper[T](...)) is
// name-matched; a selector call goes through selectorHelperParamIndex.
func emitHelperCallParamIndex(gf *GoFile, call *ast.CallExpr, helpers map[string]int) (int, bool) {
	if sel, ok := SelectorFromExpr(unparenExpr(call.Fun)); ok {
		return selectorHelperParamIndex(gf, sel, helpers)
	}

	return callTargetIndex(call, helpers)
}

// selectorHelperParamIndex matches a selector call (pkg.helper(...) or
// recv.emit(...)) against the helper table.
//
//   - A method call is matched by receiver type AND method name, through the
//     type checker's selection for the call. Never by name alone: a method of
//     the same name on another receiver type, a call through an
//     interface-typed value, a method expression, and a callee the type
//     checker did not resolve all record nothing.
//   - A package-level object behind a qualifier (pkg.helper(...)) keeps the
//     name match of a bare call.
//   - Without type information (a syntax-only load) a qualifier cannot be
//     told from a receiver, so the name match applies: recv.emit(...) can
//     then only reach a package-level FUNCTION helper of that name, never a
//     method helper.
func selectorHelperParamIndex(gf *GoFile, sel *ast.SelectorExpr, helpers map[string]int) (int, bool) {
	if gf == nil || gf.Pkg == nil || gf.Pkg.TypesInfo == nil || gf.Pkg.TypesInfo.Selections == nil {
		idx, found := helpers[sel.Sel.Name]

		return idx, found
	}

	info := gf.Pkg.TypesInfo

	if selection, ok := info.Selections[sel]; ok && selection.Kind() != types.FieldVal {
		// A method call (recv.emit(...)) or a method expression
		// (Recorder.emit(r, t)): both match by receiver type and name only.
		// The expression form passes the receiver as its first argument, so
		// the helper's parameter positions do not apply to it.
		if selection.Kind() == types.MethodExpr {
			return 0, false
		}

		idx, found := helpers[methodHelperKey(selection.Obj())]

		return idx, found
	}

	if info.Uses[sel.Sel] == nil {
		return 0, false
	}

	idx, found := helpers[sel.Sel.Name]

	return idx, found
}

// methodHelperKey returns the "<ReceiverType>.<method>" registry key of the
// method a selection resolves to: the DECLARED method, so a promoted one keys
// by the type that declares it. "" when obj is not a method of a named type.
// An interface method keys by the interface's own name, which is never a
// registered key unless a type of that name declares the same method.
func methodHelperKey(obj types.Object) string {
	method, ok := obj.(*types.Func)
	if !ok {
		return ""
	}

	sig, ok := method.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return ""
	}

	named, ok := namedTypeOf(sig.Recv().Type())
	if !ok {
		return ""
	}

	return named.Obj().Name() + "." + method.Name()
}
