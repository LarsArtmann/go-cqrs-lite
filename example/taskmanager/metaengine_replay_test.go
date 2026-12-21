package main

import (
	"context"
	"encoding/json/v2"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/record/v4"
)

// TestMetaEngine_TaskCountsSurviveReplay is the regression test for the
// relative counter this example used to teach. A Delta adds its +1/-1 on
// EVERY delivery, so a replay (a catch-up after a lost checkpoint, an
// at-least-once redelivery, a rebuild) counted every event twice. The
// task_status_by_id folds write one absolute row per task, so re-applying
// the very same journal events on top of the live read model must leave the
// counts, the rows and the HTTP response untouched.
func TestMetaEngine_TaskCountsSurviveReplay(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)
	ctx := context.Background()

	taskA, taskB, taskC := createThreeTasks(t, srv, ctx)
	advanceLifecycle(t, srv, ctx, taskA, taskB)

	before := currentCounts(t, srv)
	replay := journalReplay(t, srv, ctx, taskA, taskB, taskC)

	// Two passes over the same sequence, as an at-least-once pipeline would.
	for range 2 {
		mustNoErr(t, srv.MetaEngine.ApplyBatch(ctx, replay), "replay journal events")
		assertCounts(t, srv, before)
	}

	assertOneRowPerTask(t, srv, ctx, taskA, taskB, taskC)
	assertStatsResponse(t, srv)
}

// ─── replay helpers ───

// currentCounts reads the status counts GET /api/stats is derived from.
func currentCounts(t *testing.T, srv *Server) map[string]int64 {
	t.Helper()

	counts, err := taskStatusCounts(context.Background(), srv.MetaEngine)
	mustNoErr(t, err, "read status counts")

	return counts
}

// assertCounts fails unless the status counts still equal want.
func assertCounts(t *testing.T, srv *Server, want map[string]int64) {
	t.Helper()

	if got := currentCounts(t, srv); !maps.Equal(got, want) {
		t.Fatalf("status counts after replay: got %v, want %v (a relative fold doubled them)", got, want)
	}
}

// journalReplay loads the persisted events of the given task streams and
// decodes them exactly as the projection adapter does (the same TypeDecoder,
// so every payload is the EventWithID envelope the folds consume). Feeding
// the result to Store.ApplyBatch is what a catch-up replay does.
func journalReplay(
	t *testing.T,
	srv *Server,
	ctx context.Context,
	taskIDs ...id.StreamID,
) []metaengine.EventInput {
	t.Helper()

	_, decoder := buildProjections()

	inputs := make([]metaengine.EventInput, 0, 4*len(taskIDs))
	for _, taskID := range taskIDs {
		inputs = appendStreamEvents(t, srv, ctx, decoder, inputs, taskID)
	}

	// A: created, assigned, started, completed, archived; B: created,
	// assigned, started; C: created, assigned. A shorter replay would make
	// the no-doubling assertion vacuous.
	if len(inputs) != 10 {
		t.Fatalf("journal replay: got %d events, want 10", len(inputs))
	}

	return inputs
}

// appendStreamEvents appends the replay inputs of one task's persisted
// events to inputs, decoding each with the adapter's TypeDecoder.
func appendStreamEvents(
	t *testing.T,
	srv *Server,
	ctx context.Context,
	decoder *projectionadapter.TypeDecoder,
	inputs []metaengine.EventInput,
	taskID id.StreamID,
) []metaengine.EventInput {
	t.Helper()

	ref := id.NewStreamRef(streamType, taskID)

	events, err := srv.Sys.EventStore().Load(ctx, ref)
	mustNoErr(t, err, "load events")

	for _, evt := range events {
		payload, err := decoder.Decode(evt)
		mustNoErr(t, err, "decode "+string(evt.Type()))

		inputs = append(inputs, replayInput(evt, payload))
	}

	return inputs
}

// replayInput pairs a journal event with its decoded payload and record
// context: the EventInput shape Store.ApplyBatch hands to Record-aware folds.
func replayInput(evt event.Event, payload any) metaengine.EventInput {
	evtType := string(evt.Type())

	return metaengine.EventInput{
		Type:    evtType,
		Payload: payload,
		Record: record.Record{
			ID:         evt.ID().String(),
			Type:       evtType,
			StreamID:   record.NewStreamRef(string(evt.StreamType()), evt.StreamID().Get()),
			StreamType: string(evt.StreamType()),
			Version:    int64(evt.Version()),
		},
	}
}

// assertOneRowPerTask fails unless task_status_by_id holds exactly one
// TaskStatusRow per given task, keyed by that task's ID.
func assertOneRowPerTask(t *testing.T, srv *Server, ctx context.Context, taskIDs ...id.StreamID) {
	t.Helper()

	reader := metaengine.NewReader[TaskStatusRow](srv.MetaEngine, taskStatusCollection)
	rows, err := reader.Scan(ctx, metaengine.WithLimit(0))
	mustNoErr(t, err, "scan status rows")

	if len(rows) != len(taskIDs) {
		t.Fatalf("status rows: got %d (%+v), want one per task: %d", len(rows), rows, len(taskIDs))
	}

	rowIDs := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		rowIDs[row.ID] = struct{}{}
	}

	for _, taskID := range taskIDs {
		if _, ok := rowIDs[taskID.Get()]; !ok {
			t.Fatalf("task %s has no status row; rows: %+v", taskID.Get(), rows)
		}
	}
}

// statsResponse is the JSON shape of GET /api/stats.
type statsResponse struct {
	Counts map[string]int64 `json:"counts"`
	Total  int64            `json:"total"`
}

// assertStatsResponse pins the public contract of GET /api/stats after the
// replay: every lifecycle status is present (zero included) and total is the
// number of tasks.
func assertStatsResponse(t *testing.T, srv *Server) {
	t.Helper()

	body := fetchStats(t, srv)
	want := map[string]int64{
		string(StatusPending):   1,
		string(StatusActive):    1,
		string(StatusCompleted): 0,
		string(StatusArchived):  1,
	}

	if !maps.Equal(body.Counts, want) || body.Total != 3 {
		t.Fatalf("GET /api/stats: got %+v, want counts %v and total 3", body, want)
	}
}

// fetchStats reads GET /api/stats through the real routes.
func fetchStats(t *testing.T, srv *Server) statsResponse {
	t.Helper()

	ts := httptest.NewServer(srv.routes())
	t.Cleanup(ts.Close)

	resp, err := http.Get(ts.URL + "/api/stats")
	mustNoErr(t, err, "GET /api/stats")
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/stats: got status %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var body statsResponse
	mustNoErr(t, json.UnmarshalRead(resp.Body, &body), "decode stats")

	return body
}
