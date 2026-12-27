package analyzer

import (
	"go/ast"
	"strings"
	"testing"
)

// seamTypedApp and seamTypedHandler form a compiling two-package module: the
// seam's own package (a System with the seam method, another type with a
// same-named method, and a same-named package function) and a caller package
// reaching each of them.
const seamTypedApp = `package app

import "context"

type System struct{}

func (s *System) Dispatch(ctx context.Context, cmd string) error { return nil }

func (s *System) DispatchTyped(ctx context.Context, cmd string) error { return nil }

type Other struct{}

func (o *Other) Dispatch(ctx context.Context, cmd string) error { return nil }

func Dispatch(ctx context.Context, cmd string) error { return nil }

func local(ctx context.Context) {
	_ = Dispatch(ctx, "same")
	s := &System{}
	_ = s.Dispatch(ctx, "self")
}
`

const seamTypedHandler = `package handler

import (
	"context"

	"test.example/app"
)

type API struct{ sys *app.System }

func (a *API) run(ctx context.Context, sys *app.System, other *app.Other) {
	_ = a.sys.Dispatch(ctx, "field")
	_ = sys.Dispatch(ctx, "param")
	_ = other.Dispatch(ctx, "other")
	_ = app.Dispatch(ctx, "func")
	_ = sys.DispatchTyped(ctx, "typed")
}
`

func TestCallTargetsSeam_Typed(t *testing.T) {
	t.Parallel()

	ctx, cleanup := BuildContextWithTypes(t, "1.26", map[string]string{
		"app/app.go":         seamTypedApp,
		"handler/handler.go": seamTypedHandler,
	})
	t.Cleanup(cleanup)

	handler := fileByPath(ctx, "handler/handler.go")
	calls := callsByStringArg(handler, "field", "param", "other", "func", "typed")

	methodSeam := DispatchSeam{PkgPath: "test.example/app", Type: "System", Name: "Dispatch"}
	assertSeamTargets(t, handler, calls["field"], methodSeam, true)
	assertSeamTargets(t, handler, calls["param"], methodSeam, true)
	assertSeamTargets(t, handler, calls["other"], methodSeam, false)
	assertSeamTargets(t, handler, calls["func"], methodSeam, false)
	assertSeamTargets(t, handler, calls["typed"], methodSeam, false)

	otherSeam := DispatchSeam{PkgPath: "test.example/app", Type: "Other", Name: "Dispatch"}
	assertSeamTargets(t, handler, calls["other"], otherSeam, true)
	assertSeamTargets(t, handler, calls["param"], otherSeam, false)

	functionSeam := DispatchSeam{PkgPath: "test.example/app", Name: "Dispatch"}
	assertSeamTargets(t, handler, calls["func"], functionSeam, true)
	assertSeamTargets(t, handler, calls["param"], functionSeam, false)

	app := fileByPath(ctx, "app/app.go")
	sameCalls := callsByStringArg(app, "same", "self")
	assertSeamTargets(t, app, sameCalls["same"], functionSeam, true)
	assertSeamTargets(t, app, sameCalls["self"], methodSeam, true)

	decl := FindSeamDeclaration(ctx, methodSeam)
	if decl == nil || decl.Name == nil || decl.Name.Name != "Dispatch" || decl.Recv == nil {
		t.Errorf("FindSeamDeclaration(method form) = %v, want the System.Dispatch declaration", decl)
	}

	if fn := FindSeamDeclaration(ctx, functionSeam); fn == nil || fn.Name.Name != "Dispatch" || fn.Recv != nil {
		t.Errorf("FindSeamDeclaration(function form) = %v, want the package-level Dispatch", fn)
	}

	if FindSeamDeclaration(ctx, DispatchSeam{PkgPath: "example.com/nowhere", Name: "Dispatch"}) != nil {
		t.Error("FindSeamDeclaration must return nil for a seam outside the analyzed files")
	}
}

// TestCallTargetsSeam_Syntactic covers the fallback that decides without type
// information (a syntax-only load): the qualifier is resolved through the
// import table and a receiver through the type written at its declaration.
func TestCallTargetsSeam_Syntactic(t *testing.T) {
	t.Parallel()

	ctx := BuildContextFromSource(t, map[string]string{
		"handler.go": `package handler

import (
	"context"

	app "test.example/app"
)

type API struct{ sys *app.System }

func (a *API) run(ctx context.Context, sys *app.System, other *app.Other, cb func(string)) {
	_ = a.sys.Dispatch(ctx, "field")
	_ = sys.Dispatch(ctx, "param")
	_ = other.Dispatch(ctx, "other")
	_ = app.Dispatch(ctx, "func")
	_ = cb(ctx, "callback")
	local := &app.System{}
	_ = local.Dispatch(ctx, "local")
	_ = sys.DispatchTyped(ctx, "typed")
}
`,
		"app.go": `package app

import "context"

func run(ctx context.Context, s *System) {
	_ = Dispatch(ctx, "same")
	_ = s.Dispatch(ctx, "self")
}
`,
	})

	handler := fileByPath(ctx, "handler.go")
	calls := callsByStringArg(handler, "field", "param", "other", "func", "callback", "local", "typed")

	methodSeam := DispatchSeam{PkgPath: "test.example/app", Type: "System", Name: "Dispatch"}
	for _, arg := range []string{"field", "param", "local"} {
		assertSeamTargets(t, handler, calls[arg], methodSeam, true)
	}

	for _, arg := range []string{"other", "func", "callback", "typed"} {
		assertSeamTargets(t, handler, calls[arg], methodSeam, false)
	}

	functionSeam := DispatchSeam{PkgPath: "test.example/app", Name: "Dispatch"}
	assertSeamTargets(t, handler, calls["func"], functionSeam, true)
	assertSeamTargets(t, handler, calls["param"], functionSeam, false)

	// The same package, written without a qualifier: a bare call of the
	// declared function and a call on a receiver declared in the package.
	app := fileByPath(ctx, "app.go")
	sameCalls := callsByStringArg(app, "same", "self")
	assertSeamTargets(t, app, sameCalls["same"], functionSeam, true)
	assertSeamTargets(t, app, sameCalls["self"], methodSeam, true)
	assertSeamTargets(t, app, sameCalls["self"], functionSeam, false)
}

func fileByPath(ctx *AnalysisContext, suffix string) *GoFile {
	for _, gf := range ctx.GoFiles {
		if strings.HasSuffix(gf.Path, suffix) {
			return gf
		}
	}

	return nil
}

// callsByStringArg indexes the calls of gf by their string-literal argument.
func callsByStringArg(gf *GoFile, args ...string) map[string]*ast.CallExpr {
	want := make(map[string]bool, len(args))
	for _, arg := range args {
		want[`"`+arg+`"`] = true
	}

	calls := make(map[string]*ast.CallExpr, len(args))
	ast.Inspect(gf.AST, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}

		lit, ok := call.Args[len(call.Args)-1].(*ast.BasicLit)
		if ok && want[lit.Value] {
			calls[strings.Trim(lit.Value, `"`)] = call
		}

		return true
	})

	return calls
}

func assertSeamTargets(t *testing.T, gf *GoFile, call *ast.CallExpr, seam DispatchSeam, want bool) {
	t.Helper()

	if call == nil {
		t.Fatalf("fixture call for seam %s missing", seam)

		return
	}

	if got := CallTargetsSeam(gf, call, seam); got != want {
		t.Errorf("CallTargetsSeam(%s, %s) = %t, want %t", seam, gf.Path, got, want)
	}
}
