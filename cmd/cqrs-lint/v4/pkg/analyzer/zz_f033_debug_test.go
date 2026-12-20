package analyzer_test

import (
	"go/ast"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// Throwaway diagnostic for issue #181: what the registry sees of bank-sync's
// internal/cqrs package (sources read read-only, parsed syntax-only).
func TestZZF033DebugBankSync(t *testing.T) {
	const dir = "/home/lars/projects/bank-sync/internal/cqrs"

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("bank-sync checkout not readable: %v", err)
	}

	sources := map[string]string{}

	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}

		sources[name] = string(content)
	}

	ctx := analyzer.BuildContextFromSource(t, sources)

	t.Logf("catalog ids resolved: %d %v", len(ctx.Registry.EventTypesInCatalog),
		slices.Sorted(maps_Keys(ctx.Registry.EventTypesInCatalog)))
	t.Logf("emitted: %d %v", len(ctx.Registry.EventTypesEmitted),
		slices.Sorted(maps_Keys(ctx.Registry.EventTypesEmitted)))
	t.Logf("schema-declared: %d", len(ctx.Registry.EventTypesInSchemaDecl))
	t.Logf("commands registered: %d", len(ctx.Registry.CommandTypesRegistered))
	t.Logf("folds: %d cases=%v", len(ctx.Registry.Folds), foldCases(ctx))

	eventSites, batchSites := 0, 0

	for _, gf := range ctx.GoFiles {
		if gf.AST == nil {
			continue
		}

		ast.Inspect(gf.AST, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			sel, ok := analyzer.SelectorFromExpr(call.Fun)
			if !ok {
				return true
			}

			if sel.Sel.Name == "Event" &&
				(analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/catalog") ||
					analyzer.IsQualifierFor(gf, sel, "go-cqrs-lite/catalog/simple")) {
				eventSites++
			}

			if sel.Sel.Name == "NewEvents" && len(call.Args) > 3 {
				_, literal := call.Args[3].(*ast.CompositeLit)
				t.Logf("NewEvents at %s:%d literal slice=%v", gf.Path, ctx.Fset.Position(call.Pos()).Line, literal)

				if !literal {
					batchSites++
				}
			}

			return true
		})
	}

	t.Logf("catalog Event call sites: %d, NewEvents with non-literal slice: %d", eventSites, batchSites)
}

func foldCases(ctx *analyzer.AnalysisContext) []string {
	var cases []string

	for _, fold := range ctx.Registry.Folds {
		cases = append(cases, fold.SwitchCaseValues...)
	}

	sort.Strings(cases)

	return cases
}

func maps_Keys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}

	return keys
}
