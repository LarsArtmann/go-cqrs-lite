package lintutil_test

// Fixtures of the query-dispatch tests. The framework's query package has
// a dispatcher with a Dispatch method too: a handler that runs a page and
// its total through it makes two calls named Dispatch, and neither hands a
// command over.

// stubQueryPkg mirrors the framework's query package: its import path ends
// in go-cqrs-lite/query, and its Dispatcher runs queries, which read.
const stubQueryPkg = `package query

import "context"

// Query is the interface every query input implements.
type Query interface {
	Type() string
}

// Dispatcher mirrors query.Dispatcher: it routes queries to their handlers.
type Dispatcher struct{}

// Dispatch runs a query and returns its result.
func (d *Dispatcher) Dispatch(ctx context.Context, query Query) (any, error) {
	return nil, nil
}`

// stubCommandPkg mirrors the framework's command package: its Dispatcher
// hands commands to the system.
const stubCommandPkg = `package command

import "context"

// Command is the interface every command implements.
type Command interface {
	Type() string
}

// Dispatcher mirrors command.Dispatcher: it routes commands to their handlers.
type Dispatcher struct{}

// Dispatch hands a command over.
func (d *Dispatcher) Dispatch(ctx context.Context, cmd Command) error {
	return nil
}`

// queryHandlerSrc holds the typed shapes: a read handler with a page and a
// total through the query dispatcher, a write handler on the same struct,
// and a helper whose only call is a query dispatch.
const queryHandlerSrc = `package main

import (
	"context"
	"net/http"

	"test.example/stub/go-cqrs-lite/command"
	"test.example/stub/go-cqrs-lite/query"
	"test.example/stub/go-cqrs-lite/system"
)

// ItemView is a projection row.
type ItemView struct {
	ID string
}

// ListItemsQuery lists the items matching a filter.
type ListItemsQuery struct {
	Filter string
}

// Type names the query.
func (ListItemsQuery) Type() string { return "item.ListItems" }

// CountItemsQuery counts the items matching a filter.
type CountItemsQuery struct {
	Filter string
}

// Type names the query.
func (CountItemsQuery) Type() string { return "item.CountItems" }

// AddItemCmd adds an item.
type AddItemCmd struct {
	ID string
}

// Type names the command.
func (AddItemCmd) Type() string { return "item.Add" }

// InventoryHandler serves the inventory endpoints.
type InventoryHandler struct {
	queryDisp *query.Dispatcher
	cmdDisp   *command.Dispatcher
	sys       *system.System
}

// ListItems answers a page and its total: two query dispatches, no
// dispatch site. The direct read only gives the function a write path.
func (h *InventoryHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	page, err := h.queryDisp.Dispatch(r.Context(), ListItemsQuery{Filter: "open"})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = page

	total, err := h.queryDisp.Dispatch(r.Context(), CountItemsQuery{Filter: "open"})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = total

	_, _ = system.Get[ItemView](r.Context(), h.sys, "items", "i1")
}

// AddItems hands two commands over: two dispatch sites.
func (h *InventoryHandler) AddItems(w http.ResponseWriter, r *http.Request) {
	if err := h.cmdDisp.Dispatch(r.Context(), AddItemCmd{ID: "i1"}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := h.cmdDisp.Dispatch(r.Context(), AddItemCmd{ID: "i2"}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// itemPage runs the page query: its only call is a query dispatch, so it
// is no wrapper.
func itemPage(ctx context.Context, q *query.Dispatcher, filter string) (any, error) {
	return q.Dispatch(ctx, ListItemsQuery{Filter: filter})
}

// ShowItems calls itemPage twice: no dispatch site either.
func (h *InventoryHandler) ShowItems(w http.ResponseWriter, r *http.Request) {
	page, err := itemPage(r.Context(), h.queryDisp, "open")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = page

	total, err := itemPage(r.Context(), h.queryDisp, "closed")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = total

	_, _ = system.Get[ItemView](r.Context(), h.sys, "items", "i1")
}`

// queryUntypedSrc is analysed without type information: only the names of
// the receivers tell the query dispatcher from the command dispatcher.
const queryUntypedSrc = `package main

import (
	"context"
	"net/http"
)

// Dispatcher hands queries and commands over.
type Dispatcher struct{}

// Dispatch runs a query or hands a command over.
func (d *Dispatcher) Dispatch(ctx context.Context, input any) (any, error) {
	return nil, nil
}

// The dispatchers of the application.
var (
	qryDisp *Dispatcher
	cmdDisp *Dispatcher
)

// ListItemsQuery lists the items matching a filter.
type ListItemsQuery struct {
	Filter string
}

// AddItemCmd adds an item.
type AddItemCmd struct {
	ID string
}

// InventoryHandler serves the inventory endpoints.
type InventoryHandler struct{}

// ListItems runs a page and its total through qryDisp: no dispatch site.
func (h *InventoryHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	page, err := qryDisp.Dispatch(r.Context(), ListItemsQuery{Filter: "open"})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = page

	total, err := qryDisp.Dispatch(r.Context(), ListItemsQuery{Filter: "closed"})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = total
}

// AddItems hands two commands over through cmdDisp: two dispatch sites.
func (h *InventoryHandler) AddItems(w http.ResponseWriter, r *http.Request) {
	if err := cmdDisp.Dispatch(r.Context(), AddItemCmd{ID: "i1"}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := cmdDisp.Dispatch(r.Context(), AddItemCmd{ID: "i2"}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// itemPage runs the page query through qryDisp: no wrapper.
func itemPage(ctx context.Context, qryDisp *Dispatcher, filter string) (any, error) {
	return qryDisp.Dispatch(ctx, ListItemsQuery{Filter: filter})
}

// ShowItems calls itemPage twice: no dispatch site either.
func (h *InventoryHandler) ShowItems(w http.ResponseWriter, r *http.Request) {
	page, err := itemPage(r.Context(), qryDisp, "open")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = page

	total, err := itemPage(r.Context(), qryDisp, "closed")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = total
}`
