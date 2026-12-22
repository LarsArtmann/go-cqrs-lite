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
