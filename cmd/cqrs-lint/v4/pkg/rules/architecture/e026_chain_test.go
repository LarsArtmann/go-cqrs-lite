package architecture_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// The accessor-chain shape of a real consumer application: the handler does
// not hold the dispatcher in a field, it reaches it through a chain of
// accessors (s.store.System().CommandDispatcher().Dispatch(ctx, cmd)). Every
// call of such a chain starts at the receiver's position, and only the last
// one is the dispatch site. The facade (Sys, the commands) is the E024 one.

// e026ChainSrc is the plain command forwarder behind an accessor chain:
// parse, one dispatch, redirect.
const e026ChainSrc = `package main

import (
	"context"
	"net/http"
)

// store is the application's service container.
type store struct {
	sys *Sys
}

// System returns the application system.
func (st *store) System() *Sys { return st.sys }

// CommandDispatcher returns the dispatcher commands go through.
func (s *Sys) CommandDispatcher() *commandDispatcher { return &commandDispatcher{sys: s} }

// commandDispatcher hands commands to the system.
type commandDispatcher struct {
	sys *Sys
}

// Dispatch sends a command.
func (d *commandDispatcher) Dispatch(ctx context.Context, cmd any) error {
	return d.sys.Dispatch(ctx, cmd)
}

// dispatchTyped sends a command of any type.
func dispatchTyped[C any](ctx context.Context, sys *Sys, cmd C) error {
	return sys.Dispatch(ctx, cmd)
}

// Server serves the deal endpoints.
type Server struct {
	store *store
}

// redirectError logs the failure and redirects to the list.
func (s *Server) redirectError(w http.ResponseWriter, r *http.Request, err error) {
	http.Error(w, err.Error(), http.StatusSeeOther)
}

// NewCreateDeal validates the name and builds the command.
func NewCreateDeal(name string) (CreateDealCmd, error) {
	return CreateDealCmd{Name: name}, nil
}

// handleCreate parses the form and creates the deal: one command, reached
// through the container's accessors.
func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	create, err := NewCreateDeal(r.FormValue("name"))
	if err != nil {
		s.redirectError(w, r, err)

		return
	}

	if err := s.store.System().CommandDispatcher().Dispatch(r.Context(), create); err != nil {
		s.redirectError(w, r, err)

		return
	}

	http.Redirect(w, r, "/deals?ok=created", http.StatusSeeOther)
}`

// e026ChainProcessSrc chains two commands on one request path behind the
// accessor chain: the create through the chain, the link through the typed
// package-level dispatch.
const e026ChainProcessSrc = `package main

import "net/http"

// handleCreateAndLink creates the deal and then links its contact.
func (s *Server) handleCreateAndLink(w http.ResponseWriter, r *http.Request) {
	if err := s.store.System().CommandDispatcher().Dispatch(r.Context(), CreateDealCmd{Name: r.PathValue("name")}); err != nil {
		s.redirectError(w, r, err)

		return
	}

	if err := dispatchTyped[LinkDealCmd](r.Context(), s.store.System(), LinkDealCmd{DealID: "d1", ContactID: "c1"}); err != nil {
		s.redirectError(w, r, err)
	}
}`

// One dispatch behind an accessor chain is one dispatch: the calls of the
// chain (System, CommandDispatcher, Dispatch) share the position of their
// receiver, and the counter must not take the two accessors for dispatches.
func TestE026_SilentOnSingleDispatchBehindAccessorChain(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"chain.go": e026ChainSrc})

	// Not vacuous: one direct dispatch site, outside any loop.
	sites := e026WritePath(t, ctx, "chain.go", "handleCreate").Dispatches
	if len(sites) != 1 || !sites[0].Direct || sites[0].InLoop || sites[0].Callee != "Dispatch" {
		t.Errorf("handleCreate must be one direct dispatch site outside a loop, got %+v", sites)
	}

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// The chain does not hide a process either: a second dispatch after the
// chained one is still two dispatches on one path, counted twice (not once
// per call of the chain, and not lost behind the generic instantiation).
func TestE026_FiresOnTwoDispatchesBehindAccessorChain(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"chain.go": e026ChainSrc, "link.go": e026ChainProcessSrc})
	e026AssertFlatSites(t, ctx, "link.go", "handleCreateAndLink", 2)

	findings := ruletest.RunDetector(t, architecture.NewE026Detector(ctx))
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026ChainProcessSrc, "s.store.System().CommandDispatcher().Dispatch(r.Context(), CreateDealCmd{")
	e026AssertShape(t, findings[0])
	e026AssertMessage(t, findings[0],
		`write path "handleCreateAndLink" runs a multi-command process in the delivery layer (up to 2 dispatches on one request path): `+
			"the rule lives in an HTTP handler, so a CLI, a job or an import cannot reuse it",
	)
}
