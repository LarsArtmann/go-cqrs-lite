package system_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// sweepableAuditSystem boots the standard topology over one file-backed
// sqlite engine, the deployment whose audit logs a sweeper can cut.
func sweepableAuditSystem(t *testing.T) *system.System {
	t.Helper()

	dsn := "file:" + filepath.Join(t.TempDir(), "audit-trim.db")
	sys, err := system.New(context.Background(),
		system.DomainConfig{QueryAudit: query.AuditMetadata},
		system.Standard(system.DeploymentConfig{
			Engines: map[string]system.EngineConfig{"primary": {Driver: "sqlite", DSN: dsn}},
		}))
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	t.Cleanup(func() { _ = sys.Close() })

	return sys
}

// recordAuditRows leaves two query records and one command record in the
// audit logs: the queries through the recorder, the command through the
// store the way a command audit middleware writes.
func recordAuditRows(t *testing.T, sys *system.System) {
	t.Helper()

	ctx := context.Background()
	registerProbeQuery(t, sys)

	for range 2 {
		probe, err := query.New("audit.probe", query.WithUserID(id.NewUserID()))
		if err != nil {
			t.Fatalf("query.New: %v", err)
		}

		if _, err := sys.QueryDispatcher().Dispatch(ctx, probe); err != nil {
			t.Fatalf("Dispatch: %v", err)
		}
	}

	ref := id.NewStreamRef("TrimProbe", id.NewStreamID())
	record, err := command.NewPersistedCommand("trim.probe.command", ref, []byte(`{}`))
	if err != nil {
		t.Fatalf("NewPersistedCommand: %v", err)
	}

	if err := sys.CommandStore().Save(ctx, ref, record); err != nil {
		t.Fatalf("command store Save: %v", err)
	}
}

// recordedCommands reads the whole trail of the system's command store.
func recordedCommands(t *testing.T, sys *system.System) []*command.PersistedCommand {
	t.Helper()

	journal, ok := sys.CommandStore().(command.CommandJournal)
	if !ok {
		t.Fatalf("command store %T cannot list its trail", sys.CommandStore())
	}

	records, err := journal.ReadAll(context.Background())
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}

	return records
}

// TestSystem_TrimAuditLogs_SqliteSweepsOldRecords pins both retention
// accessors through the system surface on the engine that can sweep: a
// cutoff in the past removes nothing, a cutoff in the future removes every
// record, and each accessor cuts only its own log.
func TestSystem_TrimAuditLogs_SqliteSweepsOldRecords(t *testing.T) {
	t.Parallel()

	sys := sweepableAuditSystem(t)
	recordAuditRows(t, sys)

	ctx := context.Background()

	removed, err := sys.TrimQueryLogBefore(ctx, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("TrimQueryLogBefore (past cutoff): %v", err)
	}

	if removed != 0 {
		t.Fatalf("past cutoff removed %d query records, want 0", removed)
	}

	removed, err = sys.TrimCommandLogBefore(ctx, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("TrimCommandLogBefore (past cutoff): %v", err)
	}

	if removed != 0 {
		t.Fatalf("past cutoff removed %d command records, want 0", removed)
	}

	removed, err = sys.TrimQueryLogBefore(ctx, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("TrimQueryLogBefore (future cutoff): %v", err)
	}

	if removed != 2 {
		t.Fatalf("future cutoff removed %d query records, want 2", removed)
	}

	if got := len(recordedQueries(t, sys)); got != 0 {
		t.Fatalf("the query log still holds %d records after the sweep", got)
	}

	if got := len(recordedCommands(t, sys)); got != 1 {
		t.Fatalf("the query sweep left %d command records, want 1", got)
	}

	removed, err = sys.TrimCommandLogBefore(ctx, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("TrimCommandLogBefore (future cutoff): %v", err)
	}

	if removed != 1 {
		t.Fatalf("future cutoff removed %d command records, want 1", removed)
	}

	if got := len(recordedCommands(t, sys)); got != 0 {
		t.Fatalf("the command log still holds %d records after the sweep", got)
	}
}

// TestSystem_TrimAuditLogs_EngineWithoutSweeperNamesTheClass: the in-process
// engine implements no metaengine.JournalSweeper, so both accessors answer
// the missing-capability class instead of a silent zero.
func TestSystem_TrimAuditLogs_EngineWithoutSweeperNamesTheClass(t *testing.T) {
	t.Parallel()

	sys, err := system.New(context.Background(),
		system.DomainConfig{QueryAudit: query.AuditMetadata}, auditDeployment())
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer func() { _ = sys.Close() }()

	recordAuditRows(t, sys)

	ctx := context.Background()

	removed, err := sys.TrimQueryLogBefore(ctx, time.Now().Add(time.Hour))
	if !errors.Is(err, system.ErrTrimUnavailable) {
		t.Fatalf("TrimQueryLogBefore on memory: err=%v, want ErrTrimUnavailable", err)
	}

	if removed != 0 {
		t.Fatalf("TrimQueryLogBefore on memory removed %d, want 0", removed)
	}

	removed, err = sys.TrimCommandLogBefore(ctx, time.Now().Add(time.Hour))
	if !errors.Is(err, system.ErrTrimUnavailable) {
		t.Fatalf("TrimCommandLogBefore on memory: err=%v, want ErrTrimUnavailable", err)
	}

	if removed != 0 {
		t.Fatalf("TrimCommandLogBefore on memory removed %d, want 0", removed)
	}

	if got := len(recordedQueries(t, sys)); got != 2 {
		t.Fatalf("the query log holds %d records after a refused sweep, want 2", got)
	}
}

// TestSystem_TrimAuditLogs_WithoutStoresNamesTheClass: a deployment without a
// source-of-truth wires neither audit store, and both accessors answer the
// same class on the nil store.
func TestSystem_TrimAuditLogs_WithoutStoresNamesTheClass(t *testing.T) {
	t.Parallel()

	sys, err := system.New(context.Background(), system.DomainConfig{}, system.DeploymentConfig{})
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer func() { _ = sys.Close() }()

	if _, err := sys.TrimQueryLogBefore(context.Background(), time.Now()); !errors.Is(err, system.ErrTrimUnavailable) {
		t.Fatalf("TrimQueryLogBefore without a query store: err=%v, want ErrTrimUnavailable", err)
	}

	if _, err := sys.TrimCommandLogBefore(
		context.Background(),
		time.Now(),
	); !errors.Is(
		err,
		system.ErrTrimUnavailable,
	) {
		t.Fatalf("TrimCommandLogBefore without a command store: err=%v, want ErrTrimUnavailable", err)
	}
}
