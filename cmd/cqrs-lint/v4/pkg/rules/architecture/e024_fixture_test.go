package architecture_test

// Fixtures of the E024 tests, in the style of a consumer application: the
// stub packages, a system facade whose accessors wrap
// metaengine.ExecuteTyped, a dispatch wrapper, and the handlers that guard,
// scan, or merely forward.

// Stub packages of the typed fixtures. Each import path contains the
// fragment its qualifier check matches on ("go-cqrs-lite/system",
// "go-cqrs-lite/metaengine", "go-error-family").

const e024SystemStub = `package system

import "context"

// System mirrors the system handle the read functions take.
type System struct{}

// Get mirrors system.Get: a point lookup on a Lookup projection.
func Get[R any](ctx context.Context, sys *System, name, key string) (R, error) {
	var zero R

	return zero, nil
}
`

const e024MetaengineStub = `package metaengine

import "context"

// Store mirrors the metaengine store handle.
type Store struct{}

// ExecuteTyped mirrors metaengine.ExecuteTyped: the typed query execution.
func ExecuteTyped[Q any, R any](ctx context.Context, store *Store, input Q) (R, error) {
	var zero R

	return zero, nil
}
`

const e024ErrorFamilyStub = `package errorfamily

// Error mirrors the go-error-family error type.
type Error struct{}

// Error implements error.
func (e *Error) Error() string { return "stub error" }

// NewConflict mirrors errorfamily.NewConflict.
func NewConflict(code, message string) *Error { return &Error{} }

// NewRejection mirrors errorfamily.NewRejection.
func NewRejection(code, message string) *Error { return &Error{} }
`

// e024SupportSrc declares the facade every handler fixture builds on: a
// system with read accessors and Dispatch, and an API with a refusal
// helper and a dispatch wrapper.
const e024SupportSrc = `package main

import (
	"context"
	"net/http"

	"test.example/stub/go-cqrs-lite/metaengine"
)

// Sys is the application's system facade.
type Sys struct {
	store *metaengine.Store
}

// ContactView is a projection row.
type ContactView struct {
	ID     string
	DealID string
	Email  string
}

// ContactQuery is the query input of the contact projection.
type ContactQuery struct {
	ID      string
	OwnerID string
}

// GetContact reads the contact projection (wraps metaengine.ExecuteTyped).
func (s *Sys) GetContact(ctx context.Context, id string) (*ContactView, error) {
	return metaengine.ExecuteTyped[ContactQuery, *ContactView](ctx, s.store, ContactQuery{ID: id})
}

// FindContacts lists the contacts of an owner (wraps metaengine.ExecuteTyped).
func (s *Sys) FindContacts(ctx context.Context, ownerID string) ([]ContactView, error) {
	return metaengine.ExecuteTyped[ContactQuery, []ContactView](ctx, s.store, ContactQuery{OwnerID: ownerID})
}

// Dispatch hands a command to the system.
func (s *Sys) Dispatch(ctx context.Context, cmd any) error {
	return nil
}

// API serves the deal endpoints.
type API struct {
	sys *Sys
}

// fail answers the request with a conflict status.
func (a *API) fail(w http.ResponseWriter, r *http.Request, err error) {
	http.Error(w, err.Error(), http.StatusConflict)
}

// dispatch sends a command and answers with the error when it fails.
func (a *API) dispatch(w http.ResponseWriter, r *http.Request, cmd any) {
	if err := a.sys.Dispatch(r.Context(), cmd); err != nil {
		a.fail(w, r, err)
	}
}

// DealAddContactCmd adds a contact to a deal.
type DealAddContactCmd struct {
	DealID    string
	ContactID string
}

// CreateContactCmd creates a contact.
type CreateContactCmd struct {
	Email string
}
`

// e024GuardSrc is the handler guard: the read's error answers a refusal,
// then the command goes out.
const e024GuardSrc = `package main

import (
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// addContact refuses with a conflict when the contact is missing.
func (a *API) addContact(w http.ResponseWriter, r *http.Request) {
	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	_ = contact
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}
`

