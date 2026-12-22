package lintutil_test

// Application fixtures analysed by the write-path tests. They are minimal
// shapes in the style of a consumer application: a system facade whose
// accessor wraps metaengine.ExecuteTyped, a dispatch wrapper around
// Dispatch, and handlers that guard, copy, or merely forward.

// supportSrc declares the facade every handler fixture builds on.
const supportSrc = `package main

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
	ID string
}

// GetContact reads the contact projection (wraps metaengine.ExecuteTyped).
func (s *Sys) GetContact(ctx context.Context, id string) (*ContactView, error) {
	return metaengine.ExecuteTyped[ContactQuery, *ContactView](ctx, s.store, ContactQuery{ID: id})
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
`

// guardSrc is the guard shape: the read's error answers a refusal, and the
// dispatch goes through the one-hop wrapper.
const guardSrc = `package main

import (
	"net/http"

	errorfamily "test.example/stub/go-error-family/errorfamily"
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

// updateSrc is the read-modify-write shape: plain error propagation, then
// fields or the whole row copied into a command literal.
const updateSrc = `package main

import "context"

// UpdateContactCmd overwrites a contact's fields.
type UpdateContactCmd struct {
	Email string
}

// ReplaceDealCmd carries a whole deal state.
type ReplaceDealCmd struct {
	State *ContactView
}

// updateContact copies projection fields into a command.
func (a *API) updateContact(ctx context.Context) error {
	view, err := a.sys.GetContact(ctx, "c1")
	if err != nil {
		return err
	}

	return a.sys.Dispatch(ctx, UpdateContactCmd{Email: view.Email})
}

// replaceDeal copies the whole projection row into a command.
func (a *API) replaceDeal(ctx context.Context) error {
	view, err := a.sys.GetContact(ctx, "c1")
	if err != nil {
		return err
	}

	return a.sys.Dispatch(ctx, ReplaceDealCmd{State: view})
}
`

// accessorSrc chains three accessors: a handler reaches companyByID, which
// reaches FindCompanies, which calls system.Find (two hops).
const accessorSrc = `package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"test.example/stub/go-cqrs-lite/system"
)

// CompanyView is a projection row.
type CompanyView struct {
	ID    string
	Owner string
}

// FindCompanies lists the companies of an owner.
func FindCompanies(ctx context.Context, sys *system.System, owner string) ([]CompanyView, error) {
	return system.Find[CompanyView](ctx, sys, "companies", system.Where("owner", owner))
}

// companyByID returns the company with the given id, or an error.
func companyByID(ctx context.Context, sys *system.System, id string) (CompanyView, error) {
	companies, err := FindCompanies(ctx, sys, id)
	if err != nil {
		return CompanyView{}, err
	}

	for _, company := range companies {
		if company.ID == id {
			return company, nil
		}
	}

	return CompanyView{}, errors.New("company not found")
}

// showCompany renders a company: the read reaches the projection through
// two accessors.
func showCompany(w http.ResponseWriter, r *http.Request, sys *system.System) {
	company, err := companyByID(r.Context(), sys, "co1")
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	_ = json.NewEncoder(w).Encode(company)
}
`

// findArgsSrc shows a direct system.Find with one option and one with a
// spread.
const findArgsSrc = `package main

import (
	"context"

	"test.example/stub/go-cqrs-lite/system"
)

// TaskView is a projection row.
type TaskView struct {
	ID string
}

// recentTasks lists the ten most recent tasks.
func recentTasks(ctx context.Context, sys *system.System) ([]TaskView, error) {
	tasks, err := system.Find[TaskView](ctx, sys, "tasks", system.Limit(10))
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// allTasks lists every task; the options come from the caller.
func allTasks(ctx context.Context, sys *system.System, opts ...system.FindOption) ([]TaskView, error) {
	tasks, err := system.Find[TaskView](ctx, sys, "tasks", opts...)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}
`
