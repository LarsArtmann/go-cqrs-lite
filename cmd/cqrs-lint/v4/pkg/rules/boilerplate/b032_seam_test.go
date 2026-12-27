package boilerplate_test

import (
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/boilerplate"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// The declared dispatch seam (rules.dispatch-seam): B032 stays silent for a
// command.New whose value reaches the seam inside the same function, and
// reports everything else exactly as without the key.

const seamPkg = "test.example/app"

const seamMethod = seamPkg + ".System.Dispatch"

const seamFunction = seamPkg + ".Dispatch"

const seamImports = `import (
	"context"

	"test.example/app"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
)

`

// consumerShape is the consumer's shape from its disable reason: the command
// is built bare, then handed to the seam as a field of the command literal.
const consumerShape = `package handler

` + seamImports + `type Handler struct{}

func (h *Handler) rename(ctx context.Context, sys *app.System, sid string) error {
	bc, _ := command.New(contact.CmdRename, sid)
	if err := sys.Dispatch(ctx, contact.RenameCmd{BasicCommand: bc, Name: "x"}); err != nil {
		return err
	}

	return nil
}
`

// TestB032_SeamSkipsTheConsumerShape is the positive/negative pair at the
// heart of the key: the same code is reported without a declared seam and
// silent with one.
func TestB032_SeamSkipsTheConsumerShape(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, seamFindings(t, consumerShape, ""), "B032", 1)
	ruletest.AssertRule(t, seamFindings(t, consumerShape, seamMethod), "B032", 0)
}

// TestB032_SeamThroughOneVariableAsPlainArgument covers shape (a) of the
// skip rule: the carrier variable passed to the seam directly.
func TestB032_SeamThroughOneVariableAsPlainArgument(t *testing.T) {
	t.Parallel()

	src := `package handler

` + seamImports + `type Handler struct{}

func (h *Handler) rename(ctx context.Context, sys *app.System, sid string) error {
	bc, err := command.New(contact.CmdRename, sid)
	if err != nil {
		return err
	}

	return sys.Dispatch(ctx, bc)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 0)
	ruletest.AssertRule(t, seamFindings(t, src, ""), "B032", 1)
}

// TestB032_OtherDispatcherKeepsTheFinding: a command handed to another
// dispatcher never reaches the declared seam, so the finding stays.
func TestB032_OtherDispatcherKeepsTheFinding(t *testing.T) {
	t.Parallel()

	src := `package handler

` + seamImports + `type Handler struct{}

type commandDispatcher struct{}

func (d *commandDispatcher) Dispatch(ctx context.Context, cmd contact.RenameCmd) error { return nil }

func (h *Handler) rename(ctx context.Context, sys *app.System, d *commandDispatcher, sid string) error {
	bc, _ := command.New(contact.CmdRename, sid)
	if err := d.Dispatch(ctx, contact.RenameCmd{BasicCommand: bc}); err != nil {
		return err
	}

	bc2, _ := command.New(contact.CmdRename, sid)

	return sys.CommandDispatcher().Dispatch(ctx, contact.RenameCmd{BasicCommand: bc2})
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 2)
}

// TestB032_UnrelatedHelperKeepsTheFinding: a helper that is not the seam
// does not count, whatever it does with the command later.
func TestB032_UnrelatedHelperKeepsTheFinding(t *testing.T) {
	t.Parallel()

	src := `package handler

` + seamImports + `type Handler struct{}

func (h *Handler) rename(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdRename, sid)

	return h.dispatch(ctx, contact.RenameCmd{BasicCommand: bc})
}

func (h *Handler) dispatch(ctx context.Context, cmd contact.RenameCmd) error { return nil }
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_DirectArgumentToFunctionSeam covers shape (e) of the skip rule
// through a package-qualified function seam: the constructor call itself is
// the argument, with and without one local variable in between.
func TestB032_DirectArgumentToFunctionSeam(t *testing.T) {
	t.Parallel()

	direct := `package handler

` + seamImports + `type Handler struct{}

func (h *Handler) rename(ctx context.Context, sid string) error {
	return app.Dispatch(ctx, command.New(contact.CmdRename, sid))
}
`
	ruletest.AssertRule(t, seamFindings(t, direct, seamFunction), "B032", 0)
	ruletest.AssertRule(t, seamFindings(t, direct, seamMethod), "B032", 1)

	viaVariable := `package handler

` + seamImports + `type Handler struct{}

func (h *Handler) rename(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdRename, sid)

	return app.Dispatch(ctx, bc)
}
`
	ruletest.AssertRule(t, seamFindings(t, viaVariable, seamFunction), "B032", 0)
}

// TestB032_SeamWithAnotherTypeKeepsTheFinding: the seam is identified by
// receiver type, not by method name; a seam on another type does not cover
// this receiver.
func TestB032_SeamWithAnotherTypeKeepsTheFinding(t *testing.T) {
	t.Parallel()

	otherType := seamPkg + ".Other.Dispatch"
	ruletest.AssertRule(t, seamFindings(t, consumerShape, otherType), "B032", 1)

	otherPackage := "test.example/elsewhere.System.Dispatch"
	ruletest.AssertRule(t, seamFindings(t, consumerShape, otherPackage), "B032", 1)
}

// TestB032_TwoVariableHopKeepsTheFinding pins "ONE local variable": a second
// hop is one more than the skip rule follows. The package carries a dispatch
// around the seam, so the sealed-package exemption does not apply.
func TestB032_TwoVariableHopKeepsTheFinding(t *testing.T) {
	t.Parallel()

	src := `package handler

