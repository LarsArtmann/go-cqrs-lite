package analyzer

import (
	"go/ast"
	"go/types"
)

// AnyReceiver marks a method key whose receiver type could not be read;
// a lookup with it has to consider every same-named method of the package.
const AnyReceiver = "*"

// FuncKey names a function declaration of a package: the receiver type
// name ("" for a package-level function) and the function name.
type FuncKey struct {
	Receiver string
	Name     string
}

// FuncDeclKey returns the declaration key of fn.
func FuncDeclKey(fn *ast.FuncDecl) FuncKey {
	key := FuncKey{Name: fn.Name.Name}
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		key.Receiver = receiverTypeExprName(fn.Recv.List[0].Type)
	}

	return key
}

// SamePackageCallee returns the key of the function of gf's own package
// that call invokes. False when the callee is not declared in that
// package: a package-qualified call of another package, a method of an
// imported type, a value of function type, or a bare name the checker
// places elsewhere. Where the checker resolved the callee its answer is
// final; without type information a bare name is a function of the file's
// package and a method call is matched by name, with AnyReceiver when the
// receiver's written type cannot be read.
func SamePackageCallee(gf *GoFile, call *ast.CallExpr) (FuncKey, bool) {
	if gf == nil || gf.Pkg == nil || call == nil {
		return FuncKey{}, false
	}

	switch target := calleeTarget(call.Fun).(type) {
	case *ast.Ident:
		return samePackageFunction(gf, target)
	case *ast.SelectorExpr:
		return samePackageMethod(gf, target)
	}

	return FuncKey{}, false
}

// samePackageFunction resolves a bare call, "name(...)".
func samePackageFunction(gf *GoFile, ident *ast.Ident) (FuncKey, bool) {
	if fn, ok := typedUses(gf)[ident].(*types.Func); ok {
		sig, isFunc := fn.Type().(*types.Signature)

		return FuncKey{Name: fn.Name()},
			isFunc && sig.Recv() == nil && functionPkgPath(fn) == gf.Pkg.PkgPath
	}

	return FuncKey{Name: ident.Name}, true
}

// samePackageMethod resolves a method call, "recv.Name(...)".
func samePackageMethod(gf *GoFile, sel *ast.SelectorExpr) (FuncKey, bool) {
	if selection, ok := typedSelection(gf, sel); ok {
		fn, isFunc := selection.Obj().(*types.Func)

		return FuncKey{Receiver: declaredReceiverName(fn), Name: sel.Sel.Name},
			isFunc && functionPkgPath(fn) == gf.Pkg.PkgPath
	}

	if t := typedExprType(gf, sel.X); t != nil {
		return samePackageTypedReceiver(gf, sel, t)
	}

	if ident, ok := sel.X.(*ast.Ident); ok && namesPackage(gf, ident) {
		return FuncKey{}, false
	}

	return samePackageWrittenReceiver(gf, sel)
}

// samePackageTypedReceiver resolves the method through the receiver's
// static type: its type name and package decide.
func samePackageTypedReceiver(gf *GoFile, sel *ast.SelectorExpr, t types.Type) (FuncKey, bool) {
	named, ok := namedTypeOf(t)
	if !ok || named.Obj().Pkg() == nil {
		return FuncKey{}, false
	}

	return FuncKey{Receiver: named.Obj().Name(), Name: sel.Sel.Name},
		named.Obj().Pkg().Path() == gf.Pkg.PkgPath
}

// samePackageWrittenReceiver resolves the method without type information:
// a receiver type written in the source must be the file's own package.
func samePackageWrittenReceiver(gf *GoFile, sel *ast.SelectorExpr) (FuncKey, bool) {
	key := FuncKey{Receiver: AnyReceiver, Name: sel.Sel.Name}

	ref, ok := receiverTypeRef(gf, sel.X, sel.Sel.Pos())
	switch {
	case !ok:
		return key, true
	case ref.pkgPath != gf.Pkg.PkgPath:
		return FuncKey{}, false
	}

	key.Receiver = ref.name

	return key, true
}
