package lintutil_test

// More application fixtures: the loop, the negatives, the wrapper hops,
// the value-guard variants, the direct dispatch surfaces, and the handler
// parameter pair.

const loopSrc = `package main

import "net/http"

// importContacts adds every listed contact to the deal.
func (a *API) importContacts(w http.ResponseWriter, r *http.Request) {
	for _, id := range []string{"c1", "c2"} {
		a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: id})
	}
}
`

// negativesSrc holds the shapes that must not be over-reported: a read
// after the dispatch, an encoder-only read, a method named Execute on a
// non-metaengine receiver, and a function touching no projection.
const negativesSrc = `package main

import (
	"context"
	"encoding/json"
	"net/http"
)

// addThenShow dispatches first and reads the projection afterwards.
func (a *API) addThenShow(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})

	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		return
	}

	_ = json.NewEncoder(w).Encode(contact)
}

// runner executes background jobs.
type runner struct{}

// Execute runs a job; the name collides with the dispatch surface.
func (r *runner) Execute(ctx context.Context, job string) error {
	return nil
}

// runJob delegates to the runner: neither a read nor a dispatch.
func (a *API) runJob(ctx context.Context) error {
	jobs := &runner{}

	return jobs.Execute(ctx, "import")
}

// health answers with 200 and touches no projection.
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
`

// wrapperSrc chains four functions below the dispatch wrapper: calls up to
// two wrapper hops below the dispatcher are dispatch sites, deeper ones
// are not.
const wrapperSrc = `package main

import "net/http"

// send is one call away from the function that dispatches.
func (a *API) send(w http.ResponseWriter, r *http.Request, cmd any) {
	a.dispatch(w, r, cmd)
}

// submit is two calls away from the dispatch.
func (a *API) submit(w http.ResponseWriter, r *http.Request) {
	a.send(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}

// forward is three calls away: submit still counts as a wrapper for it.
func (a *API) forward(w http.ResponseWriter, r *http.Request) {
	a.submit(w, r)
}

// outermost is four calls away: forward is no wrapper, nothing is reached.
func (a *API) outermost(w http.ResponseWriter, r *http.Request) {
	a.forward(w, r)
}

// forwardPlain is a plain function one call away from the dispatch.
func forwardPlain(w http.ResponseWriter, r *http.Request, cmd any) {
	api := &API{sys: &Sys{}}
	api.dispatch(w, r, cmd)
}

// usePlain reaches the dispatch through the plain function wrapper.
func usePlain(w http.ResponseWriter, r *http.Request) {
	forwardPlain(w, r, DealAddContactCmd{})
}
`

// guardVariantsSrc guards on the read's value (a nil row, an empty scan)
// and then builds the command from the read.
const guardVariantsSrc = `package main

import (
	"net/http"

	errorfamily "test.example/stub/go-error-family/errorfamily"
	"test.example/stub/go-cqrs-lite/system"
)

// ensureContact refuses when the contact row is missing, then builds the
// command from the row.
func (a *API) ensureContact(w http.ResponseWriter, r *http.Request) {
	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		return
	}

	if contact == nil {
		http.Error(w, "contact missing", http.StatusNotFound)

		return
	}

	a.dispatch(w, r, DealAddContactCmd{DealID: contact.DealID, ContactID: contact.ID})
}

// pickContact refuses when the projection has no rows.
func pickContact(w http.ResponseWriter, r *http.Request, sys *system.System) {
	rows, err := system.Find[ContactView](r.Context(), sys, "contacts")
	if err != nil {
		return
	}

	if len(rows) == 0 {
		errorfamily.NewRejection("contact.none", "no contact")

		return
	}

	api := &API{sys: &Sys{}}
	api.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: rows[0].ID})
}
`

// directSrc shows every direct dispatch surface, including Execute off the
// metaengine qualifier.
const directSrc = `package main

import (
	"context"

	"test.example/stub/go-cqrs-lite/metaengine"
)

// bus exposes the dispatch surfaces under their bare names.
type bus struct{}

// DispatchTyped hands a typed command to the system.
func (b *bus) DispatchTyped(ctx context.Context, cmd any) error { return nil }

// ExecuteCommand hands a command to the system.
func (b *bus) ExecuteCommand(ctx context.Context, cmd any) error { return nil }

// fanout reaches every direct dispatch surface.
func fanout(ctx context.Context, store *metaengine.Store, commands *bus) error {
	if err := commands.DispatchTyped(ctx, DealAddContactCmd{}); err != nil {
		return err
	}

	if err := commands.ExecuteCommand(ctx, DealAddContactCmd{}); err != nil {
		return err
	}

	_, _ = metaengine.Execute(ctx, store, ContactQuery{})

	return nil
}
`

// handlerSrc contrasts the net/http parameter pair with a plain context.
const handlerSrc = `package main

import (
	"context"
	"net/http"
)

// lookupPlain has a context parameter only.
func (a *API) lookupPlain(ctx context.Context) error {
	return a.sys.Dispatch(ctx, DealAddContactCmd{})
}

// lookupHandler has the net/http parameter pair.
func (a *API) lookupHandler(w http.ResponseWriter, r *http.Request) {
	_ = a.sys.Dispatch(r.Context(), DealAddContactCmd{})
}
`

// literalSrc declares a handler as a package-level function literal and
// another one as a closure inside a method (which is not walked).
const literalSrc = `package main

import "net/http"

// routes maps paths to handlers declared as function literals.
var routes = map[string]http.HandlerFunc{
	"/contacts": func(w http.ResponseWriter, r *http.Request) {
		sys := &Sys{}
		contact, err := sys.GetContact(r.Context(), "c1")
		if err != nil {
			return
		}

		_ = contact
	},
}

// register mounts a closure: a closure inside a method is not walked.
func (a *API) register(mux *http.ServeMux) {
	mux.HandleFunc("/deals", func(w http.ResponseWriter, r *http.Request) {
		a.dispatch(w, r, DealAddContactCmd{})
	})
}
`
