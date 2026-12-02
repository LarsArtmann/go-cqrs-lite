# system — Deployer-Driven Composition Root

[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/go-cqrs-lite/system/v4.svg)](https://pkg.go.dev/github.com/larsartmann/go-cqrs-lite/system/v4)

The next-generation composition root for go-cqrs-lite. The consumer provides
only domain types (`DomainConfig`); the operator provides only infrastructure
decisions (`DeploymentConfig`). The two are separate types, compiler-enforced.
The `System` owns all infrastructure wiring internally.

```bash
go get github.com/larsartmann/go-cqrs-lite/system/v4
```

## Why?

`stack.Bundle` (deprecated — removed in v5, ADR-0123) is a bag of peer
capability fields — flexible, but the consumer
must wire them together manually. `system` goes further: the consumer declares
domain intent (deciders, commands, queries, projections), the operator declares
infrastructure (engines, bus, durability), and `System.New` wires everything
together automatically. This separation means domain code never touches
infrastructure choices.

## Quick Start

```go
package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/larsartmann/go-cqrs-lite/command/v4"
	"github.com/larsartmann/go-cqrs-lite/decider/v4"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
	"github.com/larsartmann/go-cqrs-lite/id/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

// ── Domain types ──

type TaskCreated struct {
	Title string
	At    time.Time
}

type TaskState struct {
	Title  string
	Status string
	Exists bool
}

func applyTask(state TaskState, evt event.Event) (TaskState, error) {
	switch evt.Type() {
	case "task.created":
		var p TaskCreated
		_ = json.Unmarshal(evt.Payload(), &p)
		state.Title = p.Title
		state.Status = "pending"
		state.Exists = true
	}
	return state, nil
}

func main() {
	ctx := context.Background()

	// Consumer: declare domain logic
	domain := system.DomainConfig{
		Commands: func(sys *system.System) {
			system.RegisterDecider(sys, "Task", decider.Decider[TaskState]{
				Initial: TaskState{},
				Apply:   applyTask,
			})

			system.RegisterCommand[*command.BasicCommand, TaskState](sys, "task.create",
				func(ctx context.Context, cmd *command.BasicCommand) system.Op[TaskState] {
					return system.Execute(ctx, cmd.StreamID(), "Task",
						func(state TaskState, ver event.Version) ([]event.Event, error) {
							if state.Exists {
								return nil, errors.New("task already exists")
							}
							evt, err := event.New("task.created", cmd.StreamID(), "Task", ver+1,
								TaskCreated{Title: "my first task", At: time.Now()})
							if err != nil {
								return nil, err
							}
							return []event.Event{evt}, nil
						})
				})
		},
	}

	// Operator: declare infrastructure
	deployment := system.DeploymentConfig{
		Engines: map[string]system.EngineConfig{
			"primary": {Driver: "memory"},
		},
		Instances: []system.InstanceConfig{
			{Role: system.RoleSourceOfTruth, Engine: "primary"},
		},
	}

	// System wires everything
	sys, err := system.New(ctx, domain, deployment)
	if err != nil {
		log.Fatal(err)
	}
	defer sys.Close()

	// Start projections (if configured)
	if err := sys.Start(ctx); err != nil {
		log.Fatal(err)
	}

	// Dispatch a command
	taskID := id.NewStreamID()
	createCmd, _ := command.New("task.create", taskID)
	if err := sys.CommandDispatcher().Dispatch(ctx, createCmd); err != nil {
		log.Fatal(err)
	}

	// Verify events were persisted
	ref := id.NewStreamRef("Task", taskID)
	events, err := sys.EventStore().Load(ctx, ref)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("created task with %d event(s)\n", len(events))
}
```

## Declaring Event Schemas (upcasting + typed projection decode)

One declaration list feeds BOTH `DomainConfig.Schema` (upcasting) and
`DomainConfig.ProjectionTypeDecoder` (typed folds), so the declaration — not
the wiring — stays the single source of truth:

```go
import "github.com/larsartmann/go-cqrs-lite/schema/v4"

set := system.Schemas()
set = system.SchemaEvent[TaskCreated](set, "task.created", 1)
set = system.SchemaEvent[TaskRenamed](set, "task.renamed", 2,
	schema.RenameField("task.renamed", 1, "name", "title"))
decls, err := set.Build()

domain := system.DomainConfig{
	Schema:                decls.Declarations(),
	ProjectionTypeDecoder: decls.TypeDecoder(),
	// ...Commands, Projections, Evolutions as above
}
```

Duplicate event types fail at `Build` (before composition); an empty set is
legal and opts the project out of upcasting entirely. See
`SchemaEvent`/`SchemaDeclarations` in `schema_declarations.go`.

## Standard Topology (one call, ADR-0165)

Most deployments want the same three tiers: a command/event WAL, a query
audit log, and one-to-N projection stores. `Standard` stamps exactly that
when `Instances` is empty — `source-of-truth` + a dedicated `queries`
instance on the WAL engine ("primary" when declared, else the sorted-first
name), and a `projections` instance pooling every declared engine. It is a
data filler, not a builder: configs that already declare instances pass
through unchanged, and engines/durability/priorities stay operator-owned.

```go
sys, err := system.New(ctx, domain, system.Standard(deployment))
```

The same preset exists as CUE defaults (`config.cue` in this module —
`cue eval -e standard --out yaml`, no runtime CUE dependency) and as the
`nixosModules.cqrs` NixOS module from the repo flake (config rendering +
postgres/sqlite auto-provisioning; `cqrs.lib.hardenedService` supplies the
systemd fragment — the service unit stays app-owned).

## Two-Engine Deployment (events on disk, projections in memory)

Split roles across engines: the source of truth on a durable engine, the
projection layer on a fast one. The metaengine planner routes queries within
the projections engine pool. Verified against `system/v4.6.0`:

```go
import (
    _ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4" // registers "sqlite"
)

deployment := system.DeploymentConfig{
    Engines: map[string]system.EngineConfig{
        "primary":     {Driver: "sqlite", DSN: "/var/lib/myapp/events.db", Pragmas: []string{"journal_mode=WAL"}},
        "projections": {Driver: "memory"},
    },
    Instances: []system.InstanceConfig{
        {Role: system.RoleSourceOfTruth, Engine: "primary"},
        {Role: system.RoleProjections, Engine: "projections"},
    },
}
```

The projection host exists only when the domain declares projections
(`DomainConfig.Projections`/`Evolutions`) — a deployment without projections is
a pure event log and `System.ProjectionHost()` returns nil.

## Graph-Native Projections (deployment picks the traversal engine)

Domains declare relations as events folded into `metaengine.Edge` records
(see the skill's [recipes §2.44](../../.agents/skills/go-cqrs-lite/references/recipes.md)
and the behavior-verified [`example/graph-native`](../../example/graph-native));
the OPERATOR picks which engine serves the traversals — same domain code,
different `DeploymentConfig`:

```yaml
# sqlite serves both roles (recursive CTE over meta_graph_edges):
engines:
  primary:
    driver: sqlite
    dsn: /var/lib/myapp/events.db
instances:
  - role: source-of-truth
    engine: primary
  - role: projections
    engine: primary

# ...or route projections to Dgraph (native @recurse traversal; DSN is a
# plain gRPC address) by changing ONLY the deployment:
# engines:
#   graph:
#     driver: dgraph
#     dsn: localhost:9080
```

Engine capability for the Graph ADT (traversal path / undirected / edge
removal) is engine-specific: sqlite + turso (recursive CTE, iterative
fallback), postgres + duckdb (WITH RECURSIVE), mysql (8.0+ CTE, probed
fallback), dgraph (native), badger (prefix-scan BFS), memory + iroh (BFS /
passthrough). Pebble and bbolt do not support the Graph ADT at all. Not every
graph engine has every capability — duckdb, for example, adds and traverses
edges but has no `GraphRemoveEdge` and no undirected traversal. The generated,
gated per-engine matrix (graph / edge removal / undirected / CGo):
[docs/engine-capabilities.md](../../docs/engine-capabilities.md); worked graph
recipes: [metaengine/COOKBOOK.md](../../metaengine/v4/COOKBOOK.md) and
[advanced.md §6.13](../../.agents/skills/go-cqrs-lite/references/advanced.md).

## Operator Config File (koanf YAML + env overrides)

`LoadConfig` reads the deployment from YAML — or JSON, picked by the `.json`
extension (stdlib decoding; `cue export --out json` output loads verbatim) —
and applies `CQRS_` env overrides (`CQRS_ENGINES__PRIMARY__DRIVER=postgres` —
double underscore maps to the koanf delimiter). Operators swap engines at
deployment time; the binary never changes:

```go
deployment, err := system.LoadConfig("/etc/myapp/cqrs.yaml")
if err != nil {
    log.Fatal(err)
}
sys, err := system.New(ctx, domain, deployment)
```

`cqrs.yaml` (same shape as the Go literals — every DeploymentConfig field
carries a koanf tag):

```yaml
engines:
  primary:
    driver: sqlite
    dsn: /var/lib/myapp/events.db
    pragmas: ["journal_mode=WAL", "busy_timeout=5000"]
  projections:
    driver: memory
instances:
  - role: source-of-truth
    engine: primary
  - role: projections
    engine: projections
acknowledge_warnings: [] # e.g. "durability-downgrade:events"
manifest_path: "" # pin projection-plan drift detection
```

## API

### Constructor

| Symbol                              | Description                                             |
| ----------------------------------- | ------------------------------------------------------- |
| `New(ctx, domain, deployment)`      | Creates a `*System` from domain + deployment configs.   |
| `System.Start(ctx)`                 | Starts projection workers and bus listeners.            |
| `System.Close()`                    | Graceful shutdown of all infrastructure.                |
| `System.GracefulClose(ctx)`         | Drains via [Drainer]s, then context-bounded `Close()`.  |
| `System.Drain(ctx)`                 | Drain in-flight work without closing (rolling deploys). |
| `System.HealthCheck(ctx)`           | Returns `nil` if all resources are healthy.             |
| `System.ResetProjection(ctx, name)` | Resets a projection checkpoint for replay.              |
| `System.RegisterDrainer(d)`         | Register a pre-close drainer for `GracefulClose`.       |
| `System.RegisterCloser(name, c)`    | Register an external `io.Closer` for lifecycle mgmt.    |

### Domain Registration

| Symbol                                  | Description                                          |
| --------------------------------------- | ---------------------------------------------------- |
| `RegisterDecider[State](sys, ...)`      | Register an aggregate decider with snapshot support. |
| `RegisterCommand[Cmd, State](sys, ...)` | Bind a command type to a decider.                    |
| `RegisterQuery[Q, R](sys, ...)`         | Register a typed query handler.                      |
| `DispatchQuery[Q, R](ctx, sys, q)`      | Dispatch a typed query.                              |

### Driver Registry

The driver registry lives in **metaengine** (the `database/sql` model).
Drivers self-register at `init()` time; the operator picks which to activate
via config.

| Symbol                               | Description                                              |
| ------------------------------------ | -------------------------------------------------------- |
| `metaengine.RegisterDriver(name, f)` | Register a storage engine factory (like `database/sql`). |
| `metaengine.LookupDriver(name)`      | Look up a registered driver factory by name.             |
| `metaengine.RegisteredDrivers()`     | List registered engine driver names.                     |

Built-in drivers: `memory` (always available). Additional drivers
(`sqlite`, `turso`, `postgres`, `mysql`, `pebble`, `bbolt`, `badger`,
`duckdb`, `dgraph`) self-register when their package is imported
via a blank import:

```go
import _ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4"
```

The full driver inventory with pure-Go/CGo and capability columns lives in
[docs/engine-capabilities.md](../../docs/engine-capabilities.md) — GENERATED
from source and kept honest by `nix run .#check-engine-capabilities`.
Note: the `graphadapter` bridge's `graph-memory` engine is NOT a
DeploymentConfig driver — it is a standalone `metaengine.Engine` for
hand-wiring ([graphadapter README](../../metaengine/graphadapter/v4/README.md)) —
and neither is `irohengine` (programmatic `irohengine.Replicated(local)`
wrapper, no registry driver). The two-level operator story behind this
registry: [ADR-0157](../../docs/adr/0157-engine-fleet-operation-two-level-story.md).

Bus drivers are wired directly via `watermill` (no registry). Only
`gochannel` (in-process) is supported; unknown driver names return an error
at construction time (no silent fallback).

### Introspection

| Symbol                            | Description                                               |
| --------------------------------- | --------------------------------------------------------- |
| `System.Snapshot(ctx)`            | Returns a `Topology` snapshot of all instances.           |
| `System.Health(ctx)`              | Aggregate health status string.                           |
| `System.HealthCheck(ctx)`         | Error if any resource is unhealthy.                       |
| `System.HealthCheckDetailed(ctx)` | Per-engine health status ([]EngineHealth).                |
| `System.Explain(ctx)`             | Human-readable explanation of the deployment.             |
| `System.EngineNames()`            | Engine names in deterministic sorted order (diagnostics). |
| `System.ShutdownOrder()`          | Resolved close order as engine names.                     |
| `System.LagPerProjection()`       | Per-projection lag map (delegates to host).               |
| `System.LagDuration()`            | Max lag across all workers.                               |
| `System.WorkerStatus()`           | Projection worker states.                                 |
| `System.ProjectionPlan()`         | Serializable plan for projection engines.                 |
| `System.ProjectionExplain()`      | Human-readable projection plan explanation.               |
| `System.VerifyProjections(ctx)`   | Verify projection stores match source-of-truth.           |

### Event Store (EventAdapter)

| Symbol                                 | Description                                                                                                                                                                                                                                                                                                                        |
| -------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `EventStore().Load(ctx, ref)`          | All events of one stream (see Quick Start).                                                                                                                                                                                                                                                                                        |
| `EventStore().LoadByEventID(ctx, eid)` | One event by its globally unique ID — indexed lookup when the engine implements `metaengine.EventByIDBackend` (the SQLite engine does, via a JSON-envelope expression index); `event.ErrEventNotFound` on a miss; `system.ErrLoadByEventIDUnsupported` on engines without the capability, so callers can degrade to journal reads. |

### Safety Checks

| Symbol                     | Description                                           |
| -------------------------- | ----------------------------------------------------- |
| `CheckSafety(ctx, deploy)` | Pre-construction safety report (WARN/ERROR per rule). |
| `System.ScreamReport()`    | Post-construction safety report.                      |

## Lifecycle

The System provides three shutdown methods with different semantics:

| Method               | Drains in-flight?  | Closes resources? | Context-bounded? | Use case                             |
| -------------------- | ------------------ | ----------------- | ---------------- | ------------------------------------ |
| `Close()`            | No                 | Yes               | No               | Fast shutdown (`defer sys.Close()`)  |
| `GracefulClose(ctx)` | Yes (via Drainers) | Yes               | Yes              | Kubernetes SIGTERM, deadline-bounded |
| `Drain(ctx)`         | Yes (via Drainers) | No                | Yes              | Rolling deploy (process stays alive) |

**Shutdown order** within `Close()` (and `GracefulClose`):

1. Projection host `Stop()` — workers drain and stop.
2. Engines — in topological order respecting `ShutdownDependencies` (cycles
   fall back to creation order).
3. External closers — in registration order (`RegisterCloser`).

All errors are joined and returned (not just the first). This means a failing
projection host does NOT prevent engine cleanup.

### Health Check (Detailed)

`HealthCheckDetailed` returns per-engine health status, including engines that
are healthy (nil error) and projection workers in a failed state. Use this for
dashboards; use `HealthCheck` (single error) for liveness probes.

```go
results := sys.HealthCheckDetailed(ctx)
for _, r := range results {
    if r.Error != nil {
        log.Printf("engine %s: UNHEALTHY: %v", r.Name, r.Error)
    } else {
        log.Printf("engine %s: healthy", r.Name)
    }
}
```

### Shutdown Dependencies

Declare close-time ordering so projections drain before the event store closes:

```go
domain := system.DomainConfig{
    ShutdownDependencies: []system.ShutdownDependency{
        {Before: "eventstore", After: "projectionhost"},
    },
}
```

### Drainer (Rolling Deploy)

Register a drainer to reject new requests during a rolling deploy, then close:

```go
// skip-validate
type httpDrainer struct{ server *http.Server }

func (d *httpDrainer) Drain(ctx context.Context) error {
    return d.server.Shutdown(ctx) // stop accepting, finish in-flight
}

sys.RegisterDrainer(&httpDrainer{server: srv})

// SIGTERM handler:
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
if err := sys.GracefulClose(ctx); err != nil {
    log.Printf("graceful close: %v", err)
}
```

### External Closer

Register a non-engine resource (connection pool, file handle) for lifecycle management:

```go
sys.RegisterCloser("redis-pool", redisClient)
defer sys.Close() // closes engines first, then redis-pool
```

## Configuration

`LoadConfig(path)` loads a `DeploymentConfig` from YAML with env var overrides.
Env vars use the `CQRS_` prefix with double-underscore (`__`) as the nested
separator (koanf convention). Env overrides win over YAML.

### DomainConfig Fields

| Field                    | Description                                                                                                                             |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------- |
| `Commands`               | Function that registers typed command handlers on the System.                                                                           |
| `Queries`                | Function that registers typed query handlers on the System.                                                                             |
| `Events`                 | This context's event universe (`[]event.Type`): feeds the coeffect gate, which errors on event subscriptions with no producer in scope. |
| `Projections`            | `[]ProjectionDeclaration` — usually `system.RawQuery(query)` per metaengine query.                                                      |
| `ProjectionDecoder`      | Decodes event payloads for projection fold handlers.                                                                                    |
| `ProjectionTypeDecoder`  | Recommended: typed event decoder with stream ID access.                                                                                 |
| `ProjectionEventDecoder` | Full event context decoder for projection fold handlers.                                                                                |
| `Middleware`             | Command-level domain middleware (validation, authz, etc.).                                                                              |
| `QueryAudit`             | `query.AuditLevel`: records every dispatched query into `QueryStore()` through the native `query.AuditMiddleware` (off by default).     |
| `ProjectionHostOptions`  | Projection host options (batch size, DLQ, restart policy, etc.).                                                                        |
| `CheckpointStore`        | Persistent checkpoint store. If nil, in-memory (lost on restart).                                                                       |
| `ShutdownDependencies`   | Ordering constraints for `Close()` (engine names only; projection host always closes first).                                            |

#### The query audit trail

`New` builds a durable query store on every deployment with a
source-of-truth (`QueryStore()`), and `system.Standard` gives it a dedicated
`queries` instance. Nothing writes to it until the consumer says so:
`DomainConfig.QueryAudit` installs go-cqrs-lite's native
`query.AuditMiddleware` as the outermost query middleware, before `Queries`
adds any, so a query is recorded even when domain middleware rejects it.
`query.AuditMetadata` records the type, request ID, time, and the metadata a
transport stamped (user, actor, device key, correlation);
`query.AuditFull` also records what was asked. Off by default: recording adds
a durable write to every read, and a deployment without a query store records
nothing at any level.

```go
sys, err := system.New(ctx, system.DomainConfig{
    // One line turns the query log into a written one.
    QueryAudit: query.AuditMetadata,
    Queries: func(sys *system.System) {
        _ = sys.QueryDispatcher().Register("catalog.search", searchHandler)
    },
}, deploy)
```

Read it with `query.ForUser(ctx, journal, userID)` or `query.ForActor`,
where `journal` is the store's `query.QueryJournal`. Audit records are
neither events nor domain data, so they expire on their own schedule:
`sys.TrimQueryLogBefore(ctx, cutoff)` cuts the query audit log by age and
`sys.TrimCommandLogBefore` the command audit log behind `CommandStore()`.
Both need an engine with a sweeper (the SQLite and Turso engines); anywhere
else the error matches `system.ErrTrimUnavailable`. The SQLite typed WAL
stamps each audit row with the record's `received_at` since 2026-11-26 (rows
written before stay unswept):

