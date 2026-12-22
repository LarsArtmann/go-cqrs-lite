package lintutil

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// funcKey identifies a function by qualified identity: the import path of
// the package declaring it, the name of its receiver type ("" for a
// package-level function), and its name. Two functions that merely share a
// name, in other packages or on other receivers, are different keys.
type funcKey struct {
	pkg  string
	recv string
	name string
}

// pkgNameKey is the receiver-less view of a funcKey.
type pkgNameKey struct {
	pkg  string
	name string
}

// pkgName returns the key without its receiver.
func (k funcKey) pkgName() pkgNameKey {
	return pkgNameKey{pkg: k.pkg, name: k.name}
}

// callRef is what a call site resolves to. known says whether key is the
// callee's identity; otherwise only the name is known (no type information,
// or a selection the checker could not place) and the bare name is the last
// resort. iface marks a method selected through an interface type: the
// checker names the interface, never the type implementing it at run time.
//
// notFunc marks a callee the checker placed as something that is not a
// function declaration: a builtin, a type used as a conversion, or a value
// with a function type (a closure variable, a function-typed field). Such a
// call records no edge and never matches as a read or a wrapper, so calls
// through a value are untracked: what the value holds at run time is not
// known here, and that is the intended conservative behavior. The zero value
// keeps its meaning of "no type information", whose bare-name fallback is
// unchanged.
type callRef struct {
	key     funcKey
	known   bool
	iface   bool
	notFunc bool
}

// resolveCall identifies the function that call invokes.
func resolveCall(gf *analyzer.GoFile, call *ast.CallExpr) callRef {
	switch target := unwrapCallee(call.Fun).(type) {
	case *ast.Ident:
		return identCallRef(gf, target)
	case *ast.SelectorExpr:
		return selectorCallRef(gf, target)
	}

	return callRef{}
}

// identCallRef resolves a plain call: to the function the checker bound the
// name to when it is one (a dot import), else to a function of the file's
// own package. A name the checker bound to something that is not a function
// (a builtin, a conversion, a closure variable) is no call to any function
// of the module.
func identCallRef(gf *analyzer.GoFile, ident *ast.Ident) callRef {
	obj := usesObject(gf, ident)
	if obj == nil {
		return callRef{key: funcKey{pkg: filePkgPath(gf), name: ident.Name}, known: true}
	}

	return boundRef(obj, ident.Name)
}

// usesObject returns the object the type checker bound ident to, or nil
// without type information.
func usesObject(gf *analyzer.GoFile, ident *ast.Ident) types.Object {
	if info := typesInfo(gf); info != nil {
		return info.Uses[ident]
	}

	return nil
}

// selectorCallRef resolves a selector call: through the type checker when
// it placed the selection, else through the file's import table.
func selectorCallRef(gf *analyzer.GoFile, sel *ast.SelectorExpr) callRef {
	if ref, found := typedSelectorRef(gf, sel); found {
		return ref
	}

	return qualifierCallRef(gf, sel)
}

// typedSelectorRef resolves a selector through the type checker: the method
// the selection denotes when the receiver is a value, else the object of the
// selected name (a package-qualified function). A promoted method is the
// method of the embedded type, so it resolves to that declaration.
func typedSelectorRef(gf *analyzer.GoFile, sel *ast.SelectorExpr) (callRef, bool) {
	info := typesInfo(gf)
	if info == nil {
		return callRef{}, false
	}

	if selection, ok := info.Selections[sel]; ok && selection.Obj() != nil {
		return boundRef(selection.Obj(), sel.Sel.Name), true
	}

	obj := info.ObjectOf(sel.Sel)
	if obj == nil {
		return callRef{}, false
	}

	return boundRef(obj, sel.Sel.Name), true
}

// boundRef returns the ref of a callee the checker bound to obj: the key of
// a declared function or method, else notFunc. The checker's verdict is
// final, so nothing falls back to a name: a conversion to a type, a builtin
// or a call through a value is never a call to a function of the module,
// whatever function shares the name.
func boundRef(obj types.Object, name string) callRef {
	if ref, found := funcRef(obj); found {
		return ref
	}

	return callRef{key: funcKey{name: name}, notFunc: true}
}

