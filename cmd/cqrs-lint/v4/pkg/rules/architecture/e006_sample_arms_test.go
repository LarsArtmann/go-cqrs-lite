package architecture_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/architecture"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// E006 over the struct-sample arm of a metaengine.Query declaration, on a
// typed fixture. The scanner keeps a sample's Go type name apart from the
// event types (QueryDeclInfo.SampleTypes): the arm does not name an
// event-type string. It still handles one, since metaengine.On and OnRecord
// derive the event type from the sample's type name. A sample-based API
// emits under that name, and E006 reads the sample as handled.

// sampleArmsMetaengineStub mirrors the declaration shape the arm tests need;
// its import path carries the go-cqrs-lite/metaengine fragment.
const sampleArmsMetaengineStub = `package metaengine

// QueryDecl mirrors the real declaration handle.
type QueryDecl[Q, R any] struct{}

// Fold mirrors the real arm handle.
type Fold struct{}

// Query mirrors the real generic declaration shape.
func Query[Q, R any](name string, args ...any) QueryDecl[Q, R] {
	return QueryDecl[Q, R]{}
}

// OnRecord mirrors the real record arm constructor (handler last).
func OnRecord[E any](sample E, handler any) Fold { return Fold{} }
`

// sampleArmsEventStub mirrors the constructor the scanner reads emissions
// from; its import path carries the go-cqrs-lite/event fragment.
const sampleArmsEventStub = `package event

// New mirrors the real constructor's positional shape.
func New(eventType, streamID, streamType string, version int, payload any, opts ...any) (any, error) {
	return nil, nil
}
`

// sampleArmsAppSrc emits "TaskCreated" and folds one struct sample into the
// task_status_by_id collection.
func sampleArmsAppSrc(sample string) string {
	return `package main

import (
	"test.example/stub/go-cqrs-lite/event"
	"test.example/stub/go-cqrs-lite/metaengine"
)

type TaskCreated struct{ ID string }
type TaskArchived struct{}
type TaskRow struct{}

func decideCreate() {
	_, _ = event.New("TaskCreated", "s", "Task", 1, TaskCreated{ID: "t1"})
}

func taskStatusByID() metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow](
		"task_status_by_id",
		metaengine.OnRecord(` + sample + `, nil),
	)
}
`
}

// sampleArmsContext builds the typed analysis of the stub packages and one
// application file.
func sampleArmsContext(t *testing.T, appSrc string) *analyzer.AnalysisContext {
	t.Helper()

	ctx, cleanup := analyzer.BuildContextWithTypes(t, "1.26", map[string]string{
		"stub/go-cqrs-lite/event/event.go":           sampleArmsEventStub,
		"stub/go-cqrs-lite/metaengine/metaengine.go": sampleArmsMetaengineStub,
		"app.go":                                    appSrc,
	})
	t.Cleanup(cleanup)

	return ctx
}

// A struct-sample arm handles the event type that equals its type name: the
// emission under that name is not orphaned, though no classic projection,
// switch fold or string arm names it.
func TestE006_NoFindingWhenMetaengineSampleArmHandlesEvent(t *testing.T) {
	t.Parallel()

	ctx := sampleArmsContext(t, sampleArmsAppSrc("TaskCreated{}"))
	assertSoleArmSeen(t, ctx)
	assertSoleArmSamples(t, ctx, "TaskCreated")

	findings := ruletest.RunDetector(t, architecture.NewE006Detector(ctx))
	ruletest.AssertRule(t, findings, "E006", 0)
}

// The sample marks exactly its own type as handled: beside an arm that
// samples another type, the emission is still orphaned.
func TestE006_FiresWhenMetaengineSampleArmHandlesAnotherType(t *testing.T) {
	t.Parallel()

	ctx := sampleArmsContext(t, sampleArmsAppSrc("TaskArchived{}"))
	assertSoleArmSeen(t, ctx)
	assertSoleArmSamples(t, ctx, "TaskArchived")

	findings := ruletest.RunDetector(t, architecture.NewE006Detector(ctx))
	ruletest.AssertRule(t, findings, "E006", 1)
}
