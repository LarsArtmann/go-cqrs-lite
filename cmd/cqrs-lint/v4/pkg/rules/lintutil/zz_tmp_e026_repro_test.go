package lintutil_test

import (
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
			if !path.IsHandler || len(path.Dispatches) == 0 {
				continue
			}

			t.Logf("HANDLER %s (%s) dispatches=%d", path.Name, gf.Path, len(path.Dispatches))

			for _, d := range path.Dispatches {
				t.Logf("    callee=%-28s direct=%-5v loop=%-5v at %s", d.Callee, d.Direct, d.InLoop, ctx.Fset.Position(d.Pos))
			}
		}
	}
}
