package analyzer_test

import (
	"slices"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// autoCRUDStubSrc is the metaengine stub for the typed fixtures: the
// sample-taking auto-projection constructors next to the Query declaration
// and OnRecord the coexistence test needs.
const autoCRUDStubSrc = `package metaengine

type QueryDecl[Q, R any] struct{}

type Fold struct{}

func Query[Q, R any](name string, args ...any) QueryDecl[Q, R] {
	return QueryDecl[Q, R]{}
}

func OnRecord[E any](sample E, handler any) Fold { return Fold{} }

func AutoCRUDByConvention[R any](keyField string, samples ...any) ([]Fold, error) {
	return nil, nil
}

type NamedSample struct{}

func NamedEvent(eventType string, sample any) NamedSample { return NamedSample{} }

func AutoCRUDByNamedEvents[R any](keyField string, samples ...NamedSample) ([]Fold, error) {
	return nil, nil
}
`

// unrelatedMetaengineStubSrc is another package that is merely NAMED
// metaengine: its import path carries no go-cqrs-lite fragment, so the typed
// qualifier resolution must reject it.
const unrelatedMetaengineStubSrc = `package metaengine

type Fold struct{}

func AutoCRUDByConvention[R any](keyField string, samples ...any) ([]Fold, error) {
	return nil, nil
}
`

// autoCRUDByConventionSrc mirrors example/metaengine-quickstart/main.go: the
// samples declare exactly which event types the auto-generated projection
// handles. "task.updated" and the updated variable are not composite
// literals: a string argument and a variable are no samples and must not be
// recorded.
const autoCRUDByConventionSrc = `package app

import metaengine "test.example/go-cqrs-lite/metaengine"

type TaskView struct{}
type TaskCreated struct{}
type TaskUpdated struct{}

func build() ([]metaengine.Fold, error) {
	updated := TaskUpdated{} // a variable, not a sample literal

	return metaengine.AutoCRUDByConvention[TaskView]("ID",
		TaskCreated{}, "task.updated", updated, TaskUpdated{})
}

var _ = build
`

// The samples of AutoCRUDByConvention are the handled event types of the
// auto-generated projection: they must surface as one MetaengineProjections
// entry named after the view and as the QueryDeclInfo SampleTypes the rules
// read, with the event-type list staying empty (a sample names a Go type,
// not an event-type string).
func TestMetaengineAutoCRUD_SamplesAreRecordedAsHandledTypes(t *testing.T) {
	t.Parallel()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"go-cqrs-lite/metaengine/fold.go": autoCRUDStubSrc,
		"app/projections.go":              autoCRUDByConventionSrc,
	})
	defer cleanup()

	if n := len(ctx.Registry.MetaengineQueries); n != 1 {
		t.Fatalf("MetaengineQueries has %d entries, want 1", n)
	}

	query := ctx.Registry.MetaengineQueries[0]
	if !slices.Equal(query.SampleTypes, []string{"TaskCreated", "TaskUpdated"}) {
		t.Errorf("SampleTypes = %v, want the composite-literal samples only", query.SampleTypes)
	}

	if len(query.EventTypes) != 0 {
		t.Errorf("EventTypes = %v, want none: a sample names a Go type, not an event type", query.EventTypes)
	}

	if query.ResultType != "TaskView" || query.File == "" || query.Line == 0 {
		t.Errorf("declaration = %q at %s:%d, want the view type at the call site",
			query.ResultType, query.File, query.Line)
	}

	if n := len(ctx.Registry.MetaengineProjections); n != 1 {
		t.Fatalf("MetaengineProjections has %d entries, want 1", n)
	}

	proj := ctx.Registry.MetaengineProjections[0]
	if proj.Name != "AutoCRUD:TaskView" {
		t.Errorf("projection Name = %q, want AutoCRUD:TaskView", proj.Name)
	}

	if len(proj.EventTypes) != 0 || proj.Pos.Line == 0 {
		t.Errorf("projection at %s:%d has EventTypes %v, want the call site without event types",
			proj.File, proj.Pos.Line, proj.EventTypes)
	}

	if proj.Package != "test.example/app" {
		t.Errorf("projection Package = %q, want the declaring package", proj.Package)
	}
}

// unrelatedQualifierAutoCRUDSrc calls an AutoCRUDByConvention declared by
// another module's metaengine package: the qualifier's name matches, its
// import path does not, so nothing may be recorded.
const unrelatedQualifierAutoCRUDSrc = `package app

import metaengine "test.example/unrelated/metaengine"

type TaskView struct{}
type TaskCreated struct{}

func build() ([]metaengine.Fold, error) {
	return metaengine.AutoCRUDByConvention[TaskView]("ID", TaskCreated{})
}

var _ = build
`

