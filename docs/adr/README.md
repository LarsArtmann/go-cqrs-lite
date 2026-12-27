# Architecture Decision Records

## ADR-0001: Decider Pattern over Aggregate Root

**Date:** 2026-05-03
**Status:** Accepted
**Supersedes:** Traditional DDD Aggregate Root pattern (see also [ADR-0058](0058-rename-aggregate-to-stream.md) for the identity-type rename)

### Context

The traditional DDD Aggregate Root pattern requires a 9-method interface, mutable state, and tight coupling between infrastructure and domain logic. This makes testing difficult and creates unnecessary abstraction layers.

### Decision

Adopt the **Decider pattern** — a pure-function approach where:

- `Decider[State]` holds `Initial` state and `Fold func(State, Event) (State, error)`
- `DecideFunc` takes a command and state, returns events (pure function)
- `Repository[State].Execute` does load → fold → decide → save → publish
- No mutable state, no 9-method interface, zero-infrastructure testing

### Consequences

- **+** Pure functions are trivially testable without mocks
- **+** Single generic `Repository[State]` replaces per-aggregate repositories
- **+** `ExecuteWithResult` returns typed results alongside events
- **-** Consumers must think in terms of state + fold, not OOP-style objects
- The deprecated `core/aggregate` package was removed in Session 99

---

## ADR-0002: Error Taxonomy via go-error-family

**Date:** 2026-05-03
**Status:** Accepted

### Context

Without classified errors, consumers cannot distinguish transient failures from business rule violations from data corruption. This leads to blanket retry strategies that mask real problems.

### Decision

Adopt a **6-family error taxonomy** via `go-error-family`:

| Family             | Constructor         | Meaning                      | Retry? |
| ------------------ | ------------------- | ---------------------------- | ------ |
| **Rejection**      | `NewRejection`      | Business rule violation      | No     |
| **Conflict**       | `NewConflict`       | Concurrency/version conflict | No     |
| **Transient**      | `NewTransient`      | Temporary failure            | Yes    |
| **Infrastructure** | `NewInfrastructure` | System-level failure         | Maybe  |
| **Corruption**     | `NewCorruption`     | Data integrity violation     | No     |
| **Orchestration**  | `NewOrchestration`  | Workflow/saga coordination   | Maybe  |

Each family has `Is*()` predicates and `Wrap*()` wrapping functions. Middleware uses `event.IsRetryable(err)` to decide retry behavior. (Originally 5 families at ADR-0002; Orchestration added in go-error-family v0.10.0.)

### Consequences

