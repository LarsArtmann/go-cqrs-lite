package architecture_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// TestE014_NoFindingWithSystemSettleWait: a system consumer polling
// WorkerStatus until the workers are idle guards its first read.
func TestE014_NoFindingWithSystemSettleWait(t *testing.T) {
	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "github.com/larsartmann/go-cqrs-lite/system/v4"

func waitForIdle(system *system.System) bool {
	for _, w := range system.WorkerStatus() {
		_ = w.Lag
	}

	return true
}
`,
	})
	findings := ruletest.RunDetector(t, architecture.NewE014Detector(ctx))
	ruletest.AssertRule(t, findings, "E014", 0)
}

// TestE014_NoFindingWithHostStatus: Host.Status is the projectionhost
// equivalent of the system settle read.
func TestE014_NoFindingWithHostStatus(t *testing.T) {
	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "github.com/larsartmann/go-cqrs-lite/projectionhost"

func idle(host *projectionhost.Host) bool {
	return len(host.Status()) == 0
}
`,
	})
	findings := ruletest.RunDetector(t, architecture.NewE014Detector(ctx))
	ruletest.AssertRule(t, findings, "E014", 0)
}

// TestE014_SystemWithoutAnyGuardStillFires: neither a staleness check nor a
// settle wait must keep the finding.
func TestE014_SystemWithoutAnyGuardStillFires(t *testing.T) {
	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "github.com/larsartmann/go-cqrs-lite/system/v4"

func read(sys *system.System) error {
	return sys.Execute(nil)
}
`,
	})
	findings := ruletest.RunDetector(t, architecture.NewE014Detector(ctx))
	ruletest.AssertRule(t, findings, "E014", 1)
}

// TestE014_UnrelatedWorkerStatusIsNoGuard: WorkerStatus on a receiver that is
// not a system does not count, even with a misleading variable name.
func TestE014_UnrelatedWorkerStatusIsNoGuard(t *testing.T) {
	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "github.com/larsartmann/go-cqrs-lite/system/v4"

type pool struct{}

func (pool) WorkerStatus() int { return 0 }

func read(system *system.System, p pool) int {
	_ = system

	return p.WorkerStatus()
}
`,
	})
	findings := ruletest.RunDetector(t, architecture.NewE014Detector(ctx))
	ruletest.AssertRule(t, findings, "E014", 1)
}

// TestE014_SuggestionNamesSettleWait: the suggestion must name the system
// settle wait, since system has no CheckStaleness.
func TestE014_SuggestionNamesSettleWait(t *testing.T) {
	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "github.com/larsartmann/go-cqrs-lite/system/v4"

func read(system *system.System) error {
	return system.Execute(nil)
}
`,
	})
	findings := ruletest.RunDetector(t, architecture.NewE014Detector(ctx))
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}

	if !strings.Contains(findings[0].Suggestion, "WorkerStatus()") {
		t.Errorf("suggestion must name the settle wait: %s", findings[0].Suggestion)
	}
}

func typedE014Context(t *testing.T, src, method, receiverTypePath, typeName string) *analyzer.AnalysisContext {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	gf := &analyzer.GoFile{
		Path: "main.go",
		AST:  file,
		Pkg: &packages.Package{
			PkgPath:   "test.example/main",
			TypesInfo: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}},
		},
	}

	gf.Pkg.TypesInfo.Types[e014FindReceiver(t, file, method)] = types.TypeAndValue{
		Type: types.NewPointer(e014SystemNamedType(receiverTypePath, typeName)),
	}

	return &analyzer.AnalysisContext{
		Fset:     fset,
		Registry: analyzer.NewCQRSRegistry(),
		GoFiles:  []*analyzer.GoFile{gf},
	}
}

func e014SystemNamedType(receiverTypePath, typeName string) *types.Named {
	pkg := types.NewPackage(receiverTypePath, path.Base(receiverTypePath))

	return types.NewNamed(
		types.NewTypeName(token.NoPos, pkg, typeName, nil),
		types.NewStruct(nil, nil),
		nil,
	)
}

func e014FindReceiver(t *testing.T, file *ast.File, method string) ast.Expr {
	t.Helper()

	var receiver ast.Expr

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)
		if ok && sel.Sel.Name == method {
			receiver = sel.X

			return false
		}

		return true
	})

	if receiver == nil {
		t.Fatalf("no call to %s in source", method)
	}

	return receiver
}

const e014SystemPkgPath = "github.com/larsartmann/go-cqrs-lite/system/v4"

func TestE014_TypedSystemWorkerStatusIsGuard(t *testing.T) {
	src := `package main

import "github.com/larsartmann/go-cqrs-lite/system/v4"

func read(app *system.System) {
	for range app.WorkerStatus() {
	}
}
`
	ctx := typedE014Context(t, src, "WorkerStatus", e014SystemPkgPath, "System")
	findings := ruletest.RunDetector(t, architecture.NewE014Detector(ctx))
	ruletest.AssertRule(t, findings, "E014", 0)
}

func TestE014_TypedUnrelatedWorkerStatusIsNoGuard(t *testing.T) {
	src := `package main

import "github.com/larsartmann/go-cqrs-lite/system/v4"

func read(system *system.System) {
	for range system.WorkerStatus() {
	}
}
`
	ctx := typedE014Context(t, src, "WorkerStatus", "example.com/other", "Pool")
	findings := ruletest.RunDetector(t, architecture.NewE014Detector(ctx))
	ruletest.AssertRule(t, findings, "E014", 1)
}
