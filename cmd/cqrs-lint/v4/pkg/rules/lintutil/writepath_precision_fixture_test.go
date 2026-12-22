package lintutil_test

// Fixtures of the precision tests: the shapes that a resolution by bare name
// mistook for projection reads. Every package a handler calls into is a
// package of the typed module with an import path of its own, so a key
// carries that path and nothing else.

// accessorPkgA declares a function New that reads a projection.
const accessorPkgA = `package a

import (
	"context"

	"test.example/stub/go-cqrs-lite/system"
)

// Thing is a projection row.
type Thing struct {
	ID string
}

// New builds a Thing from the thing projection.
func New(ctx context.Context, sys *system.System, id string) (Thing, error) {
	return system.Get[Thing](ctx, sys, "things", id)
}
`

// constructorPkgB declares a plain constructor of the same name.
const constructorPkgB = `package b

// Thing is a domain value.
type Thing struct {
	ID string
}

// New constructs a Thing; it touches no projection.
func New(id string) Thing {
	return Thing{ID: id}
}
`

// decoyPkg declares projection readers under names that other packages
// use for constructors, hand-overs, journal loads, parsers and folds.
const decoyPkg = `package decoy

import (
	"context"

	"test.example/stub/go-cqrs-lite/system"
)

// View is a projection row.
type View struct {
	ID string
}

// DealState is the folded state of a deal.
type DealState struct {
	Closed bool
}

// Dispatch reads the outbox projection and routes the rows.
func Dispatch(ctx context.Context, sys *system.System) ([]View, error) {
	return system.Find[View](ctx, sys, "outbox")
}

// Load reads the deals projection.
func Load(ctx context.Context, sys *system.System, id string) (*View, error) {
	return system.Get[*View](ctx, sys, "deals", id)
}

// New reads a view and wraps it.
func New(ctx context.Context, sys *system.System, id string) (*View, error) {
	return system.Get[*View](ctx, sys, "views", id)
}

// ParseVerdict reads the verdict projection.
func ParseVerdict(ctx context.Context, sys *system.System, id string) (*DealState, error) {
	return system.Get[*DealState](ctx, sys, "verdicts", id)
}

// dealState reads the deal state from a projection.
func dealState(ctx context.Context, sys *system.System, id string) (*DealState, error) {
	return system.Get[*DealState](ctx, sys, "deal_states", id)
}
`

// assembleSrc calls both constructors of the same name from a third
// package, then dispatches.
const assembleSrc = `package main

import (
	"context"

	"test.example/pkg/a"
	"test.example/pkg/b"
	"test.example/stub/go-cqrs-lite/system"
)

// assemble reads a thing through package a's accessor, builds one with
// package b's constructor, and dispatches.
func (api *API) assemble(ctx context.Context, sys *system.System) error {
	thing, err := a.New(ctx, sys, "t1")
	if err != nil {
		return err
	}

	other := b.New("t2")

	return api.sys.Dispatch(ctx, DealAddContactCmd{DealID: thing.ID, ContactID: other.ID})
}
`

