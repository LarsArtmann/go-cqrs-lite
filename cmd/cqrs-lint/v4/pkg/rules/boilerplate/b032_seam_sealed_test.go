package boilerplate_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// The sealed-package exemption of the declared dispatch seam: when every
// dispatch site the write-path resolver finds in a package reaches the
// seam, every command.New of that package is skipped, wherever it is built.

const sealedHeader = `package handler

` + seamImports + `type Handler struct {
	sys        *app.System
	engine     *Engine
	pending    []contact.CreateCmd
	dispatcher *Dispatcher
}

func buildCreate(sid string) (*contact.CreateCmd, error) {
	bc, _ := command.New(contact.CmdCreate, sid)

	return &contact.CreateCmd{BasicCommand: bc}, nil
}

`

const sealedThroughCaller = sealedHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	cmd, err := buildCreate(sid)
	if err != nil {
		return err
	}

	return h.sys.Dispatch(ctx, *cmd)
}
`

// TestB032_SealedPackageSkipsTheHelperConstructor is the positive/negative
// pair of the exemption: the command is built in a helper and dispatched
// through the seam by its caller, so the package is sealed and the helper's
// command.New is not reported; without a declared seam it still is.
func TestB032_SealedPackageSkipsTheHelperConstructor(t *testing.T) {
	t.Parallel()

	ruletest.AssertRule(t, seamFindings(t, sealedThroughCaller, seamMethod), "B032", 0)
	ruletest.AssertRule(t, seamFindings(t, sealedThroughCaller, ""), "B032", 1)
}

// TestB032_OneDispatchAroundTheSeamBreaksTheSeal: a single dispatch site
// that does not reach the seam unseals the package; the finding stays at
// the helper's command.New.
func TestB032_OneDispatchAroundTheSeamBreaksTheSeal(t *testing.T) {
	t.Parallel()

	src := sealedThroughCaller + `
func (h *Handler) legacy(ctx context.Context, cmd contact.CreateCmd) error {
	return h.dispatcher.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_PackageSealedThroughWrappers: the only dispatches are a wrapper
// call and the seam call inside the wrapper; wrapper-mediated sites count
// as reaching, so the package is sealed.
func TestB032_PackageSealedThroughWrappers(t *testing.T) {
	t.Parallel()

	src := sealedHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	cmd, err := buildCreate(sid)
	if err != nil {
		return err
	}

	return h.dispatch(ctx, *cmd)
}

func (h *Handler) dispatch(ctx context.Context, cmd contact.CreateCmd) error {
	return h.sys.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 0)
}

// TestB032_PackageSealedThroughTwoWrapperLevels: a wrapper of a wrapper
// is still a site that reaches the seam.
func TestB032_PackageSealedThroughTwoWrapperLevels(t *testing.T) {
	t.Parallel()

	src := sealedHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	cmd, err := buildCreate(sid)
	if err != nil {
		return err
	}

	return h.cli(ctx, *cmd)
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

// TestB032_PackageWithoutDispatchIsNotSealed: a package that dispatches
// nothing cannot vouch for where its commands go.
func TestB032_PackageWithoutDispatchIsNotSealed(t *testing.T) {
	t.Parallel()

	src := sealedHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	cmd, err := buildCreate(sid)
	if err != nil {
		return err
	}

	h.pending = append(h.pending, *cmd)

	return nil
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_WrapperWithAWayAroundTheSeamBreaksTheSeal: a wrapper that also
// dispatches through another dispatcher does not reach the seam, so its
// site unseals the package.
func TestB032_WrapperWithAWayAroundTheSeamBreaksTheSeal(t *testing.T) {
	t.Parallel()

	src := sealedHeader + `func (h *Handler) create(ctx context.Context, sid string) error {
	cmd, err := buildCreate(sid)
	if err != nil {
		return err
	}

	return h.maybe(ctx, *cmd, false)
}

func (h *Handler) maybe(ctx context.Context, cmd contact.CreateCmd, fast bool) error {
	if fast {
		return h.engine.Dispatch(ctx, cmd)
	}

	return h.sys.Dispatch(ctx, cmd)
}
`
	ruletest.AssertRule(t, seamFindings(t, src, seamMethod), "B032", 1)
}

// TestB032_DispatchInsideTheSeamDeclarationReachesTheSeam: the seam's own
// body hands the command to the engine's dispatcher; that site counts as
// reaching the seam, so the seam's package can be sealed.
func TestB032_DispatchInsideTheSeamDeclarationReachesTheSeam(t *testing.T) {
	t.Parallel()

	src := `package handler

` + seamImports + `type System struct{ engine *Engine }

func (s *System) Dispatch(ctx context.Context, cmd contact.CreateCmd) error {
	return s.engine.Dispatch(ctx, cmd)
}

func buildCreate(sid string) (*contact.CreateCmd, error) {
	bc, _ := command.New(contact.CmdCreate, sid)

	return &contact.CreateCmd{BasicCommand: bc}, nil
}

type Handler struct{ sys *System }

func (h *Handler) create(ctx context.Context, sid string) error {
	cmd, err := buildCreate(sid)
	if err != nil {
		return err
	}

	return h.sys.Dispatch(ctx, *cmd)
}
`
	seam := "test.example/handler.System.Dispatch"
	ruletest.AssertRule(t, seamFindings(t, src, seam), "B032", 0)
}