```go
// sweepAuditLogs cuts both audit logs to the rows newer than cutoff.
func sweepAuditLogs(ctx context.Context, sys *system.System, cutoff time.Time) error {
	if _, err := sys.TrimQueryLogBefore(ctx, cutoff); err != nil {
		return err
	}

	_, err := sys.TrimCommandLogBefore(ctx, cutoff)
	return err
}
```

#### Declaring projections

A projection is a metaengine query declaration wrapped in `system.RawQuery`
(the only `ProjectionDeclaration` most apps need), plus a typed decoder for
its fold payloads:

```go
import (
    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
)

// query is any metaengine.Query[Q, R] declaration (folds define the ADT):
//   query := metaengine.Query[MyInput, MyResult]("my_collection", folds...)
var query any

domain := system.DomainConfig{
    Projections: []system.ProjectionDeclaration{system.RawQuery(query)},
    ProjectionTypeDecoder: projectionadapter.NewTypeDecoder(
        projectionadapter.Register(event.Type("user.followed"), Followed{}),
    ),
}
```

NOTE: since system v4.13.0 the coeffect gate reads a `RawQuery` projection's
folds (`metaengine.Fold.EventType`), so a RawQuery-only domain composes
cleanly with a declared `Events` universe; only non-`QueryDecl` passthroughs
stay opaque. Full recipe: the skill's `references/recipes.md` §2.44.

