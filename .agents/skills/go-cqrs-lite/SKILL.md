---
name: go-cqrs-lite
description: 'Build Go applications with go-cqrs-lite — the composable CQRS + event-sourcing library. NEW APPS MUST build on the `system` composition root (ADR-0123: `system.New(ctx, DomainConfig, DeploymentConfig)` auto-wires store, bus, projections, queries, snapshots, timers, health, lifecycle) and the `metaengine` cost-based planner (`Store` + `Query[Q,R]` auto-projection across interchangeable engines: memory, sqlite, turso, pebble, bbolt, badger, duckdb, postgres). Low-level modules (event, command, decider, storage, stack, kv) are legacy/migration-only. Use when a project imports any github.com/larsartmann/go-cqrs-lite/*/v4 module, OR the user asks about CQRS/event-sourcing in Go: dispatch commands/queries, read models/projections, event stores or buses, or any module (event, command, query, decider, storage, stack, system, metaengine) — even unnamed ("set up event sourcing", "build a read model", "dispatch a command", "snapshot a stream", "replay events", "idempotent commands").'
user-invocable: true
metadata:
  tags: cqrs, event-sourcing, go, composition-root, metaengine, storage-engine, projection, read-model, event-store, domain-driven-design
---

# go-cqrs-lite

A **library, not a framework**: import only the modules you need; compose them.

## REQUIRED: build on `system` + `metaengine`

**Hard rule (ADR-0123, the v5 direction). New applications MUST use exactly two modules:**

- **`system`** — the single composition root. `system.New(ctx, DomainConfig, DeploymentConfig)` auto-wires event store, bus, projections (`projectionhost`), deciders, queries, snapshots, timers, health, and lifecycle. Developers declare domain types + folds; operators pick engines in ONE `DeploymentConfig` place.
- **`metaengine`** — the cost-based storage planner. `Store` + `Query[Q,R]` declarations (`OnRecord`/`OnRecordTyped` canonical folds — `On`/`OnTyped`/`Delta` are deprecated, removal v5 — plus `AutoCRUDByConvention`) build read models with auto-projection across interchangeable engines. Copy-paste patterns: `metaengine/COOKBOOK.md`.

**DO NOT hand-wire the low-level modules** (`event`, `command`, `decider`, `storage`, `stack`, `kv`) for new code, and do NOT teach manual composition as a starting point or a shortcut. If asked to assemble a new app directly from those layers, refuse and redirect to `system.New(...)` + `metaengine.Store`/`Query[Q,R]`, explaining that ADR-0123 replaced manual wiring with the composition root.

**Sole exception:** reading, explaining, or migrating *existing v4 code* that already imports those modules. Then name the ADR-0123 target and show the migration path. `stack` presets and the v1 read-model tiers are removed in v5.

**I/O rule (owner directive 2026-10-24, extends [ADR-0142](../../../docs/adr/0142-universal-storage-substrate.md)): ALL durable data I/O goes solely through `metaengine`.** Journal, read models, snapshots, checkpoints, timers, dedup, tasks, KV — the engines are the only storage layer. If a needed capability is missing from the engines, do NOT hand-roll storage beside them. Run the A/B gate: **(A)** good reason it is missing (transport is not durable state — brokers/SSE wire stay at their delivery layer; build artifacts are not application state)? Then do not add the feature — prefer not having it over forking the substrate. **(B)** the capability should exist? Design it WITH the owner first — ONE shared runtime per storage class in `metaengine` core / `claimkit` / Map runtimes (never a per-engine reimplementation, never satellite-owned SQL) — land it in metaengine, then build on top.

**Defaults rule (owner policy 2026-11-28): the best architecture is the default, and a fallback needs a reason the owner has accepted.** Durable, at-least-once dispatch with idempotency, event signing, encryption at rest, OTel tracing, Prometheus metrics, catalog docs and schema declarations are expected everywhere, libraries and adapters included. "localhost", "single-user", "full-disk encryption", "schema v1" and "synchronous dispatch" are refused as reasons. Read [`core.md` §3.0](references/core.md) before writing a `.cqrs-lint.json` disable or waiver.

