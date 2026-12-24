package correctness_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/correctness"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// C038 over the fold arms of a metaengine.Query declaration. An arm is a
// handler exactly like a switch fold case: a string arm
// (metaengine.OnRecordTyped("task.created", ...)) handles the event type it
// names, a struct-sample arm (metaengine.OnRecord(TaskCreated{}, ...)) the
// event type that equals the sample's Go type name, which is what
// metaengine.On and OnRecord derive from the sample. A sample-based API
// therefore emits under the type name.
//
// The fixtures carry a switch fold case that is a near miss of the emission,
// so without a handler C038 reports the pair and the arm alone decides
// between one finding and none.

// c038ArmsEventStub is the typed event stub of these fixtures: the
// constructor the scanner reads emissions from, and the stored event a switch
// fold takes as its second parameter.
const c038ArmsEventStub = `package event

// Type mirrors the real event-type string.
type Type string

// Event mirrors the stored event the folds switch on.
type Event struct{ eventType Type }

// New mirrors the real constructor's positional shape.
func New(eventType, streamID, streamType string, version int, payload any, opts ...any) (Event, error) {
	return Event{eventType: Type(eventType)}, nil
}

// Type returns the event's type string.
func (e Event) Type() Type { return e.eventType }
`

// c038ArmsAppSrc is the application under analysis: it emits eventType,
// declares one metaengine.Query whose arms are given (none when empty), and
// switches a fold over the given near-miss case.
func c038ArmsAppSrc(eventType, nearMissCase, arms string) string {
	return `package main

import (
	"test.example/stub/go-cqrs-lite/event"
	"test.example/stub/go-cqrs-lite/metaengine"
)

const evtTaskCreated = event.Type("task.created")

type TaskCreated struct{ ID string }
type TaskArchived struct{}
type State struct{}

func decideCreate() {
	_, _ = event.New(` + eventType + `, "s", "Task", 1, TaskCreated{ID: "t1"})
}

func foldTask(state State, evt event.Event) (State, error) {
	switch evt.Type() {
	case ` + nearMissCase + `:
	}
	return state, nil
}

func taskStatusByID() metaengine.QueryDecl[any, State] {
	return metaengine.Query[any, State](
		"task_status_by_id",
` + arms + `
	)
}
`
}

// c038ArmsOnlySrc emits a typo of the type a string arm handles and declares
// no switch fold at all.
const c038ArmsOnlySrc = `package main

import (
	"test.example/stub/go-cqrs-lite/event"
	"test.example/stub/go-cqrs-lite/metaengine"
)

const evtTaskCreated = event.Type("task.created")

type TaskCreated struct{ ID string }
type State struct{}

func decideCreate() {
	_, _ = event.New("task.creted", "s", "Task", 1, TaskCreated{ID: "t1"})
}

func taskStatusByID() metaengine.QueryDecl[any, State] {
	return metaengine.Query[any, State](
		"task_status_by_id",
		metaengine.OnRecordTyped(string(evtTaskCreated), TaskCreated{}, nil),
	)
}
`

// c038ArmsContext builds the typed analysis of the stub packages and one
// application file.
func c038ArmsContext(t *testing.T, appSrc string) *analyzer.AnalysisContext {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"stub/go-cqrs-lite/event/event.go":           c038ArmsEventStub,
		"stub/go-cqrs-lite/metaengine/metaengine.go": stubMetaenginePkg,
		"app.go":                                    appSrc,
	})
	t.Cleanup(cleanup)

	return ctx
}

// c038AssertEmitted pins the emitted event types a fixture relies on.
func c038AssertEmitted(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	got := slices.Sorted(maps.Keys(ctx.Registry.EventTypesEmitted))
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("emitted event types = %v, want %v", got, want)
	}
}

// c038AssertSoleArmSamples pins the type names of the declaration's
// struct-sample arms, which the scanner keeps apart from the event types.
func c038AssertSoleArmSamples(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	if n := len(ctx.Registry.MetaengineQueries); n != 1 {
		t.Fatalf("MetaengineQueries has %d entries, want 1", n)
	}

	if got := ctx.Registry.MetaengineQueries[0].SampleTypes; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("arm SampleTypes = %v, want %v", got, want)
	}
}

