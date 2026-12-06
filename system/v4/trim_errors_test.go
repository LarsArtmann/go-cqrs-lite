package system

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"

	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4"
	metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/snapshot/v4"
)

type trimErrorCase struct {
	name string
	code string
	call func(context.Context, *System) error
}

func trimErrorSqliteSystem(t *testing.T) *System {
	t.Helper()

	return trimErrorSqliteSystemWithDSN(t, trimErrorSqliteDSN(t, "trim-errors.db"))
}

func trimErrorSqliteSystemWithDSN(t *testing.T, dsn string) *System {
	t.Helper()

	sys, err := New(context.Background(), DomainConfig{QueryAudit: query.AuditMetadata}, DeploymentConfig{
		Engines: map[string]EngineConfig{"primary": {Driver: "sqlite", DSN: dsn}},
		Instances: []InstanceConfig{
			{Role: RoleSourceOfTruth, Engine: "primary"},
			{Role: RoleProjections, Engine: "primary"},
		},
	})
	if err != nil {
		t.Fatalf("system.New (sqlite): %v", err)
	}

	t.Cleanup(func() { _ = sys.Close() })

	return sys
}

func trimErrorMemorySystem(t *testing.T) *System {
	t.Helper()

	sys, err := New(context.Background(), DomainConfig{QueryAudit: query.AuditMetadata}, DeploymentConfig{
		Engines:   map[string]EngineConfig{"primary": {Driver: "memory"}},
		Instances: []InstanceConfig{{Role: RoleSourceOfTruth, Engine: "primary"}},
	})
	if err != nil {
		t.Fatalf("system.New (memory): %v", err)
	}

	t.Cleanup(func() { _ = sys.Close() })

	return sys
}

func trimErrorEmptySystem(t *testing.T) *System {
	t.Helper()

	sys, err := New(context.Background(), DomainConfig{}, DeploymentConfig{})
	if err != nil {
		t.Fatalf("system.New (no deployment): %v", err)
	}

	t.Cleanup(func() { _ = sys.Close() })

	return sys
}

func trimErrorCanceledCtx(t *testing.T) context.Context {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func trimErrorSweepJournal(ctx context.Context, sys *System) error {
	_, err := sys.TrimJournalBefore(ctx, time.Now())

	return err
}

func trimErrorSweepQueryLog(ctx context.Context, sys *System) error {
	_, err := sys.TrimQueryLogBefore(ctx, time.Now())

	return err
}

func trimErrorSweepCommandLog(ctx context.Context, sys *System) error {
	_, err := sys.TrimCommandLogBefore(ctx, time.Now())

	return err
}

func trimErrorSurfaceCalls() []trimErrorCase {
	return []trimErrorCase{
		{"TrimJournalBefore", "system.trim_unavailable", trimErrorSweepJournal},
		{"TrimQueryLogBefore", "system.trim_unavailable", trimErrorSweepQueryLog},
		{"TrimCommandLogBefore", "system.trim_unavailable", trimErrorSweepCommandLog},
	}
}

func trimErrorAssertRejection(t *testing.T, cases []trimErrorCase, sys *System) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(context.Background(), sys)
			if !errors.Is(err, ErrTrimUnavailable) {
				t.Fatalf("err=%v, want errors.Is ErrTrimUnavailable", err)
			}

			if got := errorfamily.Code(err); got != tc.code {
				t.Fatalf("code=%q, want %q (err=%v)", got, tc.code, err)
			}

			if got := errorfamily.Classify(err); got != errorfamily.Rejection {
				t.Fatalf("family=%v, want Rejection (err=%v)", got, err)
			}
		})
	}
}

func TestSystem_TrimErrors_WithoutDeploymentIsRejection(t *testing.T) {
	t.Parallel()

	trimErrorAssertRejection(t, trimErrorSurfaceCalls(), trimErrorEmptySystem(t))
}

func TestSystem_TrimErrors_OnMemoryEngineIsRejection(t *testing.T) {
	t.Parallel()

	trimErrorAssertRejection(t, trimErrorSurfaceCalls(), trimErrorMemorySystem(t))
}

func TestSystem_TrimErrors_CanceledContextNamesInfrastructureCode(t *testing.T) {
	t.Parallel()

	legacy := trimErrorLegacyRef(t)

	cases := []trimErrorCase{
		{
			"TrimStream resolves the stream key", "system.trim_resolve_stream_key",
			func(ctx context.Context, sys *System) error {
				_, err := sys.TrimStream(ctx, legacy)

				return err
			},
		},
		{"TrimJournalBefore sweeps the journal", "system.sweep_journal", trimErrorSweepJournal},
		{"TrimQueryLogBefore sweeps the query log", "system.sweep_audit_log", trimErrorSweepQueryLog},
		{"TrimCommandLogBefore sweeps the command log", "system.sweep_audit_log", trimErrorSweepCommandLog},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.call(trimErrorCanceledCtx(t), trimErrorSqliteSystem(t))
			if got := errorfamily.Code(err); got != tc.code {
				t.Fatalf("code=%q, want %q (err=%v)", got, tc.code, err)
			}

			if got := errorfamily.Classify(err); got != errorfamily.Infrastructure {
				t.Fatalf("family=%v, want Infrastructure (err=%v)", got, err)
			}

			if !errors.Is(err, context.Canceled) {
				t.Fatalf("err=%v, want errors.Is context.Canceled", err)
			}
		})
	}
}