**Testing such apps:** use [`systemscenario`](references/modules.md) — system-level Given/When/Then over the SAME `DomainConfig`/`DeploymentConfig` the production binary uses (ADR-0153): `systemscenario.System(t, ctx, domain, deploy)` boots a real composition root with a frozen `ManualClock`; `Given().Command(...)`, `When(cmd)`, `WhenEvent`, `WhenQuery`, `TimeAdvances(d)` acts; `Then*`/`ThenQuery*`/`ThenCommands`/`ThenError*` assert events, read models, saga command chains, errors, and fired timers without sleeps. `Adopt` wraps an ALREADY-BOOTED system (wrapper facades own `system.New`); an empty `DomainConfig` logs a hollow-root WARNING instead of passing silently (see [faq.md](references/faq.md)). Recipe: [recipes.md §2.43](references/recipes.md); Axon-parity mapping: [advanced.md §6.10](references/advanced.md).

Core loop: Command→Dispatcher→Handler→Decider(load→fold→decide→save→publish)→EventStore+Bus→Projection→ReadModel→Query.

**Read [`core.md`](references/core.md) first** — decision matrix, conventions, cheat sheet, anti-patterns.

**Quickstart (30 seconds):** declare a domain + folds, then ONE composition root.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/system/v4"
    "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
)

sys, err := system.New(ctx,
    system.DomainConfig{ /* Commands, Queries, projections (folds) */ },
    system.DeploymentConfig{ /* engines: sqlite in dev, postgres in prod */ })
