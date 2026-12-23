package correctness_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/correctness"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// C040 over metaengine fold arms: every arm of a metaengine.Query
// declaration (Registry.MetaengineProjections) is a fold case too.

// c040ArmsEmitSrc emits "task.created": C040 stays silent without any
// emission, so every fixture that expects a finding needs at least one.
const c040ArmsEmitSrc = `package main

func decideCreate() {
	_ = event.New("task.created", streamID, "Task", TaskCreated{})
}
`

// c040ArmsQuerySrc wraps fold arms in one metaengine.Query declaration, the
// shape the scanner publishes as a Registry.MetaengineProjections entry. The
// qualifier is literally `metaengine` because BuildContextFromSource has no
// type information and the package match falls back to the name.
func c040ArmsQuerySrc(arms string) string {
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

// c040ArmDeclLine returns the 1-based number of the metaengine.Query
// declaration line, where every finding over an arm must anchor.
func c040ArmDeclLine(querySrc string) int {
	before, _, _ := strings.Cut(querySrc, "metaengine.Query[any, TaskRow](")

	return strings.Count(before, "\n") + 1
}

// c040AssertSoleArmSeen pins the registry state the arm tests rely on:
// exactly one metaengine projection whose arms resolved to want, and no
// switch fold case (the fixture must not leak into the classic path).
func c040AssertSoleArmSeen(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	if n := len(ctx.Registry.MetaengineProjections); n != 1 {
		t.Fatalf("MetaengineProjections has %d entries, want 1", n)
	}

	if cases := ctx.CollectFoldCaseStrings(); len(cases) != 0 {
		t.Errorf("switch fold cases = %v, want none", cases)
	}

	if got := ctx.Registry.MetaengineProjections[0].EventTypes; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("arm EventTypes = %v, want %v", got, want)
	}
}

// c040HasMessagePrefix reports whether any message starts with prefix.
func c040HasMessagePrefix(findings []string, prefix string) bool {
	for _, msg := range findings {
		if strings.HasPrefix(msg, prefix) {
			return true
		}
	}

	return false
}

// A fold arm naming a type nobody emits is a dead arm: one finding, anchored
// at the Query declaration (the arm itself carries no position in the
// registry).
func TestC040_DeadMetaengineArm(t *testing.T) {
	t.Parallel()

	projSrc := c040ArmsQuerySrc(`
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),`)

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": c040ArmsEmitSrc,
		"proj.go": projSrc,
	})
	c040AssertSoleArmSeen(t, ctx, "task.archived")

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 1)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want exactly 1", len(findings))
	}

	const want = `Dead metaengine fold arm in "task_status_by_id": event type "task.archived" is never emitted`
	if findings[0].Message != want {
		t.Errorf("message = %q, want %q", findings[0].Message, want)
	}

	if got, decl := findings[0].Position.Line, c040ArmDeclLine(projSrc); got != decl {
		t.Errorf("anchored at line %d, want the Query declaration at line %d", got, decl)
	}

	if file := string(findings[0].Position.File); !strings.HasSuffix(file, "proj.go") {
		t.Errorf("anchored in file %q, want the declaration's file", file)
	}
}

// The same arm is alive once the type is emitted.
func TestC040_NoFindingWhenMetaengineArmTypeIsEmitted(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": `package main

func decideCreate() {
	_ = event.New("task.created", streamID, "Task", TaskCreated{})
	_ = event.New("task.archived", streamID, "Task", TaskArchived{})
}
`,
		"proj.go": c040ArmsQuerySrc(`
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),`),
	})
	c040AssertSoleArmSeen(t, ctx, "task.archived")

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 0)
}

// A struct-sample arm names a Go type, not an event-type string; that type
// being an event.New payload means the event IS emitted.
func TestC040_NoFindingWhenMetaengineArmIsAStructSample(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": `package main

func decideDone() {
	_ = event.New("task.done", streamID, "Task", 1, TaskDone{})
}
`,
		"proj.go": c040ArmsQuerySrc(`
		metaengine.On(TaskDone{}, nil),`),
	})
	c040AssertSoleArmSeen(t, ctx, "TaskDone")

	if !ctx.Registry.EventPayloadTypes["TaskDone"] {
		t.Fatal("fixture must record TaskDone as an emitted payload")
	}

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 0)
}

// A catalog-declared type counts as provided for arms exactly as it does for
// switch cases: an imported event has no local emission.
func TestC040_NoFindingWhenMetaengineArmTypeIsCataloged(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"catalog.go": `package main

func register() {
	catalog.Event("task.archived", "Task was archived")
}
`,
		"emit.go": c040ArmsEmitSrc,
		"proj.go": c040ArmsQuerySrc(`
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),`),
	})
	c040AssertSoleArmSeen(t, ctx, "task.archived")

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 0)
}

// The no-emission gate covers arms too: without any emission the linter may
// only see the fold side, so a dead arm cannot be told from an unscanned
// producer.
func TestC040_NoFindingOnMetaengineArmWithoutEmissions(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"proj.go": c040ArmsQuerySrc(`
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),`),
	})
	c040AssertSoleArmSeen(t, ctx, "task.archived")

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 0)
}

// Both fold shapes report in one run, each with its own message.
func TestC040_ReportsSwitchCasesAndMetaengineArms(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": `package main

func decide() {
	_ = event.New("task.created", streamID, "Task", TaskCreated{})
	_ = event.New("user.created", streamID, "User", UserCreated{})
}
`,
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

func foldUser(state State, evt event.Event) (State, error) {
	switch evt.Type() {
	case "user.created":
	case "user.deleted":
	}
	return state, nil
}
`,
	})

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 2)

	messages := make([]string, 0, len(findings))
	for _, f := range findings {
		messages = append(messages, f.Message)
	}

	if !c040HasMessagePrefix(messages, `Fold case "user.deleted" in foldUser is never emitted`) {
		t.Errorf("no finding for the dead switch case; got %q", messages)
	}

	if !c040HasMessagePrefix(messages, `Dead metaengine fold arm in "task_status_by_id": event type "task.archived"`) {
		t.Errorf("no finding for the dead metaengine arm; got %q", messages)
	}
}
