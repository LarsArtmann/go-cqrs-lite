package system_test

// Cold-cache resume pins. A ReadFrom with a checkpoint resolves the checkpoint's
// event ID to an engine seq token before it reads. Engines that answer that
// lookup by index must not also read the journal whole; engines that cannot
// still fall back to exactly one such read. The tests count both paths instead
// of timing them.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	sqliteengine "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4"
	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// seqByEventID mirrors the engine capability the event adapter type-asserts
// for. The engine tier publishes no interface for it and the adapter's own
// copy is unexported, so the tests declare it here.
type seqByEventID interface {
	JournalSeqByEventID(ctx context.Context, col, eventID string) (int64, error)
}

// seqLookupCall is one event-ID lookup the adapter issued.
type seqLookupCall struct {
	col     string
	eventID string
}

// countingSeqSeekBackend reduces an engine to the two capabilities the
// seq-token resume path uses and counts whole-journal reads. It has no event-ID
// lookup, so it also stands in for an engine without that capability.
type countingSeqSeekBackend struct {
	metaengine.StreamLogBackend

	seeker metaengine.SeqSeekableStreamLog

	journalScans atomic.Int64
}

// Compile-time checks: each wrapper exposes exactly the capabilities it is
// used for.
var (
	_ metaengine.StreamLogBackend     = (*countingSeqSeekBackend)(nil)
	_ metaengine.SeqSeekableStreamLog = (*countingSeqSeekBackend)(nil)
	_ metaengine.StreamLogBackend     = (*countingSeqByIDBackend)(nil)
	_ metaengine.SeqSeekableStreamLog = (*countingSeqByIDBackend)(nil)
	_ seqByEventID                    = (*countingSeqByIDBackend)(nil)
	_ seqByEventID                    = (*seqResolvingBackend)(nil)
)

// wrapSeqSeekEngine wraps an engine for a resume test.
func wrapSeqSeekEngine(t *testing.T, eng metaengine.Engine) *countingSeqSeekBackend {
	t.Helper()

	backend, ok := eng.(metaengine.StreamLogBackend)
	if !ok {
		t.Fatalf("%T must implement metaengine.StreamLogBackend", eng)
	}

	seeker, ok := eng.(metaengine.SeqSeekableStreamLog)
	if !ok {
		t.Fatalf("%T must implement metaengine.SeqSeekableStreamLog", eng)
	}

	return &countingSeqSeekBackend{StreamLogBackend: backend, seeker: seeker}
}

// newCountingSeqSeekBackend returns a scan-counting wrapper over a fresh memory
// engine.
func newCountingSeqSeekBackend(t *testing.T) *countingSeqSeekBackend {
	t.Helper()

	eng := metaengine.NewMemoryEngine()
	t.Cleanup(func() { _ = eng.Close() })

	return wrapSeqSeekEngine(t, eng)
}

// JournalReadAllWithSeq is the whole-journal read an indexed lookup replaces.
func (b *countingSeqSeekBackend) JournalReadAllWithSeq(
	ctx context.Context,
	col string,
) ([]metaengine.StreamLogEntry, error) {
	b.journalScans.Add(1)

	return b.seeker.JournalReadAllWithSeq(ctx, col)
}

// JournalReadFromSeq is the paged read a resolved token feeds. It is not a
// scan, so it is not counted.
func (b *countingSeqSeekBackend) JournalReadFromSeq(
	ctx context.Context,
	col string,
	afterSeq int64,
	limit int,
) ([]metaengine.StreamLogEntry, error) {
	return b.seeker.JournalReadFromSeq(ctx, col, afterSeq, limit)
}

// countingSeqByIDBackend adds the event-ID lookup to countingSeqSeekBackend.
// The lookup reads the wrapped engine's journal past the scan counter, which is
// how an indexed engine answers: one seek, no journal read.
type countingSeqByIDBackend struct {
	*countingSeqSeekBackend

	// failErr, when set, is returned for every lookup: an engine failure.
	failErr error

	// missErr is returned for an ID the journal does not carry. A test may
	// replace the bare sentinel with a wrapped one.
	missErr error

	lookups atomic.Int64

	mu    sync.Mutex
	calls []seqLookupCall
}

