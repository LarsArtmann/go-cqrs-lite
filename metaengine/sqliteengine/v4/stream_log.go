package sqliteengine

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// --- metaengine.StreamLogBackend ---

func (e *sqliteEngine) StreamAppend(ctx context.Context, col, sid string, values []any) error {
	encoded, err := metaengine.EncodeStreamValuesErr(values)
	if err != nil {
		return err
	}

	for _, s := range encoded {
		if err := e.execStreamAppend(ctx, col, sid, s); err != nil {
			return err
		}
	}

	return nil
}

func (e *sqliteEngine) StreamRead(ctx context.Context, col, sid string) ([]any, error) {
	return e.scanStreamValues(ctx, e.queries.streamRead, col, sid)
}

func (e *sqliteEngine) StreamVersion(ctx context.Context, col, sid string) (int64, error) {
	var count int64

	err := e.xc(ctx).queryRow(ctx, e.queries.streamVersion, col, sid).Scan(&count)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}

		return 0, err //nolint:wrapcheck // passthrough
	}

	return count, nil
}

func (e *sqliteEngine) JournalReadAll(ctx context.Context, col string) ([]any, error) {
	return e.scanStreamValues(ctx, e.queries.journalReadAll, col)
}

// JournalReadAllWithSeq returns every journal entry with its resume token
// (the global AUTOINCREMENT seq). Implements metaengine.SeqSeekableStreamLog.
func (e *sqliteEngine) JournalReadAllWithSeq(
	ctx context.Context,
	col string,
) ([]metaengine.StreamLogEntry, error) {
	return e.scanStreamEntries(ctx, e.queries.journalReadAllWithSeq, col)
}

// JournalReadFromSeq returns up to limit entries with Seq > afterSeq via a
// pure index range seek on idx_stream_log_journal(collection, seq). Implements
// metaengine.SeqSeekableStreamLog. Unlike the OFFSET-based JournalReadFrom,
// resume cost is O(log n) per page and counter gaps (interleaved collections,
// rolled-back inserts) cannot shift the cursor.
func (e *sqliteEngine) JournalReadFromSeq(
	ctx context.Context,
	col string,
	afterSeq int64,
	limit int,
) ([]metaengine.StreamLogEntry, error) {
	if limit <= 0 {
		return e.scanStreamEntries(ctx, e.queries.journalReadFromSeqAll, col, afterSeq)
	}

	return e.scanStreamEntries(ctx, e.queries.journalReadFromSeq, col, afterSeq, limit)
}

func (e *sqliteEngine) JournalReadFrom(
	ctx context.Context,
	col string,
	afterSeq int64,
	limit int,
) ([]any, error) {
	// afterSeq is a journal POSITION within the collection, not a raw seq:
	// seq is a global AUTOINCREMENT shared across collections, so filtering
	// on seq values re-delivers entries when collections interleave. Skipping
	// is done via OFFSET over the collection-filtered, seq-ordered result.
	if limit <= 0 {
		return e.scanStreamValues(ctx,
			`SELECT value FROM meta_stream_log WHERE collection = ? ORDER BY seq LIMIT -1 OFFSET ?`,
			col, afterSeq)
	}

	return e.scanStreamValues(ctx, e.queries.journalReadFrom, col, limit, afterSeq)
}

// StreamAppendExpected appends values atomically if the stream version matches.
// Uses RunInTx for true transactional isolation.
func (e *sqliteEngine) StreamAppendExpected(
	ctx context.Context,
	col, sid string,
	expectedVersion int64,
	values []any,
) error {
	encoded, err := metaengine.EncodeStreamValuesErr(values)
	if err != nil {
		return err
	}

	return e.RunInTx(ctx, func(ctx context.Context) error {
		var current int64

		err := e.xc(ctx).queryRow(ctx, e.queries.streamVersion, col, sid).Scan(&current)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err //nolint:wrapcheck // passthrough
		}

		if current != expectedVersion {
			return metaengine.ErrVersionConflict
		}

		for _, s := range encoded {
			if err := e.execStreamAppend(ctx, col, sid, s); err != nil {
				return err
			}
		}

		return nil
	})
}

// execStreamAppend inserts one stream-log row, extracting the typed WAL
// columns from event envelopes (A11). A UNIQUE violation on the identity
// indexes is a duplicate append — surfaced as metaengine.ErrVersionConflict
// so the adapter layer maps it onto the optimistic-concurrency contract.
func (e *sqliteEngine) execStreamAppend(ctx context.Context, col, sid, encoded string) error {
	typed, _ := extractTypedStreamRow(encoded)

	_, err := e.xc(ctx).exec(ctx, e.queries.streamAppend,
		col, sid, encoded,
		typed.eventID, typed.streamType, typed.version, typed.schemaVersion,
		typed.payload, typed.encoding, typed.metadata, typed.occurredAt,
	)
	if err != nil && isUniqueViolation(err) {
		return metaengine.ErrVersionConflict
	}

	return err
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}

	msg := err.Error()

	return contains(msg, "UNIQUE constraint failed") || contains(msg, "duplicate key")
}

func contains(s, substr string) bool {
	return len(substr) > 0 && len(s) >= len(substr) && strings.Contains(s, substr)
}

