package system_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// payloadQuery is a query that exposes what was asked, the way a transport
// decoder builds one: the payload rides beside the basic query.
type payloadQuery struct {
	*query.BasicQuery

	payload []byte
}

func (q *payloadQuery) Payload() []byte { return q.payload }

// auditDeployment boots one memory engine as source-of-truth, which builds
// the query audit store.
func auditDeployment() system.DeploymentConfig {
	return system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{
			"primary": {Driver: "memory"},
		},
		Instances: []system.InstanceConfig{
			{Role: system.RoleSourceOfTruth, Engine: "primary"},
		},
	}
}

// registerProbeQuery registers a handler that answers every query with "ok".
func registerProbeQuery(t *testing.T, sys *system.System) {
	t.Helper()

	err := sys.QueryDispatcher().Register("audit.probe", func(context.Context, query.Query) (any, error) {
		return "ok", nil
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
}

// recordedQueries reads the whole trail of the system's query store.
func recordedQueries(t *testing.T, sys *system.System) []*query.PersistedQuery {
	t.Helper()

	journal, ok := sys.QueryStore().(query.QueryJournal)
	if !ok {
		t.Fatalf("query store %T cannot list its trail", sys.QueryStore())
	}

	records, err := journal.ReadAllQueries(context.Background())
	if err != nil {
		t.Fatalf("ReadAllQueries: %v", err)
	}

	return records
}

// TestSystem_QueryAudit_RecordsEveryQueryWithItsIdentity pins the opt-in
// writer: DomainConfig.QueryAudit makes the system's own query store a
// written one, and the record carries who issued the read.
func TestSystem_QueryAudit_RecordsEveryQueryWithItsIdentity(t *testing.T) {
	t.Parallel()

	sys, err := system.New(context.Background(),
		system.DomainConfig{QueryAudit: query.AuditMetadata}, auditDeployment())
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer sys.Close()

	registerProbeQuery(t, sys)

	userID, clientID := id.NewUserID(), id.NewClientID()
	// The device key is stamped the way cqrs-htmx's transport stamps it at
	// the published query pin: the event-side key as a custom entry.
	deviceKey := query.MetadataKey(event.MetadataKeyClientID)
	probe, err := query.New("audit.probe",
		query.WithUserID(userID), query.WithCustomMetadata(string(deviceKey), clientID.String()),
		query.WithRequestID(id.NewRequestID()))
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	if _, err := sys.QueryDispatcher().Dispatch(context.Background(), probe); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}

	records := recordedQueries(t, sys)
	if len(records) != 1 {
		t.Fatalf("recorded %d queries, want 1", len(records))
	}

	record := records[0]
	if record.Type() != "audit.probe" || record.ID() != probe.Metadata().RequestID {
		t.Errorf("record = %s (%s), want audit.probe carrying the request's ID", record.Type(), record.ID())
	}

	if record.Metadata().UserID != userID {
		t.Errorf("record user = %s, want %s", record.Metadata().UserID, userID)
	}

	if got := record.Metadata().Custom[deviceKey]; got != clientID.String() {
		t.Errorf("record device key = %q, want %q", got, clientID)
	}

	if record.Payload() != nil {
		t.Errorf("AuditMetadata recorded a payload: %q", record.Payload())
	}
}

// TestSystem_QueryAuditFull_RecordsWhatWasAsked pins the payload level.
func TestSystem_QueryAuditFull_RecordsWhatWasAsked(t *testing.T) {
	t.Parallel()

	sys, err := system.New(context.Background(),
		system.DomainConfig{QueryAudit: query.AuditFull}, auditDeployment())
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer sys.Close()

	registerProbeQuery(t, sys)

	basic, err := query.New("audit.probe")
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	asked := &payloadQuery{BasicQuery: basic, payload: []byte(`{"term":"boots"}`)}
	if _, err := sys.QueryDispatcher().Dispatch(context.Background(), asked); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}

	records := recordedQueries(t, sys)
	if len(records) != 1 || string(records[0].Payload()) != `{"term":"boots"}` {
		t.Fatalf("AuditFull records = %d, payload %q; want the asked payload", len(records), payloadOf(records))
	}
}

