package analyzer_test

// Stub packages for the typed fixtures. BuildContextWithTypes writes them
// under the temp module test.example, so their full import paths contain the
// go-cqrs-lite fragment and the typed qualifier resolution accepts them
// exactly as it accepts the real ones (the fold-arm stubs' trick).
const (
	pushdownSystemStubSrc = `package system

import "context"

type System struct{}

type SortOrder bool

type FindOption func()

func OrderBy(field string, order SortOrder) FindOption { return nil }

func Where(field string, value any) FindOption { return nil }

func Limit(n int) FindOption { return nil }

func Find[R any](ctx context.Context, sys *System, name string, opts ...FindOption) ([]R, error) {
	return nil, nil
}
`
	pushdownMetaengineStubSrc = `package metaengine

import "context"

type Store struct{}

type QueryDecl[Q, R any] struct{}

type Fold struct{}

type ScanOption func()

func Query[Q, R any](name string, args ...any) QueryDecl[Q, R] {
	return QueryDecl[Q, R]{}
}

func SortOnField[R any](column string, desc bool) Fold { return Fold{} }

func WithSort(column string, desc bool) ScanOption { return nil }

func WithSortColumns(cols ...SortColumn) ScanOption { return nil }

func WithFilter(column string, op string, value any) ScanOption { return nil }

func WithLimit(n int) ScanOption { return nil }

type SortColumn struct {
	Column string
	Desc   bool
}

type TypedReader[V any] struct{}

func NewReader[V any](store *Store, collection string) *TypedReader[V] {
	return &TypedReader[V]{}
}

func (r *TypedReader[V]) Scan(ctx context.Context, opts ...ScanOption) ([]V, error) {
	return nil, nil
}

func (r *TypedReader[V]) Count(ctx context.Context, opts ...ScanOption) (int, error) {
	return 0, nil
}
`
	// lookalikeStubSrc mirrors the system and reader surface in ANOTHER
	// package: its Find and its TypedReader are not the pushdown-reading
	// ones, whatever name the consumer imports them under.
	lookalikeStubSrc = `package findx

import "context"

type System struct{}

type FindOption func()

func OrderBy(field string, desc bool) FindOption { return nil }

func Find[R any](ctx context.Context, sys *System, name string, opts ...FindOption) ([]R, error) {
	return nil, nil
}

type TypedReader[V any] struct{}

func (r *TypedReader[V]) Scan(ctx context.Context, opts ...any) {}
`
)

// constCollectionReadSrc names the collection through an untyped string
// constant on both sides: only the type checker knows its value (the
// scanner's const table carries typed command/query/event constants alone).
// byName is the negative control: a parameter is never a key.
const constCollectionReadSrc = `package app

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
	return system.Find[TaskView](ctx, sys, string(tasksCollection), system.OrderBy("priority", true))
}

func byName(ctx context.Context, sys *system.System, collection string) ([]TaskView, error) {
	return system.Find[TaskView](ctx, sys, collection, system.OrderBy("priority", true))
}
`

// readerScanSrc reads through typed readers only: nothing names the
// collection "task_views" at a read, so the evidence is the value type name.
const readerScanSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
)

type findTasks struct{}
type TaskView struct{}

func taskViewsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"task_views",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func openTaskViews(ctx context.Context, store *metaengine.Store) {
	reader := metaengine.NewReader[TaskView](store, "task_views")
	_, _ = reader.Scan(ctx, metaengine.WithSort("priority", false))

	// The chained NewReader receiver carries the same static type.
	_, _ = metaengine.NewReader[TaskView](store, "task_views").Count(
		ctx, metaengine.WithFilter("status", "eq", "open"))
}
`

// lookalikeFindSrc reads through another package's Find imported under the
// name `system`, next to the real system package under an alias: the typed
// qualifier resolution must follow the import path, not the name.
const lookalikeFindSrc = `package app

import (
	"context"

	system "test.example/findx"
	cqrssystem "test.example/go-cqrs-lite/system"
)

type TaskView struct{}

func reads(ctx context.Context, sys *cqrssystem.System, other *system.System) {
	_, _ = system.Find[TaskView](ctx, other, "lookalike_tasks", system.OrderBy("priority", true))
	_, _ = cqrssystem.Find[TaskView](ctx, sys, "aliased_tasks", cqrssystem.OrderBy("priority", true))
}
`

// detachedWithSortSrc declares a sorted Query but never applies the option
// at a read: the option is spread in from a parameter, called bare, or
// passed to a Scan whose receiver is not a metaengine.TypedReader.
const detachedWithSortSrc = `package app

import (
	"context"

	"test.example/findx"
	"test.example/go-cqrs-lite/metaengine"
)

type findTasks struct{}
type TaskView struct{}

func tasksQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"tasks",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

// fakeReader has a Scan method but is no metaengine.TypedReader.
type fakeReader struct{}

func (fakeReader) Scan(ctx context.Context, opts ...metaengine.ScanOption) {}

