package analyzer_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// conversionConstSrc declares an event type the way this ecosystem does, as
// a conversion-shaped constant, and emits it through that constant.
const conversionConstSrc = `package app

import "github.com/larsartmann/go-cqrs-lite/event/v4"

const evtTaskCreated = event.Type("task.created")

func createTask(cmd createTaskCmd) error {
	_, err := event.New(evtTaskCreated, cmd.ID, "Task", 1, TaskCreatedPayload{})
	return err
}
`

// assertEmitted checks that exactly the given event types are registered as
// emitted, so an emission that must stay unseen fails the test.
func assertEmitted(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	got := slices.Sorted(maps.Keys(ctx.Registry.EventTypesEmitted))
	if !slices.Equal(got, want) {
		t.Errorf("EventTypesEmitted = %v, want %v", got, want)
	}
}

// assertConstValue checks the const table entry for one constant name.
func assertConstValue(t *testing.T, ctx *analyzer.AnalysisContext, name, want string) {
	t.Helper()

	if got := ctx.Registry.TypeConstValues[name]; got != want {
		t.Errorf("TypeConstValues[%s] = %q, want %q", name, got, want)
	}
}

func TestScanConstDecl_ConversionConstantIsRecordedAndEmitted(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/create_task.go": conversionConstSrc,
	})

	assertConstValue(t, ctx, "evtTaskCreated", "task.created")
	assertEmitted(t, ctx, "task.created")

	if emission := ctx.Registry.EventTypesEmitted["task.created"]; emission.File != "app/create_task.go" || emission.Line != 8 {
		t.Errorf("emission = %s:%d, want the event.New call site", emission.File, emission.Line)
	}
}

func TestScanConstDecl_EmissionThroughStringConversionOfConstant(t *testing.T) {
	t.Parallel()

	src := strings.Replace(conversionConstSrc, "event.New(evtTaskCreated,", "event.New(string(evtTaskCreated),", 1)
	ctx := analyzer.BuildContextFromSource(t, map[string]string{"app/create_task.go": src})

	assertConstValue(t, ctx, "evtTaskCreated", "task.created")
	assertEmitted(t, ctx, "task.created")
}

// aliasConversionSrc converts constants again: a same-package alias of a
// conversion constant, and a conversion of a constant from another package
// (declared in a file scanned later, so only the post-pass can resolve it).
const aliasConversionSrc = `package app

import (
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	model "test.example/model"
)

const evtTaskCreated = event.Type("task.created")
const evtAlias = event.Type(evtTaskCreated)
const evtRemote = event.Type(model.EvtOther)

func createTask(cmd createTaskCmd) error {
	if _, err := event.New(evtAlias, cmd.ID, "Task", 1, TaskCreatedPayload{}); err != nil {
		return err
	}

	_, err := event.New(evtRemote, cmd.ID, "Task", 1, TaskOtherPayload{})

	return err
}
`

const remoteConversionConstSrc = `package model

import "github.com/larsartmann/go-cqrs-lite/event/v4"

const EvtOther = event.Type("other.created")
`

func TestScanConstDecl_AliasConversionsOfConstantsResolve(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/create_task.go": aliasConversionSrc,
		"model/consts.go":    remoteConversionConstSrc,
	})

	assertConstValue(t, ctx, "evtAlias", "task.created")
	assertConstValue(t, ctx, "evtRemote", "other.created")
	assertEmitted(t, ctx, "other.created", "task.created")
}

const conversionBlockSrc = `package app

import "github.com/larsartmann/go-cqrs-lite/event/v4"

const (
	evtTaskCreated = event.Type("task.created")
	evtTaskStarted = event.Type("task.started")
	evtTaskDone    = event.Type("task.done")
)

func taskLifecycle(cmd createTaskCmd) error {
	if _, err := event.New(evtTaskCreated, cmd.ID, "Task", 1, TaskCreatedPayload{}); err != nil {
		return err
	}

	if _, err := event.New(evtTaskStarted, cmd.ID, "Task", 2, TaskStartedPayload{}); err != nil {
		return err
	}

	_, err := event.New(evtTaskDone, cmd.ID, "Task", 3, TaskDonePayload{})

	return err
}
`

