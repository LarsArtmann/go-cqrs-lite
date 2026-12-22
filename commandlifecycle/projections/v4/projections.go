// Package projections provides pre-built metaengine projection declarations
// for command lifecycle event streams (ADR-0117).
//
// These projections fold lifecycle events into query-optimized materialized
// views. The planner auto-routes them to the best available engine.
//
// | Projection        | Source events           | ADT      | Query                          |
// | ----------------- | ----------------------- | -------- | ------------------------------ |
// | Dead-letter queue | command.dead-lettered   | Map      | "Which commands are DL?"       |
// | Retry count       | command.retried         | Counter  | "How many retries for cmd-X?"  |
// | Failure log       | command.failed          | Log      | "Show recent failures"         |
// | Rejection log     | command.rejected        | Log      | "Show recent rejections"       |
// | Commands by actor | command.received        | Multimap | "What did actor X command?"    |
//
// # Usage
//
//	store, _ := metaengine.Plan(engines,
//	    projections.DeadLetterQueue(),
//	    projections.RetryCount(),
//	    projections.FailureLog(),
//	    projections.RejectionLog(),
//	)
//
//	// The projection host feeds lifecycle events to the store:
//	//   store.ApplyRecord(ctx, event.AsRecord(evt), decodedPayload)
//
//	// Query the DLQ:
//	result, _ := metaengine.ExecuteTyped[projections.DeadLetterQuery, projections.DeadLetterEntry](
//	    ctx, store, projections.DeadLetterQuery{CommandID: "01J..."},
//	)
package projections

import (
	"time"

	"github.com/larsartmann/go-cqrs-lite/commandlifecycle/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/record/v4"
)

// --- Query input types ---

// DeadLetterQuery queries the dead-letter queue. If CommandID is empty, the
// query returns all dead-lettered commands.
type DeadLetterQuery struct {
	CommandID string `json:"commandId,omitempty"`
}

// RetryCountQuery queries retry counts for commands.
type RetryCountQuery struct{}

// FailureLogQuery queries recent command failures.
type FailureLogQuery struct {
	Limit int `json:"limit,omitempty"`
}

// --- Result types ---

// DeadLetterEntry is the materialized view of a dead-lettered command. It is
// the value stored in the DLQ projection, keyed by command ID.
type DeadLetterEntry = commandlifecycle.DeadLetteredPayload

// --- Projection declarations ---

// DeadLetterQueue returns a metaengine projection declaration that folds
// command.dead-lettered events into a Map keyed by command ID. Query it to
// check whether a specific command is dead-lettered or to enumerate all
// dead-lettered commands.
//
// ADT: Map (key = command ID from Cause, value = DeadLetteredPayload).
func DeadLetterQueue() metaengine.QueryDecl[DeadLetterQuery, DeadLetterEntry] {
	return metaengine.Query[DeadLetterQuery, DeadLetterEntry](
		"command_dlq",
		metaengine.OnRecordTyped(
			string(commandlifecycle.TypeDeadLettered),
			commandlifecycle.DeadLetteredPayload{}, //nolint:exhaustruct_v5 // type inference hint for OnRecordTyped
			func(rec record.Record, payload commandlifecycle.DeadLetteredPayload) (string, DeadLetterEntry) {
				return rec.MetaData.Cause.ID, payload
			},
		),
	)
}

// RetryCount returns a metaengine projection declaration that folds
// command.retried events into a Counter. Each retried event increments the
// counter for its command by 1.
//
// ADT: Counter (key = command ID from Cause, delta = +1 per retried event).
//
// Replay caveat: this fold is relative (it returns a Delta), so applying the
// same event twice counts it twice. That is harmless for a rebuild (the
// collection is emptied before the journal is replayed) but not for a
// re-delivered event under at-least-once delivery: counts can read high. The
// shape is frozen by the v4 contract; the v5 redesign keys the entries by
// event ID.
func RetryCount() metaengine.QueryDecl[RetryCountQuery, map[string]int64] {
	return metaengine.Query[RetryCountQuery, map[string]int64](
		"command_retry_count",
		//cqrs-lint:ignore(C045) relative fold frozen by the v4 contract, see the Replay caveat above
		metaengine.OnRecordTyped(
			string(commandlifecycle.TypeRetried),
			commandlifecycle.RetriedPayload{}, //nolint:exhaustruct_v5 // type inference hint for OnRecordTyped
			func(rec record.Record, _ commandlifecycle.RetriedPayload) metaengine.Delta {
				return metaengine.Delta{rec.MetaData.Cause.ID: 1}
			},
		),
	)
}

