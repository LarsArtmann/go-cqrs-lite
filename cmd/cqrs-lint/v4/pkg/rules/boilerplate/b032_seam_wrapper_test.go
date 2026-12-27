package boilerplate_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// The wrapper hop of the declared dispatch seam: a command.New handed to a
// function of the run whose body reaches the seam counts too (the
// cross-package cases live in b032_seam_cross_test.go).

const wrapperHeader = `package handler

` + seamImports + `type Handler struct {
	sys    *app.System
	engine *Engine
}

`

const oneLevelWrapper = wrapperHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return h.dispatch(ctx, contact.CreateCmd{BasicCommand: bc, Name: "x"})
}

func (h *Handler) dispatch(ctx context.Context, cmd contact.CreateCmd) error {
	return h.sys.Dispatch(ctx, cmd)
}
`

// TestB032_WrapperReachingTheSeamSkips is the positive/negative pair of the
// wrapper hop: the same function is reported without a declared seam and
// silent with one, because the wrapper it hands the command to reaches the
// seam.
func TestB032_WrapperReachingTheSeamSkips(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, seamFindings(t, oneLevelWrapper, seamMethod), "B032", 0)
	ruletest.AssertRule(t, seamFindings(t, oneLevelWrapper, ""), "B032", 1)
}

// TestB032_FunctionWrapperReachingTheSeamSkips covers a package-level
// function as the wrapper, reached with the seam as one of its arguments.
func TestB032_FunctionWrapperReachingTheSeamSkips(t *testing.T) {
	t.Parallel()

	src := wrapperHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return send(ctx, h.sys, contact.CreateCmd{BasicCommand: bc})
}

func send(ctx context.Context, sys *app.System, cmd contact.CreateCmd) error {
	return sys.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 0)
}

// TestB032_WrapperThroughAnotherDispatcherKeepsTheFinding: a wrapper that
// dispatches through something else does not reach the seam.
func TestB032_WrapperThroughAnotherDispatcherKeepsTheFinding(t *testing.T) {
	t.Parallel()

	src := wrapperHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return h.dispatch(ctx, contact.CreateCmd{BasicCommand: bc})
}

func (h *Handler) dispatch(ctx context.Context, cmd contact.CreateCmd) error {
	return h.engine.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_WrapperThatAlsoDispatchesElsewhereKeepsTheFinding: a wrapper
// with a way around the seam does not count, whatever its other branch does.
func TestB032_WrapperThatAlsoDispatchesElsewhereKeepsTheFinding(t *testing.T) {
	t.Parallel()

	src := wrapperHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return h.dispatch(ctx, contact.CreateCmd{BasicCommand: bc}, false)
}

func (h *Handler) dispatch(ctx context.Context, cmd contact.CreateCmd, fast bool) error {
	if fast {
		return h.engine.Dispatch(ctx, cmd)
	}

	return h.sys.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_TwoLevelWrapperCounts: a wrapper of a wrapper is still followed.
func TestB032_TwoLevelWrapperCounts(t *testing.T) {
	t.Parallel()

	src := wrapperHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return h.cli(ctx, contact.CreateCmd{BasicCommand: bc})
}

func (h *Handler) cli(ctx context.Context, cmd contact.CreateCmd) error {
	return h.dispatchAs(ctx, cmd)
}

func (h *Handler) dispatchAs(ctx context.Context, cmd contact.CreateCmd) error {
	return h.sys.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 0)
}

// TestB032_ThreeLevelWrapperDoesNotCount pins the documented limit: two
// wrapper levels are followed, a third is one too many.
func TestB032_ThreeLevelWrapperDoesNotCount(t *testing.T) {
	t.Parallel()

	src := wrapperHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return h.first(ctx, contact.CreateCmd{BasicCommand: bc})
}

func (h *Handler) first(ctx context.Context, cmd contact.CreateCmd) error {
	return h.second(ctx, cmd)
}

func (h *Handler) second(ctx context.Context, cmd contact.CreateCmd) error {
	return h.third(ctx, cmd)
}

func (h *Handler) third(ctx context.Context, cmd contact.CreateCmd) error {
	return h.sys.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_RecursiveWrapperReachingTheSeamCounts: a wrapper that calls
// itself terminates the evaluation and still counts.
func TestB032_RecursiveWrapperReachingTheSeamCounts(t *testing.T) {
	t.Parallel()

	src := wrapperHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return h.retry(ctx, contact.CreateCmd{BasicCommand: bc}, 2)
}

func (h *Handler) retry(ctx context.Context, cmd contact.CreateCmd, attempts int) error {
	if err := h.sys.Dispatch(ctx, cmd); err != nil && attempts > 0 {
		return h.retry(ctx, cmd, attempts-1)
	}

	return nil
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 0)
}

// TestB032_MutualRecursionWithoutTheSeamTerminates: two wrappers calling
// each other and nothing else reach nothing, and the rule finishes.
func TestB032_MutualRecursionWithoutTheSeamTerminates(t *testing.T) {
	t.Parallel()

	src := wrapperHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return h.ping(ctx, contact.CreateCmd{BasicCommand: bc})
}

func (h *Handler) ping(ctx context.Context, cmd contact.CreateCmd) error {
	return h.pong(ctx, cmd)
}

func (h *Handler) pong(ctx context.Context, cmd contact.CreateCmd) error {
	return h.ping(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_UnloadedFunctionOfAnotherPackageDoesNotCount: a callee whose
// declaration is not in the run (here: no file of its package) cannot vouch
// for the command.
func TestB032_UnloadedFunctionOfAnotherPackageDoesNotCount(t *testing.T) {
	t.Parallel()

	src := `package handler

import (
	"context"

	"test.example/app"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
)

func create(ctx context.Context, sys *app.System, sid string) error {
	bc, _ := command.New(contact.CmdCreate, sid)

	return app.Send(ctx, sys, contact.CreateCmd{BasicCommand: bc})
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}
