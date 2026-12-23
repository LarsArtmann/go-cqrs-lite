package architecture_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// Fixtures for the coeffect rules over metaengine fold arms: E006 (emitted
// but unhandled) and E018 (handled but never emitted) both read
// Registry.MetaengineProjections beside the classic projections.

// armsEmitSrc emits "task.done" through a string-literal event.New call whose
// payload is TaskDone (the shape that lands in Registry.EventPayloadTypes).
const armsEmitSrc = `package main

func decideDone() {
	_ = event.New("task.done", streamID, "Task", 1, TaskDone{})
}
`

// armsTaskDoneConst declares EvtTaskDone in the only form the syntax-only
// const table (TypeConstValues) records: a typed constant with a literal
// value. BuildContextFromSource carries no type information, so an
// event.Type("...") call value would stay unresolved there.
const armsTaskDoneConst = `package main

const EvtTaskDone event.Type = "task.done"
`

// armsCatalogSrc declares "task.archived" in the catalog: an event imported
// from another service, provided without a local emission.
const armsCatalogSrc = `package main

func register() {
	catalog.Event("task.archived", "Task was archived")
}
`

// armsQuerySrc wraps fold arms in one metaengine.Query declaration, the shape
// the scanner publishes as a Registry.MetaengineProjections entry. The
// qualifier is literally `metaengine` because BuildContextFromSource has no
// type information and the package match falls back to the name.
func armsQuerySrc(arms string) string {
	return `package main

import metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"

type TaskRow struct{}
type TaskDone struct{}
type TaskArchived struct{}

func taskStatusByID() metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow](
		"task_status_by_id",
` + arms + `
	)
}
`
}

// armsDeclLine returns the 1-based number of the metaengine.Query
// declaration line, where every finding over an arm must anchor.
func armsDeclLine(querySrc string) int {
	before, _, _ := strings.Cut(querySrc, "metaengine.Query[any, TaskRow](")

	return strings.Count(before, "\n") + 1
}

// assertSoleArmSeen pins the registry state the arm tests rely on: exactly
// one metaengine projection whose arms resolved to want, and no classic
// projection (the fixture must not leak into the classic path).
func assertSoleArmSeen(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	if n := len(ctx.Registry.MetaengineProjections); n != 1 {
		t.Fatalf("MetaengineProjections has %d entries, want 1", n)
	}

	if len(ctx.Registry.Projections) != 0 {
		t.Errorf("Projections has %d entries, want none", len(ctx.Registry.Projections))
	}

	if got := ctx.Registry.MetaengineProjections[0].EventTypes; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("arm EventTypes = %v, want %v", got, want)
	}
}

// assertSoleArmSamples pins the declaration's struct-sample type names: the
// scanner keeps a sample apart from the event types, so it is read here
// from the Query declaration, not from the published projection.
func assertSoleArmSamples(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	if n := len(ctx.Registry.MetaengineQueries); n != 1 {
		t.Fatalf("MetaengineQueries has %d entries, want 1", n)
	}

	if got := ctx.Registry.MetaengineQueries[0].SampleTypes; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("arm SampleTypes = %v, want %v", got, want)
	}
}

// --- E006 over metaengine fold arms ---

// A metaengine fold arm is a handler: the emitted type is not orphaned even
// though no classic projection and no switch fold names it.
func TestE006_NoFindingWhenMetaengineArmHandlesEvent(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go":   armsEmitSrc,
		"events.go": armsTaskDoneConst,
		"proj.go": armsQuerySrc(`
		metaengine.OnTyped(string(EvtTaskDone), TaskDone{}, nil),`),
	})
	assertSoleArmSeen(t, ctx, "task.done")

	findings := ruletest.RunDetector(t, architecture.NewE006Detector(ctx))
	ruletest.AssertRule(t, findings, "E006", 0)
}

// The same emission with an armless Query declaration still fires: an option
// is not a handler.
func TestE006_FiresWhenMetaengineQueryDeclaresNoArm(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go":   armsEmitSrc,
		"events.go": armsTaskDoneConst,
		"proj.go": armsQuerySrc(`
		metaengine.Volume(10_000),`),
	})

	if n := len(ctx.Registry.MetaengineProjections); n != 0 {
		t.Fatalf("MetaengineProjections has %d entries, want none for an armless declaration", n)
	}

	findings := ruletest.RunDetector(t, architecture.NewE006Detector(ctx))
	ruletest.AssertRule(t, findings, "E006", 1)
}

