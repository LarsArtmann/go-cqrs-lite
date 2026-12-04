package architecture

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

func TestDbgE014(t *testing.T) {
	src := `package main

import "github.com/larsartmann/go-cqrs-lite/system/v4"

func read(app *system.System) {
	for range app.WorkerStatus() {
	}
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	gf := &analyzer.GoFile{
		Path: "main.go",
		AST:  file,
		Pkg: &packages.Package{
			PkgPath:   "test.example/main",
			TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}},
		},
	}
	var recv ast.Expr
	ast.Inspect(file, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "WorkerStatus" {
			recv = s.X
			return false
		}
		return true
	})
	pkg := types.NewPackage("github.com/larsartmann/go-cqrs-lite/system/v4", "system")
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "System", nil), types.NewStruct(nil, nil), nil)
	gf.Pkg.TypesInfo.Types[recv] = types.TypeAndValue{Type: types.NewPointer(named)}

	ctx := &analyzer.AnalysisContext{Fset: fset, Registry: analyzer.NewCQRSRegistry(), GoFiles: []*analyzer.GoFile{gf}}

	names := make(map[string]bool)
	for _, m := range e014SystemGuardMethods {
		names[m] = true
	}
	ast.Inspect(gf.AST, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := analyzer.SelectorFromExpr(c.Fun)
		t.Logf("call sel=%v ok=%v inNames=%v typeMatch=%v ptrEq=%v",
			sel != nil, ok, sel != nil && names[sel.Sel.Name],
			sel != nil && receiverTypeMatches(gf, sel.X, []string{e014SystemTypePath}),
			sel != nil && sel.X == recv)
		return true
	})
	t.Logf("applies=%v hasTypeInfo=%v hostGuard=%v fileGuard=%v sysSettle=%v hasGuard=%v",
		e014Applies(ctx), hasTypeInfo(gf),
		e014CallsGuardOn(ctx, e014HostGuardMethods, e014HostTypePaths),
		e014FileCallsSystemGuard(gf), e014CallsSystemSettle(ctx), e014HasGuard(ctx))
}
