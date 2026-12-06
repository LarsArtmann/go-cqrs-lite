package sqliteengine

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

func openFileEngine(t *testing.T, path string) (*sql.DB, metaengine.Engine) {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	eng, err := NewSQLiteEngine(db)
	if err != nil {
		t.Fatalf("NewSQLiteEngine: %v", err)
	}

	t.Cleanup(func() { _ = eng.Close() })

	return db, eng
}

func seedTypedRows(t *testing.T, db *sql.DB, rows int) {
	t.Helper()

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}

	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`INSERT INTO meta_stream_log
		(collection, stream_id, value, event_id, stream_type, version, schema_version, encoding)
		VALUES ('events', ?, ?, ?, 'Thing', 1, 1, 'cbor')`)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}

	defer stmt.Close()

	for i := range rows {
		id := fmt.Sprintf("01M%022X", i)
		value := fmt.Sprintf(`{"id":%q,"stream_type":"Thing","version":1,"schema_version":1,"encoding":"cbor"}`, id)

		if _, err := stmt.Exec(fmt.Sprintf("thing-%d", i), value, id); err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
}

func TestTypedWALBackfillPlan_UsesUnbackfilledIndex(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("seeds 50k rows")
	}

	path := filepath.Join(t.TempDir(), "journal.db")
	db, _ := openFileEngine(t, path)
	seedTypedRows(t, db, 50_000)

	details := planDetails(t, db, typedWALBackfillSQL)
	joined := strings.Join(details, "\n")

	if !strings.Contains(joined, "USING INDEX idx_stream_log_unbackfilled") {
		t.Fatalf("backfill does not use the partial index: %q", details)
	}

	if strings.Contains(joined, "idx_stream_log_event_id") {
		t.Fatalf("backfill still scans the journal: %q", details)
	}

	start := time.Now()

	if err := ensureTypedStreamLog(db); err != nil {
		t.Fatalf("ensureTypedStreamLog: %v", err)
	}

	var unbackfilled int

	if err := db.QueryRow(`SELECT count(*) FROM meta_stream_log WHERE event_id IS NULL`).
		Scan(&unbackfilled); err != nil {
		t.Fatalf("count: %v", err)
	}

	if unbackfilled != 0 {
		t.Fatalf("unbackfilled rows = %d, want 0", unbackfilled)
	}

	t.Logf("ensureTypedStreamLog over %d backfilled rows took %s", 50_000, time.Since(start).Round(time.Microsecond))
}

func TestTypedWALBackfill_LegacyRowAfterIndexExists(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "journal.db")
	db, _ := openFileEngine(t, path)

	var indexes int

	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master
		WHERE type = 'index' AND name = 'idx_stream_log_unbackfilled'`).Scan(&indexes); err != nil {
		t.Fatalf("index lookup: %v", err)
	}

	if indexes != 1 {
		t.Fatalf("idx_stream_log_unbackfilled exists %d times, want 1", indexes)
	}

	const legacy = `{"id":"01LEGACY","stream_type":"Thing","version":1,"schema_version":1,"encoding":"cbor"}`

	if _, err := db.Exec(
		`INSERT INTO meta_stream_log (collection, stream_id, value) VALUES ('events', 'legacy-1', ?)`,
		legacy,
	); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	if err := ensureTypedStreamLog(db); err != nil {
		t.Fatalf("ensureTypedStreamLog: %v", err)
	}

	var eventID, streamType sql.NullString

	if err := db.QueryRow(`SELECT event_id, stream_type FROM meta_stream_log WHERE stream_id = 'legacy-1'`).
		Scan(&eventID, &streamType); err != nil {
		t.Fatalf("select legacy row: %v", err)
	}

	if eventID.String != "01LEGACY" || streamType.String != "Thing" {
		t.Fatalf("legacy row not backfilled: event_id=%q stream_type=%q", eventID.String, streamType.String)
	}
}

func TestTypedWALBackfill_ReopenAfterLegacyRow(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "journal.db")
	db, eng := openFileEngine(t, path)

	const legacy = `{"id":"01LEGACY2","stream_type":"Thing","version":2,"schema_version":1,"encoding":"cbor"}`

	if _, err := db.Exec(
		`INSERT INTO meta_stream_log (collection, stream_id, value) VALUES ('events', 'legacy-2', ?)`,
		legacy,
	); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}

	if err := eng.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	db, _ = openFileEngine(t, path)

	var eventID sql.NullString

	if err := db.QueryRow(`SELECT event_id FROM meta_stream_log WHERE stream_id = 'legacy-2'`).
		Scan(&eventID); err != nil {
		t.Fatalf("select legacy row: %v", err)
	}

	if eventID.String != "01LEGACY2" {
		t.Fatalf("legacy row not backfilled on reopen: event_id=%q", eventID.String)
	}
}
