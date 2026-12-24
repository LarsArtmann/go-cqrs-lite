package analyzer_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// Typed stubs for the system schema-declaration helper. The stub import paths
// carry the go-cqrs-lite fragments, so IsQualifierFor accepts them through
// real type info exactly as it accepts the real modules (the fold-arm stubs'
// trick); the lookalike mirrors the helper surface in another package.
const schemaEventsEventStub = `package event

// Type mirrors the real event.Type the declarations name.
type Type string
`

const schemaEventsSystemStub = `package system

import "test.example/stub/go-cqrs-lite/event"

// SchemaSet mirrors the real builder handle.
type SchemaSet struct{}

// SchemaEvent mirrors the real package-level generic declaration helper:
// the event type is the SECOND argument (after the set).
func SchemaEvent[T any](s *SchemaSet, eventType event.Type, version int) *SchemaSet {
	return s
}
`

// schemaEventsLookalikeStub: same helper names, import path WITHOUT the
// go-cqrs-lite fragment — a call through it must record nothing.
const schemaEventsLookalikeStub = `package system

// SchemaSet mirrors the builder handle.
type SchemaSet struct{}

// SchemaEvent mirrors the helper shape.
func SchemaEvent[T any](s *SchemaSet, eventType string, version int) *SchemaSet {
	return s
}
`

// schemaEventsSystemStringStub: same helper shape, but the event-type
// parameter is plain string — the parameter shape a string(...) conversion
// satisfies (string(OrderPlaced) is a string, not an event.Type).
const schemaEventsSystemStringStub = `package system

// SchemaSet mirrors the builder handle.
type SchemaSet struct{}

// SchemaEvent mirrors the helper shape with a string event-type parameter.
func SchemaEvent[T any](s *SchemaSet, eventType string, version int) *SchemaSet {
	return s
}
`

// schemaEventsAppSrc declares one schema event whose type argument is the
// given expression text.
func schemaEventsAppSrc(arg string) string {
	return `package app

import (
	"test.example/stub/go-cqrs-lite/event"
	"test.example/stub/go-cqrs-lite/system"
)

type OrderPayload struct{ ID string }

const OrderPlaced event.Type = "order.placed"

func declare(set *system.SchemaSet) *system.SchemaSet {
	return system.SchemaEvent[OrderPayload](set, ` + arg + `, 1)
}
`
}

// schemaEventsLookalikeAppSrc calls the lookalike helper under the qualifier
// name `system`; the qualifier resolves to an unrelated import path.
const schemaEventsLookalikeAppSrc = `package app

import system "test.example/lookalike/system"

type OrderPayload struct{ ID string }

func declare(set *system.SchemaSet) *system.SchemaSet {
	return system.SchemaEvent[OrderPayload](set, "lookalike.placed", 1)
}
`

// schemaEventsContext builds the typed analysis of the stub packages plus the
// given app sources.
func schemaEventsContext(t *testing.T, sources map[string]string) *analyzer.AnalysisContext {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", sources)
	t.Cleanup(cleanup)

	return ctx
}

// assertSchemaEventTypes checks the exact set of schema-declared event types,
// so an unresolved or lookalike recording fails the test.
func assertSchemaEventTypes(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	got := slices.Sorted(maps.Keys(ctx.Registry.SchemaEventTypes))
	if !slices.Equal(got, want) {
		t.Errorf("SchemaEventTypes = %v, want %v", got, want)
	}
}

// (a) A string-literal event type argument records its value.
func TestScanSchemaEventCall_StringLiteralIsRecorded(t *testing.T) {
	t.Parallel()

	ctx := schemaEventsContext(t, map[string]string{
		"stub/go-cqrs-lite/event/event.go":   schemaEventsEventStub,
		"stub/go-cqrs-lite/system/system.go": schemaEventsSystemStub,
		"app/declare.go":                     schemaEventsAppSrc(`"order.placed"`),
	})

	assertSchemaEventTypes(t, ctx, "order.placed")
}

// (b) A typed event.Type constant resolves through the const table, directly
// and through a string(...) conversion of it.
func TestScanSchemaEventCall_TypedConstantIsRecorded(t *testing.T) {
	t.Parallel()

	ctx := schemaEventsContext(t, map[string]string{
		"stub/go-cqrs-lite/event/event.go":   schemaEventsEventStub,
		"stub/go-cqrs-lite/system/system.go": schemaEventsSystemStub,
		"app/declare.go":                     schemaEventsAppSrc("OrderPlaced"),
	})

	assertSchemaEventTypes(t, ctx, "order.placed")

	converted := schemaEventsContext(t, map[string]string{
		"stub/go-cqrs-lite/event/event.go":   schemaEventsEventStub,
		"stub/go-cqrs-lite/system/system.go": schemaEventsSystemStringStub,
		"app/declare.go":                     schemaEventsAppSrc("string(OrderPlaced)"),
	})

	assertSchemaEventTypes(t, converted, "order.placed")
}

// (c) A call through an unrelated package qualifier that happens to be named
// `system` records nothing: the qualifier resolves to a foreign import path.
func TestScanSchemaEventCall_LookalikeQualifierRecordsNothing(t *testing.T) {
	t.Parallel()

	ctx := schemaEventsContext(t, map[string]string{
		"lookalike/system/system.go": schemaEventsLookalikeStub,
		"app/declare.go":             schemaEventsLookalikeAppSrc,
	})

	assertSchemaEventTypes(t, ctx)
}
