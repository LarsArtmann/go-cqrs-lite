package analyzer

import (
	"go/ast"
	"go/types"
)

// CallTargetsSeam reports whether the callee of call resolves to seam, the
// declared dispatch entry. Four shapes count:
//
//   - a package-qualified function call, "<alias>.<Function>", whose
//     qualifier's import path is the declared path;
//   - a method call whose receiver type is the declared "<path>.<Type>";
//   - a bare call of a function of the analyzed package that is itself the
//     seam;
//   - a call of an interface method named like the seam when the seam's
//     receiver type implements that interface (the type checker must have
//     loaded the receiver's package for the call's file).
//
// Where the type checker resolved the callee (TypesInfo.Selections for a
// method, TypesInfo.Uses for a qualifier or a function) its answer is
// final: a same-named method on another type, a shadowed qualifier and a
// call through an interface the seam's receiver does not implement never
// match. Without type information the import table and the type written at
// the receiver's declaration decide.
func CallTargetsSeam(gf *GoFile, call *ast.CallExpr, seam DispatchSeam) bool {
	if gf == nil || gf.Pkg == nil || call == nil || seam.PkgPath == "" {
		return false
	}

	switch target := calleeTarget(call.Fun).(type) {
	case *ast.Ident:
		return bareCallTargetsSeam(gf, target, seam)
	case *ast.SelectorExpr:
		return selectorCallTargetsSeam(gf, target, seam)
	}

	return false
}

// calleeTarget strips the parentheses and type arguments around a callee.
func calleeTarget(expr ast.Expr) ast.Expr {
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

// bareCallTargetsSeam reports whether the bare call name(...) is a call of
// the seam's function: the checker's object when it has one, else a
// same-named function of the analyzed package.
func bareCallTargetsSeam(gf *GoFile, ident *ast.Ident, seam DispatchSeam) bool {
	if ident.Name != seam.Name {
		return false
	}

	if fn, ok := typedUses(gf)[ident].(*types.Func); ok {
		return seam.MatchesFunction(functionPkgPath(fn), fn.Name())
	}

	return gf.Pkg.PkgPath == seam.PkgPath
}

// selectorCallTargetsSeam decides a qualified call "<X>.<Name>(...)": the
// function form through a package qualifier, else the method form on the
// receiver X. A package qualifier is never a receiver, and a value is
// never the function form's qualifier.
func selectorCallTargetsSeam(gf *GoFile, sel *ast.SelectorExpr, seam DispatchSeam) bool {
	if sel.Sel.Name != seam.Name {
		return false
	}

	ident, isQualifier := sel.X.(*ast.Ident)
	isPackage := isQualifier && namesPackage(gf, ident)

	if !seam.MethodForm() {
		return isPackage && qualifierNamesSeamPackage(gf, ident, seam)
	}

	if isPackage {
		return false
	}

	return methodCallTargetsSeam(gf, sel, seam)
}

// namesPackage reports whether ident is a package qualifier (never a value).
func namesPackage(gf *GoFile, ident *ast.Ident) bool {
	_, ok := qualifierImportPath(gf, ident)

	return ok
}

// qualifierNamesSeamPackage reports whether ident is a package qualifier
// (never a value) whose import path is the seam's.
func qualifierNamesSeamPackage(gf *GoFile, ident *ast.Ident, seam DispatchSeam) bool {
	path, ok := qualifierImportPath(gf, ident)

	return ok && path == seam.PkgPath
}

// methodCallTargetsSeam decides a method call on sel.X: through the
// checker's selection, else the receiver's static type, else the type
// written at the receiver's declaration.
func methodCallTargetsSeam(gf *GoFile, sel *ast.SelectorExpr, seam DispatchSeam) bool {
	if selection, ok := typedSelection(gf, sel); ok {
		fn, isFunc := selection.Obj().(*types.Func)
		if !isFunc {
			return false
		}

		if seam.MatchesMethod(functionPkgPath(fn), declaredReceiverName(fn), fn.Name()) {
			return true
		}

		return methodThroughInterface(gf, fn.Type(), fn.Name(), seam)
	}

	if t := typedExprType(gf, sel.X); t != nil {
		named, ok := namedTypeOf(t)
		if !ok || named.Obj().Pkg() == nil {
			return false
		}

		if seam.MatchesMethod(named.Obj().Pkg().Path(), named.Obj().Name(), sel.Sel.Name) {
			return true
		}

		iface, isIface := interfaceOf(named)

		return isIface && sel.Sel.Name == seam.Name && seamReceiverImplements(gf, iface, seam)
	}

	return syntacticReceiverTargetsSeam(gf, sel, seam)
}

// methodThroughInterface reports whether fn is an interface method named
// like the seam whose interface the seam's receiver type implements.
func methodThroughInterface(gf *GoFile, typ types.Type, name string, seam DispatchSeam) bool {
	sig, ok := typ.(*types.Signature)
	if !ok || sig.Recv() == nil || name != seam.Name {
		return false
	}

	iface, isIface := interfaceOf(sig.Recv().Type())

	return isIface && seamReceiverImplements(gf, iface, seam)
}

// typedSelection returns the checker's selection for sel, a method value or
// a method expression; a field selection is resolved but is no method.
func typedSelection(gf *GoFile, sel *ast.SelectorExpr) (*types.Selection, bool) {
	if gf.Pkg.TypesInfo == nil {
		return nil, false
	}

	selection, ok := gf.Pkg.TypesInfo.Selections[sel]
	if !ok || selection.Kind() == types.FieldVal {
		return nil, false
	}

	return selection, true
}

// typedExprType returns the checker's type of expr, or nil when it has
// none to go by.
func typedExprType(gf *GoFile, expr ast.Expr) types.Type {
	if gf.Pkg.TypesInfo == nil {
		return nil
	}

	t := gf.Pkg.TypesInfo.TypeOf(expr)
	if t == nil || t == types.Typ[types.Invalid] {
		return nil
	}

	return t
}

// typedUses returns the checker's Uses map (empty without type information).
func typedUses(gf *GoFile) map[*ast.Ident]types.Object {
	if gf.Pkg.TypesInfo == nil {
		return nil
	}

	return gf.Pkg.TypesInfo.Uses
}

// functionPkgPath returns the import path of the package declaring fn.
func functionPkgPath(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil {
		return ""
	}

	return fn.Pkg().Path()
}

// declaredReceiverName returns the type name at the core of fn's receiver.
func declaredReceiverName(fn *types.Func) string {
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return ""
	}

	named, ok := namedTypeOf(sig.Recv().Type())
	if !ok {
		return ""
	}

	return named.Obj().Name()
}
