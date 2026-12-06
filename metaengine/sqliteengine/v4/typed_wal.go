package sqliteengine

import (
	"database/sql"
	"encoding/json/v2"
	"strings"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// The typed WAL columns (disk-truth plan A11): meta_stream_log historically
// stores one opaque JSON envelope per row, so the journal of record has NO
// database-level identity or ordering constraints — a duplicate append is a
// silent second row. The typed columns extract the envelope's identity into
// real columns guarded by partial UNIQUE indexes:
//
//	uq_stream_log_event          (collection, event_id)
//	uq_stream_log_stream_version (collection, stream_id, version)
//
// The journal is COPIED into the typed columns, never rewritten (ADR-0143):
// the value envelope stays the read path; legacy rows are backfilled from it
// via json_extract. Payload/metadata/occurred_at are filled by the WRITER
// (base64-decoded raw bytes, unix nanos) but stay NULL on backfilled legacy
// rows — SQLite has no base64 or sub-second-epoch functions — and readers
// fall back to the envelope for those rows.
//
// occurred_at is the one typed column that is not event-only: it is the
// row's time for ANY dated envelope (an event's occurred_at, or a
// command/query audit record's received_at), because JournalSweeper keeps
// every row without one. Audit rows written before 2026-11-26 carry NULL
// and stay unswept.
type typedStreamRow struct {
	eventID       *string
	streamType    *string
	version       *int64
	schemaVersion *int64
	payload       []byte
	encoding      *string
	metadata      []byte
	occurredAt    *int64
}

// extractTypedStreamRow best-effort parses a stream-log value as the system
// event envelope. ok=false for anything else (command envelopes, foreign
// rows, plain strings) — those rows keep NULL identity columns and never trip
// the partial unique indexes. occurred_at is the exception on both sides: a
// non-event envelope that carries a time (the audit records' received_at)
// still gets it, so an audit row can age out through JournalSweeper.
func extractTypedStreamRow(encoded string) (typedStreamRow, bool) {
	var env struct {
		ID            string `json:"id"`
		StreamType    string `json:"stream_type"`
		Version       int    `json:"version"`
		SchemaVersion int    `json:"schema_version"`
		Payload       []byte `json:"payload"`
		Encoding      string `json:"encoding"`
		Metadata      []byte `json:"metadata"`
		OccurredAt    string `json:"occurred_at"`
		ReceivedAt    string `json:"received_at"`
	}

	if err := json.Unmarshal([]byte(encoded), &env); err != nil {
		return typedStreamRow{}, false
	}

	occurredAt := envelopeUnixNano(env.OccurredAt, env.ReceivedAt)

	if env.ID == "" || env.StreamType == "" || env.Version == 0 {
		if occurredAt != nil {
			return typedStreamRow{occurredAt: occurredAt}, false
		}

		return typedStreamRow{}, false
	}

	id, st, enc := env.ID, env.StreamType, env.Encoding
	version := int64(env.Version)

	row := typedStreamRow{
		eventID:    &id,
		streamType: &st,
		version:    &version,
		encoding:   &enc,
		payload:    env.Payload,
		metadata:   env.Metadata,
		occurredAt: occurredAt,
	}

	if env.SchemaVersion != 0 {
		sv := int64(env.SchemaVersion)
		row.schemaVersion = &sv
	}

	// env.Payload / env.Metadata arrive ALREADY base64-decoded: encoding/json
	// decodes []byte fields from their base64 wire form. Re-decoding here would
	// corrupt the column whenever the raw bytes are coincidentally valid
	// base64 (found by the A11 pins, 2026-10-23).

	return row, true
}

// envelopeUnixNano resolves an envelope's row time from the first stamp that
// parses as RFC3339: an event's occurred_at, else an audit record's
// received_at. nil when the envelope carries no usable time.
func envelopeUnixNano(stamps ...string) *int64 {
	for _, stamp := range stamps {
		if stamp == "" {
			continue
		}

		if t, err := time.Parse(time.RFC3339Nano, stamp); err == nil {
			nanos := t.UnixNano()

			return &nanos
		}
	}

	return nil
}

// typedStreamColumns is the ordered list of typed columns added to
// meta_stream_log ("name TYPE" pairs).
var typedStreamColumns = []string{
	"event_id TEXT",
	"stream_type TEXT",
	"version INTEGER",
	"schema_version INTEGER",
	"payload BLOB",
	"encoding TEXT",
	"metadata TEXT",
	"occurred_at INTEGER",
}

const typedWALBackfillSQL = `UPDATE meta_stream_log SET
	event_id       = json_extract(value, '$.id'),
	stream_type    = json_extract(value, '$.stream_type'),
	version        = json_extract(value, '$.version'),
	schema_version = json_extract(value, '$.schema_version'),
	encoding       = json_extract(value, '$.encoding')
WHERE event_id IS NULL
  AND json_valid(value)
  AND json_extract(value, '$.id') IS NOT NULL
  AND json_extract(value, '$.stream_type') IS NOT NULL`

// ensureTypedStreamLog migrates an existing meta_stream_log to the typed
// columns: guarded ALTER ADD (no table recreate — the journal is never
// rewritten), json_extract backfill for the identity columns, then the two
// partial UNIQUE indexes that make duplicate appends conflict. Idempotent;
// fresh databases already carry the columns via the base DDL. A unique-index
// creation failure means the journal already contains duplicates — a data
// integrity alarm, not a migration bug; the error names the indexes so the
// operator can clean up and re-open.
func ensureTypedStreamLog(db *sql.DB) error {
	existing, err := streamLogColumns(db)
	if err != nil {
		return err
	}

	for _, col := range typedStreamColumns {
		name := col[:strings.IndexByte(col, ' ')]
		if existing[name] {
			continue
		}

		if _, err := db.Exec(`ALTER TABLE meta_stream_log ADD COLUMN ` + col); err != nil {
			return errorfamily.WrapInfrastructuref(err, "sqliteengine.typed_wal_add_column",
				"sqliteengine typed WAL: add column %s", name)
		}
	}

	if err := backfillStreamLogIdentity(db); err != nil {
		return err
	}

	return ensureStreamLogUniqueIndexes(db)
}

// streamLogColumns returns the set of columns meta_stream_log currently has.
func streamLogColumns(db *sql.DB) (map[string]bool, error) {
	existing := map[string]bool{}

	rows, err := db.Query(`PRAGMA table_info(meta_stream_log)`)
	if err != nil {
		return nil, errorfamily.WrapInfrastructure(err, "sqliteengine.typed_wal_table_info",
			"sqliteengine typed WAL: table_info")
	}

	defer rows.Close()

	for rows.Next() {
		var cid int

		var name, colType string

		var notNull, pk int

		var dflt sql.NullString

		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return nil, errorfamily.WrapInfrastructure(err, "sqliteengine.typed_wal_table_info_scan",
				"sqliteengine typed WAL: scan table_info")
		}

		existing[name] = true
	}

	if err := rows.Err(); err != nil {
		return nil, errorfamily.WrapInfrastructure(err, "sqliteengine.typed_wal_table_info_rows",
			"sqliteengine typed WAL: table_info rows")
	}

	return existing, nil
}

