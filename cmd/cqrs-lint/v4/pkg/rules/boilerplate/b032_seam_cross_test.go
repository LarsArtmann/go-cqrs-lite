package boilerplate_test

import (
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/boilerplate"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// The wrapper hop follows a function of ANY loaded package of the run, not
// only the command.New site's own package: a cross-package application
// process that dispatches through the seam inside reaches it just the same.

const crossApp = `package app

import "context"

type System struct{}

func Send(ctx context.Context, sys *System, cmd RenameCmd) error {
	return sys.Dispatch(ctx, cmd)
}
`

const crossHandler = `package handler

` + seamImports + `func create(ctx context.Context, sys *app.System, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return app.Send(ctx, sys, contact.CreateCmd{BasicCommand: bc})
}
`

// TestB032_CrossPackageFunctionReachingTheSeamSkips is the positive/negative
// pair of the cross-package hop.
func TestB032_CrossPackageFunctionReachingTheSeamSkips(t *testing.T) {
	t.Parallel()

	sources := map[string]string{"app.go": crossApp, "handler.go": crossHandler}
	ruletest.AssertRule(t, seamFindingsIn(t, sources, seamMethod), "B032", 0)
	ruletest.AssertRule(t, seamFindingsIn(t, sources, ""), "B032", 1)
}

// TestB032_CrossPackageFunctionAroundTheSeamKeepsTheFinding: a function of
// another package that dispatches through another dispatcher does not reach
// the seam.
func TestB032_CrossPackageFunctionAroundTheSeamKeepsTheFinding(t *testing.T) {
	t.Parallel()

	around := `package app

import "context"

type Engine struct{}

func Send(ctx context.Context, engine *Engine, cmd RenameCmd) error {
	return engine.Dispatch(ctx, cmd)
}
`
	handler := `package handler

` + seamImports + `func create(ctx context.Context, engine *app.Engine, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return app.Send(ctx, engine, contact.CreateCmd{BasicCommand: bc})
}
`
	sources := map[string]string{"app.go": around, "handler.go": handler}
	ruletest.AssertRule(t, seamFindingsIn(t, sources, seamMethod), "B032", 1)
}

// TestB032_UnloadedCrossPackageFunctionDoesNotCount: a callee whose
// declaration is not in the run (another module, the standard library)
// cannot vouch for the command.
func TestB032_UnloadedCrossPackageFunctionDoesNotCount(t *testing.T) {
	t.Parallel()

	handler := `package handler

import (
	"context"

	"other.example/app"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
)

func create(ctx context.Context, sys *app.System, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return app.Send(ctx, sys, contact.CreateCmd{BasicCommand: bc})
}
`
	// "other.example/app" has no file in the run: the declaration of Send is
	// not available, whatever it would do.
	sources := map[string]string{"handler.go": handler}
	ruletest.AssertRule(t, seamFindingsIn(t, sources, seamMethod), "B032", 1)
}

const crossTypedSources = `package handler

import (
	"context"

	"test.example/app"
	"test.example/command"
)

type Seam interface {
	Dispatch(ctx context.Context, cmd any) error
	CreateContact(ctx context.Context, cmd any) error
}

// UnrelatedSeam is not implemented by the seam's receiver type.
type UnrelatedSeam interface {
	Dispatch(ctx context.Context, cmd any) error
	Unrelated()
}

type Handler struct{ seam Seam }

func (h *Handler) viaSeam(ctx context.Context, sid string) error {
	bc, _ := command.New("contact.rename", sid)

	return h.seam.Dispatch(ctx, bc)
}

func (h *Handler) viaProcess(ctx context.Context, sys *app.System, sid string) error {
	bc, _ := command.New("contact.rename", sid)

	return sys.CreateContact(ctx, bc)
}

func (h *Handler) viaSeamProcess(ctx context.Context, sid string) error {
	bc, _ := command.New("contact.rename", sid)

	return h.seam.CreateContact(ctx, bc)
}

func viaUnrelated(ctx context.Context, other UnrelatedSeam, sid string) error {
	bc, _ := command.New("contact.rename", sid)

	return other.Dispatch(ctx, bc)
}
`

// TestB032_InterfaceMethodAndCrossPackageProcessWithTypeInfo runs the hop
// through real type information: a call of the interface method named like
// the seam counts when the seam's receiver type implements the interface;
// a process method counts when its body reaches the seam, called on the
// concrete type or through the interface; an interface the seam's receiver
// does not implement does not count.
func TestB032_InterfaceMethodAndCrossPackageProcessWithTypeInfo(t *testing.T) {
	t.Parallel()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"command/command.go": `package command

type BasicCommand struct{ Name string }

func New(name, sid string) (*BasicCommand, error) { return &BasicCommand{Name: name}, nil }
`,
		"app/app.go": `package app

import "context"

type System struct{}

func (s *System) Dispatch(ctx context.Context, cmd any) error { return nil }

func (s *System) CreateContact(ctx context.Context, cmd any) error {
	return s.Dispatch(ctx, cmd)
}
`,
		"other/other.go": `package other

import "context"

type Other struct{}

func (o *Other) Dispatch(ctx context.Context, cmd any) error { return nil }

func (o *Other) Unrelated() {}
`,
		"handler/handler.go": crossTypedSources,
	})
	t.Cleanup(cleanup)

	ctx.RulesConfig = analyzer.RulesConfig{DispatchSeam: seamMethod}
	ruletest.AssertRule(t, ruletest.RunDetector(t, boilerplate.NewB032Detector(ctx)), "B032", 1)
}

// seamFindingsIn builds the detector over a multi-file source set.
func seamFindingsIn(t *testing.T, sources map[string]string, seam string) []finding.Finding {
	t.Helper()

	ctx := analyzer.BuildContextFromSource(t, sources)
	ctx.RulesConfig = analyzer.RulesConfig{DispatchSeam: seam}

	return ruletest.RunDetector(t, boilerplate.NewB032Detector(ctx))
}