// funcRef returns the key of the function obj denotes, when obj is a placed
// function or method: its declaring package, the base type it is declared
// on, and its name. A method of an interface is marked as such.
func funcRef(obj types.Object) (callRef, bool) {
	fn, isFunc := obj.(*types.Func)
	if !isFunc || fn.Pkg() == nil {
		return callRef{}, false
	}

	sig := fn.Signature()
	if sig.Recv() == nil {
		return callRef{key: funcKey{pkg: fn.Pkg().Path(), name: fn.Name()}, known: true}, true
	}

	recv, iface := receiverTypeName(sig.Recv().Type())
	key := funcKey{pkg: fn.Pkg().Path(), recv: recv, name: fn.Name()}

	return callRef{key: key, known: true, iface: iface}, true
}

// receiverTypeName returns the name of the type a method is declared on and
// whether that type is an interface. The base type counts: the pointer
// indirection and the type arguments of a generic receiver are dropped.
func receiverTypeName(t types.Type) (string, bool) {
	if ptr, isPointer := t.(*types.Pointer); isPointer {
		t = ptr.Elem()
	}

	named, isNamed := types.Unalias(t).(*types.Named)
	if !isNamed {
		return "", false
	}

	_, iface := named.Underlying().(*types.Interface)

	return named.Obj().Name(), iface
}

// qualifierCallRef resolves a selector the type checker did not place. The
// qualifier counts as a package only when nothing contradicts it: the
// checker's verdict is authoritative when it has one (a value shadowing a
// package name is not a package), and the file's import table answers when
// it has none. A selector that resolves to no package is known by name only.
func qualifierCallRef(gf *analyzer.GoFile, sel *ast.SelectorExpr) callRef {
	ident, isIdent := sel.X.(*ast.Ident)
	if !isIdent {
		return callRef{key: funcKey{name: sel.Sel.Name}}
	}

	path, found := qualifierPath(gf, ident)
	if !found {
		return callRef{key: funcKey{name: sel.Sel.Name}}
	}

	return callRef{key: funcKey{pkg: path, name: sel.Sel.Name}, known: true}
}

// qualifierPath returns the import path that ident denotes as a package
// qualifier.
func qualifierPath(gf *analyzer.GoFile, ident *ast.Ident) (string, bool) {
	if path, resolved := analyzer.ResolveQualifierTyped(gf, ident); resolved {
		return path, path != ""
	}

	return QualifierToImportPath(gf.AST, ident.Name)
}

// declKey returns the key of a function declaration: as the type checker
// declared it, else from the syntax (the receiver type as written).
func declKey(gf *analyzer.GoFile, fn *ast.FuncDecl) funcKey {
	if info := typesInfo(gf); info != nil {
		if ref, found := funcRef(info.Defs[fn.Name]); found {
			return ref.key
		}
	}

	return funcKey{pkg: filePkgPath(gf), recv: astReceiverName(fn.Recv), name: fn.Name.Name}
}

// astReceiverName returns the name of the receiver type of a method as it
// is written: the base type, behind a pointer, parentheses or type
// arguments.
func astReceiverName(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}

	return receiverIdentName(recv.List[0].Type)
}

// receiverIdentName unwraps a receiver type expression down to its name.
func receiverIdentName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return receiverIdentName(t.X)
	case *ast.ParenExpr:
		return receiverIdentName(t.X)
	case *ast.IndexExpr:
		return receiverIdentName(t.X)
	case *ast.IndexListExpr:
		return receiverIdentName(t.X)
	case *ast.Ident:
		return t.Name
	}

	return ""
}

// filePkgPath returns the import path of gf's package, or "" for a file
// without one.
func filePkgPath(gf *analyzer.GoFile) string {
	if gf == nil || gf.Pkg == nil {
		return ""
	}

	return gf.Pkg.PkgPath
}

// fallbackExcluded reports whether a call to name must not be matched by
// bare name: the dispatch surfaces (whatever a same-named function does
// elsewhere, a Dispatch or an Execute is neither a projection read nor a
// wrapper call), and constructors (New, or New followed by an uppercase
// letter), which are many in a module and rarely read a projection
// themselves.
func fallbackExcluded(name string) bool {
	return isDispatchSurfaceName(name) || isConstructorName(name)
}

// isDispatchSurfaceName reports whether name is one of the names a
// dispatch call carries: a dispatch method on some receiver, or the
// metaengine Execute.
func isDispatchSurfaceName(name string) bool {
	return name == "Execute" || slices.Contains(dispatchMethodNames, name)
}

// isConstructorName reports whether name is New or New followed by an
// uppercase letter (NewEvent, NewConflict); Newest is not one.
func isConstructorName(name string) bool {
	rest := strings.TrimPrefix(name, "New")
	if len(rest) == len(name) {
		return false
	}

	first, _ := utf8.DecodeRuneInString(rest)

	return rest == "" || unicode.IsUpper(first)
}