// StreamLoadByEventID returns the single value whose JSON envelope carries
// the given top-level "id" field. Implements metaengine.EventByIDBackend:
// the partial expression index idx_stream_log_event_id serves the lookup in
// O(log n) for JSON rows; non-JSON values are outside the index and the
// json_valid guard keeps the scan branch from ever parsing them.
func (e *sqliteEngine) StreamLoadByEventID(
	ctx context.Context,
	col, eventID string,
) (any, error) {
	var valStr string

	// Typed event_id first (O(log n) on the partial unique index); the
	// json_extract branch covers backfill-pending legacy rows only.
	err := e.xc(ctx).
		queryRow(ctx, e.queries.streamLoadByEventID, col, eventID, col, eventID).
		Scan(&valStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, metaengine.ErrNotFound
		}

		return nil, err //nolint:wrapcheck // passthrough
	}

	return metaengine.DecodeStreamValue(valStr), nil
}

// JournalSeqByEventID returns the seq token of the journal row carrying the
// given event ID in col: the token JournalReadFromSeq resumes after. It runs
// the same two-branch statement shape as StreamLoadByEventID: the typed
// event_id branch is a covering-index seek on uq_stream_log_event, and the
// json_extract branch serves backfill-pending legacy rows from the
// idx_stream_log_event_id expression index. Neither branch reads the journal.
// Returns metaengine.ErrNotFound when no row of the collection carries the ID.
//
// The engine tier has no interface for this capability yet: the system event
// adapter type-asserts for the method, because that adapter must build
// against the released engine train.
func (e *sqliteEngine) JournalSeqByEventID(
	ctx context.Context,
	col, eventID string,
) (int64, error) {
	var seq int64

	err := e.xc(ctx).
		queryRow(ctx, e.queries.journalSeqByEventID, col, eventID, col, eventID).
		Scan(&seq)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, metaengine.ErrNotFound
		}

		return 0, err //nolint:wrapcheck // passthrough
	}

	return seq, nil
}

// StreamReadAsOfVersion returns all values for a stream up to maxVersion.
// This implements the metaengine.StreamTemporalReader optional interface.
func (e *sqliteEngine) StreamReadAsOfVersion(
	ctx context.Context,
	col, sid string,
	maxVersion int64,
) ([]any, error) {
	if maxVersion <= 0 {
		return []any{}, nil
	}

	return e.scanStreamValues(
		ctx,
		`SELECT value FROM meta_stream_log WHERE collection = ? AND stream_id = ? ORDER BY seq LIMIT ?`,
		col,
		sid,
		maxVersion,
	)
}

// StreamReadFromVersion returns all values for a stream starting at minVersion.
// This implements the metaengine.StreamTemporalReader optional interface.
// Uses OFFSET because seq is global (not per-stream), so we skip the first
// (minVersion - 1) entries within this stream's ordered result set.
func (e *sqliteEngine) StreamReadFromVersion(
	ctx context.Context,
	col, sid string,
	minVersion int64,
) ([]any, error) {
	if minVersion <= 0 {
		return e.scanStreamValues(ctx, e.queries.streamRead, col, sid)
	}

	return e.scanStreamValues(
		ctx,
		`SELECT value FROM meta_stream_log WHERE collection = ? AND stream_id = ? ORDER BY seq LIMIT -1 OFFSET ?`,
		col,
		sid,
		minVersion-1,
	)
}

// scanStreamValues executes a query and scans all rows as stream log values.
// Each value is decoded from its stored representation (string passthrough or
// JSON decode).
func (e *sqliteEngine) scanStreamValues(
	ctx context.Context,
	query string,
	args ...any,
) ([]any, error) {
	//art-dupl:accept same-file query head pair — defer must live with its loop
	rows, err := e.xd(ctx).QueryContext(ctx, query, args...) //nolint:sqlclosecheck
	if err != nil {
		return nil, err //nolint:wrapcheck // passthrough
	}

	defer metaengine.DeferClose(rows)

	var result []any

	for rows.Next() {
		var valStr string
		if err := rows.Scan(&valStr); err != nil {
			return nil, err //nolint:wrapcheck // passthrough
		}

		result = append(result, metaengine.DecodeStreamValue(valStr))
	}

	if result == nil {
		result = []any{}
	}

	return result, rows.Err() //nolint:wrapcheck // passthrough
}

// scanStreamEntries executes a (seq, value) query and scans all rows as
// journal entries carrying their resume tokens.
func (e *sqliteEngine) scanStreamEntries(
	ctx context.Context,
	query string,
	args ...any,
) ([]metaengine.StreamLogEntry, error) {
	rows, err := e.xd(ctx).QueryContext(ctx, query, args...) //nolint:sqlclosecheck
	if err != nil {
		return nil, err //nolint:wrapcheck // passthrough
	}

	defer metaengine.DeferClose(rows)

	var result []metaengine.StreamLogEntry

	for rows.Next() {
		var (
			seq    int64
			valStr string
		)
		if err := rows.Scan(&seq, &valStr); err != nil {
			return nil, err //nolint:wrapcheck // passthrough
		}

		result = append(result, metaengine.StreamLogEntry{
			Seq:   seq,
			Value: metaengine.DecodeStreamValue(valStr),
		})
	}

	if result == nil {
		result = []metaengine.StreamLogEntry{}
	}

	return result, rows.Err() //nolint:wrapcheck // passthrough
}

// Compile-time assertions for sqliteEngine.
var (
	_ metaengine.StreamLogBackend     = (*sqliteEngine)(nil)
	_ metaengine.SeqSeekableStreamLog = (*sqliteEngine)(nil)
	_ metaengine.AtomicAppender       = (*sqliteEngine)(nil)
	_ metaengine.StreamTemporalReader = (*sqliteEngine)(nil)
	_ metaengine.SnapshotBackend      = (*sqliteEngine)(nil)
)