// TestSystem_QueryAudit_OffByDefault pins the v4 default: a bare system.New
// leaves the query store unwritten.
func TestSystem_QueryAudit_OffByDefault(t *testing.T) {
	t.Parallel()

	sys, err := system.New(context.Background(), system.DomainConfig{}, auditDeployment())
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer sys.Close()

	registerProbeQuery(t, sys)

	probe, err := query.New("audit.probe")
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	if _, err := sys.QueryDispatcher().Dispatch(context.Background(), probe); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}

	if records := recordedQueries(t, sys); len(records) != 0 {
		t.Errorf("a system built without QueryAudit recorded %d queries", len(records))
	}
}

// TestSystem_QueryAudit_RecordsAQueryTheDomainRejects pins the placement:
// the recorder is installed before the Queries callback runs, so middleware
// the consumer adds there sits inside it and a rejected query is recorded.
func TestSystem_QueryAudit_RecordsAQueryTheDomainRejects(t *testing.T) {
	t.Parallel()

	errRejected := errors.New("rejected by domain middleware")
	domain := system.DomainConfig{
		QueryAudit: query.AuditMetadata,
		Queries: func(sys *system.System) {
			sys.QueryDispatcher().Use(func(next query.Handler) query.Handler {
				return func(context.Context, query.Query) (any, error) { return nil, errRejected }
			})

			registerProbeQuery(t, sys)
		},
	}

	sys, err := system.New(context.Background(), domain, auditDeployment())
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer sys.Close()

	probe, err := query.New("audit.probe")
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	if _, err := sys.QueryDispatcher().Dispatch(context.Background(), probe); !errors.Is(err, errRejected) {
		t.Fatalf("Dispatch error = %v, want the domain rejection", err)
	}

	if records := recordedQueries(t, sys); len(records) != 1 {
		t.Errorf("a rejected query was recorded %d times, want once: the trail must show the attempt", len(records))
	}
}

// TestSystem_QueryAudit_WithoutAQueryStoreRecordsNothing pins the nil-surface
// fact: a deployment with no source-of-truth builds no query store, and the
// opt-in neither fails construction nor changes the read.
func TestSystem_QueryAudit_WithoutAQueryStoreRecordsNothing(t *testing.T) {
	t.Parallel()

	sys, err := system.New(context.Background(),
		system.DomainConfig{QueryAudit: query.AuditFull}, system.DeploymentConfig{})
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer sys.Close()

	if sys.QueryStore() != nil {
		t.Fatalf("a deployment without a source-of-truth built a query store (%T)", sys.QueryStore())
	}

	registerProbeQuery(t, sys)

	probe, err := query.New("audit.probe")
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	result, err := sys.QueryDispatcher().Dispatch(context.Background(), probe)
	if err != nil || result != "ok" {
		t.Fatalf("Dispatch = %v, %v; want ok, nil", result, err)
	}
}

// TestSystem_QueryAudit_SqliteDeploymentRecords pins the durable deployment
// shape: the same opt-in on a file-backed SQLite engine.
func TestSystem_QueryAudit_SqliteDeploymentRecords(t *testing.T) {
	t.Parallel()

	dsn := "file:" + filepath.Join(t.TempDir(), "audit.db")
	sys, err := system.New(context.Background(),
		system.DomainConfig{QueryAudit: query.AuditMetadata},
		system.Standard(system.DeploymentConfig{
			Engines: map[string]system.EngineConfig{"primary": {Driver: "sqlite", DSN: dsn}},
		}))
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer sys.Close()

	registerProbeQuery(t, sys)

	probe, err := query.New("audit.probe", query.WithUserID(id.NewUserID()))
	if err != nil {
		t.Fatalf("query.New: %v", err)
	}

	if _, err := sys.QueryDispatcher().Dispatch(context.Background(), probe); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}

	if records := recordedQueries(t, sys); len(records) != 1 {
		t.Errorf("SQLite deployment recorded %d queries, want 1", len(records))
	}
}

func payloadOf(records []*query.PersistedQuery) string {
	if len(records) == 0 {
		return "<none>"
	}

	return string(records[0].Payload())
}
