package analyzer

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

// calleeSyntaxApp and calleeSyntaxHandler form the syntax-only callee
// fixture: the callee's package (a package-level function, a generic one, and
// two types with a same-named method) and a caller package reaching them,
// plus a function-typed variable and a callee that is no declared function.
// BuildContextFromSource names the packages "test.example/<file name>".
const calleeSyntaxApp = `package app

import "context"

type System struct{}

func newSystem() *System { return &System{} }

func (s *System) Dispatch(ctx context.Context, marker string) error { return nil }

type Other struct{}

func (o Other) Dispatch(ctx context.Context, marker string) error { return nil }

func Dispatch(ctx context.Context, marker string) error { return nil }

func Generic[T any](ctx context.Context, marker string) error { return nil }

func local(ctx context.Context) {
	_ = Dispatch(ctx, "bare")
	_ = newSystem().Dispatch(ctx, "opaque")
}
`

const calleeSyntaxHandler = `package handler

import (
	"context"

	app "test.example/app"
)

type API struct{ sys *app.System }

func (a *API) run(ctx context.Context, sys *app.System, cb func(context.Context, string) error) {
	_ = app.Dispatch(ctx, "qualified")
	_ = app.Generic[string](ctx, "generic")
	_ = sys.Dispatch(ctx, "param")
	_ = cb(ctx, "callback")
	func(_ context.Context, marker string) { _ = marker }(ctx, "literal")
}
`

// calleeCase is one call of a fixture and the callee it must resolve to.
type calleeCase struct {
	name   string
	gf     *GoFile
	arg    string
	seam   DispatchSeam
	want   Callee
	wantOK bool
}

// runCalleeCases asserts every case's LoadedCallee verdict and that nil
// arguments resolve to nothing.
func runCalleeCases(t *testing.T, ctx *AnalysisContext, cases []calleeCase) {
	t.Helper()

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			call := callsByStringArg(tt.gf, tt.arg)[tt.arg]
			if call == nil {
				t.Fatalf("fixture call %q missing in %s", tt.arg, tt.gf.Path)
			}

			assertCallee(t, tt.gf, call, tt.seam, tt.want, tt.wantOK)
		})
	}

	t.Run("nil arguments", func(t *testing.T) {
		t.Parallel()

		gf := cases[0].gf
		call := callsByStringArg(gf, cases[0].arg)[cases[0].arg]

		assertCallee(t, nil, call, cases[0].seam, Callee{}, false)
		assertCallee(t, gf, nil, cases[0].seam, Callee{}, false)
	})
}

func assertCallee(t *testing.T, gf *GoFile, call *ast.CallExpr, seam DispatchSeam, want Callee, wantOK bool) {
	t.Helper()

	got, ok := LoadedCallee(gf, call, seam)
	if ok != wantOK || got != want {
		t.Errorf("LoadedCallee(%s) = %+v, %t; want %+v, %t", gfPath(gf), got, ok, want, wantOK)
	}
}

func gfPath(gf *GoFile) string {
	if gf == nil {
		return "<nil file>"
	}

	return gf.Path
}

// TestLoadedCallee_Syntactic pins the resolution without type information: a
// package-qualified or bare function call names the callee's package path
// and its package-level key, a method call the package and type written at
// the receiver's declaration, and a receiver the source does not show the
// AnyReceiver key. Type arguments and parentheses around the callee are
// no part of the name; an immediately invoked literal is no declared
// function.
func TestLoadedCallee_Syntactic(t *testing.T) {
	t.Parallel()

	ctx := BuildContextFromSource(t, map[string]string{
		"app.go":     calleeSyntaxApp,
		"handler.go": calleeSyntaxHandler,
	})
	handler, app := fileByPath(ctx, "handler.go"), fileByPath(ctx, "app.go")

	runCalleeCases(t, ctx, []calleeCase{
		{
			name: "package-qualified function", gf: handler, arg: "qualified",
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Name: "Dispatch"}}, wantOK: true,
		},
		{
			name: "generic function behind its type arguments", gf: handler, arg: "generic",
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Name: "Generic"}}, wantOK: true,
		},
		{
			name: "bare call of the same package", gf: app, arg: "bare",
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Name: "Dispatch"}}, wantOK: true,
		},
		{
			name: "method on a written receiver type", gf: handler, arg: "param",
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Receiver: "System", Name: "Dispatch"}},
			wantOK: true,
		},
		{
			name: "receiver type the source does not show", gf: app, arg: "opaque",
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Receiver: AnyReceiver, Name: "Dispatch"}},
			wantOK: true,
		},
		{
			// Documented last resort: without the checker a bare name is read
			// as a function of the file's package.
			name: "function-typed variable is read as the file's function", gf: handler, arg: "callback",
			want: Callee{PkgPath: "test.example/handler", Key: FuncKey{Name: "cb"}}, wantOK: true,
		},
		{name: "immediately invoked function literal", gf: handler, arg: "literal", want: Callee{}},
	})
}