// --- E018 over metaengine fold arms ---

// A fold arm naming a type nothing emits is the metaengine shape of the
// ghost subscription: one finding, anchored at the Query declaration (the
// arm itself carries no position in the registry).
func TestE018_FiresOnGhostMetaengineArm(t *testing.T) {
	t.Parallel()

	projSrc := armsQuerySrc(`
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),`)

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": armsEmitSrc,
		"proj.go": projSrc,
	})
	assertSoleArmSeen(t, ctx, "task.archived")

	findings := ruletest.RunDetector(t, architecture.NewE018Detector(ctx))
	ruletest.AssertRule(t, findings, "E018", 1)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want exactly 1", len(findings))
	}

	const want = `Metaengine fold arm in "task_status_by_id" handles event type "task.archived" that nothing emits`
	if findings[0].Message != want {
		t.Errorf("message = %q, want %q", findings[0].Message, want)
	}

	if got, decl := findings[0].Position.Line, armsDeclLine(projSrc); got != decl {
		t.Errorf("anchored at line %d, want the Query declaration at line %d", got, decl)
	}

	if file := string(findings[0].Position.File); !strings.HasSuffix(file, "proj.go") {
		t.Errorf("anchored in file %q, want the declaration's file", file)
	}
}

// A struct-sample arm names a Go type, not an event-type string. The
// scanner records the sample apart from the event types
// (QueryDeclInfo.SampleTypes), so no event type of the arm reaches this
// rule and E018 stays silent for it: the mapping from the sample's type to
// the event-type string is not visible to the scanner. The fixture emits
// only "task.created", and E018 does not run without an emission.
func TestE018_NoFindingForMetaengineStructSampleArm(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": `package main

func decideCreate() {
	_ = event.New("task.created", streamID, "Task", TaskCreated{})
}
`,
		"proj.go": armsQuerySrc(`
		metaengine.OnRecord(TaskDone{}, nil),`),
	})
	assertSoleArmSeen(t, ctx)
	assertSoleArmSamples(t, ctx, "TaskDone")

	findings := ruletest.RunDetector(t, architecture.NewE018Detector(ctx))
	ruletest.AssertRule(t, findings, "E018", 0)
}

// A catalog-declared type counts as provided for arms exactly as it does for
// classic subscriptions: imported events have no local emission.
func TestE018_NoFindingWhenMetaengineArmTypeIsCataloged(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"catalog.go": armsCatalogSrc,
		"emit.go":    armsEmitSrc,
		"proj.go": armsQuerySrc(`
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),`),
	})
	assertSoleArmSeen(t, ctx, "task.archived")

	findings := ruletest.RunDetector(t, architecture.NewE018Detector(ctx))
	ruletest.AssertRule(t, findings, "E018", 0)
}

// Both projection kinds report in one run, each with its own message: the
// classic finding keeps its text beside the metaengine path.
func TestE018_ReportsClassicAndMetaengineGhosts(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": armsEmitSrc,
		"proj.go": `package main

import metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"

type TaskRow struct{}
type TaskArchived struct{}

func taskStatusByID() metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow](
		"task_status_by_id",
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),
	)
}

func subscribe(bus *Bus) {
	bus.Subscribe("task.creted", handler)
}
`,
	})

	findings := ruletest.RunDetector(t, architecture.NewE018Detector(ctx))
	ruletest.AssertRule(t, findings, "E018", 2)

	messages := make([]string, 0, len(findings))
	for _, f := range findings {
		messages = append(messages, f.Message)
	}

	for _, want := range []string{
		`Projection "subscription" handles event type "task.creted" that no decider emits`,
		`Metaengine fold arm in "task_status_by_id" handles event type "task.archived" that nothing emits`,
	} {
		if !containsPrefix(messages, want) {
			t.Errorf("no finding message starts with %q; got %q", want, messages)
		}
	}
}

// containsPrefix reports whether any message starts with prefix.
func containsPrefix(messages []string, prefix string) bool {
	for _, msg := range messages {
		if strings.HasPrefix(msg, prefix) {
			return true
		}
	}

	return false
}
