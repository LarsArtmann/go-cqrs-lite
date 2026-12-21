package main

import (
	"context"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// TestMetaEngine_TaskCountsByStatus verifies the task_status_by_id rows track
// task lifecycle status transitions and that the grouped count read behind
// GET /api/stats derives the right numbers from them: one absolute row per
// task instead of a relative counter. This is the showcase integration
// replacing the O(N) Materialize.List + Go-side status filter.
func TestMetaEngine_TaskCountsByStatus(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)
	ctx := context.Background()

	taskA, taskB, _ := createThreeTasks(t, srv, ctx)
	advanceLifecycle(t, srv, ctx, taskA, taskB)
}

// ─── helpers ───

// createThreeTasks creates tasks A, B and C and returns once the read model
// counts all three as pending and the auto-assign deriver has assigned them.
// The deriver writes task.assigned to these SAME streams from the durable
// work queue. Until those writes land, every later command races an
// invisible concurrent writer and can lose its optimistic-concurrency window
// (observed as version conflicts on loaded CI runners), so the join happens
// here, before any further command.
func createThreeTasks(
	t *testing.T,
	srv *Server,
	ctx context.Context,
) (taskA, taskB, taskC id.StreamID) {
	t.Helper()

	taskA, taskB, taskC = id.NewStreamID(), id.NewStreamID(), id.NewStreamID()

	dispatch(t, srv, ctx, cmdCreateTask, taskA, "Task A", PriorityLow)
	dispatch(t, srv, ctx, cmdCreateTask, taskB, "Task B", PriorityMedium)
	dispatch(t, srv, ctx, cmdCreateTask, taskC, "Task C", PriorityHigh)

	waitForCounter(t, srv, "pending", 3)
	waitForAssignees(t, srv, taskA, taskB, taskC)

	return taskA, taskB, taskC
}

// advanceLifecycle starts A and B, then completes and archives A, asserting
// the counts after every step: pending 3 -> 2 -> 1, active 1 -> 2 -> 1,
// completed 1 -> 0, archived 1. On return C is pending, B is active and A
// is archived.
func advanceLifecycle(
	t *testing.T,
	srv *Server,
	ctx context.Context,
	taskA, taskB id.StreamID,
) {
	t.Helper()

	dispatch(t, srv, ctx, cmdStartTask, taskA, "", "")
	waitForCounter(t, srv, "pending", 2)
	waitForCounter(t, srv, "active", 1)

	dispatch(t, srv, ctx, cmdStartTask, taskB, "", "")
	waitForCounter(t, srv, "pending", 1)
	waitForCounter(t, srv, "active", 2)

	dispatch(t, srv, ctx, cmdCompleteTask, taskA, "", "")
	waitForCounter(t, srv, "active", 1)
	waitForCounter(t, srv, "completed", 1)

	dispatch(t, srv, ctx, cmdArchiveTask, taskA, "", "")
	waitForCounter(t, srv, "completed", 0)
	waitForCounter(t, srv, "archived", 1)
}

func dispatch(
	t *testing.T,
	srv *Server,
	ctx context.Context,
	cmdType command.Type,
	taskID id.StreamID,
	title string,
	priority Priority,
) {
	t.Helper()

	switch cmdType {
	case cmdCreateTask:
		err := srv.CmdDisp.Dispatch(ctx, CreateTaskCmd{
			BasicCommand: Must(command.New(cmdCreateTask, taskID)),
			Title:        title,
			Priority:     priority,
		})
		mustNoErr(t, err, "create task")

	case cmdStartTask:
		err := srv.CmdDisp.Dispatch(ctx, StartTaskCmd{
			BasicCommand: Must(command.New(cmdStartTask, taskID)),
		})
		mustNoErr(t, err, "start task")

	case cmdCompleteTask:
		err := srv.CmdDisp.Dispatch(ctx, CompleteTaskCmd{
			BasicCommand: Must(command.New(cmdCompleteTask, taskID)),
		})
		mustNoErr(t, err, "complete task")

	case cmdArchiveTask:
		err := srv.CmdDisp.Dispatch(ctx, ArchiveTaskCmd{
			BasicCommand: Must(command.New(cmdArchiveTask, taskID)),
		})
		mustNoErr(t, err, "archive task")
	}
}

// waitForCounter polls the task_status_by_id grouped count until the given
// status holds want tasks or the deadline passes.
func waitForCounter(t *testing.T, srv *Server, status string, want int64) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		counts, err := taskStatusCounts(context.Background(), srv.MetaEngine)
		if err == nil && counts[status] == want {
			return
		}

		time.Sleep(10 * time.Millisecond) //go-sleep:accept bounded poll cadence in a deadline loop (counter eventually)
	}

	t.Fatalf("timed out waiting for status count %q = %d", status, want)
}

// waitForAssignees polls the task_views read model until every given task
// carries an assignee: the deterministic join point for the async
// auto-assign worker (see createThreeTasks for why the join must happen
// before further commands).
func waitForAssignees(t *testing.T, srv *Server, taskIDs ...id.StreamID) {
	t.Helper()

	reader := metaengine.NewReader[TaskView](srv.MetaEngine, taskViewCollection)
	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		all := true

		for _, tid := range taskIDs {
			view, ok, err := reader.Get(context.Background(), tid.Get())
			if err != nil || !ok || view.AssigneeID == "" {
				all = false

				break
			}
		}

		if all {
			return
		}

		time.Sleep(10 * time.Millisecond) //go-sleep:accept bounded poll cadence in a deadline loop (counter eventually)
	}

	t.Fatalf("timed out waiting for auto-assignment of %d tasks", len(taskIDs))
}

func mustNoErr(t *testing.T, err error, what string) {
	t.Helper()

	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}