// calleeTypedApp and calleeTypedHandler are the typed counterpart of the
// syntax fixture under the module test.example: System implements the
// Dispatcher interface and Other does not; Box carries a generic receiver.
const calleeTypedApp = `package app

import "context"

// Dispatcher is the interface System implements and Other does not.
type Dispatcher interface {
	Dispatch(ctx context.Context, marker string) error
}

type System struct{}

func (s *System) Dispatch(ctx context.Context, marker string) error { return nil }

type Other struct{}

func (o *Other) Dispatch(ctx context.Context, marker string) error { return nil }

type Box[T any] struct{}

func (b *Box[T]) Dispatch(ctx context.Context, marker string) error { return nil }

func Dispatch(ctx context.Context, marker string) error { return nil }
`

const calleeTypedHandler = `package handler

import (
	"context"

	"test.example/app"
)

func run(
	ctx context.Context,
	sys *app.System,
	other *app.Other,
	box *app.Box[string],
	iface app.Dispatcher,
	cb func(context.Context, string) error,
) {
	_ = app.Dispatch(ctx, "qualified")
	_ = sys.Dispatch(ctx, "param")
	_ = other.Dispatch(ctx, "other")
	_ = box.Dispatch(ctx, "generic")
	_ = iface.Dispatch(ctx, "iface")
	_ = cb(ctx, "callback")

	shadow := func(context.Context, string) error { return nil }
	_ = shadow(ctx, "shadow")
}
`

// TestLoadedCallee_Typed pins the resolution through the checker: a function
// or method call names the declaring package and the receiver's base type
// (a generic one included), and an interface method the seam's receiver type
// implements resolves to that type's method, the one whose body decides.
func TestLoadedCallee_Typed(t *testing.T) {
	t.Parallel()

	ctx, cleanup := BuildContextWithTypes(t, "1.26", map[string]string{
		"app/app.go":         calleeTypedApp,
		"handler/handler.go": calleeTypedHandler,
	})
	t.Cleanup(cleanup)

	handler := fileByPath(ctx, "handler/handler.go")
	app := fileByPath(ctx, "app/app.go")
	systemSeam := DispatchSeam{PkgPath: "test.example/app", Type: "System", Name: "Dispatch"}
	otherSeam := DispatchSeam{PkgPath: "test.example/app", Type: "Other", Name: "Dispatch"}

	cases := []calleeCase{
		{
			name: "package-qualified function", gf: handler, arg: "qualified", seam: systemSeam,
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Name: "Dispatch"}}, wantOK: true,
		},
		{
			name: "method on a parameter", gf: handler, arg: "param", seam: systemSeam,
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Receiver: "System", Name: "Dispatch"}},
			wantOK: true,
		},
		{
			name: "same-named method on another type", gf: handler, arg: "other", seam: systemSeam,
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Receiver: "Other", Name: "Dispatch"}},
			wantOK: true,
		},
		{
			name: "generic receiver names its base type", gf: handler, arg: "generic", seam: systemSeam,
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Receiver: "Box", Name: "Dispatch"}},
			wantOK: true,
		},
		{
			name: "interface method the seam's receiver implements", gf: handler, arg: "iface", seam: systemSeam,
			want: Callee{PkgPath: "test.example/app", Key: FuncKey{Receiver: "System", Name: "Dispatch"}},
			wantOK: true,
		},
		{
			name: "interface method the seam's receiver does not implement", gf: handler, arg: "iface",
			seam: otherSeam,
		},
		{name: "function-typed variable", gf: handler, arg: "callback", seam: systemSeam},
		{name: "local variable of a package function's name", gf: handler, arg: "shadow", seam: systemSeam},
	}

	runCalleeCases(t, ctx, cases)

	// Every resolved key is the one the declaration's own FuncDeclKey gives,
	// so the wrapper analyzer's index finds what the call sites name.
	for _, tt := range cases[:5] {
		callee, _ := LoadedCallee(tt.gf, callsByStringArg(tt.gf, tt.arg)[tt.arg], tt.seam)
		assertSoleDeclByKey(t, app, callee.Key)
	}
}

// TestFuncDeclKey pins the declaration key by receiver shape: the function
// name, and the type name at the core of the receiver ("" for a package-level
// function) whatever pointer, value, unnamed or generic form it takes.
func TestFuncDeclKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, decl, wantReceiver string
	}{
		{name: "package-level function", decl: "func Dispatch() {}"},
		{name: "pointer receiver", decl: "func (s *System) Dispatch() {}", wantReceiver: "System"},
		{name: "value receiver", decl: "func (s System) Dispatch() {}", wantReceiver: "System"},
		{name: "unnamed pointer receiver", decl: "func (*System) Dispatch() {}", wantReceiver: "System"},
		{name: "generic receiver", decl: "func (s *System[T]) Dispatch() {}", wantReceiver: "System"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			want := FuncKey{Receiver: tt.wantReceiver, Name: "Dispatch"}
			if got := FuncDeclKey(soleFuncDecl(t, "package p\n\n"+tt.decl+"\n")); got != want {
				t.Errorf("FuncDeclKey(%s) = %+v, want %+v", tt.decl, got, want)
			}
		})
	}
}

