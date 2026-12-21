package main

import (
	"context"
	"net/http"

	"github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/record/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// ──────────────────────────────────────────────────────────────────────────
// Metaengine: the cost-based query planner.
//
// This is the STRATEGIC FUTURE of go-cqrs-lite. Instead of the O(N)
// Materialize.List + Go-side filter, metaengine maintains:
//
//   - task_status_by_id: a Map ADT holding ONE ABSOLUTE ROW PER TASK
//     (TaskStatusRow keyed by task ID). Every fold upserts the whole row its
//     event's task ID names, so a replayed event rewrites the same row and
//     never counts twice. GET /api/stats derives the counts per status with
//     a grouped count over these rows.
//   - task_views: a Map ADT storing TaskView per task ID, with FilterOnField
//     for Status enabling SQLite json_extract pushdown (O(logN) filtered scan
//     instead of O(N) Go-side filter).
//
// These declarations are passed to system.DomainConfig.Projections; the
// System handles engine creation, planning, and projection host wiring.
// ──────────────────────────────────────────────────────────────────────────

// taskCountsInput is the (empty) query input of the task_status_by_id
// collection: the stats read is a grouped count over every row, so it takes
// no parameters.
type taskCountsInput struct{}

// listTasksInput carries the optional status filter for list queries.
type listTasksInput struct {
	Status string `json:"status,omitempty"`
}

const (
	estimatedTaskVolume = 10_000

	// taskStatusCollection is the metaengine collection behind GET /api/stats:
	// one TaskStatusRow per task ID, keyed by the bare task ID (declared in
	// taskStatusByID; shared by the stats handler and the tests).
	taskStatusCollection = "task_status_by_id"
)

// taskStatusByID declares the status read model behind GET /api/stats. Every
// fold is an ABSOLUTE upsert keyed by the event's task ID: the row states
// which status the task is in, nothing relative. Re-applying an event (a
// replay, a catch-up, a rebuild) therefore writes the same row again, while
// a Delta would add its +1/-1 on every delivery and drift. task.assigned
// does not change the status, so it has no fold here.
func taskStatusByID() metaengine.QueryDecl[taskCountsInput, TaskStatusRow] {
	return metaengine.Query[taskCountsInput, TaskStatusRow](
		taskStatusCollection,
		metaengine.OnRecordTyped(
			string(evtTaskCreated),
			projectionadapter.EventWithID[TaskCreatedPayload]{},
			statusRow[TaskCreatedPayload](StatusPending),
		),
		metaengine.OnRecordTyped(
			string(evtTaskStarted),
			projectionadapter.EventWithID[TaskStartedPayload]{},
			statusRow[TaskStartedPayload](StatusActive),
		),
		metaengine.OnRecordTyped(
			string(evtTaskCompleted),
			projectionadapter.EventWithID[TaskCompletedPayload]{},
			statusRow[TaskCompletedPayload](StatusCompleted),
		),
		metaengine.OnRecordTyped(
			string(evtTaskArchived),
			projectionadapter.EventWithID[TaskArchivedPayload]{},
			statusRow[TaskArchivedPayload](StatusArchived),
		),
		metaengine.Volume(estimatedTaskVolume),
	)
}

// statusRow is the idempotent fold shape every lifecycle event shares: it
// returns the absolute TaskStatusRow for the task the event names, carrying
// the status the event establishes. Upserting the same key with the same
// value is a no-op, so replays converge instead of accumulate.
func statusRow[P any](status Status) func(
	record.Record,
	projectionadapter.EventWithID[P],
) (string, TaskStatusRow) {
	return func(
		_ record.Record,
		e projectionadapter.EventWithID[P],
	) (string, TaskStatusRow) {
		return e.ID, TaskStatusRow{ID: e.ID, Status: status}
	}
}

// buildProjections returns the metaengine query declarations and the typed
// event decoder. These are passed to system.DomainConfig for the System to
// plan, create the projection store, and wire the projection adapter.
func buildProjections() ([]system.ProjectionDeclaration, *projectionadapter.TypeDecoder) {
	taskViews := metaengine.Query[listTasksInput, TaskView](
		taskViewCollection,
		metaengine.OnRecordTyped(
			string(evtTaskCreated),
			projectionadapter.EventWithID[TaskCreatedPayload]{},
			func(_ record.Record, e projectionadapter.EventWithID[TaskCreatedPayload]) (string, TaskView) {
				return e.ID, TaskView{
					ID:          e.ID,
					Title:       e.Payload.Title,
					Description: e.Payload.Description,
					Priority:    e.Payload.Priority,
					Status:      StatusPending,
				}
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskAssigned),
			projectionadapter.EventWithID[TaskAssignedPayload]{},
			func(_ record.Record, e projectionadapter.EventWithID[TaskAssignedPayload], prev TaskView) TaskView {
				prev.AssigneeID = e.Payload.AssigneeID

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskStarted),
			projectionadapter.EventWithID[TaskStartedPayload]{},
			func(_ record.Record, _ projectionadapter.EventWithID[TaskStartedPayload], prev TaskView) TaskView {
				prev.Status = StatusActive

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskCompleted),
			projectionadapter.EventWithID[TaskCompletedPayload]{},
			func(_ record.Record, _ projectionadapter.EventWithID[TaskCompletedPayload], prev TaskView) TaskView {
				prev.Status = StatusCompleted

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskArchived),
			projectionadapter.EventWithID[TaskArchivedPayload]{},
			func(_ record.Record, _ projectionadapter.EventWithID[TaskArchivedPayload], prev TaskView) TaskView {
				prev.Status = StatusArchived

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskTitleUpdated),
			projectionadapter.EventWithID[TaskTitleUpdatedPayload]{},
			func(_ record.Record, e projectionadapter.EventWithID[TaskTitleUpdatedPayload], prev TaskView) TaskView {
				prev.Title = e.Payload.Title

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskPriorityChanged),
			projectionadapter.EventWithID[TaskPriorityChangedPayload]{},
			func(_ record.Record, e projectionadapter.EventWithID[TaskPriorityChangedPayload], prev TaskView) TaskView {
				prev.Priority = e.Payload.Priority

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskDueDateSet),
			projectionadapter.EventWithID[TaskDueDateSetPayload]{},
			func(_ record.Record, e projectionadapter.EventWithID[TaskDueDateSetPayload], prev TaskView) TaskView {
				if e.Payload.DueDate != nil {
					prev.DueDate = e.Payload.DueDate.Format("2006-01-02T15:04:05Z")
				} else {
					prev.DueDate = ""
				}

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskBlockedBy),
			projectionadapter.EventWithID[TaskBlockedByPayload]{},
			func(_ record.Record, e projectionadapter.EventWithID[TaskBlockedByPayload], prev TaskView) TaskView {
				prev.BlockedBy = append(prev.BlockedBy, e.Payload.DependencyID)

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskUnblocked),
			projectionadapter.EventWithID[TaskUnblockedPayload]{},
			func(_ record.Record, e projectionadapter.EventWithID[TaskUnblockedPayload], prev TaskView) TaskView {
				prev.BlockedBy = removeString(prev.BlockedBy, e.Payload.DependencyID)

				return prev
			},
		),
		metaengine.OnRecordTyped(
			string(evtTaskDeleted),
			projectionadapter.EventWithID[TaskDeletedPayload]{},
			metaengine.Remove[TaskView](),
		),
		metaengine.FilterOnField[TaskView]("status", metaengine.FilterEq),
		metaengine.SortOnField[TaskView]("priority", true),
		metaengine.Volume(estimatedTaskVolume),
	)

	decoder := projectionadapter.NewTypeDecoder(
		projectionadapter.Register(evtTaskCreated, TaskCreatedPayload{}),
		projectionadapter.Register(evtTaskAssigned, TaskAssignedPayload{}),
		projectionadapter.Register(evtTaskStarted, TaskStartedPayload{}),
		projectionadapter.Register(evtTaskCompleted, TaskCompletedPayload{}),
		projectionadapter.Register(evtTaskArchived, TaskArchivedPayload{}),
		projectionadapter.Register(evtTaskTitleUpdated, TaskTitleUpdatedPayload{}),
		projectionadapter.Register(evtTaskPriorityChanged, TaskPriorityChangedPayload{}),
		projectionadapter.Register(evtTaskDueDateSet, TaskDueDateSetPayload{}),
		projectionadapter.Register(evtTaskBlockedBy, TaskBlockedByPayload{}),
		projectionadapter.Register(evtTaskUnblocked, TaskUnblockedPayload{}),
		projectionadapter.Register(evtTaskDeleted, TaskDeletedPayload{}),
	)

	return []system.ProjectionDeclaration{
		system.RawQuery(taskStatusByID()),
		system.RawQuery(taskViews),
	}, decoder
}

// taskStatusCounts returns the number of tasks per lifecycle status: a
// grouped count over the one-row-per-task task_status_by_id collection. The
// engine answers it with one SQL GROUP BY (no row loaded into Go) when it
// can; WithLimit(0) keeps the Go-side fallback from counting only the first
// 100 rows.
func taskStatusCounts(ctx context.Context, store *metaengine.Store) (map[string]int64, error) {
	reader := metaengine.NewReader[TaskStatusRow](store, taskStatusCollection)

	grouped, err := reader.GroupedCount(ctx, jsonKeyStatus, metaengine.WithLimit(0))
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64, len(grouped))
	for status, n := range grouped {
		counts[status] = int64(n)
	}

	return counts, nil
}

// handleGetTaskStats serves GET /api/stats: task counts by status, read from
// the task_status_by_id rows (one per task) rather than a relative counter
// that would drift whenever events are replayed.
func (s *Server) handleGetTaskStats(w http.ResponseWriter, r *http.Request) {
	if s.MetaEngine == nil {
		writeError(w, http.StatusServiceUnavailable, "metaengine not configured")

		return
	}

	counts, err := taskStatusCounts(r.Context(), s.MetaEngine)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "metaengine query: "+err.Error())

		return
	}

	writeJSON(w, http.StatusOK, statsBody(counts))
}

// statsBody shapes the GET /api/stats response: every lifecycle status with
// its count (zero when no task is in it) plus their total.
func statsBody(counts map[string]int64) map[string]any {
	result := make(map[string]int64, 4)
	total := int64(0)

	for _, status := range []Status{StatusPending, StatusActive, StatusCompleted, StatusArchived} {
		result[string(status)] = counts[string(status)]
		total += counts[string(status)]
	}

	return map[string]any{"counts": result, "total": total}
}