// newCountingSeqByIDBackend returns a scan-counting memory backend that also
// resolves event IDs.
func newCountingSeqByIDBackend(t *testing.T) *countingSeqByIDBackend {
	t.Helper()

	return &countingSeqByIDBackend{
		countingSeqSeekBackend: newCountingSeqSeekBackend(t),
		missErr:                metaengine.ErrNotFound,
	}
}

// JournalSeqByEventID answers from the journal the wrapped engine keeps.
func (b *countingSeqByIDBackend) JournalSeqByEventID(
	ctx context.Context,
	col, eventID string,
) (int64, error) {
	b.lookups.Add(1)

	b.mu.Lock()
	b.calls = append(b.calls, seqLookupCall{col: col, eventID: eventID})
	b.mu.Unlock()

	if b.failErr != nil {
		return 0, b.failErr
	}

	entries, err := b.seeker.JournalReadAllWithSeq(ctx, col)
	if err != nil {
		return 0, err
	}

	for _, entry := range entries {
		evt, ok := entry.Value.(event.Event)
		if ok && evt.ID().String() == eventID {
			return entry.Seq, nil
		}
	}

	return 0, b.missErr
}

// lookupCalls returns every lookup issued so far, in order.
func (b *countingSeqByIDBackend) lookupCalls() []seqLookupCall {
	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.calls)
}

// seqResolvingBackend gives a scan-counting wrapper the event-ID lookup of the
// engine it wraps. The real-engine test uses it to count whole-journal reads
// while the adapter still gets the engine's own indexed answer.
type seqResolvingBackend struct {
	*countingSeqSeekBackend

	resolver seqByEventID
}

func (b *seqResolvingBackend) JournalSeqByEventID(
	ctx context.Context,
	col, eventID string,
) (int64, error) {
	return b.resolver.JournalSeqByEventID(ctx, col, eventID)
}

// appendSeqEvents appends n events of one stream to the adapter's collection
// and returns them in journal order.
func appendSeqEvents(t *testing.T, adapter *system.EventAdapter, n int) []event.Event {
	t.Helper()

	ref := id.NewStreamRef("SeqLookup", id.NewStreamID())
	events := make([]event.Event, 0, n)

	for i := range n {
		evt := eventtest.NewEvent(
			t,
			"seq.lookup",
			ref.ID,
			ref.Type,
			event.Version(i+1),
			nil,
		)

		events = append(events, evt)
	}

	if err := adapter.AppendBatch(context.Background(), ref, events); err != nil {
		t.Fatalf("AppendBatch: %v", err)
	}

	return events
}

// newSeqLookupAdapter builds an adapter over an engine that resolves event IDs
// and appends n events to its collection.
func newSeqLookupAdapter(
	t *testing.T,
	n int,
) (*system.EventAdapter, *countingSeqByIDBackend, []event.Event) {
	t.Helper()

	backend := newCountingSeqByIDBackend(t)
	adapter := system.NewEventAdapter(backend, "events")

	return adapter, backend, appendSeqEvents(t, adapter, n)
}

// assertEventIDs fails unless got carries exactly the events of want, in order.
func assertEventIDs(t *testing.T, got, want []event.Event) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("ReadFrom returned %d events, want %d", len(got), len(want))
	}

	for i := range want {
		if got[i].ID() != want[i].ID() {
			t.Fatalf("ReadFrom[%d] = %s, want %s", i, got[i].ID(), want[i].ID())
		}
	}
}

// assertJournalScans pins how many whole-journal reads happened.
func assertJournalScans(t *testing.T, backend *countingSeqSeekBackend, want int64) {
	t.Helper()

	if got := backend.journalScans.Load(); got != want {
		t.Fatalf("whole-journal scans = %d, want %d", got, want)
	}
}

// assertSeqLookups pins how many event-ID lookups happened.
func assertSeqLookups(t *testing.T, backend *countingSeqByIDBackend, want int64) {
	t.Helper()

	if got := backend.lookups.Load(); got != want {
		t.Fatalf("event-ID lookups = %d, want %d", got, want)
	}
}

// assertTypedJournalRows guards the SQLite fixture: the collection must have
// rows, and either all of them carry the event ID in the typed column (want)
// or none does. Otherwise a resume could pass through the wrong lookup branch.
func assertTypedJournalRows(t *testing.T, db *sql.DB, want bool) {
	t.Helper()

	var got bool

	err := db.QueryRow(
		`SELECT count(*) > 0 AND count(event_id) = count(*) FROM meta_stream_log WHERE collection = 'events'`,
	).Scan(&got)
	if err != nil {
		t.Fatalf("read typed journal rows: %v", err)
	}

	if got != want {
		t.Fatalf("every journal row typed = %t, want %t", got, want)
	}
}

