package analyzer

import (
	"maps"
	"slices"
	"testing"
)

// Emit helpers in METHOD form, the library's own command-lifecycle recorder:
//
//	func (r *Recorder) emit(ctx context.Context, eventType event.Type) error {
//		evt, err := event.New(eventType, ...)
//	}
//	func (r *Recorder) RecordReceived(...) error { return r.emit(ctx, TypeReceived, ...) }
//
// The scanner registered package-level functions only, so these emissions were
// never followed and E018 reported the lifecycle projections as handling event
// types nothing emits. The tests pin the typed call-site resolution: a method
// call is matched by receiver type AND method name, never by name alone.
//
// BuildContextFromSource carries no type information (a selector's receiver
// cannot be typed there), so the method fixtures load through
// BuildContextWithTypes over a stub event package whose import path carries
// the go-cqrs-lite/event fragment the scanner matches on.

const emitMethodStubEventSrc = `package event

type Type string

type Event struct{}

func New(eventType Type, _ ...any) (Event, error) { return Event{}, nil }
`

// emitMethodValueReceiverSrc: a value-receiver helper called from another
// method of the same package.
const emitMethodValueReceiverSrc = `package app

import "test.example/go-cqrs-lite/event"

const TypeReceived event.Type = event.Type("command.received")

type Recorder struct{}

func (r Recorder) emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func (r Recorder) RecordReceived() (event.Event, error) {
	return r.emit(TypeReceived)
}
`

// emitMethodPointerReceiverSrc: a pointer-receiver helper called on a
// *Recorder held in a local and on the constructor's result directly.
const emitMethodPointerReceiverSrc = `package app

import "test.example/go-cqrs-lite/event"

const TypeReceived event.Type = event.Type("command.received")
const TypeRejected event.Type = event.Type("command.rejected")

type Recorder struct{}

func NewRecorder() *Recorder { return &Recorder{} }

func (r *Recorder) emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func recordReceived() (event.Event, error) {
	rec := NewRecorder()

	return rec.emit(TypeReceived)
}

func recordRejected() (event.Event, error) {
	return NewRecorder().emit(TypeRejected)
}
`

// emitMethodGenericReceiverSrc: the receiver type parameters are ignored, so
// the key is "Cache.emit" exactly as for a plain receiver.
const emitMethodGenericReceiverSrc = `package app

import "test.example/go-cqrs-lite/event"

const TypeReceived event.Type = event.Type("command.received")

type Cache[K comparable, V any] struct{}

func (c *Cache[K, V]) emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func record() (event.Event, error) {
	cache := &Cache[string, int]{}

	return cache.emit(TypeReceived)
}
`

// emitMethodOtherReceiverSrc: the package-level emit is a function helper,
// Recorder.emit is a method helper, and Other.emit shares the name but never
// forwards its parameter, so it is not one.
const emitMethodOtherReceiverSrc = `package app

import "test.example/go-cqrs-lite/event"

const TypeReceived event.Type = event.Type("command.received")
const TypeRejected event.Type = event.Type("command.rejected")
const TypeCompleted event.Type = event.Type("command.completed")
const TypeStarted event.Type = event.Type("command.started")

type Recorder struct{}

func emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func (r *Recorder) emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func (r *Recorder) RecordRejected() (event.Event, error) {
	return r.emit(TypeRejected)
}

// Other.emit emits a fixed type instead of passing t on: not a helper.
type Other struct{}

func (o *Other) emit(t event.Type) (event.Event, error) {
	return event.New(TypeStarted, "Other", 1, nil)
}

func (o *Other) Record() (event.Event, error) {
	return o.emit(TypeReceived)
}

func recordCompleted() (event.Event, error) {
	return emit(TypeCompleted)
}
`

// emitMethodInterfaceSrc: the helper exists on the concrete type, but the
// call site only sees an interface.
const emitMethodInterfaceSrc = `package app

import "test.example/go-cqrs-lite/event"

const TypeReceived event.Type = event.Type("command.received")
const TypeRejected event.Type = event.Type("command.rejected")

type Recorder struct{}

func emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func (r *Recorder) emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

type emitter interface {
	emit(t event.Type) (event.Event, error)
}

func (r *Recorder) RecordRejected() (event.Event, error) {
	return r.emit(TypeRejected)
}

// e's static type is the interface: which method runs is not visible here.
func recordViaInterface(e emitter) (event.Event, error) {
	return e.emit(TypeReceived)
}
`

// emitMethodExpressionSrc: the method expression passes the receiver as its
// first argument, so the helper's parameter positions do not apply to it.
const emitMethodExpressionSrc = `package app

import "test.example/go-cqrs-lite/event"

const TypeReceived event.Type = event.Type("command.received")

type Recorder struct{}

func emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func (r *Recorder) emit(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func record() (event.Event, error) {
	return (*Recorder).emit(&Recorder{}, TypeReceived)
}
`

// emitHelperFunctionFormSrc is the original package-level function helper
// under the syntax-only harness.
const emitHelperFunctionFormSrc = `package rooms

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
)

const evtRoomItemDeleted event.Type = "room.item_deleted"

func newRoomEvent(t event.Type, actor id.ActorID) (event.Event, error) {
	return event.New(t, "rooms", id.NewStreamID("x"), 1, nil, event.WithActor(actor))
}

func deleteRoomItem(actor id.ActorID) (event.Event, error) {
	return newRoomEvent(evtRoomItemDeleted, actor)
}
`

