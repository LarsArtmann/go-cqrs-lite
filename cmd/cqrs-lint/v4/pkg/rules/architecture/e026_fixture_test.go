package architecture_test

// Application fixtures of the E026 tests, in the style of a consumer
// application: handlers that run a multi-command process (a create followed
// by a second command, a loop that dispatches per row, a loop that
// dispatches per leg), and the sanctioned shapes that stay silent. The
// facade (Sys, API, Dispatch, the dispatch wrapper, fail) is the E024 one.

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

// e026LoopSrc is a handler with a single dispatch site that sits inside a
// for statement.
const e026LoopSrc = `package main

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