// FailureLog returns a metaengine projection declaration that folds
// command.failed events into a Log. Query it to see recent failures in
// chronological order. Business rejections are NOT in this log — they flow
// to [RejectionLog] instead (the lifecycle middleware partitions by
// errorfamily classification).
//
// ADT: Log (append FailedPayload per failed event).
//
// Replay caveat: this fold is relative (it returns an Append), so applying the
// same event twice appends it twice. That is harmless for a rebuild (the
// collection is emptied before the journal is replayed) but not for a
// re-delivered event under at-least-once delivery: the log can hold duplicate
// entries. The shape is frozen by the v4 contract; the v5 redesign keys the
// entries by event ID.
func FailureLog() metaengine.QueryDecl[FailureLogQuery, []commandlifecycle.FailedPayload] {
	return metaengine.Query[FailureLogQuery, []commandlifecycle.FailedPayload](
		"command_failure_log",
		//cqrs-lint:ignore(C045) relative fold frozen by the v4 contract, see the Replay caveat above
		metaengine.OnRecordTyped(
			string(commandlifecycle.TypeFailed),
			commandlifecycle.FailedPayload{}, //nolint:exhaustruct_v5 // type inference hint for OnRecordTyped
			func(_ record.Record, payload commandlifecycle.FailedPayload) metaengine.Append {
				return metaengine.Append{Value: payload}
			},
		),
	)
}

// RejectionLogQuery queries recent command rejections.
type RejectionLogQuery struct {
	Limit int `json:"limit,omitempty"`
}

// RejectionLog returns a metaengine projection declaration that folds
// command.rejected events into a Log. Each entry stamps the errorfamily
// classification (family + error code) recorded at rejection time, so audit
// consumers can answer "rejected by which rule" without re-classifying error
// text. Query it to see recent business rejections in chronological order;
// genuine breakage lands in [FailureLog] and the dead-letter queue instead.
//
// ADT: Log (append RejectedPayload per rejected event).
//
// Replay caveat: this fold is relative (it returns an Append), so applying the
// same event twice appends it twice. That is harmless for a rebuild (the
// collection is emptied before the journal is replayed) but not for a
// re-delivered event under at-least-once delivery: the log can hold duplicate
// entries. The shape is frozen by the v4 contract; the v5 redesign keys the
// entries by event ID.
func RejectionLog() metaengine.QueryDecl[RejectionLogQuery, []commandlifecycle.RejectedPayload] {
	return metaengine.Query[RejectionLogQuery, []commandlifecycle.RejectedPayload](
		"command_rejection_log",
		//cqrs-lint:ignore(C045) relative fold frozen by the v4 contract, see the Replay caveat above
		metaengine.OnRecordTyped(
			string(commandlifecycle.TypeRejected),
			commandlifecycle.RejectedPayload{}, //nolint:exhaustruct_v5 // type inference hint for OnRecordTyped
			func(_ record.Record, payload commandlifecycle.RejectedPayload) metaengine.Append {
				return metaengine.Append{Value: payload}
			},
		),
	)
}

// ProcessingTimeQuery queries the processing time for a specific command.
type ProcessingTimeQuery struct {
	CommandID commandlifecycle.CommandKey `json:"commandId"`
}

// ProcessingTimeEntry is the materialized view of a command's processing time.
// It captures the delta between command.received and command.completed.
type ProcessingTimeEntry struct {
	CommandID   commandlifecycle.CommandKey `json:"commandId"`
	ReceivedAt  time.Time                   `json:"receivedAt"`
	CompletedAt time.Time                   `json:"completedAt"`
	DurationMs  int64                       `json:"durationMs"`
}