` + seamImports + `type Handler struct{}

func (h *Handler) rename(ctx context.Context, sys *app.System, sid string) error {
	bc, _ := command.New(contact.CmdRename, sid)
	cmd := bc

	return sys.Dispatch(ctx, contact.RenameCmd{BasicCommand: cmd})
}

func legacy(ctx context.Context, dispatcher *Dispatcher, cmd contact.RenameCmd) error {
	return dispatcher.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_CommandStoredForLaterKeepsTheFinding: a command parked in a
// field and dispatched later by another function is handed to neither the
// seam nor a wrapper in the function that builds it (the wrapper hop needs
// a call carrying the command; see b032_seam_wrapper_test.go). The package
// carries a dispatch around the seam, so the sealed-package exemption does
// not apply.
func TestB032_CommandStoredForLaterKeepsTheFinding(t *testing.T) {
	t.Parallel()

	src := `package handler

` + seamImports + `type Handler struct {
	sys     *app.System
	pending []contact.RenameCmd
}

func (h *Handler) rename(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdRename, sid)
	h.pending = append(h.pending, contact.RenameCmd{BasicCommand: bc})

	return nil
}

func (h *Handler) flush(ctx context.Context) error {
	for _, cmd := range h.pending {
		if err := h.sys.Dispatch(ctx, cmd); err != nil {
			return err
		}
	}

	return nil
}

func legacy(ctx context.Context, dispatcher *Dispatcher, cmd contact.RenameCmd) error {
	return dispatcher.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_AssignmentBeforeTheSeamCallKeepsTheCarrier: an assignment
// between the constructor and the seam call (an actor lookup, a context)
// must not unbind the command's variable; the seam call still counts.
func TestB032_AssignmentBeforeTheSeamCallKeepsTheCarrier(t *testing.T) {
	t.Parallel()

	src := `package handler

` + seamImports + `type Handler struct{ sys *app.System }

func (h *Handler) rename(ctx context.Context, sid string) error {
	bc, _ := command.New(contact.CmdRename, sid)

	actor, ok := actorFor(sid)
	if !ok {
		return nil
	}

	ctx = event.WithActorContext(ctx, actor)

	return h.sys.Dispatch(ctx, contact.RenameCmd{BasicCommand: bc})
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 0)
	ruletest.AssertRule(t, seamFindings(t, src, ""), "B032", 1)
}

// TestB032_SeamResolvedWithTypeInfo runs the pair through real type
// information: the receiver's static type decides, so the same-named method
// of another type in the same package does not count as the seam.
func TestB032_SeamResolvedWithTypeInfo(t *testing.T) {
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

type Other struct{}

func (o *Other) Dispatch(ctx context.Context, cmd any) error { return nil }
`,
		"handler/handler.go": `package handler

import (
	"context"

	"test.example/app"
	"test.example/command"
)

type RenameCmd struct{ BasicCommand *command.BasicCommand }

type Handler struct{ sys *app.System }

func (h *Handler) rename(ctx context.Context, sid string) error {
	bc, _ := command.New("contact.rename", sid)

	return h.sys.Dispatch(ctx, RenameCmd{BasicCommand: bc})
}
`,
	})
	t.Cleanup(cleanup)

	ctx.RulesConfig = analyzer.RulesConfig{DispatchSeam: seamMethod}
	ruletest.AssertRule(t, ruletest.RunDetector(t, boilerplate.NewB032Detector(ctx)), "B032", 0)

	ctx.RulesConfig = analyzer.RulesConfig{DispatchSeam: seamPkg + ".Other.Dispatch"}
	ruletest.AssertRule(t, ruletest.RunDetector(t, boilerplate.NewB032Detector(ctx)), "B032", 1)
}

// seamFindings builds the detector over src with the given declared seam.
func seamFindings(t *testing.T, src, seam string) []finding.Finding {
	t.Helper()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{"handler.go": src})
	ctx.RulesConfig = analyzer.RulesConfig{DispatchSeam: seam}

	return ruletest.RunDetector(t, boilerplate.NewB032Detector(ctx))
}