// handOverSrc holds the calls that share their names with the decoys: a
// dispatch through a facade, a journal fold, a pure parser, and a read
// through an interface next to a cache method of the accessor's name.
const handOverSrc = `package main

import (
	"context"
	"errors"
)

// EventStore mirrors the event store handle.
type EventStore struct{}

// Load mirrors the journal load of one stream.
func (e *EventStore) Load(ctx context.Context, id string) ([]string, error) {
	return nil, nil
}

// System exposes the event store.
type System struct {
	events *EventStore
}

// EventStore returns the store the journal folds read.
func (s *System) EventStore() *EventStore {
	return s.events
}

// Dispatcher hands commands to the engine.
type Dispatcher struct{}

// Dispatch hands a command over and reads nothing.
func (d *Dispatcher) Dispatch(ctx context.Context, cmd any) error {
	return nil
}

// facade fronts the dispatcher.
type facade struct {
	engine *Dispatcher
}

// Dispatch hands a command over and reads nothing.
func (f *facade) Dispatch(ctx context.Context, cmd any) error {
	return f.engine.Dispatch(ctx, cmd)
}

// RenameDealCmd renames a deal.
type RenameDealCmd struct {
	Name string
}

// Contacts reads contacts.
type Contacts interface {
	GetContact(ctx context.Context, id string) (*ContactView, error)
}

// Cache keeps contact rows in memory.
type Cache struct {
	rows map[string]*ContactView
}

// GetContact returns a cached row; it touches no projection.
func (c *Cache) GetContact(_ context.Context, id string) (*ContactView, error) {
	return c.rows[id], nil
}

// dealState folds the deal's journal: the sanctioned way to decide.
func dealState(ctx context.Context, sys *System, id string) (int, error) {
	events, err := sys.EventStore().Load(ctx, id)
	if err != nil {
		return 0, err
	}

	state := 0

	for _, event := range events {
		state += len(event)
	}

	return state, nil
}

// ParseVerdict parses a verdict line; it touches no projection.
func ParseVerdict(line string) (int, error) {
	return len(line), nil
}

// handOver dispatches through the facade: a hand-over, not a read.
func handOver(ctx context.Context, sys *facade, cmd RenameDealCmd) error {
	return sys.Dispatch(ctx, cmd)
}

// renameDeal decides from the journal, then dispatches.
func renameDeal(ctx context.Context, sys *System, engine *Dispatcher) error {
	state, err := dealState(ctx, sys, "d1")
	if err != nil {
		return errors.New("deal not found")
	}

	if state == 0 {
		return errors.New("deal has no events")
	}

	return engine.Dispatch(ctx, RenameDealCmd{Name: "renamed"})
}

// parseThenDispatch decides from a parsed line, then dispatches.
func parseThenDispatch(ctx context.Context, engine *Dispatcher, line string) error {
	verdict, err := ParseVerdict(line)
	if err != nil {
		return err
	}

	if verdict == 0 {
		return errors.New("empty verdict")
	}

	return engine.Dispatch(ctx, RenameDealCmd{Name: line})
}

// readThrough reads through the interface, unless the cache has the row.
func readThrough(ctx context.Context, contacts Contacts, cache *Cache) error {
	cached, err := cache.GetContact(ctx, "c1")
	if err != nil {
		return err
	}

	if cached != nil {
		return nil
	}

	_, err = contacts.GetContact(ctx, "c1")

	return err
}
`

// checkedSrc is the stronger hand-over: a facade whose Dispatch reads a
// projection before it hands the command over.
const checkedSrc = `package main

import (
	"context"

	"test.example/pkg/decoy"
	"test.example/stub/go-cqrs-lite/system"
)

// checked fronts the dispatcher and consults a projection first.
type checked struct {
	engine *Dispatcher
	sys    *system.System
}

// Dispatch reads the deals projection, then hands the command over: an
// accessor and a wrapper at once.
func (c *checked) Dispatch(ctx context.Context, cmd any) error {
	if _, err := decoy.Load(ctx, c.sys, "d1"); err != nil {
		return err
	}

	return c.engine.Dispatch(ctx, cmd)
}

// handOverChecked dispatches through the checking facade: the projection
// read is the facade's, and the call itself is never a read site.
func handOverChecked(ctx context.Context, sys *checked, cmd RenameDealCmd) error {
	return sys.Dispatch(ctx, cmd)
}
`

// untypedSrc is analysed without type information: the deals value is an
// interface, so neither of its methods can be placed without the checker.
const untypedSrc = `package main

import (
	"context"

	"test.example/stub/go-cqrs-lite/metaengine"
)

// ContactView is a projection row.
type ContactView struct {
	ID string
}

// ContactQuery is the query input of the contact projection.
type ContactQuery struct {
	ID string
}

// Sys is the application's system facade.
type Sys struct {
	store *metaengine.Store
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

// dispatch sends a command through the facade.
func (a *API) dispatch(ctx context.Context, cmd any) error {
	return a.sys.Dispatch(ctx, cmd)
}

// DealAddContactCmd adds a contact to a deal.
type DealAddContactCmd struct {
	ContactID string
}

// Deals is anything that builds, reads and commands deals.
type Deals interface {
	New(id string) *ContactView
	GetContact(ctx context.Context, id string) (*ContactView, error)
	Dispatch(ctx context.Context, cmd any) error
}

// handOverDeals hands a command to the deals value: a hand-over, never a
// read, though a same-named function elsewhere reads a projection.
func handOverDeals(ctx context.Context, deals Deals, cmd DealAddContactCmd) error {
	return deals.Dispatch(ctx, cmd)
}

// importDeal builds a contact and reads one through the deals value.
func importDeal(ctx context.Context, deals Deals, api *API) error {
	contact := deals.New("c1")
	_, err := deals.GetContact(ctx, "c1")
	if err != nil {
		return err
	}

	return api.dispatch(ctx, DealAddContactCmd{ContactID: contact.ID})
}
`

// precisionSources is the typed module of the precision tests.
func precisionSources() map[string]string {
	return map[string]string{
		"sys.go":             supportSrc,
		"assemble.go":        assembleSrc,
		"handover.go":        handOverSrc,
		"checked.go":         checkedSrc,
		"pkg/a/a.go":         accessorPkgA,
		"pkg/b/b.go":         constructorPkgB,
		"pkg/decoy/decoy.go": decoyPkg,
	}
}