// ProcessingTime returns a metaengine projection declaration that folds
// command.received and command.completed events into a Map keyed by command ID.
// The received event seeds the entry with ReceivedAt; the completed event
// updates it with CompletedAt and computes the duration in milliseconds.
//
// ADT: Map (key = CommandKey from payload.CommandID, insert on received, update on completed).
func ProcessingTime() metaengine.QueryDecl[ProcessingTimeQuery, ProcessingTimeEntry] {
	return metaengine.Query[ProcessingTimeQuery, ProcessingTimeEntry](
		"command_processing_time",
		metaengine.OnRecordTyped(
			string(commandlifecycle.TypeReceived),
			commandlifecycle.ReceivedPayload{}, //nolint:exhaustruct_v5 // type inference hint for OnRecordTyped
			func(_ record.Record, p commandlifecycle.ReceivedPayload) (commandlifecycle.CommandKey, ProcessingTimeEntry) {
				return p.CommandID, ProcessingTimeEntry{
					CommandID:   p.CommandID,
					ReceivedAt:  p.ReceivedAt,
					CompletedAt: time.Time{},
					DurationMs:  0,
				}
			},
		),
		metaengine.OnRecordTyped(
			string(commandlifecycle.TypeCompleted),
			commandlifecycle.CompletedPayload{}, //nolint:exhaustruct_v5 // type inference hint for OnRecordTyped
			func(_ record.Record, p commandlifecycle.CompletedPayload, prev ProcessingTimeEntry) ProcessingTimeEntry {
				prev.CompletedAt = p.CompletedAt

				if !prev.ReceivedAt.IsZero() {
					prev.DurationMs = p.CompletedAt.Sub(prev.ReceivedAt).Milliseconds()
				}

				return prev
			},
		),
	)
}

// CommandsByActorQuery queries the commands received from one actor. Actor
// is the "kind:raw" wire form (e.g. "user:01J...", "system:scheduler"); the
// empty string selects commands recorded without actor attribution.
type CommandsByActorQuery struct {
	Actor string `json:"actor"`
}

// CommandRecordEntry is one received-command row in the per-actor view.
type CommandRecordEntry struct {
	CommandID   commandlifecycle.CommandKey `json:"commandId"`
	CommandType string                      `json:"commandType"`
	StreamID    string                      `json:"streamId"`
	ReceivedAt  time.Time                   `json:"receivedAt"`
}

// CommandsByActorResult holds the commands received from the queried actor.
type CommandsByActorResult struct {
	Commands []CommandRecordEntry `json:"commands"`
}

// CommandsByActor returns a metaengine projection declaration that folds
// command.received events into a Multimap keyed by actor (record metadata
// Actor, "kind:raw"). Query it to answer "who did what": every received
// command for one actor, including commands without outcomes (the DLQ and
// retry projections cover outcome detail).
//
// ADT: Multimap (key = actor from record metadata, value = CommandRecordEntry).
func CommandsByActor() metaengine.QueryDecl[CommandsByActorQuery, CommandsByActorResult] {
	return metaengine.Query[CommandsByActorQuery, CommandsByActorResult](
		"command_by_actor",
		metaengine.OnRecordTyped(
			string(commandlifecycle.TypeReceived),
			commandlifecycle.ReceivedPayload{}, //nolint:exhaustruct_v5 // type inference hint for OnRecordTyped
			func(rec record.Record, p commandlifecycle.ReceivedPayload) metaengine.MultiEntry {
				return metaengine.MultiEntry{
					Key: rec.MetaData.Actor.String(),
					Value: CommandRecordEntry{
						CommandID:   p.CommandID,
						CommandType: p.CommandType,
						StreamID:    p.CommandStreamID,
						ReceivedAt:  p.ReceivedAt,
					},
				}
			},
		),
	)
}

// All returns all pre-built lifecycle projection declarations. Pass them to
// metaengine.Plan or system.DomainConfig.Projections.
func All() []any {
	return []any{
		DeadLetterQueue(),
		RetryCount(),
		FailureLog(),
		RejectionLog(),
		ProcessingTime(),
		CommandsByActor(),
	}
}