// A struct-sample arm handles the event type that equals its type name: an
// emission under that name is handled, not a typo of the near-miss case.
func TestC038_NoFindingWhenMetaengineSampleArmHandlesEvent(t *testing.T) {
	t.Parallel()

	ctx := c038ArmsContext(t, c038ArmsAppSrc(`"TaskCreated"`, `"task.created"`, `
		metaengine.OnRecord(TaskCreated{}, nil),`))
	c040AssertSoleArmSeen(t, ctx)
	c038AssertSoleArmSamples(t, ctx, "TaskCreated")
	c038AssertEmitted(t, ctx, "TaskCreated")

	findings := ruletest.RunDetector(t, correctness.NewC038Detector(ctx))
	ruletest.AssertRule(t, findings, "C038", 0)
}

// A string arm handles the event type it names, like a switch case: the
// emission is no longer a typo of the near-miss case, as E006 already saw.
func TestC038_NoFindingWhenMetaengineStringArmHandlesEvent(t *testing.T) {
	t.Parallel()

	ctx := c038ArmsContext(t, c038ArmsAppSrc(`"task.created"`, `"task.creted"`, `
		metaengine.OnRecordTyped(string(evtTaskCreated), TaskCreated{}, nil),`))
	c040AssertSoleArmSeen(t, ctx, "task.created")
	c038AssertEmitted(t, ctx, "task.created")

	findings := ruletest.RunDetector(t, correctness.NewC038Detector(ctx))
	ruletest.AssertRule(t, findings, "C038", 0)
}

// Without any arm the same emission is still the typo it always was: the
// armless declaration changes nothing, and the finding keeps its message.
func TestC038_FiresWhenMetaengineQueryDeclaresNoArm(t *testing.T) {
	t.Parallel()

	ctx := c038ArmsContext(t, c038ArmsAppSrc(`"task.created"`, `"task.creted"`, ""))
	if n := len(ctx.Registry.MetaengineProjections); n != 0 {
		t.Fatalf("MetaengineProjections has %d entries, want none for an armless declaration", n)
	}

	c038AssertEmitted(t, ctx, "task.created")

	findings := ruletest.RunDetector(t, correctness.NewC038Detector(ctx))
	ruletest.AssertRule(t, findings, "C038", 1)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want exactly 1", len(findings))
	}

	if !strings.Contains(findings[0].Message, `did you mean "task.creted"?`) {
		t.Errorf("message = %q, want the near-miss report of %q", findings[0].Message, "task.creted")
	}
}

// An arm silences only its own event type: beside an arm that samples another
// type, the near-miss emission is still reported.
func TestC038_FiresWhenMetaengineArmHandlesAnotherEvent(t *testing.T) {
	t.Parallel()

	ctx := c038ArmsContext(t, c038ArmsAppSrc(`"task.created"`, `"task.creted"`, `
		metaengine.OnRecord(TaskArchived{}, nil),`))
	c040AssertSoleArmSeen(t, ctx)
	c038AssertSoleArmSamples(t, ctx, "TaskArchived")

	findings := ruletest.RunDetector(t, correctness.NewC038Detector(ctx))
	ruletest.AssertRule(t, findings, "C038", 1)
}

// An arm is a near-miss candidate exactly like a switch case, and C038 runs
// on arms alone: with no switch fold anywhere, a typo of the type a string
// arm handles is reported against the arm.
func TestC038_FiresOnTypoOfMetaengineArmTypeWithoutSwitchFold(t *testing.T) {
	t.Parallel()

	ctx := c038ArmsContext(t, c038ArmsOnlySrc)
	c040AssertSoleArmSeen(t, ctx, "task.created")
	c038AssertEmitted(t, ctx, "task.creted")

	if cases := ctx.CollectFoldCaseStrings(); len(cases) != 0 {
		t.Fatalf("switch fold cases = %v, want none", cases)
	}

	findings := ruletest.RunDetector(t, correctness.NewC038Detector(ctx))
	ruletest.AssertRule(t, findings, "C038", 1)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want exactly 1", len(findings))
	}

	if !strings.Contains(findings[0].Message, `did you mean "task.created"?`) {
		t.Errorf("message = %q, want the near-miss report of %q", findings[0].Message, "task.created")
	}
}