// TestFuncDeclKey_EqualsLoadedCalleeKey pins the contract between the two
// producers of a declaration key: a call's key from LoadedCallee looks its
// declaration up by FuncDeclKey, exactly one, in the callee's package.
func TestFuncDeclKey_EqualsLoadedCalleeKey(t *testing.T) {
	t.Parallel()

	ctx := BuildContextFromSource(t, map[string]string{
		"app.go":     calleeSyntaxApp,
		"handler.go": calleeSyntaxHandler,
	})
	handler, app := fileByPath(ctx, "handler.go"), fileByPath(ctx, "app.go")

	for _, arg := range []string{"qualified", "param"} {
		callee, ok := LoadedCallee(handler, callsByStringArg(handler, arg)[arg], DispatchSeam{})
		if !ok {
			t.Fatalf("LoadedCallee(%s) resolved nothing", arg)
		}

		assertSoleDeclByKey(t, app, callee.Key)
	}
}

// assertSoleDeclByKey fails unless exactly one declaration of gf carries key.
func assertSoleDeclByKey(t *testing.T, gf *GoFile, key FuncKey) {
	t.Helper()

	matches := declsByKey(gf, key)
	if len(matches) != 1 {
		t.Errorf("declarations keyed %+v in %s: %d, want exactly one", key, gfPath(gf), len(matches))
	}
}

// declsByKey returns gf's function declarations with a body whose
// declaration key is key, in source order.
func declsByKey(gf *GoFile, key FuncKey) []*ast.FuncDecl {
	var matches []*ast.FuncDecl

	for _, decl := range gf.AST.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil && FuncDeclKey(fn) == key {
			matches = append(matches, fn)
		}
	}

	return matches
}

// soleFuncDecl parses src and returns its one function declaration.
func soleFuncDecl(t *testing.T, src string) *ast.FuncDecl {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "decl.go", src, 0)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}

	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			return fn
		}
	}

	t.Fatalf("no function declaration in %q", src)

	return nil
}

// TestLoadedCallee_AnyReceiverNamesEverySameNamedMethod pins the wildcard
// key: a receiver the source does not show resolves to AnyReceiver, which is
// neither a package-level function's key nor one method's; expanded the way
// the wrapper analyzer expands it, it names every same-named method of the
// package, each a method-form seam match and never a function-form one.
func TestLoadedCallee_AnyReceiverNamesEverySameNamedMethod(t *testing.T) {
	t.Parallel()

	ctx := BuildContextFromSource(t, map[string]string{"app.go": calleeSyntaxApp})
	app := fileByPath(ctx, "app.go")
	calls := callsByStringArg(app, "opaque", "bare")

	callee, ok := LoadedCallee(app, calls["opaque"], DispatchSeam{})
	if !ok || callee.PkgPath != "test.example/app" || callee.Key.Name != "Dispatch" {
		t.Fatalf("LoadedCallee(opaque receiver) = %+v, %t; want the app package's Dispatch", callee, ok)
	}

	if callee.Key.Receiver != AnyReceiver {
		t.Errorf("receiver = %q, want AnyReceiver", callee.Key.Receiver)
	}

	// The wildcard is not the key of the same-named package-level function.
	if fn, _ := LoadedCallee(app, calls["bare"], DispatchSeam{}); fn.Key == callee.Key {
		t.Errorf("AnyReceiver key %+v equals the package-level function's key %+v", callee.Key, fn.Key)
	}

	want := []FuncKey{{Receiver: "System", Name: "Dispatch"}, {Receiver: "Other", Name: "Dispatch"}}
	if got := sameNamedMethodKeys(app, callee.Key); !slices.Equal(got, want) {
		t.Fatalf("methods named %q: %+v, want %+v", callee.Key.Name, got, want)
	}

	for _, key := range want {
		seam := DispatchSeam{PkgPath: callee.PkgPath, Type: key.Receiver, Name: key.Name}
		if !seam.MatchesMethod(callee.PkgPath, key.Receiver, key.Name) {
			t.Errorf("seam %s must match the method %+v", seam, key)
		}

		if seam.MatchesFunction(callee.PkgPath, key.Name) {
			t.Errorf("method seam %s must not match a function", seam)
		}
	}
}

// sameNamedMethodKeys lists the declaration keys of gf's methods named as
// key: the expansion of an AnyReceiver key into the declarations it stands
// for (a package-level function of the same name is not among them).
func sameNamedMethodKeys(gf *GoFile, key FuncKey) []FuncKey {
	var keys []FuncKey

	for _, decl := range gf.AST.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil {
			continue
		}

		if declKey := FuncDeclKey(fn); declKey.Name == key.Name {
			keys = append(keys, declKey)
		}
	}

	return keys
}