// backfillStreamLogIdentity copies the envelope identity into the typed
// columns for rows written before they existed. payload/metadata/occurred_at
// stay NULL on legacy rows (no SQLite base64/nano functions); readers fall
// back to the envelope.
func backfillStreamLogIdentity(db *sql.DB) error {
	// The partial index keeps the unconditional backfill proportional to the
	// un-backfilled rows instead of to the whole journal.
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_stream_log_unbackfilled
		ON meta_stream_log(collection) WHERE event_id IS NULL`); err != nil {
		return errorfamily.WrapInfrastructure(err, "sqliteengine.typed_wal_unbackfilled_index",
			"sqliteengine typed WAL: unbackfilled index")
	}

	if _, err := db.Exec(typedWALBackfillSQL); err != nil {
		return errorfamily.WrapInfrastructure(err, "sqliteengine.typed_wal_backfill",
			"sqliteengine typed WAL: backfill")
	}

	return nil
}

// ensureStreamLogUniqueIndexes creates the two partial UNIQUE indexes that
// make duplicate appends conflict. A creation failure means the journal
// already contains duplicates — a data integrity alarm, not a migration bug;
// the error names the indexes so the operator can clean up and re-open.
func ensureStreamLogUniqueIndexes(db *sql.DB) error {
	indexes := []string{
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_stream_log_event
		 ON meta_stream_log(collection, event_id) WHERE event_id IS NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_stream_log_stream_version
		 ON meta_stream_log(collection, stream_id, version) WHERE version IS NOT NULL`,
	}

	for _, idx := range indexes {
		if _, err := db.Exec(idx); err != nil {
			return errorfamily.WrapCorruption(err, "sqliteengine.typed_wal_unique_index",
				"sqliteengine typed WAL: unique index failed — the journal contains "+
					"duplicate event ids or (stream, version) pairs (clean up the duplicates "+
					"and re-open)",
			)
		}
	}

	return nil
}
