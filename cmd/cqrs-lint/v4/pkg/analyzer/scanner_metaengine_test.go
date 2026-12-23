package analyzer_test

import (
	"slices"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// taskEventConsts declares event-type constants in the only form the
// scanner's const table (TypeConstValues) records: a typed const with a
// literal value. Neither event.Type("...") nor an untyped string constant
// lands in that table.
const taskEventConsts = `package app

import "github.com/larsartmann/go-cqrs-lite/event/v4"

const (
	EvtTaskCreated  event.Type = "task.created"
	EvtTaskStarted  event.Type = "task.started"
	EvtTaskDone     event.Type = "task.done"
	EvtTaskArchived event.Type = "task.archived"
)
`

// queryWithArms wraps fold arms in one metaengine.Query declaration. The
// qualifier is literally `metaengine` because BuildContextFromSource has no
// type information, so the package match falls back to the name. statusRow
// is the example/taskmanager handler shape: a CALL to a generic helper, not
// a function literal.
func queryWithArms(arms string) string {
	return `package app

import metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"

const taskStatusCollection = "task_status_by_id"

type TaskRow struct{}
type TaskCreatedPayload struct{}

func statusRow[P any](status string) func(any, P) (string, TaskRow) {
	return func(_ any, e P) (string, TaskRow) { return "", TaskRow{} }
}

func taskStatusByID() metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow](
		taskStatusCollection,
` + arms + `
	)
}
`
}

// soleMetaengineQuery returns the registry's single Query declaration.
func soleMetaengineQuery(t *testing.T, ctx *analyzer.AnalysisContext) analyzer.QueryDeclInfo {
	t.Helper()

	if len(ctx.Registry.MetaengineQueries) != 1 {
		t.Fatalf("MetaengineQueries has %d entries, want 1", len(ctx.Registry.MetaengineQueries))
	}

	return ctx.Registry.MetaengineQueries[0]
}

// assertFoldArms checks a declaration's arm count and resolved event types.
func assertFoldArms(t *testing.T, query analyzer.QueryDeclInfo, arms int, want []string) {
	t.Helper()

	if query.FoldArms != arms {
		t.Errorf("FoldArms = %d, want %d", query.FoldArms, arms)
	}

	if !slices.Equal(query.EventTypes, want) {
		t.Errorf("EventTypes = %v, want %v", query.EventTypes, want)
	}
}

// soleMetaengineProjection returns the single MetaengineProjections entry and
// checks that the classic Projections slice stayed untouched.
func soleMetaengineProjection(t *testing.T, ctx *analyzer.AnalysisContext) analyzer.ProjectionInfo {
	t.Helper()

	if n := len(ctx.Registry.MetaengineProjections); n != 1 {
		t.Fatalf("MetaengineProjections has %d entries, want 1", n)
	}

	if len(ctx.Registry.Projections) != 0 {
		t.Errorf("Projections has %d entries: fold arms must not be appended there", len(ctx.Registry.Projections))
	}

	return ctx.Registry.MetaengineProjections[0]
}

func TestMetaengineFoldArms_ConstArmsResolveInSourceOrder(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		// projections.go sorts before z_events.go, so the constants are
		// scanned AFTER the declaration: only a post-pass can resolve them.
		"app/projections.go": queryWithArms(`
		metaengine.OnRecordTyped(string(EvtTaskCreated), TaskCreatedPayload{}, statusRow[TaskCreatedPayload]("pending")),
		metaengine.OnRecordTyped(string(EvtTaskStarted), TaskCreatedPayload{}, nil),
		metaengine.OnRecordTyped(string(EvtTaskDone), TaskCreatedPayload{}, nil),
		metaengine.OnRecordTyped(string(EvtTaskArchived), TaskCreatedPayload{}, nil),
		metaengine.OnRecordTyped(eventName(EvtTaskDeleted), TaskCreatedPayload{}, nil),
		metaengine.Volume(10_000),`),
		"app/z_events.go": taskEventConsts,
	})

	// The call-shaped arm counts but stays unresolved; Volume is an option.
	want := []string{"task.created", "task.started", "task.done", "task.archived"}
	assertFoldArms(t, soleMetaengineQuery(t, ctx), 5, want)

	proj := soleMetaengineProjection(t, ctx)
	if proj.Name != "taskStatusCollection" || proj.File != "app/projections.go" || proj.Package == "" {
		t.Errorf("projection = %q at %s (%s), want the collection at its declaration site",
			proj.Name, proj.File, proj.Package)
	}

	if proj.Pos.Line == 0 || !slices.Equal(proj.EventTypes, want) {
		t.Errorf("projection line %d, EventTypes %v; want the declaration line and %v",
			proj.Pos.Line, proj.EventTypes, want)
	}
}

