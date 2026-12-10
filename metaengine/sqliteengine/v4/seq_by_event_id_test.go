package sqliteengine

// JournalSeqByEventID pins. The lookup is what lets the system event adapter
// resolve a checkpoint on a cold cache without reading the journal, so the
// tests pin correctness for both row shapes plus the miss, and the query plan
// that keeps it O(log n): a plain table scan in either branch would bring back
// the whole-journal read the method exists to replace.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// seqResolver mirrors the capability the system event adapter type-asserts
// for. The engine tier has no exported interface for it yet.
type seqResolver interface {
	JournalSeqByEventID(ctx context.Context, col, eventID string) (int64, error)
}

// typedEventEnvelope is the smallest envelope extractTypedStreamRow types:
// id, stream_type and version make the writer fill the event_id column.
func typedEventEnvelope(eventID string, version int) string {
	return fmt.Sprintf(
		`{"id":%q,"stream_type":"Task","version":%d,"schema_version":1,"encoding":"cbor"}`,
		eventID,
		version,
	)
}

// appendTypedEvent appends one envelope through the production write path, so
// the typed event_id column is filled the way a real journal fills it.
func appendTypedEvent(t *testing.T, eng metaengine.Engine, col, eventID string, version int) {
	t.Helper()

	backend, ok := eng.(metaengine.StreamLogBackend)
	if !ok {
		t.Fatal("engine must implement metaengine.StreamLogBackend")
	}

	err := backend.StreamAppend(
		context.Background(), col, "task-"+eventID,
		[]any{typedEventEnvelope(eventID, version)},
	)
	if err != nil {
		t.Fatalf("append %s into %s: %v", eventID, col, err)
	}
}

// insertLegacyRow writes a backfill-pending row the way the typed-WAL backfill
// tests do: on an already-open engine, typed columns left NULL and the event
// ID only inside the JSON envelope.
func insertLegacyRow(t *testing.T, db *sql.DB, col, streamKey, eventID string) {
	t.Helper()

	const insert = `INSERT INTO meta_stream_log (collection, stream_id, value) VALUES (?, ?, ?)`

	if _, err := db.Exec(insert, col, streamKey, typedEventEnvelope(eventID, 1)); err != nil {
		t.Fatalf("insert legacy row %s: %v", eventID, err)
	}
}

func seqResolverOf(t *testing.T, eng metaengine.Engine) seqResolver {
	t.Helper()

	resolver, ok := eng.(seqResolver)
	if !ok {
		t.Fatal("engine returned by NewSQLiteEngine must implement JournalSeqByEventID")
	}

	return resolver
}

// TestJournalSeqByEventID_TypedRow: a row written by the typed WAL resolves to
// its real seq, and that token resumes right after the row even though another
// collection's appends left gaps in the shared AUTOINCREMENT.
func TestJournalSeqByEventID_TypedRow(t *testing.T) {
	t.Parallel()

	db, eng := openFileEngine(t, filepath.Join(t.TempDir(), "seq_typed.db"))
	resolver := seqResolverOf(t, eng)
	ctx := context.Background()

	ids := []string{
		"01SEQ00000000000000000001",
		"01SEQ00000000000000000002",
		"01SEQ00000000000000000003",
	}

	for i, eventID := range ids {
		appendTypedEvent(t, eng, "events", eventID, i+1)

		// Another collection appends in between: the events tokens gap.
		appendTypedEvent(t, eng, "commands", fmt.Sprintf("01SEQCMD0000000000000%03d", i+1), 1)
	}

	for i, eventID := range ids {
		var want int64

		err := db.QueryRow(
			`SELECT seq FROM meta_stream_log WHERE collection = 'events' AND event_id = ?`,
			eventID,
		).Scan(&want)
		if err != nil {
			t.Fatalf("read seq of %s: %v", eventID, err)
		}

		got, err := resolver.JournalSeqByEventID(ctx, "events", eventID)
		if err != nil {
			t.Fatalf("JournalSeqByEventID(%s): %v", eventID, err)
		}

		if got != want {
			t.Fatalf("JournalSeqByEventID(%s) = %d, want %d", eventID, got, want)
		}

		if i == 0 || i == len(ids)-1 {
			continue
		}

		seeker, ok := eng.(metaengine.SeqSeekableStreamLog)
		if !ok {
			t.Fatal("engine must implement metaengine.SeqSeekableStreamLog")
		}

		entries, err := seeker.JournalReadFromSeq(ctx, "events", got, 1)
		if err != nil {
			t.Fatalf("JournalReadFromSeq(after %d): %v", got, err)
		}

		if len(entries) != 1 {
			t.Fatalf("resume after %s returned %d entries, want 1", eventID, len(entries))
		}

		// The engine decodes stored JSON envelopes to maps on read.
		next := entries[0].Value.(map[string]any)["id"]
		if next != ids[i+1] {
			t.Fatalf("resume after %s starts at %v, want %s", eventID, next, ids[i+1])
		}
	}
}

