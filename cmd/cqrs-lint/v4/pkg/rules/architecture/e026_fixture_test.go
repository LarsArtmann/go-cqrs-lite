package architecture_test

// Application fixtures of the E026 tests, in the style of a consumer
// application: handlers that run a multi-command process (a create followed
// by a second command, a loop that creates a deal and then links its
// contact per iteration, a loop that dispatches up to four commands per
// row), the shapes that dispatch once per request and stay silent (a batch
// loop, sibling branches behind a switch, an if/else with one command per
// branch), and the sanctioned shapes. The facade (Sys, API, Dispatch, the
// dispatch wrapper, fail) is the E024 one.

// e026SupportSrc declares the commands the E026 fixtures dispatch.
const e026SupportSrc = `package main

// CreateDealCmd creates a deal.
type CreateDealCmd struct {
	Name string
}

// RenameDealCmd renames a deal.
type RenameDealCmd struct {
	DealID string
	Name   string
}

// SetDealOriginCmd records where a deal came from.
type SetDealOriginCmd struct {
	DealID string
	Origin string
}

// LinkDealCmd links a deal to a contact.
type LinkDealCmd struct {
	DealID    string
	ContactID string
}

// ImportRowCmd imports one row.
type ImportRowCmd struct {
	Row string
}

// ExportDealsCmd starts an export in the given format.
type ExportDealsCmd struct {
	Format string
}`

// e026TwoDirectSrc is the create shape: the handler dispatches a create
// command and then a second "set origin" command.
const e026TwoDirectSrc = `package main

import "net/http"

// createDeal creates a deal and then sets its origin.
func (a *API) createDeal(w http.ResponseWriter, r *http.Request) {
	if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: r.PathValue("name")}); err != nil {
		a.fail(w, r, err)
		return
	}

	if err := a.sys.Dispatch(r.Context(), SetDealOriginCmd{DealID: "d1", Origin: r.PathValue("origin")}); err != nil {
		a.fail(w, r, err)
	}
}`

// e026ProcessLoopSrc is a process per iteration: the loop creates a deal per
// leg of the request and then links its contact, two commands that depend on
// each other, so the loop is no batch.
const e026ProcessLoopSrc = `package main

import (
	"net/http"
	"strings"
)

// importLegs creates a deal per leg of the request and links its contact.
func (a *API) importLegs(w http.ResponseWriter, r *http.Request) {
	for _, leg := range strings.Split(r.FormValue("legs"), ",") {
		name, contact, _ := strings.Cut(leg, ";")

		if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: name}); err != nil {
			a.fail(w, r, err)
			return
		}

		a.dispatch(w, r, LinkDealCmd{DealID: name, ContactID: contact})
	}
}`

// e026WrapperTwiceSrc reaches the system through the same-package dispatch
// wrapper twice, with different commands.
const e026WrapperTwiceSrc = `package main

import "net/http"

// createAndLinkDeal creates the contact and adds it to the deal.
func (a *API) createAndLinkDeal(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, CreateContactCmd{Email: r.PathValue("email")})
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}`

// e026SingleDispatchSrc is the plain command forwarder: parse, one
// dispatch, answer.
const e026SingleDispatchSrc = `package main

import "net/http"

// addContactToDeal sends one command.
func (a *API) addContactToDeal(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}`

// e026BatchLoopSrc is a batch loop: the handler dispatches one command per
// row of the request and nothing else.
const e026BatchLoopSrc = `package main

import (
	"net/http"
	"strings"
)

// importRows loops over the rows of the request and imports each one.
func (a *API) importRows(w http.ResponseWriter, r *http.Request) {
	for _, row := range strings.Split(r.FormValue("rows"), ",") {
		if err := a.sys.Dispatch(r.Context(), ImportRowCmd{Row: row}); err != nil {
			a.fail(w, r, err)
			return
		}
	}
}`

// e026SiblingBranchesSrc is the export shape: the handler picks one of three
// sibling helpers per request and each helper dispatches one command, so a
// request runs one branch and dispatches once.
const e026SiblingBranchesSrc = `package main

import "net/http"

// exportDeals starts the export in the format the request asks for.
func (a *API) exportDeals(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue("format") {
	case "csv":
		a.exportCSV(w, r)
	case "json":
		a.exportJSON(w, r)
	case "timesheet":
		a.exportTimesheet(w, r)
	}
}

// exportCSV starts a CSV export.
func (a *API) exportCSV(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, ExportDealsCmd{Format: "csv"})
}

// exportJSON starts a JSON export.
func (a *API) exportJSON(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, ExportDealsCmd{Format: "json"})
}

// exportTimesheet starts a timesheet export.
func (a *API) exportTimesheet(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, ExportDealsCmd{Format: "timesheet"})
}`