// e024ScanSrc is the uniqueness scan: the handler ranges over the rows and
// refuses on a matching email before it dispatches.
const e024ScanSrc = `package main

import (
	"net/http"
	"strings"

	"test.example/stub/go-error-family/errorfamily"
)

// createContact refuses when a contact with the same email already exists.
func (a *API) createContact(w http.ResponseWriter, r *http.Request) {
	email := r.PathValue("email")

	existing, err := a.sys.FindContacts(r.Context(), "co1")
	if err != nil {
		return
	}

	for _, c := range existing {
		if strings.EqualFold(c.Email, email) {
			a.fail(w, r, errorfamily.NewConflict("contact.duplicate", "contact already exists"))
			return
		}
	}

	a.sys.Dispatch(r.Context(), CreateContactCmd{Email: email})
}
`

// e024ScanBreakSrc is the uniqueness scan in its break form: the loop only
// marks the match, and the refusal follows it. The read's result never
// selects between refusing and continuing by itself, so only the scan
// shape can report it.
const e024ScanBreakSrc = `package main

import (
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// createContactOnce refuses when the email is taken.
func (a *API) createContactOnce(w http.ResponseWriter, r *http.Request) {
	email := r.PathValue("email")
	taken := false

	existing, err := a.sys.FindContacts(r.Context(), "co1")
	if err != nil {
		return
	}

	for _, c := range existing {
		if c.Email == email {
			taken = true
			break
		}
	}

	if taken {
		a.fail(w, r, errorfamily.NewConflict("contact.duplicate", "contact already exists"))
		return
	}

	a.sys.Dispatch(r.Context(), CreateContactCmd{Email: email})
}
`

// e024PropagateSrc propagates the read's error plainly and copies a field
// of the row into the command: another rule's shape.
const e024PropagateSrc = `package main

import "context"

// copyContact copies projection fields into a command.
func (a *API) copyContact(ctx context.Context) error {
	view, err := a.sys.GetContact(ctx, "c1")
	if err != nil {
		return err
	}

	return a.sys.Dispatch(ctx, CreateContactCmd{Email: view.Email})
}
`

// e024ReadAfterDispatchSrc dispatches first and guards a later read.
const e024ReadAfterDispatchSrc = `package main

import (
	"encoding/json"
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// addThenShow dispatches first and reads the projection afterwards.
func (a *API) addThenShow(w http.ResponseWriter, r *http.Request) {
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})

	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	_ = json.NewEncoder(w).Encode(contact)
}
`

// e024JournalSrc decides through a journal fold: the accessor reaches a
// read API, but its name marks the fold, so the guard is sanctioned.
const e024JournalSrc = `package main

import (
	"context"
	"net/http"

	"test.example/stub/go-cqrs-lite/system"
	"test.example/stub/go-error-family/errorfamily"
)

// DealState is the folded state of a deal.
type DealState struct {
	Closed bool
}

// DealStateFromJournal loads the deal's state from its journal.
func DealStateFromJournal(ctx context.Context, sys *system.System, id string) (*DealState, error) {
	return system.Get[*DealState](ctx, sys, "deals", id)
}

// addFromState refuses when the folded state is closed, then dispatches.
func (a *API) addFromState(w http.ResponseWriter, r *http.Request, sys *system.System) {
	state, err := DealStateFromJournal(r.Context(), sys, "d1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.missing", "deal not found"))
		return
	}

	if state.Closed {
		a.fail(w, r, errorfamily.NewRejection("deal.closed", "deal is closed"))
		return
	}

	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}
`

// e024ShowSrc is a GET handler: it guards on the read but dispatches nothing.
const e024ShowSrc = `package main

import (
	"encoding/json"
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// showContact checks existence before rendering; nothing is dispatched.
func (a *API) showContact(w http.ResponseWriter, r *http.Request) {
	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	_ = json.NewEncoder(w).Encode(contact)
}
`

// e024TwoGuardsSrc guards two projections before dispatching once.
const e024TwoGuardsSrc = `package main

import (
	"net/http"

	"test.example/stub/go-error-family/errorfamily"
)

// addBoth guards two projections before dispatching once.
func (a *API) addBoth(w http.ResponseWriter, r *http.Request) {
	contact, err := a.sys.GetContact(r.Context(), "c1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("deal.contact_missing", "contact not found"))
		return
	}

	owner, err := a.sys.FindContacts(r.Context(), "co1")
	if err != nil {
		a.fail(w, r, errorfamily.NewConflict("contact.owner_missing", "owner not found"))
		return
	}

	_, _ = contact, owner
	a.dispatch(w, r, DealAddContactCmd{DealID: "d1", ContactID: "c1"})
}
`
