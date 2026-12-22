## 2. Composition Recipes (copy-paste, verified APIs)

> **Contents** — jump to the recipe you need:
>
> - [§2.0 Bundle Presets — one-call infrastructure wiring](#20-bundle-presets--one-call-infrastructure-wiring)
> - [§2.0b Framework-style lifecycle — go-appkit `cqrs` EventService](#20b-framework-style-lifecycle--go-appkit-cqrs-eventservice-external-module)
> - [§2.1 Minimal Event Sourcing](#21-minimal-event-sourcing-event--command--decider--id--memory)
> - [§2.2 Production Persistence](#22-production-persistence-storage-or-pebble)
> - §2.3 Read Models → moved to [`readmodels.md`](readmodels.md) (projections, SQL views, CatchUpSubscriber, projection-tier selection)
> - [§2.4 Snapshots for Performance](#24-snapshots-for-performance-snapshot)
> - [§2.5 Schema Evolution](#25-schema-evolution-schema)
> - [§2.6 Tamper-Proof Event Streams](#26-tamper-proof-event-streams-signing)
> - [§2.7 Encrypted Payloads](#27-encrypted-payloads-encryption)
> - [§2.7b Decorating Stores — Encryption/Upcasting at the Store Layer](#27b-decorating-stores--encryptionupcasting-at-the-store-layer-event)
> - [§2.8 Observability & Middleware](#28-observability--middleware-otel--middleware)
> - [§2.9 Auto-Documentation](#29-auto-documentation-catalog)
> - [§2.10 Cost-Based Storage Planning](#210-cost-based-storage-planning-metaengine)
> - [§2.11 Live Latency Measurement — Dynamic RTT + Auto-Replan](#211-live-latency-measurement--dynamic-rtt--auto-replan-metaengine)
> - [§2.12 Capability Diagnostics — declared-vs-implemented audit](#212-capability-diagnostics--declared-vs-implemented-audit-metaengine)
> - [§2.13 SQL-Backed Idempotency](#213-sql-backed-idempotency-idempotencysqlstore)
> - [§2.13b Retry with Backoff](#213b-retry-with-backoff-retry)
> - [§2.14 Scaling Out — NATS Transport & Parquet Journal](#214-scaling-out--nats-transport--parquet-journal-design-docs)
> - [§2.15 CBOR→JSON for Browser SSE Clients](#215-cborjson-for-browser-sse-clients-codec)
> - [§2.16 Metaengine SSE Streaming with Reconnection](#216-metaengine-sse-streaming-with-reconnection-metaengine)
> - [§2.17 Metaengine Cursor Pagination with PrefetchCache](#217-metaengine-cursor-pagination-with-prefetchcache-metaengine)
> - [§2.18 Flight Recorder — Capture Trace on Slow/Error](#218-flight-recorder--capture-trace-on-slowerror-flightrecorder--middleware)
> - [§2.19 Command Lifecycle Tracking](#219-command-lifecycle-tracking-adr-0117)
> - [§2.20 Engine Roles, Shadow Replication & Promote Cutover](#220-engine-roles-shadow-replication--promote-cutover-metaengine)
> - [§2.21 Actor Propagation — "Who Did It" Audit Trail](#221-actor-propagation--who-did-it-audit-trail-id--command--middleware--event)
> - [§2.21a Metadata Serialization in KV Engines (Contributor Note)](#221a-metadata-serialization-in-kv-engines-contributor-note)
> - [§2.21b Metaengine + Stack Bundle Integration](#221b-metaengine--stack-bundle-integration-v4-bundle-path)
> - [§2.22 MySQL/MariaDB JSON Dialect + Numeric-Safe Sorting](#222-mysqlmariadb-json-dialect--numeric-safe-sorting-mysqlengine)
> - [§2.23 Hand-Rolled Catch-Up: Subscribe BEFORE You Drain](#223-hand-rolled-catch-up-subscribe-before-you-drain-projectionhost-toctou)
> - [§2.24 Atomic Read-Modify-Write: Engine RunInTx](#224-atomic-read-modify-write-engine-runintx-metaenginetransactional)
> - [§2.25 Vector Size Introspection: VectorCounter](#225-vector-size-introspection-vectorcounter-metaengine)
> - [§2.26 Multi-Instance Timers: ClaimingTimerStore](#226-multi-instance-timers-claimingtimerstore-schedulingsqlstore)
> - [§2.27 Planned Tables: LayoutPlanApplier](#227-planned-tables-layoutplanapplier-pgenginemysqlenginesqliteengineduckdbengine)
> - [§2.28 Planned Tables: Pushdown, Evolution, Backfill, and the EXPLAIN Proof](#228-planned-tables-pushdown-evolution-backfill-and-the-explain-proof)
> - [§2.29 Materialized Views: Operator-Declared Aggregate Acceleration](#229-materialized-views-operator-declared-aggregate-acceleration-tursoengine-adr-0135)
> - [§2.30 Operator Priority Routing — global / perEngine / perQuery](#230-operator-priority-routing--global--perengine--perquery-system-verified-v460)
> - [§2.31 Evolutions — declare folds for a result type](#231-evolutions--declare-folds-for-a-result-type-system-verified-v460)
> - [§2.32 Pre-v5 Snapshot Bytes Still Decode](#232-pre-v5-snapshot-bytes-still-decode-snapshot-wire-fallback)
> - [§2.33 Encrypted Payloads: Envelope v2 + Key Rotation](#233-encrypted-payloads-envelope-v2--key-rotation-encryption)
> - [§2.34 Revert & Rebuild a Read Model](#234-revert--rebuild-a-read-model-projectionhost-reset-adr-0136)
> - [§2.35 Survive a Dead Engine](#235-survive-a-dead-engine-health-driven-deactivation-adr-0137)
> - [§2.36 Watch Dgraph Contention Retries](#236-watch-dgraph-contention-retries-dgraphengine-observer)
> - [§2.37 Point-in-Time Reads: Versioned Cells & AsOf Routing](#237-point-in-time-reads-versioned-cells--asof-routing-adr-0141)
> - [§2.38 Engine-Backed Timers, Queue Claims & Dedup — the ONE Substrate](#238-engine-backed-timers-queue-claims--dedup--the-one-substrate-adr-0142)
> - [§2.39 The Goal in 5 Minutes — declare types, swap engines by config](#239-the-goal-in-5-minutes--declare-types-swap-engines-by-config-goal-shaped-app)
> - [§2.40 Statistical Rigor: repeats, CoV, benchstat (benchkit)](#240-statistical-rigor-repeats-cov-benchstat-benchkit)
> - [§2.41 Declare Data Products + Contracts End-to-End](#241-declare-data-products--contracts-end-to-end-catalog-data-mesh)
> - [§2.42 Request Correlation — RequestScope Enricher](#242-request-correlation--requestscope-enricher-event--decider)
> - [§2.43 System-Level BDD Scenarios](#243-system-level-bdd-scenarios--givenwhenthen-over-a-real-systemnew-systemscenario-adr-0153)
> - [§2.44 Graph-Native Read Models — Edge folds, traversal, retraction](#244-graph-native-read-models--edge-folds-traversal-retraction-system--metaengine)
> - [§2.45 Chaos Journal & SSE Stream Assertions](#245-chaos-journal--sse-stream-assertions-systemscenario)
> - [§2.46 Schema Evolution — Named Upcast Ops, Declared Once](#246-schema-evolution--named-upcast-ops-declared-once-schema--system)
> - [§2.47 Bind a system Query to an HTTP endpoint](#247-bind-a-system-query-to-an-http-endpoint--etag-server-timing-safe-errors-system--go-etag--httputil)
> - [§2.48 Publish a Self-Contained Architecture Reference](#248-publish-a-self-contained-architecture-reference-catalogarchitecture)
> - [§2.49 Pin Your Engine's Stored Bytes](#249-pin-your-engines-stored-bytes-sqliteengine--pebbleengine--bboltengine--badgerengine)
> - [§2.50 Per-Group Caps — keep the newest N rows PER owner](#250-per-group-caps--keep-the-newest-n-rows-per-owner-withcappergroup-adr-0164)
> - [§2.51 The Deployment Ladder — same preset from Go, CUE, or NixOS](#251-the-deployment-ladder--same-preset-from-go-cue-or-nixos-systemstandard-adr-0165)
> - [§2.52 Search: fields declared once, one call](#252-search-fields-declared-once-one-call-searchv4)
> - [§2.53 The Query Audit Trail — record every read, read it by user](#253-the-query-audit-trail--record-every-read-read-it-by-user-system--query)

### 2.0 Bundle Presets — one-call infrastructure wiring

> **v5 deprecation notice (ADR-0123):** `stack.Bundle`, all `stack/*`
> presets, and `(*Bundle).RunProjections` are **deprecated and removed in
> v5** — `system.System` becomes the single composition root. They remain
> fully functional through v4.x. New code should compose via `system/`.
> Canonical v5-removal list:
> [FAQ — "Will the v5 cut break my imports?"](faq.md#will-the-v5-cut-break-my-imports-what-is-going-away).

> **New in v2.7.** Consumers should NOT decide on infrastructure manually.
> The deployer picks a preset; the app developer never imports a backend.

```go
import cqrspebble "github.com/larsartmann/go-cqrs-lite/stack/pebble/v4"

// One call wires: event store + bus, command store, query store,
// snapshot store, checkpoint store, read-model backend.
b, err := cqrspebble.New("/var/lib/myapp/pebble")
defer b.Close()

// Diagnostics: verify wiring (prints ✓/✗ for each capability)
fmt.Println(b.Debug())

// Typed read model over the Bundle's shared KV backend
store := kv.NewTypedStore[TodoView, TodoID](b.ReadModels)

// Command handlers use b.EventSink (asserts to event.Store)
// Queries use the read model store
// Projections use b.Journal + b.Subscriber + b.CheckpointStore
```

**Pebble deploy-time tuning** — operators size the storage engine without
hand-building `*pebble.Options`:

```go
b, err := cqrspebble.New("/var/lib/myapp/pebble",
    cqrspebble.WithMemTableSize(64<<20),        // write buffer
    cqrspebble.WithBlockCacheSize(256<<20),     // read cache
    cqrspebble.WithWALBytesPerSync(512<<10),    // batch WAL fsyncs
    cqrspebble.WithPebbleCompression(pebble.ZstdCompression),
)
```

Defaults are unchanged when no knobs are passed (bloom filters, 4 concurrent
compactions). `WithPebbleOptions(*pebble.Options)` remains the full escape
hatch; scalar knobs compose on top of it.

#### Production options (SQLite / Turso)

```go
import sqlite "github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"

// SQLite with production optimizations (WAL + synchronous=NORMAL are default)
b, _ := sqlite.New("app.db",
    sqlite.WithPragmas(
        sqlopt.WithOptimizations(),  // cache_size, temp_store, mmap_size PRAGMAs
        sqlopt.WithForeignKeys(),    // referential integrity (opt-in)
    ),
)

// Turso with remote sync + optimizations
b, _ := turso.NewSync(ctx, "local.db", "libsql://my-db.turso.io", "token",
    turso.WithPragmas(sqlopt.WithOptimizations()),
    turso.WithSyncOptions(turso.WithClientName("edge-node-1")),
)

// Disable WAL if running on a network filesystem
b, _ := sqlite.New("app.db", sqlite.WithPragmas(sqlopt.WithoutWAL()))
b, _ := turso.New("app.db", turso.WithPragmas(sqlopt.WithoutWAL()))
```

#### Postgres preset

```go
import postgres "github.com/larsartmann/go-cqrs-lite/stack/postgres/v4"

b, _ := postgres.New("postgres://user:pass@localhost:5432/myapp?sslmode=disable")
// Events use in-process bus (watermill GoChannel).
// For cross-process pub/sub, wire a Watermill-backed bus externally.
```

Available presets:

| Preset   | Module           | Backend          | Read Models         |
| -------- | ---------------- | ---------------- | ------------------- |
| Memory   | `stack/memory`   | In-memory        | Memory KV           |
| SQLite   | `stack/sqlite`   | SQLite (modernc) | SQL KV (persistent) |
| Pebble   | `stack/pebble`   | PebbleDB (LSM)   | Pebble KV           |
| Postgres | `stack/postgres` | PostgreSQL (pgx) | SQL KV (persistent) |
| MySQL    | `stack/mysql`    | MySQL/MariaDB    | SQL KV (persistent) |
| Turso    | `stack/turso`    | Turso Database   | SQL KV (persistent) |

Multi-DB split (SQLite, Turso, Postgres, MySQL) — isolates event writes from
read-model scans by routing each concern to a separate database:

```go
import sqlite "github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"

b, _ := sqlite.New("primary.db",
    sqlite.WithDSN(
        sqlopt.WithEventDB("events.db"),   // events + snapshots + checkpoints
        sqlopt.WithQueryDB("queries.db"),  // command + query audit
        sqlopt.WithViewDB("views.db"),     // read models (cqrs_kv)
    ),
)
```

See [`docs/MIGRATION_TO_STACK.md`](../../../../docs/MIGRATION_TO_STACK.md) for how to
replace hand-wired infrastructure with presets.

Read-model cache decorator:

```go
cached, _ := kv.NewCache(store,
    kv.WithCacheCapacity[TodoView, TodoID](10_000),
    kv.WithCacheTTL[TodoView, TodoID](5*time.Minute))
```

Every `Get` returns an isolated deep copy (each `*T` is private), so
concurrent readers can safely mutate results. For immutable hot paths where
copies are waste, use `kv.TypedStore` directly. SQL view stores with real
columns are not `*kv.TypedStore` — front them with `kv.NewCacheForViewStore`
(shallow-copy isolation by default; `kv.WithCacheCopyFunc` for views carrying
slices/maps callers mutate).

#### Shared database (events + reads in one \*sql.DB)

When your events and read models share a single SQLite/Postgres database, skip the
`stack/*` presets (they create separate connections). Wire manually instead:

```go
import (
    "database/sql"
    "github.com/larsartmann/go-cqrs-lite/storage/v4"
)

// One shared *sql.DB for everything
db, _ := sql.Open("sqlite3", "app.db")

// Event store + journal from the same DB
backend, _ := storage.NewSQLiteBackend(db)
eventStore := backend.EventStore()

// Read model views from the same DB
viewStore, _ := storage.NewSQLiteViewStore[TodoView, TodoID](db, mapper)

// Projections read from the journal, write to viewStore — same DB, same tx if needed
// This architecture is common for single-process apps (DiscordSync, SEC, etc.)
```

**When to use this:** single-process apps, embedded systems, personal projects,
CI test harnesses. **When NOT to use:** multi-process or distributed setups that
need separate connection pools or cross-process pub/sub.

See [`docs/PRESETS.md`](../../../../docs/PRESETS.md) and [`docs/INFRASTRUCTURE_RECOMMENDATIONS.md`](../../../../docs/INFRASTRUCTURE_RECOMMENDATIONS.md) for full documentation.

#### Bundle.Debug() — verify your wiring

After constructing a Bundle (from a preset or manual assembly), call `Debug()`
to see which capabilities are set. This is the fastest way to catch missing
wiring — each field shows ✓ (set) or ✗ (nil):

```go
import sqlite "github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"

b, _ := sqlite.New("app.db")
fmt.Println(b.Debug())
// Output:
// Bundle capabilities:
//   EventSink:           ✓
//   EventSource:         ✓
//   Journal:             ✓
//   SeekableJournal:     ✓
//   Publisher:           ✓
//   Subscriber:          ✓
//   CommandSink:         ✓
//   CommandSource:       ✓
//   QuerySink:           ✓
//   QuerySource:         ✓
//   SnapshotStore:       ✓
//   CheckpointStore:     ✓
//   ReadModels:          ✓
```

A ✗ on `Journal` or `SeekableJournal` means `CatchUpSubscriber` will fail.
A ✗ on `ReadModels` means `stack.ReadModel` and `stack.NewMaterialize` will fail.
Use this in tests to verify your preset configuration before deployment.

### 2.0b Framework-style lifecycle — go-appkit `cqrs` EventService (external module)

When you want projections/DLQ/metrics/health managed as a service lifecycle
(appkit `Service` integration, graceful shutdown, readiness probes), use
[github.com/larsartmann/go-appkit/cqrs](https://pkg.go.dev/github.com/larsartmann/go-appkit/cqrs)
(v0.5.0+). It wraps `system.New` (NOT the deprecated stack presets) behind
`EventService`:

```go
import (
    appkitcqrs "github.com/larsartmann/go-appkit/cqrs"
    _ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4" // driver self-registers
)

es, err := appkitcqrs.NewEventService(appkitcqrs.EventConfig{
    DSN:    "app.db",                   // or Driver: "memory"; or ConfigPath: "cqrs.yaml"
    Logger: logger,                     // projection worker logs in one place
    DLQ:    &appkitcqrs.DLQConfig{},    // default SQLite dead-letter store
})
if err != nil {
    return err
}
defer func() { _ = es.Shutdown(ctx) }() // drains in-flight commands, stops projections, closes engines

// Typed C/Q facade (wraps the system registration helpers and dispatch):
_ = appkitcqrs.RegisterDecider(es, "Task", TaskDecider)
_ = appkitcqrs.RegisterCommand[*command.BasicCommand, TaskState](es, "task.create", handler)
_ = appkitcqrs.RegisterQuery[TaskQuery, TaskView](es, "task.view", viewHandler)
_ = es.Dispatch(ctx, cmd)
view, _ := appkitcqrs.DispatchQueryChecked[TaskQuery, TaskView](ctx, es, 2*time.Second, q) // staleness-gated

// Projections: register raw host projections, then start
_ = es.Host().Register(myProjection)
_ = es.StartProjections(ctx)

// Readiness for /health/ready: NOT ready until StartProjections, then
// live once workers catch up; flips back if a worker dies.
cfg.ReadyCheck = es.ReadyCheck
```

Operator config file (G3): `EventConfig.ConfigPath: "cqrs.yaml"` loads the
DeploymentConfig via `system.LoadConfig` — koanf YAML + `CQRS_` env overrides
(`CQRS_ENGINES__PRIMARY__DRIVER=postgres`). Or pass a pre-loaded
`EventConfig.Deployment`. Storage precedence: Deployment > ConfigPath >
Driver/DSN/Pragmas.

### 2.1 Minimal Event Sourcing (event + command + decider + id + memory)

The foundation. Every app starts here.

```go
package main

import (
    "context"
    "fmt"

    "github.com/larsartmann/go-codec"
    "github.com/larsartmann/go-cqrs-lite/command/v4"
    "github.com/larsartmann/go-cqrs-lite/decider/v4"
    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/id/v4"
    "github.com/larsartmann/go-cqrs-lite/storage/memory/v4"
    cqrswatermill "github.com/larsartmann/go-cqrs-lite/watermill/v4"
)

type UserState struct{ Name string }
type CreateUser struct {
    *command.BasicCommand

    Name string
}
type UserCreated struct{ Name string }

func main() {
    ctx := context.Background()
    store := memory.NewMemoryStore()
    bus := cqrswatermill.NewEventBus()

    d := decider.Decider[UserState]{
        Initial: UserState{},
        Apply: func(s UserState, e event.Event) (UserState, error) {
            p, _ := event.DecodePayload[UserCreated](e, codec.JSONCodec{})
            s.Name = p.Name
            return s, nil
        },
    }
    repo, _ := decider.NewRepository[UserState](store, bus, d)

    cmds := command.NewDispatcher()
    aggID := id.NewStreamID()
    command.RegisterTyped(cmds, "user.create",
        func(ctx context.Context, cmd *CreateUser) error {
            return repo.Execute(ctx, cmd.StreamID(), "User", func(s UserState, v event.Version) ([]event.Event, error) {
                return event.NewEvents(cmd.StreamID(), "User", v,
                    []event.Type{"user.created"}, []any{UserCreated{Name: cmd.Name}})
            })
        })

    basic, _ := command.New("user.create", aggID)
    _ = cmds.Dispatch(ctx, &CreateUser{BasicCommand: basic, Name: "Alice"})

    state, _, _ := repo.Load(ctx, aggID, "User")
    fmt.Printf("User: %s\n", state.Name) // User: Alice
}
```

### 2.1b Command-Aware Decisions — automatic causation stamping (decider)

With plain `ExecuteRef`, the events record WHICH happened but not WHICH command
caused them — the command vanishes from the audit trail.
`decider.ExecuteCommandRef` is the command-aware form: the decide function
receives the command, and every emitted event is stamped with that command's
causation automatically.

```go
package main

import (
    "context"
    "fmt"

    "github.com/larsartmann/go-cqrs-lite/command/v4"
    "github.com/larsartmann/go-cqrs-lite/decider/v4"
    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/id/v4"
    "github.com/larsartmann/go-cqrs-lite/record/v4"
    "github.com/larsartmann/go-cqrs-lite/storage/memory/v4"
)

type UserState struct{ Name string }

func main() {
    ctx := context.Background()
    store := memory.NewMemoryStore()
    d := decider.Decider[UserState]{
        Initial: UserState{},
        Apply: func(s UserState, e event.Event) (UserState, error) {
            if e.Type() == "user.created" {
                s.Name = string(e.Payload())
            }

            return s, nil
        },
    }
    repo, _ := decider.NewRepository[UserState](store, nil, d)

    ref := id.NewStreamRef("User", id.NewStreamID())
    cmd, _ := command.New("user.create", ref.ID)

    err := decider.ExecuteCommandRef(ctx, repo, ref, cmd,
        func(_ UserState, v event.Version, _ *command.BasicCommand) ([]event.Event, error) {
            evt, evtErr := event.NewEvent("user.created", ref.ID, "User", v+1, []byte("Alice"))
            if evtErr != nil {
                return nil, evtErr
            }

            return []event.Event{evt}, nil
        })
    _ = err

    // Every emitted event now carries the command's causation — audit-ready:
    events, _ := store.Load(ctx, ref)
    rec := event.AsRecord(events[0])
    fmt.Println(rec.MetaData.Cause.Kind == record.CauseCommand) // true
    fmt.Println(rec.MetaData.CausationID == cmd.ID().String())  // true
}
```

Notes:

- `decider.CausedCommand` is the only contract: anything with
  `ID() id.CommandID` — `*command.BasicCommand`, `*command.PersistedCommand`,
  or your own struct. Consumer command types need no embedding.
- Commands exposing `Type() record.Type` (both first-party forms do) also
  stamp the command type into `Metadata.Causation.CommandType` and the
  `command.type` custom key.
- Decisions that set their own causation (`event.WithCausation(...)`) keep it;
  the stamp never clobbers.
- Correlation/actor enrichment keeps flowing through `decider.WithEnricher`
  (§2.21); a context causality enricher (§3.8) runs after the stamp and wins —
  prefer one or the other, not both.
- It is a package-level function rather than a `Repository` method because
  generic methods require Go 1.27.

### 2.2 Production Persistence (storage or pebble)

Replace `memory` with a real backend. Two choices:

**SQL (PostgreSQL / SQLite):**

```go
import "github.com/larsartmann/go-cqrs-lite/storage/v4"

// db is a *sql.DB (Postgres or SQLite)
backend, _ := storage.NewSQLiteBackend(db)   // or NewSQLBackend(db) for Postgres (dialect auto-detected from driver)
defer backend.Close()                        // closes all stores (NOT the *sql.DB)

eventStore := backend.EventStore()           // *SQLEventStore
cmdStore, _ := backend.CommandStore()        // *SQLCommandStore (lazy)
qStore, _   := backend.QueryStore()          // *SQLQueryStore (lazy)
snapStore,_ := backend.SnapshotStore()       // *SQLSnapshotStore (lazy)
cpStore, _  := backend.CheckpointStore()     // *SQLCheckpointStore (lazy)
```

**Embedded PebbleDB (single binary, one DB for the full stack):**

```go
import "github.com/larsartmann/go-cqrs-lite/storage/pebble/v4"

backend, _ := pebble.Open(dir, nil, logger) // opts nil = defaults (storage/pebble ships its own option type)
defer backend.Close() // closes DB AND all stores

eventStore  := backend.EventStore()
snapStore   := backend.SnapshotStore()
cpStore     := backend.CheckpointStore()
```

> **Rule:** `backend.Close()` closes the stores it owns, NOT an externally-passed `*sql.DB`. For Pebble `Open()`, it closes the DB too.

### 2.4 Snapshots for Performance (snapshot)

Avoid replaying long event streams. Snapshots cache stream state at a version.

```go
import "github.com/larsartmann/go-cqrs-lite/snapshot/v4"

strategy, _ := snapshot.EveryNEvents(100)                                 // returns (SnapshotStrategy, error)
repo, _ := decider.NewRepository[UserState](store, bus, d,
    decider.WithSnapshotStore[UserState](snapStore),                    // SQL/Pebble/memory
    decider.WithSnapshotStrategy[UserState](strategy),                  // snapshot every 100 events
)
// repo.Load now reads the latest snapshot + replays only post-snapshot events
```

### 2.5 Schema Evolution (schema)

Migrate old event payloads on read without rewriting history.

```go
import "github.com/larsartmann/go-cqrs-lite/schema/v4"

// Upcast UserCreated v1 → v2 (adds a default field)
upcaster := schema.NewUpcaster("UserCreated", 1, func(evt event.Event) (*event.ImmutableEvent, error) {
    old, _ := event.DecodePayload[UserCreatedV1](evt, codec.JSONCodec{})
    newPayload, _ := codec.JSONCodec{}.Encode(UserCreatedV2{Name: old.Name, Email: ""})
    return event.NewEvent(evt.Type(), evt.StreamID(), evt.StreamType(), evt.Version(),
        newPayload, event.WithSchemaVersion(2))
})

versioned := event.DecorateStore(eventStore, nil, schema.UpcastSourceTransform(upcaster))
// versioned.Load transparently applies upcasters (all capabilities forwarded)
```

### 2.5b Legacy Display-Form IDs Inside Old Payloads (schema)

Pre-2026-10 payloads may carry the branded-ID PREFIXED display form
(`"TaskMarker:<raw>"`) inside payload FIELDS — today's contract is the BARE
value (`.Get()` / `ParseStreamID`). Strip them on read with a declared
`schema.Transform` op; the journal itself is never rewritten (ADR-0143).

```go
import "github.com/larsartmann/go-cqrs-lite/schema/v4"

chain, err := schema.Compile(
    schema.Transform("task.blocked", 1, func(fields map[string]any) (map[string]any, error) {
        if raw, ok := fields["DependencyID"].(string); ok {
            parsed, err := id.ParseStreamID(raw)
            if err != nil {
                return nil, fmt.Errorf("DependencyID %q: %w", raw, err)
            }
            fields["DependencyID"] = parsed.Get() // display form in → bare out
        }
        return fields, nil
    }),
)
if err != nil {
    return err
}

// The compiled chain IS a SourceTransform for every store read path...
store = event.DecorateStore(store, nil, chain.SourceTransform())

// ...and Chain.Upcasters hands the same op to classic-upcaster consumers.
upcasters, _ := chain.Upcasters()
```

The error-return on a non-parseable ID is deliberate: a payload ID that
parses as NEITHER form is data corruption, and a silent passthrough would
re-ship it as if it were bare.

### 2.6 Tamper-Proof Event Streams (signing)

Cryptographic signatures detect tampering in transit and at rest.

```go
import "github.com/larsartmann/go-cqrs-lite/signing/v4"

signer, _ := signing.NewHMAC(secret)
bus.UsePublish(signing.SignMiddleware(signer))   // sign on publish
bus.Use(signing.VerifyMiddleware(signer))        // verify on receive
// Ed25519: signing.NewEd25519(privateKey, publicKey)
// Multisig: signing/v4/multisig
```

### 2.7 Encrypted Payloads (encryption)

Confidential event payloads encrypted at rest.

```go
import "github.com/larsartmann/go-cqrs-lite/encryption/v4"

// Key lifecycle helpers (no more hand-rolled crypto/rand + base64)
key, _ := encryption.GenerateKey()                  // 32 bytes from crypto/rand
b64, _ := encryption.GenerateKeyBase64()            // ready for env/config
key2, _ := encryption.LoadKeyFromEnv("APP_KEY")     // wraps ErrKeyNotSet if unset
key3, _ := encryption.LoadKeyFromFile("key.b64")    // tolerates trailing newline
bad, _ := encryption.DecodeKeyBase64("short")       // wraps ErrInvalidKey: got N bytes

enc, _ := encryption.NewXChaCha20Poly1305(key)   // or NewAES256GCM(key)
bus.UsePublish(encryption.EncryptMiddleware(enc, encryption.WithMiddlewareKeyID("key-v1")))
bus.Use(encryption.DecryptMiddleware(enc))

// Composable codec wrapper (JSON envelope, encrypted payload)
encryptedCodec := encryption.NewCodec(codec.JSONCodec{}, enc)

// Key rotation via resolver (map of KeyID → Decrypter)
resolver := encryption.NewStaticKeyResolver(map[encryption.KeyID]encryption.Decrypter{
    "key-v1": oldDecrypter,
    "key-v2": newDecrypter,
})
```

Envelope v2 (the wire format, JSON-column-safe) and the snapshot rotation
write-back codec have their own recipe: §2.33.

### 2.7b Decorating Stores — Encryption/Upcasting at the Store Layer (event)

Middleware encrypts in transit; transforms encrypt or upcast at the store.
`event.DecorateStore` wraps any store once and forwards every capability
(Store, Journal, SeekableJournal, BackwardsSource, MultiSink, Closer).

```go
import (
    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/encryption/v4"
    "github.com/larsartmann/go-cqrs-lite/schema/v4"
)

// Encrypt at rest: sink encrypts writes, source decrypts reads
encryptedStore := event.DecorateStore(eventStore,
    encryption.EncryptSinkTransform(encrypter),
    encryption.DecryptSourceTransform(decrypter))

// Upcast old payloads on read (nil sink = pass-through)
versioned := event.DecorateStore(eventStore, nil,
    schema.UpcastSourceTransform(upcaster1, upcaster2))

// Stack both: encrypt outer, upcast inner reads
stacked := event.DecorateStore(
    event.DecorateStore(eventStore, nil, schema.UpcastSourceTransform(upcaster)),
    encryption.EncryptSinkTransform(encrypter),
    encryption.DecryptSourceTransform(decrypter))
```

Deprecated wrappers (`encryption.NewEncryptedStore`, `schema.NewVersionedStore`)
forward to DecorateStore internally; prefer the composable forms above.

### 2.8 Observability & Middleware (otel + middleware)

```go
import (
    "github.com/larsartmann/go-cqrs-lite/middleware/v4"
    "github.com/larsartmann/go-cqrs-lite/otel/v4"
)

tracer := otel.NewTracer("my-app")
bus.Use(middleware.EventTracing(tracer))
bus.UsePublish(middleware.EventPublishTracing(tracer))

meter := otel.NewMeter("my-app")
recorder, _ := middleware.NewOTelMetricsRecorder(meter)
cmdDispatcher.Use(middleware.CommandTypedMetrics(recorder))

// Other middleware: Logging, Retry, Recovery, Validation, CircuitBreaker
cmdDispatcher.Use(middleware.CommandRecovery())
cmdDispatcher.Use(middleware.CommandRetry(middleware.RetryConfig{MaxAttempts: 3, InitialDelay: time.Second}))
```

> **Rule:** Import OTel via `otel/` re-exports, NOT `go.opentelemetry.io` directly.

#### Tracing + Prometheus metrics (otel.Setup + prometheus.Setup)

`otel.Setup` configures tracing. `prometheus.Setup` configures a Prometheus
meter provider with a `/metrics` endpoint. Pass `cqrsotel.NewCQRSViews()` so
histogram boundaries match CQRS latency ranges:

```go
import (
    cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
    cqrsprometheus "github.com/larsartmann/go-cqrs-lite/prometheus/v4"
    "github.com/larsartmann/go-cqrs-lite/otel/v4"
)

// 1. Tracing provider (spans)
tracingProvider, _ := cqrsotel.Setup(
    cqrsotel.WithService("my-app", "1.0.0", "instance-1"),
)
defer tracingProvider.Shutdown(ctx)

// 2. Prometheus meter provider with CQRS histogram boundaries
metricsProvider, _ := cqrsprometheus.Setup(
    cqrsprometheus.WithViews(cqrsotel.NewCQRSViews()...),
)
defer metricsProvider.Shutdown(ctx)

// 3. Wire Prometheus as the global meter provider
otel.SetMeterProvider(metricsProvider.AsMeterProvider())

// 4. Create the OTel middleware bundle (uses global tracer + meter providers)
bundle, _ := middleware.NewOTelBundle(
    cqrsotel.NewTracer("my-app"), cqrsotel.NewMeter("my-app"),
)
cmdDispatcher.Use(bundle.Command()...)
bus.Use(bundle.Event()...)
bus.UsePublish(bundle.Publish()...)
qDispatcher.Use(bundle.Query()...)
```

`WithViews` is optional — without it, Prometheus uses SDK-default histogram
boundaries. With it, latency histograms use CQRS-optimized buckets
(`[0.05, 0.1, ..., 10000]` ms).

#### One-call OTLP export (otel/otlp.SetupOTLP)

When the backend is an OTLP collector (or anything OTLP-adjacent: SigNoz,
Jaeger, Grafana Alloy), `otel/otlp` wires both signals in one call — OTLP/HTTP,
so no gRPC dependency enters the graph:

```go
import cqrsotlp "github.com/larsartmann/go-cqrs-lite/otel/otlp/v4"

provider, _ := cqrsotlp.SetupOTLP(ctx, cqrsotlp.OTLPConfig{
    Endpoint:    "localhost:4318", // host:port, no scheme
    Insecure:    true,             // plain HTTP for local/sidecar collectors
    Headers:     map[string]string{"x-scope-token": "..."},
    ServiceName: "my-app",
})
defer func() { _ = provider.Shutdown(ctx) }()
```

Everything `cqrsotel.Setup` provides applies (CQRS views, propagation,
flush-on-shutdown); trailing options override the OTLP wiring. gRPC users
inject their own exporter via `cqrsotel.WithSpanExporter` instead.

**Exemplars need no wiring:** the SDK's default trace-based exemplar filter
is active, so histogram observations recorded under a sampled span carry
trace/span IDs into the metric stream automatically. Override via the
standard `OTEL_METRICS_EXEMPLAR_FILTER` env var.

#### Command Idempotency (dedup on retry)

```go
import (
    "github.com/larsartmann/go-idempotency"
    "github.com/larsartmann/go-cqrs-lite/middleware/v4"
)

store := idempotency.NewMemoryStore(5 * time.Minute)
defer store.Close()

// Rejects duplicate commands within the TTL. Default key: cmd.ID().String().
// Pass a custom key extractor for client-supplied idempotency keys.
// Also available: middleware.EventIdempotency, middleware.QueryIdempotency.
cmdDispatcher.Use(middleware.CommandIdempotency(store, 10*time.Minute, nil))
```

#### Query Middleware (symmetric with command middleware)

Query middleware provides the same recovery, logging, metrics, and retry capabilities
as command middleware. Apply it to your query dispatcher for production-grade resilience:

```go
// Query middleware chain (same pattern as command middleware)
qDisp.Use(middleware.QueryRecovery())           // panic → error, don't crash the process
qDisp.Use(middleware.QueryLogging(slog.Default())) // structured query logging
qDisp.Use(middleware.QueryRetry(middleware.RetryConfig{MaxAttempts: 3, InitialDelay: time.Second})) // retry transient failures

// OTel metrics for queries
meter := otel.NewMeter("my-app")
recorder, _ := middleware.NewOTelMetricsRecorder(meter)
qDisp.Use(middleware.QueryTypedMetrics(recorder))

// OTel tracing for queries
tracer := otel.NewTracer("my-app")
qDisp.Use(middleware.QueryTracing(tracer))
```

The full middleware matrix (all symmetric across command/event/query):

|         | Recovery | Logging | Retry | CircuitBreaker | Metrics | Tracing |
| ------- | -------- | ------- | ----- | -------------- | ------- | ------- |
| Command | ✅       | ✅      | ✅    | ✅             | ✅      | ✅      |
| Event   | ✅       | ✅      | ✅    | ✅             | ✅      | ✅      |
| Query   | ✅       | ✅      | ✅    | ✅             | ✅      | ✅      |

### 2.9 Auto-Documentation (catalog)

Generate AsyncAPI 3.0, EventCatalog, OpenAPI, and D2 diagrams from your Go types.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/catalog/v4"
    "github.com/larsartmann/go-cqrs-lite/catalog/v4/asyncapi"
    "github.com/larsartmann/go-cqrs-lite/catalog/v4/d2"
    "github.com/larsartmann/go-cqrs-lite/catalog/v4/eventcatalog"
    "github.com/larsartmann/go-cqrs-lite/catalog/v4/openapi"
)

reg := catalog.NewRegistry("My API", "1.0.0")
reg.AddService(catalog.Service{ID: "user-svc", Name: "User Service"})
reg.AddCommand("user-svc", catalog.Message{
    ID: "user.create", Name: "CreateUser", Version: "1.0.0",
    Schema: catalog.SchemaFromType[CreateUser](), Direction: catalog.Receives,
})
reg.AddEvent("user-svc", catalog.Message{
    ID: "user.created", Name: "UserCreated", Version: "1.0.0",
    Schema: catalog.SchemaFromType[UserCreated](), Direction: catalog.Sends,
})

cat := reg.Build()

asyncYAML, _ := asyncapi.NewExporter("My API", "1.0.0").Export(cat).MarshalYAML()
openAPIYAML, _ := openapi.NewExporter("My API", "1.0.0").Export(cat).MarshalYAML()
_ = eventcatalog.NewExporter("./eventcatalog").Export(cat) // MDX files, deduped top-level commands|events|queries/
d2Text := d2.NewExporter("My API", "1.0.0").Export(cat)
```

Two contract details worth knowing:

- **Queries export as request/reply.** The query operation carries a `reply`
  addressed to `$message.header#/replyTo` on a dedicated `<query>.replies`
  channel; the response message's schema is opaque (the catalog does not model
  query response types). Commands/events never carry a reply.
- **Point `WithServer` at your REAL watermill backend.** A document built
  without `WithServer` omits the servers object entirely (no broker is
  fabricated); the document is only honest when the declared server mirrors
  what the service actually runs — pass the watermill backend's coordinates
  explicitly (`asyncapi.WithServer("production", "nats.example:4222",
  "nats")` for NATS JetStream, `"redis"` for Redis Streams, `"amqp"` for
  RabbitMQ). Messages linked to catalog-declared channels (via
  `catalog.Channels` or a Channel listing the message) export on the declared
  channel's address instead of a synthetic per-message one.

Serve everything over HTTP with the docserver (templ-components UI, embedded
assets, dark mode):

```go
import "github.com/larsartmann/go-cqrs-lite/catalog/v4/docserver"

ds := docserver.NewDocsServer(func() *catalog.Catalog { return reg.Build() },
    docserver.Config{ServiceName: "My API", Version: "1.0.0"})
mux := http.NewServeMux()
ds.RegisterRoutes(mux) // /docs index, /docs/openapi (Scalar), /docs/asyncapi, /docs/d2, raw specs
```

`/docs/d2` renders the architecture diagram when the `d2` binary is on the
server's PATH (`docserver.D2CLI` is the default `Config.D2SVG` hook; nothing
runs until the page is first requested). Without the binary, or when a render
fails, the page falls back to the D2 source and the alert says why. Set
`DisableD2Render: true` to never execute a renderer, `D2SVG:
docserver.D2CLI(docserver.WithD2Binary(path))` to pin a binary, and a custom
`D2SVG` func to render another way.

The pages follow YOUR design system, not the library's. Set `CSSPath` to a
stylesheet compiled from your tokens and it loads AFTER `docs-ui.css` on every
page, so it overrides the emitted custom properties; `Shell
func(content templ.Component) templ.Component` replaces the whole chrome;
`NavLinks`, `BrandHref` and `HomeHref` replace the default navigation. Every
field is zero by default and a zero value renders the unchanged page.

The EventCatalog page groups messages by `catalog.Domain` (a message sits under
every domain that owns one of its producers or consumers) and keeps a flat
all-messages table. With no domains declared it groups by the label named in
`GroupByLabel` (default `aggregate`).

An exported tree can also be EMBEDDED and served straight from your binary —
no Node, npm, or EventCatalog preview server at deploy time. Build once
(`npm install && npx eventcatalog build`), then `//go:embed` the `dist/`
directory and mount it:

```go
import (
    "io/fs"
    "net/http"

    "github.com/larsartmann/go-cqrs-lite/catalog/v4/eventcatalog"
)

// dist is the built EventCatalog tree; declare it beside the directive:
//   //go:embed eventcatalog/dist
//   var dist embed.FS
func mountEventCatalog(dist fs.FS, mux *http.ServeMux) error {
    srv, err := eventcatalog.NewStaticServer(dist)
    if err != nil {
        return err
    }
    mux.Handle("/", srv.Handler())

    return nil
}
```

`StaticServer` routes Astro's output (directory indexes `/docs/foo/`, the
`/docs/foo` → `/docs/foo/` trailing-slash redirect, extensionless `.html`, a
custom `404.html`) and marks content-hashed `_astro/` bundles immutable;
directory listings are never generated. Options: `WithNotFoundFile` (default
`404.html`) and `WithImmutableAssetPrefixes` (default `_astro/`). Mount at a
root path — Astro emits root-absolute asset URLs.

### 2.10 Cost-Based Storage Planning (metaengine)

The metaengine picks the cheapest backend per query — memory for small collections, SQLite for large ones.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

// Define a query with filter pushdown
q := metaengine.Query[FindTaskInput, FindTaskResult]("find-task",
    metaengine.FilterOn(func(r FindTaskResult) TaskID { return r.ID }),
    metaengine.Volume(500_000),
)

// Register folds (how events update the materialized state)
store, _ := metaengine.Plan(
    []metaengine.Engine{
        metaengine.NewMemoryEngine(),
        // sqliteEngine, // sqliteengine.NewSQLiteEngine(db)
    },
    q,
    metaengine.OnRecord(TaskCreated{}, func(_ record.Record, e TaskCreated) (TaskID, FindTaskResult) {
        return e.ID, FindTaskResult{ID: e.ID, Title: e.Title}
    }),
    metaengine.OnRecord(TaskDeleted{}, metaengine.Remove[FindTaskResult]()),
)

// Execute: the engine routes to the cheapest backend
result, _ := store.Execute(FindTaskInput{ID: "task-1"})
```

Cost-model hints: `metaengine.Volume(n)` sets the expected item count for
latency estimates — without it the planner assumes 1000 and emits an INFO
diagnostic ("volume not set") so the default is visible. Filtered scan queries
report estimated selectivity (`QueryConfig.FilterCount()` counts declared
filters; 0.1^n, clamped at 0.001) as an INFO diagnostic — selectivity is NOT
applied to routing cost, and engines with index pushdown
(`FilterOnField`) avoid the scan entirely.

### 2.11 Live Latency Measurement — Dynamic RTT + Auto-Replan (metaengine)

`NetworkRTT` is a runtime observation, not a compile-time constant. `ProbeEngine`
measures the real round-trip to remote engines and feeds it into `Profile()`.
The planner sees fresh numbers on every re-plan.

```go
import (
    "context"
    "time"

    metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
    "github.com/larsartmann/go-cqrs-lite/metaengine/pgengine/v4"
)

pg, _ := pgengine.New("postgres://localhost/mydb")
mem := metaengine.NewMemoryEngine()

store, _ := metaengine.Plan([]metaengine.Engine{pg, mem}, query)

// Start background RTT probing for PG (SELECT 1 every 1s).
// Safe to call on local engines too — no-op for engines without Prober.
probe := metaengine.ProbeEngine(pg,
    metaengine.WithProbeInterval(time.Second),
    metaengine.WithProbeTimeout(5*time.Second),
)
defer probe.Stop()

// Option A: manual re-plan after detecting a shift
_ = store.Replan(context.Background())

// Option B: auto-replan when routing drifts beyond 20% hysteresis deadband
autoStop := store.StartAutoReplan(context.Background(), 30*time.Second)
defer autoStop()

// Inspect live measurements
for _, st := range store.GetEngineStats(context.Background()) {
    fmt.Printf("%s: %s\n", st.Name, metaengine.FormatLiveLatency(st))
    // postgres: rtt=live 1.2ms (p95 2.8ms, n=512)
    // memory: rtt=0s (local)
}
```

Key types: `LatencyTracker`, `Prober`, `TransactMeasurer`, `StatSink`,
`ProbeHandle`, `EngineStats`, `DefaultRoutingHysteresis`, `DefaultRoutingMinDelta`,
`WithRoutingHysteresis`, `WithRoutingMinDelta`.

### 2.12 Capability Diagnostics — declared-vs-implemented audit (metaengine)

`CapabilityAudit` verifies an engine's `Profile()` declarations against its
actual method surface, catching lying engines (declared native but no backend;
backend implemented but undeclared → the planner cannot route to it):

```go
// Audit one engine (rules: over-declaration, under-declaration, degraded
// consistency). Gaps documents KNOWN exceptions with a reason — they render
// as "KNOWN GAP" instead of violations.
res := metaengine.CapabilityAudit("postgres", pg, metaengine.CapabilityGaps{
    metaengine.ADTStreamLog: "routed structurally, declaration not required",
})
for _, row := range res.Table {
    fmt.Println(row) // ADT | declared | implemented | verdict
}
if len(res.Violations) > 0 {
    return errors.New("engine declarations are lying") // surfaced, not silent
}

// Runtime view: Doctor() renders the same audit per engine in its
// "--- Capability ---" section for every registered engine.
fmt.Println(store.Doctor(ctx))
```

As a test gate, `metaengine/adttest.RunCapabilityConformance` runs the audit
for every engine in the conformance matrix — engines that drift from their
declarations fail CI, not production routing.

Key types: `CapabilityAudit`, `CapabilityAuditResult`, `CapabilityGaps`.

**Planner-side routing rule.** `Plan`/`Replan` partition candidates by the
same structural truth: an engine that declares an ADT natively but does not
implement its backend interface (e.g. `MapBackend` for `ADTMap`) is excluded
whenever an honest candidate exists; with no honest candidate the query is
still routed to it (a fallback may serve it) and a WARN makes the
execution-time hard-error risk visible at plan time. Every exclusion also
carries a DEGRADED diagnostic naming the missing interface.

Known-but-accepted over-declarations are documented once per plan — the gap
suppresses the diagnostic but NEVER re-enables routing:

```go
store, err := metaengine.Plan(engines,
    metaengine.WithEngineCapabilityGaps(map[string]metaengine.CapabilityGaps{
        "postgres": {metaengine.ADTSearch: "tracked: search backend lands in v5"},
    }),
    myQuery,
)
```

Gaps persist across `Replan` (the Store re-threads them into every
re-plan).

### 2.13 SQL-Backed Idempotency (idempotency/sqlstore)

> **DEPRECATED (ADR-0158):** `idempotency/sqlstore` retires at v5.0.0 —
> use the `metaengine.DedupStore` engine capability (every first-party engine
> implements it). The recipe below stays valid until the deletion.
> `idempotency/kvstore` is already DELETED (2026-10-17, zero consumers).

Durable dedup for at-least-once delivery, surviving process restarts.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/idempotency/sqlstore/v4"
)

// SQLite-backed (caller owns the *sql.DB)
store, _ := sqlstore.NewSQLiteStore(ctx, db)

// Postgres-backed
// store, _ := sqlstore.NewPostgresStore(ctx, pgDB)

// Use with idempotency middleware
cmds.Use(middleware.CommandIdempotency(store, 10*time.Minute, nil))
```

### 2.13b Retry with Backoff (retry)

Zero-dependency retry with exponential backoff.

```go
import (
    "github.com/larsartmann/go-retry"
)

config := retry.Config{
    MaxAttempts:  5,
    InitialDelay: 100 * time.Millisecond,
    MaxDelay:     10 * time.Second,
    Multiplier:   2.0,
}

err := retry.Do(ctx, config, func(ctx context.Context, attempt int) error {
    return flakyOperation(ctx)
})
if errors.Is(err, retry.ErrExhausted) {
    // all attempts failed
}
```

### 2.14 Scaling Out — NATS Transport & Parquet Journal (design docs)

The library ships no opinionated broker or columnar store (principle #1: "library,
not framework"), but design studies exist for two common scale-out backends. Read
these before wiring NATS JetStream or a Parquet-backed event journal — they cover
the integration shape, ordering guarantees, and materialization strategies.

- **NATS JetStream transport** — [`docs/design/transport-nats.md`](../../../../docs/design/transport-nats.md)
  (design) and [`docs/planning/nats-transport-design.md`](../../../../docs/planning/nats-transport-design.md)
  (implementation plan). Use when you need cross-process command/event distribution
  beyond the in-process bus and the Postgres LISTEN/NOTIFY bridge.
- **Parquet event journal + DuckDB materializations** —
  [`docs/planning/parquet-journal-design.md`](../../../../docs/planning/parquet-journal-design.md)
  and [`docs/research/archive/2026-07-11_PARQUET_JOURNAL_DUCKDB_MATERIALIZATIONS.md`](../../../../docs/research/archive/2026-07-11_PARQUET_JOURNAL_DUCKDB_MATERIALIZATIONS.md).
  Use for analytical read models over large immutable event logs (columnar scans
  instead of row-by-row replay).

> These are design-stage documents, not released modules. They describe how a
> consumer would compose the existing store/bus/projection interfaces against
> these backends.

### 2.15 CBOR→JSON for Browser SSE Clients (codec)

> `transport/http` (which shipped `CBORToJSONTransform`) was deleted
> 2026-10-17 (ADR-0127, delete-at-zero). The `codec.TranscodeToJSON`
> primitive is unaffected — pair it with `go-sse` or `metaengine.ServeSSE`.

Store events in compact CBOR but serve JSON over SSE to browsers. The
`codec.TranscodeToJSON` primitive decodes CBOR generically and re-encodes as
JSON; wrap it as a payload transform with graceful fallback (on decode failure
the raw payload is sent, so clients never see a gap).

```go
import (
	"github.com/larsartmann/go-codec"
	"github.com/larsartmann/go-cqrs-lite/event/v4"
)

// Pair with any SSE server (go-sse, metaengine.ServeSSE, plain net/http):
// every payload is transcoded CBOR→JSON; failures fall back to raw bytes.
payload := func(evt event.Event) []byte {
	out, err := codec.TranscodeToJSON(evt.Payload(), codec.EncodingCBOR)
	if err != nil {
		return evt.Payload()
	}
	return out
}
```

Non-CBOR events (JSON/Raw) pass through with zero overhead (1.9 ns, 0 allocs).
Apply the transform uniformly across live, replay, and backfill paths.

When you need schema-aware JSON (reconstructing field names from `toarray`
structs) or custom logging, use `event.DecodePayloadAuto[T]` for typed
decoding. See the [go-codec](https://github.com/larsartmann/go-codec) README → "CBOR → JSON Transcoding".

### 2.16 Metaengine SSE Streaming with Reconnection (metaengine)

Stream metaengine value changes as Server-Sent Events with automatic
Last-Event-ID reconnection. Clients that disconnect receive missed events
from a bounded replay journal on reconnect.

```go
import "github.com/larsartmann/go-cqrs-lite/metaengine/v4"

// 1. Create a watcher with replay journal (buffer 1000 recent changes).
watcher := metaengine.NewWatcher[TaskView](store, "tasks")
replay := watcher.WithReplay(1000)
defer watcher.Close()

// 2. Serve SSE — writes id: <seq> on every event.
http.HandleFunc("/events/tasks", func(w http.ResponseWriter, r *http.Request) {
    _ = metaengine.ServeSSE(w, r, watcher,
        metaengine.WithSSETimeout(30*time.Minute),
        metaengine.WithSSEHeartbeat(30*time.Second),
        metaengine.WithSSEReplayLimit(500), // cap replay backlog
    )
})

// Browser clients connect with EventSource — Last-Event-ID is automatic:
//   const es = new EventSource("/events/tasks");
//   es.onmessage = (e) => console.log(JSON.parse(e.data));
```

Without `WithReplay`, ServeSSE works as a plain live stream (no id field,
no reconnection). The replay journal uses a ring buffer with `dedup.Ring`
for the replay-to-live overlap.

### 2.17 Metaengine Cursor Pagination with PrefetchCache (metaengine)

Paginate metaengine scans with HTTP-safe encoded cursors and a prefetch
cache that eliminates the limit+1 round-trip pattern.

```go
reader := metaengine.NewReader[TaskView](store, "tasks").
    WithPrefetch(metaengine.NewPrefetchCache())

// Page 1: no cursor.
page1, cursor1, _ := reader.ScanPage(ctx,
    metaengine.WithSort("Title", false),
    metaengine.WithLimit(20),
)

// Encode cursor for HTTP transport (base64+JSON, URL-safe).
encoded, _ := cursor1.Encode()
// → pass `encoded` as ?cursor=... query param

// Page 2: parse encoded cursor string (cache hit from prefetch).
page2, cursor2, _ := reader.ScanPage(ctx,
    metaengine.WithSort("Title", false),
    metaengine.WithLimit(20),
    metaengine.WithCursorString(encoded), // HTTP-safe path
)

// Or use the raw value directly:
// page2, _, _ := reader.ScanPage(ctx, ..., metaengine.WithCursor(cursor1.Value))
```

Both `WithCursor(raw)` and `WithCursorString(encoded)` produce identical
PrefetchCache keys because the cache normalizes through `Cursor.Encode()`.
The `PrefetchCache` is thread-safe (RWMutex).

A reader created per request (the HTTP-handler shape) opts in per call instead:
`reader.ScanPage(ctx, metaengine.WithPrefetch(cache), ...)` (metaengine
v4.21.0+) attaches the cache to that scan, and an explicit
`metaengine.WithPrefetch(nil)` turns caching off for one call even when the
reader carries a default. Cache keys are SHAPE-qualified — collection + filters

- sort + cursor — so a page cached for one filter/sort is never served to a
  scan of another shape. `cache.Len()` reports how many pages are cached; the
  cache only evicts on `Clear()`, so one cache per pagination walk is the
  lifecycle.

### 2.18 Flight Recorder — Capture Trace on Slow/Error (flightrecorder + middleware)

Buffer the last few seconds of execution trace in memory. When an operation
crosses a latency threshold or errors, snapshot the trace for offline analysis
with `go tool trace`.

```go
import (
    flightrecorder "github.com/larsartmann/go-flightrecorder"
    "github.com/larsartmann/go-cqrs-lite/middleware/v4"
)

// 1. Create and start the recorder (only 1 active per process).
recorder, _ := flightrecorder.New(
    flightrecorder.WithMinAge(10*time.Second),  // buffer window
    flightrecorder.WithMaxBytes(10<<20),        // 10 MiB
    flightrecorder.WithFile("debug.trace"),     // snapshot destination
)
recorder.Start()
defer recorder.Close() // stops recording + closes file

// 2. Wire triggers into middleware (snapshot when cmd >100ms OR errors).
cmdDisp.Use(middleware.CommandFlightRecorder(recorder,
    flightrecorder.OnErrorOrLatency(100*time.Millisecond)))
bus.Use(middleware.EventFlightRecorder(recorder,
    flightrecorder.OnError()))
qryDisp.Use(middleware.QueryFlightRecorder(recorder,
    flightrecorder.OnLatency(500*time.Millisecond)))

// 3. Also wire into decider and projection host:
// repo, _ := decider.NewRepository(store, bus, d,
//     decider.WithFlightRecorder[MyState](recorder,
//         flightrecorder.OnErrorOrLatency(200*time.Millisecond)))
// host, _ := projectionhost.New(journal, cpStore,
//     projectionhost.WithFlightRecorder(recorder, flightrecorder.OnAlways()))

// 4. Analyze: go tool trace debug.trace
// Once-semantics: first trigger captures, rest are no-ops (call Reset() for multiple)
```

**Trigger options:**

| Trigger                       | Fires when                                |
| ----------------------------- | ----------------------------------------- |
| `OnLatency(threshold)`        | Duration exceeds threshold                |
| `OnError()`                   | Operation returned non-nil error          |
| `OnErrorOrLatency(threshold)` | Either of the above (recommended default) |
| `OnAlways()`                  | Every operation (testing/baseline)        |
| `OnAny(triggers...)`          | Any trigger fires (OR)                    |
| `OnAll(triggers...)`          | All triggers fire (AND)                   |

**Stack bundle integration** (lifecycle management + discovery):

```go
import sqlite "github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"

bundle, _ := sqlite.New(dsn, sqlite.WithStack(stack.WithFlightRecorder(recorder)))
defer bundle.Close() // stops recorder automatically
// Access for trigger wiring: bundle.FlightRecorder()
```

### 2.19 Command Lifecycle Tracking (ADR-0117)

Track the full lifecycle of commands — received, failed, retried,
dead-lettered, completed — as event streams. Dead-letter queues, retry
counts, failure logs, and processing time emerge as projections.

**One-call wiring** (via `system.WithCommandLifecycle`):

```go
import "github.com/larsartmann/go-cqrs-lite/system/v4"

cl := system.WithCommandLifecycle(eventStore)

cfg := system.DomainConfig{
    Middleware: []command.Middleware{
        cl.OuterMiddleware,                    // received, completed, dead-lettered
        middleware.CommandRetry(config),       // handles retries
        cl.AttemptMiddleware,                  // failed, retried (per attempt)
    },
    Projections: cl.Projections,               // DLQ, RetryCount, FailureLog, ProcessingTime, CommandsByActor
}
```

**Manual wiring** (if not using `system.DomainConfig`):

```go
import "github.com/larsartmann/go-cqrs-lite/commandlifecycle/v4"
import "github.com/larsartmann/go-cqrs-lite/middleware/v4"

recorder := commandlifecycle.NewRecorder(eventStore,
    commandlifecycle.WithLogger(logger),
)

outer, attempt := commandlifecycle.New(recorder)

dispatcher.Use(
    outer,                           // emits received, completed, dead-lettered
    middleware.CommandRetry(config), // handles retries
    attempt,                         // emits failed, retried (per attempt)
)
```

For auditable systems where lifecycle tracking must not silently fail,
use `commandlifecycle.WithStrict()`.

**Query the projections** (via metaengine):

```go
import "github.com/larsartmann/go-cqrs-lite/commandlifecycle/projections/v4"

store, _ := metaengine.Plan(engines,
    projections.DeadLetterQueue(),
    projections.RetryCount(),
    projections.FailureLog(),
    projections.ProcessingTime(),
    projections.CommandsByActor(),
)

// DLQ: "Is cmd-01J... dead-lettered?"
result, _ := metaengine.ExecuteTyped[projections.DeadLetterQuery, projections.DeadLetterEntry](
    ctx, store, projections.DeadLetterQuery{CommandID: "01J..."},
)

// Retry count: "How many retries for cmd-X?"
counts, _ := metaengine.ExecuteTyped[projections.RetryCountQuery, map[string]int64](
    ctx, store, projections.RetryCountQuery{},
)

// Processing time: "How long did cmd-01J... take?"
pt, _ := metaengine.ExecuteTyped[projections.ProcessingTimeQuery, projections.ProcessingTimeEntry](
    ctx, store, projections.ProcessingTimeQuery{CommandID: "01J..."},
)
// pt.DurationMs is the delta between received and completed

// Per actor: "What did user:01J... command?"
byActor, _ := metaengine.ExecuteTyped[projections.CommandsByActorQuery, projections.CommandsByActorResult](
    ctx, store, projections.CommandsByActorQuery{Actor: "user:01J..."},
)
// byActor.Commands lists each received command with type, stream, and time
```

| Event type              | Emitted when                                        | Projection                      |
| ----------------------- | --------------------------------------------------- | ------------------------------- |
| `command.received`      | Server accepts command                              | ProcessingTime, CommandsByActor |
| `command.rejected`      | Rejection-family error (never retried, never DLQed) | RejectionLog                    |
| `command.failed`        | Single attempt fails (non-rejection)                | FailureLog                      |
| `command.retried`       | Before each retry                                   | RetryCount                      |
| `command.dead-lettered` | All retries exhausted (non-rejection)               | DLQ                             |
| `command.completed`     | Command processed successfully                      | ProcessingTime                  |

### 2.19b Schema Evolution for Command Lifecycle Streams (schema + commandlifecycle)

Lifecycle payload structs evolve like any other. Old streams keep the old
payload bytes; the new library code wants the new shape. The fix is pure
COMPOSITION — wrap the raw store with
[`event.DecorateStore`](../../../../event/v4/store_middleware.go) +
[`schema.UpcastSourceTransform`](../../../../schema/v4/versioned_source.go):
reads see the new shape, writes pass through untouched. Verified by
`commandlifecycle/upcast_composition_test.go` (2026-09-13, plan D3).

```go
import schema "github.com/larsartmann/go-cqrs-lite/schema/v4"

// 1. The evolved payload: ErrorCode added after old streams were persisted.
type failedPayloadV2 struct {
    CommandType string    `json:"commandType"`
    Error       string    `json:"error"`
    Attempt     int       `json:"attempt"`
    FailedAt    time.Time `json:"failedAt"`
    ErrorCode   string    `json:"errorCode"` // NEW
}

// 2. The upcaster: v1 → v2. Preserve identity, timestamp, and metadata —
//    they carry the typed causation and the audit trail.
upcaster := schema.NewUpcaster(
    commandlifecycle.TypeFailed, 1,
    func(evt event.Event) (event.Event, error) {
        old, err := event.DecodePayloadAuto[commandlifecycle.FailedPayload](evt)
        if err != nil {
            return nil, err
        }

        return event.New(
            evt.Type(), evt.StreamID(), evt.StreamType(), evt.Version(),
            failedPayloadV2{
                CommandType: old.CommandType,
                Error:       old.Error,
                Attempt:     old.Attempt,
                FailedAt:    old.FailedAt,
                ErrorCode:   "legacy_unknown",
            },
            event.WithEventID(evt.ID()),
            event.WithOccurredAt(evt.OccurredAt()),
            event.WithMetadata(evt.Metadata()),
            event.WithSchemaVersion(2),
        )
    },
)

// 3. Compose: EVERY read (Recorder version seeding, projections, debugging)
//    now sees the new shape; the raw bytes on disk stay untouched.
upcasted := event.DecorateStore(raw, nil, schema.UpcastSourceTransform(upcaster))
recorder := commandlifecycle.NewRecorder(upcasted)
```

Semantics (all pinned by the test):

- **Read-path only** — the raw store keeps v1 bytes; `SchemaVersion()` reads 2
  through the decorated store, 1 through the raw one.
- **Write-path passthrough** — events the Recorder appends are stored exactly
  as written (no accidental re-upcast loop).
- **Current-version passthrough** — the upcaster matches
  `(type, sourceVersion)`; events already at v2 are byte-identical, and
  `UpcastSourceTransform()` with zero upcasters is a full passthrough.
- The same composition upcasts ANY event stream — see §2.5 and §2.7b for the
  store-layer variants.

### 2.20 Engine Roles, Shadow Replication & Promote Cutover (metaengine)

ADR-0124 §7 + [`docs/planning/METAENGINE-LAYOUT-ROLES.md`](../../../../docs/planning/METAENGINE-LAYOUT-ROLES.md).
`Active`/`DualUse` engines are routable and synced by the fold pipeline;
`Migration`/`Backup` engines are shadows — mirrored asynchronously, never
routed until promoted.

**Add a shadow (backup or migration target) and promote it**:

```go
// Shadow engine: mirrors ALL collections, never serves queries.
if err := store.AddEngine(ctx, newEngine,
    metaengine.WithEngineRole(metaengine.RoleBackup)); err != nil { ... }

// Watch replication health (bounded buffer; Stale=true means halted —
// never a silent gap; recovery = RemoveEngine + AddEngine + Backfill force).
if st, ok := store.ReplicationStatus("backup-1"); ok && st.Stale {
    // re-add the shadow, then:
    _ = store.Backfill(ctx, metaengine.WithBackfillForce())
}

// Cutover: drains the shadow under the write lock, flips it to Active,
// replans (trigger "engine-promoted"). Refuses stale shadows.
if err := store.PromoteEngine(ctx, "backup-1"); err != nil { ... }
role, known := store.EngineRole("backup-1") // → RoleActive, true

// Demote: the inverse transition (Active → shadow). Atomically un-routes
// the engine's queries, replays their history onto the survivors (needs
// WithDemoteForce for non-idempotent folds — same contract as Backfill),
// and mirrors it (trigger "engine-demoted"). Requires an EventLog.
if err := store.DemoteEngine(ctx, "primary-1"); err != nil { ... }
// or: store.DemoteEngine(ctx, "primary-1",
//     metaengine.WithDemoteRole(metaengine.RoleMigration),
//     metaengine.WithDemoteForce())
role, _ = store.EngineRole("primary-1") // → RoleBackup
```

Invariants (proven by test): shadows are never routed (I1); shadows mirror
ALL collections (I2); a failing/hung shadow cannot stall primaries beyond the
3s per-op timeout (I3); there is no cross-engine atomicity (I4) — promote
drains first, then flips; every event reaches each engine exactly once across
a promote/demote transition (I5 — record + dispatch + replicate under one
read lock, the transition under one write lock; race-tested).

**Record and replay a workload trace** (JSONL, for benchmark calibration):

```go
var buf bytes.Buffer
rec := metaengine.RecordTrace(store, &buf)
defer rec.Close()
// ... run production-shaped traffic ...
if err := rec.Err(); err != nil { /* writer failed mid-trace */ }

ops, _ := metaengine.ReadTrace(bytes.NewReader(buf.Bytes()))
summary := metaengine.TraceStats(ops) // applies/queries + per-name counts

// Replay into a fresh store; payloads are synthesized via factories
// (traces carry shape/mix only — no arbitrary Go values are JSON-safe).
sink := metaengine.StoreTraceSink(
    freshStore,
    func(eventType string, seq int) any { return TaskCreated{ID: ids[seq]} },
    func(name string, seq int) any      { return FindTask{ID: ids[seq]} },
)
_ = metaengine.ReplayTrace(ctx, ops, sink)
```

**Shared child collections** (aggregate-boundary opt-in, ADR-0124): declare a
child Go type as shared and the planner forces `LayoutNormalize` on every
query result carrying it (embedding would duplicate the shared child), with a
WARN when the type spans multiple collections:

```go
opts := append(queries, metaengine.WithSharedCollection("sharedAttachment")) // Go type name

store, _ := metaengine.Plan(engines, opts...)
```

### 2.21 Actor Propagation — "Who Did It" Audit Trail (id + command + middleware + event)

Every event records **who** initiated it: `id.ActorID` (kind: `user`/`bot`/`system`/`service`)
flows from command metadata through the handler context into event metadata. Wire format is
`"kind:raw"` (e.g. `"user:01ARZ3NDEKTSV4RRFFQ69G5FAV"`), stored on `Tracing.ActorID`
(JSON `actorId`, `omitzero` so old data stays byte-compatible).

The full chain — three pieces, verified by `integration/actor_propagation_test.go`:

```go
actor := id.NewUserActor(id.NewUserID()) // or NewBotActor/NewSystemActor("gc")/NewServiceActor("order-api")

// 1. Stamp the actor on the command at creation
basic, _ := command.New("user.create", streamID, command.WithActor(actor))
// (queries: query.New("user.get", query.WithActor(actor)); events: event.WithActor(actor))

// 2. Middleware lifts cmd.ActorID into the handler context
cmds := command.NewDispatcher()
cmds.Use(middleware.CommandActorContext())

// 3. Enricher stamps it onto every event the decider saves
repo, _ := decider.NewRepository[State](store, bus, d,
    decider.WithEnricher[State](event.ActorEnricher))

// After dispatch, the audit trail is on the stored event:
// evt.Metadata().ActorID.PrefixedString() == "user:01ARZ..."
// evt.Metadata().ActorID.Kind() == id.ActorUser
```

Manual context control (non-command entry points — schedulers, projections that dispatch):

```go
ctx = event.WithActorContext(ctx, id.NewSystemActor("reconciler"))
actor, ok := event.ActorFromContext(ctx)
```

**Scheduling** — timer-driven commands should attribute to the originating actor, not to "nobody".
`Timer[P].Actor` is a typed `id.ActorID` (`"kind:raw"` on the wire; the zero value means
"unspecified") and carries the scheduling actor durably through any TimerStore; the DispatchFunc
lifts it onto the command, defaulting to the scheduler when the timer did not record one:

```go
_ = timerStore.Schedule(ctx, scheduling.Timer[CancelOrderPayload]{
    ID:      scheduling.MustParseTimerID("order-cancel-123"),
    FireAt:  due,
    Payload: CancelOrderPayload{StreamID: streamID, OrderID: "123"},
    Actor:   actor, // typed id.ActorID — who asked for the timeout
})

scheduler := scheduling.New[CancelOrderPayload](timerStore,
    func(ctx context.Context, t scheduling.Timer[CancelOrderPayload]) error {
        who := t.Actor
        if who.IsZero() {
            who = id.NewSystemActor("scheduler")
        }
        ctx = event.WithActorContext(ctx, who)
        basic, _ := command.New("order.cancel", t.Payload.StreamID, command.WithActor(who))
        return cmds.Dispatch(ctx, &CancelOrderCmd{BasicCommand: basic, OrderID: t.Payload.OrderID})
    })
```

The SQL timer store persists the actor in a versioned payload envelope; legacy bare-payload rows
decode with an empty actor. Attribution still never happens inside the decider — only in the
DispatchFunc or command middleware.

**Trust levels / validation** — kind-discriminated actors enable authorization decisions
(a `system` actor may cancel orders, a `bot` may not). Reject malformed IDs at the boundary:

```go
if err := actor.Validate(); err != nil { /* raw without kind */ }
parsed, err := id.ParseActorID("service:order-api") // round-trips PrefixedString()
```

**Transport notes** — the watermill command protocol carries the actor as metadata key
`actor_id` (value `"kind:raw"`), both directions; messages without it pass through unchanged.
ActorID implements `MarshalBinary`/`UnmarshalBinary`, so it survives the CBOR typed stores
(kv/snapshot/command/query) — without them it silently decoded to zero. `AsRecord` projections
prefer `Tracing.ActorID` and fall back to legacy `Tracing.UserID` (rendered `"user:<ulid>"`).

**Golden/BDD** — assert the audit trail with `scenario.ThenEvents` (full event assertions
incl. metadata) or `eventtest.AssertGolden`.

### 2.21a Metadata Serialization in KV Engines (Contributor Note)

When adding a new KV-backed engine (pebble, bbolt, or a future 3rd engine), the
`record.CommonMetadata` type contains `id.ActorID` which implements
`json.Marshaler` but NOT `cbor.Marshaler`. fxamacker/cbor uses reflection and
encodes ActorID as `{}`, silently losing the actor kind and ID.

The fix (used by `storage/pebble` and `storage/bbolt`): store metadata as JSON
bytes inside the CBOR envelope using a custom `n` type (see
`storage/pebble/serialization.go` or `storage/bbolt/serialization.go` for the
reference implementation). The `n` type implements both `MarshalJSON`/`UnmarshalJSON`
and `MarshalCBOR`/`UnmarshalCBOR`, ensuring correct roundtrip regardless of the
outer envelope codec.

### 2.21b Metaengine + Stack Bundle Integration (v4 bundle path)

Wire a cost-based query planner into the Bundle lifecycle with one option.

```go
import sqlite "github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"
import stackmeta "github.com/larsartmann/go-cqrs-lite/stack/metaengine/v4"

// 1. Declare your query (Counter ADT for O(1) status counts)
type StatusCounts struct{}

store, _ := metaengine.Plan(
    []metaengine.Engine{metaengine.NewMemoryEngine()},
    metaengine.Query[StatusCounts, map[string]int64](
        "task_counts",
        metaengine.OnRecord(TaskCreated{}, func(_ record.Record, e TaskCreated) metaengine.Delta {
            return metaengine.Delta{e.Status: +1}
        }),
        metaengine.OnRecord(TaskCompleted{}, func(_ record.Record, e TaskCompleted) metaengine.Delta {
            return metaengine.Delta{"active": -1, "completed": +1}
        }),
    ),
)

// 2. Register with the Bundle (lifecycle managed automatically)
bundle, _ := sqlite.New(dsn,
    sqlite.WithStack(stackmeta.WithStore(store)),
)
defer bundle.Close() // closes the metaengine Store too

// 3. Query at runtime (stackmeta.Store recovers the concrete *Store from
//    the MetaEngineStore seam — Bundle.MetaEngine() returns the interface)
counts, _ := metaengine.ExecuteTyped[StatusCounts, map[string]int64](
    ctx, stackmeta.Store(bundle), StatusCounts{},
)

// 4. For projection lifecycle (checkpoint, retry, DLQ), wrap in adapter
adapter := projectionadapter.New("task_counts", store, payloadDecoder)
host.Register(adapter)
```

> **Pitfall (C045 non-idempotent-fold):** the Counter folds above are RELATIVE
> folds (`metaengine.Delta`, `metaengine.Append`, or a mutating `prev.X += n`), so
> they are not replay-idempotent: projections are re-applied on replay, catch-up,
> and rebuild, and a re-delivered event then counts twice. `cqrs-lint` reports such
> folds as `C045`. When counts must be exact, store one absolute row per entity
> (keyed by entity ID) or per event (keyed by event ID) and read the rows back with
> `GroupedCount` / `GroupedSum`. Reference shapes: `example/taskmanager` (collection
> `task_status_by_id`, one absolute row per task) and `example/getting-started`
> (collection `counter_increments`, one absolute row per event).

Key points:

- `stackmeta.WithStore(store)` registers the Store for `Bundle.Close()` — no manual cleanup (the untyped `stack.WithMetaEngine` forwarder is deprecated, v5 removes it)
- `bundle.MetaEngine()` returns the `MetaEngineStore` lifecycle seam (issue #36) — recover the concrete `*metaengine.Store` for queries via `stackmeta.Store(bundle)`
- benchkit auto-discovers via `MetaEngine() != nil` (unless `Config.SkipMetaEngine`)
- The consumer calls `metaengine.Plan()` themselves (typed generics can't flow through `any`)
- `sqlite.WithStack()` is the passthrough for additional `stack.Option`s on any SQL preset

#### Filtered Scan with Metaengine (Map + FilterOnField + SQLite Pushdown)

For read models that need filtered/sorted scans, declare a Map query with
`FilterOnField` and `SortOnField`. The planner pushes these to SQLite's
`json_extract()` WHERE/ORDER BY for O(logN) scans instead of O(N) Go-side
filtering (50x faster at 10K rows).

```go
type listInput struct{ Status string }
type itemView struct {
    ID       string `json:"id"`
    Status   string `json:"status"`
    Priority int    `json:"priority"`
}

query := metaengine.Query[listInput, itemView]("items",
    metaengine.OnRecord(createdEvt{}, func(_ record.Record, e createdEvt) (string, itemView) {
        return e.ID, itemView{ID: e.ID, Status: "open", Priority: e.Priority}
    }),
    metaengine.OnRecord(deletedEvt{}, metaengine.Remove[itemView]()),
    metaengine.FilterOnField[itemView]("status", metaengine.FilterEq),
    metaengine.SortOnField[itemView]("priority", true),
)

store, _ := metaengine.Plan(
    []metaengine.Engine{metaengine.NewMemoryEngine(), sqliteEng},
    query,
)
reader := metaengine.NewReader[itemView](store, "items")

// Filtered scan (SQLite pushdown):
active, _ := reader.Scan(ctx,
    metaengine.WithFilter("status", metaengine.FilterEq, "active"),
    metaengine.WithSort("priority", true),
    metaengine.WithLimit(50))

// Point lookup:
item, found, _ := reader.Get(ctx, "item-123")
```

#### Bridging Stream IDs to Map Keys (TypeDecoder + EventWithID)

Map fold handlers need the entity ID as the key, but the event payload doesn't
contain it — it lives in the event's StreamID. Use `projectionadapter.NewTypeDecoder`
with `Register` to map event types to typed payloads wrapped in `EventWithID`.
`EventWithID.ID` carries the BARE stream value (`StreamID.Get()` — what commands
dispatch on and `ParseStreamID` accepts), never the `StreamID.String()`
display form (`"StreamMarker:..."`):

```go
import "github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"

// Register each event type → payload type. Register wraps the payload in
// EventWithID[P], giving fold handlers access to both ID and typed payload.
decoder := projectionadapter.NewTypeDecoder(
    projectionadapter.Register("created", CreatedPayload{}),
    projectionadapter.Register("updated", UpdatedPayload{}),
)

// NewWithDecoder wires the TypeDecoder into the adapter — no manual
// EventDecoder function needed.
adapter := projectionadapter.NewWithDecoder("items", store, decoder)

// Fold handlers receive EventWithID[P]:
//   metaengine.OnRecordTyped("created",
//       projectionadapter.EventWithID[CreatedPayload]{},
//       func(_ record.Record, e projectionadapter.EventWithID[CreatedPayload]) (string, ItemView) {
//           return e.ID, ItemView{ID: e.ID, Name: e.Payload.Name}
//       })

// One-liner for projection host wiring:
//   projectionadapter.RegisterWithHost(host, "items", store, decoder)
```

#### Encoded Applies: projection.Projection → ApplyEncodedRecord (metaengine)

`Store.ApplyEncoded(ctx, type, payloadBytes)` pushes an UNDECODED payload
(JSON or CBOR — the codec is detected from the bytes) through the full fold
pipeline — metered, hook-observed, EventLog-recorded, shadow-replicated; each
fold decodes into its own sample type with the codec that produced the bytes.
Use `ApplyEncodedRecord` to ALSO carry the full `record.Record` (StreamID,
Version, Actor, Stamps) into `OnRecord` folds — plain `ApplyEncoded` can only
synthesize a Type-only Record, so `OnRecord` folds would see empty
StreamID/Version.

The `projection.Projection` adapter for the encoded path:

```go
import (
    "context"

    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
    "github.com/larsartmann/go-cqrs-lite/projection/v4"
)

proj := projection.NewProjection(
    "tasks",
    func(ctx context.Context, evt event.Event) error {
        rec := event.AsRecord(evt) // full Record: ID, StreamID, Version, Actor, Stamps
        return store.ApplyEncodedRecord(ctx, rec, evt.Payload())
    },
    []event.Type{event.Type("task.created"), event.Type("task.deleted")},
)
```

Caveats:

- `ApplyEncodedRecord` takes the encoded **payload bytes** (`Record.Type`
  must name the event type — empty is rejected). Both JSON and CBOR are
  accepted: an unknown `Record.Encoding` is sniffed, a known stamp is honored.
  Folds whose sample is a concrete type decode with the matching codec, so
  CBOR events from `event.New` (the default) need no manual decode.
- Encodings outside the JSON/CBOR pair still require a manual decode +
  `Store.ApplyRecord(ctx, rec, decoded)`.
- Non-Record-aware folds (`metaengine.On`) work unchanged — they ignore the
  Record context.
- Prefer `metaengine/projectionadapter` when you want the bridging (host
  wiring, TypeDecoder) done for you; the thin adapter above is for the
  encoded path it does not cover.

#### Multi-Engine Distribution (Counter to Memory, Map to SQLite)

The planner inspects query shapes and assigns each to the cheapest supporting
engine. Counters (O(1) reads) go to Memory; filtered Maps go to SQLite
(pushdown scans):

```go
store, _ := metaengine.Plan(
    []metaengine.Engine{metaengine.NewMemoryEngine(), sqliteEng},
    counterQuery, // Counter → Memory
    mapQuery,     // Map + FilterOnField → SQLite
)
```

#### Vector ADT — Semantic Search (k-NN)

Fold events carrying embeddings into a vector index, then query by similarity:

```go
type DocEmbedded struct {
    ID     string
    Values []float32
}
type SemanticSearchInput struct {
    Query []float32
    K     int
}

store, _ := metaengine.Plan(
    []metaengine.Engine{metaengine.NewMemoryEngine()},
    metaengine.Query[SemanticSearchInput, []metaengine.VectorResult]("embeddings",
        metaengine.OnRecord(DocEmbedded{}, func(_ record.Record, e DocEmbedded) metaengine.Embedding {
            return metaengine.Embedding{ID: e.ID, Values: e.Values}
        }),
    ),
)

store.Apply(ctx, "DocEmbedded", DocEmbedded{ID: "d1", Values: []float32{0.1, 0.9, 0.3}})

results, _ := metaengine.VectorExecuteTyped[SemanticSearchInput](ctx, store, SemanticSearchInput{
    Query: []float32{0.1, 0.9, 0.3},
    K:     5,
})
// results[0].ID = "d1", results[0].Distance = 0.0
```

#### Search ADT — Full-Text Search

Fold events carrying text into an inverted index, then query by relevance:

```go
type DocIndexed struct {
    ID      string
    Content string
}
type FullTextSearchInput struct {
    Query string
    Limit int
}

store, _ := metaengine.Plan(
    []metaengine.Engine{metaengine.NewMemoryEngine()},
    metaengine.Query[FullTextSearchInput, []metaengine.SearchResult]("docs",
        metaengine.OnRecord(DocIndexed{}, func(_ record.Record, e DocIndexed) metaengine.IndexedText {
            return metaengine.IndexedText{ID: e.ID, Content: e.Content}
        }),
    ),
)

store.Apply(ctx, "DocIndexed", DocIndexed{ID: "d1", Content: "the quick brown fox"})

results, _ := metaengine.SearchExecuteTyped[FullTextSearchInput](ctx, store, FullTextSearchInput{
    Query: "quick fox",
    Limit: 10,
})
// results[0].ID = "d1", results[0].Score = TF-IDF relevance
```

#### Spatial ADT — Geo Proximity Search

Fold events carrying coordinates into a spatial index, then query by radius:

```go
type PlaceLocated struct {
    ID string
    X  float64 // longitude
    Y  float64 // latitude
}
type NearbySearchInput struct {
    X      float64
    Y      float64
    Radius float64 // meters
    Limit  int
}

store, _ := metaengine.Plan(
    []metaengine.Engine{metaengine.NewMemoryEngine()},
    metaengine.Query[NearbySearchInput, []metaengine.SpatialResult]("places",
        metaengine.OnRecord(PlaceLocated{}, func(_ record.Record, e PlaceLocated) metaengine.Point {
            return metaengine.Point{ID: e.ID, X: e.X, Y: e.Y}
        }),
    ),
)

store.Apply(ctx, "PlaceLocated", PlaceLocated{ID: "brandenburg-gate", X: 13.3777, Y: 52.5163})

results, _ := metaengine.SpatialExecuteTyped[NearbySearchInput](ctx, store, NearbySearchInput{
    X: 13.4050, Y: 52.5200, // Berlin center
    Radius: 5000,             // 5km
    Limit:  20,
})
// Uses haversine great-circle distance (meters)
```

#### Temporal Queries — Point-in-Time Reads

The Memory engine implements `VersionedStorage` for as-of queries:

```go
store, _ := metaengine.Plan(
    []metaengine.Engine{metaengine.NewMemoryEngine()},
    // ... your queries ...
)

// Later, query the value as it existed at a past timestamp:
val, err := store.ExecuteAsOf(ctx, "users", "u1", someTimestamp)
if err == metaengine.ErrNotFound {
    // key did not exist at that time
}
```

#### DuckDB Engine — Columnar Analytics

For analytical workloads (GROUP BY, aggregations on large datasets):

```go
import duckdbengine "github.com/larsartmann/go-cqrs-lite/metaengine/duckdbengine/v4"

eng, _ := duckdbengine.New("analytics.db") // or "" for in-memory
defer eng.Close()

store, _ := metaengine.Plan(
    []metaengine.Engine{eng},
    // Counter queries benefit from DuckDB's vectorized GROUP BY
    metaengine.Query[CountInput, map[string]int64]("category_counts",
        metaengine.OnRecord(ItemCreated{}, func(_ record.Record, e ItemCreated) metaengine.Delta {
            return metaengine.Delta{e.Category: e.Count}
        }),
    ),
)
// Requires CGo (DuckDB C++ runtime, statically linked)
```

> **Pitfall (C045 non-idempotent-fold):** the Counter fold above is a RELATIVE
> fold (`metaengine.Delta`, `metaengine.Append`, or a mutating `prev.X += n`), so
> it is not replay-idempotent: projections are re-applied on replay, catch-up,
> and rebuild, and a re-delivered event then counts twice. `cqrs-lint` reports such
> folds as `C045`. When counts must be exact, store one absolute row per entity
> (keyed by entity ID) or per event (keyed by event ID) and read the rows back with
> `GroupedCount` / `GroupedSum`. Reference shapes: `example/taskmanager` (collection
> `task_status_by_id`, one absolute row per task) and `example/getting-started`
> (collection `counter_increments`, one absolute row per event).

#### Postgres Engine — Production Durability

For production workloads needing ACID durability and concurrent readers:

```go
import pgengine "github.com/larsartmann/go-cqrs-lite/metaengine/pgengine/v4"

eng, _ := pgengine.New("postgres://user:pass@host:5432/db?sslmode=disable")
defer eng.Close()

// JSONB columns for efficient JSON storage, GIN indexes for future query pushdown
store, _ := metaengine.Plan(
    []metaengine.Engine{eng},
    // Map and Counter queries with ON CONFLICT upserts
    metaengine.Query[GetInput, TodoView]("todos",
        metaengine.OnRecord(TodoCreated{}, func(_ record.Record, e TodoCreated) (string, TodoView) {
            return e.ID, TodoView{ID: e.ID, Title: e.Title}
        }),
    ),
)
// Pure Go (pgx/v5 driver, no CGo)
```

#### Operator-Driven Layout Planning (metaengine — ADR-0124)

The developer declares queries; the **operator** tunes how projections are
physically stored via four priority levers. The planner scores each layout
(Embed vs Normalize) against the engine's cost profile and the operator's
priority, picking the lowest weighted cost. See
[`docs/adr/0124-operator-driven-layout-planning.md`](../../../../docs/adr/0124-operator-driven-layout-planning.md)
and
[`docs/planning/METAENGINE-LAYOUT-PLANNING-MODEL.md`](../../../../docs/planning/METAENGINE-LAYOUT-PLANNING-MODEL.md).

**Four priorities** (cost-type multipliers):

| Priority                     | ReadW | WriteW | StorageW | Favors                           |
| ---------------------------- | ----- | ------ | -------- | -------------------------------- |
| `PriorityBalanced` (default) | 1.0   | 1.0    | 1.0      | No preference                    |
| `PriorityReadSpeed`          | 1.5   | 0.5    | 1.0      | Embedded (single-read aggregate) |
| `PriorityWriteSpeed`         | 0.5   | 1.5    | 1.0      | Normalized (O(1) child insert)   |
| `PriorityStorageSpace`       | 0.8   | 0.8    | 2.5      | Normalized (no duplication)      |

**Decision matrix** (which layout wins per engine type × priority):

| Engine type        | Balanced  | ReadSpeed   | WriteSpeed | StorageSpace |
| ------------------ | --------- | ----------- | ---------- | ------------ |
| KV (Memory)        | Embed     | Embed       | Normalize  | Normalize    |
| LSM (Pebble/bbolt) | Embed     | Embed       | Normalize  | Normalize    |
| Row (SQL)          | Normalize | Normalize   | Normalize  | Normalize    |
| Columnar (DuckDB)  | Normalize | Embed (tie) | Normalize  | Normalize    |

**Set priority at Plan time** (static):

```go
store, _ := metaengine.Plan(engines, query,
    metaengine.WithPriorityConfig(&metaengine.PriorityConfig{
        Global: metaengine.PriorityReadSpeed,
        // Optional overrides (most specific wins):
        // PerEngine: map[string]metaengine.Priority{"pebble": metaengine.PriorityWriteSpeed},
        // PerQuery:  map[string]metaengine.Priority{"find_task": metaengine.PriorityStorageSpace},
    }),
)
```

**Change priority at runtime** (triggers immediate re-plan):

```go
_ = store.SetPriority(ctx, &metaengine.PriorityConfig{
    Global: metaengine.PriorityWriteSpeed,
})

// Re-plan under the current config and report layout diffs (nil = keep the
// active priority config; a non-nil config is APPLIED first — equivalent to
// SetPriority + Replan, audited "priority-change"):
diffs, _ := store.ReplanLayout(ctx, nil)
for _, d := range diffs {
    fmt.Printf("%s: %s → %s (rebuild ~%d events)\n",
        d.QueryName, d.From, d.To, d.EstimatedRebuildEvents)
}

// Execute rebuilds that exceed the auto-rebuild threshold:
_ = store.ConfirmRebuild(ctx, diffs)
```

**Inspect the plan audit trail** (who changed what priority when):

```go
for _, e := range store.PlanHistory() {
    pri := "none"
    if e.Priority != nil {
        pri = string(e.Priority.Resolve("", ""))
    }
    fmt.Printf("v%d %s trigger=%s priority=%s\n", e.Version, e.At, e.Trigger, pri)
}
// v3 2026-08-11 trigger=priority-change priority=WriteSpeed
// v2 2026-08-11 trigger=engine-added priority=Balanced
// v1 2026-08-11 trigger=manual priority=Balanced
```

The Doctor report surfaces recent transitions in the `--- Routing ---` section:

```go
fmt.Println(store.Doctor(ctx))
// --- Routing ---
//   plan version: 3
//   replans: 3 (last 12s ago)
//   audit: v3 priority-change(WriteSpeed) ← v2 engine-added(Balanced) ← v1 manual(Balanced)
```

Key types: `Priority`, `PriorityConfig`, `PriorityWeights`, `SelectLayout`,
`ScoreLayouts`, `LayoutOption` (`LayoutEmbed`/`LayoutNormalize`),
`LayoutDiff`, `SetPriority`, `ReplanLayout`, `ConfirmRebuild`,
`PlanHistory`, `PlanAuditEntry`.

### 2.22 MySQL/MariaDB JSON Dialect + Numeric-Safe Sorting (mysqlengine)

MariaDB is wire-compatible with MySQL but rejects `value->'$.x'` and
`CAST(? AS JSON)` with Error 1064, and its `JSON_EXTRACT` returns LONGTEXT —
so a bare `ORDER BY JSON_EXTRACT(...)` text-sorts numbers ("10" < "2").
`mysqlengine` detects the server once at construction (`SELECT VERSION()`)
and renders dialect-correct SQL automatically. When you hand-write SQL
against MariaDB JSON columns, use the same two forms the engine uses:

```sql
-- Universal filter (works on both; MariaDB needs JSON_UNQUOTE for scalars):
SELECT * FROM meta_map
WHERE JSON_UNQUOTE(JSON_EXTRACT(value, '$.status')) = ?;

-- Numeric-safe sort (dual sort key: numeric first, text as tiebreaker):
SELECT * FROM meta_map
ORDER BY CAST(JSON_EXTRACT(value, '$.score') AS DECIMAL(65,10)),
         JSON_UNQUOTE(JSON_EXTRACT(value, '$.score'));
```

Rules of thumb (empirically verified against MySQL 8.4 + MariaDB 11.8):

- Never use `->` / `->>` on MariaDB — Error 1064.
- Never bind `CAST(? AS JSON)` on MariaDB — bind plain scalars and compare
  against `JSON_UNQUOTE(JSON_EXTRACT(...))`.
- Cursor predicates must match the cursor's Go type: numeric cursors ride
  the DECIMAL cast, string cursors the JSON_UNQUOTE text.
- For graph traversal, MariaDB supports `WITH RECURSIVE` (CTE) — mysqlengine
  CTE-probes the server and falls back to iterative BFS when unavailable.

Source: `metaengine/mysqlengine/dialect.go`.

### 2.23 Hand-Rolled Catch-Up: Subscribe BEFORE You Drain (projectionhost TOCTOU)

`projectionhost.Host` workers are batch-drainers: they catch up from the
last checkpoint, then flip to live. A TOCTOU race used to live in that flip:
events published **between** the end of the journal drain and the
`SubscribeAll` registration were permanently lost with non-blocking
(in-process) subscribers. The fix (2026-08-13, `d60d72ed4`) reordered the
sequence — and if you hand-roll your own catch-up loop, you must apply the
same order:

```go
// WRONG (TOCTOU): drain the journal, THEN subscribe —
// anything published in between is lost forever.
drainJournal(checkpoint)
sub := bus.SubscribeAll(ctx, handler) // ← events published above: never seen

// RIGHT: subscribe first, then drain from the checkpoint. Events that
// arrive during the drain hit the live handler (serialized with the drain
// via a mutex); after the drain, the subscription is the only source.
sub := bus.SubscribeAll(ctx, handler)
drainJournal(checkpoint) // duplicates are possible → make handlers idempotent
// only NOW report the worker as live (WorkerLive)
```

Two invariants make this safe:

1. **Subscribe-then-drain ordering** closes the gap; the subscriber buffer
   holds events that arrive mid-drain.
2. **Serialized processing** (a mutex or single goroutine) between the drain
   path and the live callback keeps ordering; `projectionhost` does this
   with `handleMu`.

Prefer `projectionhost.Host` over hand-rolling: it ships this ordering,
crash-restart, checkpoints, and a DLQ. Regression tests live in
`projectionhost/catchup_drain_test.go`.

### 2.24 Atomic Read-Modify-Write: Engine RunInTx (metaengine.Transactional)

Engines that support explicit transactions expose the optional
`metaengine.Transactional` capability (`metaengine/transaction.go`):

```go
tx, ok := eng.(metaengine.Transactional)
if !ok {
    // engine has no transactional capability — fall back to per-op writes
}

err := tx.RunInTx(ctx, func(ctx context.Context) error {
    if err := mb.MapSet(ctx, col, "k", map[string]any{"v": 1}); err != nil {
        return err // any error → every write in fn is rolled back
    }

    // Reads inside fn see the transaction's own uncommitted writes
    // (read-your-writes) — safe read-modify-write cycles.
    _, found, err := mb.MapGet(ctx, col, "k")

    return err
}) // nil error → committed; error → rolled back, engine stays usable
```

Contract details that are easy to get wrong:

1. **Propagate fn's ctx into nested calls.** A nested `RunInTx` inside fn is
   REJECTED (detected via a marker in the ctx that RunInTx passes to fn).
   Calling nested with a FRESH context instead deadlocks on the engine's
   serialization mutex. (Fixed 2026-08-30 — before, the nested-rejection
   check sat behind the mutex and deadlocked the caller.)
2. **Concurrent RunInTx calls serialize** (one active transaction per
   engine); both succeed, ordering is arrival order.
3. **Writes outside fn issued between RunInTx calls** are independent —
   there is no ambient transaction to fall into.

Capability-tested in `metaengine/dgraphengine/transaction_capability_test.go`
and `metaengine/sqliteengine/transaction_test.go` (commit/rollback,
nested-rejection, read-your-writes, retry-after-abort).

### 2.25 Vector Size Introspection: VectorCounter (metaengine)

`metaengine.VectorCounter` (`metaengine/vector_search.go`) extends
`VectorBackend` with `VectorCount(ctx, collection)` and
`VectorCollections(ctx)`. It answers "how big is my vector collection"
WITHOUT transferring payloads; the `memory` and `pg` engines implement it
(pg via SQL COUNT/DISTINCT).

```go
if vc, ok := eng.(metaengine.VectorCounter); ok {
    n, err := vc.VectorCount(ctx, "docs") // 0 for unknown collections
    cols, err := vc.VectorCollections(ctx)
}
```

Doctor prints a `--- Vectors ---` section with real collection sizes when
the engine has the capability; ExplainPlan/Doctor WARN when it does not —
an engine without size introspection serves k-NN by full scan and cannot
bound the scan. If you add an engine with VectorBackend support, implement
VectorCounter too or that WARN is permanent.

### 2.26 Multi-Instance Timers: ClaimingTimerStore (scheduling/sqlstore)

`scheduling/sqlstore.ClaimingTimerStore` wraps a SQL `TimerStore` with
lease-based claiming so MULTIPLE Scheduler instances can share one timer
table without double-firing (plain `Due()` + `MarkFired` assumes a single
active instance).

```go
import "github.com/larsartmann/go-cqrs-lite/scheduling/sqlstore/v4"

db, _ := sql.Open("pgx", dsn) // or a SQLite handle
claiming, err := sqlstore.NewClaimingPostgresStore[MyPayload](ctx, db, sqlstore.DefaultClaimLease)
// SQLite:          sqlstore.NewClaimingSQLiteStore[P](ctx, db, time.Minute)
// MySQL/MariaDB:   sqlstore.NewClaimingMySQLStore[P](ctx, db, time.Minute) — MySQL 8.0+ or MariaDB 10.6+

scheduler := scheduling.New(claiming, dispatch)
scheduler.Start(ctx)
```

Claiming support matrix:

| Backend                    | Claim primitive                                     | Works on                        |
| -------------------------- | --------------------------------------------------- | ------------------------------- |
| `NewClaimingPostgresStore` | CTE `FOR UPDATE SKIP LOCKED` + `UPDATE..RETURNING`  | all supported Postgres versions |
| `NewClaimingSQLiteStore`   | single-writer `UPDATE..RETURNING`                   | all supported SQLite versions   |
| `NewClaimingMySQLStore`    | `SELECT .. FOR UPDATE SKIP LOCKED` + lease `UPDATE` | MySQL 8.0+, MariaDB 10.6+       |

An idempotent migration adds the `lease_until` column on every backend.
Older MySQL/MariaDB servers (pre SKIP LOCKED) fail the claim query loudly at
the first `Due`; unsupported dialects reject at construction with
`ErrClaimingUnsupported` — never silently double-fire.

- Lease sizing: set the lease comfortably ABOVE your worst-case
  dispatch-handler duration (the claim fence compares `lease_until` against
  now). Sizing it below makes another instance re-claim a timer whose
  handler is still running.
- Handlers that can outlive `DefaultClaimLease` need the renewal API
  (RenewLease, planned — see TODO_LIST) or a longer per-store lease.

### 2.27 Planned Tables: LayoutPlanApplier (pgengine/mysqlengine/sqliteengine/duckdbengine)

Capability roster (which engines implement the planned-table surface; the
remaining engines — turso, pebble, bbolt, badger, dgraph — keep everything on
`meta_map`):

| Capability                                                | pgengine | mysqlengine | sqliteengine | duckdbengine |
| --------------------------------------------------------- | -------- | ----------- | ------------ | ------------ |
| `LayoutPlanApplier` (ApplyLayoutPlan)                     | ✓        | ✓           | ✓            | ✓            |
| `LayoutPlanEvolver` (EvolveLayoutPlan)                    | ✓        | ✓           | ✓            | ✓            |
| `PlannedTablesReporter` (Doctor "Planned tables" section) | ✓        | ✓           | ✓            | ✓            |
| `BackfillPlannedCollection` (opt-in backfill, §2.28)      | ✓        | ✓           | —            | —            |

`ApplyLayoutPlan` materializes a per-collection extracted-column table and
routes map reads/writes through it — native columns and native indexes
instead of JSONB/JSON path extraction at query time.

```go
lpa := eng.(metaengine.LayoutPlanApplier)
plan := metaengine.BuildLayoutPlan("tasks",
    []string{"status"},          // filter fields → TEXT column
    []string{"priority"})        // sort fields    → BIGINT column
if err := lpa.ApplyLayoutPlan(plan); err != nil { ... }
```

After registration, `MapSet`/`MapGet`/`MapDelete`, `MapUpdate`,
`PushdownMapScan`, and `MapScan` for `"tasks"` hit
`meta_planned_tasks` (typed columns + declared indexes). No backfill:
rows written BEFORE registration stay in `meta_map` and are not visible to
planned reads — pick planned tables at deployment time, not retroactively
(see the pgengine README "ApplyLayout vs ApplyLayoutPlan" section for the
partial-index alternative that works on pre-existing data).

Mis-typed filter/sort/cursor values (e.g. a string filter on a BIGINT
column) fail as `metaengine.ErrPlannedColumnTypeMismatch` (Rejection) at
query-build time — deterministic, before any SQL runs. Counters, graph, and
aggregates deliberately stay on their native paths (meta_map), not the
planned table.

### 2.28 Planned Tables: Pushdown, Evolution, Backfill, and the EXPLAIN Proof

The D3 completion set on top of recipe 2.27 — everything here is live on
pgengine + mysqlengine, and the parity is pinned by
`adttest.RunPlannedOpsMatrix` (see each engine's `planned_ops_matrix_test`).

**Visibility contract.** After `ApplyLayoutPlan`, `MapScan`,
`PushdownMapScan`, and `MapUpdate` read ONLY the planned table — pre-
registration `meta_map` rows are invisible (no-backfill). Counters, graph,
and aggregates keep their meta_map paths.

**Opt-in backfill.** To soften no-backfill, copy the base rows through the
planned write path so every extracted column is recomputed:

```go
n, err := metaengine.BackfillPlannedCollection(ctx, eng, "tasks", 500)
```

Idempotent (MapSet upserts), deterministic keyset paging, batch-sized round
trips. Requires `metaengine.KeyScanBackend` (pgengine, mysqlengine). Values
round-trip through JSON decode, so integers beyond float64 precision lose
exactness — backfill such payloads with a domain-specific copy.

**Column evolution.** When the plan grows (or a legacy table declares a
column as TEXT that should be DOUBLE), reconcile the physical schema:

```go
evolver := eng.(metaengine.LayoutPlanEvolver) // pg, mysql, sqlite, duckdb (§2.27 roster)
applied, err := evolver.EvolveLayoutPlan(ctx, grownPlan)
// applied lists actions, e.g. ["add:qty", "retype:amount"]; empty = matched
```

Idempotent; retypes fail loudly (Infrastructure) when existing values cannot
cast — the no-data-loss default. PG uses `ALTER COLUMN TYPE .. USING` (the
explicit cast is required for text→numeric); MySQL uses `MODIFY COLUMN`.

**The EXPLAIN proof.** Planned pushdown is only real if the index is used.
`ExplainScanQuery` routes through the planned builders, so the proof is:

```go
query, args := eng.(metaengine.ExplainableScan).
    ExplainScanQuery(ctx, "tasks", metaengine.ExplainOptions{
        Filters: []metaengine.FilterSpec{
            {Column: "status", Op: metaengine.FilterEq, Value: "open"}},
        Sort:  &metaengine.SortSpec{Column: "priority"},
        Limit: 10,
    })

rows, _ := db.QueryContext(ctx, "EXPLAIN (FORMAT JSON) "+query, args...)
```

Pin: an index node appears, no bare Seq Scan/ALL remains, and the target is
`meta_planned_tasks` (never `meta_map`). The live proofs live in each
engine's EXPLAIN test; the sqliteengine pins the same contract via
`EXPLAIN QUERY PLAN` (`explain_planned_test.go`).

**Measured (2K rows, ephemeral PG testcontainer, 2026-08-30):** planned
filtered scan 779 µs vs meta_map 874 µs; CounterGet equal within noise
(287 vs 260 µs) — the evidence behind "counters stay on meta_map".

### 2.29 Materialized Views: Operator-Declared Aggregate Acceleration (tursoengine, ADR-0135)

> Shipped in the 2026-09-08 release train: `system/v4.7.0` + `metaengine/v4.13.0`
>
> - `metaengine/sqliteengine/v4.3.0` + `metaengine/tursoengine/v4.1.0`. Caveat:
>   `group_by` materialized views on tursogo ≤ v0.8.3 are unsafe beyond a
>   single transaction's rows (upstream IVM defect — see the tursoengine module
>   notes); scalar views are the safe shape.

Turso (libSQL) maintains materialized views incrementally inside every write
transaction — no REFRESH step. Declare WHAT to accelerate as an operator
(deployment-time concern, metaengine north star); the engine derives the DDL
and serves matching unfiltered aggregates from the views.

Via the system composition root (YAML):

```yaml
engines:
  orders-db:
    driver: turso
    dsn: "libsql://myapp.turso.io?authToken=..."
    materialized_views:
      - collection: orders
        fn: SUM
        column: amount
      - collection: orders
        fn: AVG
        column: amount
        group_by: customer
```

Direct engine construction:

```go
eng, err := tursoengine.New(dsn,
    tursoengine.WithMaterializedViews([]metaengine.MaterializedViewSpec{
        {Collection: "orders", Fn: metaengine.MatViewSum, Column: "amount"},
        {Collection: "orders", Fn: metaengine.MatViewAvg, Column: "amount", GroupBy: "customer"},
    }))
```

**⚠ Upstream correctness limit (2026-09-07, re-verified 2026-10-08 through
tursogo v0.8.2): grouped views return SILENTLY WRONG SUMs once a
group is updated by a
second transaction** (verified: diverges from 2 transactions on, collapses
at ~27k rows; scalar views exact). Until upstream fixes this, declare
SCALAR views only — grouped specs are unsafe beyond one transaction's rows.

**What gets accelerated.** Unfiltered scalar aggregates (SUM/COUNT/MIN/MAX/
AVG) and unfiltered grouped aggregates whose shape matches a declared view.
Scalar views are single-row (O(1) reads); grouped views are O(groups). A
grouped view also serves its scalar aggregate via exact derivation (SUM of
group sums, weighted AVG from stored SUM+COUNT). Everything else — filtered
aggregates, planned-table collections, multi-aggregate/DISTINCT — falls
through to the base tables unchanged.

**Safety rails.** The mapping spec→DDL is exact by construction (the library
derives the SQL, never parses operator SQL). Plain SQLite rejects specs at
construction with the feature hint. On embedded DSNs the driver appends
`experimental=views` automatically; remote DSNs need the flag server-side.
`Store.Doctor` lists registered views with live row counts; EXPLAIN shows the
view SQL when a query would be served from a view.

**Write cost.** Every base-table write maintains each declared view in the
same transaction — IVM is not free; declare accelerations for HOT aggregates
only. Measured read speedups and write overhead:
`docs/benchmarks/2026-09-07_turso-materialized-views.md`. Bulk loaders should
chunk transactions (≤ ~1k statements) — see the turso-go upstream constraint
in AGENTS.md.

### 2.30 Operator Priority Routing — global / perEngine / perQuery (system, verified v4.6.0)

The operator steers the metaengine layout planner per deployment (ADR-0124).
Resolution order: perQuery → perEngine → global → Balanced. Developers never
see it; operators set it in Go literals or the koanf YAML config file:

```go
deployment := system.DeploymentConfig{
    Engines: map[string]system.EngineConfig{
        "primary": {Driver: "sqlite", DSN: "events.db"},
    },
    Instances: []system.InstanceConfig{
        {Role: system.RoleSourceOfTruth, Engine: "primary"},
        {Role: system.RoleProjections, Engine: "primary"},
    },
    Priority: &system.PriorityConfig{
        Global:    "Balanced",
        PerEngine: map[string]metaengine.Priority{"primary": "ReadSpeed"},
        PerQuery:  map[string]metaengine.Priority{"order_totals": "ReadSpeed"},
    },
}
```

YAML equivalent (`cqrs.yaml`, loaded via `system.LoadConfig`, see §2.0b):

```yaml
priority:
  global: Balanced
  perEngine:
    primary: ReadSpeed
  perQuery:
    order_totals: ReadSpeed
```

### 2.31 Evolutions — declare folds for a result type (system, verified v4.6.0)

Evolutions are the developer-side fold declarations. Projections without their
own samples inherit the matching Evolution's folds by result type:

```go
type OrderCreated struct {
    Amount float64 `json:"amount"`
}

type OrderTotals struct {
    Count int     `json:"count"`
    Sum   float64 `json:"sum"`
}

domain := system.DomainConfig{
    Evolutions: []system.EvolutionSpec{
        system.OnEvolution(
            system.Evolve[OrderTotals]("order_totals"),
            "order.created", OrderCreated{},
            func(e OrderCreated, r *OrderTotals) { r.Count++; r.Sum += e.Amount },
        ).Done(),
    },
}
```

> **Pitfall (C045 non-idempotent-fold):** the mutating fold above (`r.Count++`,
> `r.Sum += ...`) is a RELATIVE fold, in the same family as `metaengine.Delta` and
> `metaengine.Append`, so it is not replay-idempotent: projections are re-applied
> on replay, catch-up, and rebuild, and a re-delivered event then counts twice.
> `cqrs-lint` reports such folds as `C045`. When counts must be exact, store one
> absolute row per entity (keyed by entity ID) or per event (keyed by event ID) and
> read the rows back with `GroupedCount` / `GroupedSum`. Reference shapes:
> `example/taskmanager` (collection `task_status_by_id`, one absolute row per task)
> and `example/getting-started` (collection `counter_increments`, one absolute row
> per event).

Zero fold funcs (`OnEvolution` without the closure) selects the convention
fold: the result struct mirrors the event payload field-by-field.

### 2.32 Pre-v5 Snapshot Bytes Still Decode (snapshot wire fallback)

The v4.x line renamed the snapshot wire keys to the stream vocabulary
(`stream_id`/`stream_type`, previously `aggregate_id`/`aggregate_type`).
Snapshots written by OLDER v4 binaries must keep loading after an upgrade —
`snapshot.Snapshot` ships a decode-only legacy fallback for BOTH codecs:

```go
// New rows are written with stream_* keys; old rows decode via the legacy
// shadow (JSON and CBOR both covered — fxamacker/cbor v2.9 falls back to the
// json struct tag when no cbor tag exists, so one shadow serves both).
var snap snapshot.Snapshot
err := snap.UnmarshalJSON(oldBytes) // pre-rename rows: zero config needed
```

Contract:

- **Decode-only.** The fallback never WRITES legacy keys — new bytes are always
  the new vocabulary. The shadows are scheduled for deletion at v6.
- **JSON + CBOR.** Test legacy-row loads in both codecs (see
  `snapshot/wire.go`); a rename that skips the fallback strands old snapshots
  with zeroed identity.
- The same trap class applies to ANY `json` struct tag rename on a CBOR-encoded
  type: the json tag IS the CBOR map key when no `cbor` tag exists.

### 2.33 Encrypted Payloads: Envelope v2 + Key Rotation (encryption)

Two facts every encrypted-store consumer needs:

**1. Envelope v2 is raw JSON (v1 was base64-wrapped).** PostgreSQL/MySQL reject
a bare base64 string in JSON/JSONB columns ("invalid input syntax for type
json") — that is why `encryption.EnvelopeVersionV2` exists. New writes are v2
(the JSON object itself, storable in JSON columns on every dialect and as
opaque bytes on KV engines); v1 rows remain READABLE, never written.

**2. Key management + rotation is static-resolver based.** Generate, validate,
and load keys with the helpers, then hand the decrypt-side set to a resolver:

```go
key, err := encryption.GenerateKey()            // or LoadKeyFromEnv / LoadKeyFromFile
if err := encryption.ValidateKey(key); err != nil { /* key too short for the AEAD */ }

enc, err := encryption.NewXChaCha20Poly1305(key) // EncrypterDecrypter (or NewAES256GCM)

// Rotation read-side: old + new keys both decrypt; writes use the new key.
old, _ := encryption.NewXChaCha20Poly1305(oldKey) // previous key(s)
resolver := encryption.NewStaticKeyResolver(map[encryption.KeyID]encryption.Decrypter{
    "v2-key": enc,
    "v1-key": old,
})
```

Rotating in practice — two paths:

**Lazy write-back (snapshots):** build the snapshot store's codec from
`encryption.RotatingSnapshotStateCodec`: reads resolve retired-key envelopes
through the resolver and every SAVE re-encrypts the state under the active
key, so rotation converges as rows are touched — no rewrite campaign (PG
proof: `storage/pg_integration_snapshot_encryption_test.go`).

**Manual rewrite (event streams):** deploy with the resolver (old rows
readable), rewrite rows at your own pace (re-encrypt with the new key), then
drop the old entry.

Keys never appear in errors or redacted DSNs — the `redactDSN` contract hides
any `*key*`/`authToken`/`token` param on local AND remote DSNs.

### 2.34 Revert & Rebuild a Read Model (projectionhost Reset, ADR-0136)

Read models are replayable by construction — the inverse of "project" is
"clear + replay the journal". The one-call flow (`host.Stop()` →
`host.Reset(ctx, name)` → `host.Start(ctx)`) — including the non-`Resettable`
warn guard, `projectionhost.WithKeepStaleState()`, the
`metaengine.Store.Reset` / `EngineResetter` capability ladder, and
`ResetResult.Partial()` inspection — has its own recipe in
[`readmodels.md`](readmodels.md) §"Revert & rebuild: Reset → replay from
zero (ADR-0136)".

### 2.35 Survive a Dead Engine (health-driven deactivation, ADR-0137)

A failing engine degrades the Store from "error storm" to "logged failover":
consecutive Infrastructure/Transient failures quarantine it, reads reroute to
the cheapest healthy engine, and a probe loop brings it back.

```go
store.SetEngineFailureThreshold(3)            // default; 1 = fail-fast
stop := store.StartAutoReprobe(ctx, 10*time.Second) // reactivates engines whose Prober answers
defer stop()

for name, h := range store.HealthSnapshot() {
    if h.State == metaengine.EngineQuarantined {
        slog.Warn("engine down", "engine", name, "last_error", h.LastError)
    }
}
// Engines without a Prober stay quarantined until the operator calls
// store.ReactivateEngine(name) — explicit, never a timeout.
```

`Doctor(ctx)` renders an "--- Engine Health ---" section and
`GetEngineStats(ctx)` carries a `Health` field per engine. Rejection-class
errors never quarantine (client bugs fail loudly); with no healthy
alternative the original engine error surfaces. Folds fail over with reads:
a quarantined engine's collections keep ingesting on the cheapest healthy
engine, and the reprobe path brings the healed engine back REBUILT —
`CatchUpEngine(ctx, name)` resets it and replays the attached EventLog into
exactly that engine (quarantine lifts only after a clean rebuild; failures
stay quarantined for the next attempt; without an EventLog or
`EngineResetter` it falls back to a plain, warned reactivation).

**Health hooks + OTel counters:** every transition is also a typed hook —
`WithHooks(store, Hooks{OnQuarantined, OnReactivated, OnProbe, OnCatchUp})`,
fired outside the health mutex (observers must not call back into the
Store) — and `metaengine/otelobserver` turns them into counters:

```go
import "github.com/larsartmann/go-cqrs-lite/metaengine/otelobserver/v4"

obs, _ := otelobserver.Attach(store, meter) // merges with existing hooks
// cqrs.metaengine.quarantine.total{engine}
// cqrs.metaengine.reactivate.total{engine,reason=manual|catchup|probe-fallback}
// cqrs.metaengine.probe.total{engine,outcome=ok|fail}
// cqrs.metaengine.catchup.total{engine,outcome=ok|fail} + catchup.replayed{engine}
```

`Hooks.Merge` chains two hook sets (e.g. a metrics recorder plus the
observer) so one `WithHooks` call never erases the other.

**Rebuild-vs-writes safety (suffix-drain stabilize loop):** a rebuild runs
while other goroutines keep folding into healthy engines, so the log can
grow DURING replay. `CatchUpEngine` therefore re-drains the suffix until a
pass observes no growth (bounded at 64 passes), and reactivation happens
inside an append-blocked critical section — replay remains the only writer
onto the recovered engine, so no apply is ever folded against a stale
snapshot. Concurrent rebuilds of the same engine serialize (second caller
waits, then reuses the finished result); a "catch-up already running" error
is never returned to callers.

**Observability:** `Store.CatchUpSnapshot()` returns a
`map[string]CatchUpState` (`Running`, `LastError`, `Replayed`,
`CompletedAt`) per engine; `EngineStats.CatchUp` carries the same state and
`Doctor(ctx)` renders a "--- Catch-Up ---" section — an operator sees
whether a rebuild is in flight, failed (and why), or completed without
inferring it from quarantine state alone.

### 2.36 Watch Dgraph Contention Retries (dgraphengine observer)

`retryOnContention` retries transaction-aborted writes SILENTLY — correct
default, blind spot in production: every parallel Dgraph writer conflicts on
the shared `dgraph.type` predicate under load, and without visibility a
contention storm looks like "slow but healthy". `WithContentionObserver`
fires your callback once per retry (attempt starts at 1):

```go
eng, err := dgraphengine.New(addr,
    dgraphengine.WithContentionObserver(func(attempt int) {
        contentionRetries.Add(1) // wire OTel here: cqrs.dgraph.contention_retry
    }))
if err != nil {
    return err
}
```

The engine deliberately takes a callback, not a metrics library (production
dep budget is 3, enforced by `check-arch`) — wire OTel, Prometheus, or a log
line from the outside. Escalate to `metaengine`'s health machinery when
retries pile up: quarantine/failover (§2.35) is driven by returned errors,
which contention never produces until the backoff budget is exhausted.

### 2.37 Point-in-Time Reads: Versioned Cells & AsOf Routing (ADR-0141)

"what was this user's balance last Tuesday?" without replaying the event log.
Three engines version cells natively (memory chains, SQLite `meta_cell_versions`,
BigTable timestamped cells); the contract is one: as-of = latest cell with
`ts <= T`, deletes are timestamped tombstones (as-of reads before the delete
still see the value), same-millisecond writes collapse last-writer-wins, and
retention NEVER prunes the newest version.

Declare temporal intent with the reserved `AsOf` input field — it routes the
point lookup to the engine's temporal read (zero value = latest, a plain read):

```go
type BalanceAt struct {
	ID  string
	AsOf time.Time // reserved meta field: routes the point lookup to MapGetAsOf
}
```

Enable versioning per engine (operators pick where history lives):

```go
mem := metaengine.NewMemoryEngineWithVersioning(
	metaengine.WithRetention(metaengine.RetentionPolicy{MaxVersions: 10}),
)

sqlEng, err := sqliteengine.NewSQLiteEngineFromDSNWith("file:app.db", nil,
	sqliteengine.WithCellVersioning(
		sqliteengine.WithRetention(metaengine.RetentionPolicy{MaxAge: 7 * 24 * time.Hour}),
	),
)
```

Through the composition root, the operator declares the same thing in
deployment YAML (`cell_versioning` on the engine, issue #131) — no code path
touches the engine options. Engines that cannot version cells fail
construction loudly on any non-empty `cell_versioning`; BigTable versions
natively and maps the knobs onto its GC policy:

```yaml
engines:
  orders-db:
    driver: sqlite
    dsn: "file:app.db"
    cell_versioning:
      max_versions: 10 # keep the newest 10 versions per cell
      max_age: 720h # drop versions older than 30 days ("0s" = unlimited)
```

Direct as-of reads work on any versioned engine (BigTable is native — its
cells ARE versioned; the column-family GC policy is the retention knob):

```go
vs := mem.(metaengine.VersionedStorage)
past, err := vs.MapGetAsOf(ctx, "users", "u1", lastTuesday) // nil = absent (tombstone or never)
hist, err := mem.(metaengine.CellHistoryReader).MapHistory(ctx, "users", "u1", from, to)
```

Non-versioned engines fail LOUDLY on temporal reads, and the `temporal-asof`
planner rule emits a WARN diagnostic at plan time — never a silent wrong
answer. The event fold stamps every write with event time
(`metaengine.CellTimestamp`: Stored → Received → Created), so replayed
projections keep their original temporal order.

### 2.38 Engine-Backed Timers, Queue Claims & Dedup — the ONE Substrate (ADR-0142)

Timers, work-queue claims, and command dedup are not separate stores to wire:
they are capabilities of the ONE engine substrate (ADR-0142). `scheduling/engine`
turns any engine implementing `metaengine.DueClaimer` into a
`scheduling.TimerStore[P]` — schedule with a semantic (idempotent) timer ID,
poll lease-fenced `Due`, and `MarkFired` is epoch-guarded so a stale fire after
a re-schedule is a no-op, not a double dispatch:

```go
eng, err := sqliteengine.NewSQLiteEngineFromDSN("file:app.db")
if err != nil {
	log.Fatal(err)
}

timers, err := engine.NewTimerStore[DelayCommand](eng,
	engine.WithCollection("order-timers"),
	engine.WithOwner("dispatcher-1"),
	engine.WithLease(30*time.Second),
)
if err != nil {
	log.Fatal(err)
}

err = timers.Schedule(ctx, scheduling.Timer[DelayCommand]{
	ID:      scheduling.MustParseTimerID("cancel-order-01J"), // semantic idempotency key
	FireAt:  time.Now().Add(24 * time.Hour),
	Payload: DelayCommand{OrderID: "01J", Reason: "payment-timeout"},
})

due, err := timers.Due(ctx, time.Now()) // lease-fenced: safe across dispatchers
if err != nil {
	log.Fatal(err)
}

for _, t := range due {
	dispatch(t.Payload)

	if err := timers.MarkFired(ctx, t.ID); err != nil { // stale fires are no-ops
		log.Printf("mark fired: %v", err)
	}
}
```

The work-queue databases (`queue/sqlite`, `queue/postgres`, `queue/mysql`)
expose the same substrate directly: `NewEngine` returns a `metaengine.Engine`
whose `DedupStore` and `FactSink` capabilities ride the SAME database the
tasks live in — a dedup window is one CAS call, and a claim transition and its
journal fact land in ONE transaction (a fact without its state change, and a
state change without its fact, are both unobservable):

```go
import mysql "github.com/larsartmann/go-cqrs-lite/queue/mysql/v4"

concrete, err := mysql.NewEngine(ctx, "user:pass@tcp(127.0.0.1:3306)/tasks?parseTime=true")
if err != nil {
	log.Fatal(err)
}

var eng metaengine.Engine = concrete

dedupStore := eng.(metaengine.DedupStore)
seen, err := dedupStore.DedupCheckAndRecord(ctx, "cmd-inbox", string(cmdID), 24*time.Hour, time.Now())
if err != nil {
	log.Fatal(err)
}

if seen {
	return nil // duplicate command — already processed within the TTL window
}

sink := eng.(metaengine.FactSink)
claims, err := sink.ClaimDueFacts(ctx, metaengine.ClaimDueRequest{
	Collection: "email-outbox", Owner: "worker-1", Now: time.Now(),
}, func(cl metaengine.DueClaim) []metaengine.ClaimFact {
	return []metaengine.ClaimFact{{Type: "sent", Payload: cl.Payload}}
})
if err != nil {
	log.Fatal(err)
}

_ = claims // dispatched rows, each with its "sent" fact journaled atomically
```

Engines that cannot honor a capability refuse it as data
(`EngineProfile.RefusedADTs` with the reason), never silently — the capability
audit (rule 4) fails any engine that neither supports nor refuses an ADT.
In the composition root, hand the timer scheduler's lifecycle to the System:

```go
timers, err := engine.NewTimerStore[DelayCommand](sys.TimerEngine(),
	engine.WithCollection("order-timers"))
if err != nil {
	log.Fatal(err)
}

sched := scheduling.New(timers, func(ctx context.Context, t scheduling.Timer[DelayCommand]) error {
	return dispatch(ctx, t.Payload)
})

sys.ManageTimers(sched) // started with the System, stopped on GracefulClose
```

### 2.39 The Goal in 5 Minutes — declare types, swap engines by config (goal-shaped app)

The whole north-star story as one runnable app: `example/goal-shaped-app`.
`domain.go` is plain Go structs; `app.go` declares ONE Evolution whose folds
come entirely from the Created/Updated/Deleted naming convention (zero fold
closures) plus two read shapes that inherit them by result type; `main.go`
loads the operator's `cqrs.yaml`. Swapping sqlite → postgres is a config edit
or one `CQRS_ENGINES__PRIMARY__DRIVER` env override — the binary carries both
drivers as blank imports — and `ExplainPlan()`/`Doctor()` explain every
placement the planner made:

```go
tasks := system.Evolve[TaskView]("tasks").
	On("task.created", TaskCreated{}).
	On("task.updated", TaskUpdated{}).
	On("task.deleted", TaskDeleted{}).
	Done()

lookup := system.Lookup[TaskView]("tasks").Done()
openTasks := system.QuerySet[TaskView]("open_tasks").Filterable("status").Done()
```

The event structs behind it (`TaskCreated{ID, Title, Priority}`,
`TaskUpdated{ID, Title, Status, Priority}`, `TaskDeleted{ID}`,
`TaskView{ID, Title, Status, Priority}`) are the entire domain surface —
the update event restates the full row because convention update folds
mirror field-by-field. Tombstone removal is the Deleted-convention fold:
after `task.deleted`, the view is gone from both collections while the
journal keeps the fact (ADR-0114).

### 2.40 Statistical Rigor: repeats, CoV, benchstat (benchkit)

A single benchmark run is a point estimate — run-to-run throughput on the
same backend varies 20-25% on a typical dev box. Before comparing backends,
claiming an optimization win, or gating a regression, run repeats and read
the dispersion. `RunRepeated` returns every run, the median run annotated
with per-metric cross-run CoV (`MetricVariation`), and the writers that make
the data benchstat- and tooling-ready:

```go
repeated, err := benchkit.RunRepeated(ctx, benchkit.Config{
	Profile: benchkit.ProfileSmall,
	Repeat:  10,
}, factory)
if err != nil {
	log.Fatal(err)
}

if names := repeated.NoisyMetrics(); len(names) > 0 {
	log.Printf("NOISY (CoV >= %.0f%%), not decision-grade: %v",
		benchkit.VariationThreshold*100, names)
}

f, err := os.Create("new.txt")
if err != nil {
	log.Fatal(err)
}
benchkit.WriteBenchstatRepeated(f, repeated)
_ = f.Close()
```

A metric flagged NOISY (CoV >= `benchkit.VariationThreshold`, 10%) is not
decision-grade at that sample count — increase repeats, use a larger
profile, or bench on a quieter machine. The regression gates key on
`benchkit.HeadlineMetricNames()` (the metrics whose noise fails a gate;
tail quantiles are deliberately excluded), and `cqrs-bench --strict
--repeat N` enforces the same check at the CLI.

Inside your own `go test -bench` suite, `RunSuiteRepeated` reports the
median run's metrics PLUS every metric's cross-run CoV as a custom metric —
`go test -bench` output then feeds benchstat directly, dispersion included:

```go
import memory "github.com/larsartmann/go-cqrs-lite/stack/memory/v4"

func BenchmarkMyBackend(b *testing.B) {
	benchkit.RunSuiteRepeated(b, benchkit.Config{
		Profile: benchkit.ProfileSmall,
		Repeat:  5,
	}, func() (*stack.Bundle, error) {
		return memory.New()
	})
}
```

Run it with `go test -bench=BenchmarkMyBackend -benchtime=1x`; capture the
output and `benchstat old.txt new.txt` reports confidence intervals. The
CLI front-end (with load gates, manifest output, and the variation-aware
report) is `cqrs-bench` — see SKILL.md §Benchmarking.

### 2.41 Declare Data Products + Contracts End-to-End (catalog, data mesh)

A data product is a typed, OWNED dataset with declared inputs and outputs —
the mesh-facing half of a bounded context. Declare it next to the events it
serves; every ownable resource carries `Owners` (teams register via
`AddTeam`), and the EventCatalog export renders it as a
`data-products/<id>/index.mdx` page with an output-contract link plus a
machine-readable `catalog.index.json` manifest at the export root.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/catalog/v4"
    "github.com/larsartmann/go-cqrs-lite/catalog/v4/eventcatalog"
)

reg := catalog.NewRegistry("Orders", "1.0.0")
reg.AddService(catalog.Service{ID: "orders-svc", Name: "Orders", Version: "1.0.0", Owners: []string{"orders-team"}})

// The bilateral contract, producing side: name the consumer so either
// catalog copy tells the whole relationship (hub union-merge is lossless).
reg.AddEvent("orders-svc", catalog.Message{
    ID: "order.placed", Name: "Order Placed", Version: "1.0.0",
    Direction: catalog.Sends, Consumers: []catalog.ServiceID{"billing-svc"},
    Schema: catalog.SchemaFromType[OrderPlaced](), Owners: []string{"orders-team"},
})

reg.AddDataProduct(catalog.DataProduct{
    ID: "order-lifecycle", Name: "Order Lifecycle", Version: "1.0.0",
    Summary: "Order facts for analytics consumers", Owners: []string{"orders-team"},
    Outputs: []catalog.DataProductOutput{{
        Ref:      catalog.Ref{ID: "order.placed", Version: "1.0.0"},
        Contract: &catalog.DataContract{Path: "contracts/order-placed.yaml", Name: "order-placed"},
    }},
})

cat := reg.Build()
if violations := cat.ValidateCoeffects(); len(violations) > 0 {
    log.Fatalf("dangling subscription: %v", violations)
}
_ = eventcatalog.NewExporter("./eventcatalog").Export(cat)
```

The consuming context declares the SAME event with `Direction:
catalog.Receives` plus an explicit `Producers` list — that is what keeps
`ValidateCoeffects` green per source even though each catalog sees only
half the mesh (imported events are not dangling). For governance linting,
export a second tree with `eventcatalog.WithPlainRefIDs()` (the linter
indexes bare frontmatter IDs; the default composite refs are what
@eventcatalog/core renders); for hub CI, `WithSkipBootstrapFiles()` omits
the per-source `package.json`/`eventcatalog.config.js`. The full two-context
walkthrough is `example/mesh-demo`.

### 2.42 Request Correlation — RequestScope Enricher (event + decider)

Causation answers _which command_, the actor answers _who_, the request scope answers _which
request_. HTTP bridges (net/http handlers, cqrs-htmx-style apps) store the correlation fields
once at the edge via `event.WithRequestScope`; the enricher propagates them onto every event
the decider saves. Zero-valued fields are skipped — absent values never overwrite present
metadata — and the enricher returns nil when no scope is set, so it composes cleanly:

```go
// skip-validate
func withRequestFields(ctx context.Context, r *http.Request, cid id.CorrelationID, clientID id.ClientID) context.Context {
    return event.WithRequestScope(ctx, event.RequestScope{
        CorrelationID: cid,              // from your tracing middleware / inbound header
        RequestID:     id.NewRequestID(), // minted per request
        IPAddress:     event.IPAddress(r.RemoteAddr),
        UserAgent:     event.UserAgent(r.Header.Get("User-Agent")),
        ClientID:      clientID, // stable device/app identifier
    })
}

repo, err := decider.NewRepository[State](store, bus, d,
    decider.WithEnricher[State](event.CompositeEnricher(
        event.ActorEnricher,
        event.CommandCausalityEnricher,
        event.RequestScopeEnricher,
    )))

// After dispatch, the correlation trail is on the stored event:
// evt.Metadata().CorrelationID, .RequestID, .IPAddress, .UserAgent, .ClientID
```

Read the scope back anywhere (`RequestScopeFromContext` returns false when nothing is set or
every field is zero). `IPAddress` and `UserAgent` are plain string types; the three IDs are
branded (`id.CorrelationID`, `id.RequestID`, `id.ClientID`) — mint with `id.New...` or parse
with the `idtest` helpers. This ships the enricher that apps previously had to hand-roll
per project (the cqrs-htmx gap, GitHub issue #35).

### 2.43 System-Level BDD Scenarios — Given/When/Then over a real system.New (systemscenario, ADR-0153)

The decider-level DSL (§6.10 in advanced.md) tests pure functions. When the
wiring, projections, sagas, or timers are under test, boot the whole system
through the harness with the SAME `DomainConfig`/`DeploymentConfig` your
production binary uses — config drift between prod and tests becomes
structurally impossible.

```go
import (
    "context"
    "testing"

    "github.com/larsartmann/go-cqrs-lite/id/v4"
    "github.com/larsartmann/go-cqrs-lite/systemscenario/v4"
)

func TestTaskCompletion(t *testing.T) {
    ctx := context.Background()
    sc := systemscenario.System(t, ctx, taskDomain(), memoryDeployment())
    ref := id.NewStreamRef("Task", id.NewStreamID())

    sc.Given(                              // seed the journal + bus (auto-versioned events)
        sc.Event("task.created", ref, TaskCreated{Title: "ship it"}),
    ).When(completeCmd(ref)).              // dispatch through the REAL dispatcher
        Then("task.updated").              // journal diff since the act baseline
        ThenQuery(viewQuery(sc, ctx, ref), // poll-await the async projection
            TaskView{Title: "ship it", Status: "completed"})
}
```

Every phase composes: `Given().Command(seedCmd)` seeds by intent through the
real dispatcher; `WhenEvent(evts...)` records + publishes external events;
`WhenQuery(q)` makes queries a first-class act (`ThenResult`, `ThenSuccess`);
`ThenEvents`/`ThenPayload`/`ThenMetadata` assert beyond types;
`ThenCommands` captures the dispatch chain (the deriver saga story — call
`Await()` first, bus delivery is asynchronous); `ThenErrorFamily` asserts
the errorfamily taxonomy; `TimeAdvances(d)` advances the frozen
`system.ManualClock` so deadline timers fire without sleeping (wire
`scheduling.WithClock(sys.Clock().Now)` in `DomainConfig.Timers`).

```go
sc.Given().Command(registerCmd).
    When(renameCmd).
    ThenError(system.ErrNoDecider).        // errors.Is on the captured outcome
    ThenNoEvents().                        // journal diff is empty
    ThenErrorFamily(errorfamily.Rejection) // 6-family taxonomy
```

Determinism contract: journal/command assertions are synchronous (dispatch
writes before returning); read-model assertions poll (`WithAwaitTimeout`,
default 5s). A scenario without a `Then*` fails the test (vacuous guard).
Wrapper libraries that own the `system.New` call adopt their booted system:
`systemscenario.Adopt(t, ctx, eventService.System())`.

`Then*` event and command assertions diff against the FIRST act's baseline —
the journal and captured-command state at the moment the first `When` began —
not "whatever happened before the assertion call". Consequences: given-phase
seeds never leak into assertions, but a SECOND chained act (`.Command(c2)`
after `.When(c1)`) is still measured from that same first-act snapshot, so
its window contains BOTH acts' events. `ThenNoEvents()` after a second act
therefore fails if the first act emitted anything, even when the second was
silent; assert a total instead, e.g.
`ThenEventsSatisfy(func(events []event.Event) error { ... len(events) == 1 ... })`
across both deliveries of an idempotency-redelivery test.

Schema declarations in the SAME `DomainConfig` activate the coeffect gate: a
`DomainConfig.Schema` entry makes the declaration the journal's event
universe, so every CONSUMED type must also be declared or `system.New` fails
validation (`ErrDanglingEventSubscription`). When an upcasting scenario
consumes types it has no upcast for, declare them via the
`DomainConfig.Events` backstop — see the FAQ ("Why did declaring a Schema
suddenly fail validation?") and the depth-spec upcaster test
(`systemscenario/depth_projection_test.go`).

Tests with no production config to mirror can boot on a one-liner preset:
`systemscenario.Memory()` (memory engines incl. a dedicated `timers` engine,
so `TimeAdvances` works out of the box) or `systemscenario.SQLite(t)`
(file-backed SQLite under `t.TempDir()` + memory timers — real SQL planning
without shared-cache in-memory flakiness).

```go
sc := systemscenario.System(t, ctx, taskDomain(), systemscenario.Memory())
scSQLite := systemscenario.System(t, ctx, taskDomain(), systemscenario.SQLite(t))
```

Golden-file assertions come in a payload-aware twin:
`ThenGoldenWithPayloads(t, "name")` hashes each trail entry's RAW stored
payload bytes (`Payload()` is the encoded `[]byte`, not a decoded value) after
masking every configured stream ID with first-appearance ordinal tokens
(`<<stream#0>>`, `<<stream#1>>`, ...), so the golden is stable across runs and
machines while still catching payload drift. Use it as
`sc.Given(...).When(cmd).ThenGoldenWithPayloads(t, "task_lifecycle")`, pass
extra masks as trailing args, or hash a standalone trail with
`systemscenario.TrailWithPayloads(events, masks)`. Journal-equivalence
failures (`AssertJournalEquivalence`) render a pairwise per-stream diff that
pinpoints the first divergent stream with both sides shown; remember the
ordinals are assigned by first appearance, so a reordering shifts every later
token.

Snapshot-backed deciders are fixture-testable too, but mind the wiring rule:
the memory engine implements NO `SnapshotBackend` (the capability lives on a
separate snapshots backend), so snapshot tests need a dedicated snapshots
instance on an engine that has one (e.g. the sqlite driver under the
`RoleSnapshots` deployment role) plus
`system.WithSnapshotStrategy(snapshot.EveryNEvents(n))` on
`system.RegisterDecider` — `System.SnapshotStore()` returns nil without a
snapshot-capable engine, and strategy-less deciders never write one.

Command idempotency is one middleware over the engine `DedupStore`
capability (the ADR-0158 migration target for `idempotency/*`): key the
dedup record by the command's own ID, TTL it, and treat "seen" as a success
no-op — a retried transport can never double-apply the decision.

```go
import (
    "context"
    "time"

    "github.com/larsartmann/go-cqrs-lite/command/v4"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
)

// dedupOnCommandID makes command dispatch idempotent per command ID via the
// deployment's metaengine.DedupStore capability: a replayed command is a
// success no-op, never a second handler run.
func dedupOnCommandID(sys *system.System) command.Middleware {
    dedupStore, err := sys.Dedup()
    if err != nil {
        panic(err) // deployment without a dedup-capable engine
    }

    return func(next command.Handler) command.Handler {
        return func(ctx context.Context, cmd command.Command) error {
            seen, err := dedupStore.DedupCheckAndRecord(
                ctx, "commands", cmd.ID().String(), time.Minute, time.Now())
            if err != nil {
                return err
            }

            if seen {
                return nil // redelivery: the first run already applied it
            }

            return next(ctx, cmd)
        }
    }
}

// Wire it inside DomainConfig.Commands, after the base registrations:
//     baseCommands(sys)
//     sys.UseCommandMiddleware(dedupOnCommandID(sys))
// The depth spec (systemscenario/depth_command_test.go) pins the story: the
// same command dispatched twice emits its event exactly once.
```

**Retention is a separate wiring step.** A dedup key expires logically the moment its TTL passes (an
expired key reads as unseen and may be re-claimed), but nothing deletes it: the record stays in the
collection until `DedupSweep` removes it. An app that calls `DedupCheckAndRecord` forever without ever
calling `DedupSweep` grows without bound — the 2026-11-18 fleet survey found four of ten consumers in
exactly that state, one of them after completing this migration. Size the sweep to the write rate and the
TTL (a 10m TTL swept hourly keeps at most an hour of dead rows), run it on the same lifecycle that owns
the system, and log the removed count so a silent zero is visible (fragment — `ctx`, `slog` and
`dedupStore` come from the surrounding app):

```text
go func() {
    ticker := time.NewTicker(time.Hour)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case now := <-ticker.C:
            if removed, err := dedupStore.DedupSweep(ctx, "commands", now); err != nil {
                slog.WarnContext(ctx, "dedup sweep failed", "err", err)
            } else if removed > 0 {
                slog.DebugContext(ctx, "dedup sweep", "removed", removed)
            }
        }
    }
}()
```

### 2.44 Graph-Native Read Models — Edge folds, traversal, retraction (system + metaengine)

Relations as domain events, traversals as queries: fold `user.followed` into
`metaengine.Edge` records and the planner classifies the query as the Graph
ADT (`ReadTraversal`), routing depth-limited reachability to the deployed
engine (sqlite's recursive CTE, Dgraph's native `@recurse`, BFS fallback
elsewhere). Retraction is deletion-as-domain-event (ADR-0114): an
`EdgeRemoval` fold removes exactly the edge the retracted fact added.
Behavior-verified reference app: [`example/graph-native`](../../../../example/graph-native/domain.go)
(runnable main + systemscenario BDD suite). The FULL write side — the guarded
`follow`/`unfollow` deciders (self-follow and duplicate-edge Rejections,
unfollow-of-missing-edge Conflict) and command construction — lives in that
example; the fences below show the read-side declaration shapes.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
    "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
    "github.com/larsartmann/go-cqrs-lite/record/v4"
)

// Payloads carry BOTH node names: id.StreamID.String() is a brand-prefixed
// display form ("StreamMarker:alice"), not a clean node name — derive node
// identity from payload fields, never from stream IDs.
type Followed struct{ Follower, Followee string }
type Unfollowed struct{ Follower, Followee string }

// Traversal input conventions: Node = start, Depth defaults to 1 when zero,
// Undirected walks both directions (add an `Undirected bool` field to the
// input struct; engines without the capability report the missing capability
// instead of guessing). Depth N returns exactly the nodes reachable within N
// hops: the start node itself is EXCLUDED, results are deduplicated and
// UNORDERED (compare as sets), and there is no row cap — traversal cost is
// bounded only by graph size.
type Reachability struct {
    Node  string
    Depth int
}

query := metaengine.Query[Reachability, []string]("follow_graph",
    metaengine.OnRecordTyped("user.followed",
        projectionadapter.EventWithID[Followed]{},
        func(_ record.Record, evt projectionadapter.EventWithID[Followed]) metaengine.Edge {
            return metaengine.Edge{From: evt.Payload.Follower, To: evt.Payload.Followee}
        }),
    metaengine.OnRecordTyped("user.unfollowed",   // retraction fold (ADR-0114)
        projectionadapter.EventWithID[Unfollowed]{},
        func(_ record.Record, evt projectionadapter.EventWithID[Unfollowed]) metaengine.EdgeRemoval {
            return metaengine.EdgeRemoval{From: evt.Payload.Follower, To: evt.Payload.Followee}
        }),
)

decoder := projectionadapter.NewTypeDecoder(
    projectionadapter.Register(event.Type("user.followed"), Followed{}),
    projectionadapter.Register(event.Type("user.unfollowed"), Unfollowed{}),
)
```

Wire through the composition root — `system.RawQuery` carries the query
declaration; blank-import the engine modules your deployment may use (they
self-register, database/sql style — ADR-0123 §3). "Raw" means hand-declared,
NOT raw SQL: the QueryDecl still plans through metaengine engines; a satellite
SQL path (sqlc, database/sql, a driver) beside the system is ADR-0142 debt
flagged by cqrs-lint E023. The coeffect gate
(`DomainConfig.Events`) reads `RawQuery` folds (`metaengine.Fold.EventType`,
system ≥ v4.13.0), so a RawQuery-only domain can declare its full Events
universe for typo protection; only non-`QueryDecl` passthroughs stay opaque.

```go
import (
    _ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4" // registers "sqlite"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
)

domain := system.DomainConfig{
    Commands:              registerFollowDeciderAndCommands, // write side, fence below
    Projections:           []system.ProjectionDeclaration{system.RawQuery(query)},
    ProjectionTypeDecoder: decoder,
}

deploy := system.DeploymentConfig{ // operator territory: pick engines per role
    Engines: map[string]system.EngineConfig{
        "primary": {Driver: "sqlite", DSN: "file:demo?mode=memory&cache=shared"},
    },
    Instances: []system.InstanceConfig{
        {Role: system.RoleSourceOfTruth, Engine: "primary"},
        {Role: system.RoleProjections, Engine: "primary"}, // or a "graph": {Driver: "dgraph", DSN: "localhost:9080"}
    },
}
```

The write side is a plain decider — no graph-specific machinery. State
folds the SAME facts the graph folds consume; guards are ordinary domain
rejections (`errorfamily`); unfollow mirrors follow. Boot the wired system
with `sys.Start(ctx)` (starts the projection host with everything else —
see system/README §Lifecycle):

```go
import (
    "context"
    "slices"

    "github.com/larsartmann/go-cqrs-lite/command/v4"
    "github.com/larsartmann/go-cqrs-lite/decider/v4"
    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
)

// FollowState is the replayed per-follower state the guards run against.
type FollowState struct{ Followees []string }

func applyFollow(state FollowState, evt event.Event) (FollowState, error) {
    switch evt.Type() {
    case "user.followed":
        payload, err := event.DecodePayloadAuto[Followed](evt) // same payload type as the Edge fold
        if err != nil {
            return state, err
        }
        if !slices.Contains(state.Followees, payload.Followee) {
            state.Followees = append(state.Followees, payload.Followee)
        }
    case "user.unfollowed":
        payload, err := event.DecodePayloadAuto[Unfollowed](evt)
        if err != nil {
            return state, err
        }
        state.Followees = slices.DeleteFunc(state.Followees,
            func(candidate string) bool { return candidate == payload.Followee })
    }
    return state, nil
}

// FollowCmd is the write-side API: dispatch on the FOLLOWER's stream ID.
// Semantic, caller-chosen keys are string-backed StreamIDs:
//   stream, err := id.ParseStreamID("alice") // no prefix, .Get() returns "alice"
type FollowCmd struct {
    *command.BasicCommand
    Followee string
}

func registerFollowDeciderAndCommands(sys *system.System) {
    _ = system.RegisterDecider(sys, "User", decider.Decider[FollowState]{
        Initial: FollowState{},
        Apply:   applyFollow,
    })
    _ = system.RegisterCommand[FollowCmd, FollowState](sys, "user.follow",
        func(cmdCtx context.Context, cmd FollowCmd) system.Op[FollowState] {
            return system.Execute(cmdCtx, cmd.StreamID(), "User",
                follow(cmd.StreamID(), cmd.Followee)) // guards: no self-follow, no duplicate edge
        })
}
```

Execute with `ExecuteTyped` for a typed `[]string` (raw `ExecuteCtx` returns
`[]any` regardless of the R parameter — reconstructTyped is what makes the
typed form work):

```go
import (
    "context"

    "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

reach, err := metaengine.ExecuteTyped[Reachability, []string](ctx,
    sys.MetaEngine(), Reachability{Node: "alice", Depth: 2})
// after carol unfollows dave, the EdgeRemoval fold retracts that edge and
// dave leaves every traversal that used it — poll until converged; the
// projection host applies journal events asynchronously.
```

BDD-test it at system level (§2.43): boot the SAME `DomainConfig`, dispatch
real commands, and assert the reachable set — `ThenQueryTyped` polls until
the projection converges, and guard rejections assert via
`ThenErrorFamily`:

```go
import (
    "context"
    "testing"

    errorfamily "github.com/larsartmann/go-error-family"

    "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
    "github.com/larsartmann/go-cqrs-lite/systemscenario/v4"
)

sc := systemscenario.System(t, ctx, graphDomain(), systemscenario.Memory())

sc.When(followCmd(t, "alice", "bob")).
    Command(followCmd(t, "bob", "carol")).
    Then("user.followed", "user.followed")

systemscenario.ThenQueryTyped(sc.Phase(),
    func() ([]string, error) { // typed traversal, polled to convergence
        return metaengine.ExecuteTyped[Reachability, []string](ctx,
            sc.System().MetaEngine(), Reachability{Node: "alice", Depth: 2})
    },
    func(got []string) error { return nil /* compare sorted reachable set */ })

sc.When(followCmd(t, "alice", "alice")).
    ThenErrorFamily(errorfamily.Rejection) // decider guard: no self-follow
```

Behavior-verified reference: the graph-native BDD suite in
[`example/graph-native/scenario_test.go`](../../../../example/graph-native/scenario_test.go).

### 2.45 Chaos Journal & SSE Stream Assertions (systemscenario)

Two harness legs for real-world conditions: prove invariants hold when the
journal is SLOW, and prove projection changes reach SSE consumers over the
production wire path.

```go
import (
    "testing"
    "time"

    "github.com/larsartmann/go-cqrs-lite/system/v4"
    "github.com/larsartmann/go-cqrs-lite/systemscenario/v4"
)

deploy := systemscenario.Memory()
deploy.Engines["primary"] = system.EngineConfig{
    Driver: systemscenario.DelayedDriver(t, "memory", 2*time.Millisecond),
}
// boot scenarios on deploy: journal ops sleep 2ms; map ops stay fast.
// Booting at all proves capability forwarding (system.New's atomicity
// gate asserts AtomicAppender/Transactional on the wrapper).
```

`DelayedDriver` wraps ANY registered base driver (import the engine package
first), registering under a process-unique name — repeated calls in one
test binary are safe. Vector/search/spatial/snapshot capabilities are
intentionally dropped: it is for stream-log chaos, not full-surface engine
tests.

```go
sub := systemscenario.SubscribeSSE[TaskView](t, ctx, sc, "task_views")
// ... Given / When acts (subscribe BEFORE the acts you want to see) ...
sub.Await(t, 5*time.Second, "renamed view", func(v TaskView) bool {
    return v.Title == "renamed"
})
```

`SubscribeSSE` serves the collection via `metaengine.ServeSSE` on an
in-process HTTP server and connects as the first client — an `Await`
passing means a browser EventSource on the same endpoint sees the value.

### 2.46 Schema Evolution — Named Upcast Ops, Declared Once (schema + system)

Event payloads evolve. The chain compiles named ops — `RenameType` for wire-name
changes, `RenameField`/`AddField`/`RemoveField` for shape moves, `Transform`
for the hand-written derivations — and applies them on EVERY read path;
stored events are never rewritten. Declare via `system.Schemas()` and both
`DomainConfig` inputs derive from one list:

```go
import (
    "github.com/larsartmann/go-cqrs-lite/schema/v4"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
)

decls, err := system.SchemaEvent[UserDeleted](
    system.SchemaEvent[UserCreated](system.Schemas(), "user.created", 2,
        schema.RenameField("user.created", 1, "name", "displayName")),
    "user.deleted", 1,
).Build()
if err != nil {
    return err
}

sys, err := system.New(ctx, system.DomainConfig{
    Schema:                decls.Declarations(),
    ProjectionTypeDecoder: decls.TypeDecoder(),
}, deployment)
```

`Event` is a package-level generic (`system.SchemaEvent`) rather than a
method because Go forbids type parameters on methods — the set rides as the
first argument, chaining inside-out.

Outside `system.New`, compile the same ops directly and decorate a journal
(the DiscordSync shape — note the field-map contract: nested maps arrive as
`map[string]any` regardless of encoding):

```go
import (
    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/schema/v4"
)

chain, err := schema.Compile(
    schema.RenameType("discord.attachment.migrated", events.AttachmentBackedUp),
    schema.Transform("discord.message.created", 1,
        func(fields map[string]any) (map[string]any, error) {
            if author, ok := fields["author"].(map[string]any); ok {
                author["kind"] = "human"
            }
            return fields, nil
        },
        schema.WithDecodePolicy(schema.PassthroughOnDecodeError)),
)
if err != nil {
    return err
}

journal := event.DecorateJournal(store, chain.SourceTransform())
// journal reads see CURRENT shapes: renamed types, upcasted payloads.
```

Decode-failure policy per op: `FailOnDecodeError` (default — drift an
operator must see), `PassthroughOnDecodeError` (best-effort journals), or
`DropOnDecodeError` (known garbage). Ops match on (event type, schema
version); each applied op stamps version+1, so upcasting is idempotent by
construction. `decider.WithSnapshotStateVersion[State]("1")` is the snapshot
twin: stamps saved snapshots with the state-shape version and discards
mismatches, rebuilding from the journal.

### 2.47 Bind a system Query to an HTTP endpoint — ETag, Server-Timing, safe errors (system + go-etag + httputil)

`system` is transport-agnostic by design, so binding a `Query[Q, R]` to a
route is app code — and it is exactly the spot where hand-rolled endpoints
reliably go wrong: errors leak (or a failure renders as `200` with a half-
written body), responses are never cacheable so every poll re-downloads the
world, nobody can tell which phase is slow, and `?limit=100000000` walks
straight into the planner. Copy the ~60-line helper below into your app once
(a `package httpx` next to your handlers); every query endpoint after that is
one `mux.Handle` line.

| Job                        | Library                  | What you get                                                                                                                      |
| -------------------------- | ------------------------ | --------------------------------------------------------------------------------------------------------------------------------- |
| Error → status + safe body | `go-error-family`        | `Family.HTTPStatus()` (Rejection→400, Conflict→409, Transient→503, …); `HTTPHandler` writes a body that never leaks the raw error |
| Cache validation           | `go-etag/server`         | strong content-hash `ETag`; `If-None-Match` → `304` and the body bytes are never re-sent                                          |
| Phase timing               | `httputil/server_timing` | `Server-Timing: query;dur=…` when the deployment opts in, visible in browser devtools                                             |
| Deterministic bytes        | `go-codec`               | stable encode → stable ETag; JSON or CBOR by constructor argument                                                                 |
| Panic containment          | `httputil`               | `Recovery` turns handler panics into logged `500`s — never a dropped connection                                                   |
| Body ceiling               | `httputil`               | `MaxBodySize` caps request bodies; the oversize read surfaces as `*http.MaxBytesError` → `413`                                    |
| Liveness/readiness         | `httputil`               | `HealthHandler` / `ReadyHandlerWithProbe` on `/health` and `/health/ready` (probe = `system.HealthCheck`: engines + projections)  |

Declare the query types, register the handler, bind the route:

```go
import (
    "context"
    "net/http"

    "github.com/larsartmann/go-codec"
    errorfamily "github.com/larsartmann/go-error-family"
    "github.com/larsartmann/go-cqrs-lite/query/v4"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
    "github.com/larsartmann/httputil"
)

type ListTasksQuery struct {
    Filter string
    Limit  int
}

func (ListTasksQuery) Type() query.Type { return "list_tasks" }

func decodeListTasks(r *http.Request) (ListTasksQuery, error) {
    limit := int(httputil.ParseUintQuery(r, "limit"))
    if limit == 0 {
        limit = 50
    }
    if limit > 200 {
        limit = 200 // hard ceiling: never let the client size the scan
    }
    return ListTasksQuery{Filter: r.URL.Query().Get("filter"), Limit: limit}, nil
}

domain := system.DomainConfig{
    Queries: func(sys *system.System) {
        err := system.RegisterQuery(sys, "list_tasks",
            func(ctx context.Context, q ListTasksQuery) ([]TaskView, error) {
                return taskReader.Scan(ctx) // metaengine.TypedReader[TaskView] (§2.27)
            })
        if err != nil {
            panic(err) // duplicate query name — a startup bug, not a runtime condition
        }
    },
}
_ = domain

mux.Handle("GET /tasks", errorfamily.HTTPHandler(
    Query[[]TaskView](sys, decodeListTasks, codec.JSONCodec{}),
))
```

`Query` is the helper below — shown unqualified here; in your app it lives in
`package httpx` and the call reads `httpx.Query[[]TaskView](...)`. The result
type parameter is explicit (nothing at the call site infers it — the same
reason `DispatchTyped` is a package-level function), while `Q` infers from
the decoder. The name passed to `RegisterQuery` must equal the `Type()` the
decoder returns (dispatch is by type). `TaskView`/`taskReader` come from the
metaengine read-model recipes (§2.27/§2.28). Decode errors flow through the
same pipeline: classify them (`errorfamily.WrapRejection` → 400) or pin an
explicit status with `WithHTTPStatus` for the `404`s and `422`s a family
default cannot express.

The helper itself — decode → dispatch → encode, with the ETag and timing
wiring done once and done right:

```go
package httpx

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "net/http"

    "github.com/larsartmann/go-codec"
    errorfamily "github.com/larsartmann/go-error-family"
    "github.com/larsartmann/go-cqrs-lite/query/v4"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
    etag "github.com/larsartmann/go-etag/server"
    "github.com/larsartmann/httputil/server_timing"
)

// Query binds a registered system query to net/http: decode the request into
// Q, dispatch through the system's query dispatcher, encode with c. Responses
// carry a strong content-hash ETag (If-None-Match → 304, body bytes never
// re-sent) and a Server-Timing "query" phase. Errors return to
// errorfamily.HTTPHandler, which maps family → status without leaking.
func Query[R any, Q query.Query](
    sys *system.System,
    decode func(r *http.Request) (Q, error),
    c codec.Codec,
) errorfamily.HandlerFunc {
    mediaType := "application/json"
    if c.Encoding() == codec.EncodingCBOR {
        mediaType = "application/cbor"
    }
    return func(w http.ResponseWriter, r *http.Request) error {
        q, err := decode(r)
        if err != nil {
            return err
        }

        stop := servertiming.ServerTimingFromContext(r.Context()).MeasureWithDesc(
            "query", "typed dispatch + deterministic encode",
        )
        data, tag, err := dispatchEncode[Q, R](r.Context(), sys, q, c)
        stop() // stop BEFORE any write: the header is injected at first Write
        if err != nil {
            return err
        }

        w.Header().Set("Content-Type", mediaType)
        w.Header().Set("ETag", tag.String())
        if etag.MatchesIfNoneMatch(tag, r.Header.Get("If-None-Match")) {
            w.WriteHeader(http.StatusNotModified)
            return nil
        }
        _, err = w.Write(data)
        return err
    }
}

func dispatchEncode[Q query.Query, R any](
    ctx context.Context,
    sys *system.System,
    q Q,
    c codec.Codec,
) ([]byte, etag.ETag, error) {
    result, err := system.DispatchQuery[Q, R](ctx, sys, q)
    if err != nil {
        return nil, etag.ETag{}, err
    }
    data, err := c.Encode(result)
    if err != nil {
        return nil, etag.ETag{}, err
    }
    sum := sha256.Sum256(data)
    return data, etag.NewETag(hex.EncodeToString(sum[:]), etag.Strong), nil
}
```

Three details that make the ETag correct rather than decorative: the tag is
computed over the encoded bytes, so any state change that alters the response
also invalidates the cache (no read-model cooperation needed — the cost is one
encode+hash per miss, and a hot dashlet can graduate to a revision- or
`AsOf`-derived tag later); the `ETag` header is set before the 304 branch, as
RFC 9110 requires a 304 to carry the tag; and `HEAD` is free — net/http
discards the body while the handler logic (and the 304) stays identical.
Serving JSON and CBOR as separate routes (next fence) needs no `Vary`; if you
instead negotiate the codec on ONE route, the response depends on `Accept` and
you MUST add `Vary: Accept` or the cached tag lies.

Same helper, second codec — a one-line difference:

```go
mux.Handle("GET /tasks.cbor", errorfamily.HTTPHandler(
    Query[[]TaskView](sys, decodeListTasks, codec.CBORCodec{}),
))
```

Assemble the server with one `httputil.Chain` (first middleware = outermost):
`Recovery` outermost so panics from ANY inner layer become 500s, the body
ceiling next, and timing behind a deployment predicate — timing headers are
a debugging affordance, not a default tax:

```go
import (
    "log/slog"
    "net/http"
    "time"

    "github.com/larsartmann/httputil"
    "github.com/larsartmann/httputil/server_timing"
)

timingEnabled := false // per deployment: flag, env, config — your call

handler := httputil.Chain(mux,
    httputil.Recovery(slog.Default()), // outermost: panic -> logged 500
    httputil.MaxBodySize(1<<20),       // 413 beyond 1 MiB (*http.MaxBytesError in decode)
    servertiming.ServerTimingMiddlewareWhen(func(*http.Request) bool { return timingEnabled }),
    httputil.Timeout(10*time.Second),
    httputil.SecurityHeaders(httputil.DefaultSecurityHeadersConfig()),
    httputil.Compression(httputil.DefaultCompressionConfig()),
    httputil.KeyedRateLimiterMiddleware(httputil.DefaultKeyedRateLimiterConfig()),
)
srv := &http.Server{Addr: ":8080", Handler: handler, ReadHeaderTimeout: 5 * time.Second}
```

`Compression` sets `Vary: Accept-Encoding`, so compressing AFTER the ETag
computation stays cache-correct (caches key on the Vary header, and the tag
identifies the uncompressed entity). `KeyedRateLimiterMiddleware` answers with
`429` + `Retry-After` per client before your query even dispatches. For
handlers you do not control, the buffered whole-mux variant
`etag.New(etag.DefaultETagConfig())` adds the same `304` semantics externally
— the helper above just does it without buffering.

Production posture: this section's runnable twin is `example/taskmanager`
(`http.go`/`httpx.go`/`setup.go`) — same `wrapHandler` chain, `GET /health`
and `/health/ready` from `httputil.HealthHandler`/`ReadyHandlerWithProbe(s.ready)`
where `ready` consults `system.HealthCheck` (engines that ping + projection
workers), a 413-mapping `decodeJSON` error path, and a drain order that shuts
the HTTP server down BEFORE stopping projections so in-flight requests' tail
events are still consumed. `hardening_test.go` pins all four behaviors.

The same seam grows an ops dashboard without new server work: `go-health`'s
`CheckFunc` is signature-identical to `system.HealthCheck`, so the probe
surface is one adapter line. Flip trigger for adopting `go-health-dashboard`
itself: the second consumer of health output (a status page, an alerting
feed) — until then the readiness probe above is all you need.

```go
import (
    "net/http"

    "github.com/larsartmann/go-health"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
)

// Fleet probe surface: per-check detail, timing, and pass/fail
// classification over the engines — rendered as JSON on /healthz with
// 200/503 semantics; go-health-dashboard renders the same payload.
probe := health.NewChecks(map[string]health.CheckFunc{
    "engines": sys.HealthCheck,
})
mux.Handle("GET /healthz", probe.ReadinessHandler())
```

Test the same query without HTTP via the system scenario harness (§2.43):
`WhenQuery` dispatches through the SAME dispatcher this endpoint binds.
HTMX rendering (partials, toasts, pagination UI) builds on the identical
dispatch core in cqrs-htmx's `app.Query`; live read-model push instead of
polling is `metaengine.ServeSSE` (§6.16 in advanced.md).

### 2.48 Publish a Self-Contained Architecture Reference (catalog/architecture)

The EventCatalog export (§2.9, §2.41) is an MDX tree for the Node CLI — great
for a hosted catalog, useless to someone who cannot reach it. When the reader is
a partner, an auditor, or the team acquiring you, render the SAME catalog as one
HTML file instead: a filterable, kind-tagged sidebar, a section per domain,
service, message, channel, data store, flow, entity, data product, agent,
decision, team, person and documentation page, every relationship as an in-file
link, message attributes with an example payload, a TypeScript type and the raw
schema, plus Ctrl/Cmd-K search and light/dark themes.

Styles and scripts are inlined (`assets/reference.css`, `assets/reference.js`),
so the file needs no server, no Node and no network: attach it to an email, keep
it with an audit, or `//go:embed` it and serve it from any route you already
have. The package imports only the standard library, so a service that never
serves HTML links nothing new by using it.

```go
import (
    "log"

    "github.com/larsartmann/go-cqrs-lite/catalog/v4"
    "github.com/larsartmann/go-cqrs-lite/catalog/v4/architecture"
)

reg := catalog.NewRegistry("Acme", "1.0.0")
reg.AddService(catalog.Service{ID: "orders-svc", Name: "Orders", Version: "1.0.0"})
reg.AddEvent("orders-svc", catalog.Message{
    ID: "order.placed", Name: "Order Placed", Version: "1.0.0",
    Direction: catalog.Sends,
    Summary:   "An order was placed.",
    Schema:    catalog.SchemaFromType[OrderPlaced](),
})

cat := reg.Build()

exp := architecture.NewExporter(
    architecture.WithTitle("Acme"),
    architecture.WithDescription("Acme's architecture."),
    architecture.WithCommand("catalog-export -architecture architecture.html"),
)

// In-process bytes: embed them, serve them, or write them next to the MDX tree.
html, exportErr := exp.Export(cat)
if exportErr != nil {
    log.Fatal(exportErr)
}

_ = html
_ = exp.ExportFile(cat, "architecture.html")
```

`WithGeneratedAt(t)` pins the timestamp for byte-reproducible output (CI
diffing), and `WithLogo(url)` adds a brand mark — only `http(s):` and
`data:image/` URLs are rendered, and every catalog string, badge color and
external URL is escaped or allow-listed on the way in, because the file is meant
to be handed to people outside the team.

### 2.49 Pin Your Engine's Stored Bytes (sqliteengine / pebbleengine / bboltengine / badgerengine)

Round-trip tests cannot see a PERSISTED-FORM regression: a writer that switches
a plain string to a quoted JSON string, re-marshals through a different codec,
or encodes a batch per row still reads back the same Go value. The cure is a
stored-bytes pin — write one value through the public engine surface, read the
RAW row back through the engine's own storage handle, and compare against a
LITERAL byte expectation (deliberately not derived from the encoder, so an
encoder that agrees with itself is still caught). The sqlite shape:

```go
import (
    "context"
    "database/sql"
    "strings"
    "testing"

    _ "modernc.org/sqlite"

    sqliteengine "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4"
    metaengine "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

type pinValue struct {
    Title string `json:"title"`
    N     int    `json:"n"`
}

func TestMyEngineStoresLiteralJSON(t *testing.T) {
    name := strings.NewReplacer("/", "_").Replace(t.Name())

    db, err := sql.Open("sqlite", "file:"+name+"?mode=memory&cache=shared")
    if err != nil {
        t.Fatalf("open sqlite: %v", err)
    }
    db.SetMaxOpenConns(1)
    t.Cleanup(func() { _ = db.Close() })

    eng, err := sqliteengine.NewSQLiteEngine(db)
    if err != nil {
        t.Fatalf("NewSQLiteEngine: %v", err)
    }
    t.Cleanup(func() { _ = eng.Close() })

    ctx := context.Background()
    base := eng.(metaengine.MapBackend)
    if err := base.MapSet(ctx, "pin-map", "k1", pinValue{Title: "pin", N: 7}); err != nil {
        t.Fatalf("MapSet: %v", err)
    }

    var key, value string
    if err := db.QueryRowContext(ctx,
        `SELECT key, value FROM meta_map WHERE collection = ?`, "pin-map",
    ).Scan(&key, &value); err != nil {
        t.Fatalf("query map row: %v", err)
    }

    if key != "k1" || value != `{"title":"pin","n":7}` {
        t.Errorf("stored bytes drifted: key=%q value=%q", key, value)
    }
}
```

The LSM twins use the same skeleton with the engine's raw handle instead of a
SQL query: `pebbleengine` reads through `RawValueReader.GetRawValue`, and
`bboltengine`/`badgerengine` open a transaction on the handle returned by
`FromDB` and read the bucket/key the engine wrote (the `keycodec` key layout is
the on-disk contract being pinned). Live examples to copy:
`sqliteengine/stored_bytes_pin_test.go`,
`sqliteengine/stored_bytes_write_paths_pin_test.go` (planned tables + MapUpdate
re-encode), and `stored_bytes_pin_test.go` in `pebbleengine`, `bboltengine`,
`badgerengine`. Give every new write path its own pin the session it lands, and
mutation-proof the pin (temporarily re-encode through a wrapper struct — the
pin must go red — then restore byte-identical), or the pin documents intent
without enforcing it.

### 2.50 Per-Group Caps — keep the newest N rows PER owner (`WithCapPerGroup`, ADR-0164)

`WithCap` bounds a WHOLE collection. Retention rules that are per KEY GROUP
(per-owner quotas, per-tenant windows) declare `WithCapPerGroup(groupCol,
perGroupRows)` on top of the same query: WithCap's order-by column picks the
newest rows WITHIN each group, WithCap's maxRows stays the collection-global
ceiling, and the two compose (one owner's flood never evicts another owner's
rows):

```go
transcripts := metaengine.Query[struct{}, TranscriptView]("call_transcripts",
	metaengine.OnRecord(TranscriptRecorded{}, func(_ record.Record, e TranscriptRecorded) (string, TranscriptView) {
		return e.ID, TranscriptView{ID: e.ID, Owner: e.Owner, StartedAt: e.StartedAt}
	}),
	// each caller keeps their newest 5000 transcripts; the collection
	// never exceeds 50_000 rows total.
	metaengine.WithCap(50_000, "StartedAt"),
	metaengine.WithCapPerGroup("Owner", 5000),
)

store, err := metaengine.Plan([]metaengine.Engine{eng}, transcripts)
if err != nil {
	return err
}

// After a batch append or on a timer — grouped pass and global pass in one
// call (or trim ONLY the grouped bound with store.EnforceCapGrouped(ctx,
// "call_transcripts")):
removed, err := store.EnforceCaps(ctx)
```

Rules the declaration must satisfy (rejected at `Plan` time): a `WithCap`
base on the same query, a Map projection whose result type carries both the
query's key type and a field matching `groupCol` (field name or json tag,
case-insensitive), and plain-identifier column names (they flow into engine
SQL). Engines implementing `metaengine.CapGroupTrimmer` (sqlite/turso) trim
every group in ONE window-function `DELETE ... RETURNING key` — deleted keys
notify live SSE subscribers; every other engine (and cell-versioned engines,
whose history a bulk delete would bypass) falls back to the store's portable
Go scan with identical observable behavior. The replay caveat of §Bounded
collections carries over: reset + replay restores full rows, so re-run
`EnforceCaps` after a rebuild.

### 2.51 The Deployment Ladder — same preset from Go, CUE, or NixOS (`system.Standard`, ADR-0165)

Declare engines ONLY; `Standard` fills the canonical three-instance topology:
source-of-truth + queries (the query audit log — a named concern that can
later move to its own engine by changing one name) on the WAL engine
(`"primary"` when declared, else the alphabetically first), projections
pooled over EVERY declared engine.

```go
// Engines only: the operator's entire storage declaration. Standard fills
// the instance triple; a config that already declares Instances passes
// through unchanged, and one with no Engines falls back to in-memory with
// the sot.implicit_memory advisory.
deploy := system.Standard(system.DeploymentConfig{
	Engines: map[string]system.EngineConfig{
		"primary": {Driver: "sqlite", DSN: "file:notes.db"},
	},
})

fmt.Println(len(deploy.Instances)) // 3: source-of-truth, queries, projections

sys, err := system.New(ctx, domain, deploy)
```

The same preset exists in two operator-facing twins:

**CUE** (`system/config.cue`, no runtime CUE dependency — render with
`cue eval -e standard --out json system/config.cue your-deployment.cue`):

```cue
package cqrs

standard: engines: primary: {driver: "sqlite", dsn: "file:notes.db"}
```

**NixOS** (`nixosModules.cqrs` from the repo flake — renders
`/etc/cqrs/demo/deployment.json`, auto-provisions postgres (peer-auth over
`/run/postgresql` via a pg_ident map — no passwords anywhere) and sqlite
files under `/var/lib/cqrs/<name>/`, and exports
`cqrs.lib.hardenedService "<name>"` as the systemd fragment):

```nix
cqrs.deployments.demo.engines.primary.driver = "postgres";
```

Every rung loads back through `system.LoadConfig` (the NixOS module exports
`CQRS_DEPLOYMENT_CONFIG` pointing at its rendered JSON), and all three twins
are pinned to one shared instance-triple fixture
(`system/testdata/standard-instance-triple.json`) asserted by the Go suite,
the `#check-cue-config` gate, and the `cqrs-nixos-eval` flake check — they
cannot drift apart. Runnable whole app: `example/standard-topology`.

### 2.52 Search: fields declared once, one call (`search/v4`)

A search box is not a `strings.Contains` loop. Declare the searchable fields
of a record type once, with weights, and call `Index.Search`. The same call
serves substring, full-text, vector and hybrid search; `Result.Via` says which
kind ran. An operator who configures an embedder turns semantic search on
without a line of product code changing (ADR-0169).

```go
type Note struct {
	ID    string
	Title string
	Body  string
}

notes := search.Slice[Note]{ // a Source over records in memory
	Items:    allNotes,
	Identify: func(n Note) string { return n.ID },
}

notesIndex, err := search.New(search.Spec[Note]{
	Fields: []search.Field[Note]{
		{Name: "title", Weight: 1.0, Value: func(n Note) string { return n.Title }},
		{Name: "body", Weight: 0.2, Value: func(n Note) string { return n.Body }},
	},
	Keys: []string{"status"}, // status:open is the product's token, never searched as text
}, search.NoEngine(), notes) // no engine: the lexical scan
if err != nil {
	return err
}

result, err := notesIndex.Search(ctx, search.Request{
	Query:   r.URL.Query().Get("q"), // "" is the unfiltered list, never an error
	Filters: r.URL.Query(),
})
if err != nil {
	return err
}
fmt.Println(result.Via, result.TotalCount, result.Truncated, result.Degraded)
for _, hit := range result.Data {
	fmt.Println(hit.ID, hit.Score, hit.Snippet) // Snippet is []search.Segment: data, never HTML
}
```

What the contract holds:

- **The ladder.** `ModeAuto` (the zero value) picks the best kind the
  deployment offers: scan, full-text, vector, hybrid. `Via` reports it. An
  explicit `ModeFullText`, `ModeVector` or `ModeHybrid` is strict: it errors
  with `search.ErrModeUnavailable` instead of stepping down, so a test cannot
  pass on lexical results when it meant the semantic path.
- **One ranking rule.** every term must match; exact beats word prefix beats
  substring; each times the field weight. The same rule runs in the browser
  (`search.BuildStaticIndex` writes compact JSON for the client matcher).
- **Operators supply embeddings.** `search.NoEngine()` and a nil embedder
  mean lexical only, a complete product. Nothing leaves the machine.
- **SQL is not hand-escaped.** `search.LikePattern` and `search.FTS5Query`
  exist for stores that are not engines yet.

Deprecated path: `kv.OpLike` with a hand-built `%needle%` pattern
(readmodels, SQL-backed views). It escapes nothing, folds case for ASCII only
and ranks nothing. Move to `search/v4`.

### 2.53 The Query Audit Trail — record every read, read it by user (system + query)

`system.New` builds a durable query store on every deployment with a
source-of-truth, and `system.Standard` gives it a dedicated `queries`
instance. Nothing writes to it until the consumer says so: one
`DomainConfig` field installs the native `query.AuditMiddleware` as the
outermost query middleware, before `Queries` adds any, so a query is
recorded even when domain middleware rejects it. Off by default, because
recording adds a durable write to every read. `query.AuditMetadata` keeps the
type, request ID, time, and the metadata a transport stamped (user, actor,
device key, correlation); `query.AuditFull` also keeps what was asked.

```go
package main

import (
	"context"
	"fmt"

	"github.com/larsartmann/go-cqrs-lite/id/v4"
	_ "github.com/larsartmann/go-cqrs-lite/metaengine/sqliteengine/v4"
	"github.com/larsartmann/go-cqrs-lite/query/v4"
	"github.com/larsartmann/go-cqrs-lite/system/v4"
)

func main() {
	ctx := context.Background()

	sys, err := system.New(ctx,
		system.DomainConfig{
			// One line turns the query log into a written one.
			QueryAudit: query.AuditMetadata, // query.AuditFull also keeps what was asked
			Queries: func(sys *system.System) {
				_ = sys.QueryDispatcher().Register("catalog.search", func(context.Context, query.Query) (any, error) {
					return 7, nil
				})
			},
		},
		system.Standard(system.DeploymentConfig{
			Engines: map[string]system.EngineConfig{
				"primary": {Driver: "sqlite", DSN: "file:catalog.db"},
			},
		}))
	if err != nil {
		panic(err)
	}

	defer sys.Close()

	user := id.NewUserID()

	search, err := query.New("catalog.search",
		query.WithUserID(user),
		query.WithClientID(id.NewClientID()), // the browser's device key
	)
	if err != nil {
		panic(err)
	}

	if _, err := sys.QueryDispatcher().Dispatch(ctx, search); err != nil {
		panic(err)
	}

	// "What did this user read?" — journal order, one scan of the query log.
	journal, ok := sys.QueryStore().(query.QueryJournal)
	if !ok {
		panic("the system's query store cannot list its trail")
	}

	theirs, err := query.ForUser(ctx, journal, user)
	if err != nil {
		panic(err)
	}

	for _, record := range theirs {
		fmt.Println(record.Type(), record.ReceivedAt(), record.Metadata().UserID)
	}
}
```

`query.ForActor(ctx, journal, actorID)` is the actor-side twin (in `core/v5`
it takes the structural `record.Actor`). Both cost one scan of the query log
(about 20 µs per record on SQLite, measured 2026-11-26); a query log that
outgrows tens of thousands of records should move to subject-keyed streams.

Audit records are not events and not domain data, so they expire on their
own schedule: `sys.TrimQueryLogBefore(ctx, cutoff)` cuts the query audit log
by age and `sys.TrimCommandLogBefore` the command audit log behind
`sys.CommandStore()`; each returns the number of records removed. Both need
an engine with a sweeper (the SQLite and Turso engines). On any other engine,
and on a deployment without that store, the error matches
`system.ErrTrimUnavailable` and nothing is removed. The SQLite typed WAL
stamps each audit row with the record's `received_at` since 2026-11-26 (rows
written before stay unswept):

```go
// Cut both audit logs to a 30 day window.
cutoff := time.Now().Add(-30 * 24 * time.Hour)

queries, err := sys.TrimQueryLogBefore(ctx, cutoff)
if err != nil {
	return err
}

commands, err := sys.TrimCommandLogBefore(ctx, cutoff)
if err != nil {
	return err
}

_ = queries
_ = commands
```

Pinned by `system/v4/trim_audit_test.go`: a sweep removes only the records
older than the cutoff, each log only its own, and an engine without a
sweeper (the memory engine) keeps every record and names the class.
