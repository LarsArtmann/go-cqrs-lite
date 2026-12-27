package analyzer

import (
	"go/ast"
	"go/types"
)

// AnyReceiver marks a method key whose receiver type could not be read;
// a lookup with it has to consider every same-named method of the package.
const AnyReceiver = "*"

// FuncKey names a function declaration of a package: the receiver type name
// ("" for a package-level function) and the function name.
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

// Callee identifies the function or method a call invokes: the package
// that declares it and the key to look its declaration up by.
type Callee struct {
	PkgPath string
	Key     FuncKey
}

// LoadedCallee identifies the function or method that call invokes, in any
// package of the run. False when the callee is no declared function: a
// qualifier that is a value, a value of function type, or an interface
// method whose interface the seam's receiver type does not implement. An
// interface method the seam's receiver type implements resolves to that
// type's method, the one whose body decides. The declaration itself may
// sit in a package that is not loaded (another module, the standard
// library); the caller's index decides whether the body is available.
// Where the checker resolved the callee its answer is final; without type
// information a bare name is a function of the file's package, a
// qualifier names the import it is bound to, and a method call is matched
// by the receiver's written type, with AnyReceiver when it cannot be read.
func LoadedCallee(gf *GoFile, call *ast.CallExpr, seam DispatchSeam) (Callee, bool) {
	if gf == nil || gf.Pkg == nil || call == nil {
		return Callee{}, false
	}

	switch target := calleeTarget(call.Fun).(type) {
	case *ast.Ident:
		return bareCallee(gf, target)
	case *ast.SelectorExpr:
		return selectorCallee(gf, target, seam)
	}

	return Callee{}, false
}

// bareCallee resolves a bare call, "name(...)".
func bareCallee(gf *GoFile, ident *ast.Ident) (Callee, bool) {
	if fn, ok := typedUses(gf)[ident].(*types.Func); ok {
		sig, isFunc := fn.Type().(*types.Signature)

		return Callee{PkgPath: functionPkgPath(fn), Key: FuncKey{Name: fn.Name()}},
			isFunc && sig.Recv() == nil && functionPkgPath(fn) != ""
	}

	return Callee{PkgPath: gf.Pkg.PkgPath, Key: FuncKey{Name: ident.Name}}, true
}

// selectorCallee resolves a qualified call, "X.Name(...)".
func selectorCallee(gf *GoFile, sel *ast.SelectorExpr, seam DispatchSeam) (Callee, bool) {
	if selection, ok := typedSelection(gf, sel); ok {
		fn, isFunc := selection.Obj().(*types.Func)
		if !isFunc {
			return Callee{}, false
		}

		return methodCallee(gf, fn, seam)
	}

	if t := typedExprType(gf, sel.X); t != nil {
		if named, ok := namedTypeOf(t); ok && named.Obj().Pkg() != nil {
			return interfaceAwareCallee(gf, named, sel.Sel.Name, seam)
		}

		return Callee{}, false
	}

	if ident, ok := sel.X.(*ast.Ident); ok && namesPackage(gf, ident) {
		path, _ := qualifierImportPath(gf, ident)

		return Callee{PkgPath: path, Key: FuncKey{Name: sel.Sel.Name}}, true
	}

	return writtenReceiverCallee(gf, sel)
}

// methodCallee resolves a method the checker placed: a method of an
// interface the seam's receiver type implements resolves to that type's
// method; any other method to its declaring package and receiver.
func methodCallee(gf *GoFile, fn *types.Func, seam DispatchSeam) (Callee, bool) {
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil || functionPkgPath(fn) == "" {
		return Callee{}, false
	}

	if iface, isIface := interfaceOf(sig.Recv().Type()); isIface {
		return seamImplementingCallee(gf, iface, fn.Name(), seam)
	}

	return Callee{PkgPath: functionPkgPath(fn), Key: FuncKey{Receiver: declaredReceiverName(fn), Name: fn.Name()}}, true
}

// interfaceAwareCallee resolves a method call through the receiver's static
// type: an interface goes through the seam's receiver type, a concrete
// type names its own package.
func interfaceAwareCallee(gf *GoFile, named *types.Named, name string, seam DispatchSeam) (Callee, bool) {
	if iface, isIface := interfaceOf(named); isIface {
		return seamImplementingCallee(gf, iface, name, seam)
	}

	return Callee{
		PkgPath: named.Obj().Pkg().Path(),
		Key:     FuncKey{Receiver: named.Obj().Name(), Name: name},
	}, true
}

// seamImplementingCallee resolves an interface method call when the seam's
// receiver type implements the interface: the call reaches that type's
// method with that name, whatever other implementations exist.
func seamImplementingCallee(gf *GoFile, iface *types.Interface, name string, seam DispatchSeam) (Callee, bool) {
	if !seam.MethodForm() || !seamReceiverImplements(gf, iface, seam) {
		return Callee{}, false
	}

	return Callee{PkgPath: seam.PkgPath, Key: FuncKey{Receiver: seam.Type, Name: name}}, true
}

// writtenReceiverCallee resolves a method call without type information: a
// receiver type written in the source names the package it is declared in.
func writtenReceiverCallee(gf *GoFile, sel *ast.SelectorExpr) (Callee, bool) {
	callee := Callee{PkgPath: gf.Pkg.PkgPath, Key: FuncKey{Receiver: AnyReceiver, Name: sel.Sel.Name}}

	ref, ok := receiverTypeRef(gf, sel.X, sel.Sel.Pos())
	if !ok {
		return callee, true
	}

	return Callee{PkgPath: ref.pkgPath, Key: FuncKey{Receiver: ref.name, Name: sel.Sel.Name}}, true
}
