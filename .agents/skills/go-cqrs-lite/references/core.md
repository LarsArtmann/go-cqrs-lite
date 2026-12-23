## Core Guide — mental model, module selection, conventions, cheat sheet

> Read this first. It holds the decision-making material you need on every task: the mental model, the module decision matrix, the non-negotiable conventions, the anti-patterns, and the API cheat sheet. For long copy-paste recipes, jump to [`recipes.md`](recipes.md); for read-model patterns see [`readmodels.md`](readmodels.md); for pitfalls see [`faq.md`](faq.md).

> **Hard rule (ADR-0123): NEW apps build on `system` + `metaengine` only.**
> `system.New(ctx, DomainConfig, DeploymentConfig)` is the single composition
> root; `metaengine.Store` + `Query[Q,R]` own projections and read models. The
> low-level modules (`event`, `command`, `decider`, `storage`, `stack`, `kv`)
> and the v1 read-model tiers are legacy/migration-only and are removed in v5.
> If you find yourself hand-wiring them for new code, stop and redirect to the
> composition root. Canonical v5-removal list:
> [FAQ — "Will the v5 cut break my imports?"](faq.md#will-the-v5-cut-break-my-imports-what-is-going-away).

> **Contents** — jump to the section you need:
>
> - [§0 Mental Model](#0-mental-model-read-this-first) — library, not framework; what composes into what
> - [§1 Module Decision Matrix](#1-module-decision-matrix--i-want-to) — "I want to…" → which modules
> - [§3 Critical Conventions](#3-critical-conventions-ai-gets-these-wrong) — the non-negotiables
> - [§4 Anti-Patterns to Avoid](#4-anti-patterns-to-avoid)
> - [§7 Testing Patterns](#7-testing-patterns)
> - [§8 Dependency Layering](#8-dependency-layering-module-graph) — the module graph
> - [§9 Examples in the Repo](#9-examples-in-the-repo)
> - [§10 Where to Find More](#10-where-to-find-more)
> - [§11 Quick API Cheat Sheet](#11-quick-api-cheat-sheet)
> - [About This Skill](#about-this-skill)

---

## 0. Mental Model (read this first)

go-cqrs-lite is a **library, not a framework**. You import only the modules you need and compose them. There is no `app.Init()`, no magic wiring, no imposed transport, broker, or SQL driver.

The core loop is:

```
Command → Dispatcher → Handler → Decider (load state → fold → decide → save events → publish)
                                                 ↓
                                      Event Store + Event Bus
                                                 ↓
                                      Projection → Read Model
                                                 ↓
Query   → Dispatcher → Handler → Read Model
```

**Three orthogonal axes you compose independently:**

| Axis              | Question                                    | Modules                                                                                               |
| ----------------- | ------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| **Write model**   | How do I decide + persist changes?          | `event`, `command`, `decider`, `id`                                                                   |
| **Read model**    | How do I build queryable state from events? | `metaengine` Store + `projectionadapter` (v5 path); `stack.Materialize` + `kv` (deprecated, v5)       |
| **Storage**       | Where do events/snapshots/checkpoints live? | `storage/memory`, `storage`, `storage/pebble`, `storage/turso`, `kv` (stack presets deprecated, v5)   |
| **Cross-cutting** | Security, evolution, observability, docs    | `signing`, `encryption`, `schema`, `middleware`, `otel`, `catalog` (delivery: `watermill/`, `go-sse`) |

You do NOT need all of them. Start with the 60-second quickstart below, then use §1 to pick modules.

### 60-second quickstart — "Hello CQRS" (composition root: `system.New`)

**Default path: `system/v4`.** You declare Commands + Events + Queries and their folds;
the operator picks engines in ONE place (`DeploymentConfig`). This is the complete loop
from `example/getting-started/main.go` (runnable; SQLite via one line):

```go
import (
    "github.com/larsartmann/go-cqrs-lite/event/v4"
    "github.com/larsartmann/go-cqrs-lite/record/v4"
)

// 1. Define your domain (pure functions, no framework coupling)
type CounterState struct{ Value int }
type Incremented struct{ Amount int }

func apply(s CounterState, evt event.Event) (CounterState, error) {
    p, _ := event.DecodePayloadAuto[Incremented](evt)
    s.Value += p.Amount
    return s, nil
}

// CounterRow is ONE ABSOLUTE row per counter.incremented event: the amount
// that ONE event added (Value), tagged with the counter it belongs to
// (Counter, the stream ID). Keyed by the event's record ID, it is never a
// running total, so a replayed event rewrites its row instead of adding its
// amount twice (rule C045).
type CounterRow struct {
    Counter string `json:"counter"`
    Value   int    `json:"value"`
}

type counterLookup struct{} // query-input type; reads go through GroupedSum

// 2. Declare the read model as folds over events (metaengine Map query)
query := metaengine.Query[counterLookup, CounterRow]("counter_increments",
    metaengine.OnRecordTyped("counter.incremented",
        projectionadapter.EventWithID[Incremented]{},
        func(r record.Record, e projectionadapter.EventWithID[Incremented]) (string, CounterRow) {
            return r.ID, CounterRow{Counter: e.ID, Value: e.Payload.Amount}
        }),
)
decoder := projectionadapter.NewTypeDecoder(
    projectionadapter.Register("counter.incremented", Incremented{}))

// 3. Wire the composition root — engines are a DEPLOYMENT decision.
//    Blank-import every driver you might deploy (here: sqlite) — they
//    self-register via init(); a missing import fails with "unknown driver".
deployment := system.DeploymentConfig{
    Engines: map[string]system.EngineConfig{"primary": {Driver: "memory"}}, // or {Driver: "sqlite", DSN: "app.db"}
    Instances: []system.InstanceConfig{
        {Role: system.RoleSourceOfTruth, Engine: "primary"},
        {Role: system.RoleProjections, Engine: "primary"},
    },
}
domain := system.DomainConfig{
    Commands: func(sys *system.System) {
        _ = system.RegisterDecider(sys, "Counter", decider.Decider[CounterState]{Initial: CounterState{}, Apply: apply})
        _ = system.RegisterCommand[IncrementCmd, CounterState](sys, "counter.increment",
            func(ctx context.Context, cmd IncrementCmd) system.Op[CounterState] {
                return system.Execute(ctx, cmd.StreamID(), "Counter",
                    func(_ CounterState, v event.Version) ([]event.Event, error) {
                        evt, _ := event.New("counter.incremented", cmd.StreamID(), "Counter", v.Increment(), Incremented{Amount: 5})
                        return []event.Event{evt}, nil
                    })
            })
    },
    Projections:           []system.ProjectionDeclaration{system.RawQuery(query)},
    ProjectionTypeDecoder: decoder,
}
sys, err := system.New(ctx, domain, deployment)
defer sys.Close()

// 4. Start the system (projection host + timers), execute commands
_ = sys.Start(ctx)
_ = sys.CommandDispatcher().Dispatch(ctx, cmd)

// 5. Query the read model (grouped sum over the absolute rows; the total is
// derived, never stored, so a replay cannot inflate it)
reader := metaengine.NewReader[CounterRow](sys.MetaEngine(), "counter_increments")
sums, _ := reader.GroupedSum(ctx, "value", "counter", metaengine.WithLimit(0))
value, found := sums[counterID.Get()] // 10 after +5, +3, +2
```

`sys.Start(ctx)` is the canonical one-call lifecycle: it starts the projection
host and the timers, returns `system.ErrAlreadyStarted` on a second call, and
belongs BEFORE the first command dispatch. `sys.ProjectionHost().Start(ctx)`
remains the narrow seam for starting only the host.

**The registration line is derivable.** `system.RegisterCommand` above is the
hand-written form. Mark the command struct with `//cqrs:command
counter.increment` and `cqrs-gen` derives the equivalent registration, a typed
constructor for a command that embeds `command.BasicCommand`, and with
`--catalog` the AsyncAPI/OpenAPI message list, all in one `cqrs_gen.go` per
package ([advanced.md](advanced.md) §6.7); `example/goal-shaped-app` is the
worked example.

NOTE: `system.RawQuery` means hand-declared, NOT raw SQL — the wrapped
`metaengine.QueryDecl` still plans and executes through metaengine engines.
Keeping a second satellite persistence path beside the system (sqlc,
`database/sql`, a SQL driver) violates the all-durable-I/O-through-metaengine
rule (ADR-0142); cqrs-lint flags that mix as E023 `satellite-owned-sql`.

**The domain code never changes when the operator swaps engines** — memory → sqlite →
postgres → pebble is one `EngineConfig` line plus the driver's blank import. This is the
library's north star: **developers declare Commands + Events + Queries and their
relationships (folds, projections, coeffects); where data lives is an operator,
deployment-time decision** (`DeploymentConfig`, engines, buses, durability, layout
priorities — in Go or `cqrs.yaml`). The deprecated `stack.New` presets still compile
until v5 but are NOT the recommended
surface; see [faq.md](faq.md) "stack vs system". For framework-style lifecycle
(health/DLQ/metrics managed for you), see the go-appkit `cqrs` EventService recipe in
[recipes.md](recipes.md).

### The Goal in 5 minutes — `example/goal-shaped-app`

The story above as one runnable app, shaped like the north-star sentence:
`domain.go` is plain Go structs (commands, events, view) with zero engine, schema,
registration, or limit knowledge; `app.go` declares ONE Evolution — folds by naming
convention, not a single closure — plus two read shapes that inherit them by result
type; `main.go` composes from the operator's `cqrs.yaml`. Swapping sqlite → postgres
is a config edit or one `CQRS_ENGINES__PRIMARY__DRIVER` env override (both drivers
ship as blank imports and self-register); afterwards `ExplainPlan()` and `Doctor()`
name every engine placement the planner made — the README walks the real output.

```go
// the developer surface beyond the structs: folds declared ONCE, zero closures
// (system v4.9 fluent chain — On is the method form of OnEvolution for
// convention events; explicit fold closures still use OnEvolution)
tasks := system.Evolve[TaskView]("tasks").
	On("task.created", TaskCreated{}).
	On("task.updated", TaskUpdated{}).
	On("task.deleted", TaskDeleted{}).
	Done()

// two read shapes inherit the folds by result type — no per-projection fold code
lookup := system.Lookup[TaskView]("tasks").Done()
openTasks := system.QuerySet[TaskView]("open_tasks").Filterable("status").Done()
```

Run it from `example/goal-shaped-app` with `GOWORK=off go run .`; tests pin the
end-to-end story, the tombstone, the config-only engine swap, and the loud failure
on a typo'd driver.

---

## 1. Module Decision Matrix — "I want to…"

| If you want to…                                                                        | Use                                                                                                                                                          | See recipe          |
| -------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------- |
| Create/store/load events                                                               | `event`                                                                                                                                                      | recipes §2.1        |
| Dispatch type-safe commands                                                            | `command`                                                                                                                                                    | recipes §2.1        |
| Run an event-sourced stream                                                            | `decider`                                                                                                                                                    | recipes §2.1        |
| Generate unique, type-safe IDs                                                         | `id`                                                                                                                                                         | recipes §2.1        |
| Typed event metadata (tracing, custom data)                                            | `metadata`                                                                                                                                                   | —                   |
| Encode payloads as JSON/CBOR                                                           | `codec`                                                                                                                                                      | recipes §2.1        |
| Build a read model from events                                                         | `metaengine` Store + `projectionadapter` (v5 path); `stack.Materialize` legacy (see tier table below)                                                        | readmodels §2.3     |
| Multi-table projection (composite keys, junctions)                                     | `metaengine` planned tables / `LayoutPlanApplier` (v5 path); `storage.RelationalProjection` legacy                                                           | readmodels §2.3     |
| Dispatch type-safe queries                                                             | `query`                                                                                                                                                      | readmodels §2.3     |
| List all streams + their status                                                        | `listing`                                                                                                                                                    | advanced §6.3       |
| Persist to PostgreSQL / SQLite / MySQL                                                 | `storage`                                                                                                                                                    | recipes §2.2        |
| Persist to embedded PebbleDB                                                           | `storage/pebble`                                                                                                                                             | recipes §2.2        |
| Offline-first sync via Turso Database                                                  | `storage/turso`                                                                                                                                              | advanced §6.5       |
| Generic key-value abstraction                                                          | `kv`                                                                                                                                                         | advanced §6.6       |
| Snapshot streams for speed                                                             | `snapshot`                                                                                                                                                   | recipes §2.4        |
| Evolve event schemas over time                                                         | `schema`                                                                                                                                                     | recipes §2.5        |
| Upcast events during projection replay                                                 | `schema` (`UpcastSourceTransform` + `event.DecorateJournal`)                                                                                                 | advanced §6.9       |
| Make event streams tamper-proof                                                        | `signing`                                                                                                                                                    | recipes §2.6        |
| Encrypt confidential payloads                                                          | `encryption`                                                                                                                                                 | recipes §2.7        |
| Add logging/retry/recovery/circuit-breaker                                             | `middleware`                                                                                                                                                 | recipes §2.8        |
| Deduplicate commands on retry (idempotency)                                            | `(*system.System).Dedup()` over `metaengine.DedupStore` (standalone: `go-idempotency`) + `middleware`; schedule `DedupSweep` — retention is the CALLER's job | recipes §2.8, §2.43 |
| Add OpenTelemetry tracing/metrics                                                      | `otel` + `middleware`                                                                                                                                        | recipes §2.8        |
| Auto-generate AsyncAPI/OpenAPI/EventCatalog/D2 docs                                    | `catalog`                                                                                                                                                    | recipes §2.9        |
| Soft-delete streams without data loss                                                  | `listing` (event-type detection, ADR-0114)                                                                                                                   | advanced §6.1       |
| Derive wiring for marked messages                                                      | `cmd/cqrs-gen`                                                                                                                                               | advanced §6.7       |
| Publish events to Watermill router                                                     | `watermill`                                                                                                                                                  | advanced §6.4       |
| Dispatch commands/queries remotely (DELETED 2026-10-17 — wire vocabulary died with it) | ~~`transport/grpc`~~ (ADR-0127; use `watermill/` for broker delivery)                                                                                        | advanced §6.8       |
| Verify doc code references compile                                                     | `cmd/doc-check`                                                                                                                                              | modules §5          |
| In-memory command bus (typed pub/sub)                                                  | `command` (`NewMemoryBus`)                                                                                                                                   | recipes §2.1        |
| In-memory implementations for tests/dev                                                | `memory`                                                                                                                                                     | recipes §2.1        |
| One-call infrastructure wiring (Bundle presets)                                        | `stack/memory`, `stack/sqlite`, `stack/pebble`, `stack/postgres`, `stack/mysql`, `stack/turso` _(all deprecated, removed in v5 — ADR-0123)_                  | recipes §2.0        |
| Typed read-model store over KV backend                                                 | `kv.TypedStore`                                                                                                                                              | recipes §2.0        |
| Cache decorator for read models                                                        | `kv.Cache`                                                                                                                                                   | recipes §2.0        |
| Run projections with crash-restart + checkpoint + DLQ                                  | `projectionhost`                                                                                                                                             | advanced §6.9       |
| Test deciders/projections with Given/When/Then                                         | `scenario`                                                                                                                                                   | advanced §6.10      |
| Schedule delayed commands / durable deadlines                                          | `scheduling`                                                                                                                                                 | advanced §6.11      |
| Dead-letter failed dispatches (retry exhaustion)                                       | `middleware` (DLQ)                                                                                                                                           | recipes §2.8        |
| Cost-based query planner (11 planner ADTs, O(1) aggregates)                            | `metaengine` (`Plan`/`Store`; via `system` for full lifecycle)                                                                                               | recipes §2.10       |
| Survivable read models across restart (volatile vs persistent engine)                  | `metaengine` (`EngineProfile.Persistence`, ADR-0098)                                                                                                         | modules §5          |
| Derive commands reactively from events                                                 | `deriver`                                                                                                                                                    | advanced §6.12      |
| Build graph/traversal read models (nodes + edges)                                      | `graph`                                                                                                                                                      | advanced §6.13      |
| Expose CQRS metrics via Prometheus `/metrics`                                          | `prometheus`                                                                                                                                                 | advanced §6.14      |
| Stream events to browsers via SSE                                                      | `go-sse` over the journal/bus, or `metaengine.ServeSSE` for projected values (the former `transport/http.SSEBroker` was deleted 2026-10-17)                  | advanced §6.15      |
| Replay events to reconnecting clients (catch-up)                                       | `watermill` (`CatchUpSubscriber`) with a checkpoint store, or `go-sse` `Last-Event-ID` over the journal                                                      | advanced §6.15      |
| Pull-based event backfill (REST endpoint)                                              | compose a `net/http` handler over `event.SeekableJournal` (the deleted `transport/http.BackfillHandler` is no longer importable)                             | advanced §6.15      |
| Capture execution trace on slow/error operations                                       | `flightrecorder` + `middleware`                                                                                                                              | recipes §2.18       |

> **recipes §2, modules §5, advanced §6** live in the on-demand `references/` files. This is the progressive-disclosure design — this file holds the decision material needed on every trigger; the references hold long copy-paste recipes loaded only when needed.

### Which projection tier?

**Three tiers** — pick by read-access pattern, not by preference:

> **v5 deprecation notice (ADR-0123):** all three v1 tiers below and the
> `stack/*` presets are **deprecated and removed in v5** — new code should
> prefer the `metaengine` Store + `projectionadapter` / `system` composition
> root. They remain fully functional through v4.x. Canonical v5-removal list:
> [FAQ — "Will the v5 cut break my imports?"](faq.md#will-the-v5-cut-break-my-imports-what-is-going-away).

| Tier            | Module                                                  | One event writes…       | Use when                                                                            | Do NOT use for                                           |
| --------------- | ------------------------------------------------------- | ----------------------- | ----------------------------------------------------------------------------------- | -------------------------------------------------------- |
| **Document/KV** | `stack.Materialize` + `kv.ViewStore` _(deprecated, v5)_ | one record, one table   | single-entity lookups, CRUD reads, simple WHERE/ORDER BY on columns                 | composite keys, multi-table writes, OR conditions, JOINs |
| **Relational**  | `storage.RelationalProjection` _(deprecated, v5)_       | several tables (atomic) | composite primary keys, junction tables, multi-table denormalization, complex WHERE | variable-depth traversal                                 |
| **Graph**       | `graph.GraphProjection` _(deprecated, v5)_              | nodes + edges           | N-hop traversal, adjacency, path-finding, causation DAGs                            | simple CRUD (overkill)                                   |

`SQLViewStore` is the document tier **with queryable SQL columns** — still one record per event, single-column primary key. The tiers exist because no single tier serves all read patterns well. **For new code, do not pick a tier at all:** declare `metaengine` queries/folds (`AutoCRUDByConvention`, `BuildLayoutPlanFromType`) and let the planner choose; the v1 tiers above are migration inputs, not recommendations (ADR-0123).

---

## 3. Critical Conventions (AI gets these wrong)

These are **non-negotiable** rules. Violating them breaks the library's contracts.

- Projection folds are replay-idempotent: return an absolute value (one row per entity or per event, keyed by a stable ID) and read aggregates back with `GroupedCount`/`GroupedSum`; never return `metaengine.Delta`/`metaengine.Append` or mutate the previous state (rule C045).
- **Write paths decide from journal truth.** A request handler must not guard a command with a projection read (an existence or uniqueness check on a read model): a projection is eventually consistent, so the guard passes on stale state. The check belongs in the decider, which folds the journal. Rule E024 reports such a guard; rule E025 reports a command that carries a projection snapshot (send the intent, not the snapshot: a narrow command with only the fields the caller changes).
- **A multi-command rule is an application process.** When one request runs create, then update, then link, the sequence belongs in an application process (a method on `system.System`) that an HTTP handler, a CLI and a job can all call. A handler that dispatches two or more commands on one request path keeps the rule in the delivery layer (rule E026); for a multi-step rule across requests prefer a saga (a deriver).
- **A capped read names its order.** `system.Find` with `system.Limit` but without `system.OrderBy` returns an arbitrary subset of the collection (rule P016). A `system.Find` without `system.Limit`, `system.Unlimited` or `system.Exact` silently truncates at the default bound of 100 rows (rule F031).
- **A replay guard is durable.** An in-memory seen-keys set is lost on restart and is not shared between replicas. Claim the key durably before the write, with `metaengine.DedupCheckAndRecord` over an engine collection, or with the `CheckAndRecord` store of the external go-idempotency module (rule C046).
- **A declared sort is applied by a read.** `metaengine.SortOnField` and `metaengine.FilterOnField` on a `metaengine.Query` pay off only when a read applies them: `system.OrderBy` or `system.Where` on the `system.Find`, or `metaengine.WithSort` or `metaengine.WithFilter` on the typed reader (`metaengine.TypedReader`). A declaration no read applies is dead configuration (rule F034).

### 3.0 Non-negotiable defaults (owner policy, 2026-11-28)

**The default is the best architecture this library offers. A deployment that falls back to less does so explicitly, with a reason the owner has accepted.** "It is only a local tool" is not a reason. This section outranks every shortcut suggested later in this file.

Five reasons are refused. Each was found written into fleet `.cqrs-lint.json` files by earlier sessions, and the owner rejected all five:

| Refused reason                                                   | What is true instead                                                                                            |
| ---------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| "localhost", "local-only", "behind loopback"                     | Not an argument against signing or encryption                                                                   |
| "single-user", "single-operator", "single-process"               | Not an argument either                                                                                          |
| "protected by full-disk encryption (LUKS, FDE)"                  | No deployment has it. Never assume it                                                                           |
| "every event is schema v1, upcasters come with the first change" | Declare schemas from day one (3.9b). An undeclared event type is a gap the next agent overwrites                |
| "dispatch is synchronous, nothing is redelivered"                | That is a gap to close, not a reason. Durable, at-least-once dispatch with idempotency is the default direction |

The defaults and where they stand today:

| Default                                                                                | Today                                                                                                                                              | What to do now                                                                                                                                                                                                                                                                                                                             |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Durable, at-least-once command dispatch with idempotency                               | The pieces exist (`queue/`, `commandlifecycle/`, `middleware.CommandIdempotency`, `metaengine.DedupStore`); `system.New` does not compose them yet | Wire them; the execution plan is linked below                                                                                                                                                                                                                                                                                              |
| Event signing                                                                          | `signing/`                                                                                                                                         | Sign on write, verify on read. No deployment is exempt                                                                                                                                                                                                                                                                                     |
| Encryption at rest                                                                     | `encryption/`: payload AEAD, key IDs on the envelope, a key resolver for snapshot state                                                            | Encrypt payloads. Keys come from a provisioned secret file, never from a command line                                                                                                                                                                                                                                                      |
| OTel tracing (provisional: the owner wrote "otel probably too") and Prometheus metrics | `otel/`, `prometheus/`                                                                                                                             | Instrument the command, query and event paths and expose a metrics endpoint                                                                                                                                                                                                                                                                |
| Catalog docs                                                                           | `catalog/`, `systemcatalog/`                                                                                                                       | Generate AsyncAPI, OpenAPI, D2 and EventCatalog. A generated catalog replaces a hand-written one; it is not kept beside it                                                                                                                                                                                                                 |
| Schema declarations for every event type                                               | `DomainConfig.Schema`, `system.SchemaEvent`                                                                                                        | Declare every event type with its current version                                                                                                                                                                                                                                                                                          |
| cqrs-lint                                                                              | `.cqrs-lint.json`                                                                                                                                  | Never disable one of these rules with a refused reason. cqrs-lint enforces this: ten rules are locked (F003, F004, F005, F007, F032, S002, S003, S006, D013, E021) and can be disabled only with a `policy.owner-waivers` entry plus a `rules.disable-reasons` entry; a reason citing a refused class fails the lint in every reason field |

Libraries, wrappers, adapters and fixtures are included: "everywhere" means everywhere. Inside `system`, a fallback from a default has to be acknowledged by name in `DeploymentConfig.AcknowledgeWarnings` once the fallback diagnostics land; until then it is a row in the repo's own docs that names the owner's acceptance.

Execution plan with every task: [2026-11-28 SUPERB plan](../../../../docs/planning/2026-11-28_19-00_SUPERB-default-best-architecture-lint-policy-lock-system-defaults-keys-fleet-pareto-plan.md).

### 3.1 Tombstone over delete — NEVER call Delete

There is **no `Delete` on Store**. Soft-delete by emitting a domain event
(ADR-0114: tombstones are immutable facts, not mutable metadata):

```go
// Delete: append a deletion event to the stream
deleted, _ := event.New("user.deleted", streamID, "User", version, UserDeleted{})
store.Save(ctx, ref, []event.Event{deleted}, expectedVersion)
```

Use `listing/` for tombstone-aware stream status read models: `ListWithStatus`
returns `StreamStatus` with `listing.Status`. Configure the reader with a
type-driven classifier — deletion and restoration are plain domain events
(ADR-0114):

```go
reader := listing.NewInMemoryStreamReader(journal,
    listing.WithStatusClassifier(listing.NewStatusClassifier(
        []event.Type{"user.deleted"},      // delete types → StatusTombstoned
        []event.Type{"user.reactivated"},  // rebirth types → StatusActive
    )),
)
```

`listing.StatusMiddleware` (metadata marking) is Deprecated and is removed in
v5 — the classifier replaces it.

### 3.2 Sink/Source split — use the right interface

`Store` is split for ISP. Don't take `Store` when you only need one side:

```go
var sink event.EventSink = store        // write: Save, AppendBatch
var source event.EventSource = store    // read: Load, LoadFromVersion, LoadToVersion, LoadToTimestamp
var journal event.Journal = store       // cross-stream: ReadAll
var seekable event.SeekableJournal = store // position-based: ReadFrom(afterID, limit)
```

### 3.3 Decode payloads with a codec — never type-assert

```go
// Recommended — DecodePayloadAuto dispatches based on the event's encoding stamp.
// Works for mixed JSON+CBOR streams (e.g. during JSON→CBOR migration):
payload, err := event.DecodePayloadAuto[UserCreated](evt)

// Explicit codec — use when you know the encoding and want validation:
payload, err := event.DecodePayload[UserCreated](evt, codec.CBORCodec{})

// Wrong — Payload() returns []byte, not your type
payload := evt.Payload().(UserCreated) // DON'T
```

**Default codec is CBOR** (ADR-0051). `event.DefaultCodec = codec.CBORCodec{}`.
Events created via `event.New()` are auto-stamped with their encoding, so mixed
JSON+CBOR streams decode correctly via `DecodePayloadAuto[T]`. To revert to
JSON globally: `event.DefaultCodec = codec.JSONCodec{}`.

For browser-facing SSE endpoints, CBOR payloads must be transformed to JSON
(CBOR is penalized by SSE's text framing — base64 adds 33%):

```go
broker, _ := http.NewSSEBroker(bus, http.WithPayloadTransform(http.CBORToJSONTransform))
```

### 3.4 OTel via otel/ — never go.opentelemetry.io directly

Modules must import `github.com/larsartmann/go-cqrs-lite/otel/v4`, not `go.opentelemetry.io/otel`. The otel module re-exports the needed types and keeps the SDK indirect in go.mod.

### 3.5 Strong types — no `any` in public APIs

The only exception is DB interop (`dialect.go`). Branded IDs prevent mixing ID types:

```go
import cqrsid "github.com/larsartmann/go-cqrs-lite/id/v4"

type UserID = cqrsid.Of[struct{}] // cannot be passed where OrderID is expected
uid := cqrsid.New[UserID]()
```

### 3.6 Defensive clone on accessors

`Payload()`, `Metadata()`, `EventTypes()` return **clones**, not internal references. For hot internal read-only paths, use `event.PayloadReadOnly(evt)` via `*ImmutableEvent` type assertion (zero-copy). This is internal-only.

### 3.7 Errors as values — 5 families, no panics

```go
errorfamily.NewRejection("user.create.empty_email", "...")    // client error, not retryable
errorfamily.NewConflict("user.create.duplicate", "...")        // optimistic concurrency
errorfamily.NewTransient("store.timeout", "...")               // retryable
errorfamily.NewInfrastructure("store.connection", "...")       // system-level
errorfamily.NewCorruption("store.invalid_event", "...")        // data integrity
```

### 3.8 Event causality for traceability

Link commands to the events they produced:

```go
ctx = event.WithCommandCausality(ctx, "user.create", cmdID)
// decider.Repository applies CommandCausalityEnricher(ctx) automatically
cmdType, cmdID, ok := event.CommandCausalityFromContext(ctx)
```

When a command drives the decision, prefer `decider.ExecuteCommandRef` — the
decide function receives the command and every emitted event is stamped with
its causation automatically (typed `Metadata.Causation` + the `command.id` /
`command.type` compat keys; `event.AsRecord` resolves both into `CausationID`
and `Cause{Kind: CauseCommand}`):

```go
err := decider.ExecuteCommandRef(ctx, repo, ref, cmd,
    func(state State, v event.Version, cmd *command.BasicCommand) ([]event.Event, error) {
        // decide with full command visibility
    })
```

Any command with `ID() id.CommandID` works (`decider.CausedCommand`); events
that already carry a causation keep theirs. Recipe: recipes §2.1b.

Record **who** initiated the change (audit trail) — the actor counterpart to causality:

```go
actor := id.NewUserActor(userID)                       // also NewBotActor/NewSystemActor/NewServiceActor
basic, _ := command.New("user.create", streamID, command.WithActor(actor))
dispatcher.Use(middleware.CommandActorContext())        // cmd metadata → handler context
repo, _ := decider.NewRepository[State](store, bus, d,
    decider.WithEnricher(event.ActorEnricher))          // context → event metadata
// later: evt.Metadata().ActorID.PrefixedString() == "user:01ARZ..."
```

The actor wire format is `"kind:raw"` (kinds: `user`, `bot`, `system`, `service`), stored as
`Tracing.ActorID` (JSON `actorId`, `omitzero`). `id.ActorID.Validate()` rejects a raw value
without a kind. Full recipe: recipes §2.21.

Record **which request** caused the change — the correlation counterpart to actor (who) and
causation (which command). Bridges from HTTP frameworks store a `RequestScope` once at the edge;
`RequestScopeEnricher` propagates the non-zero fields into event metadata:

```go
ctx = event.WithRequestScope(ctx, event.RequestScope{
    CorrelationID: cid,                                   // id.CorrelationID
    RequestID:     rid,                                   // id.RequestID
    IPAddress:     event.IPAddress(r.RemoteAddr),         // plain string types
    UserAgent:     event.UserAgent(r.Header.Get("User-Agent")),
})
repo, _ := decider.NewRepository[State](store, bus, d,
    decider.WithEnricher[State](event.CompositeEnricher( // compose the audit trail
        event.ActorEnricher, event.RequestScopeEnricher)))
```

Zero-valued fields are skipped, so a partially filled scope enriches only what is known.
Full recipe: recipes §2.42.

### 3.9 Declare the event universe — catch subscription typos at composition

Deciders emit at runtime, so `system.New` cannot infer your event types — declare them
(`DomainConfig.Events`) and the coeffect gate runs: a projection or fold subscribing to an
undeclared type fails `New` with `system.ErrDanglingEventSubscription` (the `user.creted`
typo class), and declared-but-unconsumed types surface as advisory diagnostics:

```go
sys, err := system.New(ctx,
    system.DomainConfig{
        Events: []event.Type{"user.created", "user.deleted", "billing.invoice.paid"},
        // DisableCoeffectValidation: true, // escape hatch
        // ...
    },
    deployment, // DeploymentConfig — engines are an operator decision
)
// err errors.Is ErrDanglingEventSubscription → typo in a subscription, fail-fast
```

Static + docs twins: `cqrs-lint` rule **E018** (projection handles a type nothing emits;
`catalog.Event` declarations count as provided for imported events) and
`catalog.Catalog.ValidateCoeffects` (the EventCatalog export writes a `coeffects.md`
summary — producers, consumers, dangling rows). `RawQuery` projections count as consumers
too: the gate reads the raw `metaengine.QueryDecl`'s fold wire types (non-`QueryDecl`
passthroughs stay opaque). Leave `Events` empty to skip the gate
entirely (default, v4-compatible). The mesh-facing counterpart of this gate is the
data-product declaration story — see recipes.md §2.41 (typed `DataProduct`/`DataContract`
with owners, inputs, and bilateral producers/consumers) and `example/mesh-demo` for the
full two-context walkthrough (`mesh-demo gate` runs the runtime-gate twin of the catalog
check).

### 3.9b Schema evolution is declared, not hand-rolled (T2/T1 conventions)

Payload evolution lives in ONE declaration per event type — `DomainConfig.Schema`
(via `system.Schemas().Event[T](type, version, ops...)`) or a hand-compiled
`schema.Compile(...)` composed with `event.DecorateJournal`/`DecorateStore`.
Never rebuild events ad hoc in projection handlers: the chain's rebuild is the
only path that preserves event identity (ID, timestamp, stream, metadata,
encoding) AND stamps the schema version, which is what keeps projection
checkpoints aligned and upcasting idempotent. Field-map contract for
`schema.Transform`: nested maps are `map[string]any` regardless of the event's
encoding (CBOR's `map[any]any` is normalized on decode; non-string keys are
outside the contract). Pick a decode policy deliberately — `FailOnDecodeError`
(default, drift must be loud), `PassthroughOnDecodeError` (best-effort
journals), `DropOnDecodeError` (known garbage). The snapshot twin is
`decider.WithSnapshotStateVersion[State]("1")`: saved snapshots carry the
state-shape stamp and mismatches are discarded + rebuilt from the journal
(absent stamp = accept). Recipe: `recipes.md` §2.46.

### 3.10 AsOf is a meta field — point-in-time reads (ADR-0141)

A query input field named `AsOf time.Time` is RESERVED on metaengine point-lookup inputs
(like `Limit`/`After`/`Depth`): it routes the read to the engine's temporal path
(`metaengine.ExecuteAsOf`) instead of a filter. Zero value = latest (a plain read).
On an engine without versioned cells the read fails LOUDLY, and the planner's
`temporal-asof` rule emits a WARN diagnostic at plan time — never a silent wrong answer.
Versioned engines today: Memory (`metaengine.NewMemoryEngineWithVersioning`),
SQLite (`sqliteengine.WithCellVersioning`), BigTable (`bigtableengine` — native cells).
As-of semantics: latest cell with `ts <= T`; deletes are timestamped tombstones, so
as-of reads before the delete still see the value. Full recipe: `recipes.md` §2.37.

---

## 4. Anti-Patterns to Avoid

| Anti-pattern                               | Correct approach                                                        |
| ------------------------------------------ | ----------------------------------------------------------------------- |
| Adding a `Delete()` method to Store        | Emit a domain deletion event (ADR-0114)                                 |
| Taking `Store` param when you only read    | Take `EventSource` or `Journal`                                         |
| Type-asserting `evt.Payload()`             | Use `event.DecodePayloadAuto[T](evt)` or `DecodePayload[T](evt, codec)` |
| Importing `go.opentelemetry.io` directly   | Import `otel/v4` re-exports                                             |
| Manually setting event version in `Decide` | Let `event.NewEvents` auto-increment from the passed version            |
| Creating a saga/process-manager module     | Use projection + command dispatch (see `example/taskmanager/`)          |
| Editing dependency go.mod files by hand    | Use `go get` commands                                                   |
| Using `any` types in public APIs           | Use generics / branded types                                            |
| Storing the \*sql.DB lifetime in backend   | `backend.Close()` closes stores, NOT your `*sql.DB`                     |
| Comparing backends on single bench runs    | `cqrs-bench --repeat N` + per-metric CoV (see SKILL.md §Benchmarking)   |

---

## 7. Testing Patterns

```go
import memory "github.com/larsartmann/go-cqrs-lite/storage/memory/v4"

// In-memory test implementations
store := memory.NewMemoryStore()
bus := watermill.NewEventBus()
snapStore := memory.NewMemorySnapshotStore()
cpStore := memory.NewMemoryCheckpointStore()

// Event test helpers (for golden tests, assertions)
import "github.com/larsartmann/go-cqrs-lite/event/v4/eventtest"

eventtest.AssertGolden(t, "testdata/event.golden", got, update)

// Shared test utilities
import "github.com/larsartmann/go-cqrs-lite/testutil/v4"

cmd := testutil.NewCmd(t, "user.create", aggID) // t = *testing.T
```

---

## 8. Dependency Layering (module graph)

```
Layer 0: id/, dispatcher/, codec/, kv/         (leaf modules, no internal deps)
Layer 1: event/ (→id, codec), command/ (→id, dispatcher), query/ (→dispatcher), scheduling/ (→id)
Layer 2: schema/ (→event), snapshot/ (→event), graph/ (→event), projection/ (→event), deriver/ (→event, command)
Layer 3: decider/ (→event, snapshot), scenario/ (→event, id, projection), projectionhost/ (→event, id, projection)
Layer 4: storage/memory/, signing/, encryption/, otel/
Layer 5: middleware/, storage/, listing/, watermill/, storage/pebble/, storage/turso/, prometheus/ (transport/http+grpc deleted 2026-10-17, ADR-0127)
Layer 6: integration/, catalog/, examples/, cmd/cqrs-gen, cmd/api-stability, cmd/doc-check
```

**Saga pattern:** No dedicated module. Multi-step orchestration = projection + command dispatch. See `example/taskmanager/`.

---

## 9. Examples in the Repo

| Example                   | Path                             | Demonstrates                                                                                             |
| ------------------------- | -------------------------------- | -------------------------------------------------------------------------------------------------------- |
| **goal-shaped-app**       | `example/goal-shaped-app/`       | The Goal in 5 minutes: types-only domain, operator engine swap (sqlite→pg), Doctor/EXPLAIN walkthrough   |
| **taskmanager**           | `example/taskmanager/`           | Flagship: full HTTP service, CQRS/ES, signing, SSE, snapshots, tombstones                                |
| **getting-started**       | `example/getting-started/`       | Single-file `system.New` composition root: event-sourced counter + metaengine read model                 |
| **metaengine-quickstart** | `example/metaengine-quickstart/` | The metaengine goal, runnable: convention folds (Maps), graph + vector ADTs, operator `cqrs.yaml` config |
| **readme-quickstart**     | `example/readme-quickstart/`     | Manual module wiring (event + decider + memory + watermill) — no composition root                        |
| **mesh-demo**             | `example/mesh-demo/`             | Data-mesh federation: EventCatalog export, DataProducts, owners, plain-ref lint profile                  |
| **scheduler-otel-status** | `example/scheduler-otel-status/` | Scheduling/timers with OTel observability: worked `Metrics()` export + status plumbing                   |

---

## 10. Where to Find More

| Need                    | Source                                                                                                                                                                             |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Per-module API details  | Each module's `README.md` and `doc.go` (renders on pkg.go.dev)                                                                                                                     |
| Architectural decisions | `docs/adr/` (136 ADRs)                                                                                                                                                             |
| Storage deep-dive       | `docs/STORAGE_GUIDE.md`                                                                                                                                                            |
| Error system            | `docs/error-taxonomy.md`                                                                                                                                                           |
| Signing internals       | `docs/signing-architecture.md`                                                                                                                                                     |
| Domain glossary         | `docs/DOMAIN_LANGUAGE.md`                                                                                                                                                          |
| Migration guides        | `docs/MIGRATION.md`, `docs/MIGRATION_v1.md`                                                                                                                                        |
| Feature inventory       | `FEATURES.md`                                                                                                                                                                      |
| Contributor guide       | `AGENTS.md` (in repo)                                                                                                                                                              |
| Consumer feedback       | `docs/feedback/` (dated, archived consumer adoption reviews)                                                                                                                       |
| HTTP/HTMX integration   | [`cqrs-htmx`](https://github.com/LarsArtmann/cqrs-htmx) — wires this library's dispatch into `net/http` with HTMX/SSE/WebSocket. Has its own Crush skill for HTTP-layer questions. |

---

## 11. Quick API Cheat Sheet

```go
import schema "github.com/larsartmann/go-cqrs-lite/schema/v4"

// Events
evt, _ := event.NewEvent("user.created", aggID, "User", event.Version(1), payload, opts...)
events, _ := event.NewEvents(aggID, "User", baseVersion, []event.Type{...}, []any{...})
p, _ := event.DecodePayloadAuto[T](evt)                 // mixed streams (recommended)
p, _ := event.DecodePayload[T](evt, codec.CBORCodec{})  // explicit codec
ref := id.NewStreamRef("User", aggID)

// Store (Sink/Source split)
store.Save(ctx, ref, events, expectedVersion)    // optimistic concurrency
events, _ := store.Load(ctx, ref)
events, _ := store.LoadFromVersion(ctx, ref, v)
allEvents, _ := journal.ReadAll(ctx)              // cross-stream

// Bus
bus.Publish(ctx, evt1, evt2)
bus.Subscribe("user.created", handler)
bus.Use(middleware...)
bus.UsePublish(middleware...)

// Decider
d := decider.Decider[State]{Initial: initState, Apply: applyFunc}
repo, _ := decider.NewRepository[State](store, bus, d)
repo.Execute(ctx, aggID, "User", decideFunc)      // load → fold → decide → save → publish
repo.ExecuteRef(ctx, ref, decideFunc)             // ref form (one identity convention)
decider.ExecuteCommandRef(ctx, repo, ref, cmd, decideFunc) // command-aware; stamps causation
state, ver, _ := repo.Load(ctx, aggID, "User")

// Commands
cmds := command.NewDispatcher()
command.RegisterTyped(cmds, "user.create", handlerFunc)
cmds.Use(middleware.CommandRecovery())
cmds.Dispatch(ctx, cmd)

// Queries
qDisp := query.NewDispatcher()
query.RegisterTyped(qDisp, "user.get", handlerFunc)
result, _ := query.DispatchTyped[*Result](ctx, qDisp, q)

// IDs
aggID := id.NewStreamID()
eventID := id.NewEventID()
type OrderID = id.Of[struct{}]
orderID := id.New[OrderID]()

// Codec — CBOR is recommended for production (smaller, faster, signing-safe)
data, _ := codec.JSONCodec{}.Encode(payload)
data, _ := codec.CBORCodec{}.Encode(payload)         // 19% smaller, 32% faster encode
payload, _ := codec.CBORCodec{}.Decode(data)
// Stack-level default: stack.WithDefaultCodec(codec.CBORCodec{}) at bundle creation

// Stack Bundle accessors (v3.6+)
store, ok := bundle.EventStore()                    // typed event.Store accessor
status := bundle.DebugStructured()                  // map[string]bool for health checks
lag := projHost.LagDuration()                       // projection lag gauge (time.Duration)

// Query middleware (symmetric with command middleware)
qDisp.Use(middleware.QueryRecovery())
qDisp.Use(middleware.QueryLogging(logger))
qDisp.Use(middleware.QueryTypedMetrics(recorder))

// Scenario testing — GivenState (no unused Cmd type param)
scenario.GivenState[CounterState](t, fold, initial, events...).
    When(nil, decideFunc).Then(expectedTypes...)

// Actor propagation — who initiated the change (audit trail)
actor := id.NewSystemActor("scheduler")                 // or NewUserActor/NewBotActor/NewServiceActor
basic, _ := command.New("user.create", streamID, command.WithActor(actor))
cmds.Use(middleware.CommandActorContext())              // cmd metadata → handler context
repo, _ := decider.NewRepository[State](store, bus, d,
    decider.WithEnricher(event.ActorEnricher))          // context → event metadata
who := evt.Metadata().ActorID.PrefixedString()          // "system:scheduler"

// Schema evolution — upcast events during projection replay (ADR-0126 canonical form)
vjournal := event.DecorateJournal(journal, schema.UpcastSourceTransform(upcaster1, upcaster2))
host, _ := projectionhost.New(vjournal.(event.SeekableJournal), cpStore)  // transparent upcasting on ReadFrom

// Prometheus metrics with CQRS histogram views
metricsProvider, _ := cqrsprometheus.Setup(
    cqrsprometheus.WithViews(cqrsotel.NewCQRSViews()...),
)
defer metricsProvider.Shutdown(ctx)

// REST backfill endpoint (pull-based event snapshot for clients)
// Uses broker's journal + payload transform — same config as SSE.
mux.Handle("/events/backfill", http.BackfillHandler(broker))
```

---

## About This Skill

All Go import paths and qualified symbols in these docs are verified by
`cmd/doc-check` — run it after editing any reference file:

```bash
cd cmd/doc-check && GOWORK=off go run -tags "goexperiment.jsonv2" . ../../SKILL.md ../../.agents/skills/go-cqrs-lite/references/*.md ../../AGENTS.md
```

This skill uses progressive disclosure: `SKILL.md` is a thin index (≈10 KB:
intro, routing matrices, benchmarking), `core.md` holds the decision material
loaded on every trigger, and the other reference files are loaded on demand.