// TestEventAdapter_ReadFrom_SeqByEventIDSkipsJournalScan pins the fix for the
// cold-cache resume cost: an engine that resolves the checkpoint's event ID
// places the read with one lookup, and the journal is never read whole. A warm
// cache answers the same resume without asking the engine again.
func TestEventAdapter_ReadFrom_SeqByEventIDSkipsJournalScan(t *testing.T) {
	t.Parallel()

	const eventCount = 5

	adapter, backend, all := newSeqLookupAdapter(t, eventCount)

	resume := func() {
		got, err := adapter.ReadFrom(context.Background(), all[2].ID(), 2)
		if err != nil {
			t.Fatalf("ReadFrom: %v", err)
		}

		assertEventIDs(t, got, all[3:])
	}

	resume() // Cold cache: one lookup places the read.
	resume() // Warm cache: no lookup and no scan.

	// The lookup names the adapter's collection and the checkpoint's ID.
	wantCalls := []seqLookupCall{{col: "events", eventID: all[2].ID().String()}}

	if got := backend.lookupCalls(); !slices.Equal(got, wantCalls) {
		t.Fatalf("lookups = %+v, want %+v", got, wantCalls)
	}

	assertSeqLookups(t, backend, 1)
	assertJournalScans(t, backend.countingSeqSeekBackend, 0)
}

// TestEventAdapter_ReadFrom_SeqByEventIDUnknownReadsFromStartWithoutScan pins
// the miss: an unknown checkpoint ID still means "read from the start", and
// with the capability it costs one lookup rather than a journal scan. A miss
// is final even when the engine wraps the sentinel.
func TestEventAdapter_ReadFrom_SeqByEventIDUnknownReadsFromStartWithoutScan(t *testing.T) {
	t.Parallel()

	const eventCount = 4

	for _, tc := range []struct {
		name    string
		missErr error
	}{
		{name: "bare sentinel", missErr: metaengine.ErrNotFound},
		{name: "wrapped sentinel", missErr: fmt.Errorf("sqlite: no row: %w", metaengine.ErrNotFound)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			adapter, backend, all := newSeqLookupAdapter(t, eventCount)
			backend.missErr = tc.missErr

			got, err := adapter.ReadFrom(context.Background(), id.NewEventID(), 2)
			if err != nil {
				t.Fatalf("ReadFrom after an unknown ID: %v", err)
			}

			assertEventIDs(t, got, all[:2])

			assertSeqLookups(t, backend, 1)
			assertJournalScans(t, backend.countingSeqSeekBackend, 0)
		})
	}
}

// TestEventAdapter_ReadFrom_WithoutSeqByEventIDScansJournalOnce pins the
// fallback: an engine that cannot resolve event IDs still pays the old
// whole-journal read, exactly once. The scan seeds every token, so the next
// resume on that adapter is served from the cache.
func TestEventAdapter_ReadFrom_WithoutSeqByEventIDScansJournalOnce(t *testing.T) {
	t.Parallel()

	const eventCount = 4

	for _, tc := range []struct {
		name string
		// after indexes all; -1 is an ID the journal never saw.
		after int
	}{
		{name: "known ID", after: 1},
		{name: "unknown ID", after: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			backend := newCountingSeqSeekBackend(t)
			adapter := system.NewEventAdapter(backend, "events")
			all := appendSeqEvents(t, adapter, eventCount)

			after, want := id.NewEventID(), all
			if tc.after >= 0 {
				after, want = all[tc.after].ID(), all[tc.after+1:]
			}

			got, err := adapter.ReadFrom(context.Background(), after, eventCount)
			if err != nil {
				t.Fatalf("ReadFrom: %v", err)
			}

			assertEventIDs(t, got, want)
			assertJournalScans(t, backend, 1)

			got, err = adapter.ReadFrom(context.Background(), all[0].ID(), eventCount)
			if err != nil {
				t.Fatalf("second ReadFrom: %v", err)
			}

			assertEventIDs(t, got, all[1:])
			assertJournalScans(t, backend, 1)
		})
	}
}