func reads(ctx context.Context, store *metaengine.Store, other *findx.TypedReader[TaskView],
	opts ...metaengine.ScanOption) {
	reader := metaengine.NewReader[TaskView](store, "tasks")

	// Options spread in from a parameter are built elsewhere: the scan
	// resolves only a slice the enclosing body builds itself, so these
	// stay invisible.
	_, _ = reader.Scan(ctx, opts...)

	// A bare option call applies nothing.
	_ = metaengine.WithSort("priority", false)

	// Same method name and option, receiver of another package's TypedReader.
	other.Scan(ctx, metaengine.WithSort("priority", false))

	// Same method name and option, receiver that is no TypedReader at all.
	fakeReader{}.Scan(ctx, metaengine.WithSort("priority", false))
}
`

// spreadFindSrc spreads a locally built slice of FindOptions into a
// system.Find: the literal's OrderBy counts like a direct argument, so the
// collection "items" is keyed.
const spreadFindSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
	"test.example/go-cqrs-lite/system"
)

type findTasks struct{}
type TaskView struct{}

func itemsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"items",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func readItems(ctx context.Context, sys *system.System) {
	opts := []system.FindOption{system.OrderBy("score", true)}
	_, _ = system.Find[TaskView](ctx, sys, "items", opts...)
}
`

// appendOrderedFindSrc assigns the local the result of an append call whose
// slice literal carries the OrderBy and spreads the local into a
// system.Find: the append is a container, so the collection "items" is
// keyed like a direct argument.
const appendOrderedFindSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
	"test.example/go-cqrs-lite/system"
)

type findTasks struct{}
type TaskView struct{}

func itemsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"items",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func readItems(ctx context.Context, sys *system.System, opts ...system.FindOption) {
	ordered := append([]system.FindOption{system.OrderBy("UpdatedAt", true)}, opts...)
	_, _ = system.Find[TaskView](ctx, sys, "items", ordered...)
}
`

// appendSpreadReaderSrc spreads an append call into a typed reader read: the
// append is the read's spread argument and its slice literal carries the
// WithFilter, so the value type name is keyed.
const appendSpreadReaderSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
)

type findTasks struct{}
type TaskView struct{}

func taskViewsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"task_views",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func taskViews(ctx context.Context, store *metaengine.Store, more ...metaengine.ScanOption) {
	reader := metaengine.NewReader[TaskView](store, "task_views")
	_, _ = reader.Scan(ctx,
		append([]metaengine.ScanOption{metaengine.WithFilter("OwnerPartyID", "eq", "party")}, more...)...)
}
`

// appendSpreadWithoutPushdownSrc spreads an append call whose slice literal
// carries a WithLimit and whose spread comes from a parameter: no sort or
// filter anywhere in the container, so nothing is keyed.
const appendSpreadWithoutPushdownSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
)

type findTasks struct{}
type TaskView struct{}

func taskViewsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"task_views",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func taskViews(ctx context.Context, store *metaengine.Store, opts ...metaengine.ScanOption) {
	reader := metaengine.NewReader[TaskView](store, "task_views")
	_, _ = reader.Scan(ctx,
		append([]metaengine.ScanOption{metaengine.WithLimit(10)}, opts...)...)
}
`

// appendOfParameterFindSrc assigns the local the result of an append onto
// the enclosing function's own parameter slice: the append is a container
// and its second argument carries the OrderBy, so "items" is keyed.
const appendOfParameterFindSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
	"test.example/go-cqrs-lite/system"
)

type findTasks struct{}
type TaskView struct{}

func itemsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"items",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func readItems(ctx context.Context, sys *system.System, opts ...system.FindOption) {
	ordered := append(opts, system.OrderBy("score", true))
	_, _ = system.Find[TaskView](ctx, sys, "items", ordered...)
}
`

// appendSpreadOfParameterFindSrc spreads an append call that extends the
// enclosing function's own parameter slice with the OrderBy: the append is
// the read's spread argument and its second argument carries the option, so
// "items" is keyed.
const appendSpreadOfParameterFindSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
	"test.example/go-cqrs-lite/system"
)

type findTasks struct{}
type TaskView struct{}

func itemsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"items",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func readItems(ctx context.Context, sys *system.System, opts ...system.FindOption) {
	_, _ = system.Find[TaskView](ctx, sys, "items",
		append(opts, system.OrderBy("score", true))...)
}
`

// appendUnknownArgsReaderSrc spreads an append call whose arguments are all
// unknown (two of the enclosing function's parameters): no option the body
// builds, so nothing is keyed.
const appendUnknownArgsReaderSrc = `package app

import (
	"context"

	"test.example/go-cqrs-lite/metaengine"
)

type findTasks struct{}
type TaskView struct{}

func taskViewsQuery() metaengine.QueryDecl[findTasks, TaskView] {
	return metaengine.Query[findTasks, TaskView](
		"task_views",
		metaengine.SortOnField[TaskView]("priority", false),
	)
}

func taskViews(ctx context.Context, store *metaengine.Store, opts []metaengine.ScanOption,
	more ...metaengine.ScanOption) {
	reader := metaengine.NewReader[TaskView](store, "task_views")
	_, _ = reader.Scan(ctx, append(opts, more...)...)
}
`