- **+** Middleware can make informed retry/recovery decisions
- **+** Error classification is explicit, not heuristic-based
- **+** Hundreds of sentinel errors classified across all modules (count has grown significantly since this ADR's writing)
- **-** Requires `init()` registration for cross-package sentinels (TODO: explicit setup)

---

## ADR-0003: Multi-Module Monorepo with go.work

**Date:** 2026-04-24
**Status:** Accepted

### Context

A single `go.mod` creates tight coupling between all packages. Changes to the catalog module require re-testing storage, even though they're unrelated. External consumers can't import individual packages.

### Decision

Split into independent workspace modules with `go.mod` files tied together by `go.work`. (Originally 9 modules at this ADR's writing; now 55. This ADR is historical — see AGENTS.md for the current module list.)

```
core/          — Zero external deps (ulid, branded-id, error-family)
memory/        — In-memory test implementations
catalog/       — Documentation generation (AsyncAPI, D2, EventCatalog, OpenAPI)
middleware/    — Cross-cutting CQRS middleware
testhelpers/   — Shared test utilities
projection/    — Projection runner with replay
storage/       — SQL + Pebble backends
saga/          — Long-running process orchestration (later removed — ADR-0004)
watermill/     — Watermill protocol adapter
```

> **Historical:** This was the original 9-module layout. The project has since grown to 106 modules (2026-12-27). See `AGENTS.md` for the current structure.

### Consequences

- **+** Each module has isolated dependencies
- **+** External consumers import only what they need
- **+** CI can test modules in parallel and in isolation (`GOWORK=off`)
- **-** `replace` directives required until v1.0.0 tags are pushed to remote
- **-** Version management across 68 modules requires discipline
- **-** `golangci-lint` doesn't work well with `go.work` (pre-existing tooling issue)

---

## Index

| ADR                                                               | Title                                                                               | Date       | Status                                                                                                                        |
| ----------------------------------------------------------------- | ----------------------------------------------------------------------------------- | ---------- | ----------------------------------------------------------------------------------------------------------------------------- |
| [0001](0001-decider-over-aggregate.md)                            | Decider Pattern Over OO Aggregate                                                   | 2026-05-03 | Accepted                                                                                                                      |
| [0002](0002-error-taxonomy.md)                                    | Error Taxonomy with Six Families                                                    | 2026-05-03 | Accepted                                                                                                                      |
| [0003](0003-multi-module-monorepo.md)                             | Multi-Module Monorepo Structure                                                     | 2026-05-03 | Accepted (historical — module count stale)                                                                                    |
| [0004](0004-saga-process-manager.md)                              | Saga / Process Manager Module                                                       | 2026-05-26 | Superseded — removed in Session 146                                                                                           |
| [0005](0005-tombstone-soft-delete.md)                             | Tombstone Soft-Delete Pattern                                                       | 2026-05-10 | Accepted                                                                                                                      |
| [0006](0006-sink-source-split.md)                                 | Sink/Source Split for Event Store Interface                                         | 2026-05-29 | Accepted                                                                                                                      |
| [0007](0007-gopls-workspace-workaround.md)                        | gopls Multi-Module Workspace Workaround                                             | —          | Accepted                                                                                                                      |
| [0008](0008-typed-handler-signature.md)                           | TypedHandler[Q Query, R any] — dual type parameters                                 | —          | Accepted                                                                                                                      |
| [0009](0009-pebble-scope-event-store-only.md)                     | Pebble Module Scope — Event Store Only                                              | 2026-05-29 | Superseded by [0019](0019-cbor-envelope-format.md) — pebble now implements Journal                                            |
| [0010](0010-remove-io-closer-from-interfaces.md)                  | Remove io.Closer from Core Interfaces                                               | —          | Implemented (v3) — io.Closer retained, no Lifecycle type                                                                      |
| [0011](0011-unify-err-dispatcher-closed.md)                       | Unify ErrDispatcherClosed Across Packages                                           | —          | Proposed                                                                                                                      |
| [0012](0012-split-catalog-modules.md)                             | Split catalog into Core + Per-Exporter Modules                                      | —          | Proposed                                                                                                                      |
| [0013](0013-zero-copy-payload-for-decode.md)                      | Zero-Copy Payload Access                                                            | 2026-06-09 | Accepted                                                                                                                      |
| [0014](0014-test-only-dependencies-in-go-mod.md)                  | Test-Only Dependencies in go.mod                                                    | 2026-06-10 | Superseded by [0045](0045-eventtest-module-path-fix.md)                                                                       |
| [0015](0015-cbor-codec.md)                                        | CBOR Codec for Binary Payload Encoding                                              | 2026-06-11 | Superseded by [0051](0051-cbor-as-default-codec.md)/[0053](0053-unified-codec-default-flip.md) — JSON default flipped to CBOR |
| [0016](0016-outbox-pattern.md)                                    | Outbox Pattern for Reliable Event Publishing                                        | 2026-06-14 | Declined — use Watermill                                                                                                      |
| [0017](0017-schema-registry.md)                                   | Schema Registry for Event Validation                                                | 2026-06-14 | Accepted                                                                                                                      |
| [0018](0018-distributed-checkpointing.md)                         | Distributed Checkpointing for Projections                                           | 2026-06-14 | Accepted                                                                                                                      |
| [0019](0019-cbor-envelope-format.md)                              | CBOR Envelope Format for Pebble Stores                                              | 2026-06-16 | Accepted                                                                                                                      |
| [0020](0020-performance-optimization-patterns.md)                 | Performance Optimization Patterns                                                   | 2026-06-14 | Accepted                                                                                                                      |
| [0021](0021-store-close-semantics.md)                             | Store Close() Semantics — Shared DB Pattern                                         | 2026-06-16 | Accepted                                                                                                                      |
| [0022](0022-kv-store-abstraction.md)                              | KV Store Abstraction Module                                                         | 2026-06-16 | Accepted                                                                                                                      |
| [0023](0023-pebble-kv-adapter.md)                                 | Pebble KV Store Adapter                                                             | 2026-06-17 | Accepted                                                                                                                      |
| [0024](0024-exported-id-markers.md)                               | Exported ID Marker Types                                                            | 2026-06-18 | Accepted                                                                                                                      |
| [0025](0025-transport-adapter-strategy.md)                        | Transport Adapter Strategy                                                          | 2026-06-19 | Superseded by [0127](0127-deprecate-transport-modules.md)                                                                     |
| [0026](0026-experimental-features.md)                             | Experimental Features Behind Build Tags                                             | 2026-06-19 | Accepted                                                                                                                      |
| [0027](0027-postgres-listen-notify-bus.md)                        | Postgres LISTEN/NOTIFY Event Bus                                                    | 2026-06-19 | Deprecated — superseded by [0028](0028-watermill-as-delivery-layer.md) for new code                                           |
| [0028](0028-watermill-as-delivery-layer.md)                       | Watermill as the Delivery Layer                                                     | 2026-06-20 | Accepted (v3 removal of ghost buses not yet executed)                                                                         |
| [0029](0029-storage-consolidation.md)                             | Consolidate Storage Backends Under `storage/`                                       | 2026-06-20 | Accepted                                                                                                                      |
| [0030](0030-dissolve-projection.md)                               | Dissolve `projection/` into `CatchUpSubscriber` + `Materialize`                     | 2026-06-20 | Accepted (projection/ name reused by [0037](0037-projection-module-extraction.md))                                            |
| [0031](0031-metadata-split.md)                                    | Kill Metadata Aliases — Embed `Tracing`, Add Typed Fields                           | 2026-06-20 | Implemented (v3) — aliases still exist, repointed to metadata.CustomData                                                      |
| [0032](0032-merge-readmodel-into-kv.md)                           | Merge `readmodel/` into `kv/`                                                       | 2026-06-20 | Accepted                                                                                                                      |
| [0033](0033-multi-db-split.md)                                    | Multi-Database Split for Concern Isolation                                          | 2026-06-23 | Accepted                                                                                                                      |
| [0034](0034-session-store-boundary.md)                            | Session Store Boundary                                                              | 2026-06-23 | Accepted                                                                                                                      |
| [0035](0035-branded-dsn-types.md)                                 | Branded DSN Types (Considered and Rejected)                                         | 2026-06-24 | Rejected                                                                                                                      |
| [0037](0037-projection-module-extraction.md)                      | Projection Interface Extraction from event/                                         | 2026-06-28 | Accepted                                                                                                                      |
| [0038](0038-graph-projection-tier.md)                             | Graph Projection Tier — Writes Portable, Reads Native                               | 2026-06-28 | Accepted                                                                                                                      |
| [0039](0039-graph-schema.md)                                      | Graph Schema — Boundary Typing for Graph Projections                                | 2026-06-28 | Accepted                                                                                                                      |
| [0040](0040-deriver-design.md)                                    | Deriver Module Design                                                               | 2026-06-28 | Accepted (implemented: `deriver/` module)                                                                                     |
| [0042](0042-pure-replay-dead-letters.md)                          | Pure Replay for Dead-Letter Queue                                                   | 2026-06-29 | Accepted                                                                                                                      |
| [0043](0043-dlq-unification-options.md)                           | Dead-Letter Store Unification Options                                               | 2026-06-29 | Accepted — see also [0059](0059-dlq-unification-proposal.md) (Proposed)                                                       |
| [0044](0044-blind-store-encoding-stamps.md)                       | Blind Store Encoding Stamps                                                         | 2026-07-01 | Accepted                                                                                                                      |
| [0045](0045-eventtest-module-path-fix.md)                         | eventtest Module Path / Directory Alignment                                         | 2026-07-05 | Accepted                                                                                                                      |
| [0046](0046-seven-tier-model.md)                                  | Seven-Tier Dependency Model                                                         | 2026-07-09 | Accepted                                                                                                                      |
| [0047](0047-cose-support.md)                                      | COSE Support for Signing, Encryption, and Codec                                     | 2026-07-10 | Accepted                                                                                                                      |
| [0048](0048-deterministic-json-encoding.md)                       | Deterministic JSON Encoding in Security-Critical Paths                              | 2026-07-10 | Accepted                                                                                                                      |
| [0049](0049-dispatch-time-middleware.md)                          | Dispatch-Time Middleware Application                                                | 2026-07-10 | Accepted                                                                                                                      |
| [0050](0050-envelope-json-fallback-keep-forever.md)               | Envelope JSON Fallback — Keep Forever                                               | 2026-07-10 | Accepted                                                                                                                      |
| [0051](0051-cbor-as-default-codec.md)                             | CBOR as Default Codec for event.New()                                               | 2026-07-11 | Accepted                                                                                                                      |
| [0052](0052-transport-boundary-codec-strategy.md)                 | Transport Boundary Codec Strategy                                                   | 2026-07-11 | Accepted                                                                                                                      |
| [0053](0053-unified-codec-default-flip.md)                        | Unified Codec Default Flip (JSON → CBOR)                                            | 2026-07-11 | Accepted                                                                                                                      |
| [0054](0054-json-v2-case-insensitive-decode.md)                   | json/v2 Case-Insensitive Decode                                                     | 2026-07-10 | Accepted                                                                                                                      |
| [0055](0055-cqrs-lint-loader-error-surfacing.md)                  | cqrs-lint Loader Error Surfacing                                                    | 2026-07-17 | Accepted                                                                                                                      |
| [0056](0056-timezone-safe-time-types.md)                          | Timezone-Safe Time Types for Event Payloads                                         | 2026-07-18 | Accepted                                                                                                                      |
| [0057](0057-catalog-rest-openapi-operation-support.md)            | Catalog REST/OpenAPI Operation Support                                              | 2026-07-18 | Accepted                                                                                                                      |
| [0058](0058-rename-aggregate-to-stream.md)                        | Rename Aggregate* to Stream*                                                        | 2026-07-23 | Accepted                                                                                                                      |
| [0059](0059-dlq-unification-proposal.md)                          | DLQ Unification Proposal                                                            | 2026-07-23 | Proposed                                                                                                                      |
| [0060](0060-benchkit-design-decisions.md)                         | Benchkit Design Decisions                                                           | 2026-07-24 | Accepted                                                                                                                      |
| [0061](0061-metaengine-sqlite-engine.md)                          | Metaengine SQLite Engine                                                            | 2026-07-25 | Accepted                                                                                                                      |
| [0062](0062-metaengine-dependency-boundary.md)                    | Metaengine Dependency Boundary — Subpackage for event/projection Integration        | 2026-07-25 | Accepted                                                                                                                      |
| [0063](0063-metaengine-pushdown.md)                               | FilterOn/SortOn Pushdown Strategy                                                   | 2026-07-25 | Accepted                                                                                                                      |
| [0064](0064-extract-retry-module.md)                              | Extract `retry/` into Standalone `go-retry` Repository                              | 2026-07-25 | Proposed                                                                                                                      |
| [0065](0065-extract-idempotency-module.md)                        | Extract `idempotency/` into Standalone `go-idempotency` Repository                  | 2026-07-25 | Accepted (partially executed — see Addendum)                                                                                  |
| [0066](0066-metaengine-reify-fallback.md)                         | Cross-engine JSON reification in ExecuteTyped                                       | 2026-07-25 | Accepted                                                                                                                      |
| [0067](0067-metaengine-tx-mapupdate.md)                           | Transaction-atomic MapUpdate for the SQLite engine                                  | 2026-07-25 | Accepted                                                                                                                      |
| [0068](0068-metaengine-multimap-seq-seed.md)                      | Multimap seq-seed via sync.Once on first access                                     | 2026-07-25 | Accepted                                                                                                                      |
| [0069](0069-error-wrapping-helpers.md)                            | Error-wrapping helper convention                                                    | 2026-07-26 | Accepted                                                                                                                      |
| [0070](0070-transform-fallback-observability.md)                  | Transform fallback observability via slog.Default                                   | 2026-07-27 | Accepted                                                                                                                      |
| [0071](0071-duckdb-cgo-introduction.md)                           | DuckDB CGo Introduction                                                             | 2026-07-28 | Accepted                                                                                                                      |
| [0072](0072-metaengine-pushdown.md)                               | Metaengine Pushdown (json_extract SQL pushdown)                                     | 2026-07-29 | Accepted                                                                                                                      |
| [0073](0073-metaengine-layout-planning.md)                        | Metaengine Layout Planning (deployment-time DDL)                                    | 2026-07-29 | Accepted                                                                                                                      |
| [0074](0074-pebble-engine.md)                                     | Pebble Metaengine (cost profile & the slices.Backward lesson)                       | 2026-07-29 | Accepted                                                                                                                      |
| [0075](0075-metaengine-adttest-extraction.md)                     | ADT test harness extraction (metaengine/adttest)                                    | 2026-07-30 | Accepted                                                                                                                      |
| [0076](0076-pebble-raw-readers.md)                                | Pebble raw value readers (single-pass JSON decode)                                  | 2026-07-31 | Accepted                                                                                                                      |
| [0077](0077-metaengine-graph-reconciliation.md)                   | Metaengine GraphBackend vs graph/ module reconciliation                             | 2026-07-31 | Accepted                                                                                                                      |
| [0078](0078-metaengine-kv-coexistence.md)                         | Metaengine and kv.ViewStore coexistence                                             | 2026-07-31 | Accepted                                                                                                                      |
| [0079](0079-sse-consolidation.md)                                 | SSE consolidation — two implementations, two layers                                 | 2026-07-31 | Accepted                                                                                                                      |
| [0080](0080-dialect-interface-upsert-methods.md)                  | Dialect interface expansion for cross-database upsert support                       | 2026-07-31 | Accepted                                                                                                                      |
| [0081](0081-metaengine-runtime-casts.md)                          | Why Metaengine Uses Runtime Casts (and Why Go Can't Fix It Yet)                     | 2026-07-31 | Accepted                                                                                                                      |
| [0082](0082-metaengine-store-redesign-analysis.md)                | Metaengine Store Redesign Analysis: Eliminating Runtime Casts                       | 2026-07-31 | Analysis                                                                                                                      |
| [0083](0083-metaengine-planner-rule-pipeline.md)                  | Metaengine Planner Rule Pipeline                                                    | 2026-07-31 | Accepted                                                                                                                      |
| [0084](0084-metaengine-layered-architecture.md)                   | Metaengine Layered Architecture (StorageLayout, Cost Matrix, Materialize-vs-Replay) | 2026-07-31 | Accepted                                                                                                                      |
| [0085](0085-metaengine-new-adts.md)                               | Metaengine New ADTs (Vector, Search, Spatial)                                       | 2026-08-01 | Accepted                                                                                                                      |
| [0086](0086-metaengine-duckdb-engine.md)                          | DuckDB Metaengine Engine                                                            | 2026-08-01 | Accepted                                                                                                                      |
| [0087](0087-metaengine-postgres-engine.md)                        | Postgres Metaengine Engine                                                          | 2026-08-01 | Accepted                                                                                                                      |
| [0088](0088-block-level-suppression.md)                           | Block-Level Suppression for cqrs-lint                                               | 2026-08-01 | Accepted                                                                                                                      |
| [0089](0089-flight-recorder.md)                                   | Flight Recorder Integration                                                         | 2026-08-01 | Accepted                                                                                                                      |
| [0090](0090-benchkit-evidence-metrics.md)                         | Benchkit Evidence-Grade Metrics                                                     | 2026-08-02 | Accepted                                                                                                                      |
| [0091](0091-sse-consolidation-decision.md)                        | SSE Consolidation Decision                                                          | 2026-08-02 | Accepted                                                                                                                      |
| [0092](0092-duckdb-columnar-native-storage.md)                    | DuckDB Columnar-Native Storage via LayoutPlanApplier                                | 2026-08-02 | Accepted                                                                                                                      |
| [0093](0093-metaengine-replication-model.md)                      | Metaengine Replication Model                                                        | 2026-08-03 | Accepted                                                                                                                      |
| [0094](0094-metaengine-universal-adt-support.md)                  | Metaengine Universal ADT Support                                                    | 2026-08-03 | Accepted                                                                                                                      |
| [0095](0095-nix-based-integration-testing.md)                     | Nix-based Integration Testing                                                       | 2026-08-03 | Accepted                                                                                                                      |
| [0096](0096-iroh-distributed-engine-bridge-evaluation.md)         | Iroh Distributed Engine Bridge Evaluation                                           | 2026-08-03 | Research                                                                                                                      |
| [0097](0097-sse-three-repo-finding-and-go-sse-consumption.md)     | SSE Three-Repo Finding and go-sse Consumption                                       | 2026-08-03 | Accepted                                                                                                                      |
| [0098](0098-metaengine-persistence-enum.md)                       | Metaengine Persistence Enum                                                         | 2026-08-04 | Accepted                                                                                                                      |
| [0099](0099-backend-selection-hybrid.md)                          | Backend Selection — Hybrid (Registry + Config), Leaning Runtime                     | 2026-08-04 | Accepted                                                                                                                      |
| [0099a](0099a-readcosts-per-operation-cost-model.md)              | Per-Read-Pattern Cost Model (ReadCosts)                                             | 2026-08-04 | Accepted                                                                                                                      |
| [0100](0100-redesign-scope-parallel.md)                           | Redesign Scope — Parallel (New Alongside Old), Gradual Migration                    | 2026-08-04 | Accepted                                                                                                                      |
| [0101](0101-backend-abstraction-n-instance.md)                    | Backend Abstraction — N-Instance Metaengine                                         | 2026-08-04 | Accepted                                                                                                                      |
| [0102](0102-admin-interface-introspection-only.md)                | Admin Web Interface — Introspection API Only                                        | 2026-08-04 | Accepted                                                                                                                      |
| [0103](0103-scream-store-tiered.md)                               | Scream Store — Tiered Enforcement                                                   | 2026-08-04 | Accepted                                                                                                                      |
| [0104](0104-system-scope-layered-full.md)                         | System Scope — Layered-Full (Owns All Infrastructure)                               | 2026-08-04 | Accepted                                                                                                                      |
| [0105](0105-config-format-koanf.md)                               | Config Format — Go Struct + YAML + Env via koanf                                    | 2026-08-04 | Accepted                                                                                                                      |
| [0106](0106-migration-path-gradual.md)                            | Migration Path — Gradual (New system/ Module)                                       | 2026-08-04 | Accepted                                                                                                                      |
| [0107](0107-bus-multi-bus.md)                                     | Bus — Operator-Configured, Multi-Bus Support                                        | 2026-08-04 | Accepted                                                                                                                      |
| [0108](0108-decider-routing-declarative.md)                       | Decider Routing — Declarative Command→Event→Stream Relationships                    | 2026-08-04 | Accepted                                                                                                                      |
| [0109](0109-config-separation.md)                                 | Config Separation — DomainConfig + DeploymentConfig                                 | 2026-08-04 | Accepted                                                                                                                      |
| [0110](0110-snapshot-storage-backend.md)                          | Snapshot Storage — New SnapshotBackend Interface                                    | 2026-08-04 | Accepted                                                                                                                      |
| [0111](0111-record-type-extraction.md)                            | Extract Record Type as Shared Base for Commands and Events                          | 2026-08-06 | Accepted                                                                                                                      |
| [0112](0112-es-native-metaengine.md)                              | ES-Native Metaengine                                                                | 2026-08-06 | Accepted                                                                                                                      |
| [0113](0113-delete-graphbackend.md)                               | Delete GraphBackend — graph.GraphDriver Implements Engine                           | 2026-08-06 | Accepted                                                                                                                      |
| [0114](0114-tombstone-as-domain-event.md)                         | Tombstones Are Domain Events, Not Mutable Metadata                                  | 2026-08-06 | Accepted                                                                                                                      |
| [0115](0115-sqlite-engine-extraction.md)                          | Move SQLite Engine from Metaengine Core to Separate Module                          | 2026-08-06 | Accepted                                                                                                                      |
| [0116](0116-layered-auto-projection.md)                           | Layered Auto-Projection                                                             | 2026-08-06 | Accepted (Layer 1 implemented)                                                                                                |
| [0117](0117-command-lifecycle-as-events.md)                       | Command Lifecycle as Event Streams                                                  | 2026-08-06 | Accepted                                                                                                                      |
| [0118](0118-badger-engine.md)                                     | Badger Engine (Pure-Go LSM)                                                         | 2026-08-06 | Accepted                                                                                                                      |
| [0119](0119-dgraph-engine.md)                                     | Dgraph Engine (Distributed Graph Database)                                          | 2026-08-06 | Proposed (design complete, implementation deferred)                                                                           |
| [0120](0120-aggregate-pushdown-architecture.md)                   | Aggregate Pushdown Architecture                                                     | 2026-08-08 | Accepted                                                                                                                      |
| [0121](0121-apply-layout-plan-post-construction.md)               | ApplyLayoutPlan Post-Construction Registration                                      | 2026-08-09 | Accepted                                                                                                                      |
| [0122](0122-withclock-injectable-time.md)                         | WithClock — Injectable Time for CRDT Testing                                        | 2026-08-09 | Accepted                                                                                                                      |
| [0123](0123-v5-unification-single-composition-root.md)            | v5 Unification — Single Composition Root, Universal Engines, Auto-Projection        | 2026-08-09 | Proposed                                                                                                                      |
| [0124](0124-operator-driven-layout-planning.md)                   | Operator-Driven Layout Planning                                                     | 2026-08-11 | Accepted                                                                                                                      |
| [0125](0125-developer-priority-is-layout-only.md)                 | Developer Priority Is Layout-Only                                                   | 2026-08-11 | Accepted                                                                                                                      |
| [0126](0126-metadata-generic-store-transforms-wal-unification.md) | Metadata Canonical Generic, Store Transforms, and WAL Unification                   | 2026-08-14 | Implemented                                                                                                                   |
| [0127](0127-deprecate-transport-modules.md)                       | Deprecate transport/* Modules — External Delivery via watermill/ + go-sse           | 2026-08-14 | Accepted                                                                                                                      |
| [0128](0128-extract-codec-and-remove-shim-modules.md)             | Extract codec/ to go-codec and Remove the Deprecated Shim Modules                   | 2026-08-14 | Implemented                                                                                                                   |
| [0129](0129-dgraph-engine-transactional-deferred.md)              | Dgraph Engine Does Not Implement Transactional (RunInTx) Yet                        | 2026-08-16 | Accepted                                                                                                                      |

| [0130](0130-durability-tier-mapping.md) | Durability-Tier Mapping (Engine × Tier → Mechanism) | 2026-08-29 | Accepted |
| [0131](0131-ulid-epoch-entropy.md) | ULID Generation Uses Epoch-Sharded Entropy (Not a Global Monotonic Reader) | 2026-08-29 | Accepted |
| [0132](0132-lsm-calibration-basis.md) | LSM Storage Calibration Measures Post-Flush, Pre-Compact | 2026-08-29 | Accepted |
| [0133](0133-readaggregate-cost-model-counterget.md) | ReadAggregate Cost Prices the CounterGet Path | 2026-08-30 | Accepted |
| [0134](0134-claim-token-ownership.md) | Per-Claimer Claim Tokens for ClaimingTimerStore | 2026-08-30 | Proposed (stub) |
| [0135](0135-materialized-views-operator-option.md) | Materialized Views as an Operator Option (Turso IVM) | 2026-09-07 | Accepted |
| [0136](0136-temporal-composability-contract.md) | The Temporal Composability Contract (Invertibility Ladder) | 2026-09-10 | Accepted |
| [0137](0137-health-driven-engine-deactivation.md) | Health-Driven Engine Deactivation | 2026-09-10 | Accepted |
| [0139](0139-v5-encryption-at-rest-configuration.md) | v5 Encryption-at-Rest Configuration | 2026-09-13 | Accepted |
| [0140](0140-vector-distance-semantics-contract.md) | Vector Distance-Semantics Contract (One Ranking, Every Engine) | 2026-09-16 | Accepted |
| [0141](0141-native-temporal-versioned-cells.md) | Native Temporal Versioned Cells (BigTable-Aligned) | 2026-09-18 | Accepted |
| [0142](0142-universal-storage-substrate.md) | Universal Storage Substrate (Every Durable Write Rides an Engine) | 2026-09-18 | Accepted |
| [0143](0143-engine-reset-never-deletes-the-journal.md) | Engine Reset Never Deletes the Journal | 2026-09-19 | Accepted |
| [0144](0144-deferclose-lives-in-tier0-record.md) | DeferClose Lives in Tier-0 record | 2026-09-20 | Accepted |
| [0145](0145-retry-idioms-are-per-concern.md) | Retry and Backoff Idioms Are Per-Concern, One Per Class | 2026-09-21 | Accepted |
| [0146](0146-no-federated-query-engine.md) | No Federated Query Engine — Replication Is the Cross-Domain Mechanism | 2026-09-24 | Accepted |
| [0147](0147-mesh-policy-enforcement-non-goal.md) | Mesh-Level Policy Enforcement Is an Explicit Non-Goal | 2026-09-24 | Accepted |
| [0148](0148-benchmark-gate-semantics.md) | Benchmark Gate Semantics — Noise, Provenance, and Refusal | 2026-09-25 | Accepted |
| [0149](0149-durable-checkpoints-and-dlq-by-events.md) | Durable Checkpoints and DLQ-by-Events in system.New | 2026-09-28 | Accepted |
| [0150](0150-engineconfig-singlewriter-advisory-lease.md) | EngineConfig.SingleWriter Advisory Lease | 2026-10-08 | Accepted |
| [0151](0151-goal-direction-evolutions-are-the-declaration.md) | Goal Direction — "Declare ONLY" Means Evolutions + Queries | 2026-10-08 | Accepted |
| [0152](0152-fleet-first-module-topology-v5-dual-support.md) | Fleet-First Module Topology and v5 Dual-Support Transition | 2026-10-08 | Accepted |
| [0153](0153-system-level-bdd-testing-harness-systemscenario.md) | System-Level BDD Testing Harness (`systemscenario`) | 2026-10-09 | Accepted |
| [0154](0154-deriver-async-dispatch-and-journal-tailed-host.md) | Deriver Async Dispatch Now, Journal-Tailed Deriver Host at v5 | 2026-10-09 | Accepted |
| [0155](0155-declarative-schema-evolution-t2-t1.md) | Declarative Schema Evolution — Named Upcast Ops (T2) + DomainConfig Declaration (T1) | 2026-10-09 | Accepted |
| [0156](0156-graph-edge-labels-at-v5.md) | Graph Edge Labels at v5 | 2026-10-10 | Proposed |
| [0157](0157-engine-fleet-operation-two-level-story.md) | Engine Fleet Operation — Compile-Time Import Selection, Runtime cqrs.yaml | 2026-10-10 | Proposed |
| [0158](0158-idempotency-retirement-engine-dedupstore.md) | Retire `idempotency/{kvstore,sqlstore}` — the engine `DedupStore` capability is the dedup primitive | 2026-10-12 | Accepted |
| [0159](0159-go-native-architecture-reference-html-export.md) | Publish the architecture reference as self-contained HTML, rendered in Go | 2026-10-17 | Accepted |
| [0160](0160-architecture-reference-selections-kind-id-selectors.md) | Architecture-reference selections select resources by kind and id, not by custom properties | 2026-10-17 | Accepted |
| [0161](0161-encoded-ingress-producer-codec.md) | Encoded ingress decodes with the producer's codec, not a schema-free JSON transcode | 2026-10-24 | Accepted |
| [0162](0162-metaengine-v5-seven-package-split.md) | Metaengine v5 splits into seven packages instead of one 829-symbol package | 2026-10-26 | Proposed |
| [0163](0163-schema-compatibility-structural-differ-over-cue.md) | Schema compatibility is a structural differ over the schema model, not a CUE subsume | 2026-11-02 | Accepted |
| [0164](0164-per-group-projection-caps.md) | Per-group projection caps: WithCapPerGroup bounds each key group under the WithCap global ceiling | 2026-11-05 | Accepted |
| [0165](0165-standard-deployment-topology-filler-config-ladder-nixos-module.md) | Standard deployment topology — a data filler, a config-format ladder, and a first-party NixOS module | 2026-11-08 | Accepted |
| [0166](0166-one-streamref-id-struct-canonical-record-aliases.md) | One StreamRef — the id struct is canonical, record aliases it | 2026-11-08 | Proposed |
| [0167](0167-idempotency-retirement-system-dedup-facade.md) | Retire idempotency/{kvstore,sqlstore} — dedup moves behind system over metaengine.DedupStore | 2026-11-15 | Proposed |
| [0168](0168-cqrs-gen-derives-message-wiring.md) | cqrs-gen derives message wiring for the composition root | 2026-11-26 | Accepted |
| [0169](0169-search-ladder-and-operator-embedder.md) | Search is a ladder of kinds, and embeddings belong to the operator | 2026-11-28 | Accepted |
| [0170](0170-owner-policy-defaults-and-fallback.md) | Owner policy: the best architecture is the default, and a fallback needs an accepted reason | 2026-11-28 | Accepted |
| [0171](0171-causal-edges-recorded-at-the-composition-root.md) | Causal edges are recorded where the composition root wires them | 2026-12-09 | Proposed |

> **Note:** ADRs 0036, 0041, and 0138 were never assigned (gaps in numbering).