func TestMetaengineAutoCRUD_UnrelatedQualifierRecordsNothing(t *testing.T) {
	t.Parallel()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"go-cqrs-lite/metaengine/fold.go": autoCRUDStubSrc,
		"unrelated/metaengine/fake.go":    unrelatedMetaengineStubSrc,
		"app/projections.go":              unrelatedQualifierAutoCRUDSrc,
	})
	defer cleanup()

	if n := len(ctx.Registry.MetaengineProjections); n != 0 {
		t.Errorf("MetaengineProjections has %d entries, want none for an unrelated package", n)
	}

	if n := len(ctx.Registry.MetaengineQueries); n != 0 {
		t.Errorf("MetaengineQueries has %d entries, want none for an unrelated package", n)
	}
}

// autoCRUDNextToQuerySrc declares the auto projection beside an explicit
// metaengine.Query in one file: both must land in the registry, the Query's
// own projection untouched by the auto entry.
const autoCRUDNextToQuerySrc = `package app

import metaengine "test.example/go-cqrs-lite/metaengine"

type TaskView struct{}
type TaskCreated struct{}
type TaskRow struct{}

func build() ([]metaengine.Fold, error) {
	return metaengine.AutoCRUDByConvention[TaskView]("ID", TaskCreated{})
}

func declare() metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow]("tasks",
		metaengine.OnRecord(TaskCreated{}, nil))
}

var (
	_ = build
	_ = declare
)
`

func TestMetaengineAutoCRUD_CoexistsWithExplicitQueryDeclaration(t *testing.T) {
	t.Parallel()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"go-cqrs-lite/metaengine/fold.go": autoCRUDStubSrc,
		"app/projections.go":              autoCRUDNextToQuerySrc,
	})
	defer cleanup()

	if n := len(ctx.Registry.MetaengineQueries); n != 2 {
		t.Fatalf("MetaengineQueries has %d entries, want the auto projection and the Query", n)
	}

	auto, declared := false, false

	for _, query := range ctx.Registry.MetaengineQueries {
		switch query.ResultType {
		case "TaskView":
			auto = slices.Equal(query.SampleTypes, []string{"TaskCreated"}) && len(query.EventTypes) == 0
		case "TaskRow":
			declared = slices.Equal(query.SampleTypes, []string{"TaskCreated"})
		}
	}

	if !auto || !declared {
		t.Errorf("auto projection recorded: %v, explicit Query recorded: %v, want both", auto, declared)
	}

	if n := len(ctx.Registry.MetaengineProjections); n != 2 {
		t.Fatalf("MetaengineProjections has %d entries, want 2", n)
	}

	names := []string{
		ctx.Registry.MetaengineProjections[0].Name,
		ctx.Registry.MetaengineProjections[1].Name,
	}
	slices.Sort(names)

	if !slices.Equal(names, []string{"AutoCRUD:TaskView", "tasks"}) {
		t.Errorf("projection names = %v, want AutoCRUD:TaskView and the collection", names)
	}
}

// autoCRUDByNamedEventsSrc passes the samples wrapped in NamedEvent calls:
// the wrapper carries the wire event type, the sample stays the Go type name
// the entry records.
const autoCRUDByNamedEventsSrc = `package app

import metaengine "test.example/go-cqrs-lite/metaengine"

type TaskView struct{}
type TaskCreated struct{}
type TaskUpdated struct{}

func build() ([]metaengine.Fold, error) {
	return metaengine.AutoCRUDByNamedEvents[TaskView]("ID",
		metaengine.NamedEvent("task.created", TaskCreated{}),
		metaengine.NamedEvent("task.updated", TaskUpdated{}),
	)
}

var _ = build
`

func TestMetaengineAutoCRUD_NamedEventsSamplesAreRecorded(t *testing.T) {
	t.Parallel()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"go-cqrs-lite/metaengine/fold.go": autoCRUDStubSrc,
		"app/projections.go":              autoCRUDByNamedEventsSrc,
	})
	defer cleanup()

	if n := len(ctx.Registry.MetaengineQueries); n != 1 {
		t.Fatalf("MetaengineQueries has %d entries, want 1", n)
	}

	query := ctx.Registry.MetaengineQueries[0]
	if !slices.Equal(query.SampleTypes, []string{"TaskCreated", "TaskUpdated"}) {
		t.Errorf("SampleTypes = %v, want the NamedEvent samples", query.SampleTypes)
	}

	if len(query.EventTypes) != 0 {
		t.Errorf("EventTypes = %v, want none: the entry carries sample type names", query.EventTypes)
	}

	if n := len(ctx.Registry.MetaengineProjections); n != 1 {
		t.Fatalf("MetaengineProjections has %d entries, want 1", n)
	}

	if name := ctx.Registry.MetaengineProjections[0].Name; name != "AutoCRUD:TaskView" {
		t.Errorf("projection Name = %q, want AutoCRUD:TaskView", name)
	}
}
