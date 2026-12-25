package analyzer_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// The dependency fixtures mirror the storbi consumer shape: the domain
// constants live in a DEPENDENCY package, not in a scanned workspace file.
// The stub dependency module (stubdep) is pulled in through a require+replace
// pair written over the builder's default go.mod, so the typed load
// type-checks it as an import dependency while ./... never scans it as a
// workspace file: TypeConstValues cannot know the constant, and only go/types
// can resolve the schema declaration.
const (
	// dependencyMainGoMod replaces the builder's default go.mod with one that
	// requires and locally replaces the nested stub module.
	dependencyMainGoMod = `module test.example

go 1.26

require test.example/stubdep v0.0.0

replace test.example/stubdep => ./stubdep
`

	dependencyStubGoMod = `module test.example/stubdep

go 1.26
`

	// dependencyLegalPartySrc declares the domain shapes: the constant the
	// consumer passes to the schema helper, plus the var that must stay
	// unknown.
	dependencyLegalPartySrc = `package legalparty

import "test.example/stubdep/go-cqrs-lite/event"

// EventLegalPartyOpened mirrors the dependency constant the consumer passes.
const EventLegalPartyOpened event.Type = "LegalPartyOpened"

// EventVar mirrors the variable shape that records nothing.
var EventVar event.Type = "x"
`

	// dependencySystemSrc mirrors the real declaration helper over the nested
	// event stub, so the legalparty constants share its event.Type.
	dependencySystemSrc = `package system

import "test.example/stubdep/go-cqrs-lite/event"

// SchemaSet mirrors the real builder handle.
type SchemaSet struct{}

// SchemaEvent mirrors the real package-level generic declaration helper: the
// event type is the SECOND argument (after the set).
func SchemaEvent[T any](s *SchemaSet, eventType event.Type, version int) *SchemaSet {
	return s
}
`
)

// dependencyAppSrc declares one schema event whose type argument is the given
// expression text, importing the dependency constants like the consumer's
// journal package does.
func dependencyAppSrc(arg string) string {
	return dependencyAppSrcWithImports(`import (
	"test.example/stubdep/go-cqrs-lite/system"
	"test.example/stubdep/legalparty"
)`, arg)
}

// dependencyAppTypedConvSrc names the event stub too: the event.Type(...)
// conversion needs the qualifier.
func dependencyAppTypedConvSrc(arg string) string {
	return dependencyAppSrcWithImports(`import (
	"test.example/stubdep/go-cqrs-lite/event"
	"test.example/stubdep/go-cqrs-lite/system"
	"test.example/stubdep/legalparty"
)`, arg)
}

// dependencyAppSrcWithImports builds the app source with the given import
// declaration and event-type argument text.
func dependencyAppSrcWithImports(imports string, arg string) string {
	return `package app

` + imports + `

type LegalPartyOpenedPayload struct{ ID string }

func declare(set *system.SchemaSet) *system.SchemaSet {
	return system.SchemaEvent[LegalPartyOpenedPayload](set, ` + arg + `, 1)
}
`
}

// dependencyContext builds the typed analysis of a main module whose only
// workspace package is the app source, with the event/system stubs and the
// legalparty constants served from the nested dependency module.
func dependencyContext(t *testing.T, systemSrc string, appSrc string) *analyzer.AnalysisContext {
	t.Helper()

	return schemaEventsContext(t, map[string]string{
		"go.mod":                                dependencyMainGoMod,
		"stubdep/go.mod":                        dependencyStubGoMod,
		"stubdep/go-cqrs-lite/event/event.go":   schemaEventsEventStub,
		"stubdep/go-cqrs-lite/system/system.go": systemSrc,
		"stubdep/legalparty/legalparty.go":      dependencyLegalPartySrc,
		"app/declare.go":                        appSrc,
	})
}

// (a) The event-type argument is a constant declared in a dependency package:
// the const table cannot know it, so only the type checker's own value
// resolves the schema declaration.
func TestScanSchemaEventCall_DependencyConstIsRecorded(t *testing.T) {
	t.Parallel()

	ctx := dependencyContext(t, dependencySystemSrc,
		dependencyAppSrc("legalparty.EventLegalPartyOpened"))

	assertSchemaEventTypes(t, ctx, "LegalPartyOpened")
}

// (b) The same dependency constant behind a string(...) conversion resolves
// through go/types as well.
func TestScanSchemaEventCall_DependencyConstStringConvIsRecorded(t *testing.T) {
	t.Parallel()

	ctx := dependencyContext(t, schemaEventsSystemStringStub,
		dependencyAppSrc("string(legalparty.EventLegalPartyOpened)"))

	assertSchemaEventTypes(t, ctx, "LegalPartyOpened")
}

// (b2) The dependency constant behind an event.Type(...) conversion resolves
// through go/types: the callee is the named string type itself, so the
// conversion unwraps where a genuine call would not.
func TestScanSchemaEventCall_DependencyConstTypedConvIsRecorded(t *testing.T) {
	t.Parallel()

	ctx := dependencyContext(t, dependencySystemSrc,
		dependencyAppTypedConvSrc("event.Type(legalparty.EventLegalPartyOpened)"))

	assertSchemaEventTypes(t, ctx, "LegalPartyOpened")
}

// (c) A dependency VARIABLE passed as the event-type argument records
// nothing: go/types must not read a var's value.
func TestScanSchemaEventCall_DependencyVarRecordsNothing(t *testing.T) {
	t.Parallel()

	ctx := dependencyContext(t, dependencySystemSrc,
		dependencyAppSrc("legalparty.EventVar"))

	assertSchemaEventTypes(t, ctx)
}
