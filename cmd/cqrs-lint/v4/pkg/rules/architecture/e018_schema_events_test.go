package architecture_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// E018 over a schema-declared event universe: the domain registers its event
// types through system.SchemaEvent instead of catalog.Event, and a projection
// arm handles one of them. The declaration provides the type exactly like a
// catalog entry does — no finding — while an arm nothing provides still fires.

// schemaArmEventStub mirrors the emission constructor; its import path
// carries the go-cqrs-lite/event fragment.
const schemaArmEventStub = `package event

// Type mirrors the real event.Type.
type Type string

// New mirrors the real constructor's positional shape.
func New(eventType Type, streamID, streamType string, version int, payload any, opts ...any) (any, error) {
	return nil, nil
}
`

// schemaArmSystemStub mirrors the schema-declaration helper; its import path
// carries the go-cqrs-lite/system fragment.
const schemaArmSystemStub = `package system

import "test.example/stub/go-cqrs-lite/event"

// SchemaSet mirrors the real builder handle.
type SchemaSet struct{}

// SchemaEvent mirrors the real declaration helper.
func SchemaEvent[T any](s *SchemaSet, eventType event.Type, version int) *SchemaSet {
	return s
}
`

// schemaArmAppSrc declares "order.placed" through the schema helper, emits an
// unrelated type (so the rule's zero-emission silence gate opens), and
// subscribes a projection arm to the given event type.
func schemaArmAppSrc(subscribed string) string {
	return `package main

import (
	"test.example/stub/go-cqrs-lite/event"
	"test.example/stub/go-cqrs-lite/system"
)

type OrderPayload struct{ ID string }
type OtherPayload struct{}

type Bus struct{}

func (b *Bus) Subscribe(eventType string, handler any) {}

func declare(set *system.SchemaSet) *system.SchemaSet {
	return system.SchemaEvent[OrderPayload](set, "order.placed", 1)
}

func emit() {
	_, _ = event.New("other.emitted", "s", "Order", 1, OtherPayload{})
}

func subscribe(bus *Bus) {
	bus.Subscribe(` + "`" + subscribed + "`" + `, nil)
}
`
}

// schemaArmContext builds the typed analysis of the stubs plus one app file.
func schemaArmContext(t *testing.T, subscribed string) *analyzer.AnalysisContext {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"stub/go-cqrs-lite/event/event.go":  schemaArmEventStub,
		"stub/go-cqrs-lite/system/system.go": schemaArmSystemStub,
		"app/main.go":                       schemaArmAppSrc(subscribed),
	})
	t.Cleanup(cleanup)

	return ctx
}

// (d) An arm whose type only a schema declaration provides is provided: the
// domain declared it, so no ghost-subscription finding.
func TestE018_NoFindingWhenSchemaDeclarationProvides(t *testing.T) {
	t.Parallel()

	ctx := schemaArmContext(t, "order.placed")

	findings := ruletest.RunDetector(t, architecture.NewE018Detector(ctx))
	ruletest.AssertRule(t, findings, "E018", 0)
}

// (e) Control: an arm whose type nothing provides still fires.
func TestE018_FiresWhenNothingProvidesSchemaArmType(t *testing.T) {
	t.Parallel()

	ctx := schemaArmContext(t, "ghost.arm")

	findings := ruletest.RunDetector(t, architecture.NewE018Detector(ctx))
	ruletest.AssertRule(t, findings, "E018", 1)
}
