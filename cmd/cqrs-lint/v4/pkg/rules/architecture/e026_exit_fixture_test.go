package architecture_test

import "strings"

// Application fixtures of the return-aware E026 tests, in the style of a
// consumer application: the shapes a request answers with ONE dispatch
// although a sum of call sites counts two (an idempotent create that
// returns, a find-or-create with a reopen leg, a switch or a select whose
// every body ends the handler, a loop body that returns, a guard helper
// that answers the request), and the shapes next to them that keep
// reporting. The facade (Sys, API, Dispatch, the dispatch wrapper, fail)
// is the E024 one.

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

// e026GuardHelperSrc is the find-or-create of a consumer's REST surface: a
// helper answers the request for a name whose deal is archived (reopening
// it) and reports whether it answered, so only an unanswered request goes
// on to the create. The helper's call is the condition of the guard, plain,
// negated, or bound by the init statement; the last handler does not end
// on the answered path, so its create still follows the helper's dispatch.
const e026GuardHelperSrc = `package main

import "net/http"

// answerArchived reopens the archived deal and reports whether it answered.
func (a *API) answerArchived(w http.ResponseWriter, r *http.Request, name string) bool {
	archived := r.PathValue("archived")
	if archived == "" {
		return false
	}

	if err := a.sys.Dispatch(r.Context(), RenameDealCmd{DealID: archived, Name: name}); err != nil {
		a.fail(w, r, err)
	}

	return true
}

// companyCreate answers for an archived deal, or creates the deal.
func (a *API) companyCreate(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if a.answerArchived(w, r, name) {
		return
	}

	if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: name}); err != nil {
		a.fail(w, r, err)
	}
}

// companyCreateUnlessAnswered is the same guard, negated.
func (a *API) companyCreateUnlessAnswered(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !a.answerArchived(w, r, name) {
		if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: name}); err != nil {
			a.fail(w, r, err)
		}

		return
	}
}

// companyCreateWhenUnhandled is the same guard, its result bound by the
// init statement of the if.
func (a *API) companyCreateWhenUnhandled(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if handled := a.answerArchived(w, r, name); handled {
		return
	}

	if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: name}); err != nil {
		a.fail(w, r, err)
	}
}

// companyCreateAfterAnswer does not end on the answered path.
func (a *API) companyCreateAfterAnswer(w http.ResponseWriter, r *http.Request) {
	if a.answerArchived(w, r, r.PathValue("name")) {
		w.WriteHeader(http.StatusConflict)
	}

	if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: r.PathValue("name")}); err != nil {
		a.fail(w, r, err)
	}
}`