// e026IfElseOneEachSrc picks one of two commands: each branch of the if/else
// dispatches once, so a request dispatches once.
const e026IfElseOneEachSrc = `package main

import "net/http"

// renameOrLinkDeal renames the deal, or links a contact to it when the
// request carries one.
func (a *API) renameOrLinkDeal(w http.ResponseWriter, r *http.Request) {
	if contact := r.PathValue("contact"); contact != "" {
		a.dispatch(w, r, LinkDealCmd{DealID: r.PathValue("id"), ContactID: contact})
	} else {
		a.dispatch(w, r, RenameDealCmd{DealID: r.PathValue("id"), Name: r.PathValue("name")})
	}
}`

// e026BranchPlusOneSrc dispatches once inside an if and once after it: on
// the path where the condition holds, both run.
const e026BranchPlusOneSrc = `package main

import "net/http"

// linkThenImportDeal links the contact the request names, then imports the
// row either way.
func (a *API) linkThenImportDeal(w http.ResponseWriter, r *http.Request) {
	if contact := r.PathValue("contact"); contact != "" {
		a.dispatch(w, r, LinkDealCmd{DealID: r.PathValue("id"), ContactID: contact})
	}

	a.dispatch(w, r, ImportRowCmd{Row: r.PathValue("row")})
}`

// e026ProcessSrc is an application process: no handler parameters, so the
// three dispatches (in a loop, too) are none of E026's business.
const e026ProcessSrc = `package main

import "context"

// ImportDeals creates each deal, sets its origin and links the contact.
func (s *Sys) ImportDeals(ctx context.Context, rows []string) error {
	for _, row := range rows {
		if err := s.Dispatch(ctx, CreateDealCmd{Name: row}); err != nil {
			return err
		}

		if err := s.Dispatch(ctx, SetDealOriginCmd{DealID: row}); err != nil {
			return err
		}

		if err := s.Dispatch(ctx, LinkDealCmd{DealID: row, ContactID: "c1"}); err != nil {
			return err
		}
	}

	return nil
}`

// e026ProcessRouteSrc is the shape the suggestion prescribes: the handler
// parses the request and calls the application process once.
const e026ProcessRouteSrc = `package main

import (
	"net/http"
	"strings"
)

// importDealsThroughProcess parses the rows and hands them to the process.
func (a *API) importDealsThroughProcess(w http.ResponseWriter, r *http.Request) {
	if err := a.sys.ImportDeals(r.Context(), strings.Split(r.FormValue("rows"), ",")); err != nil {
		a.fail(w, r, err)
	}
}`

// e026LiteralSrc registers the handler as a closure: a top-level function
// literal with handler parameters.
const e026LiteralSrc = `package main

import "net/http"

// api is the application's API.
var api = &API{}

// createThenLinkDeal creates a deal and links a contact to it.
var createThenLinkDeal = func(w http.ResponseWriter, r *http.Request) {
	if err := api.sys.Dispatch(r.Context(), CreateDealCmd{Name: r.PathValue("name")}); err != nil {
		api.fail(w, r, err)
		return
	}

	if err := api.sys.Dispatch(r.Context(), LinkDealCmd{DealID: "d1", ContactID: "c1"}); err != nil {
		api.fail(w, r, err)
	}
}`

// e026ImportRowsSrc is the import shape: the handler loops over the rows
// of the request and dispatches up to four commands per row.
const e026ImportRowsSrc = `package main

import (
	"net/http"
	"strings"
)

// importDeals loops over the rows of the request and dispatches up to four
// commands per row.
func (a *API) importDeals(w http.ResponseWriter, r *http.Request) {
	for _, row := range strings.Split(r.FormValue("rows"), "\n") {
		name, rest, _ := strings.Cut(row, ";")
		origin, contact, _ := strings.Cut(rest, ";")

		if err := a.sys.Dispatch(r.Context(), CreateDealCmd{Name: name}); err != nil {
			a.fail(w, r, err)
			return
		}

		if origin != "" {
			a.dispatch(w, r, SetDealOriginCmd{DealID: name, Origin: origin})
		}

		if contact != "" {
			a.dispatch(w, r, LinkDealCmd{DealID: name, ContactID: contact})
		}

		a.dispatch(w, r, ImportRowCmd{Row: row})
	}
}`

// e026PatchLegsSrc is the PATCH shape: one dispatch before the leg loop
// and up to three commands per leg.
const e026PatchLegsSrc = `package main

import (
	"net/http"
	"strings"
)

// patchDeal renames the deal and then, per leg of the request, sets the
// origin, links a contact and imports the row.
func (a *API) patchDeal(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, RenameDealCmd{DealID: r.PathValue("id"), Name: r.PathValue("name")})

	for _, leg := range strings.Split(r.FormValue("legs"), ",") {
		a.dispatch(w, r, SetDealOriginCmd{DealID: leg, Origin: "import"})
		a.dispatch(w, r, LinkDealCmd{DealID: leg, ContactID: "c1"})
		a.dispatch(w, r, ImportRowCmd{Row: leg})
	}
}`
