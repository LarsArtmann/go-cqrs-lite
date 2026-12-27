package analyzer

import (
	"bytes"
	"errors"
	"go/ast"
	"strings"
	"testing"
)

func TestParseDispatchSeam_ValidForms(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
		want  DispatchSeam
	}{
		{
			name:  "function form",
			value: "github.com/larsartmann/crm/internal/app.Dispatch",
			want:  DispatchSeam{PkgPath: "github.com/larsartmann/crm/internal/app", Name: "Dispatch"},
		},
		{
			name:  "method form",
			value: "github.com/larsartmann/crm/internal/app.System.Dispatch",
			want: DispatchSeam{
				PkgPath: "github.com/larsartmann/crm/internal/app",
				Type:    "System",
				Name:    "Dispatch",
			},
		},
		{
			name:  "surrounding whitespace is trimmed",
			value: "  example.com/x/v4/app.Dispatch \n",
			want:  DispatchSeam{PkgPath: "example.com/x/v4/app", Name: "Dispatch"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseDispatchSeam(tt.value)
			if err != nil {
				t.Fatalf("ParseDispatchSeam(%q): %v", tt.value, err)
			}

			if got != tt.want {
				t.Errorf("ParseDispatchSeam(%q) = %+v, want %+v", tt.value, got, tt.want)
			}

			if got.String() != strings.TrimSpace(tt.value) {
				t.Errorf("String() = %q, want the trimmed declared form %q", got.String(), tt.value)
			}
		})
	}
}

// TestParseDispatchSeam_Invalid pins the four refused shapes and the error
// contract: every parse failure wraps ErrDispatchSeam (so callers match with
// errors.Is) and its message names the two accepted forms.
func TestParseDispatchSeam_Invalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		value string
	}{
		{name: "no dot", value: "Dispatch"},
		{name: "three names", value: "example.com/app.System.Dispatch.Extra"},
		{name: "lower-case function", value: "example.com/app.dispatch"},
		{name: "lower-case method", value: "example.com/app.System.dispatch"},
		{name: "lower-case type", value: "example.com/app.system.Dispatch"},
		{name: "type and method without an import path", value: "System.Dispatch"},
		{name: "empty", value: "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			seam, err := ParseDispatchSeam(tt.value)
			if err == nil {
				t.Fatalf("ParseDispatchSeam(%q) = %+v, want an error", tt.value, seam)
			}

			if !errors.Is(err, ErrDispatchSeam) {
				t.Errorf("ParseDispatchSeam(%q) error must wrap ErrDispatchSeam, got: %v", tt.value, err)
			}

			for _, want := range []string{DispatchSeamFunctionForm, DispatchSeamMethodForm} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error must name the form %q, got: %v", want, err)
				}
			}
		})
	}
}

// TestRulesConfig_Validate_DispatchSeam pins the load-time contract of
// rules.dispatch-seam: a valid value survives Validate untouched and without
// a warning; an invalid one is dropped WITH a warning that names the key, the
// value and both forms (the invalid-severity class of the neighbouring
// keys); and no key means no output at all.
func TestRulesConfig_Validate_DispatchSeam(t *testing.T) {
	t.Parallel()

	t.Run("valid values are kept silently", func(t *testing.T) {
		t.Parallel()

		for _, value := range []string{
			"github.com/larsartmann/crm/internal/app.Dispatch",
			"github.com/larsartmann/crm/internal/app.System.Dispatch",
		} {
			rc := &RulesConfig{DispatchSeam: value}
			var buf bytes.Buffer
			rc.Validate(&buf, nil)

			if rc.DispatchSeam != value {
				t.Errorf("DispatchSeam = %q, want %q", rc.DispatchSeam, value)
			}

			if buf.Len() > 0 {
				t.Errorf("valid value %q must not warn, got: %s", value, buf.String())
			}
		}
	})

	t.Run("invalid value warns with key, value and forms, then drops", func(t *testing.T) {
		t.Parallel()

		for _, value := range []string{"Dispatch", "example.com/app.System.Dispatch.Extra", "example.com/app.dispatch"} {
			rc := &RulesConfig{DispatchSeam: value}
			var buf bytes.Buffer
			rc.Validate(&buf, nil)

			out := buf.String()
			for _, want := range []string{"rules.dispatch-seam", value, DispatchSeamFunctionForm, DispatchSeamMethodForm} {
				if !strings.Contains(out, want) {
					t.Errorf("warning for %q must mention %q, got: %s", value, want, out)
				}
			}

			if rc.DispatchSeam != "" {
				t.Errorf("invalid value %q must be dropped, kept %q", value, rc.DispatchSeam)
			}
		}
	})

	t.Run("no key is unchanged", func(t *testing.T) {
		t.Parallel()

		rc := &RulesConfig{}
		var buf bytes.Buffer
		rc.Validate(&buf, nil)

		if buf.Len() > 0 {
			t.Errorf("no dispatch-seam key must print nothing, got: %s", buf.String())
		}

		if _, ok := rc.DeclaredSeam(); ok {
			t.Error("DeclaredSeam must report no seam without the key")
		}
	})
}

// TestRulesConfig_DeclaredSeam parses the kept value on demand.
func TestRulesConfig_DeclaredSeam(t *testing.T) {
	t.Parallel()

	rc := &RulesConfig{DispatchSeam: "example.com/app.System.Dispatch"}

	seam, ok := rc.DeclaredSeam()
	if !ok {
		t.Fatal("DeclaredSeam must report the declared seam")
	}

	if !seam.MethodForm() || seam.Type != "System" || seam.Name != "Dispatch" {
		t.Errorf("DeclaredSeam = %+v, want the method form on System.Dispatch", seam)
	}
}

// seamTypedSources is a compiling two-package module: the seam's own package
// (a System with the seam method, another type with a same-named method, and
// a same-named package function) and a caller package reaching each of them.
const seamTypedApp = `package app

import "context"

type System struct{}

func (s *System) Dispatch(ctx context.Context, cmd string) error { return nil }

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
