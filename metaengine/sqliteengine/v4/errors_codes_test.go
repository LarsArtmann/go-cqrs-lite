package sqliteengine_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
	_ "modernc.org/sqlite"

	sqliteengine "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4"
	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

type errorCodesGraph interface {
	GraphAddEdge(ctx context.Context, collection string, edge metaengine.Edge) error
	GraphNeighbors(ctx context.Context, collection string, node any, depth int) ([]any, error)
	GraphNeighborsUndirected(ctx context.Context, collection string, node any, depth int) ([]any, error)
	GraphRemoveEdge(ctx context.Context, collection string, edge metaengine.Edge) error
}

type errorCodesPushdown interface {
	PushdownMapScan(
		ctx context.Context,
		col string,
		filters []metaengine.FilterSpec,
		sort *metaengine.SortSpec,
		cursor any,
		limit int,
	) (metaengine.ScanResult, error)
}

type errorCodesTx interface {
	RunInTx(ctx context.Context, fn func(context.Context) error) error
}

func assertErrorCode(t *testing.T, err error, wantFamily errorfamily.Family, wantCode string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected error with code %q, got nil", wantCode)
	}

	if family := errorfamily.Classify(err); family != wantFamily {
		t.Fatalf("error %v classified as %v, want %v", err, family, wantFamily)
	}

	if code := errorfamily.Code(err); code != wantCode {
		t.Fatalf("error code = %q, want %q (%v)", code, wantCode, err)
	}
}

func openErrorCodesDB(t *testing.T) (*sql.DB, metaengine.Engine) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "codes.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	eng, err := sqliteengine.NewSQLiteEngine(db)
	if err != nil {
		t.Fatalf("NewSQLiteEngine: %v", err)
	}

	t.Cleanup(func() { _ = eng.Close() })

	return db, eng
}

func execRaw(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()

	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func TestErrorCodes_CreateTables_ClosedDatabase(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "closed.db"))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("db.Close: %v", err)
	}

	_, err = sqliteengine.NewSQLiteEngine(db)
	assertErrorCode(t, err, errorfamily.Infrastructure, "sqliteengine.create_tables")
}

func TestErrorCodes_TypedWAL_AddColumnCaseVariant(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "casevariant.db"))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	execRaw(t, db, `CREATE TABLE meta_stream_log (
		seq INTEGER PRIMARY KEY AUTOINCREMENT,
		collection TEXT NOT NULL,
		stream_id TEXT NOT NULL,
		value TEXT NOT NULL,
		Event_ID TEXT,
		stream_type TEXT,
		version INTEGER,
		schema_version INTEGER,
		payload BLOB,
		encoding TEXT,
		metadata TEXT,
		occurred_at INTEGER
	)`)

	_, err = sqliteengine.NewSQLiteEngine(db)
	assertErrorCode(t, err, errorfamily.Infrastructure, "sqliteengine.typed_wal_add_column")
}

func TestErrorCodes_TypedWAL_UniqueIndexDuplicates(t *testing.T) {
	t.Parallel()

	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "duplicates.db"))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	execRaw(t, db, `CREATE TABLE meta_stream_log (
		seq INTEGER PRIMARY KEY AUTOINCREMENT,
		collection TEXT NOT NULL,
		stream_id TEXT NOT NULL,
		value TEXT NOT NULL
	)`)

	const envelope = `{"id":"01DUP","stream_type":"Thing","version":1,"schema_version":1}`

	execRaw(t, db, `INSERT INTO meta_stream_log (collection, stream_id, value)
		VALUES ('events', 's-1', ?), ('events', 's-2', ?)`, envelope, envelope)

	_, err = sqliteengine.NewSQLiteEngine(db)
	assertErrorCode(t, err, errorfamily.Corruption, "sqliteengine.typed_wal_unique_index")
}

func holdWriteLock(t *testing.T, db *sql.DB) {
	t.Helper()

	db.SetMaxOpenConns(2)

	blocker, err := db.Begin()
	if err != nil {
		t.Fatalf("begin blocker: %v", err)
	}

	if _, err := blocker.Exec(`INSERT INTO meta_map (collection, key, value) VALUES ('b', 'k', 'v')`); err != nil {
		t.Fatalf("blocker insert: %v", err)
	}

	t.Cleanup(func() { _ = blocker.Rollback() })
}

