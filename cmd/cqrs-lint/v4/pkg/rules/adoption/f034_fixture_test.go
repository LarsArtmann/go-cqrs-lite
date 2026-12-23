package adoption_test

// Stub packages for F034's typed fixtures. BuildContextWithTypes writes them
// under the temp module test.example, so their full import paths contain the
// go-cqrs-lite fragment and the typed qualifier resolution accepts them
// exactly as it accepts the real ones (mirrors the analyzer's pushdown
// fixture).
const (
	f034SystemStubSrc = `package system

import "context"

type System struct{}

type SortOrder bool

const Asc SortOrder = false

type FindOption func()

func OrderBy(field string, order SortOrder) FindOption { return nil }

func Where(field string, value any) FindOption { return nil }

func Limit(n int) FindOption { return nil }

func Find[R any](ctx context.Context, sys *System, name string, opts ...FindOption) ([]R, error) {
	return nil, nil
}
`
	f034MetaengineStubSrc = `package metaengine

import "context"

type Store struct{}

type QueryDecl[Q, R any] struct{}

type Fold struct{}

const FilterEq = "eq"

type ScanOption func()

func Query[Q, R any](name string, args ...any) QueryDecl[Q, R] {
	return QueryDecl[Q, R]{}
}

func SortOnField[R any](column string, desc bool) Fold { return Fold{} }

func FilterOnField[R any](column string, op string) Fold { return Fold{} }

func WithSort(column string, desc bool) ScanOption { return nil }

func WithFilter(column string, op string, value any) ScanOption { return nil }

type TypedReader[V any] struct{}

func NewReader[V any](store *Store, collection string) *TypedReader[V] {
	return &TypedReader[V]{}
}

func (r *TypedReader[V]) Scan(ctx context.Context, opts ...ScanOption) ([]V, error) {
	return nil, nil
}
`
	// f034LookalikeStubSrc mirrors the system surface in ANOTHER package:
	// its Find is not the pushdown-reading one, whatever name the consumer
	// imports it under.
	f034LookalikeStubSrc = `package findx

import "context"

type System struct{}

type FindOption func()

func OrderBy(field string, desc bool) FindOption { return nil }

func Find[R any](ctx context.Context, sys *System, name string, opts ...FindOption) ([]R, error) {
	return nil, nil
}
`
)

// f034ConstCollectionSrc names the collection through an untyped string
// constant on both sides (only the type checker knows its value) and reads
// it through system.Find with readOptions.
func f034ConstCollectionSrc(readOptions string) string {
	return `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
	"test.example/go-cqrs-lite/system"
)

type findTasks struct{}
type TaskView struct{}

const tasksCollection = "tasks"

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		tasksCollection,
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func tasks(ctx context.Context, sys *system.System) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, tasksCollection, ` + readOptions + `)
}
`
}

// f034ReaderScanSrc declares a filtered Query and reads through a typed
// reader whose value type is readerValueType: with the Query's result type
// the read applies the pushdown, with any other type it reads another
// collection's rows.
func f034ReaderScanSrc(readerValueType string) string {
	return `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
)

type findTasks struct{}
type TaskView struct{}
type OtherView struct{}

func taskViewsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"task_views",
		metaengine.FilterOnField[TaskView]("status", metaengine.FilterEq),
	)
}

func openTaskViews(ctx context.Context, store *metaengine.Store) {
	reader := metaengine.NewReader[` + readerValueType + `](store, "task_views")
	_, _ = reader.Scan(ctx, metaengine.WithSort("priority", false))
}
`
}

// f034LookalikeFindSrc declares a sorted Query over "tasks" and reads it
// through ANOTHER package's Find imported under the name `system`: the
// qualifier must resolve by import path, so that read applies nothing.
// realImport and realRead add the real system package under an alias and a
// read through it: the control proving the declaration is seen at all.
func f034LookalikeFindSrc(realImport, realRead string) string {
	return `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"` + realImport + `
	system "test.example/findx"
)

type findTasks struct{}
type TaskView struct{}

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"tasks",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func viaLookalike(ctx context.Context, other *system.System) {
	_, _ = system.Find[TaskView](ctx, other, "tasks", system.OrderBy("priority", true))
}
` + realRead
}

// f034RealSystemImport is the real system package under an alias, for the
// lookalike fixture's control.
const f034RealSystemImport = "\n\tcqrssystem \"test.example/go-cqrs-lite/system\""

// f034RealSystemRead reads "tasks" through the real system package with a
// Where, for the lookalike fixture's control.
const f034RealSystemRead = `
func viaRealSystem(ctx context.Context, sys *cqrssystem.System) {
	_, _ = cqrssystem.Find[TaskView](ctx, sys, "tasks", cqrssystem.Where("status", "open"))
}
`

// f034SortDecl is the declaration option under test: SortOnField on the
// collection's result type.
const f034SortDecl = "\t\tmetaengine.SortOnField[TaskView](\"priority\", false),\n"

// f034SyntaxSrc declares a Query over "tasks" with declOptions and, when
// readOptions is not empty, reads the collection through system.Find with
// those options. The qualifiers are literally `metaengine`/`system` because
// BuildContextFromSource has no type information: the package match falls
// back to the name. That builder never type-checks, so the system import is
// harmless in the variant that reads nothing.
func f034SyntaxSrc(declOptions, readOptions string) string {
	src := `package app

import (
	"context"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	system "github.com/larsartmann/go-cqrs-lite/system/v4"
)

type findTasks struct{}
type TaskView struct{}

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"tasks",
` + declOptions + `	)
}
`
	if readOptions == "" {
		return src
	}

	return src + `
func tasks(ctx context.Context, sys *system.System) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, "tasks", ` + readOptions + `)
}
`
}

// f034TwoCollectionsSrc declares a sorted "tasks" Query nobody applies and a
// filtered "notes" Query whose read passes system.Where.
func f034TwoCollectionsSrc() string {
	return `package app

import (
	"context"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	system "github.com/larsartmann/go-cqrs-lite/system/v4"
)

type findTasks struct{}
type findNotes struct{}
type TaskView struct{}
type NoteView struct{}

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"tasks",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func notesQuery() metaengine.QueryDecl[findNotes, NoteView] {
	return metaengine.Query[findNotes, NoteView](
		"notes",
		metaengine.FilterOnField[NoteView]("status", metaengine.FilterEq),
	)
}

func read(ctx context.Context, sys *system.System) {
	_, _ = system.Find[TaskView](ctx, sys, "tasks", system.Limit(10))
	_, _ = system.Find[NoteView](ctx, sys, "notes", system.Where("status", "open"))
}
`
}
