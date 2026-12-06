package system_test

import (
	"context"
	"testing"
	"time"

	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/schema/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// TestSystem_TrimStream_ThroughDeclaredSchemaAndCache pins #170: declaring
// event schemas (which decorates the event store) and wiring the cache tier
// (which wraps it) both leave TrimStream able to reach the engine adapter.
func TestSystem_TrimStream_ThroughDeclaredSchemaAndCache(t *testing.T) {
	t.Parallel()

	// Module-isolated runs resolve the last PUBLISHED event/v4, which may
	// predate the decorator's Unwrap; the pin is only meaningful with it.
	if !trimDecoratorUnwraps() {
		t.Skip("event/v4 decorator without Unwrap: needs the event/v4 release that adds it")
	}

	declaration := schema.Event("trim.probe.a1", 2,
		schema.RenameField("trim.probe.a1", 1, "name", "label"),
	)

	for _, tc := range []struct {
		name   string
		cached bool
	}{
		{name: "schema-decorated"},
		{name: "schema-decorated and cached", cached: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			removed := trimDeclaredStream(t, declaration, trimMemoryDeployment(tc.cached))
			if removed != 1 {
				t.Fatalf("TrimStream removed %d rows, want 1", removed)
			}
		})
	}
}

// trimMemoryDeployment boots one memory engine, optionally with a cache tier.
func trimMemoryDeployment(cached bool) system.DeploymentConfig {
	deployment := system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{"primary": {Driver: "memory"}},
		Instances: []system.InstanceConfig{
			{Role: system.RoleSourceOfTruth, Engine: "primary"},
		},
	}

	if cached {
		deployment.Instances[0].Cache = &system.CacheConfig{Capacity: 64}
	}

	return deployment
}

// trimDeclaredStream boots a schema-declaring system over deployment, writes
// one versioned event, trims its stream and asserts the stream is gone.
func trimDeclaredStream(
	t *testing.T,
	declaration schema.EventSchema,
	deployment system.DeploymentConfig,
) int64 {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	sys, err := system.New(ctx, system.DomainConfig{
		Schema:                  []schema.EventSchema{declaration},
		StampSchemaFingerprints: true,
	}, deployment)
	if err != nil {
		t.Fatalf("system.New: %v", err)
	}

	defer func() { _ = sys.Close() }()

	ref := id.NewStreamRef("TrimProbe", id.NewStreamID())

	v1, err := event.NewEvent("trim.probe.a1", ref.ID, "TrimProbe", 1,
		[]byte(`{"name":"a"}`), event.WithSchemaVersion(1))
	if err != nil {
		t.Fatalf("NewEvent: %v", err)
	}

	if err := sys.EventStore().Save(ctx, ref, []event.Event{v1}, 0); err != nil {
		t.Fatalf("save: %v", err)
	}

	removed, err := sys.TrimStream(ctx, ref)
	if err != nil {
		t.Fatalf("TrimStream: %v", err)
	}

	if loaded, err := sys.EventStore().Load(ctx, ref); err != nil || len(loaded) != 0 {
		t.Fatalf("Load after trim: (%d events, %v), want (0, <nil>)", len(loaded), err)
	}

	return removed
}

// trimDecoratorUnwraps reports whether the resolved event/v4 decorator
// exposes Unwrap (two nil transforms return the store unchanged, so a real
// decorator is needed to probe).
func trimDecoratorUnwraps() bool {
	pass := func(events []event.Event) ([]event.Event, error) { return events, nil }
	decorated := event.DecorateStore(eventtest.NewFakeStore(), pass, nil)
	_, ok := decorated.(interface{ Unwrap() event.Store })

	return ok
}