// TestEventAdapter_ReadFrom_SeqByEventIDErrorSurfacesWithoutScan pins that an
// engine failure in the lookup is never mistaken for a miss: the error
// surfaces, wrapped, and no journal scan runs behind its back. A failed lookup
// caches nothing, so the resume works once the engine recovers.
func TestEventAdapter_ReadFrom_SeqByEventIDErrorSurfacesWithoutScan(t *testing.T) {
	t.Parallel()

	const eventCount = 3

	boom := errors.New("index unreadable")
	adapter, backend, all := newSeqLookupAdapter(t, eventCount)
	backend.failErr = boom

	_, err := adapter.ReadFrom(context.Background(), all[0].ID(), eventCount)
	if !errors.Is(err, boom) {
		t.Fatalf("ReadFrom error = %v, want the lookup error", err)
	}

	for _, want := range []string{
		"event adapter: resolve resume token",
		"event adapter: lookup resume token by event ID",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("ReadFrom error %q does not name %q", err, want)
		}
	}

	assertSeqLookups(t, backend, 1)
	assertJournalScans(t, backend.countingSeqSeekBackend, 0)

	backend.failErr = nil

	got, err := adapter.ReadFrom(context.Background(), all[0].ID(), eventCount)
	if err != nil {
		t.Fatalf("ReadFrom after the engine recovered: %v", err)
	}

	assertEventIDs(t, got, all[1:])
	assertSeqLookups(t, backend, 2)
	assertJournalScans(t, backend.countingSeqSeekBackend, 0)
}

// TestEventAdapter_ReadFrom_SeqByEventIDSQLiteColdCache runs the cold-cache
// resume against the real SQLite engine, over both row shapes its lookup
// serves: rows the typed WAL wrote, and legacy rows whose event ID lives only
// in the JSON envelope. Resume correctness is asserted unconditionally; the
// zero-scan contract only where the engine provides the lookup, so the test
// also holds against a released engine that predates it.
func TestEventAdapter_ReadFrom_SeqByEventIDSQLiteColdCache(t *testing.T) {
	t.Parallel()

	const (
		eventCount = 3
		untypeRows = `UPDATE meta_stream_log SET event_id = NULL WHERE collection = 'events'`
	)

	ctx := context.Background()

	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "journal.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	eng, err := sqliteengine.NewSQLiteEngine(db)
	if err != nil {
		t.Fatalf("NewSQLiteEngine: %v", err)
	}

	t.Cleanup(func() { _ = eng.Close() })

	base := wrapSeqSeekEngine(t, eng)
	writer := system.NewEventAdapter(base.StreamLogBackend, "events", system.WithSerialization())
	all := appendSeqEvents(t, writer, eventCount)

	resolver, hasLookup := eng.(seqByEventID)

	if !hasLookup {
		t.Log("engine has no JournalSeqByEventID: asserting resume correctness only")
	}

	// coldReader returns an adapter with an empty seq cache over the same engine.
	coldReader := func() *system.EventAdapter {
		if !hasLookup {
			return system.NewEventAdapter(base, "events", system.WithSerialization())
		}

		return system.NewEventAdapter(
			&seqResolvingBackend{countingSeqSeekBackend: base, resolver: resolver},
			"events",
			system.WithSerialization(),
		)
	}

	resumeAfter := all[1].ID()

	// Rows the typed WAL wrote.
	assertTypedJournalRows(t, db, true)

	got, err := coldReader().ReadFrom(ctx, resumeAfter, eventCount)
	if err != nil {
		t.Fatalf("ReadFrom over typed rows: %v", err)
	}

	assertEventIDs(t, got, all[2:])

	got, err = coldReader().ReadFrom(ctx, id.NewEventID(), eventCount)
	if err != nil {
		t.Fatalf("ReadFrom after an unknown ID: %v", err)
	}

	assertEventIDs(t, got, all)

	// Backfill-pending rows: the typed column is empty, the ID is only in the
	// JSON envelope.
	if _, err := db.Exec(untypeRows); err != nil {
		t.Fatalf("untype journal rows: %v", err)
	}

	assertTypedJournalRows(t, db, false)

	got, err = coldReader().ReadFrom(ctx, resumeAfter, eventCount)
	if err != nil {
		t.Fatalf("ReadFrom over legacy rows: %v", err)
	}

	assertEventIDs(t, got, all[2:])

	if !hasLookup {
		return
	}

	// Three cold resumes, none of them a whole-journal read.
	assertJournalScans(t, base, 0)
}