func TestErrorCodes_TypedWAL_MigrationBlockedByWriter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		arrange func(*testing.T, *sql.DB)
		code    string
	}{
		{
			name: "unbackfilled index cannot be created",
			arrange: func(t *testing.T, db *sql.DB) {
				execRaw(t, db, `DROP INDEX idx_stream_log_unbackfilled`)
			},
			code: "sqliteengine.typed_wal_unbackfilled_index",
		},
		{
			name: "legacy row cannot be backfilled",
			arrange: func(t *testing.T, db *sql.DB) {
				execRaw(t, db, `INSERT INTO meta_stream_log (collection, stream_id, value)
					VALUES ('events', 'legacy', ?)`,
					`{"id":"01LEGACY","stream_type":"Thing","version":1}`)
			},
			code: "sqliteengine.typed_wal_backfill",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db, _ := openErrorCodesDB(t)
			tt.arrange(t, db)
			holdWriteLock(t, db)

			_, err := sqliteengine.NewSQLiteEngine(db)
			assertErrorCode(t, err, errorfamily.Infrastructure, tt.code)
		})
	}
}

func TestErrorCodes_Graph(t *testing.T) {
	t.Parallel()

	edge := metaengine.Edge{From: "a", To: "b"}

	tests := []struct {
		name   string
		broken bool
		call   func(context.Context, errorCodesGraph) error
		code   string
	}{
		{
			name:   "add edge on canceled context",
			broken: true,
			call: func(ctx context.Context, g errorCodesGraph) error {
				return g.GraphAddEdge(ctx, "g", edge)
			},
			code: "sqliteengine.graph_add_edge",
		},
		{
			name: "neighbors on closed database",
			call: func(ctx context.Context, g errorCodesGraph) error {
				_, err := g.GraphNeighbors(ctx, "g", "a", 2)

				return err
			},
			code: "sqliteengine.graph_neighbors",
		},
		{
			name: "undirected neighbors on closed database",
			call: func(ctx context.Context, g errorCodesGraph) error {
				_, err := g.GraphNeighborsUndirected(ctx, "g", "a", 2)

				return err
			},
			code: "sqliteengine.graph_undirected_query",
		},
		{
			name: "remove edge on closed database",
			call: func(ctx context.Context, g errorCodesGraph) error {
				return g.GraphRemoveEdge(ctx, "g", edge)
			},
			code: "sqliteengine.graph_remove_edge",
		},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			t.Parallel()

			db, eng := openErrorCodesDB(t)
			ctx := context.Background()

			if tt.broken {
				canceled, cancel := context.WithCancel(ctx)
				cancel()
				ctx = canceled
			} else if err := db.Close(); err != nil {
				t.Fatalf("db.Close: %v", err)
			}

			assertErrorCode(t, tt.call(ctx, eng.(errorCodesGraph)),
				errorfamily.Infrastructure, tt.code)
		})
	}
}

func TestErrorCodes_MapDeleteFlush_CanceledContext(t *testing.T) {
	t.Parallel()

	_, eng := openErrorCodesDB(t)
	ctx := context.Background()

	plan := metaengine.BuildLayoutPlan("planned_items", []string{"status"}, nil)
	if err := eng.(metaengine.LayoutPlanApplier).ApplyLayoutPlan(plan); err != nil {
		t.Fatalf("ApplyLayoutPlan: %v", err)
	}

	err := eng.(errorCodesTx).RunInTx(ctx, func(tctx context.Context) error {
		mb := eng.(metaengine.MapBackend)
		if err := mb.MapSet(tctx, "planned_items", "k-1", map[string]any{"status": "open"}); err != nil {
			return err
		}

		canceled, cancel := context.WithCancel(tctx)
		cancel()

		return mb.MapDelete(canceled, "planned_items", "k-1")
	})
	assertErrorCode(t, err, errorfamily.Infrastructure, "sqliteengine.map_delete_flush")
}

func TestErrorCodes_Rejection_InvalidIdentifier(t *testing.T) {
	t.Parallel()

	const badColumn = "status)"
	badFilter := []metaengine.FilterSpec{{Column: badColumn, Op: metaengine.FilterEq}}
	badSort := &metaengine.SortSpec{Column: badColumn}

	tests := []struct {
		name    string
		filters []metaengine.FilterSpec
		sort    *metaengine.SortSpec
		push    string
		stream  string
	}{
		{
			name:    "filter column",
			filters: badFilter,
			push:    "sqliteengine.map_scan_filter_column",
			stream:  "sqliteengine.stream_query_filter_column",
		},
		{
			name:   "sort column",
			sort:   badSort,
			push:   "sqliteengine.map_scan_sort_column",
			stream: "sqliteengine.stream_query_sort_column",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, eng := openErrorCodesDB(t)
			ctx := context.Background()

			_, err := eng.(errorCodesPushdown).PushdownMapScan(ctx, "tasks", tt.filters, tt.sort, nil, 10)
			assertErrorCode(t, err, errorfamily.Rejection, tt.push)

			for _, streamErr := range eng.(metaengine.StreamingScan).StreamScan(ctx, "tasks", tt.filters, tt.sort) {
				assertErrorCode(t, streamErr, errorfamily.Rejection, tt.stream)

				return
			}

			t.Fatal("StreamScan yielded no error for an invalid identifier")
		})
	}
}