func TestMetaengineFoldArms_LiteralAndStructSampleArmsAreRecorded(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/projections.go": queryWithArms(`
		metaengine.OnRecord(&TaskDone{}, func(_ any, e TaskDone) metaengine.Delta {
			return metaengine.Delta{}
		}),
		metaengine.OnTyped("task.archived", TaskArchived{}, nil),
		metaengine.On(TaskStarted{}, nil),`),
	})

	// A struct sample records its type name, pointer form included.
	want := []string{"TaskDone", "task.archived", "TaskStarted"}
	assertFoldArms(t, soleMetaengineQuery(t, ctx), 3, want)

	if proj := soleMetaengineProjection(t, ctx); !slices.Equal(proj.EventTypes, want) {
		t.Errorf("projection EventTypes = %v, want %v", proj.EventTypes, want)
	}
}

// otherPackageArmsSrc declares one real arm next to two look-alikes: another
// package's OnRecord and an unqualified OnRecord.
const otherPackageArmsSrc = `package app

import (
	projections "example.com/projections/v4"
	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

type TaskRow struct{}

func taskStatusByID() metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow](
		"task_status_by_id",
		projections.OnRecord(TaskDone{}, nil),
		OnRecord(TaskStarted{}, nil),
		metaengine.OnRecordTyped("task.done", TaskDone{}, nil),
	)
}
`

// twoQueriesSrc declares an option-only Query before an armed one.
const twoQueriesSrc = `package app

import metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"

type TaskRow struct{}
type TaskTitleRow struct{}

func taskStatusByID() metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow]("task_status_by_id", metaengine.Volume(10_000))
}

func taskTitles() metaengine.QueryDecl[any, TaskTitleRow] {
	return metaengine.Query[any, TaskTitleRow](
		"task_titles",
		metaengine.OnTyped("task.title_updated", TaskTitleRow{}, nil),
	)
}
`

func TestMetaengineFoldArms_OnlyMetaengineQualifiedArmsCount(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/projections.go": otherPackageArmsSrc,
	})

	// Another package's OnRecord and the unqualified call are not arms:
	// neither is counted nor resolved.
	assertFoldArms(t, soleMetaengineQuery(t, ctx), 1, []string{"task.done"})
	soleMetaengineProjection(t, ctx)
}

func TestMetaengineFoldArms_QueryWithoutArmsYieldsNoEntry(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"app/projections.go": twoQueriesSrc,
	})

	if len(ctx.Registry.MetaengineQueries) != 2 {
		t.Fatalf("MetaengineQueries has %d entries, want 2", len(ctx.Registry.MetaengineQueries))
	}

	// Declarations stay in file order: the option-only Query comes first.
	assertFoldArms(t, ctx.Registry.MetaengineQueries[0], 0, nil)

	if proj := soleMetaengineProjection(t, ctx); proj.Name != "task_titles" {
		t.Errorf("projection Name = %q, want the one declaration that has an arm", proj.Name)
	}
}

// Stub packages for the typed fixture. BuildContextWithTypes writes them under
// the temp module test.example, so their full import paths contain their
// go-cqrs-lite fragment and the typed qualifier resolution accepts them
// exactly as it accepts the real ones.
const (
	metaengineStubSrc = `package metaengine

type QueryDecl[Q, R any] struct{}

type Fold struct{}

func Query[Q, R any](name string, args ...any) QueryDecl[Q, R] {
	return QueryDecl[Q, R]{}
}

func On[E any](sample E, handler any) Fold { return Fold{} }

func OnTyped[E any](eventType string, sample E, handler any) Fold { return Fold{} }

func OnRecord[E any](sample E, handler any) Fold { return Fold{} }

func OnRecordTyped[E any](eventType string, sample E, handler any) Fold { return Fold{} }
`
	eventStubSrc = `package event

type Type string
`

	// variableEventTypeSrc arms one Query with a PARAMETER (a variable, so
	// the arm names no constant) and with the example apps' constant form: a
	// call value the scanner's const table does not carry, so only the type
	// checker knows it.
	variableEventTypeSrc = `package app

import (
	"test.example/go-cqrs-lite/event"
	"test.example/go-cqrs-lite/metaengine"
)

type TaskRow struct{}

const evtTaskDone = event.Type("task.done")

func declare(eventType string) metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow](
		"task_status_by_id",
		metaengine.OnTyped(eventType, TaskRow{}, nil),
		metaengine.OnRecordTyped(string(evtTaskDone), TaskRow{}, nil),
	)
}

var _ = declare
`
)

func TestMetaengineFoldArms_VariableEventTypeIsCountedButNotResolved(t *testing.T) {
	t.Parallel()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"go-cqrs-lite/metaengine/fold.go": metaengineStubSrc,
		"go-cqrs-lite/event/event.go":     eventStubSrc,
		"app/projections.go":              variableEventTypeSrc,
	})
	defer cleanup()

	assertFoldArms(t, soleMetaengineQuery(t, ctx), 2, []string{"task.done"})

	proj := soleMetaengineProjection(t, ctx)
	if proj.Name != "task_status_by_id" || proj.Package != "test.example/app" {
		t.Errorf("projection = %q in package %q, want the collection in the declaring package",
			proj.Name, proj.Package)
	}
}