const emitHelperTypedLibSrc = `package lib

import "test.example/go-cqrs-lite/event"

const TypeReceived event.Type = event.Type("command.received")
const TypeRejected event.Type = event.Type("command.rejected")

func NewLifecycleEvent(t event.Type) (event.Event, error) {
	return event.New(t, "CommandLifecycle", 1, nil)
}

func recordReceived() (event.Event, error) {
	return NewLifecycleEvent(TypeReceived)
}
`

const emitHelperTypedCallSrc = `package app

import (
	"test.example/go-cqrs-lite/event"
	lib "test.example/lib"
)

func recordRejected() (event.Event, error) {
	return lib.NewLifecycleEvent(lib.TypeRejected)
}
`

// emitMethodTypedContext loads sources with real type information over the
// stub event package and runs the helper replay. BuildContextWithTypes runs
// neither ResolveHelperEmitCalls nor the const drain that follows it.
func emitMethodTypedContext(t *testing.T, sources map[string]string) *AnalysisContext {
	t.Helper()

	fixtures := map[string]string{"go-cqrs-lite/event/event.go": emitMethodStubEventSrc}
	maps.Copy(fixtures, sources)

	ctx, cleanup := BuildContextWithTypes(t, "1.26", fixtures)
	t.Cleanup(cleanup)

	ResolveHelperEmitCalls(ctx)
	ResolveEmittedEventTypeConsts(ctx.Registry)

	return ctx
}

// assertHelperEmission checks whether an event type was recorded as emitted.
func assertHelperEmission(t *testing.T, ctx *AnalysisContext, eventType string, want bool) {
	t.Helper()

	_, got := ctx.Registry.EventTypesEmitted[eventType]
	if got != want {
		t.Errorf("EventTypesEmitted[%q] recorded = %t, want %t; emitted=%v",
			eventType, got, want, slices.Sorted(maps.Keys(ctx.Registry.EventTypesEmitted)))
	}
}

func TestEmitHelperMethodCallSiteResolves_ValueReceiver(t *testing.T) {
	t.Parallel()

	ctx := emitMethodTypedContext(t, map[string]string{"app/recorder.go": emitMethodValueReceiverSrc})

	assertHelperEmission(t, ctx, "command.received", true)
}

func TestEmitHelperMethodCallSiteResolves_PointerReceiverFromConstructor(t *testing.T) {
	t.Parallel()

	ctx := emitMethodTypedContext(t, map[string]string{"app/recorder.go": emitMethodPointerReceiverSrc})

	assertHelperEmission(t, ctx, "command.received", true)
	assertHelperEmission(t, ctx, "command.rejected", true)
}

func TestEmitHelperMethodCallSiteResolves_GenericReceiver(t *testing.T) {
	t.Parallel()

	ctx := emitMethodTypedContext(t, map[string]string{"app/cache.go": emitMethodGenericReceiverSrc})

	assertHelperEmission(t, ctx, "command.received", true)
}

func TestEmitHelperMethodOnAnotherReceiverTypeIsNotMatchedByName(t *testing.T) {
	t.Parallel()

	ctx := emitMethodTypedContext(t, map[string]string{"app/other.go": emitMethodOtherReceiverSrc})

	// Positive controls: the method helper and the same-named function helper
	// both replay their call sites.
	assertHelperEmission(t, ctx, "command.rejected", true)
	assertHelperEmission(t, ctx, "command.completed", true)

	// Other.emit is not a helper: neither its parameter nor the same-named
	// function helper may replay o.emit's argument.
	assertHelperEmission(t, ctx, "command.received", false)
}

func TestEmitHelperMethodCallThroughInterfaceRecordsNothing(t *testing.T) {
	t.Parallel()

	ctx := emitMethodTypedContext(t, map[string]string{"app/other.go": emitMethodInterfaceSrc})

	assertHelperEmission(t, ctx, "command.rejected", true)
	assertHelperEmission(t, ctx, "command.received", false)
}

func TestEmitHelperMethodExpressionRecordsNothing(t *testing.T) {
	t.Parallel()

	ctx := emitMethodTypedContext(t, map[string]string{"app/expr.go": emitMethodExpressionSrc})

	assertHelperEmission(t, ctx, "command.received", false)
}

func TestEmitHelperFunctionFormStillRecords(t *testing.T) {
	t.Parallel()

	// Syntax-only harness: the original function-form shape.
	untyped := BuildContextFromSource(t, map[string]string{"events.go": emitHelperFunctionFormSrc})
	assertHelperEmission(t, untyped, "room.item_deleted", true)

	// Typed harness: the same helper called bare, and through a package
	// qualifier from another package.
	typed := emitMethodTypedContext(t, map[string]string{
		"lib/emit.go":  emitHelperTypedLibSrc,
		"app/calls.go": emitHelperTypedCallSrc,
	})
	assertHelperEmission(t, typed, "command.received", true)
	assertHelperEmission(t, typed, "command.rejected", true)
}
