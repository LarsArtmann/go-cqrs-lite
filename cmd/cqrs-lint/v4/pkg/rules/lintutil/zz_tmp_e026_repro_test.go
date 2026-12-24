package lintutil_test

import (
	"go/ast"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/lintutil"
)

// TEMPORARY reproduction test: to be trashed before finishing.
func TestTmpE026ConsumerDispatches(t *testing.T) {
	t.Setenv("GOWORK", "off")

	ctx, err := analyzer.BuildContext("/home/lars/projects/go-credentials-store")
	if err != nil {
		t.Fatalf("BuildContext: %v", err)
	}

	t.Logf("load errors: %d", len(ctx.LoadErrors))

	for _, gf := range ctx.GoFiles {
		if gf.IsTest || gf.Pkg == nil || gf.AST == nil {
			continue
		}

		for _, path := range lintutil.AnalyzeWritePaths(ctx, gf) {
			if !path.IsHandler || len(path.Dispatches) == 0 || path.Name != "handleCreate" {
				continue
			}

			t.Logf("HANDLER %s (%s) dispatches=%d", path.Name, gf.Path, len(path.Dispatches))

			for _, d := range path.Dispatches {
				t.Logf("    SITE callee=%-12s direct=%-5v loop=%-5v pos=%v at %s", d.Callee, d.Direct, d.InLoop, d.Pos, ctx.Fset.Position(d.Pos))
			}

			site := path.Dispatches[0]

			ast.Inspect(path.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || call.Pos() != site.Pos {
					return true
				}

				name := ""
				switch fun := call.Fun.(type) {
				case *ast.Ident:
					name = fun.Name
				case *ast.SelectorExpr:
					name = fun.Sel.Name
				}

				t.Logf("    CALL at the site position: callee=%-18s starts at %s", name, ctx.Fset.Position(call.Pos()))

				return true
			})
		}
	}
}