// TestJournalSeqByEventID_LegacyRow: a row written before the typed columns
// existed (event_id NULL, the ID only in the envelope, backfill not yet run)
// still resolves, through the json_extract branch, to its own seq.
func TestJournalSeqByEventID_LegacyRow(t *testing.T) {
	t.Parallel()

	db, eng := openFileEngine(t, filepath.Join(t.TempDir(), "seq_legacy.db"))
	resolver := seqResolverOf(t, eng)
	ctx := context.Background()

	const (
		typedID  = "01SEQ00000000000000000011"
		legacyID = "01SEQ00000000000000000012"
	)

	appendTypedEvent(t, eng, "events", typedID, 1)
	insertLegacyRow(t, db, "events", "legacy-1", legacyID)

	// Fixture guard: the legacy row must really be untyped, or the lookup
	// would pass through the typed branch and pin nothing.
	var untyped bool

	if err := db.QueryRow(
		`SELECT event_id IS NULL FROM meta_stream_log WHERE collection = 'events' AND stream_id = 'legacy-1'`,
	).Scan(&untyped); err != nil {
		t.Fatalf("read legacy row: %v", err)
	}

	if !untyped {
		t.Fatal("legacy fixture row has a typed event_id; the json branch is not exercised")
	}

	for _, tc := range []struct {
		name      string
		eventID   string
		streamKey string
	}{
		{"typed row", typedID, "task-" + typedID},
		{"legacy row", legacyID, "legacy-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var want int64

			err := db.QueryRow(
				`SELECT seq FROM meta_stream_log WHERE collection = 'events' AND stream_id = ?`,
				tc.streamKey,
			).Scan(&want)
			if err != nil {
				t.Fatalf("read seq: %v", err)
			}

			got, err := resolver.JournalSeqByEventID(ctx, "events", tc.eventID)
			if err != nil {
				t.Fatalf("JournalSeqByEventID(%s): %v", tc.eventID, err)
			}

			if got != want {
				t.Fatalf("JournalSeqByEventID(%s) = %d, want %d", tc.eventID, got, want)
			}
		})
	}
}

// TestJournalSeqByEventID_NotFound: an unknown ID and an ID that lives in
// another collection are misses for this collection and return
// metaengine.ErrNotFound, never a token.
func TestJournalSeqByEventID_NotFound(t *testing.T) {
	t.Parallel()

	_, eng := openFileEngine(t, filepath.Join(t.TempDir(), "seq_not_found.db"))
	resolver := seqResolverOf(t, eng)
	ctx := context.Background()

	const foreignID = "01SEQ00000000000000000021"

	appendTypedEvent(t, eng, "commands", foreignID, 1)

	for _, tc := range []struct {
		name    string
		eventID string
	}{
		{"unknown ID", "01SEQ00000000000000000099"},
		{"ID of another collection", foreignID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			seq, err := resolver.JournalSeqByEventID(ctx, "events", tc.eventID)
			if !errors.Is(err, metaengine.ErrNotFound) {
				t.Fatalf("JournalSeqByEventID(%s) = (%d, %v), want metaengine.ErrNotFound", tc.eventID, seq, err)
			}
		})
	}
}

// TestJournalSeqByEventID_QueryPlanUsesIndexes pins the cost contract: the
// planner must answer both branches of the shipped statement from indexes. A
// plain "SCAN meta_stream_log" in either branch is the whole-journal read.
func TestJournalSeqByEventID_QueryPlanUsesIndexes(t *testing.T) {
	t.Parallel()

	db, eng := openFileEngine(t, filepath.Join(t.TempDir(), "seq_plan.db"))

	// Both row shapes the planner meets in production.
	const probeID = "01SEQ00000000000000000031"

	appendTypedEvent(t, eng, "events", probeID, 1)
	insertLegacyRow(t, db, "events", "legacy-1", "01SEQ00000000000000000032")

	details := planDetails(
		t, db, defaultSQLiteQueries().journalSeqByEventID,
		"events", probeID, "events", probeID,
	)
	joined := strings.Join(details, "\n")

	// Shown on failure and with -v: which index served which branch.
	t.Logf("plan:\n%s", joined)

	if strings.Contains(joined, "SCAN meta_stream_log") {
		t.Fatalf("a branch scans the journal instead of seeking an index; plan:\n%s", joined)
	}

	if !strings.Contains(joined, "uq_stream_log_event") {
		t.Fatalf("typed branch is not served by uq_stream_log_event; plan:\n%s", joined)
	}

	// The legacy branch is a seek on the json id expression index (the
	// planner's pick today); the partial unbackfilled index would serve too.
	// Only a table scan would be a regression.
	if !strings.Contains(joined, "idx_stream_log_event_id") &&
		!strings.Contains(joined, "idx_stream_log_unbackfilled") {
		t.Fatalf("legacy branch is not served by an event ID index; plan:\n%s", joined)
	}
}
