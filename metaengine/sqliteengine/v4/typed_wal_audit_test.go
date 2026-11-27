package sqliteengine_test

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"testing"
	"time"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// auditEnvelope builds a command/query audit record the way the system
// adapter stores one: no stream_type and no version (it is not an event),
// and the row's time under received_at.
func auditEnvelope(t *testing.T, recordID string, receivedAt time.Time) string {
	t.Helper()

	data, err := json.Marshal(map[string]any{
		"id":          recordID,
		"type":        "audit.probe",
		"received_at": receivedAt,
	})
	if err != nil {
		t.Fatalf("marshal audit envelope: %v", err)
	}

	return string(data)
}

// TestTypedWAL_AuditEnvelopeGetsItsRowTime pins the dated-envelope rule: an
// audit record is not an event (no identity columns, so it never trips the
// partial unique indexes) but it still gets occurred_at from received_at.
func TestTypedWAL_AuditEnvelopeGetsItsRowTime(t *testing.T) {
	t.Parallel()

	eng, db := openTypedWALEngine(t)

	receivedAt := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)
	err := eng.(metaengine.StreamLogBackend).StreamAppend(context.Background(),
		"commands", "01TYPED0000000000000000009", []any{
			auditEnvelope(t, "01TYPED0000000000000000009", receivedAt),
		})
	if err != nil {
		t.Fatalf("StreamAppend: %v", err)
	}

	var (
		occurredAt sql.NullInt64
		eventID    sql.NullString
		streamType sql.NullString
	)

	if err := db.QueryRow(`SELECT occurred_at, event_id, stream_type FROM meta_stream_log
		WHERE collection = 'commands'`).Scan(&occurredAt, &eventID, &streamType); err != nil {
		t.Fatalf("select audit row: %v", err)
	}

	if !occurredAt.Valid || occurredAt.Int64 != receivedAt.UnixNano() {
		t.Errorf("audit row occurred_at = %v, want %d (the record's received_at)", occurredAt, receivedAt.UnixNano())
	}

	if eventID.Valid || streamType.Valid {
		t.Errorf(
			"audit row must carry no event identity (a duplicate record is not a conflict); got event_id=%v stream_type=%v",
			eventID,
			streamType,
		)
	}
}

// TestTypedWAL_UndatedEnvelopeStaysUndated pins the conservative side: an
// envelope without a parseable time keeps occurred_at NULL, so the sweeper
// keeps it.
func TestTypedWAL_UndatedEnvelopeStaysUndated(t *testing.T) {
	t.Parallel()

	eng, db := openTypedWALEngine(t)

	for i, encoded := range []string{`{"id":"plain","type":"opaque"}`, `{"id":"odd","type":"opaque","received_at":"yesterday"}`} {
		if err := eng.(metaengine.StreamLogBackend).StreamAppend(context.Background(),
			"commands", "01TYPED0000000000000000010", []any{encoded}); err != nil {
			t.Fatalf("StreamAppend %d: %v", i, err)
		}
	}

	if n := countRows(t, db, `SELECT COUNT(*) FROM meta_stream_log
		WHERE collection = 'commands' AND occurred_at IS NOT NULL`); n != 0 {
		t.Errorf("%d undated rows got an occurred_at, want 0", n)
	}
}

// TestTypedWAL_SweeperRemovesAgedAuditRows is the retention outcome: audit
// records age out through the engine's own JournalSweeper once they carry
// received_at, and the sweep of one audit collection leaves the others alone.
func TestTypedWAL_SweeperRemovesAgedAuditRows(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	eng, db := openTypedWALEngine(t)
	backend := eng.(metaengine.StreamLogBackend)

	old := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	fresh := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	for _, record := range []struct {
		id string
		at time.Time
	}{
		{"01TYPED0000000000000000011", old},
		{"01TYPED0000000000000000012", fresh},
	} {
		if err := backend.StreamAppend(ctx, "queries", record.id, []any{
			auditEnvelope(t, record.id, record.at),
		}); err != nil {
			t.Fatalf("StreamAppend %s: %v", record.id, err)
		}
	}

	if err := backend.StreamAppend(ctx, "commands", "01TYPED0000000000000013", []any{
		auditEnvelope(t, "01TYPED0000000000000000013", old),
	}); err != nil {
		t.Fatalf("StreamAppend command: %v", err)
	}

	sweeper, ok := backend.(metaengine.JournalSweeper)
	if !ok {
		t.Fatalf("backend %T implements metaengine.JournalSweeper nowhere", backend)
	}

	removed, err := sweeper.TrimJournalBefore(ctx, "queries", "", time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("TrimJournalBefore: %v", err)
	}

	if removed != 1 {
		t.Errorf("TrimJournalBefore removed %d query rows, want the one aged record", removed)
	}

	if n := countRows(t, db, `SELECT COUNT(*) FROM meta_stream_log WHERE collection = 'queries'`); n != 1 {
		t.Errorf("%d query rows remain, want the fresh one", n)
	}

	if n := countRows(t, db, `SELECT COUNT(*) FROM meta_stream_log WHERE collection = 'commands'`); n != 1 {
		t.Errorf("%d command rows remain after sweeping only queries, want 1", n)
	}
}