func TestScanConstDecl_ConstBlockOfConversionsIsRecorded(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/lifecycle.go": conversionBlockSrc,
	})

	assertConstValue(t, ctx, "evtTaskCreated", "task.created")
	assertConstValue(t, ctx, "evtTaskStarted", "task.started")
	assertConstValue(t, ctx, "evtTaskDone", "task.done")
	assertEmitted(t, ctx, "task.created", "task.done", "task.started")
}

// commandConversionSrc uses the same conversion shape for a command type and
// registers a handler through the constant whose value is the struct name.
const commandConversionSrc = `package app

import "github.com/larsartmann/go-cqrs-lite/command/v4"

const cmdCreateTask = command.Type("task.create")
const cmdCreateStruct = command.Type("CreateTask")

func register(d *dispatcher) {
	d.Register(cmdCreateStruct, handleCreateTask)
}
`

func TestScanConstDecl_CommandTypeConversionIsRecorded(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/register.go": commandConversionSrc,
	})

	assertConstValue(t, ctx, "cmdCreateTask", "task.create")
	assertConstValue(t, ctx, "cmdCreateStruct", "CreateTask")

	// The registered struct resolves through the table, as for typed literals.
	if !ctx.Registry.CommandTypesRegistered["CreateTask"] {
		t.Error("CommandTypesRegistered[CreateTask] = false, want the const-named handler registered")
	}
}

// varCallValueSrc pairs a conversion constant (the positive control) with a
// package-level var holding the same call value: vars are mutable, so the
// const table must not carry them.
const varCallValueSrc = `package app

import "github.com/larsartmann/go-cqrs-lite/event/v4"

const evtConst = event.Type("const.created")

var evtVar = event.Type("var.created")

func emit(cmd createTaskCmd) error {
	if _, err := event.New(evtConst, cmd.ID, "Task", 1, Payload{}); err != nil {
		return err
	}

	_, err := event.New(evtVar, cmd.ID, "Task", 1, Payload{})

	return err
}
`

func TestScanConstDecl_VarWithCallValueIsNotRecorded(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/emit.go": varCallValueSrc,
	})

	assertConstValue(t, ctx, "evtConst", "const.created")

	if _, ok := ctx.Registry.TypeConstValues["evtVar"]; ok {
		t.Error("TypeConstValues carries evtVar, want vars with a call value unrecorded")
	}

	assertEmitted(t, ctx, "const.created")
}

// convEventStubSrc is the event package for the typed fixture.
const convEventStubSrc = `package event

type Type string

func New(eventType Type, _ ...any) (any, error) { return nil, nil }
`

// computedConversionSrc converts a concatenation: no syntax path can read
// that value, only the type checker can.
const computedConversionSrc = `package app

import "test.example/go-cqrs-lite/event"

type createTaskCmd struct{ ID string }

type Payload struct{}

const evtJoined = event.Type("task." + "created")

func emit(cmd createTaskCmd) error {
	_, err := event.New(evtJoined, cmd.ID, "Task", 1, Payload{})
	return err
}
`

func TestScanConstDecl_TypedFallbackReadsComputedConversion(t *testing.T) {
	t.Parallel()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"go-cqrs-lite/event/event.go": convEventStubSrc,
		"app/joined.go":               computedConversionSrc,
	})
	defer cleanup()

	assertConstValue(t, ctx, "evtJoined", "task.created")
	assertEmitted(t, ctx, "task.created")

	// Without type information the same source stays unread.
	untyped := analyzer.BuildContextFromSource(t, map[string]string{"app/joined.go": computedConversionSrc})

	if _, ok := untyped.Registry.TypeConstValues["evtJoined"]; ok {
		t.Error("TypeConstValues carries evtJoined without type information, want it unread")
	}

	assertEmitted(t, untyped)
}
