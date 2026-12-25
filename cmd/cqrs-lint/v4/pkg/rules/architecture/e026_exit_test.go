package architecture_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// A branch that ends the handler takes the statements after it off its path:
// these fixtures are the shapes a consumer application showed as false
// positives (an idempotent create that returns, a find-or-create with a
// reopen leg) and the shapes next to them that must keep reporting. The
// facade (Sys, API, Dispatch, the dispatch wrapper, fail) is the E024 one.

// e026IdempotentCreateSrc is the idempotent create: a request with a key
// dispatches the keyed create and ends the handler, a request without one
// dispatches the plain create.
const e026IdempotentCreateSrc = `package main

import "net/http"

// taskCreate creates the task once per key, or plainly.
func (a *API) taskCreate(w http.ResponseWriter, r *http.Request) {
	if key := r.PathValue("key"); key != "" {
		if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: key}); err != nil {
			a.fail(w, r, err)
		}

		return
	}

	if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: r.PathValue("name")}); err != nil {
		a.fail(w, r, err)
	}
}`

// e026ReopenOrCreateSrc is the find-or-create with a reopen leg: an archived
// deal is renamed back and the handler ends; only a missing deal is created.
const e026ReopenOrCreateSrc = `package main

import "net/http"

// reopenOrCreateDeal reopens the archived deal, or creates it.
func (a *API) reopenOrCreateDeal(w http.ResponseWriter, r *http.Request) {
	if archived := r.PathValue("archived"); archived != "" {
		a.dispatch(w, r, RenameDealCmd{DealID: archived, Name: "reopened"})

		return
	}

	a.dispatch(w, r, CreateDealCmd{Name: r.PathValue("name")})
}`

// e026BranchTwoThenReturnSrc runs a process of two commands in its
// then-branch and ends; the row import after the if is another path.
const e026BranchTwoThenReturnSrc = `package main

import "net/http"

// createAndLinkOnce creates the deal and links its contact, then ends; a
// request without the flag only imports a row.
func (a *API) createAndLinkOnce(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("once") != "" {
		a.dispatch(w, r, CreateDealCmd{Name: "d1"})
		a.dispatch(w, r, LinkDealCmd{DealID: "d1", ContactID: "c1"})

		return
	}

	a.dispatch(w, r, ImportRowCmd{Row: "r1"})
}`

// e026IfElsePlusOneSrc is the fall-through shape next to it: each branch
// dispatches once and goes on to the row import, two dispatches per request.
const e026IfElsePlusOneSrc = `package main

import "net/http"

// renameOrLinkThenImportDeal renames or links, then imports the row.
func (a *API) renameOrLinkThenImportDeal(w http.ResponseWriter, r *http.Request) {
	if contact := r.PathValue("contact"); contact != "" {
		a.dispatch(w, r, LinkDealCmd{DealID: "d1", ContactID: contact})
	} else {
		a.dispatch(w, r, RenameDealCmd{DealID: "d1", Name: r.PathValue("name")})
	}

	a.dispatch(w, r, ImportRowCmd{Row: "r1"})
}`

// e026SwitchDefaultReturnSrc is the export shape with an end: every case of
// the switch dispatches once and ends the handler, so nothing runs after it.
const e026SwitchDefaultReturnSrc = `package main

import "net/http"

// exportDealsOnce starts the export the format asks for and ends.
func (a *API) exportDealsOnce(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue("format") {
	case "csv":
		a.dispatch(w, r, ExportDealsCmd{Format: "csv"})

		return
	case "json":
		a.dispatch(w, r, ExportDealsCmd{Format: "json"})

		return
	default:
		a.dispatch(w, r, ExportDealsCmd{Format: "timesheet"})

		return
	}

	a.dispatch(w, r, ImportRowCmd{Row: "r1"})
}`

// e026SwitchNoDefaultReturnSrc is the same switch without a default case.
var e026SwitchNoDefaultReturnSrc = strings.Replace(e026SwitchDefaultReturnSrc, "default:", `case "timesheet":`, 1)

// e026LoopReturnSrc ends the request inside the loop: the create after the
// loop only runs for a request without rows.
const e026LoopReturnSrc = `package main

import (
	"net/http"
	"strings"
)

// importFirstRow imports the first row and ends the request.
func (a *API) importFirstRow(w http.ResponseWriter, r *http.Request) {
	for _, row := range strings.Split(r.FormValue("rows"), ",") {
		a.dispatch(w, r, ImportRowCmd{Row: row})

		return
	}

	a.dispatch(w, r, CreateDealCmd{Name: "d1"})
}`

// e026LoopBreakSrc leaves the loop after one row and goes on to the create:
// one iteration plus the suffix, two dispatches on one path.
const e026LoopBreakSrc = `package main

import (
	"net/http"
	"strings"
)

// importOneRow imports one row, then creates the deal.
func (a *API) importOneRow(w http.ResponseWriter, r *http.Request) {
	for _, row := range strings.Split(r.FormValue("rows"), ",") {
		a.dispatch(w, r, ImportRowCmd{Row: row})

		break
	}

	a.dispatch(w, r, CreateDealCmd{Name: "d1"})
}`

