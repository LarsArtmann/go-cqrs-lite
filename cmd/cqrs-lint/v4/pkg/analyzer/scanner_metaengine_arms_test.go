package analyzer

import (
	"slices"
	"testing"
)

// foldArmQuerySrc wraps arms in one metaengine.Query declaration over
// "task_status_by_id". The qualifier is literally `metaengine` because the
// syntax-only load has no type information, so the package match falls back
// to the name; statusRow is the handler shape of a generic helper call.
func foldArmQuerySrc(arms string) string {
	return `package app

import metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"

type TaskRow struct{}
type TaskCreated struct{}
type TaskDone struct{}

func statusRow[P any](status string) func(any, P) (string, TaskRow) {
	return func(_ any, e P) (string, TaskRow) { return "", TaskRow{} }
}

func taskStatusByID() metaengine.QueryDecl[any, TaskRow] {
	return metaengine.Query[any, TaskRow](
		"task_status_by_id",
` + arms + `
	)
}
`
}

// foldArmEventConsts declares the typed event constants in the file the scan
// visits last (z_events.go sorts after projections.go): only a post-pass can
// resolve an arm's reference to them.
const foldArmEventConsts = `package app

import "github.com/larsartmann/go-cqrs-lite/event/v4"

const (
	EvtTaskCreated event.Type = "task.created"
	EvtTaskDone    event.Type = "task.done"
)
`

// metaengineFoldArmResolveCase is one declaration shape and what the
// post-pass must make of its fold arms.
type metaengineFoldArmResolveCase struct {
	name            string
	arms            string
	wantArms        int
	wantEventTypes  []string
	wantSampleTypes []string
	// wantProjection: the declaration is published as a metaengine
	// projection (it has at least one arm).
	wantProjection bool
}

// metaengineFoldArmResolveCases are the arm shapes the post-pass resolves:
// literals and constants (scanned after the declaration) become event types,
// struct samples their Go type names apart from them, an unresolved
// reference keeps its own name, and a declaration without arms publishes
// nothing.
var metaengineFoldArmResolveCases = []metaengineFoldArmResolveCase{ //nolint:gochecknoglobals // constant fixture table
	{
		name: "constant arms resolve once every file is scanned",
		arms: `
		metaengine.OnRecordTyped(string(EvtTaskCreated), TaskCreated{}, statusRow[TaskCreated]("pending")),
		metaengine.OnRecordTyped(string(EvtTaskDone), TaskDone{}, nil),
		metaengine.Volume(10_000),`,
		wantArms:       2,
		wantEventTypes: []string{"task.created", "task.done"},
		wantProjection: true,
	},
	{
		name: "struct samples are recorded apart from the event types",
		arms: `
		metaengine.OnRecord(TaskDone{}, nil),
		metaengine.OnTyped("task.archived", TaskDone{}, nil),
		metaengine.On(&TaskCreated{}, nil),`,
		wantArms:        3,
		wantEventTypes:  []string{"task.archived"},
		wantSampleTypes: []string{"TaskDone", "TaskCreated"},
		wantProjection:  true,
	},
	{
		name: "an unresolved reference keeps its own name",
		arms: `
		metaengine.OnRecordTyped(EvtUnscanned, TaskDone{}, nil),`,
		wantArms:       1,
		wantEventTypes: []string{"EvtUnscanned"},
		wantProjection: true,
	},
	{
		name: "declaration without fold arms publishes no projection",
		arms: `
		metaengine.SortOnField[TaskRow]("status", false),
		metaengine.Volume(10_000),`,
	},
}

// TestResolveMetaengineFoldArms pins the post-pass on a scanned, unresolved
// registry: the scan counts the arms but resolves none; the pass resolves
// each declaration's arms into event types and struct-sample type names,
// publishes exactly the armed declarations as metaengine projections named
// after their collection, and a second run changes nothing.
func TestResolveMetaengineFoldArms(t *testing.T) {
	t.Parallel()

	for _, tt := range metaengineFoldArmResolveCases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			reg := scanUnresolved(t, map[string]string{
				"app/projections.go": foldArmQuerySrc(tt.arms),
				"app/z_events.go":    foldArmEventConsts,
			}).Registry
			if len(reg.MetaengineQueries) != 1 || len(reg.MetaengineProjections) != 0 {
				t.Fatalf("scan: %d declarations, %d projections; want one declaration and none before the pass",
					len(reg.MetaengineQueries), len(reg.MetaengineProjections))
			}

			if before := reg.MetaengineQueries[0]; before.FoldArms != tt.wantArms ||
				before.EventTypes != nil || before.SampleTypes != nil {
				t.Fatalf("before the pass: arms %d, event types %v, sample types %v; want %d arms, none resolved",
					before.FoldArms, before.EventTypes, before.SampleTypes, tt.wantArms)
			}

			ResolveMetaengineFoldArms(reg)

			assertFoldArmResolution(t, reg, tt)
			published := len(reg.MetaengineProjections)

			ResolveMetaengineFoldArms(reg)
			if after := len(reg.MetaengineProjections); after != published {
				t.Errorf("a second pass published %d projections, want still %d", after, published)
			}
		})
	}
}

// assertFoldArmResolution checks the declaration and the projections the
// post-pass left in reg against the case.
func assertFoldArmResolution(t *testing.T, reg *CQRSRegistry, tt metaengineFoldArmResolveCase) {
	t.Helper()

	query := reg.MetaengineQueries[0]
	if query.FoldArms != tt.wantArms || !slices.Equal(query.EventTypes, tt.wantEventTypes) ||
		!slices.Equal(query.SampleTypes, tt.wantSampleTypes) {
		t.Errorf("after the pass: arms %d, event types %v, sample types %v; want %d, %v, %v",
			query.FoldArms, query.EventTypes, query.SampleTypes, tt.wantArms, tt.wantEventTypes, tt.wantSampleTypes)
	}

	projections := reg.MetaengineProjections
	if !tt.wantProjection {
		if len(projections) != 0 {
			t.Errorf("declaration without arms is published as %+v, want no projection", projections)
		}

		return
	}

	if len(projections) != 1 {
		t.Fatalf("projections = %+v, want exactly one", projections)
	}

	proj := projections[0]
	if proj.Name != "task_status_by_id" || proj.File != "app/projections.go" || proj.Pos.Line == 0 {
		t.Errorf("projection = %q at %s:%d, want the collection at its declaration site",
			proj.Name, proj.File, proj.Pos.Line)
	}

	if !slices.Equal(proj.EventTypes, tt.wantEventTypes) {
		t.Errorf("projection event types = %v, want the declaration's %v (event-type strings only)",
			proj.EventTypes, tt.wantEventTypes)
	}
}