WARNING: "raw" in `RawQuery` means hand-declared, NOT raw SQL. The wrapped
`metaengine.QueryDecl` still plans and executes through metaengine engines.
Keeping a second, satellite persistence path beside the system (sqlc,
`database/sql`, a SQL driver for read models) violates the library's
all-durable-I/O-through-metaengine rule (ADR-0142) — cqrs-lint's E023
`satellite-owned-sql` advisory exists to flag exactly that mix.

### YAML

```yaml
engines:
  primary:
    driver: sqlite
    dsn: file:events.db
    pragmas: [journal_mode=wal, foreign_keys=on]
buses:
  local:
    driver: gochannel
instances:
  - role: source-of-truth
    engine: primary
    durability: normal
  - role: projections
    engine: primary
acknowledge_warnings:
  - "volatile-source-of-truth:source-of-truth"
```

### Structured Env Vars

```bash
# Nested keys use __ as separator
CQRS_ENGINES__PRIMARY__DRIVER=sqlite
CQRS_ENGINES__PRIMARY__DSN=file:events.db
CQRS_BUSES__LOCAL__DRIVER=gochannel
CQRS_INSTANCES__0__DURABILITY=strict

# Legacy shorthand (creates a "primary" engine if none exists)
CQRS_DEFAULT_DRIVER=sqlite
CQRS_DEFAULT_DSN=file:events.db
```