// e026SelectReturnSrc answers whichever channel is ready and ends: a path
// per comm body, each ending the handler, so nothing runs after the select.
const e026SelectReturnSrc = `package main

import "net/http"

// exportFirstReady starts the export for whichever signal comes first.
func (a *API) exportFirstReady(w http.ResponseWriter, r *http.Request) {
	ready, cancel := make(chan int), make(chan int)

	select {
	case <-ready:
		a.dispatch(w, r, ExportDealsCmd{Format: "csv"})

		return
	case <-cancel:
		a.dispatch(w, r, ExportDealsCmd{Format: "json"})

		return
	}

	a.dispatch(w, r, ImportRowCmd{Row: "r1"})
}`

// e026BranchPanicSrc ends its then-branch with a panic: like a return, it
// takes the dispatch after the if off that path.
const e026BranchPanicSrc = `package main

import "net/http"

// createDealOrPanic creates the deal for a named request and stops.
func (a *API) createDealOrPanic(w http.ResponseWriter, r *http.Request) {
	if name := r.PathValue("name"); name != "" {
		a.dispatch(w, r, CreateDealCmd{Name: name})
		panic("named deals are not persisted")
	}

	a.dispatch(w, r, ImportRowCmd{Row: "r1"})
}`

// A then-branch that dispatches and returns is a path of its own: the
// dispatch after the if is only reached without a key. One per request.
func TestE026_SilentOnIdempotentCreateWithReturn(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"tasks.go": e026IdempotentCreateSrc})

	// Not vacuous: two dispatch sites, outside any loop.
	e026AssertFlatSites(t, ctx, "tasks.go", "taskCreate", 2)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// The find-or-create with a reopen leg: the reopen dispatch returns, so the
// create after the if is not on its path.
func TestE026_SilentOnReopenOrCreateWithReturn(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"reopen.go": e026ReopenOrCreateSrc})
	e026AssertFlatSites(t, ctx, "reopen.go", "reopenOrCreateDeal", 2)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// Two dispatches in a branch that returns are still a process of two: the
// count is the branch's own, not the branch plus the path after the if.
func TestE026_FiresOnBranchWithTwoDispatchesAndReturn(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"once.go": e026BranchTwoThenReturnSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026BranchTwoThenReturnSrc, `a.dispatch(w, r, CreateDealCmd{Name: "d1"})`)
	e026AssertMessage(t, findings[0], `write path "createAndLinkOnce"`, "(up to 2 dispatches on one request path): ")
}

// Each branch falls through to the row import: two dispatches on either path.
func TestE026_FiresOnIfElsePlusOne(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"rename.go": e026IfElsePlusOneSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026IfElsePlusOneSrc, `a.dispatch(w, r, LinkDealCmd{DealID: "d1", ContactID: contact})`)
	e026AssertMessage(t, findings[0], `write path "renameOrLinkThenImportDeal"`, "(up to 2 dispatches on one request path): ")
}

// A switch whose every case ends the handler takes the dispatch after it off
// every path.
func TestE026_SilentOnSwitchWhereEveryCaseReturns(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"export.go": e026SwitchDefaultReturnSrc})
	e026AssertFlatSites(t, ctx, "export.go", "exportDealsOnce", 4)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// Without a default case the switch is not known to cover every value: the
// dispatch after it still counts with the largest case, as before the fix.
func TestE026_FiresOnSwitchWithoutDefaultAndDispatchAfter(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"export.go": e026SwitchNoDefaultReturnSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertMessage(t, findings[0], `write path "exportDealsOnce"`, "(up to 2 dispatches on one request path): ")
}

// A return inside the loop body ends the request on that iteration: the
// create after the loop is only reached without a row.
func TestE026_SilentOnLoopBodyReturnAndDispatchAfter(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"import.go": e026LoopReturnSrc})

	// Not vacuous: one site inside the loop, one after it.
	sites := e026WritePath(t, ctx, "import.go", "importFirstRow").Dispatches
	if len(sites) != 2 || !sites[0].InLoop || sites[1].InLoop {
		t.Errorf("importFirstRow must have one site inside the loop and one after it, got %+v", sites)
	}

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// A break ends the iteration and goes on past the loop: the counted path is
// one iteration plus the create after it, the loop counted once.
func TestE026_FiresOnLoopBodyBreakAndDispatchAfter(t *testing.T) {
	t.Parallel()

	findings := e026Findings(t, map[string]string{"import.go": e026LoopBreakSrc})
	ruletest.AssertRule(t, findings, "E026", 1)

	if len(findings) != 1 {
		return
	}

	e026AssertAnchor(t, findings[0], e026LoopBreakSrc, "a.dispatch(w, r, ImportRowCmd{Row: row})")
	e026AssertMessage(t, findings[0], `write path "importOneRow"`, "(up to 2 dispatches on one request path, 1 inside a loop)")
}

// A select is a path per comm body: when every body ends the handler, the
// dispatch after the select is never reached.
func TestE026_SilentOnSelectWhereEveryBodyReturns(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"export.go": e026SelectReturnSrc})
	e026AssertFlatSites(t, ctx, "export.go", "exportFirstReady", 3)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}

// A panic ends the path like a return does: the dispatch after the if is
// not counted behind the branch.
func TestE026_SilentOnBranchThatPanics(t *testing.T) {
	t.Parallel()

	ctx := e026Context(t, map[string]string{"panic.go": e026BranchPanicSrc})
	e026AssertFlatSites(t, ctx, "panic.go", "createDealOrPanic", 2)

	ruletest.AssertRule(t, ruletest.RunDetector(t, architecture.NewE026Detector(ctx)), "E026", 0)
}
