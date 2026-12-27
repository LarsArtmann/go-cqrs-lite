package correctness_test

import (
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/correctness"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// c047EventPkg is the typed event stub of the C047 fixtures: the stored
// event a decider fold takes as its second parameter, and the typed payload
// decode the folds read their payload from.
const c047EventPkg = `package event

// Type mirrors the real event-type string.
type Type string

// Event mirrors the stored event a decider fold takes as its second parameter.
type Event struct{ eventType Type }

// Type returns the event's type string.
func (e Event) Type() Type { return e.eventType }

// DecodePayloadAuto mirrors the real typed payload decode.
func DecodePayloadAuto[T any](evt Event) (T, error) {
	var zero T

	return zero, nil
}
`

// c047DeciderPkg mirrors the real decider shape, so the inline Apply
// literal fixture registers its fold the way production code does.
const c047DeciderPkg = `package decider

import "test.example/stub/go-cqrs-lite/event"

// Decider mirrors the real generic decider shape.
type Decider[State any] struct {
	Initial State
	Apply   func(state State, evt event.Event) (State, error)
}
`

// c047RecordPkg mirrors the record an OnRecord fold receives first.
const c047RecordPkg = `package record

// Record mirrors the real record the OnRecord folds receive.
type Record struct{ Type string }
`

// c047MetaenginePkg mirrors the metaengine declaration shapes the fold
// arms of these fixtures use: a generic Query and the arm constructors
// with the handler last.
const c047MetaenginePkg = `package metaengine

// Query mirrors the real generic declaration shape.
func Query[Q any, R any](name string, args ...any) QueryDecl[Q, R] {
	return QueryDecl[Q, R]{}
}

// QueryDecl mirrors the real declaration handle.
type QueryDecl[Q any, R any] struct{}

// Fold mirrors the real arm handle.
type Fold struct{}

// On mirrors the real fold arm constructor (handler last).
func On[E any](sample E, handler any) Fold { return Fold{} }

// OnRecord mirrors the real record arm constructor (handler last).
func OnRecord[E any](sample E, handler any) Fold { return Fold{} }
`

// c047TypesFile declares the state and the payload the decider fixtures
// fold: slice, map and pointer fields are what an aliasing fold shares,
// the string, struct and array fields are copied by value.
const c047TypesFile = `package main

// State is the folded state.
type State struct {
	Items []string
	Tags  []string
	Meta  map[string]string
	Child *Child
	Name  string
	Info  Child
	Raw   [2]byte
}

// Child is a struct the state holds by value or by pointer.
type Child struct{ Label string }

// Payload is the event payload the decider folds decode.
type Payload struct {
	Tags  []string
	Meta  map[string]string
	Child *Child
	Name  string
	Info  Child
	Raw   [2]byte
}

// Domain hosts a method-based decider fold.
type Domain struct{}
`

// c047PointerGrowFold is the shape 1 positive: a pointer state whose slice
// field grows in place.
const c047PointerGrowFold = `package main

import "test.example/stub/go-cqrs-lite/event"

// Fold grows the pointer state's slice field in place.
func Fold(s *State, evt event.Event) (*State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return nil, err
	}

	s.Items = append(s.Items, p.Name)

	return s, nil
}
`

// c047FreshSliceFold builds a new slice or map before every store.
const c047FreshSliceFold = `package main

import (
	"maps"
	"slices"

	"test.example/stub/go-cqrs-lite/event"
)

// Fold grows copies and stores clones only.
func Fold(s *State, evt event.Event) (*State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return nil, err
	}

	s.Items = append(s.Items[:0:0], s.Items...)
	s.Items = append(s.Items, p.Name)
	s.Tags = append([]string(nil), p.Tags...)
	s.Tags = append(slices.Clone(p.Tags), p.Name)
	s.Meta = maps.Clone(p.Meta)

	return s, nil
}
`

// c047ValueGrowFold takes the state by value (a plain function, and a
// method with a value receiver): the same append is no pointer-state growth.
const c047ValueGrowFold = `package main

import "test.example/stub/go-cqrs-lite/event"

// Fold takes the state by value.
func Fold(s State, evt event.Event) (State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return State{}, err
	}

	s.Items = append(s.Items, p.Name)

	return s, nil
}

// Apply is a method fold with a value receiver and a value state.
func (d Domain) Apply(s State, evt event.Event) (State, error) {
	next := s
	next.Items = append(next.Items, "x")

	return next, nil
}
`

// c047PayloadSliceFold stores the decoded payload's slice field as is.
const c047PayloadSliceFold = `package main

import "test.example/stub/go-cqrs-lite/event"

// Fold stores the payload's Tags slice without a copy.
func Fold(s *State, evt event.Event) (*State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return nil, err
	}

	s.Tags = p.Tags

	return s, nil
}
`

// c047PayloadAliasFold reaches the payload and the state through locals.
const c047PayloadAliasFold = `package main

import "test.example/stub/go-cqrs-lite/event"

// Fold copies the payload slice and the state into locals first.
func Fold(s State, evt event.Event) (State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return State{}, err
	}

	next := s
	tags := p.Tags
	next.Tags = tags

	return next, nil
}
`

// c047MetaengineStoreFile stores a field of the event in the previous
// state of an OnRecord fold, and in the previous state of an On fold.
const c047MetaengineStoreFile = `package main

import (
	"test.example/stub/go-cqrs-lite/metaengine"
	"test.example/stub/go-cqrs-lite/record"
)

// Input is the query input.
type Input struct{ ID string }

// Tagged is the event the folds listen to.
type Tagged struct{ Tags []string }

// TagQuery stores the event's Tags slice in the previous state.
var TagQuery = metaengine.Query[Input, State]("tags",
	metaengine.OnRecord(Tagged{}, func(_ record.Record, e Tagged, prev State) State {
		prev.Tags = e.Tags

		return prev
	}),
)
`

// c047MetaengineOnFile is the On variant of the stored payload field.
const c047MetaengineOnFile = `package main

import "test.example/stub/go-cqrs-lite/metaengine"

// Input is the query input.
type Input struct{ ID string }

// Tagged is the event the fold listens to.
type Tagged struct{ Tags []string }

// TagQuery stores the event's Tags slice in the previous state.
var TagQuery = metaengine.Query[Input, State]("tags",
	metaengine.On(Tagged{}, func(e Tagged, prev State) State {
		prev.Tags = e.Tags

		return prev
	}),
)
`

// c047ClonedPayloadFold copies the payload before storing it.
const c047ClonedPayloadFold = `package main

import (
	"maps"
	"slices"

	"test.example/stub/go-cqrs-lite/event"
)

// Fold stores clones and copies of the payload only.
func Fold(s *State, evt event.Event) (*State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return nil, err
	}

	s.Tags = slices.Clone(p.Tags)
	s.Meta = maps.Clone(p.Meta)
	s.Child = &Child{Label: p.Child.Label}
	tags := make([]string, 0, len(p.Tags))
	for _, tag := range p.Tags {
		tags = append(tags, tag)
	}
	s.Tags = tags

	return s, nil
}
`

// c047PayloadMapFold stores the decoded payload's map field as is.
const c047PayloadMapFold = `package main

import "test.example/stub/go-cqrs-lite/event"

// Fold stores the payload's Meta map without a copy.
func Fold(s *State, evt event.Event) (*State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return nil, err
	}

	s.Meta = p.Meta

	return s, nil
}
`

// c047PayloadPointerFold stores the decoded payload's struct pointer as is.
const c047PayloadPointerFold = `package main

import "test.example/stub/go-cqrs-lite/event"

// Fold stores the payload's Child pointer without a copy.
func Fold(s *State, evt event.Event) (*State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return nil, err
	}

	s.Child = p.Child

	return s, nil
}
`

// c047ValuePayloadFold stores value-typed payload fields only: a string,
// a struct by value and an array are copies.
const c047ValuePayloadFold = `package main

import "test.example/stub/go-cqrs-lite/event"

// Fold stores value-typed payload fields only.
func Fold(s *State, evt event.Event) (*State, error) {
	p, err := event.DecodePayloadAuto[Payload](evt)
	if err != nil {
		return nil, err
	}

	s.Name = p.Name
	s.Info = p.Info
	s.Raw = p.Raw

	return s, nil
}
`

// c047NonFoldFile carries the offending code outside a fold: a plain
// helper, a function with the fold arity but no event parameter, and a
// clean fold beside them.
const c047NonFoldFile = `package main

import "test.example/stub/go-cqrs-lite/event"

// grow is not a fold: no event parameter, no state result.
func grow(s *State, p Payload) {
	s.Items = append(s.Items, p.Name)
	s.Tags = p.Tags
	s.Meta = p.Meta
	s.Child = p.Child
}

// refresh has the fold arity but no event parameter, so it is no decider.
func refresh(s *State, p Payload) (State, error) {
	s.Items = append(s.Items, p.Name)

	return *s, nil
}

// Fold is a clean fold; the offending code above lives outside it.
func Fold(s *State, evt event.Event) (*State, error) {
	return s, nil
}
`

// c047MetaenginePointerFile grows the pointer state an OnRecord fold
// receives as its previous state.
const c047MetaenginePointerFile = `package main

import (
	"test.example/stub/go-cqrs-lite/metaengine"
	"test.example/stub/go-cqrs-lite/record"
)

// Input is the query input.
type Input struct{ ID string }

// ItemAdded is the event the fold listens to.
type ItemAdded struct{ Name string }

// BoardQuery grows the pointer state the OnRecord fold receives.
var BoardQuery = metaengine.Query[Input, *State]("board",
	metaengine.OnRecord(ItemAdded{}, func(_ record.Record, e ItemAdded, prev *State) *State {
		prev.Items = append(prev.Items, e.Name)

		return prev
	}),
)
`

// c047ApplyLiteralFile registers the fold as an inline Apply literal.
const c047ApplyLiteralFile = `package main

import (
	"test.example/stub/go-cqrs-lite/decider"
	"test.example/stub/go-cqrs-lite/event"
)

// Repo is the decider; its inline Apply grows the pointer state in place.
var Repo = decider.Decider[*State]{
	Initial: &State{},
	Apply: func(s *State, evt event.Event) (*State, error) {
		p, err := event.DecodePayloadAuto[Payload](evt)
		if err != nil {
			return nil, err
		}

		s.Items = append(s.Items, p.Name)

		return s, nil
	},
}
`

// runC047 builds a typed context from sources and runs the C047 detector.
func runC047(t *testing.T, sources map[string]string) []finding.Finding {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", c047Stubs(sources))
	defer cleanup()

	return ruletest.RunDetector(t, correctness.NewC047Detector(ctx))
}

// c047Stubs adds the event, decider, record and metaengine stubs to a
// fixture's sources, so every fold shape resolves like production code.
func c047Stubs(sources map[string]string) map[string]string {
	stubbed := map[string]string{
		"stub/go-cqrs-lite/event/event.go":             c047EventPkg,
		"stub/go-cqrs-lite/decider/decider.go":         c047DeciderPkg,
		"stub/go-cqrs-lite/record/record.go":           c047RecordPkg,
		"stub/go-cqrs-lite/metaengine/metaengine.go":   c047MetaenginePkg,
	}
	for name, src := range sources {
		stubbed[name] = src
	}

	return stubbed
}

// c047Decider pairs a decider fixture with the types it folds.
func c047Decider(fold string) map[string]string {
	return map[string]string{"types.go": c047TypesFile, "fold.go": fold}
}