## Design

- **Separate config types**: `DomainConfig` (consumer) and `DeploymentConfig`
  (operator) are distinct types — the compiler enforces the separation (D11).
- **Driver registry**: Lives in `metaengine` (the `database/sql` model) —
  drivers self-register via `init()`, system looks them up by name via
  `metaengine.LookupDriver`.
- **Metaengine integration**: Projections use `metaengine.Store` instances
  connected via `StreamLogBackend` — the source-of-truth layer feeds the
  projection layer.
- **Scream store**: Pre-flight safety checks warn about dangerous
  configurations (volatile engines in production, missing durability, etc.).

### Durability Tiers

An instance's `durability` (strict / normal / relaxed) resolves per ENGINE —
all instances sharing an engine must name the same tier or construction fails
(`system.ErrDurabilityConflict`). An unset tier means engine defaults. How
each driver maps a named tier:

| Driver   | strict                                                               | normal                                   | relaxed                                  |
| -------- | -------------------------------------------------------------------- | ---------------------------------------- | ---------------------------------------- |
| sqlite   | `synchronous=FULL`                                                   | `synchronous=NORMAL`                     | `synchronous=OFF`                        |
| pebble   | WAL + sync writes                                                    | WAL + async writes                       | DisableWAL + async writes                |
| postgres | `synchronous_commit=on`                                              | `synchronous_commit=off`                 | `synchronous_commit=off` (no lower knob) |
| bbolt    | sync-on-commit                                                       | same as strict (no middle tier — no WAL) | NoSync + NoFreelistSync                  |
| badger   | sync writes                                                          | async writes                             | async writes (badger's floor)            |
| memory   | rejected (cannot fsync)                                              | accepted (advisory)                      | accepted (advisory)                      |
| other    | rejected with `ErrUnsupportedDurability` until the driver maps tiers |                                          |                                          |

Setting a tier on sqlite while also passing a `synchronous` pragma — or on
postgres while the DSN sets `synchronous_commit` — is a configuration error.

## Related Modules

- [**metaengine**](../../metaengine/v4/README.md) — Engine abstraction and cost planner
- [**decider**](../../decider/v4/README.md) — Aggregate pattern
- [**projectionhost**](../../projectionhost/v4/README.md) — Managed projection lifecycle
- [**stack**](../../stack/v4/README.md) — The simpler `Bundle` composition alternative
