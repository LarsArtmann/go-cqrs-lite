# cqrs-lint Improvement Ideas

> **HISTORICAL IDEAS BACKLOG.** Generated from a deep analysis of **45 consumer
> projects** (21 analyzed from source code on disk). Many ideas have since been
> implemented — see `cqrs-lint rules` for the current rule count (206 rules
> across 10 categories at last reconciliation; the CLI is the single source of
> truth, this file is a point-in-time snapshot). Remaining open items are
> candidates for future rule additions. Struck-through items are done.
>
> **Mission (2026-10-09):** cqrs-lint exists to drive consumer projects toward
> maximal, MOST-MODERN go-cqrs-lite usage — every idea here is evaluated
> against that goal; the scorecard's teeth are the point, never the problem
> (see README § Scorecard for the credit/waiver/modernity machinery).

> Generated from a deep analysis of **45 consumer projects** (21 analyzed from source code on disk).
> Each idea is grounded in a real anti-pattern observed in one or more consumer codebases.
> The rule count and ID enumeration at authoring time: **186 rules**. Live count: `cqrs-lint rules` / [RULES.md](v4/RULES.md) (generated; 206 at last reconciliation).
>
> **206 ideas** organized by category. Each idea links to the consumer project(s) where the pattern was observed.

---

## Table of Contents