```

Full walkthrough: [`core.md` → 60-second quickstart](references/core.md#60-second-quickstart--hello-cqrs-composition-root-systemnew). Design rationale: [ADR-0123 — v5 unification, single composition root](../../../docs/adr/0123-v5-unification-single-composition-root.md).

> **Stability:** `system` is the fleet's production composition root — promoted out of EXPERIMENTAL 2026-11-03 (owner decision; `FEATURES.md` updated: 38 direct fleet consumers per the 2026-10-24 census, full suite green incl. `-race`, the deriver-bus deadlock fix shipped 2026-10-10 via `deriver.WithAsyncDispatch` / ADR-0154). The module code and README never carried an experimental marker. The v5 cut renames some constructors (see [`faq.md`](references/faq.md)) — `cmd/cqrs-upgrade` makes the migration mechanical. `metaengine`'s planner surface is stable; its per-engine modules were promoted to Stable 2026-11-15 (owner ruling 2026-11-03, T27 evidence table in `FEATURES.md` — 42 direct + 39 indirect fleet consumers for `metaengine/v4` per the 2026-11-15 census; breaking changes wait for v5).

- [`recipes.md`](references/recipes.md) — event sourcing, persistence, snapshots, signing, encryption, OTel, system-level BDD tests (§2.43), search with declared fields (§2.52, `search/v4`), binding queries to HTTP endpoints with ETag/Server-Timing (§2.47)
- [`readmodels.md`](references/readmodels.md) — projections, SQL views, tier selection
- [`modules.md`](references/modules.md) — all modules: imports + one-liners
- [`advanced.md`](references/advanced.md) — tombstone, watermill, gRPC, projectionhost, scheduling, graph, SSE
- [`faq.md`](references/faq.md) — pitfalls & common mistakes

### Benchmarking

`cqrs-bench` is the CLI front-end for the `benchkit` library. It runs synthetic event
workloads (write, read, read-model, durability phases) against any stack preset and
reports latency percentiles, throughput, heap, and disk metrics.

```bash
go build -o cqrs-bench ./cmd/cqrs-bench/
./cqrs-bench run --backend sqlite --profile small           # single backend
./cqrs-bench compare --profile small --format markdown      # all 3 backends side-by-side
./cqrs-bench run --backend pebble --profile medium --codec cbor  # CBOR vs JSON
```

**Statistical rigor (before comparing anything):** single runs are point
estimates. Use `--repeat N`: the report then shows a `Variation:` section
flagging every metric whose cross-run CoV exceeded 10% (`NOISY` = not
decision-grade at that sample count), and `--format benchstat --repeat N`
emits one sample per run per metric — the sample count `benchstat` needs to
report confidence intervals (`benchstat old.txt new.txt`). `P100`/`Max` and
`Min` are the exact worst/best observed latencies (not reservoir estimates);
load average is recorded at run start AND end, and an oversubscribed machine
warns. `--format manifest --include-runs` serializes every repeat run;
`--interpolated-percentiles` smooths small-n P50-P99. CI gates enforce the
same discipline: `scripts/benchmark-regression.sh` aborts on an
oversubscribed machine (load gate) and fails when a headline metric's CoV
reaches the threshold (noise gate), and `cqrs-bench --strict --repeat N`
enforces the same noise check for CI consumers (`list-phases` shows which
metrics each phase feeds).

```bash
./cqrs-bench run --backend sqlite --profile small --repeat 10 --format benchstat > new.txt
./cqrs-bench run --backend sqlite --profile small --repeat 5            # median + Variation section
```

**What is the run bound by?** Every text report ends its `Resources:` block
with one `Bound:` line: `cpu`, `offCpu`, `memoryPressure`, `io` or
`inconclusive`. Read the verdict together with the numbers it rests on; on its
own it is one word.

```bash
./cqrs-bench run --backend sqlite --profile dev | grep -E 'CPU:|RSS:|Csw:|Bound:'
./cqrs-bench run --backend sqlite --profile dev --repeat 10 --format benchstat > bound.txt
```

The benchstat file carries the same numbers as the rows `cpu_share`, `sys_share`,
`gc_cpu_share`, `major_faults`, `write_syscalls_per_op` and `write_bytes_per_op`.

| `Bound:`         | The run waited on                           | Numbers behind it (provisional thresholds)                                                                                   |
| ---------------- | ------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `cpu`            | the CPU itself: compute, GC, the Go runtime | on-CPU share at or above 0.80; then read the sys share and the `GC:` line                                                    |
| `offCpu`         | a lock, a channel or a timer, without I/O   | on-CPU share below 0.80 and under 1 KiB written per event; `--blockprofile`, `--mutexprofile` and `--trace` say where it waits |
| `memoryPressure` | the kernel reclaiming or swapping memory    | 0.01 or more major page faults per written event                                                                              |
| `io`             | the storage layer, `fsync` included         | on-CPU share below 0.80 and 1 KiB or more written per event                                                                    |
| `inconclusive`   | nothing is claimed                          | no usage snapshot, a zero-length run, or a host above one running job per CPU at the start or the end: re-run on a quiet machine |

The thresholds are provisional until a quiet-window capture calibrates them.
Before optimizing on a verdict, perturb once: change the thing the verdict
names (workers, batch size, `fsync` mode) and confirm that the verdict or its
number moves. A verdict that stays put while its number moves is measuring
the host, not the code.

| Use `cqrs-bench` when...                        | Use `go test -bench` (stack/bench) when...  |
| ----------------------------------------------- | ------------------------------------------- |
| Comparing backends (memory vs sqlite vs pebble) | Micro-benchmarks inside your own test suite |
| Measuring latency percentiles at scale          | Measuring a single operation's ns/op        |
| Checking codec impact (JSON vs CBOR)            | Checking allocation counts                  |
| CI performance regression gates                 | Quick local iteration during development    |

**Library lane:** `benchkit/v4` is importable from Go tests two ways —
`benchkit.FactoryFromSystem(func(ctx) (*system.System, error))` runs the
full suite against a `system.New` deployment (phases the system does not own
are skipped with recorded warnings), while the bare `Factory` shape binds
the deprecated v1 `stack.Bundle` presets and is removed at v5. Prefer the
CLI at arm's length over a compile-time dependency: the toolkit is
EXPERIMENTAL (`FEATURES.md`). See `benchkit/README.md`.

### Routing Decision Matrices

#### SSE: Which implementation?

go-cqrs-lite has **two SSE implementations** (ADR-0091: kept separate — different layers, different data sources). **Both consume [`go-sse`](https://github.com/larsartmann/go-sse) internally** for wire-format serialization (`sse.WriteEvent`, `sse.SetHeaders`, `sse.WriteHeartbeat`) — the duplicated `fmt.Fprintf`/byte-append serializer was eliminated in ADR-0097. They are NOT merged: each preserves its own fan-out, replay, and feature set.

| You want to push…                                             | Module           | Function            | Source                                | Replay                                           | Key features                                                                                                                                                     |
| ------------------------------------------------------------- | ---------------- | ------------------- | ------------------------------------- | ------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Raw domain events** to browser/HTTP client                  | *(deleted `transport/http`)* | `SSEBroker` (removed 2026-10-17) | —                                     | —                                                | **DELETED** (ADR-0127; zero-consumer delete-at-zero; pinned v4 tags still resolve from the proxy) — compose [`go-sse`](https://github.com/larsartmann/go-sse) over `event.Bus` + `event.SeekableJournal`, or use `watermill.CatchUpSubscriber` for a server-side bridge |
| **Materialized query results** (read-model values) to browser | `metaengine`     | `ServeSSE[V]`       | `Watcher[V]` (Store collection)       | In-memory ring (`SSEReplay[V]`, **recent-only**) | Heartbeat keepalive, `Last-Event-ID` reconnect, drop-old backpressure, timeout                                                                                   |
| **Events to a server-side worker/projection** (not a browser) | `watermill`      | `CatchUpSubscriber` | `event.SeekableJournal` + live sub    | Checkpoint store (**durable**)                   | Crash-restart, routes through any broker (NATS/Kafka/Redis), ordered delivery                                                                                    |

**Rule of thumb (`transport/http.SSEBroker` was DELETED 2026-10-17 under ADR-0127's zero-consumer delete-at-zero; its pinned v4 tags remain proxy-resolvable for old consumers):**

- Browser needs the **event log** (audit feed, notification stream, event-sourced UI) → compose [`go-sse`](https://github.com/larsartmann/go-sse) directly over the journal/bus (the wire-format layer the deleted broker used internally), or use `watermill.CatchUpSubscriber` for a server-side bridge. There is no importable `transport/http.SSEBroker` on current master.
- Browser needs the **current read-model state** (live-updating table/dashlet built from a `metaengine.Store`) → `metaengine.ServeSSE` (survives v5).
- Server-side projection/integration that must survive crashes → `watermill.CatchUpSubscriber` + `projectionhost.Host` (both survive v5).

**Do NOT revive the browser-facing broker as a module** — the deletion was an ADR-0152 zero-consumer ruling: `go-sse` owns the durable journal/replay wire path, while `metaengine.ServeSSE` streams recent materialized values from an in-process ring (cheap, recent-only, lost on restart). See `advanced.md` §6.15–6.16 for the surviving comparison.

#### Read models: Which tier?

> **v5 deprecation notice (ADR-0123):** all v1 read-model tiers below and the
> `stack/*` presets are **deprecated and removed in v5** — new code should
> prefer the `metaengine` Store + `projectionadapter` / `system` composition
> root. The tiers remain fully functional through v4.x. Canonical v5-removal
> list: [FAQ — "Will the v5 cut break my imports?"](references/faq.md#will-the-v5-cut-break-my-imports-what-is-going-away).

**Non-deprecated path (start here):**

| Data shape                                                     | Query pattern                          | Tier                                                                                                                              |
| -------------------------------------------------------------- | -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| Event-folded aggregations, counters                            | Cost-planned queries                   | `metaengine` Store + `projectionadapter`                                                                                          |
| Relations (follows, dependencies), variable-depth traversal     | Depth-limited reachability             | `metaengine` Graph ADT — `Edge`/`EdgeRemoval` folds (recipes §2.44, `example/graph-native`; engine matrix: advanced.md §6.13)       |
| Large map collections with known filters/sorts                 | Filter+sort scans                      | `metaengine` planned tables (`LayoutPlanApplier` + `BuildLayoutPlanFromType[R]`; recipes §2.27/2.28)                              |
| Hot unfiltered rollups (SUM/COUNT/AVG/MIN/MAX, per-key groups) | Same aggregate queries, O(1)/O(groups) | Operator-declared materialized views (sqliteengine/tursoengine; recipes §2.29, ADR-0135; **scalar views exact — grouped views carry an upstream correctness caveat**, see readmodels.md §Materialized-view acceleration) |

**Legacy v1 tiers (DEPRECATED, removed in v5 — read only to migrate existing code):**

| Data shape                          | Query pattern            | Legacy tier                                                                 |
| ----------------------------------- | ------------------------ | --------------------------------------------------------------------------- |
| One document per key                | Get/Set by key           | `kv.ViewStore[V,K]` or `stack.Materialize`                                  |
| Multi-table, joins, relations       | SQL WHERE/ORDER BY/LIMIT | `storage.RelationalProjection`                                              |
| Variable-depth traversal, adjacency | N-hop queries            | `graph.GraphProjection` (edges-only reads move to `metaengine/graphadapter`) |

#### Dead-letter handling: Which layer?

| Scenario                           | Module           | Mechanism                                                       |
| ---------------------------------- | ---------------- | --------------------------------------------------------------- |
| Event projection poison messages   | `projectionhost` | `WithDeadLetterStore(dlq, retries)` — per-worker retry + poison |
| Command/event/query dispatch retry | `middleware`     | `middleware.Retry` + `middleware.Recovery`                      |
| Idempotent delivery dedup          | `middleware`     | `middleware.{Command,Event,Query}Idempotency`                   |

#### Dedup: Which store?

**Default: `metaengine.DedupStore`** (ADR-0142 capability; ADR-0158 retirement) — every first-party engine implements it (SQL engines natively, map-shaped engines via the degraded `MapDedupStore`); assert it on the deployment engine or reach it through the composition root. `idempotency/sqlstore` is DEPRECATED (2026-10-11) and is deleted at v5.0.0; its KV-backed sibling `idempotency/kvstore` was already DELETED 2026-10-17 (zero fleet consumers, pinned v4 tags still proxy-resolve).

| Scenario                              | Module                 | Store                                                         |
| ------------------------------------- | ---------------------- | ------------------------------------------------------------- |
| Engine-backed (default)               | `metaengine`           | `DedupStore` (`DedupCheckAndRecord`/`DedupSeen`/`DedupSweep`) |
| In-process, fast, ephemeral           | `go-idempotency`       | `MemoryStore`                                                 |
| SQL-backed, persistent (DEPRECATED)   | `idempotency/sqlstore` | `NewSQLiteStore` / `NewPostgresStore` / `NewMySQLStore`       |

### Catalog exports: render tree vs governance tree

**Event declarations with payload generics + a converter (fleet pattern,
profileagent 2026-11-20):** when wire-name constants already exist, declare
through a tiny converter so the scanner and the decider share the SAME
constant — never a string-literal copy:

```go
// skip-validate: illustrative fragment — the declarations live inside the consumer's setup func, not at package level
func eventID(t event.Type) catalog.MessageID { return catalog.MessageID(t) }

catalog.Event[ProjectFound](eventID(EvtProjectFound), catalog.Sends,
    catalog.WithSummary("a project listing was discovered"))
```

The generic pins the payload type; the converter passes the EvtX constant
the decider mints with (declarations cannot drift from emissions); the
summary is consumer-facing prose the AsyncAPI/EventCatalog/D2 exports
render. Note: older cqrs-lint builds (< v4.22) cannot resolve the
converter and re-report E004/C040 phantoms — the standalone binary is the
truthful oracle when the two disagree.

### The architecture reference: one file, whole catalog or redacted slice

`catalog/architecture` renders the catalog as ONE self-contained `.html`
file — sidebar, per-resource sections, cross-links, Ctrl/Cmd-K search,
light/dark — with zero dependencies beyond the standard library
(ADR-0159). Selections (ADR-0160) cut redacted slices of the same file:
`WithInclude`/`WithExclude`/`WithNeverExport` name resources by
`(kind, id)` selectors, `WithReferences` picks how out-of-scope
references render (drop / name-only / pull one level in), `WithHide`
suppresses whole reference parts, `Exporter.Inspect` reports what is in
and why (the `-check` exit-1 contract), and `LoadExport` declares a slice
as a markdown file with YAML frontmatter. Serving path: `docserver`
`Config.ArchitectureReference` streams the same bytes at
`/docs/architecture`. Recipe §2.48 (whole reference) and §2.49 (redacted
slice).

#### Catalog exports: render tree vs governance tree

One catalog, TWO exports. `@eventcatalog/core` resolves composite
`"<id>-<version>"` refs (its visualiser graph edges use them); the
`@eventcatalog/linter` indexes bare frontmatter IDs and can never resolve the
composite form. Export the DEFAULT tree for rendering; re-export with
`catalog.WithPlainRefIDs` (and `WithSkipBootstrapFiles` in CI) for linting —
details in `catalog/README.md` ("Governance exports") and recipes §2.41.

**Demo catalogs:** flag example content with `Registry.MarkDemo()` /
`Builder.MarkDemo()` (one call after construction) — `Build()` stamps the
canonical `Demo` badge on every badge-capable resource and the `demo`
source on users/teams (EC has no badges there). Idempotent; survives hub
union merges (badges union by content). Details: `catalog/README.md`
("Demo content").

### Schema compatibility: did this payload change owe an op?

`docs/SCHEMA-COMPATIBILITY.md` states the policy; `catalog/compat` executes it.
`compat.Compat(old, next)` walks two `schema.Schema` trees and classifies every
difference, naming the op it owes (`OpAddField`, `OpRemoveField`,
`OpRenameField`, `OpTransform`). `compat.CompatCatalog` lifts this to catalog
granularity and blocks on exactly one thing: a breaking shape change whose
message version did not move. `compat.Conflicts(a, b)` reports what would
collide if two catalogs merged; `compat.Validate(c)` adds cross-resource
invariants on top of `Catalog.ValidateCoeffects`.

Wire it as a gate:
`nix run .#check-schema-compat -- --catalog your.json --baseline compat-baseline.json`.

It is deliberately **not** a CUE bridge. Driving `encoding/jsonschema` into a
CUE subsumption check scored 22/24 on a 24-fixture fidelity spike, and both
residual misses were false *compatible* (a `format` swap, a newly constrained
array `items`) — the one direction a release gate must never be wrong in.
Evidence: `docs/evidence/2026-11-02_cue-subsume-spike.md`; decision ADR-0163.

## Works with

Need a CLI over your CQRS stack (ops, seeding, admin tasks)? cmdguard
(`github.com/larsartmann/cmdguard/v5`) is the fleet's typed-CLI layer: one
subcommand per use case, DI-provided services via `v5.Provide`, and the auto
`doctor` command surfacing the same DI health checks. The flagship pattern to
copy is taskctl in the cmdguard repo (`examples/taskctl`); the `cmdguard`
skill carries the full recipe.

Hosting the service itself? go-appkit is the fleet's HTTP-service layer
(owner default ruling 2026-11-21): the `preset` module is the one-call spine
(lifecycle, health dashboard, error pages, sd_notify, env-switched
otel/security/realtime legs), scaffolded from
`github.com/LarsArtmann/go-service-template`. The `cqrs` module in
go-appkit wraps THIS library's `system` engine behind that spine — the
cqrs-htmx skill carries the app-side recipes.

---

**Fan-out:** this skill lives in this repo (`.agents/skills/go-cqrs-lite`)
and is symlinked into the Crush fan-out. The authoring norm, its guards, and
the 2026-09 stale-link incident that spawned them live in
`/home/lars/projects/crush-config/README.md` § "Skill fan-out: authoring
norm and integrity".
