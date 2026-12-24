package correctness_test

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-finding"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/correctness"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// C040 and the fold arms of a metaengine.Query declaration
// (Registry.MetaengineProjections): an arm is both a subscription and a
// fold case, so one rule owns it. E018 does, with one finding per ghost
// arm; C040 reports switch fold cases only and stays silent on arms.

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

// c040DeadArmSrc declares one dead arm: "task.archived" is neither emitted
// nor catalog-declared in any fixture of this file.
func c040DeadArmSrc() string {
	return c040ArmsQuerySrc(`
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),`)
}

// c040ArmsFoldSrc declares a switch fold with one handled case
// ("user.created", emitted) and one dead case ("user.deleted").
const c040ArmsFoldSrc = `package main

func foldUser(state State, evt event.Event) (State, error) {
	switch evt.Type() {
	case "user.created":
	case "user.deleted":
	}
	return state, nil
}
`

// c040ArmsTwinFoldSrc declares a switch fold whose single case is the same
// string a metaengine arm handles and an emission emits.
const c040ArmsTwinFoldSrc = `package main

func foldTask(state State, evt event.Event) (State, error) {
	switch evt.Type() {
	case "task.created":
	}
	return state, nil
}
`

// c040TwinArmSrc declares one string arm for "task.created", the same string
// c040ArmsTwinFoldSrc switches on and c040ArmsEmitSrc emits.
func c040TwinArmSrc() string {
	return c040ArmsQuerySrc(`
		metaengine.OnTyped("task.created", TaskDone{}, nil),`)
}

// c040ArmsUserEmitSrc emits "task.created" and "user.created": the former
// opens C040's gate, the latter is the fold's handled case.
const c040ArmsUserEmitSrc = `package main

func decide() {
	_ = event.New("task.created", streamID, "Task", TaskCreated{})
	_ = event.New("user.created", streamID, "User", UserCreated{})
}
`

// c040AssertSoleArmSeen pins the registry state the arm tests rely on:
// exactly one metaengine projection whose arms resolved to want, and no
// classic projection (the fixture must not leak into the classic path).
func c040AssertSoleArmSeen(t *testing.T, ctx *analyzer.AnalysisContext, want ...string) {
	t.Helper()

	if n := len(ctx.Registry.MetaengineProjections); n != 1 {
		t.Fatalf("MetaengineProjections has %d entries, want 1", n)
	}

	if n := len(ctx.Registry.Projections); n != 0 {
		t.Errorf("Projections has %d entries, want none", n)
	}

	if got := ctx.Registry.MetaengineProjections[0].EventTypes; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("arm EventTypes = %v, want %v", got, want)
	}
}

// c040LineOf returns the 1-based number of the line holding needle in src.
func c040LineOf(src, needle string) int {
	before, _, _ := strings.Cut(src, needle)

	return strings.Count(before, "\n") + 1
}

// A dead metaengine arm is E018's finding, one per ghost arm: C040 reports
// nothing for it, so the two rules cannot fire at the same position.
func TestC040_DeadMetaengineArmIsNotReported(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": c040ArmsEmitSrc,
		"proj.go": c040DeadArmSrc(),
	})
	c040AssertSoleArmSeen(t, ctx, "task.archived")

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 0)
}

// A dead switch fold case beside that arm is still C040's: exactly one
// finding, the case's own, anchored at its case label rather than at the
// Query declaration.
func TestC040_DeadSwitchCaseIsReportedBesideMetaengineArm(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": c040ArmsUserEmitSrc,
		"fold.go": c040ArmsFoldSrc,
		"proj.go": c040DeadArmSrc(),
	})
	c040AssertSoleArmSeen(t, ctx, "task.archived")

	if cases := ctx.CollectFoldCaseStrings(); len(cases) != 2 {
		t.Fatalf("switch fold cases = %v, want the handled and the dead one", cases)
	}

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 1)
	if len(findings) != 1 {
		t.Fatalf("got %d findings, want exactly 1", len(findings))
	}

	c040AssertDeadCaseFinding(t, findings[0])
}

// A switch fold case that a metaengine string arm also handles, with that
// same string emitted, is a legitimate triple of case, arm and emission: no
// C040 finding for the case (parity with C038's handled set).
func TestC040_TwinCaseAndStringArmIsNotReported(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"emit.go": c040ArmsEmitSrc,
		"fold.go": c040ArmsTwinFoldSrc,
		"proj.go": c040TwinArmSrc(),
	})
	c040AssertSoleArmSeen(t, ctx, "task.created")

	findings := ruletest.RunDetector(t, correctness.NewC040Detector(ctx))
	ruletest.AssertRule(t, findings, "C040", 0)
}

// c040AssertDeadCaseFinding checks that f is the fold's dead case: its
// message, and its position at the "user.deleted" label in the fold's file.
func c040AssertDeadCaseFinding(t *testing.T, f finding.Finding) {
	t.Helper()

	const want = `Fold case "user.deleted" in foldUser is never emitted`
	if !strings.HasPrefix(f.Message, want) {
		t.Errorf("message = %q, want it to start with %q", f.Message, want)
	}

	if file := string(f.Position.File); !strings.HasSuffix(file, "fold.go") {
		t.Errorf("anchored in file %q, want the fold's file", file)
	}

	wantLine := c040LineOf(c040ArmsFoldSrc, `case "user.deleted":`)
	if f.Position.Line != wantLine {
		t.Errorf("anchored at line %d, want the dead case's label at line %d", f.Position.Line, wantLine)
	}
}