1. [Correctness Bug Detection (C-series)](#1-correctness-bug-detection-c-series)
2. [API Misuse & Feature Gaps (A-series)](#2-api-misuse--feature-gaps-a-series)
3. [Boilerplate & Productivity (B-series)](#3-boilerplate--productivity-b-series)
4. [Architecture & Design (E-series)](#4-architecture--design-e-series)
5. [Consistency & Style (D-series)](#5-consistency--style-d-series)
6. [Security & Compliance (S-series)](#6-security--compliance-s-series)
7. [Performance & Efficiency (P-series)](#7-performance--efficiency-p-series)
8. [Version & Migration Health (V-series)](#8-version--migration-health-v-series)
9. [Testing & Quality (T-series)](#9-testing--quality-t-series)
10. [Feature Adoption Coaching (F-series)](#10-feature-adoption-coaching-f-series)
11. [Linter DX & Infrastructure](#11-linter-dx--infrastructure)

---

## Consumer Project Reference

| Tier               | Projects                                                                                                                      | Description                          |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ |
| **Power users**    | Kernovia, Standup-Killer, DiscordSync, SwettySwipperWeb                                                                       | Use 10-15+ modules, deep integration |
| **Framework**      | cqrs-htmx (+ usermgmt, dashboardui)                                                                                           | Wraps go-cqrs-lite for ~20 consumers |
| **Medium direct**  | bank-sync, browser-history, github-local-sync, go-localsync, InboxClean, crush-daily, timesheets                              | Direct imports of 5-15 modules       |
| **Light/indirect** | Cyberdom, CV, KeyHolderAI, accountability-system, go-plugin-mvp, overview, storbi, standard-bug-tracking-schema, KeyCountdown | Minimal or transitive usage          |

---

## 1. Correctness Bug Detection (C-series)

### Existing rule gaps (improvements to current rules)

1. ~~**C006 should catch `ver+1` and `version.Int()+1` directly in event creation** — Kernovia uses `ver+1` in `event.NewEvent(..., ver+1, data)` (stack.go:469), Standup-Killer uses `event.Version(version.Int()+1)` (decide.go:29). Verify C006 covers both forms and also catches `event.Version(ver+1)`.~~ done at `ec402374`

2. ~~**C017: In-memory snapshot store with persistent event store** — Kernovia pairs a SQLite event store with `memory.NewMemorySnapshotStore()` — snapshots are lost on restart, making the snapshot optimization useless and potentially causing consistency issues on recovery. Detect: snapshot store type is memory when event store is persistent (SQLite/Postgres/Pebble).~~ done at `b31eb572` (false-positive fix at `19e9bb9c`: now skips files that also use `memory.NewMemoryStore()` for the event store)

3. ~~**C018: Silent journal fallback to empty store** — cqrs-htmx's `journalFromStore` falls back to `memory.NewMemoryStore()` when the store doesn't implement `event.Journal`, meaning projections replay from an empty journal with NO error or warning. Detect: `memory.NewMemoryStore()` used as a journal fallback in a type switch / type assertion chain.~~ done at `c165b2e8`

4. ~~**C019: Multiple Repository instances for the same aggregate** — browser-history creates 3 separate `decider.NewRepository` instances for the same aggregate state type (handlers.go:87,143,189). This defeats load coalescing (singleflight) and wastes memory. Detect: >1 `NewRepository` call with the same state type parameter.~~ done at `b31eb572`

5. ~~**C020: Panic in read model / projection handler** — Standup-Killer's `readmodel.go:184` calls `panic` on ID parse failure inside a SubscribeAll handler. A panic in a projection handler can crash the entire projection host or bus. Detect: `panic()` call inside a function that implements `projection.Projection.Handle` or is used as a bus subscriber.~~ done at `b31eb572`

6. ~~**C021: Mutex held during payload decode** — crush-daily's ReadModelStore holds `sync.Mutex` during `DecodePayloadAuto` (setup.go:135-188). This serializes all event processing unnecessarily. Detect: `Lock()`/`RLock()` call followed by `DecodePayloadAuto` or `json.Unmarshal` before `Unlock()`.~~ done at `c165b2e8`

7. ~~**C022: Context ignored in handler (`_ = ctx`)** — crush-daily's Handle method ignores the context (setup.go:185). C016 exists for `context.Background()` but not for `_ = ctx` — the context is explicitly discarded. Detect: `_ = ctx` or `ctx` assigned to `_` inside a function with a `context.Context` parameter.~~ done at `1422f8e2`

8. ~~**C023: Shutdown error ignored** — go-appkit's `Shutdown` ignores `host.Stop()` error (`eventservice.go:117`: `_ = es.host.Stop()`). The projection host may have pending events that are lost. Detect: `_ =` assignment on `.Close()`, `.Stop()`, `.Shutdown()` return values. Extends C015 (unchecked Close) to lifecycle methods.~~ done at `3285a3e7`

9. ~~**C024: Dual-write read model without rollback** — cqrs-htmx's SQL read model mutates in-memory state before `syncToSQL` (sql_readmodel.go:98-103). If SQL write fails, in-memory and SQL diverge with no rollback. Detect: in-memory mutation followed by `syncToSQL`/`WriteToSQL`/DB write in same handler without transaction/rollback.~~ done at `c165b2e8`

10. ~~**C025: `fmt.Errorf` without `%w` in CQRS error paths** — D006 catches this in general, but several projects (browser-history otel.go:50,58) use bare `fmt.Errorf` in CQRS-adjacent code. Tighten D006 to flag `fmt.Errorf` without `%w` in files that import go-cqrs-lite modules.~~ done at `d84eb572`

11. ~~**C026: Idempotency TTL mismatch** — bank-sync defines `idempotencyTTL = 5 * time.Minute` (infrastructure.go:38) but passes `24*time.Hour` to the middleware (infrastructure.go:270) — the constant is dead/misleading code. Detect: named TTL constant that differs from the value actually passed to `idempotency.NewMemoryStore` or `middleware.CommandIdempotency`.~~ done at `d84eb572`

12. ~~**C027: Bus subscription started alongside projectionhost** — InboxClean starts a projection host AND has separate bus subscriptions active. If both subscribe to the same events, duplicate processing occurs. Detect: both `projectionhost.New`/`host.Start` and `bus.Subscribe`/`bus.SubscribeAll` for overlapping event types in the same codebase.~~ done at `d84eb572`

---

## 2. API Misuse & Feature Gaps (A-series)

### Existing rule improvements

13. ~~**A002 should detect `marshalPayload` helper pattern** — github-local-sync (events.go:95-103) and InboxClean (decide.go:107-115) both have a `marshalPayload` function that calls `json.Marshal` and passes the result to `event.NewEvent`. The current A002 detector may miss this indirection. Add detection of the two-step pattern.~~ done at `748a8cb4`

14. ~~**A014 should flag ALL `event.NewEvent` calls, not just some** — Many projects (Standup-Killer, github-local-sync, InboxClean, Kernovia) use `event.NewEvent` instead of `event.New`. Verify the rule catches every call site, not just those in certain function name patterns.~~ done at `8ddf364a` (verified: A014 uses ast.Inspect on all call expressions, no function name filtering)

15. ~~**A016 should be context-aware about idempotency** — The rule currently checks for idempotency middleware. Extend: if the project uses `idempotency.NewMemoryStore` directly (like Kernovia's custom store), note that the library module exists. If the project defines its OWN idempotency store interface, flag it.~~ done at `8ddf364a` (A016 now detects idempotency.NewMemoryStore and QueryIdempotency)

16. ~~**A017 should check for snapshot strategy, not just store** — Standup-Killer creates repos with `WithSnapshotStore` but no `WithSnapshotStrategy`. The store is useless without a strategy. Detect: `WithSnapshotStore` without `WithSnapshotStrategy`.~~ done at `8ddf364a` (A017 now flags WithSnapshotStore without WithSnapshotStrategy at warning severity)

### New rules

17. ~~**A020: Custom event.Bus reimplementation** — Kernovia (memory_bus.go:19) and timesheets (NewSyncBus) reimplement `event.Bus` instead of using `watermill.NewEventBus()` or the library's memory bus. Detect: a struct implementing `Subscribe`, `SubscribeAll`, `Use`, `UsePublish`, `Close` that is NOT from go-cqrs-lite or watermill.~~ done at `c9c2fe86` (A020 detects structs with 4+ of 6 bus methods including UsePublish)

18. ~~**A021: Custom event.Store reimplementation** — accountability-system (memory.go) reimplements `event.Store` instead of using `storage/memory.MemoryStore`. Detect: a struct implementing `Save`, `Load`, `LoadFromVersion` that is not from a go-cqrs-lite storage module.~~ done at `c9c2fe86` (A021 detects structs with Save+Load+LoadFromVersion)

19. ~~**A022: Raw `otel.Tracer()` instead of `cqrsotel`** — standard-bug-tracking-schema uses `otel.Tracer("event-sourcing/adapter")` instead of `cqrsotel.NewTracer("app")`. The library's `otel/` module provides re-exports with CQRS-specific span names and views. Detect: direct `otel.Tracer()`/`otel.Meter()` call in files that import go-cqrs-lite modules.~~ done at `c9c2fe86` (A022 detects otel.Tracer/otel.Meter in CQRS-importing files)

20. ~~**A023: Custom in-memory snapshot store** — cqrs-htmx usermgmt reimplements MemorySnapshotStore (snapshot.go:89-173, ~80 LOC) instead of using `storage/memory.NewMemorySnapshotStore()`. Detect: a struct implementing `SnapshotSink`/`SnapshotSource` methods that is not from go-cqrs-lite.~~ done at `c9c2fe86` (A023 detects structs with "Snapshot" in name + Save+Load methods)

21. ~~**A024: Decorative event sourcing (decider shape, no wiring)** — storbi has state folding and event types but never creates an event store, bus, or repository. The decider pattern is imported but the pipeline is never wired. Detect: imports `event/`, `decider/` but no `event.New`/`event.NewEvent` calls and no `decider.NewRepository` / `decider.NewTypedRepository`.~~ done at `c9c2fe86` (A024 detects event/decider imports without New/NewEvent/NewRepository calls)

22. ~~**A025: Command/query only, no events** — KeyHolderAI imports `command` and `query` but has no event sourcing, no decider, no event store. It uses CQRS dispatchers as a thin service layer. Flag: this may be intentional (CQRS without ES), but suggest event sourcing for audit trail.~~ done at `c9c2fe86` (A025 detects command+query imports without event/decider)

23. ~~**A026: Event bus only, no CQRS pipeline** — Cyberdom uses only `event` and `watermill` with no command dispatcher, decider, or query handler. It's using go-cqrs-lite as a bare event bus. Flag: suggest adding command/query separation for a fuller CQRS architecture.~~ done at `c9c2fe86` (A026 detects event+watermill imports without command/decider/query)

24. ~~**A027: `event.WithCodec` repeated on every event** — crush-daily calls `event.WithCodec(codec.JSONCodec{})` on every single `event.New` call (decider.go:33,71,101,126). The codec should be set once via `event.DefaultCodec` or at the repository/bundle level. Detect: `event.WithCodec` appearing 3+ times in the same file.~~ done (A027 detects `event.WithCodec` 3+ times in one file, suggests `event.DefaultCodec`)

25. **A028: cqrs-htmx used only for HTTP middleware** — Skipped: too project-specific. cqrs-htmx is a separate framework, not a go-cqrs-lite module. The analyzer cannot detect it without hardcoding a specific external import path.

26. ~~**A029: `bus.UsePublish` is a stub returning nil** — accountability-system's custom bus has `UsePublish` that returns `nil` (no middleware chain). Detect: `func ... UsePublish(...) error { return nil }` in a struct implementing `event.Bus`.~~ done at `c9c2fe86` (A029 detects UsePublish methods with body `return nil`)

27. ~~**A030 (original): In-memory checkpoint store with persistent event store** — Covered by C017, which detects `NewMemoryCheckpointStore` from the `memory` package paired with a persistent event store. Test coverage added (`TestC017_InMemCheckpointStoreWithPersistentStore`). Note: ID A030 was later reused for "incomplete snapshot configuration" (item 185); this idea was never implemented as a standalone rule.~~

28. ~~**A031: In-memory DLQ with persistent event store** — Covered by C017, which detects `NewMemoryDeadLetterStore` from the `projectionhost` package paired with a persistent event store. Test coverage added (`TestC017_InMemDeadLetterStoreWithPersistentStore`).~~

---

## 3. Boilerplate & Productivity (B-series)

### New rules

29. ~~**B016: Manual checkpoint replay table** — browser-history manually creates a checkpoint table and replay logic (server.go:351-387) that duplicates `projectionhost.Host`. Detect: SQL table named `checkpoint`/`projection_offset` + manual `ReadFrom`/`ReadAll` loop.~~ done at `0ba9686e`

30. ~~**B017: Manual read model rebuild from scratch** — crush-daily rebuilds the entire read model from scratch on every startup (setup.go:43-62). No checkpoint, no incremental catch-up. Detect: `Rehydrate`/`Rebuild`/`Replay` method that loads ALL events from the store on startup.~~ done at `0ba9686e`

31. ~~**B018: Repeated bus.Subscribe boilerplate** — bank-sync has 5 projections each subscribing with the same error-wrapping pattern (projections.go). Detect: 3+ `bus.Subscribe` calls with identical error-handling structure in the same file.~~ done at `0ba9686e`

32. ~~**B019: O(n^2) read model (repo.Load per event)** — timesheets' read model calls `repo.Load` on every event in the SubscribeAll handler (cqrs.go:82). For N events this is O(N^2) because Load re-reads all prior events each time. Detect: `repo.Load` or `repository.Load` call inside a `bus.SubscribeAll` handler.~~ done at `0ba9686e`

33. ~~**B020: Manual legacy field upcasting** — go-localsync manually upcasts legacy fields at decode time (item_adapter.go:57-115) instead of using `schema.Upcaster`/`schema.VersionedStore`. Detect: field-renaming or field-defaulting logic in a decode/unmarshal function that is NOT inside a `schema.NewUpcaster` callback.~~ done at `0ba9686e`

34. ~~**B021: Missing `StrictApply` / `decider.StrictApply`** — 6 of 8 medium consumers use plain `fold` or `apply` instead of `decider.StrictApply`. Without it, unknown event types are silently ignored (related to C003, but for the recommendation side). Detect: `decider.Decider` with `Fold:` set to a function that does NOT call `decider.StrictApply`.~~ done at `0ba9686e`

35. ~~**B022: Manual correlation enricher instead of `CommandCausalityEnricher`** — crush-daily uses a custom `correlation.ContextEnricher()` (setup.go:225) instead of `decider.CommandCausalityEnricher`. Detect: custom enricher function passed to `decider.NewRepository` that is not `decider.CommandCausalityEnricher`.~~ done at `4bcb8267`

36. ~~**B023: Missing command middleware entirely** — timesheets, go-localsync, and storbi have ZERO command middleware (no recovery, no logging, no retry). A panic in any command handler crashes the process. Detect: `command.Dispatcher` with no `.Use()` calls.~~ done at `4bcb8267`

37. ~~**B024: Missing event bus recovery middleware** — Several projects don't use `middleware.EventRecovery`. A panic in a bus handler can crash the entire bus. Detect: `event.Bus` or `watermill.NewEventBus` with no `middleware.EventRecovery` / `middleware.NewRecovery` in the middleware chain.~~ done at `4bcb8267`

38. ~~**B025: Missing state cache on repository** — Most projects don't use `decider.WithStateCache`. For hot streams, incremental loads are 7.4x faster. Detect: `decider.NewRepository` without `WithStateCache` option, especially for aggregates with high event counts.~~ done at `4bcb8267`

39. ~~**B026: Manual event type registration instead of catalog** — Many projects define event types as string constants but never register them with `catalog.NewBuilder`. Event documentation and OpenAPI/AsyncAPI generation is unavailable. Detect: 3+ event type string constants with no `catalog` import.~~ done at `4bcb8267`

---

## 4. Architecture & Design (E-series) — DONE (8/8 new rules E008-E015)

### New rules

40. ~~**E008: cqrs-htmx primary path bypasses stack presets** — cqrs-htmx's `NewService` uses `buildDeciderRepositories` (manual) instead of `buildStackRepositories` (stack presets). The most common consumer path doesn't benefit from stack's opinionated defaults. Detect: `decider.NewRepository` called directly when `stack.Bundle` is available in the same module.~~ done (architecture/e008_e011.go)

41. ~~**E009: No HTTP integration for CQRS** — standard-bug-tracking-schema has a full ES setup but no HTTP transport layer (no cqrs-htmx, no transport/http). Commands/queries can only be dispatched programmatically. Detect: `command.Dispatcher` + `query.Dispatcher` with no HTTP handler registration.~~ done (architecture/e008_e011.go)

42. ~~**E010: Event capture without domain validation** — DiscordSync captures Discord events directly into the store without command/decider validation. There's no domain rule enforcement before persistence. Flag: this is a valid pattern for external event ingestion, but suggest wrapping in a command for validation.~~ done (architecture/e008_e011.go)

43. ~~**E011: Adapter layer between decider and command handlers** — standard-bug-tracking-schema has an `EventSourcingAdapter` that bridges decider output to command handlers. KeyCountdown has a `BusAdapter` with double event conversion (211+ LOC). Excessive adapter layers add indirection. Detect: >2 layers between `command.Handler` and `decider.Repository.Execute`.~~ done (architecture/e008_e011.go)

44. ~~**E012: Dual-write migration bus without completion criteria** — Kernovia has a `dual_write_bus.go` that publishes to both legacy and new systems, but no mechanism to detect when the migration is complete or disable the dual-write. Detect: dual-write pattern (publishing to 2+ buses) without a feature flag or completion check.~~ done (architecture/e012_e013.go)

45. ~~**E013: Signing configured but disabled by default** — Kernovia has full signing infrastructure (signing.go) but `DefaultSignerConfig()` sets `Enabled: false`. The security infrastructure is present but inert. Detect: signing/encryption setup code present but disabled via a config flag defaulting to false.~~ done (architecture/e012_e013.go)

46. ~~**E014: No read-your-writes consistency** — Several projects (crush-daily, timesheets) don't wait for projection drain before responding to commands. The read model may be stale when the command handler returns. Detect: `host.Start` / projection setup without `waitForDrain` or blocking call.~~ done (architecture/e014_e015.go)

47. ~~**E015: Watermill EventBus without ordered delivery** — Projects using `watermill.NewEventBus()` should verify that ordered delivery is configured for projections. The library's EventBus uses `BlockPublishUntilSubscriberAck=true` by default, but custom configurations may break this. Detect: watermill EventBus config with `BlockPublishUntilSubscriberAck=false`.~~ done (architecture/e014_e015.go)

---

## 5. Consistency & Style (D-series) — DONE (5/5 new rules + D011 pre-existing)

### New rules

48. ~~**D007: Inconsistent event creation API (`event.New` vs `event.NewEvent`)** — Kernovia uses both `event.New` and `event.NewEvent` in the same codebase. Detect: both APIs used in the same project; recommend standardizing on `event.New`.~~ done (consistency/d007_d008_d013.go)

49. ~~**D008: Inconsistent codec usage** — github-local-sync uses `event.DecodePayload[T](evt, p.codec)` (explicit codec) in projections but `event.DecodePayloadAuto` in folds. Mixing explicit and auto decode is inconsistent. Detect: both `DecodePayload[` and `DecodePayloadAuto[` in the same project.~~ done (consistency/d007_d008_d013.go)

50. ~~**D009: Inconsistent Close detection pattern** — cqrs-htmx uses `io.Closer` in one place (es_setup.go:117) and anonymous `interface{ Close() error }` in another (service_core.go:430) for the same operation. Detect: multiple patterns for the same interface check.~~ done (consistency/d009_d010.go)

51. ~~**D010: Generic error code `"internal"`** — cqrs-htmx uses `errorfamily.WrapTransient(err, "internal", ...)` instead of a descriptive namespaced code. Detect: `"internal"` used as an error code in `errorfamily.Wrap*` calls.~~ done (consistency/d009_d010.go)

52. ~~**D011: Nil payload events** — InboxClean passes `nil` as event payload for toggle events (decide.go:25). This creates events with empty payloads that can't be decoded. Detect: `event.NewEvent`/`event.New` with `nil` as the payload argument.~~ done (existing rule)

53. ~~**D013: Schema version not stamped on events** — Most projects don't use `event.WithSchemaVersion()`. Without it, schema evolution (upcasting) is impossible to implement retroactively. Detect: `event.New`/`event.NewEvent` calls without `event.WithSchemaVersion` in the options.~~ done — implemented as D013 (D012 was already taken by raw-print-in-handler; consistency/d007_d008_d013.go)

---

## 6. Security & Compliance (S-series)

### New rules

54. **S004: PII data without encryption (field-level)** — browser-history stores browsing history (URLs, timestamps) without encryption. Detect: event payload structs with fields named `url`, `email`, `phone`, `address`, `ssn`, `token`, `password`, `apikey` when no encryption module is imported.

55. ~~**S005: Event signing available but disabled** — Kernovia has `signing.go` with `DefaultSignerConfig()` setting `Enabled: false`. Detect: signing module imported but signer construction guarded by a boolean flag that defaults to false.~~ done (security/s005.go) — detects `if cfg.SigningEnabled { signing.NewHMAC(...) }` pattern where the bool field defaults to false; suppressed when signing is also used unconditionally or the flag has an explicit `true` default

56. ~~**S006: Financial data without encryption** — bank-sync uses AES-256-GCM encryption (gold standard), but other financial projects (timesheets) store financial data without encryption. Detect: monetary field names (amount, price, balance, salary) without encryption module import.~~ done (security/s006.go) — tiered indicator system (strong/medium/weak), serialization-tag gate, module-scope encryption absence check. **Precision fix (2026-07-30):** removed short indicators `pan` and `aba` — they matched common substrings (`panel`, `database`) producing false ERRORs on every consumer with those words. Replaced with long-form `primaryaccountnumber`.

57. ~~**S007: In-memory session/token store** — cqrs-htmx defaults to `NewInMemorySessionStore()`. Session tokens are lost on restart, forcing re-authentication. Detect: in-memory session/token store used in production server context.~~ done (security/s007.go)

---

## 7. Performance & Efficiency (P-series)

> P001 and P007 are the original rules. P006, P008, P009, P010 are implemented. P002-P005 are NOT-DO (duplicates of B017, B025, A017, P010).

58. ~~**P001: O(N^2) read model via repo.Load in projection** — timesheets' projection calls `repo.Load` on every event (cqrs.go:82). For N events, this is O(N^2) because each Load re-reads all prior events. Suggest projecting directly from event payloads.~~ done (existing rule)

59. **NOT-DO/DUPLICATE — P002: Full read model rebuild on every startup** — crush-daily rebuilds the entire read model from scratch on every startup (setup.go:43-62). With 10K events, this adds seconds to startup time. Suggest checkpoint-based incremental catch-up via projectionhost. _(Overlaps with B017, which is done.)_ **Duplicate of B017** (`b016_b017.go:100`) — B017 already detects `Rehydrate`/`Rebuild`/`Replay` methods calling `ReadAll` and suggests `projectionhost.Host` + checkpoint store. The entry itself notes the overlap.

60. ~~**P003: Mutex held during payload decode** — crush-daily holds `sync.Mutex` during `DecodePayloadAuto` (setup.go:135-188). Decode is CPU-bound and doesn't need lock protection. Suggest decoding outside the lock, then acquiring the lock only for the map mutation.~~ done at `c165b2e8` (covered by C021, implemented in the correctness category instead of performance)

61. ~~**P004: Multiple repository instances for same aggregate** — browser-history creates 3 `decider.NewRepository` instances for one aggregate type (handlers.go:87,143,189). Each instance has its own singleflight group and state cache. Suggest sharing one repository.~~ done at `b31eb572` (covered by C019, implemented in the correctness category instead of performance)

62. **NOT-DO/DUPLICATE — P005: No state cache on hot aggregate** — For aggregates with high event counts (>100 events/stream), the lack of `decider.WithStateCache` means every command triggers a full stream load. Suggest `WithStateCache` + snapshot strategy. **"Hot" (>100 events) is a runtime property a static analyzer cannot observe.** The statically-detectable part (no `WithStateCache`) is already covered by B025 (fires on every `NewRepository` missing it), A017 (missing snapshot strategy), and P010 (large state heuristic). Adding P005 would duplicate B025 or claim knowledge it can't have.

63. ~~**P006: Polling loop for drain check** — cqrs-htmx's `waitForDrain` polls every 10ms (es_projection_setup.go:150-192). A channel/callback would be zero-latency. Flag: polling loop with <100ms interval for state-change detection.~~ done

64. ~~**P007: Manual retry loop with bit-shift backoff** — DiscordSync has a hand-rolled `appendWithRetry` (storage.go:207-241) with `baseBackoff << time.Duration(attempt-1)` bitshift. This has a subtle bug: left-shifting a Duration shifts the nanoseconds representation. Suggest `retry.Do` from the library.~~ done (existing rule)

65. ~~**P008: Projection host WithBatchSize not set** — InboxClean sets batch size 500 but most projects don't set it at all, defaulting to whatever the library default is. For large event streams, the batch size significantly affects throughput. Flag: `projectionhost.New` without `WithBatchSize`.~~ done

66. ~~**P009: JSON codec for large payloads** — Projects with large event payloads (DiscordSync's message events) should use CBOR for ~35% smaller payloads. Detect: event payload structs with many fields (>10) or `[]byte` fields using JSON codec.~~ done

67. ~~**P010: No snapshot strategy on large aggregates** — Projects with aggregates that could accumulate >100 events should configure snapshot strategy. Detect: aggregate with >50 events in the stream without `WithSnapshotStrategy`.~~ done

---

## 8. Version & Migration Health (V-series)

> All 6 V-series rules are now implemented (V001-V006).

68. ~~**V001: v3 and v4 modules mixed in the same project** — go-plugin-mvp imports v3 modules directly while cqrs-htmx is v4. go-appkit is entirely v3. Detect: both `go-cqrs-lite/.../v3` and `go-cqrs-lite/.../v4` import paths in the same go.mod.~~ done (existing rule, detects mixed v3/v4 import paths in `.go` files)

69. ~~**V002: Unpinned go-cqrs-lite version** — Several projects (sec, SwettySwipperWeb for some modules) use `(unpinned)` versions. Detect: go-cqrs-lite dependency without a specific version tag.~~ done — detects pseudo-versions (`v0.0.0-*`) in go.mod requires; flags each with a `go get ...@latest` suggestion

70. ~~**V003: Version lag behind latest** — Many projects are on v4.0.x or v4.1.x while latest is v4.2.0+. Detect: go-cqrs-lite version more than 2 minor versions behind the latest known release.~~ done — checks direct (non-indirect) v4 requires against `latestKnownMinor` (currently 3 = v4.3.x); hardcoded constant needs manual bumps

71. ~~**V004: Vendored copy of go-cqrs-lite** — go-plugin-mvp has a vendored `third_party/go-cqrs-lite-eventtest` workaround. A019 exists for vendored copies; extend to detect `third_party` directory copies.~~ done — detects Go files in `third_party/` directories with go-cqrs-lite imports (extends A019 which covers `vendor/`)

72. ~~**V005: eventtest pseudo-version mismatch** — go-plugin-mvp vendors eventtest because the published version doesn't match the stack version requirement. Detect: vendored eventtest package alongside go-cqrs-lite imports.~~ done — detects vendored `eventtest` (in `third_party/` or `vendor/`) alongside regular go-cqrs-lite imports

73. ~~**V006: Mixed direct/indirect version pins** — Some projects pin event/v4 at v4.2.0 directly but get v4.1.0 transitively through cqrs-htmx. Detect: direct require with different version than the indirect require for the same module.~~ done — groups non-pseudo requires by major version, flags when >1 distinct version exists within a group; reports on the lowest version line

---

## 9. Testing & Quality (T-series)

> All 8 T-series rules are now implemented (T001-T008).

74. ~~**T001: No scenario tests for deciders** — Only Standup-Killer, DiscordSync, SwettySwipperWeb, and KeyCountdown use `scenario/v4`. Most projects with deciders have no BDD tests. Detect: `decider.Decider` defined but no `scenario.Given` calls in test files.~~ done — implemented in `pkg/rules/testrules/t001_t002.go`

75. ~~**T002: No scenario tests for projections** — Only DiscordSync uses `scenario.GivenProjection`. Detect: `projection.Projection` implementations with no `scenario.GivenProjection` in test files.~~ done — implemented in `pkg/rules/testrules/t001_t002.go`

76. ~~**T003: No eventtest imports** — Projects with event stores should use `event/v4/eventtest` for fake stores/buses in tests. Only 9 projects import testutil, 20 import eventtest. Detect: event store usage with no eventtest import.~~ done — implemented in `pkg/rules/testrules/t003_t004.go`

77. ~~**T004: No golden/snapshot tests** — Projects with catalog/documentation generation should snapshot-test their output. Detect: `catalog` usage with no `go-snaps` / `snaps` import.~~ done — implemented in `pkg/rules/testrules/t003_t004.go`

78. ~~**T005: Projection without error-handling test** — Projections should have tests for malformed payloads and unknown event types. Detect: `projection.Projection` with no test for `ThenError` or error-path assertions.~~ done — implemented in `pkg/rules/testrules/t005_t006.go`

79. ~~**T006: Decider test without conflict-path test** — Standup-Killer tests both success AND conflict paths (ThenError). Most projects only test happy paths. Detect: `scenario.Given` with `Then` but no `ThenError` for the same decider.~~ done — implemented in `pkg/rules/testrules/t005_t006.go`

80. ~~**T007: No integration test for event round-trip** — Projects with event stores should test save→load→publish round-trips. Detect: event store usage with no test that calls both Save and Load on the same stream.~~ done — implemented in `pkg/rules/testrules/t007_t008.go`

81. ~~**T008: Test files import production event store** — Tests should use `eventtest.FakeStore` or `storage/memory.MemoryStore`, not the production store. Detect: test files importing `storage` or `storage/turso` (production stores) instead of test utilities.~~ done — implemented in `pkg/rules/testrules/t007_t008.go`

---

## 10. Feature Adoption Coaching (F-series) — DONE (17/17)

> All 17 F-series rules implemented in `pkg/rules/adoption/`. New "adoption" category.
> Each rule fires at most once per project at SeverityInfo with actionable suggestions.

82. ~~**F001: No tombstone soft-delete** — Only github-local-sync uses `event.MarkTombstone`. Projects with delete operations should use tombstone metadata for soft-delete. Detect: function/method named `Delete*` in a project with events but no `MarkTombstone` usage.~~ done

83. ~~**F002: No catalog/documentation** — Only DiscordSync, bank-sync, github-local-sync, crush-daily, Kernovia (stub) use catalog. Most projects have no event documentation. Detect: 3+ event types with no `catalog.NewBuilder` usage.~~ done

84. ~~**F003: No OTel tracing** — Only 6 projects import `otel/v4`. The rest have zero distributed tracing. Detect: server-mode project (feature profile) with no OTel import.~~ done

85. ~~**F004: No Prometheus metrics** — Only DiscordSync, crush-daily, SwettySwipperWeb use Prometheus. Detect: server-mode project with no Prometheus import.~~ done

86. ~~**F005: No schema upcasters** — Only bank-sync, Kernovia, DiscordSync use schema upcasters. Projects with evolving event schemas should plan for upcasting. Detect: event payloads with version >1 but no `schema.NewUpcaster`.~~ done

87. ~~**F006: No encryption for sensitive data** — Only bank-sync and Kernovia (disabled) use encryption. Detect: event payloads with PII field names and no encryption import.~~ done

88. ~~**F007: No idempotency middleware** — Many projects with command dispatchers don't use idempotency. Detect: `command.Dispatcher` with no idempotency middleware in server/async mode.~~ done

89. ~~**F008: No CBOR codec** — Most projects default to JSON. For event-heavy systems, CBOR is ~35% smaller. Detect: high event volume (many event types) with JSON codec default.~~ done

90. ~~**F009: No scheduling module** — No project uses `scheduling/v4` despite it being available for deadline timers ("cancel order after 30 min"). Detect: domain with time-based business rules (deadlines, expirations, timeouts) with no scheduling import.~~ done

91. ~~**F010: No graph projections** — Only Kernovia and Standup-Killer import `graph/v4`. Projects with relationship-heavy domains (social networks, org charts) could benefit. Detect: domain with recursive traversal queries and no graph import.~~ done

92. ~~**F011: No relational projections** — Only DiscordSync and github-local-sync use relational projections. Projects with multi-table writes per event should use `storage.RelationalProjection`. Detect: multiple SQL INSERT/UPDATE statements in a single projection handler.~~ done

93. ~~**F012: No deriver module** — No project uses `deriver/v4`. Projects that derive commands from events (saga-like patterns) should use it. Detect: bus.SubscribeAll handler that dispatches commands based on events.~~ done

94. ~~**F013: No transport/http or transport/grpc** — Most projects don't use the transport modules. Projects that need remote dispatch should use them instead of hand-rolled HTTP/gRPC handlers. Detect: manual HTTP handler for command/query dispatch.~~ done

95. ~~**F014: No kv.Cache** — Projects using `kv.TypedStore` without `kv.Cache` miss the caching layer. Detect: `kv.NewTypedStore` without `kv.NewCache`.~~ done

96. ~~**F015: No metaengine** — Only Kernovia uses metaengine. Projects with complex query patterns could benefit from the cost-based planner. (Low priority — metaengine is early stage.)~~ done

97. ~~**F016: No listing module for stream management** — Projects with many event streams should use `listing.StreamListing` for stream status tracking. Detect: >5 aggregate types with no listing import.~~ done

98. ~~**F017: No dedup module** — The `dedup` ring buffer is imported by many projects indirectly but rarely used directly. Projects with at-least-once delivery should use it explicitly. Detect: bus subscription without dedup module.~~ done

---

## 11. Linter DX & Infrastructure

### Analysis accuracy improvements

99. ~~**Feature profile should detect adapter/bridge patterns** — KeyCountdown wraps its own event system in adapters conforming to go-cqrs-lite interfaces. The linter's feature detection should recognize adapter types and adjust rules accordingly.~~ **Won't implement** — too niche; use `.cqrs-lint.json` profile flag instead

100. ~~**Feature profile should detect cqrs-htmx usage** — Projects going through cqrs-htmx get different defaults than projects using go-cqrs-lite directly. The linter should detect cqrs-htmx imports and apply different rule sets.~~ **Won't implement** — config flag, not a detector rule

101. ~~**Feature profile should detect event-capture architecture** — DiscordSync has no command/decider/query. The linter shouldn't flag "missing decider" when the architecture is intentionally event-capture-only.~~ **Won't implement** — config flag, not a detector rule

102. **Severity calibration based on aggregate type** — Financial aggregates (bank-sync, timesheets) should have stricter rules (encryption, idempotency) than internal tools (Standup-Killer, overview).

### Rule quality improvements

103. **Rules should provide migration paths, not just complaints** — Instead of "use event.New", provide the exact code transformation. The C001 auto-fix is a good model.

104. **Rules should link to documentation** — Each finding should include a URL to the relevant SKILL.md or ADR for the recommended pattern.

105. ~~**Rules should respect project conventions** — If a project consistently uses manual wiring (like Kernovia), don't flag every manual wiring instance; flag only the ones with actual bugs.~~ **Won't implement** — too fuzzy to implement reliably; a bug is a bug regardless of convention

106. **Rules should understand the stack preset boundary** — If a project uses `stack/sqlite`, the linter should know that the store, bus, snapshot, and checkpoint are configured correctly and skip related rules.

107. ~~**Confidence scoring should consider codebase maturity** — A 500-line prototype shouldn't get the same severity as a 50K-line production system. Add a `--maturity` flag or auto-detect.~~ **Won't implement** — heuristic noise; a bug is a bug at any codebase size

### New rule categories

108. **Documentation rules (DOC-series)** — Rules that check for missing docs, stale catalog entries, undocumented events.

109. **Observability rules (OBS-series)** — Rules that check for tracing spans, metrics, structured logging in CQRS handlers.

110. **Resilience rules (RES-series)** — Rules that check for retry, circuit breaker, dead-letter queue, graceful shutdown patterns.

111. **Data integrity rules (DI-series)** — Rules that check for optimistic concurrency, idempotency, transactional consistency.

### Output and reporting

112. ~~**Group findings by aggregate/domain** — Instead of a flat list, group findings by the aggregate or domain they affect. "Your User aggregate has 5 issues" is more actionable than 5 scattered findings.~~ **done** at `50e5d5eb` — `--group-by aggregate` flag added; `enrichWithAggregate` stamps `Finding.Metadata["aggregate"]` from event type prefixes + decider/fold state types via file-level map; `groupFindingsByAggregate` orders by count desc then alphabetical; uncategorized findings bucket separately. Backward-compatible: `--verbose` maps to `--group-by module`. **Follow-ups open:** see items 192-196.

113. **Show feature adoption scorecard** — Beyond the health score, show which features the project uses vs misses. "You use 8/15 modules. Consider: scheduling, encryption, catalog."

114. ~~**Diff mode** — `cqrs-lint --diff` shows only NEW findings since the last run. Useful for CI to prevent regressions without overwhelming developers.~~ **Won't implement** — requires stateful caching of prior runs; different product scope

115. ~~**Fix-all command** — `cqrs-lint --fix-all` applies all auto-fixable findings in dependency order (version arithmetic before missing commit, etc.).~~ **Won't implement** — dangerous without review; C001 auto-fix works because it's surgical

116. ~~**Interactive suppression** — `cqrs-lint --suppress` walks through each finding and lets the developer accept (suppress) or fix it interactively.~~ **Won't implement** — different product (interactive CLI UX)

117. **SARIF rule metadata** — Include rule documentation URL, severity guidance, and remediation steps in SARIF output for GitHub Code Scanning.

### CLI improvements

118. ~~**`cqrs-lint profile <project>` command** — Analyzes a project and prints a detailed usage profile (modules used, features enabled, anti-patterns found, feature adoption scorecard).~~ **Won't implement** — `doctor` command already provides profile analysis

119. ~~**`cqrs-lint compare <project1> <project2>` command** — Compares two projects' CQRS usage and highlights differences. Useful for teams standardizing across services.~~ **Won't implement** — feature creep beyond linter scope

120. ~~**`cqrs-lint upgrade-check`** — Checks if the project's go-cqrs-lite version has breaking changes or new features since the pinned version.~~ **Won't implement** — feature creep beyond linter scope

121. **Config inheritance** — `.cqrs-lint.json` in a parent directory should be inherited by subdirectories, with local overrides. Useful for monorepos.

### Performance

122. ~~**Incremental analysis** — Cache the AST scan results and only re-scan changed files. Currently, every run re-parses all Go files.~~ **Won't implement** — premature optimization for ~45-project ecosystem

123. **Parallel rule execution** — The pipeline already supports `ParallelDetectors: true`, but verify all rules are thread-safe. Add a benchmark suite for the linter itself.

124. ~~**Memory-bounded analysis** — For very large codebases (>1000 files), the linter should stream files rather than loading all ASTs into memory.~~ **Won't implement** — premature optimization; measure first

### Suppression & self-lint infrastructure (discovered 2026-07-30 self-lint session)

125. ~~**Comma-separated rule IDs in suppression comments** — `//cqrs-lint:ignore(A001,E005)` should parse as two rules, not one literal string `"A001,E005"`.~~ done — `ParseSuppressions` now splits on comma

126. ~~**Space after `//` in suppression comments** — `// cqrs-lint:ignore(X)` (with space) should be accepted alongside `//cqrs-lint:ignore(X)`. gofmt may produce either form.~~ done — parser now strips `//` prefix before checking

127. ~~**Stale suppression checker must see ALL findings** — `DetectStaleSuppressions` received only unsuppressed findings, meaning every suppression was falsely reported as stale when all findings at a location were suppressed.~~ done — `printSummary` now passes `allFindings` instead of `unsuppressed`

128. ~~**C017 false positive on all-in-memory setups** — C017 fired on `example/getting-started` (uses `memory.NewMemoryStore()` for events) because it imports `stack/sqlite` for the `stack.New` function. Import-based feature detection is too coarse.~~ done — detector now skips files that also use `memory.NewMemoryStore()`

129. **C017 should trace `WithEventStore()` call arguments** — Current band-aid (`fileUsesMemoryEventStore`) checks if the same file uses `memory.NewMemoryStore()`, but the real fix is tracing the actual `WithEventStore()` call to determine the concrete store type, rather than inferring from imports.

130. ~~**`extractRuleID` snippet fallback only returns first rule** — For comma-separated `ignore(A001,E005)`, the snippet fallback path in `extractRuleID` returns only `"A001"`. If the finding's rule is the second ID and the file can't be read (falling back to snippet), it won't match.~~ **done** — replaced `checkSuppressionInSnippet` to use `ParseSuppressions` (handles all comma-separated IDs), removed the buggy `extractRuleID` entirely

131. **Library self-detection is inherently noisy** — A001/A020/A021/A023/E005/E007 fire on go-cqrs-lite's own type definitions (`BasicCommand`, `MemoryStore`, `SQLEventStore`, etc.). 181 inline suppressions were needed. Options: (a) `--self-lint` flag that excludes library module paths, (b) `.cqrs-lint.json` exclude config, (c) detectors check if the file IS in a `go-cqrs-lite/` module path.

132. **CI job: cqrs-lint self-lint must pass** — Add a CI step that runs `cqrs-lint` on the go-cqrs-lite repo itself. Prevents regressions where new rules or detector changes break the self-lint baseline.

133. **File-level / block-level suppression** — 181 inline `//cqrs-lint:ignore` comments is noisy. Consider `//cqrs-lint:ignore-start` / `//cqrs-lint:ignore-end` block syntax, or file-level `.cqrs-lint-ignore` for known false-positive zones.

---

## Extended Ideas (134-179)

### AST walker vs go/analysis — rule-split convention + 2026-09-17 triage verdict

**Convention:** default to AST walkers (analyzer.Registry + scanners) — they are
fast, zero new deps, and cover everything expressible with syntax + import
qualification. Reach for go-finding's `analysis.AnalyzerDetector` (go/analysis
bridge) ONLY when a rule needs _type facts_ the walkers cannot have: interface
satisfaction, method-set/receiver effects, constant-expression folding, or
cross-package type identity through aliases.

**Triage verdict (2026-09-17, tasks C18/C19 of the go-finding v1.10 adoption
plan):** NO current candidate justifies the go/analysis dependency. The
premise that type facts were "impossible" for AST walkers turned out not to
bind: go-cqrs-lite's type model is deliberately structural/alias-based
(`event.Event` is an alias of `*ImmutableEvent`, ADR-0111), so there is no
behavioral interface whose satisfaction a rule would check — the canonical
go/analysis use case has no target in this ecosystem. Re-audit of the open
backlog (items 102-121 above, Extended Ideas 134+) found every idea either
shipped, rejected, or implementable with the walker stack (config/feature
detection, docs/observability/resilience series, SARIF metadata, config
inheritance).

**Revisit trigger:** adopt `analysis.AnalyzerDetector` when a proposed rule
needs `types.Implements`/method-set facts — e.g. a future "state mutates
through a non-pointer receiver in a fold" check, or any rule against a new
behavioral marker interface introduced upstream. The bridge itself is proven
go-finding-side; cqrs-lint adds only the dep (budget line) plus the analyzer
at that point.

### Deep pattern detection

134. ~~**Detect custom retry loops more accurately** — DiscordSync's `appendWithRetry` (storage.go:207-241) has a bitshift backoff bug (`baseBackoff << time.Duration(attempt-1)` shifts Duration's nanosecond representation). The current B008 rule should catch this but may miss the bitshift variant.~~ **done** — B008 now detects bitshift operations in retry loops and escalates to error severity

135. ~~**Detect event type string typos** — If a fold function handles "UserCreated" but the emit code uses "user.created", the event is silently ignored. Cross-reference fold switch cases with `event.New` type strings.~~ **done** — C038 (`event-type-typo`) detects near-miss emit-side mismatches via Levenshtein distance + normalization (case/separator-insensitive). C040 (`dead-fold-case`) detects the reverse direction: fold cases that handle types nobody ever emits. C038 enhanced 2026-08-04 with `normalizeEventType()` that strips `.`, `_`, `-` separators before comparison, catching all naming-convention mismatches regardless of string length.

136. ~~**Detect orphaned event types** — Events emitted but never handled by any fold or projection. E006 exists but may miss events emitted through adapters/bridges (like KeyCountdown's BusAdapter).~~ done (2026-12-22 to 2026-12-23 semantic-rules wave, tasks L11/L12 and the follow-up fix, plan `docs/planning/2026-12-21_01-45_SUPERB-cqrs-lint-learns-cqrs-es-semantics-replay-idempotent-folds-journal-truth-guards-process-boundary-read-ordering-pareto-plan.md`): E006 now also reads the fold arms of `metaengine.Query` declarations (registry slice `MetaengineProjections`, post-pass `ResolveMetaengineFoldArms`), and the scanner resolves conversion-shaped constants (`const evt = event.Type("x")`), through which most real projects emit; before that fix every such emission was invisible to E006. Remainder: an emission hidden behind a helper that takes the event type as a VARIABLE is still invisible.

137. **Detect orphaned commands** — Commands defined but never dispatched. E005 exists but may miss commands dispatched through cqrs-htmx's HTTP layer.

138. **Detect missing error family classification in domain logic** — Several projects use `fmt.Errorf` or `errors.New` in domain logic instead of `errorfamily` constructors. D006 exists but should be stricter in files that import `event` or `decider`.

139. ~~**Detect context propagation gaps in event handlers** — If a projection handler receives `ctx` but calls a function that creates a new context, tracing is broken. Detect: `context.Background()`, `context.TODO()`, or `context.WithCancel(context.Background())` inside a handler function body.~~ **done** — C032 detects context.Background()/TODO() in functions with a context.Context parameter

140. ~~**Detect unbounded in-memory growth** — In-memory read models that use `map[string]T` without eviction grow unboundedly. Detect: `map[` in a projection handler that subscribes to `SubscribeAll` without any size limit or eviction.~~ **done** — P011 detects map fields in read-model-named structs without sync.RWMutex

141. **Detect goroutine leaks in event handlers** — If a handler starts a goroutine (`go func()`) that is not tracked or cancelled, it may outlive the projection host. Detect: `go func()` inside a `Handle` method without context cancellation.

### Cross-module rules

142. ~~**Detect encryption/signing mismatch** — If the event bus has encryption middleware but the event store doesn't (or vice versa), events are stored in cleartext but transmitted encrypted (or vice versa). Cross-check bus middleware vs store wrapper.~~ **done** — S010 detects bus encryption/signing without store wrapper

143. ~~**Detect snapshot codec / event codec mismatch** — If events use CBOR but snapshots use JSON (or vice versa), there's an inconsistency that could cause decode failures on recovery. Detect: `codec.CBORCodec{}` for events but `codec.JSONCodec{}` for snapshots.~~ **done** — C037 detects `snapshot.NewTypedStore` codec vs `decider.WithCodec` codec mismatch

144. **Detect checkpoint store / event store backend mismatch** — SQLite event store with memory checkpoint store means checkpoints are lost on restart, causing full projection replay every time.

145. ~~**Detect idempotency store / event store backend mismatch** — Memory idempotency store with persistent event store means dedup state is lost on restart, allowing duplicate processing after restart.~~ done as C046 `memory-only-replay-guard` (2026-12-22 to 2026-12-23 semantic-rules wave, task L12 and the follow-up fix, same plan): detector `correctness.NewC046Detector` (registered, in the catalog) reports a request handler that guards a replayed or retried request with an in-memory seen-keys set (`map[string]struct{}` or `map[string]bool`) while the module has a persistent store and no durable claim (`metaengine.DedupCheckAndRecord`, `idempotency.CheckAndRecord`); a set the module only reads is a lookup table and is not reported. Scope note: C046 matches seen-keys SETS on a request path, not a `MemoryStore` passed as an idempotency backend.

### cqrs-htmx specific rules

146. ~~**Detect `journalFromStore` silent fallback** — cqrs-htmx's journal detection falls back to empty memory store without error. The linter should detect this pattern in cqrs-htmx consumers specifically.~~ **Won't implement** — belongs in cqrs-htmx's own `.cqrs-lint.json` config

147. ~~**Detect hardcoded memory DLQ in cqrs-htmx** — `projectionhost.NewMemoryDeadLetterStore()` with `0` retry threshold in server-mode projects means poison events are immediately dropped.~~ **Won't implement** — belongs in cqrs-htmx's own config

148. ~~**Detect `waitForDrain` polling overhead** — cqrs-htmx's 10ms polling loop adds latency. Suggest using a channel-based notification from projectionhost.~~ **Won't implement** — belongs in cqrs-htmx's own repo

149. ~~**Detect ProjectionStatusEntry field duplication** — cqrs-htmx's `ProjectionStatusEntry` manually mirrors `projectionhost.WorkerState`. Changes to `WorkerState` won't be reflected.~~ **Won't implement** — cqrs-htmx code issue, not a linter rule

### Domain-specific rules

150. ~~**Detect money as float64 (extend C008)** — C008 exists but should also check for `float32`, `float64` fields with names like `amount`, `balance`, `price`, `cost`, `fee`, `tax`, `salary`, `rate`, `total`.~~ **done** — C008 now detects both float32 and float64 for money fields; added `rate` to weakMoneyFields

151. **Detect timestamp without timezone** — C013 exists for `time.Time` in event payloads. Extend to also flag `time.Time` fields without explicit timezone documentation in projections.

152. **Detect PII in event payloads without redaction** — Event payloads containing email addresses, phone numbers, or SSNs should be encrypted or redacted before persistence.

153. **Detect event payload struct size** — Event payloads with >20 fields are hard to evolve and should be split. Suggest smaller, more focused event types.

### Migration and upgrade rules

154. ~~**Detect `event.NewEvent` deprecation migration progress** — Track how many `event.NewEvent` calls remain vs `event.New`. Show progress: "15/20 event creation calls migrated to event.New (75%)."~~ **Won't implement — false premise.** `event.NewEvent` is not deprecated; it's a lower-level API taking `payload []byte` (raw), while `event.New` takes `payload any` (auto-marshaled). The 6 production call sites (signing, encryption, watermill, transport/grpc) legitimately need raw bytes for wire-format reconstruction. The ~320 test calls are style preference, not a migration. A014 already flags domain misuse and A002 catches the `json.Marshal` anti-pattern specifically. A `// Deprecated:` comment would be incorrect — it would make staticcheck SA1019 flag legitimate infrastructure code.

155. ~~**Detect `Register` (deprecated) vs `RegisterTyped` migration** — A014 flags deprecated `Register`. Track migration progress across the codebase.~~ **Won't implement — migration already complete.** Zero production `Register` callers exist across the codebase (all production code uses `RegisterTyped`). The ~15 remaining calls are in test files. `RegisterTyped` is a thin wrapper that calls `Register` internally — deprecating the implementation while shipping a wrapper is contradictory. A014 already flags any new non-test usage. There is nothing left to track.

156. ~~**Detect v3-to-v4 migration blockers** — For projects still on v3, identify specific API differences that block migration (removed types, renamed functions).~~ **Won't implement** — niche; all consumers are on v4

157. ~~**Detect feature flag cleanup needed** — Dual-write buses and migration code should have feature flags that are eventually cleaned up. Detect: dual-write patterns without flag cleanup in the same codebase.~~ **Won't implement** — niche, low frequency

### Educational and coaching rules

158. ~~**Suggest event storming documentation** — If a project has >10 event types, suggest creating an event catalog with `catalog.NewBuilder` for documentation.~~ **Won't implement** — tutorial system, not a correctness tool (overlaps F-series)

159. ~~**Suggest CQRS diagram generation** — If a project has commands, events, and projections, suggest generating a D2 architecture diagram with the catalog module.~~ **Won't implement** — tutorial system (overlaps F-series)

160. ~~**Suggest read model tier upgrade** — If a project uses in-memory read models with SubscribeAll, suggest upgrading to SQLViewStore or RelationalProjection for persistence.~~ **Won't implement** — tutorial system (overlaps F-series)

161. ~~**Suggest snapshot strategy** — If aggregate event count is high (detect from test data or schema), suggest EveryNEvents or ReadPressure snapshot strategy.~~ **Won't implement** — tutorial system

162. ~~**Suggest StrictApply adoption** — If a fold function uses a plain switch with a default that returns nil, suggest `decider.StrictApply` for compile-time safety.~~ **Won't implement** — duplicate of B021

163. ~~**Suggest BDD scenario tests for critical aggregates** — If an aggregate handles financial or security operations, strongly suggest scenario tests.~~ **Won't implement** — duplicate of T001

### Integration rules

164. ~~**Detect missing health checks** — `stack.Bundle.HealthCheck` exists for Kubernetes probes. Detect: server-mode project without health check endpoint.~~ **done** — E016 detects server-mode projects (Bundle/HTTP server) without HealthCheck

165. ~~**Detect missing graceful shutdown** — `bundle.GracefulClose` and `projectionhost.Stop` should be called on SIGTERM. Detect: `signal.Notify` without Close/Stop calls.~~ **done** — E017 detects signal.Notify without GracefulClose/Stop/Shutdown

166. ~~**Detect missing WAL mode for SQLite** — `storage.SQLiteEnableWAL` should be called for all SQLite-backed stores in production. Detect: SQLite store without WAL pragma.~~ **done** — P012 detects SQLite stores without SQLiteEnableWAL

167. **Detect missing busy_timeout for SQLite** — `storage.SQLiteEnableWAL` includes busy_timeout=5000. Detect: `database/sql` open with SQLite DSN without busy_timeout.

### Error handling rules

168. ~~**Detect error swallowing in command handlers** — Command handlers that return nil after an error silently lose failures. Detect: `if err != nil { return nil }` in a function registered with `RegisterTyped`.~~ **done** — C031 detects `if err != nil { return nil }` / `return` in RegisterTyped/RegisterQuery handlers

169. ~~**Detect error swallowing in projection handlers** — Projection handlers that ignore errors from `DecodePayloadAuto` or SQL operations. C010 exists but should also cover SQL errors.~~ **done** — C010 now detects swallowed SQL errors (Exec, Query, Scan, Get, Select) in addition to decode/unmarshal

170. **Detect panic in marshal/encode paths** — Functions with `panic()` in marshal/encode paths (B011 exists for must*-prefixed, extend to all marshal helpers).

171. ~~**Detect missing error wrapping** — Errors returned from library calls should be wrapped with context. Detect: `return err` (bare) for errors from go-cqrs-lite function calls.~~ **done** — C033 detects bare `return err` after CQRS method calls (Save, Load, Execute, Dispatch, etc.)

### Concurrency rules

172. **Detect race condition in read model** — In-memory read models accessed from multiple goroutines without proper synchronization. Detect: `map` field in a read model struct without `sync.RWMutex` or `sync.Map`.

173. **Detect shared mutable state in event handler** — Global or package-level variables modified inside event handlers. A015 exists but should also detect `var x = map[...]` modified in handlers.

174. ~~**Detect goroutine without context cancellation** — `go func()` without a derived context can outlive the parent. Detect: `go func()` in handler code without `ctx` propagation.~~ **done** — C034 detects go func() without ctx in functions with a context.Context parameter

### Data model rules

175. ~~**Detect branded ID misuse** — Using `id.StreamID` where `id.UserID` is intended (or vice versa). Type-safe branded IDs prevent mixing aggregate types.~~ **done** — A033 detects the pointless roundtrip `id.Parse[T](x.String())` that defeats type safety (the most common concrete misuse)

176. ~~**Detect string IDs instead of branded IDs** — Plain `string` or `int` used as IDs instead of `id.Of[T]`. Detect: struct fields named `*ID` or `*Id` with type `string`.~~ **done** — A032 detects string/int fields named *ID/*Id in files importing go-cqrs-lite/id

177. ~~**Detect event payload without json tags** — Event payload structs without `json:"..."` tags use Go field names in JSON encoding, which is inconsistent with typical JSON conventions.~~ **done** — D014 detects event payload structs without json tags

178. **Detect event payload with embedded `time.Time`** — Embedded `time.Time` in event payloads can cause timezone issues via CBOR encoding. C013 exists; extend to embedded fields.

179. ~~**Detect nullable fields in event payloads** — `*string`, `*int` pointer fields in event payloads can cause nil-dereference on decode. Suggest value types with `omitempty` or sentinel values.~~ **done** — D015 detects primitive-type pointer fields in event payloads

---

## Implemented: Session 2026-07-30 (S008-S009, C028-C030, A030, P006, B027-B028, D012, C003/C010 extensions)

180. ~~**S008: Asymmetric event signing** — SignMiddleware without VerifyMiddleware (or vice versa). Signing is decorative if events are never verified.~~ done

181. ~~**S009: Asymmetric event encryption** — EncryptMiddleware without DecryptMiddleware (or vice versa). Encrypted events break consumers.~~ done

182. ~~**C028: Swallowed CQRS operation errors** — `_ = dispatch.Dispatch(...)` or `_ = repo.Execute(...)`. The #1 anti-pattern in example code.~~ done

183. ~~**C029: QueryIdempotency nil keyExtractor panic** — Unlike Command/Event variants, queries have no default identity. Passing nil panics at runtime.~~ done

184. ~~**C030: Infinite loop without context cancellation** — `for {}` without `case <-ctx.Done()` leaks goroutines on shutdown.~~ done. **Precision fix (2026-07-30):** original only recognized literal `ctx.Done` — missed `.Done()` on other receivers (`r.Context().Done()`), `ctx.Err()` checks, `return` on custom stop channels, and bounded loops with `break`. Rewrote `loopHasCtxDone` to recognize any `.Done()`, any `return`/`break` (outside FuncLit). Eliminated 7/7 false positives on the library itself.

185. ~~**A030: Incomplete snapshot configuration** — WithSnapshotStrategy without WithSnapshotStore returns ErrIncompleteSnapshotConfig (startup crash).~~ done

186. ~~**B027: Hardcoded stream-type string literals** — Bare `"User"` / `"Order"` instead of constants.~~ done

187. ~~**B028: Manual goroutine dispatch instead of deriver** — `go func() { disp.Dispatch(ctx, cmd) }()` loses idempotency and error propagation.~~ done

188. ~~**D012: Raw print in handler code** — fmt.Printf/log.Fatal in CQRS handlers instead of structured slog logging.~~ done

189. ~~**C003 extend: if-statement unknown-event** — Same bug as switch-default-nil, expressed as `if evt.Type() != X { return s, nil }`.~~ done

190. ~~**C010 extend: inline closure decode** — Swallowed decode errors in OnCreate/OnUpdate/Apply/Handle FuncLit assignments (C010 only covered registered folds).~~ done

191. ~~**P009 improve: registry-based detection** — Switched from name-suffix matching to ctx.Registry.EventPayloadTypes + narrowed codec gate to event-path JSON.~~ done

---

## Session 2026-08-04: Aggregate grouping follow-ups + round-2 feedback (192-205)

### Aggregate grouping (item 112 follow-ups)

192. **Struct-level aggregate inference (AST walk)** — Current file-level mapping covers the 80% case but fails when a file contains multiple aggregates (e.g. `events.go` with `user.created` and `order.placed`). The precise path is to walk the AST from each finding's line to find the enclosing struct/type declaration, then map that type to an aggregate via `EventInfo.Name`/`CommandInfo.Name`. Effort: 60min.

193. **Detector-level aggregate stamping** — Detectors that fire on a specific `CommandInfo`/`EventInfo`/`DeciderInfo` (E005, B025, etc.) know the aggregate at detection time. They should stamp `Finding.Metadata["aggregate"]` directly instead of relying on file-level post-hoc inference. Currently zero detectors do this. Effort: 30min for the top 5 detectors.

194. **`--group-by` in `.cqrs-lint.json` config** — Consumers can only set grouping via CLI flag. Add `"group-by": "aggregate"` to the config schema and `cqrs-lint init` output. Effort: 15min.

195. **Aggregate grouping in markdown/SARIF output** — ✅ DONE (markdown). `--group-by aggregate` and `--group-by module` now work with `--format markdown`. SARIF `logicalLocations` grouping still pending (requires go-finding library support). Effort: 30min (markdown done, SARIF pending).

196. **Aggregate-aware output enhancements** — Color-code aggregate headers by max severity in group; show severity sub-totals in headers (`User (5: 2 errors, 3 warnings)`); add `--aggregate-filter` flag to show only one aggregate's findings. Effort: 30min total.

### Round-2 consumer feedback (cqrs-htmx, 2026-08-04)

197. **End-of-line suppressions silently don't work (BUG, HIGH)** — The parser uses `strings.HasPrefix(line, commentPrefix)` on the full trimmed line, so `code //cqrs-lint:ignore(A008)` is never recognized. Consumers waste hours discovering this empirically. Fix: use `strings.Index` + slice from the prefix onward. Source: `pkg/suppression/parser.go:267`. Effort: 15min.

198. **Per-module feature profiles for multi-module workspaces (MEDIUM)** — A `go.work` with library modules + example apps gets one merged profile wrong for every module. `ListenAndServe` in `examples/basic/main.go` sets `server=true` for the library. Fix: detect features per `go.mod` directory. Partially done by auto-commit daemon (`50e5d5eb` includes per-module detection scaffolding), but needs verification. Source: `pkg/analyzer/feature_detect.go`. Effort: 60min remaining.

199. **REJECTED 2026-12-01 (ADR-0170): extend `library` preset to disable consumer-responsibility rules** — the owner ruled that libraries are held to the same defaults; presets carry facts only, and the ten rules behind these defaults are now locked (`pkg/analyzer/policy.go`). Original idea, kept for the record — The `library` preset disables E003/E016 but misses F002, F006, F009, F010, F011, S002, S003, S007 — rules that fire on library code that can't enforce these (consumer configures encryption/signing/catalog). Effort: 15min.

200. **B025 helper-function tracing** — B025 fires on `NewRepository(store, bus, d, opts...)` when `opts` doesn't literally contain `WithStateCache`, but the options may be built by a helper function that does contain it. Suggestion: when `NewRepository` receives a `...opts` spread from a function call, check if that function contains `WithStateCache`, or at minimum lower confidence. Effort: 30min.

### Pre-existing test failures noticed (not caused by this session)

201. ~~**TestReadmeRuleCountMatchesCatalog mismatch** — README.md documents 185 rules but the catalog has 186. The catalog gained a rule (c040 from a previous session) without a README update. Effort: 10min.~~ **done** — README updated to 186 rules at `307ee970` (2026-08-04 session).

202. ~~**TestC038_NoFindingOnNormalizedMatch false positive** — C038 fires on `"user.created"` vs `"UserCreated"` with edit distance 0, but the normalized comparison should suppress this. Source: `pkg/rules/correctness/c038.go`. Effort: 20min.~~ **resolved** — this was NOT a false positive. `"user.created"` and `"UserCreated"` ARE different strings at runtime; the fold will silently drop the event. C038 correctly fires. The test was renamed to `TestC038_NormalizationCatchesCaseConventionMismatch` and asserts 1 finding (the correct behavior). Normalization helps DETECT mismatches that were previously below the Levenshtein threshold, not suppress them.

### Aggregate inference engine improvements

203. **Extract inference helpers to `pkg/analyzer/`** — `aggregateFromEventType` and `aggregateFromStateType` currently live in package `main`. Rule packages (`pkg/rules/`) that want to stamp aggregates directly can't import them. Move to `pkg/analyzer/aggregate.go` for cross-package reuse. Effort: 20min.

204. **Aggregate inference from command/query types** — Currently aggregates are inferred only from event type prefixes and state type names. Command and query struct names (`CreateUserCmd`, `GetUserQuery`) also encode aggregate boundaries. Add `aggregateFromCommandType`/`aggregateFromQueryType` extractors. Effort: 20min.

205. **`groupFindingsBy` generic helper** — `groupFindingsByModule` and `groupFindingsByAggregate` share identical structure (build map → collect → sort). Extract a generic `groupFindingsBy(key func(finding.Finding) string, sort func([]findingGroup)) []findingGroup` to eliminate duplication. Effort: 15min.

206. **Projection handler dead-case detection (extend C040)** — C040 currently only checks fold functions. Projection handlers also `switch evt.Type()` and can have dead cases. Requires a separate AST walk for projection handler bodies. Note: projections intentionally handle a subset of events, so false-positive surface is higher than folds. Effort: 30min.

207. **Shared fold-case collector dedup** — C038's `collectFoldCaseStrings` and C040's `collectFoldCasesWithPos` are ~90% identical. Extract a shared `collectFoldCases(ctx) []foldCaseInfo` that both rules consume. Effort: 15min.

208. ~~**Const-identifier event type resolution** — Both C038 and C040 only handle string-literal event types (`case "user.created":`). Const-identifier cases (`case UserTypeCreated:`) are silently skipped. Resolve via `TypeConstValues` map.~~ done (2026-12-22 to 2026-12-23 semantic-rules wave, same plan): the scanner records conversion-shaped constants and conversion-of-constant aliases in `Registry.TypeConstValues`, so const-identifier cases resolve for C038, C040, E006 and E018. What resolves now (through `caseLabelValue`): a string literal, `const X event.Type = "x"`, `const X = event.Type("x")`, and `const Alias = event.Type(X)` (alias chains resolve in a memoized fixpoint). What does not: a variable (a type-checked var resolves to nothing) and a function call in the case label. C038 collects labels via `ctx.CollectFoldCaseStrings()` (delegates to `CollectFoldCasesWithPos()`), C040 via `ctx.CollectFoldCasesWithPos()`.

---

## Session 2026-11-20: quotaboard suppression-flow feedback (209-211)

209. ~~**A016/F007 duplicate observation co-fires (noise, MEDIUM)**~~ — **moved to issue #147** (same content, live consumer evidence).

210. ~~**Project-level findings anchor at `firstFilePos` (file:1:1), structurally blocking inline suppression (HIGH, small)**~~ — **moved to issue #148, claim CORRECTED there: the package-doc-comment slot on the anchored file DOES match (verified live on quotaboard 2026-11-20) — the real defects are the arbitrary load-order anchor, the doc-comment masquerade, and rename fragility.**

211. ~~**Stale-suppression detection surfaced as findings behind config (MEDIUM)**~~ — **moved to issue #149.**

| Category              | Rules in code                          | Open ideas                                                                                                                                                                                                                                                                                                                                                                                                    |
| --------------------- | -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Correctness (C)       | 40 (C001-C040)                         | 0                                                                                                                                                                                                                                                                                                                                                                                                             |
| API Misuse (A)        | 30 (A001-A027, A029, A030, A032)       | A028 skipped (too project-specific)                                                                                                                                                                                                                                                                                                                                                                           |
| Boilerplate (B)       | 28 (B001-B028)                         | 0                                                                                                                                                                                                                                                                                                                                                                                                             |
| Architecture (E)      | 17 (E001-E017)                         | DONE (items 40-47, 164-165)                                                                                                                                                                                                                                                                                                                                                                                   |
| Consistency (D)       | 13 (D001, D002, D003, D005-D015)       | 0                                                                                                                                                                                                                                                                                                                                                                                                             |
| Security (S)          | 9 (S001-S003, S005-S010)               | S004 proposed (item 54)                                                                                                                                                                                                                                                                                                                                                                                       |
| Performance (P)       | 7 (P001, P006-P012)                    | P002-P005 are NOT-DO (duplicates)                                                                                                                                                                                                                                                                                                                                                                             |
| Version/Migration (V) | 6 (V001-V006)                          | 0                                                                                                                                                                                                                                                                                                                                                                                                             |
| Testing (T)           | 8 (T001-T008)                          | 0                                                                                                                                                                                                                                                                                                                                                                                                             |
| Feature Adoption (F)  | 17 (F001-F017)                         | 0                                                                                                                                                                                                                                                                                                                                                                                                             |
| DX & Infrastructure   | N/A                                    | 22 items (99-133, 13 pruned as won't-implement)                                                                                                                                                                                                                                                                                                                                                               |
| Extended Ideas        | N/A                                    | 34 items (134-179, 12 pruned, 13 done — incl. item 135 C038+C040)                                                                                                                                                                                                                                                                                                                                             |
| Session 2026-08-04    | N/A                                    | 17 items (192-208): 5 aggregate follow-ups, 4 round-2 feedback, 2 pre-existing test failures (resolved), 4 new (206-208)                                                                                                                                                                                                                                                                                      |
| Session 2026-11-20    | N/A                                    | 3 items (209-211), all moved to GitHub issues #147-#149: A016/F007 co-fire dedup; project-level anchors (claim corrected in the issue); stale-suppression findings behind config                                                                                                                                                                                                                              |
| Session 2026-12-22/23 | N/A                                    | semantic-rules wave (plan `docs/planning/2026-12-21_01-45_SUPERB-cqrs-lint-learns-cqrs-es-semantics-replay-idempotent-folds-journal-truth-guards-process-boundary-read-ordering-pareto-plan.md`, tasks L11/L12 + follow-up) closed 3 items: 136 (E006 sees metaengine fold arms + conversion consts), 145 (new C046 memory-only-replay-guard), 208 (const-identifier event types resolve via TypeConstValues) |
| **Total**             | **229 rules + `--group-by aggregate`** | ~64 open                                                                                                                                                                                                                                                                                                                                                                                                      |

---

## Session 2026-12-27: semantic-rules wave follow-ups (212-217)

212. **C047 `fold-aliasing`: dropped after measurement (0 of 14 findings true on 17 repositories).** The candidate reported a fold that stores a reference-typed payload field on its state, or grows a slice field of a pointer state in place. The fleet read found 14 sites (crm 2, plugmarket 10, media-atlas 1, this repository's taskmanager example 1), all of the first shape, none a defect: 7 folds decode the payload themselves (`event.DecodePayloadAuto`, a custom `unmarshalPayload`), so the stored slice or pointer is a fresh allocation nobody else references; 7 folds receive the typed payload from outside (a projection adapter's `EventWithID`, an `OnRecordTyped` arm) and really share memory with the decoded event object, but no code writes through that slice, map or pointer anywhere in the repository. The in-place growth shape fired nowhere. The rule shipped in no tag; its code is in git history (commit `2b589f9a5`, `pkg/rules/correctness/c047*.go`). Salvage design, if a consumer ever hits the bug: report only a payload that enters the fold from outside AND a field that the state type's package writes in place somewhere (append, index assignment, map write, pointer dereference); on this fleet that reports nothing, so it has no evidence of its own.
213. **E027 cannot see packages without a go-cqrs-lite import.** The loader keeps only packages that import the library, so crm's `internal/journalcheckpoint` (13 SQL sites on `meta_map`, `meta_counter` and `meta_stream_log`) and `cmd/crm-reset-projections` are not scanned. A package-scoped load for rules that do not need type information would close the gap.
214. **Split the EventCatalog static server out of the exporter (v5).** `catalog/v4/eventcatalog` holds both the exporter and `StaticServer` (HTTP handlers), and `catalog/v4/docserver` imports the exporter: three true E028 findings in this repository, suppressed as frozen v4 surface (`docserver/eventcatalog*.go`). At v5 the static server moves to its own package and the doc server imports a package without handlers.
215. **The scorecard ignores `AnalysisContext.LoadErrors`.** `runScorecard` scores whatever packages loaded; a run under cache pressure that failed to load packages printed 27 percent instead of 37 for crm, with no hint. Fail loudly, or print the failed package count beside the summary.
216. **go.work: the one-line `use ( ./a )` form is rejected.** The evidence-scope parser of the scorecard reads the multi-line form `go work use` writes and refuses a one-line block as malformed (`cqrs_lint.scorecard_command_evidence_scope`).
217. **B032 declared seam: the doctor's bypass count.** With `rules.dispatch-seam` declared the doctor counts a wrapper-mediated dispatch site as a bypass unless the wrapper itself is the seam; it should count the sites that reach the seam through a wrapper as through.

218. **D021 `stale-doc-counts`: dropped as a rule after a measurement spike (795 count claims on 8 repositories).** A scanner for "N events / commands / projections / modules / rules" in living documents found 795 hits: 56 comparable with a code count (7 percent), of which 14 stale (25 percent); 517 not comparable (347 are dated snapshots in records, 101 count a subset, 42 are runtime journal data) and 222 noise. Every stale claim was real: this repository carried "98-module workspace", "68 modules", "49 modules", "204 rules" and "207 total rules" (all corrected 2026-12-27), crm's `FEATURES.md` "55 events + 52 commands" against 70 and 70, plugmarket's `docs/gotchas.md` "16 event types" against 22. With document-class and sentence exemptions the candidates drop to 61, of which 30 are comparable and 12 stale: about one false flag per true one, too noisy to ship even at `info`. A future attempt needs a narrower claim shape (a present-tense inventory line for `events` and `commands` only) and a second measurement. This repository's own gate took the cheap win: `scripts/check-canonical-facts.sh` now reads `N repo go.mod` and `N-module workspace` claims in nine documents.

219. **D020 `edge-only-invariant-validation`: dropped after a measurement spike (7 candidates on 8 repositories, 0 true).** A scanner (go/parser, declaration shapes) looked for a validation vocabulary (`Parse*`, `Normalize*`, `Validate*` returning `(T, error)`) that only transport packages call while a decider stores the same field of the command verbatim. Vocabulary and deciders were found everywhere (crm: 29 validation functions, 90 deciders, 102 verbatim stores), but the shape itself is rare: 4 candidates in crm, 1 each in storbi, browser-history and webphone, none in go-credentials-store, plugmarket, media-atlas or crush-daily. None is a defect: crm's email sync and contact merge write a company kind of empty (the fold keeps the stored kind) or copy a direction, an outcome and a timestamp that were validated when they were first journaled; storbi's item ID is validated at the transport AND the transport is its only producer; browser-history's category override has no verbatim store; webphone's disposition has one producer. The shape confuses "validated at the edge" with "trusted everywhere else"; a rule would need to prove the second door carries raw input, which the declaration shapes cannot see. Scratch scanner and tables were under `/tmp/d020-read/` (not kept).

---

## Priority Recommendations

### Immediate (highest impact for real consumers)

1. ~~**C006 version arithmetic** — observed in Kernovia, Standup-Killer (verify current detection)~~ done
2. ~~**A014 event.NewEvent → event.New** — observed in most projects~~ done
3. ~~**B021 StrictApply recommendation** — 6/8 projects miss this~~ done
4. ~~**B023 missing command middleware** — several projects have zero protection~~ done
5. ~~**P001 O(N^2) read model** — timesheets has a critical performance bug~~ done
6. ~~**V001 v3/v4 mixing** — go-plugin-mvp, go-appkit need upgrading~~ done (V001-V006 all implemented)
7. ~~**C017 in-memory snapshot with persistent store** — Kernovia loses snapshots~~ done
8. ~~**B019 manual read model rebuild** — crush-daily adds seconds to every startup~~ done
9. ~~**C019 multiple repos for same aggregate** — browser-history wastes resources~~ done
10. ~~**F001 tombstone soft-delete** — delete operations without audit trail~~ done (F001-F017 all implemented)

### Short-term (high value, moderate effort)

11. ~~**B016 manual checkpoint replay** — browser-history reinvents projectionhost~~ done
12. ~~**A020/A021 custom bus/store reimplementation** — accountability-system, Kernovia~~ done at `c9c2fe86`
13. ~~**P007 bit-shift retry bug** — DiscordSync has a real bug~~ done
14. ~~**D013 missing schema version stamping** — most projects~~ done
15. ~~**B025 missing state cache** — most projects~~ done
16. ~~**E010 event capture without validation** — DiscordSync pattern (E008-E015 DONE)~~
17. ~~**F003/F004 missing OTel/Prometheus** — most server projects~~ done (F001-F017 all implemented)
18. ~~**T001 no scenario tests** — most projects with deciders~~ done (T001-T008 implemented)
19. ~~**C021 mutex held during decode** — crush-daily~~ done
20. ~~**C022 context ignored in handler** — crush-daily~~ done

### Long-term (nice to have, ecosystem-wide)

21. **Feature adoption scorecard** — show what each project uses vs misses
22. **Profile command** — detailed usage analysis per project
23. **Incremental analysis** — cache AST results for faster re-runs
24. **cqrs-htmx-aware rules** — different defaults for framework consumers
25. **Domain-specific severity calibration** — stricter rules for financial/security domains
26. ~~**Self-lint CI job** — cqrs-lint must pass on its own repo~~ done (181 suppressions, 0 unsuppressed findings as of 2026-07-30)
27. **Library self-detection mode** — `--self-lint` flag or `.cqrs-lint.json` to reduce 181 inline suppressions (items 131-133)
