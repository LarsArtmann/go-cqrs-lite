package systemcatalog

import (
	"context"
	"encoding/json/v2"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-cqrs-lite/catalog/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// ─── Deployment derivation (#172) ───

func fixtureDeployment() system.DeploymentConfig {
	return system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{
			"primary": {Driver: "sqlite", DSN: "file:secret-path/db.sqlite"},
			"report":  {Driver: "duckdb", DSN: "secret.duckdb"},
		},
		Instances: []system.InstanceConfig{
			{Role: system.RoleSourceOfTruth, Engine: "primary"},
			{Role: system.RoleProjections, Engines: []string{"primary", "report"}},
		},
	}
}

func TestFromDomainConfig_WithDeployment(t *testing.T) {
	cat, err := FromDomainConfig(context.Background(), fixtureDomain(),
		WithTitle("Task Service"), WithDeployment(fixtureDeployment()))
	if err != nil {
		t.Fatalf("FromDomainConfig: %v", err)
	}

	if len(cat.DataStores) != 2 {
		t.Fatalf("data stores = %+v, want 2", cat.DataStores)
	}

	primary, report := cat.DataStores[0], cat.DataStores[1]
	if primary.ID != "primary" || primary.ContainerType != "database" || primary.Technology != "sqlite" {
		t.Errorf("primary = %+v", primary)
	}

	if report.ID != "report" || report.Technology != "duckdb" {
		t.Errorf("report = %+v", report)
	}

	wantRefs := []catalog.DataStoreID{"primary", "report"}
	svc := cat.Services[0]
	if !slices.Equal(svc.ReadsFrom, wantRefs) || !slices.Equal(svc.WritesTo, wantRefs) {
		t.Errorf("reads = %v writes = %v, want %v", svc.ReadsFrom, svc.WritesTo, wantRefs)
	}

	if warnings := cat.Warnings(); len(warnings) != 0 {
		t.Errorf("declared stores must clear the warning: %v", warnings)
	}

	if !strings.Contains(string(primary.Summary), "source-of-truth") ||
		!strings.Contains(string(report.Summary), "projections") {
		t.Errorf("summaries = %q / %q, want the served roles", primary.Summary, report.Summary)
	}

	exported, err := json.Marshal(cat.DataStores)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	if strings.Contains(string(exported), "secret") {
		t.Errorf("DSN leaked into the catalog: %s", exported)
	}
}

func TestFromDomainConfig_NoDeploymentWarns(t *testing.T) {
	cat, err := FromDomainConfig(context.Background(), fixtureDomain())
	if err != nil {
		t.Fatalf("FromDomainConfig: %v", err)
	}

	if len(cat.DataStores) != 0 {
		t.Errorf("ephemeral memory engines must not be documented: %+v", cat.DataStores)
	}

	warnings := cat.Warnings()
	if len(warnings) != 1 || warnings[0].Path != "services[system]" {
		t.Errorf("warnings = %v, want one on services[system]", warnings)
	}
}

func TestFromDomainConfig_DeploymentDuplicateIsError(t *testing.T) {
	_, err := FromDomainConfig(context.Background(), fixtureDomain(),
		WithDeployment(fixtureDeployment()),
		WithCurator(func(b *catalog.Builder) {
			b.AddDataStore(catalog.DataStore{ID: "primary", Name: "Curated primary"})
		}),
	)
	if !errors.Is(err, ErrDuplicateDataStore) {
		t.Fatalf("curator overwriting a derived store: err = %v", err)
	}

	builder := catalog.NewBuilder("T", "1")
	builder.AddDataStore(catalog.DataStore{ID: "primary", Name: "Hand-registered"})
	err = DeriveInto(builder, bootedSystem(t), fixtureDomain(), WithDeployment(fixtureDeployment()))
	if !errors.Is(err, ErrDuplicateDataStore) {
		t.Fatalf("hand-registered store colliding with a derived engine: err = %v", err)
	}
}

func TestDeriveInto_CuratorMayAddOtherStores(t *testing.T) {
	cat, err := FromDomainConfig(context.Background(), fixtureDomain(),
		WithDeployment(fixtureDeployment()),
		WithCurator(func(b *catalog.Builder) {
			b.AddDataStore(catalog.DataStore{ID: "tasks-db", Name: "Tasks DB"})
		}),
	)
	if err != nil {
		t.Fatalf("FromDomainConfig: %v", err)
	}

	if len(cat.DataStores) != 3 {
		t.Errorf("data stores = %+v, want derived 2 + curated 1", cat.DataStores)
	}
}

func TestDeriveDeployment_InvalidDeployments(t *testing.T) {
	tests := map[string]system.DeploymentConfig{
		"undeclared engine": {
			Engines:   map[string]system.EngineConfig{"primary": {Driver: "sqlite"}},
			Instances: []system.InstanceConfig{{Role: system.RoleEvents, Engine: "ghost"}},
		},
		"instance without engine": {
			Engines:   map[string]system.EngineConfig{"primary": {Driver: "sqlite"}},
			Instances: []system.InstanceConfig{{Role: system.RoleEvents}},
		},
		"unknown role": {
			Engines:   map[string]system.EngineConfig{"primary": {Driver: "sqlite"}},
			Instances: []system.InstanceConfig{{Role: "cache", Engine: "primary"}},
		},
	}

	for name, deployment := range tests {
		builder := catalog.NewBuilder("T", "1")
		err := DeriveDeployment(builder, "svc", deployment)
		if !errors.Is(err, ErrInvalidDeployment) {
			t.Errorf("%s: err = %v, want ErrInvalidDeployment", name, err)
		}
	}

	if err := DeriveDeployment(nil, "svc", system.DeploymentConfig{}); err == nil {
		t.Error("nil builder must be rejected")
	}
}

func TestDeriveDeployment_StandaloneKeepsExistingRefs(t *testing.T) {
	builder := catalog.NewBuilder("T", "1")
	builder.AddService("svc", "Svc", "1", "")
	builder.ConfigureService("svc", catalog.ServiceReadsFrom("external-api"))
	builder.AddDataStore(catalog.DataStore{ID: "external-api", Name: "External"})

	if err := DeriveDeployment(builder, "svc", fixtureDeployment()); err != nil {
		t.Fatalf("DeriveDeployment: %v", err)
	}

	svc := builder.Build().Services[0]
	wantReads := []catalog.DataStoreID{"external-api", "primary", "report"}
	if !slices.Equal(svc.ReadsFrom, wantReads) {
		t.Errorf("reads = %v, want %v", svc.ReadsFrom, wantReads)
	}
}

func bootedSystem(t *testing.T) *system.System {
	t.Helper()

	sys, err := system.New(context.Background(), fixtureDomain(), memoryDeployment())
	if err != nil {
		t.Fatalf("boot: %v", err)
	}

	t.Cleanup(func() { _ = sys.Close() })

	return sys
}