func trimErrorSqliteDSN(t *testing.T, name string) string {
	t.Helper()

	return "file:" + filepath.Join(t.TempDir(), name)
}

func trimErrorLegacyRef(t *testing.T) id.StreamRef {
	t.Helper()

	streamID, err := id.ParseStreamID("01LEGACY0000000000000002")
	if err != nil {
		t.Fatalf("parse legacy stream id: %v", err)
	}

	ref := id.NewStreamRef("Task", streamID)
	if legacyStreamKey(ref) == ref.StreamKey() {
		t.Fatalf("fixture premise broken: %s has no legacy key form", ref.StreamKey())
	}

	return ref
}

func trimErrorOpenRaw(t *testing.T, dsn string) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return db
}

func trimErrorSeedLegacyRow(t *testing.T, dsn string, ref id.StreamRef) {
	t.Helper()

	eng, err := sqliteengine.NewSQLiteEngine(trimErrorOpenRaw(t, dsn))
	if err != nil {
		t.Fatalf("NewSQLiteEngine: %v", err)
	}

	envelope, err := json.Marshal(map[string]any{
		"id":          "01LEGEVENT0000000000000002",
		"type":        "task.completed",
		"stream_id":   ref.ID.Get(),
		"stream_type": "Task",
		"version":     1,
		"payload":     []byte{0xa1, 0x02, 0x69, 0x64},
		"encoding":    "cbor",
		"metadata":    []byte(`{}`),
		"occurred_at": "2026-10-17T09:00:00Z",
	})
	if err != nil {
		t.Fatalf("marshal legacy envelope: %v", err)
	}

	backend := eng.(metaengine.StreamLogBackend)
	if err := backend.StreamAppend(
		context.Background(), "events", legacyStreamKey(ref), []any{string(envelope)},
	); err != nil {
		t.Fatalf("seed legacy row: %v", err)
	}

	if err := eng.Close(); err != nil {
		t.Fatalf("close seeding engine: %v", err)
	}
}

func trimErrorBlockDeletes(t *testing.T, dsn, table, streamKey string) {
	t.Helper()

	db := trimErrorOpenRaw(t, dsn)

	trigger := `CREATE TRIGGER block_trim BEFORE DELETE ON ` + table + ` WHEN OLD.stream_id = '` + streamKey + `'
		BEGIN SELECT RAISE(ABORT, 'blocked by fixture'); END`

	if _, err := db.Exec(trigger); err != nil {
		t.Fatalf("create blocking trigger: %v", err)
	}
}

func trimErrorChainCodes(err error) []string {
	var codes []string

	for cur := err; cur != nil; cur = errors.Unwrap(cur) {
		codes = append(codes, errorfamily.Code(cur))
	}

	return codes
}

func TestSystem_TrimErrors_RefusedDeleteNamesTrimStreamCode(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		table    string
		blocked  func(id.StreamRef) string
		inner    string
		snapshot bool
	}{
		{"journal rows", "meta_stream_log", legacyStreamKey, "system.trim_stream", false},
		{"shadowed snapshot", "meta_snapshot", id.StreamRef.StreamKey, "system.snapshot_delete", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			ref := trimErrorLegacyRef(t)
			dsn := trimErrorSqliteDSN(t, tc.table+".db")

			trimErrorSeedLegacyRow(t, dsn, ref)

			sys := trimErrorSqliteSystemWithDSN(t, dsn)
			trimErrorBlockDeletes(t, dsn, tc.table, tc.blocked(ref))

			if tc.snapshot {
				if err := sys.SnapshotStore().Save(ctx, snapshot.Snapshot{
					StreamID: ref.ID, StreamType: "Task", Version: 1, State: []byte(`{"state":"legacy"}`),
				}); err != nil {
					t.Fatalf("snapshot save: %v", err)
				}
			}

			_, err := sys.TrimStream(ctx, ref)
			trimErrorAssertRefused(t, err, tc.inner)
		})
	}
}

func trimErrorAssertRefused(t *testing.T, err error, inner string) {
	t.Helper()

	if err == nil {
		t.Fatal("TrimStream succeeded although the delete is refused")
	}

	if got := errorfamily.Code(err); got != "system.trim_stream" {
		t.Fatalf("code=%q, want system.trim_stream (err=%v)", got, err)
	}

	if got := errorfamily.Classify(err); got != errorfamily.Infrastructure {
		t.Fatalf("family=%v, want Infrastructure (err=%v)", got, err)
	}

	if codes := trimErrorChainCodes(err); !slices.Contains(codes, inner) {
		t.Fatalf("chain codes=%v, want to contain %q (err=%v)", codes, inner, err)
	}

	if errors.Is(err, ErrTrimUnavailable) {
		t.Fatalf("err=%v, must not match ErrTrimUnavailable", err)
	}
}
