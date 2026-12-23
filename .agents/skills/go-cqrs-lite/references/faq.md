## Common Pitfalls (FAQ)

> The mistakes AI assistants and new users make most often. Check here when something won't compile, won't decode, or returns an unexpected error.

> **Contents** — jump to your symptom:
>
> - [Payload won't decode](#my-event-payload-wont-decode)
> - [Decider Repository type-parameter error](#my-decider-repository-wont-load--type-parameter-error)
> - [EveryNEvents returns an error](#snapshoteverynevents-returns-an-error)
> - [Projection Builder `.On()` doesn't exist](#projection-builder--on-doesnt-exist-as-a-method)
> - [Pebble `NewKVAdapter` not found](#pebble-kv--newkvadapter-not-found)
> - [SQL backend dialect parameter](#my-sql-backend-needs-a-dialect-parameter)
> - [MySQL `parseTime=true` required](#mysql-parsetimetrue-is-required)
> - [catalog.NewRegistry needs arguments](#catalognewregistry-needs-arguments)
> - [eventtest pseudo-version tidy errors](#local-go-mod-tidy-fails-with-eventtest-pseudo-version-errors)
> - [event.New vs event.NewEvent payloads](#eventnew-rejects-nil-payload-but-eventnewevent-accepts-byte)
> - [WithEnricher type inference](#withenricher-cant-infer-the-type-parameter)
> - [go-error-family vs event constructors](#go-error-family-vs-eventv4-error-constructors--which-should-i-use)
> - [eventtest.FakeBus in production?](#is-eventtestfakebus-production-safe)
> - [Sharing one \*sql.DB](#can-i-share-one-sqldb-for-events-and-read-models)
> - [When to use snapshots](#when-should-i-use-snapshots)
> - [Storage package restructure](#storage-package-restructure--where-did-types-move)
> - [Integrating metaengine](#how-do-i-integrate-metaengine-with-my-stack-legacy)
> - [Circuit breaker: middleware vs failsafe-go](#should-i-use-the-circuit-breaker-from-middleware-or-failsafe-go-directly)
> - [ProjectionSink.Increment went negative](#projectionsinkincrement-went-negative--shouldnt-it-clamp-to-zero)
> - [KeysetPositionQuery empty string](#why-does-storagesqlkeysetpositionquery-return-an-empty-string-for-a-bad-table-name)
> - [Planned-collection scan misses meta_map rows](#my-planned-collection-scan-doesnt-see-rows-that-exist-in-meta_map)
> - [Events don't record the causing command](#why-dont-my-events-record-which-command-caused-them)
> - [Command lost in the decide closure](#my-decide-function-captured-the-command-in-a-closure--is-that-wrong)
> - [Evolving persisted command lifecycle payloads](#how-do-i-evolve-command-lifecycle-payloads-that-are-already-persisted)
> - [EventCatalog export in sync with schema declarations](#how-do-i-keep-my-eventcatalog-export-in-sync-with-my-schema-declarations)
> - [Will the v5 cut break my imports?](#will-the-v5-cut-break-my-imports-what-is-going-away)
> - [stack vs system — which composition layer?](#stack-vs-system--which-composition-layer-should-i-import)
> - [Turso engine encryption at rest](#does-the-turso-engine-support-encryption-at-rest)
> - [pkg.go.dev shows no documentation](#why-does-pkggodev-show-no-documentation-for-these-modules)
> - [Harness chain won't compile after a Then*](#my-systemscenario-chain-wont-compile-after-a-then-whenwhen-does-not-exist)
> - [Asserting a deleted row is gone](#how-do-i-assert-a-deleted-row-is-gone-with-the-harness)

### "My event payload won't decode"

**Cause:** `event.NewEvent` takes `[]byte`, not a struct. You must encode the payload before passing it.

```go
// Wrong — won't compile (struct where []byte expected)
evt, _ := event.NewEvent("user.created", aggID, "User", 1, UserCreated{Name: "Alice"})

// Correct — encode first
payload, _ := codec.JSONCodec{}.Encode(UserCreated{Name: "Alice"})
evt, _ := event.NewEvent("user.created", aggID, "User", 1, payload)

// Or use NewEvents (accepts []any, encodes internally)
events, _ := event.NewEvents(aggID, "User", 0,
    []event.Type{"user.created"}, []any{UserCreated{Name: "Alice"}})
```

### "My CBOR events are dead-lettered as Corruption by the projection adapter"

**Cause (fixed for the built-in paths):** metaengine's encoded ingress used to be JSON-only. `event.New` encodes CBOR by default, so `Store.ApplyEncoded` and a zero-config `projectionadapter.New(name, store, nil)` could not decode the library's own default payload; the adapter classified the failure as `Corruption`, which a host dead-letters.

**Now:** `ApplyEncoded`/`ApplyEncodedRecord` detect the codec (`codec.AutoDetect`) or honor `Record.Encoding`, and each fold decodes with the codec that produced the bytes. An adapter with no decoder delegates to `ApplyEncodedRecord`; it no longer produces a `map[string]any`, which typed folds cannot consume (it panicked in `reflect.Call`).

**If you still hit it:**

- A hand-written `PayloadDecoder` that calls `json.Unmarshal` rejects CBOR: use `event.DecodePayloadAuto[T]`, or pass `nil` and let the store decode.
- Design record: [ADR-0161](../../../../docs/adr/0161-encoded-ingress-producer-codec.md).
- Encodings outside JSON/CBOR are not supported by the encoded entry point: decode them yourself and call `Store.ApplyRecord`.

Note: schema-free CBOR→JSON transcoding is NOT the fix — CBOR encodes `time.Time` as an epoch integer, so the transcoded JSON cannot be decoded back into `time.Time`. Decode with the target type, as the store now does.

### "Why do my `time.Time` payload fields drift by a few hundred nanoseconds?"

The default CBOR event codec encodes fractional-seconds `time.Time` values as float64 unix seconds (go-codec's `TimeUnixDynamic`): at 2026-era epochs the mantissa leaves ~22 fraction bits, quantizing every round-trip to ≤256 ns (measured 165 ns single-hop, ≤611 ns multi-hop). The SQL journals are NOT the loss point — they store exact JSON strings — the loss enters at the CBOR event hop. Nanosecond-exact options:

```go
// Per event: pin the JSON codec (RFC3339 string, 0 ns end-to-end)
evt, _ := event.New("room.item_completed", streamID, "Room", ver+1,
    ItemCompleted{ProcessedAt: at}, event.WithCodec(codec.JSONCodec{}))
```

or use the ADR-0056 `Instant` payload type (bare int64 UnixNano, exact in both codecs), or carry a ±256 ns-per-hop tolerance in exact comparisons. Pinned by `systemtest/time_fidelity_test.go`; upstream default-flip proposal: LarsArtmann/go-codec#4.

### "Why does my state cache never hit when my State holds a `time.Time`?"

`decider.NewStateCache` isolates its entries through a CBOR round trip: the clone is what `Get` hands out and what `Put` stores. That round trip changes a `time.Time` (the float64 epoch encoding of the entry above, and the zone, which comes back as the machine's local one), so since #209 the cache compares the clone with the original and declines any state it cannot reproduce unchanged. The data is right: every `Load` replays the stream, exactly as without the cache, and the cache simply never hits. Keep the moment in `event.Instant` or in unix nanoseconds and the state is cached again. The same refusal applies to `any` fields (an `int` comes back an `int64`), unexported fields (they come back zero) and NaN.

### "My decider Repository won't load — type parameter error"

**Cause:** Go infers the type parameter from the `Decider[State]` argument, so you rarely need to specify it explicitly.

```go
// Both work — the second is more idiomatic
repo, _ := decider.NewRepository[UserState](store, bus, d)
repo, _ := decider.NewRepository(store, bus, d) // type inferred from d (Decider[UserState])
```

### "snapshot.EveryNEvents returns an error"

**Cause:** It returns `(SnapshotStrategy, error)`, not just the strategy. Handle the error:

```go
strategy, _ := snapshot.EveryNEvents(100) // ← returns two values
repo, _ := decider.NewRepository(store, bus, d, decider.WithSnapshotStrategy(strategy))
```

### "Projection Builder — `.On()` doesn't exist as a method"

**Cause:** `On` is a **free function** with a type parameter, not a method on `*Builder`:

```go
// Wrong
b.On("user.created", handler)

// Correct — free function with type parameter
projection.On[UserCreated](b, "user.created", codec.CBORCodec{}, handler)
```

### "Pebble KV — `NewKVAdapter` not found"

**Cause:** The constructor is `NewKVStore`, not `NewKVAdapter`. The option is `WithSyncWrites()`, not `WithKVSyncWrites()`:

```go
// Wrong
kvStore := pebble.NewKVAdapter(db, pebble.WithKVSyncWrites())

// Correct
kvStore, _ := cqrspebble.NewKVStore(db, cqrspebble.WithSyncWrites())
```

### "My SQL backend needs a dialect parameter"

**Cause:** `NewSQLBackend` infers the dialect from the `*sql.DB` driver name — no explicit dialect needed:

```go
// Wrong
backend, _ := storage.NewSQLBackend(db, sql.PostgresDialect{})

// Correct — dialect auto-detected
backend, _ := storage.NewSQLBackend(db)
```

### "MySQL: `parseTime=true` is required"

**Cause:** Without `parseTime=true` in the DSN, `DATETIME` columns are returned as
`[]byte` instead of `time.Time`, breaking event timestamps:

```go
import mysql "github.com/larsartmann/go-cqrs-lite/stack/mysql/v4"

// Wrong — timestamps will be []byte
b, _ := mysql.New("root:pass@tcp(localhost:3306)/myapp")

// Correct — add parseTime=true
b, _ := mysql.New("root:pass@tcp(localhost:3306)/myapp?parseTime=true")
```

### "catalog.NewRegistry needs arguments"

**Cause:** It requires a title and version:

```go
// Wrong
reg := catalog.NewRegistry()

// Correct
reg := catalog.NewRegistry("My API", "1.0.0")
```

### "Local `go mod tidy` fails with eventtest pseudo-version errors"

**Cause:** `event/v4/eventtest` is a standalone Go module at `event/v4/eventtest/go.mod` with no published tag. It resolves via `replace` directives in `go.work`, but `go mod tidy` in a **consumer** workspace can't inherit those replaces.

**Fix (consumer side):** Add a `replace` directive in your `go.work`:

```go
replace github.com/larsartmann/go-cqrs-lite/event/v4/eventtest => ../go-cqrs-lite/event/v4/eventtest
```

Inside the go-cqrs-lite repo, run `go mod tidy -e` (the warnings are cosmetic — the build works via `go.work`).

### "event.New() rejects nil payload but event.NewEvent() accepts []byte{}"

**Cause:** `event.New()` validates the payload (rejects nil), while `event.NewEvent()` accepts raw `[]byte` (including empty). This is intentional — `New()` is the typed-payload constructor, `NewEvent()` is the low-level constructor for stores and tests.

```go
// event.New() — typed, validates payload
evt, err := event.New("user.created", aggID, "User", 1, UserCreated{Name: "Alice"})
// err is non-nil if payload is nil

// event.NewEvent() — raw bytes, no validation
evt, err := event.NewEvent("user.created", aggID, "User", 1, []byte{})
// works fine — for test helpers and store internals
```

### "WithEnricher can't infer the type parameter"

**Cause:** Go generics can't infer `State` from the enricher function type alone. Provide it explicitly:

```go
// Wrong — compiler error: cannot infer State
repo := decider.WithEnricher(event.CommandCausalityEnricher)

// Correct — explicit type parameter
repo := decider.WithEnricher[UserState](event.CommandCausalityEnricher)
```

### "go-error-family vs event/v4 error constructors — which should I use?"

**Relationship:** `go-error-family` is the **standalone** extraction of the six-family error taxonomy (Rejection, Conflict, Transient, Infrastructure, Corruption, Orchestration). `event/v4` wraps the **same** families with event-store context (event payloads, codec integration, metadata).

- **CQRS apps:** use `errorfamily.NewRejection(...)`, `errorfamily.WrapTransient(err, ...)` directly from [go-error-family](https://github.com/larsartmann/go-error-family).
- **Non-CQRS apps** (middleware-only consumers, HTTP services): use `go-error-family` directly. It's the same classification without event coupling.
- The event package retains type aliases (`event.Family`, `event.Error`) for backward compatibility, but construction/classification functions were removed. Always import `go-error-family` directly.

### "Is eventtest.FakeBus production-safe?"

**Yes** — `FakeBus` is a synchronous in-memory event bus suitable for **single-process production apps**. The name is historical (it started as a test double). For multi-process or distributed setups, use `watermill.EventBus` with a real message broker.

### "Can I share one \*sql.DB for events AND read models?"

**Yes.** The `stack/*` presets create separate `*sql.DB` connections, but you can wire a shared database manually:

```go
// Shared *sql.DB for events + projections + read models
db, _ := sql.Open("sqlite3", "app.db")
eventStore, _ := storage.NewSQLiteEventStore(db)
viewStore, _ := storage.NewSQLiteViewStore[TodoView, TodoID](db, mapper)
// Pass the SAME db to both — transactions span both if needed.
```

Do NOT use `stack/sqlite.New()` for this case — it creates separate connections. See [`readmodels.md`](readmodels.md) §SQL-backed views for the shared-database recipe.

### "When should I use snapshots?"

**Rule of thumb:** use snapshots when your largest stream exceeds **~100 events**. Below that, full replay is faster than snapshot load + remaining replay.

```go
// Snapshot every 50 events — good for streams that grow large
strategy, _ := snapshot.EveryNEvents(50)
repo, _ := decider.NewRepository(store, bus, d,
    decider.WithSnapshotStore(snapStore),
    decider.WithSnapshotStrategy(strategy),
)
// Load() transparently uses snapshots when available.
```

For small streams (5-20 events), skip snapshots — the overhead exceeds the savings.

### "Storage package restructure — where did types move?"

v3.5.0 reorganized `storage/` into sub-packages. All old import paths still work via
backward-compatible aliases, but the canonical paths are:

| Old path (still works)         | Canonical path (v3.5+)                                  | Types                   |
| ------------------------------ | ------------------------------------------------------- | ----------------------- |
| `storage.SQLViewStore`         | `storage.NewSQLiteViewStore` / `storage.NewPGViewStore` | View store constructors |
| `storage.ViewMapper`           | `storage.ViewMapper` (unchanged)                        | View column mapping     |
| `storage.RelationalProjection` | `storage.NewRelationalProjection` (unchanged)           | Multi-table projections |
| `storage/sql.Dialect`          | `storage/sql.Dialect` (unchanged)                       | SQL dialect types       |
| `storage/view.*`               | `storage/view.*` (unchanged)                            | View internals          |

**If your old code compiles, it still works.** The aliases are permanent.

### "How do I integrate metaengine with my stack?" (legacy)

> **Deprecated (ADR-0123):** `stack/` and `stack.WithMetaEngine` are removed in
> v5. For new code, hand the Store to `system.New` — the composition root owns
> its lifecycle (`Close`) instead of the Bundle. The snippet below is a
> migration input for existing `stack`-based code only.

Use `stack.WithMetaEngine(store)` to register a metaengine Store with the Bundle.
The Bundle manages its lifecycle (Close), and benchkit auto-discovers it.

```go
import sqlite "github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"

store, _ := metaengine.Plan(engines, queries...)
bundle, _ := sqlite.New(dsn, sqlite.WithStack(stack.WithMetaEngine(store)))
// bundle.MetaEngine() returns the store for runtime queries
// bundle.Close() closes the store automatically
```

For projection lifecycle (checkpoint, retry, DLQ), wrap the store in
`projectionadapter.New(name, store, decoder)` and register with the projection host.
The consumer calls `metaengine.Plan()` themselves because typed generics
can't flow through `any` constraints.

### "Should I use the circuit breaker from middleware/ or failsafe-go directly?"

For CQRS integration (command/event/query dispatchers), use
`middleware/circuit_breaker.go` which wraps `failsafe-go/circuitbreaker` and
provides `CircuitBreakerConfig` with the CQRS-specific API surface.

For standalone circuit breaking outside the CQRS pipeline (e.g., protecting
an HTTP client, a database connection pool, or an external API call), import
`failsafe-go/circuitbreaker` directly. The middleware package is designed
specifically for the command/event/query dispatcher chain and adds no value
when you're not dispatching through CQRS types.

See `middleware/circuit_breaker.go` for the integration pattern if you need
to wire circuit breaking into a custom execution path.

### "ProjectionSink.Increment went negative — shouldn't it clamp to zero?"

No — this is deliberate. `Increment` emits
`counter = COALESCE(counter, 0) + delta` and does NOT clamp on negative
deltas. A negative rollup counter is a loud signal that your projection saw
a `DELETE` (or decrement) for a row that never had the matching `CREATE`
(increment) — usually a replay bug, a missed event, or a handler ordering
problem. Silently clamping to zero would hide that data-loss bug behind a
plausible-looking number.

What to do instead: fix the fold so increments and decrements pair up
(replay the projection from zero if the rollups are already wrong), and
monitor for `counter < 0` as a projection-health alert. See
`storage/relational/sink.go` (`Increment` doc comment) for the rationale.

### "Why does `storage/sql.KeysetPositionQuery` return an empty string for a bad table name?"

It was a deprecated footgun: the pre-validation keyset builder silently
yielded `""` when the table or timestamp column failed identifier
validation, and the empty query surfaced downstream as a baffling SQL
syntax error instead of a classified rejection. Use
`storage/sql.KeysetPositionQueryChecked` — same result shape, but invalid
identifiers return a fail-fast Infrastructure error. `KeysetPositionQuery`
stays as a Deprecated wrapper until v5; every in-repo journal path
(`ReadStreamFrom`, `JournalReader.ReadFrom`) already uses the checked form.
The same `storage/sql.ValidateJournalIdentifiers` guard protects the
`JournalReader` and cursor-timestamp interpolation paths, backed by
adversarial injection tests and a persisted fuzz corpus.

### "Why must I never pass a named `[]byte` type into `event.New`?"

`event.New`'s fast path (`case []byte:`) matches ONLY the unnamed slice
type. A named type with the same underlying shape — `message.Payload`
(watermill), `json.RawMessage` (encoding/json v1), your own
`type Blob []byte` — misses the case and falls through to codec
re-encoding: raw JSON bytes get CBOR-wrapped as a byte string (`0x40`
header) while `WithEncoding(json)` stamps a label that lies about it.
This exact bug shipped in `watermill/v4.6.1` (`MessageToEvent`) and was
fixed with a boundary conversion: `[]byte(msg.Payload)`. Rule: convert
named byte-slice types to plain `[]byte` at the bridge boundary before
they reach `event.New` / `command.New` / `query.New`.
(`jsontext.Value` from encoding/json/v2 IS handled natively.)
cqrs-lint rule **C043** flags this at the call site (type-aware: named
`[]byte` payloads, `jsontext.Value` exempt).

### "How do I model relations / graphs (follows, dependencies, reply chains)?"

Fold the relation events into `metaengine.Edge` records — the planner
classifies the query as the Graph ADT and routes depth-limited traversals to
the deployed engine (sqlite recursive CTE, Dgraph native `@recurse`, BFS
fallback). Retraction is a domain event whose fold returns
`metaengine.EdgeRemoval` (ADR-0114). Recipe:
[recipes.md §2.44](recipes.md#244-graph-native-read-models--edge-folds-traversal-retraction-system--metaengine);
behavior-verified app: [`example/graph-native`](../../../../example/graph-native/domain.go).
Two traps: (1) derive node names from payload fields — `id.StreamID.String()`
is the brand-prefixed display form (`"StreamMarker:alice"`), not a clean node
name; (2) the legacy `graph.GraphProjection` tier is deprecated (removed v5) —
don't start new code there.

### "Why does ExecuteCtx return []any for my []string traversal query?"

`Store.ExecuteCtx(ctx, input)` returns `any` and traversal results come back
as `[]any` regardless of the query's `R` type parameter. Use
`metaengine.ExecuteTyped[Q, R](ctx, store, input)` — it reconstructs the
typed collection (`[]string`, sorted by the query's sort key), or
`ExecuteTypedByName[Q, R](ctx, store, "query_name", input)` when several
queries share one input type.

### "My systemscenario chain won't compile after a Then* (`.When().When()` does not exist)"

Chain continuation lives on `*WhenPhase`: after the first `When(...)` (or a
Then* assertion, which also returns `*WhenPhase`), keep chaining with
`.Command(...)`/`.Event(...)`/`.Query(...)`/`.TimeAdvances(d)` — there is no
second `.When()`. Exactly one `Given()` opens a scenario and `Given()` with
zero events is valid when all seeding happens as When acts. Over a facade
that owns `system.New` itself, `systemscenario.Adopt(t, ctx, srv.Sys)` wraps
it — pass a long-lived context (dispatches ride it); keep the cancellable
context for the facade's own Start/Stop lifecycle.

### "My systemscenario assertions all pass — but do they test anything?"

Check for the empty-domain trap (the harness logs a WARNING at boot):
`System(t, ctx, system.DomainConfig{}, deploy)` boots a HOLLOW composition
root — no handlers, no folds — so every Then* assertion passes while proving
nothing about your domain (documented by a 2026-10-24 consumer audit).
The classic trigger is a wrapper that owns the real `system.New` call: boot
the wrapper's system in your fixture and wrap it with
`systemscenario.Adopt(t, ctx, sys)` instead of calling `System` with an
empty config. A `DomainConfig` counts as empty when `Commands`, `Queries`,
and `Timers` are nil and `Projections`, `Evolutions`, `Events`, and `Schema`
are all unset (tuning flags do not count). Deliberately empty domains
(harness self-tests) can ignore the warning.

### "How do I assert a deleted row is gone with the harness?"

It depends on the read shape. `TypedReader.Get` returns
`(zero, false, nil)` for a missing key — NOT an error — so absence must ride
the probe's value into `ThenQueryFunc` (return `found` as the result, assert
`false`). Queries that DO error on missing (`ErrNotFound`, app sentinels like
`errTaskGone`) map the sentinel to success inside the probe, or use
`ThenQueryEventuallyFails` (polling twin of `ThenQueryFails`; needs the tag
wave after systemscenario v4.0.0 — until then the probe adapter is the
tag-compatible pattern). Deletion-as-event background: ADR-0114.

### "Why does `VerifyProjections` always fail under `system.New`?"

Because the composition root attaches no event log to the projection store, so
`metaengine.Store.Verify` has nothing to replay. That is a structural no-op, not
drift, and it is branchable instead of a string to grep:
`errors.Is(err, metaengine.ErrNoEventLog)`. The four Verify outcomes are exported
sentinels — `ErrNoEventLog` / `ErrNoQueryDecls` (Rejection: the deployment has to
change) and `ErrCollectionCountMismatch` / `ErrVerifyDrift` (Corruption: the
projection state no longer follows from its journal). Skip the call entirely with
`store.EventLogAttached()` when "no log" is the expected deployment shape.
`Store.Backfill` reports the same sentinel instead of returning nil for work it
never did; an attached-but-empty log is the genuine no-op.

## Command-side pitfalls

### "Why don't my events record which command caused them?"

**Cause:** plain `decider.Repository.ExecuteRef`/`Execute` has no command
parameter — the decide function is a bare closure, so nothing links the
emitted events back to the command that produced them. The audit trail shows
WHAT happened but not WHY.

**Fix:** execute through `decider.ExecuteCommandRef`. It passes the command
into the decide function AND stamps every emitted event with typed causation
(`Metadata.Causation` → `Record.Cause{Kind: CauseCommand}`) plus the
`command.id`/`command.type` compat keys:

```go
err := decider.ExecuteCommandRef(ctx, repo, ref, cmd,
    func(state UserState, v event.Version, cmd *command.BasicCommand) ([]event.Event, error) {
        // full command visibility here; causation stamped automatically
    })
```

Any command with `ID() id.CommandID` works — no embedding. Recipe:
[recipes.md](recipes.md) §2.1b; convention: core §3.8.

### "My decide function captured the command in a closure — is that wrong?"

**Cause:** it compiles and works, but the command identity never reaches the
library, so (a) the causation stamp from the previous pitfall can't happen and
(b) every decision function re-invents its own context plumbing.

**Fix:** switch the closure to `decider.CommandDecideFunc[State, C]` — the
command arrives as a parameter. Two lines change, nothing else:

```go
// Before: func(state State, v event.Version) ([]event.Event, error) { return decide(state, v, cmd) }
// After:
var decide decider.CommandDecideFunc[UserState, *CreateUser] =
    func(state UserState, v event.Version, cmd *CreateUser) ([]event.Event, error) {
        // ...
    }
```

### "How do I evolve command lifecycle payloads that are already persisted?"

**Cause:** lifecycle streams (`command.failed`, etc.) were written by older
library versions; new code wants new payload fields.

**Fix:** no migration tool needed — declare the evolution steps as named ops
and compose the compiled chain onto the store:

```go
import schema "github.com/larsartmann/go-cqrs-lite/schema/v4"

chain, _ := schema.Compile(
    schema.RenameField(commandlifecycle.TypeFailed, 1, "reason", "failureReason"),
    schema.AddField(commandlifecycle.TypeFailed, 1, "severity", "error"),
)

upcasted := event.DecorateStore(raw, nil, chain.SourceTransform())
recorder := commandlifecycle.NewRecorder(upcasted) // reads see v2, writes pass through
```

Matching is order-independent and validated at `Compile` time (duplicates,
rename cycles, and invalid parameters are rejected; decode failures follow a
per-op `schema.WithDecodePolicy` — Fail by default). `RenameType`, `Split`,
and `Drop` change event identity or count, so they need the batch-level
`chain.SourceTransform()`; the 1:1 field ops also convert to classic
upcasters via `chain.Upcasters()` for `schema.UpcastSourceTransform`.

Reads see the evolved payload and `SchemaVersion()` bump; raw bytes and the
write path stay untouched. Full recipe with the preservation rules:
[recipes.md](recipes.md) §2.19b.

### "How do I keep my EventCatalog export in sync with my schema declarations?"

**Cause:** hand-written `catalog.Event` declarations duplicate what the
schema declaration already knows (event type, current version, payload
shape) — two sources of truth drift apart.

**Fix:** render the governance message FROM the same typed declaration that
drives upcasting and projection decoding:

```go
import (
    "github.com/larsartmann/go-cqrs-lite/catalog/v4"
    schema "github.com/larsartmann/go-cqrs-lite/schema/v4"
)

decl := schema.EventOf(BalanceUpdated, 2, schema.RenameField(BalanceUpdated, 1, "amount", "balance"))

builder.AddService("bank", "Bank", "1.0.0", "sync",
    catalog.FromTypedSchema(decl, catalog.Sends),
)
```

The message ID is the event type, the payload schema is derived from the Go
type, and the version string comes from `catalog.SemverFromWire` (wire int
N → "N.0.0" — the wire keeps the integer, the string is derived display
metadata). `catalog.WithVersion`/`catalog.WithName` override when the export
needs operator-facing names. With the `system.Schemas()` builder the same
declarations also derive the projection type decoder — one declaration list,
three consumers (upcasting, decoding, governance). Bridge direction matters:
catalog imports schema (downward, legal); `system` never imports catalog.

### "Why doesn't `middleware.CommandRetry` retry version conflicts?"

**Cause:** `RetryConfig.IsRetryable` defaults to `errorfamily.IsRetryable`,
which classifies only `Transient` errors as retryable. A version conflict
(`event.ErrVersionConflict`, Conflict family) is a domain answer — the state
you decided against moved — so the default treats it as final, not as
infrastructure noise.

**Fix:** nothing is broken; decide which semantics your pipeline has. If every
retry attempt reloads the journal fresh (the decider repository does), a
conflict genuinely is transient for you — opt in explicitly:

```go
middleware.CommandRetry(middleware.RetryConfig{
	IsRetryable: func(err error) bool {
		return errorfamily.IsRetryable(err) || errors.Is(err, event.ErrVersionConflict)
	},
	// MaxAttempts/InitialDelay/... as usual
})
```

If your handler caches loaded state across attempts, keep the default —
retrying against stale state just burns the attempt budget.

## How do I write a minimal third-party engine for `system.New`?

An engine is a `metaengine.Engine` (Profile + Closer). For anything beyond
read-only query roles, the event write path is where honesty is enforced —
fail-closed since `system/v4.9.0`:

- `system.New` rejects an engine for the **source-of-truth role** at
  construction (`ErrEventSaveNotAtomic`) when its event backend cannot save
  atomically. You see this at wiring time, not under race load.
- `EventAdapter.Save` requires the backend to implement
  `metaengine.AtomicAppender` (append-if-version) or
  `metaengine.Transactional` (transaction-wrapped read+append). A backend
  with neither returns `ErrRacySaveRefused` — the old silent
  check-then-append fallback is gone because under concurrency two writers
  can both pass the version check and corrupt the stream sequence.
- `WithRacySave()` opts back into the racy fallback **only** for a
  deliberately single-threaded store (embedded test doubles, toy backends).
  If you reach for it in production wiring, the engine needs one of the two
  capability interfaces instead.

So the minimal honest engine implements `AtomicAppender` — one method — and
everything else (registration, capability reporting, reset semantics) rides
the standard `Profile()` declaration. Engine authors get loud refusals
instead of corrupted streams; see `system/adapter_event.go` for the exact
capability dispatch.

## Will the v5 cut break my imports? What is going away?

> **This section is the single canonical v5-removal list.** Other docs
> (SKILL.md, core.md, readmodels.md, recipes.md, advanced.md) point here
> instead of maintaining their own lists — when something new is deprecated,
> add it HERE only.

Everything scheduled for deletion at v5 (ADR-0123/0126/0127) already carries a
`Deprecated:` doc marker in the code — `go build` succeeds, but linters that
check deprecations (staticcheck SA1019, gopls) will flag uses. The big
buckets, all deleted at the v5.0.0 cut:

- **Tombstone metadata APIs** (`event.DetectTombstone`, `MarkTombstone`,
  `MarkRebirth`, `TombstoneStatus`, `Metadata.Tombstone`): deletion is
  expressed as a domain event type (`user.deleted`), read via
  `listing.StatusMiddleware` / the classifier. See ADR-0114.
- **`stack/` presets and `Materialize`/`RunProjections`/`GraphProjection`**:
  one composition root (`system.New`) and one projection runner
  (`projectionhost`) replace them. See ADR-0123.
- **`storage/view` + `storage/relational`**: the metaengine auto-projection
  and `storage/relational`'s sink replacement path cover the same ground.
- **`transport/http` (SSE) + `transport/grpc`**: **already deleted on
  2026-10-17** (ADR-0127 + zero-consumer rule; pinned v4 tags still resolve).
  Use `watermill/` brokers (or go-sse directly) — see
  ADR-0127; the gRPC surface has a dedicated
  capability-by-capability migration guide
  ([`docs/MIGRATION-grpc-to-v5.md`](../../../../docs/MIGRATION-grpc-to-v5.md)).
- **ADR-0126 compatibility shells** (`schema.VersionedStore`,
  `schema.VersionedSeekableJournal`, `metadata.CustomData`, and friends):
  compose `event.DecorateStore` / `event.DecorateJournal` with
  `SinkTransform`/`SourceTransform` instead.
- **metaengine fold DSL v1**: `On` / `OnTyped` — use `OnRecord` /
  `OnRecordTyped`, which provide the same functionality plus access to the
  full `record.Record` context (StreamID, Version, metadata).
- **Planner-time fold inference**: `metaengine.Infer(samples...)` and
  `InferFromNamedEvents(...)` (prototyping-only by the docs' own steer; use
  explicit `OnRecord`/`AutoInsert` folds, or `AutoCRUDByConvention[R]` for
  trivial CRUD). See ADR-0116 Layer 1.

Nothing else in the tier-0/1 core (`id`, `record`, `event`, `command`,
`query`, `decider`, `metaengine`) is removed at v5 beyond the tombstone and
metaengine fold surfaces above; v5 renames (`StreamRef` → `StreamKey`,
stricter constructors) are migration-guide items, not deletions.

## How do I upgrade many go-cqrs-lite modules at once? (the supported sweep)

Modules release on independent per-module trains, so a consumer pinning
several of them upgrades with a sweep — this is the supported pattern (issue
#28, proven on a 16-module consumer across 14 consumer modules, zero
failures):

1. **Per consumer module**: `go get github.com/larsartmann/go-cqrs-lite/<mod>/v4@latest`
   for every pinned module, then `go mod tidy`.
2. **Hermetic check per module**: `GOWORK=off go build ./... && GOWORK=off go vet ./...`.
   `go build` does not compile `_test.go` files — `go vet` (or `go test`)
   catches test-only upstream API drift; build-only checks have missed this
   twice in the wild.
3. **Gate on tag existence, not just resolution**: after a partial sweep the
   module graph can reference tags that do not exist yet (the
   phantom-require failure mode — ONE workspace member requiring a sibling at
   an unpublished version breaks module loading for the entire graph, and the
   errors surface on unrelated imports where `go get` cannot fix them). Verify
   each `larsartmann/*` require resolves to a tag that exists on the remote
   (`git ls-remote --tags`), or consume the committed
   `versions.json` manifest (#27) once your wave ships it.

`cmd/cqrs-upgrade` (run inside this repo or via `go run`) is the
deprecation-scan half of this story: it reports which of your modules still
touch v5-removed surfaces (`--strict` fails CI, `--json` for tooling), so run
it BEFORE a sweep to know your v5 exposure. It does not bump pins — the
sweep recipe above stays manual until a demand-gated tool materializes
(#28 tracks the contribution offer).

### "How do I check which version of a module I am actually on?"

Per-module trains make repo-level git ancestry meaningless: module tags sit
on separate lines of history, so `git merge-base --is-ancestor` against a
flake pin or a checkout answers nothing (a 2026-10-24 fleet audit burned a
round on exactly this). The probe is the go.mod REQUIREMENT LINE —
`go list -m github.com/larsartmann/go-cqrs-lite/system/v4` inside your
module — compared against the per-module tag: `git ls-remote --tags origin`
filtered to the train, or the committed `versions.json` manifest at the repo
root (regenerated by the library's release scripts; if a row ever looks
stale vs the tags, trust the tags and file it).

## stack vs system — which composition layer should I import?

**`system/v4` — full stop, for new code.** The `stack/` presets (Bundle,
`stack/sqlite`, `RunProjections`, ...) are deprecated and removed at v5
(ADR-0123); importing them today hands your consumers the same v5 cliff.

- **`system.New(ctx, DomainConfig, DeploymentConfig)`** is the composition
  root: you declare Commands + Events + Queries + folds; the operator declares
  engines, buses, instances, durability in `DeploymentConfig` (loadable from
  YAML via `system.LoadConfig`). Swap engines at deployment time without
  touching domain code.
- **`stack.New`/`stack/sqlite.New`** still compile through v4.x, and a few
  recipes here show them only where the API genuinely has no system
  equivalent yet — treat those as migration inputs, not recommendations.
- **Framework-style lifecycle** (readiness probes, DLQ admin, OTel metrics,
  graceful drain wired for you): use `go-appkit/cqrs` v0.5.0+ `EventService`,
  which wraps `system.New` — see [recipes.md](recipes.md) §2.0b. It is the
  fastest "full stack, latest features" on-ramp.

### "My planned-collection scan doesn't see rows that exist in meta_map"

That is the no-backfill contract working as designed: after
`ApplyLayoutPlan`, `MapScan`/`PushdownMapScan`/`MapUpdate` read ONLY the
planned table (visibility split closed on pg, mysql, sqlite, and duckdb).
Rows written before registration stay in `meta_map`. Remedies, in order of
preference: (1) register planned tables at deployment time before data
flows; (2) run the opt-in
`metaengine.BackfillPlannedCollection(ctx, eng, collection, batchSize)` —
idempotent, requires the `KeyScanBackend` capability (pgengine,
mysqlengine); (3) for acceleration of EXISTING data without migration, use
`ApplyLayout` generated columns instead. If a planned table is empty when it
should have data, check `Doctor`'s `--- Planned tables ---` section: it
lists every registered planned table with a live row count, so you can see
at a glance whether the collection you queried is registered — and on which
engine.

**Automated detection:** `cqrs-lint` catches this drift for you — rule
V007 (`v5-removed-api-usage`) flags every wholly-removed module (stack
presets, `storage/relational`, `storage/view`) and each deprecated symbol
above at its use site, with the ADR reference and the sanctioned replacement
in the suggestion. F030 covers the `transport/*` module imports. Run
`cqrs-lint .` in CI and the v5 cut becomes a non-event.

### "metaengine `Scan` only returns 100 rows — where are the rest?"

`TypedReader.Scan`/`ScanPage` default to a limit of **100** when no
`WithLimit` option is passed — a silent truncation, not an error. Pass
`WithLimit(n)` for a page size, or `WithLimit(0)` for an unbounded scan
(engines skip the SQL `LIMIT` clause entirely). Operators can re-pin the
store-wide default with the `metaengine.WithDefaultLimit(n)` plan option —
an explicit `WithLimit` on the scan always wins. Query-input structs with a
`Limit` field follow the same rule: `Limit: 0` means "default to 100", so set
an explicit large limit (or page through with `ScanPage` cursors) when you
need everything. Verify against `Doctor`'s row counts when a collection
looks suspiciously small.

### "Does the Turso engine support encryption at rest?"

Yes for embedded databases, via `tursoengine.WithEncryption(cipher, hexKey)`
(experimental upstream). Every page and the WAL are AEAD-encrypted; a wrong
key fails construction/load explicitly (`Decryption failed for page=N`), so
tampering is detected, not silently ignored. Key format differs by layer and
the mixup is the classic failure: the LOCAL engine takes HEX keys
(`openssl rand -hex 32`), Turso Cloud BYOK takes BASE64 keys
(`openssl rand -base64 32`). Cloud BYOK is a separate mechanism — the key
rides each connection (not the DSN) and is only configurable through Turso
tooling today, so `WithEncryption` rejects remote DSNs loudly. Cipher pick:
`CipherAES256GCM` when an auditor needs a NIST-approved name (HIPAA/PCI-DSS),
`CipherAEGIS256` otherwise (faster on AES hardware, not yet a finalized
standard). The engine redacts `encryption_hexkey` (and any `*key*` DSN
parameter) from error messages, and `WithEncryption` refuses a DSN that
already carries encryption parameters so exactly one key source remains.
Local ciphers: `aegis256`, `aegis128l` (+`x2`/`x4` variants), `aes128gcm`,
`aes256gcm` — no ChaCha20-Poly1305 locally (cloud-only). There is no native
rekeying upstream yet: rotation is export/reimport. The turso-go driver's
`database/sql` path opens EMBEDDED engines only; pure-remote connections to
an encrypted cloud database are not reachable from Go today.

### "Why can't my timers or queue claims live on dgraph (or the iroh Replicated wrapper)?"

Because a lease is a cross-writer promise, and these engines cannot make it.
Timers and queue claims ride `metaengine.DueClaimer` (ADR-0142), whose
contract is atomic multi-key claiming — what `SELECT ... FOR UPDATE SKIP
LOCKED` gives SQL engines and what DQL upserts cannot express: without
compare-and-set-with-expiry, two concurrent claimers can both believe they
won. The iroh `Replicated` wrapper is eventual-consistency CRDT sync — a
lease taken on one replica is invisible to peers until convergence, which is
silent divergence, not fencing.

These engines SAY so as data instead of failing at first use:
`EngineProfile.RefusedADTs` maps the ADT to the reason, `Doctor` renders it,
and the capability audit's universality rule fails any engine that neither
supports nor refuses a write-side ADT — refusal is a routing decision, not a
dead end. Route timers/claims/dedup to a native engine (sqlite, postgres,
mysql, duckdb, turso, any `queue/*` engine) or a degraded Map runtime
(memory/pebble/bbolt/badger, single-process), and keep dgraph for what it is
excellent at: graph-shaped reads.

## Benchmarking pitfalls

### "Why is my P100 1000x my P99?"

Nothing is wrong — `P100`/`Max` is the EXACT worst observed latency, tracked
per operation, while `P50-P99` are estimates over a bounded reservoir sample.
One scheduler hiccup, GC pause, or page fault lands in the max and nothing
else does, so on an otherwise quiet workload the max can sit orders of
magnitude above P99.

Reading it honestly:

- `P100` answers "what was the single worst experience?", not "what do
  users at the 99.9th percentile see?". With ~100 operations per repeat it
  IS essentially a single sample — do not gate on it (that is why
  `benchkit.HeadlineMetricNames()` and the noise gate exclude tail metrics;
  `write_p99_ns` was demoted 2026-09-20 for the same reason).
- `Min` is the exact fastest (same per-operation tracking): `Mean/Min`
  approximates how much scheduler wait and contention add on top of the
  backend itself.
- For a stabler tail signal, raise repeats (`--repeat N` + benchstat
  confidence intervals) rather than staring at a single run's max.

The write-tail ratio uses the exact max deliberately:
`WriteTailRatio = write_max_ns / write_p50` — a tame P99 must not hide the
one write that stalled the pipeline. See `recipes.md` §2.40 for the repeat
and CoV workflow.

### "The benchmark is slow; what is it bound by?"

Read the `Bound:` line at the end of the report's `Resources:` block before
touching code. It is one of `cpu`, `offCpu`, `memoryPressure`, `io` or
`inconclusive`, and it comes with the numbers it rests on: the on-CPU share
on the `CPU:` line, major page faults on the `RSS:` line, storage bytes per
event in the JSON (`writeBytes` divided by `totalEvents`) and in the benchstat
rows (`cpu_share`, `write_bytes_per_op`).

- `Bound: inconclusive` is the common case on a busy machine: the host was
  above one running job per CPU at the start or the end of the run, so no
  verdict is claimed. Re-run on a quiet machine instead of optimizing.
- `Bound: cpu` with a high sys share or a long `GC:` line points at the Go
  runtime, not at the storage layer.
- `Bound: io` or `Bound: offCpu`: re-run with `--blockprofile`,
  `--mutexprofile` and `--trace` to see where the run waits.

The thresholds and the perturbation check are in `SKILL.md`, section
Benchmarking ("What is the run bound by?").

## Documentation availability

### "Why does pkg.go.dev show no documentation for these modules?"

Nothing is broken and nothing needs fixing: the repository LICENSE is
proprietary ("All rights reserved"), and pkg.go.dev hides documentation for
non-OSS licenses **by design**. Verified empirically (2026-09-25 on
`system/v4@v4.9.0`; re-verified 2026-09-28 via `benchkit`, which carries its
own LICENSE copy and is hidden identically — sweeping LICENSE copies into the
module directories does not help, so do not attempt that "fix"). The
pkg.go.dev badges in the README still work as version links; for readable
docs use `go doc <module-path>` locally, or read `SKILL.md`.

## How do I evolve an event payload without breaking stored events?

Declare upcast ops — never hand-roll event rebuilds in projections. One
declaration per event type (`system.Schemas().Event[T](type, version, ops...)`
inside `system.New`, or `schema.Compile(...)` + `event.DecorateJournal` outside
it) compiles into a read-path chain: stored events come back at their CURRENT
shape while the journal stays untouched. The chain's rebuild is the only path
that preserves event identity AND stamps the schema version (idempotent by
construction). For derived fields the `schema.Transform` field map guarantees
nested maps are `map[string]any` regardless of JSON/CBOR encoding. Full recipe:
recipes.md §2.46; the snapshot twin (`decider.WithSnapshotStateVersion`) covers
state-shape changes the same way.

## Why did declaring a Schema suddenly fail validation with a dangling-consumed-event error?

Because a Schema declaration ACTIVATES the coeffect gate: declaring
`DomainConfig.Schema` makes the declaration count as the journal's event
universe, so every event type your projections CONSUME must also be declared
— otherwise `system.New` fails with `ErrDanglingEventSubscription` (hard) or
emits an advisory `coeffect.unconsumed_event`. The fix is the
`DomainConfig.Events` backstop: list the consumed types you have no upcast
for alongside the schema declarations. The depth-spec suite's upcaster test
(`systemscenario/depth_projection_test.go`) shows the shape: one declared
type with ops, one consumed type via `Events`. See also recipes.md §2.43
(upcasting + the coeffect gate note).

## How do I move the query audit log to its own engine?

Declare the `queries` instance explicitly — that is the entire change. The
standard topology (ADR-0165) keeps the query audit log on the WAL engine as a
NAMED concern precisely so this move is one line: `system.Standard` only
fills instances when you declare NONE, so adding an explicit instance list
replaces the preset wholesale. Point the `queries` role at a different engine
name and keep everything else identical:

```yaml
engines:
  primary:
    driver: postgres
    dsn: "postgres:///app?host=/run/postgresql&user=app"
  audit:
    driver: sqlite
    dsn: "file:/var/lib/app/audit.db"
instances:
  - role: source-of-truth
    engine: primary
  - role: queries
    engine: audit
  - role: projections
    engines: [primary, audit]
```

`system.Standard` is a no-op passthrough over that config (it only fills an
EMPTY instance list), so the same Go code boots both topologies. The
NixOS twin honors the same escape hatch: `cqrs.deployments.<name>.instances`
set explicitly suppresses the `standardTopology` filler.

## Why can't I enable cell versioning (or other sqliteengine options) through DeploymentConfig?

Because the operator config surface is narrower than the engine option
surface. `DeploymentConfig.Engines` (`EngineConfig`) and the metaengine
`DriverConfig` passed to driver factories expose Driver / DSN / Pragmas /
Priority / Durability / MaterializedViews / MaxOpenConns — but NOT
`sqliteengine.WithCellVersioning` / `WithRetention` (ADR-0141 temporal
cells), and drivers register as factories (database/sql model), so a
prebuilt engine cannot be injected either (verified against system v4.18.0
`engine_config.go`, metaengine v4.23.0 `registry.go`, 2026-11-13).

Options today: construct the sqlite engine directly and register your own
driver factory via `metaengine.RegisterDriver` before `system.New`; run a
non-standard topology with a caller-owned engine; or grow an upstream
`EngineConfig` field (design with the owner — I/O rule B). Do not open a
second storage path beside the substrate.

## A graph edge fold returns ONE Edge — how do I project N edges from one event?

The ADTGraph fold contract is `func(E) Edge` (or `EdgeRemoval`): one edge
per event occurrence (`edgeFold` in metaengine; advanced.md §6.13). An
event that carries a LIST of relations (e.g. a batch of facts → N skill
edges) has three shapes: emit one event per relation at the write side
(journal grows, replay stays exact); fold into a Multimap/Map collection
and derive edges in a second pass; or check multi-value fold support in
YOUR pinned version. VERIFIED 2026-11-13 on metaengine v4.23.0: a fold
returning `[]Edge` is a SILENT NO-OP — it constructs, plans, and applies
without error and stores ZERO edges (the unknown return type falls through
`onRecordFold`'s classifier). Loud rejection is an upstream gap; until it
ships, treat any non-canonical fold return as suspect and assert stored
row counts in specs. The same single-value arity applies to vector folds
(`func(E) Embedding`) and the same silent-drop risk to non-canonical
shapes generally. Also mind dispatch: `ExecuteTyped` routes by input
struct TYPE — two queries sharing an input type shadow each other; use
`ExecuteTypedByName` or distinct input types.

## Vector folds re-run on every rebuild — what does that cost?

`Projector.Rebuild` replays the journal through the same folds: a vector
fold calling a REMOTE embedding provider re-embeds (and pays for) the
entire corpus on every rebuild or `doctor --repair`-style replay.
metaengine has no embedding cache. Prefer deterministic offline embeddings
(hash-provider semantics) for rebuild-cheap vectors, or accept the cost
knowingly. Embedding dimension is pinned per collection — switching
providers mid-life requires a new collection, not an in-place swap.

## cqrs-lint findings: fold, write-path and read rules

> The semantic-rules wave, one entry per rule: the finding text as the reader
> sees it, the defect, and the fix (with the sanctioned exemption where one
> exists). The `<...>` slots in each message are filled with your collection,
> function and counts at the finding site.

### "Why does cqrs-lint call my projection fold non-idempotent (C045)?"

**C045 `non-idempotent-fold`** (high confidence for `metaengine.Delta`/`metaengine.Append` returns, medium for relative mutations alone): you see `collection "<name>": <N> non-idempotent fold arm(s) (<kinds>): replay, catch-up, and rebuild re-apply every event, so each relative update applies twice; return absolute state: one row per entity keyed by entity ID (read it back with GroupedCount), or key log entries by event ID`.

**Cause:** a fold arm of a `metaengine.Query` declaration returns a relative type (`metaengine.Delta` counter, `metaengine.Append` log append) or increments non-local state, so a re-delivered event counts twice on every replay, catch-up and rebuild. **Fix:** return absolute state, one row per entity (keyed by entity ID) or per event (keyed by event ID), read back with the typed reader's GroupedCount. Sanctioned exemption: a documented frozen contract like the commandlifecycle projections, waived inline with `//cqrs-lint:ignore(C045)` plus that reason.

### "Why does cqrs-lint flag my in-memory seen-keys guard (C046)?"

**C046 `memory-only-replay-guard`** (medium confidence): you see `write path "<fn>" guards with an in-memory seen-keys set (<expr>): it is lost on restart and is not shared between replicas, so a replayed request is applied again`.

**Cause:** a request path (a function taking `*http.Request` or `http.ResponseWriter`) guards its write with a process-local `map[string]struct{}` or `map[string]bool` of seen keys; the set dies with the process and is never shared between replicas, so after a restart or on a second instance the replayed request is applied again while the app looks guarded. **Fix:** claim the key durably before the write: `metaengine.DedupCheckAndRecord` over an engine collection, or the external go-idempotency module's CheckAndRecord; keep the map only as a cache in front of the durable claim.

### "Why does cqrs-lint flag a projection read before my dispatch (E024)?"

**E024 `write-guard-reads-projection`:** you see `write path "<fn>" decides from projection "<read>" before it dispatches: a projection is eventually consistent, so the guard can pass on stale data or refuse on data that is already there`.

**Cause:** a write path guards its dispatch with a projection read (a result that selects between refusing and continuing, or a uniqueness scan over its rows); the projection lags the journal, so the guard passes on stale data or refuses data that is already there. **Fix:** decide from the journal instead: fold the invariant in the decider (a `...StateFromJournal` load), claim the unique key through the engine (`metaengine.DedupCheckAndRecord` or an insert with a unique key), or let the domain decide in the command handler. Sanctioned exemption: when the business accepts the race, document it as a deliberate convergence check with an inline `//cqrs-lint:ignore(E024) <reason>`.

### "Why does cqrs-lint flag my read-then-dispatch command (E025)?"

**E025 `whole-state-command-from-read`:** you see `write path "<fn>" builds a command from projection "<read>" (<N> field(s) copied): a snapshot command carries projection state, so a concurrent write between the read and the dispatch is silently overwritten`.

**Cause:** the write path copies two or more fields of a projection read into the command literal (a type named `...Cmd` or `...Input`) it dispatches, so the command carries a projection snapshot and overwrites a concurrent write that landed between the read and the dispatch; one copied field is reference resolution (an ID) and stays silent. **Fix:** send the intent, not the snapshot: a narrow command with only the fields the caller changes (the decider applies them to journal truth), or fold the current state in the decider (a `...StateFromJournal` load).

### "Why does cqrs-lint flag my multi-step HTTP handler (E026)?"

**E026 `process-in-delivery-layer`** (high confidence): you see `write path "<fn>" runs a multi-command process in the delivery layer (up to <N> dispatches on one request path): the rule lives in an HTTP handler, so a CLI, a job or an import cannot reuse it` (the message appends `, <K> inside a loop` when loop dispatches chain commands per iteration).

**Cause:** a handler dispatches two or more commands on one execution path, so the process exists once per delivery channel and every step is dispatched with no atomic boundary; sibling branches do not add up (a switch that picks one helper per request dispatches once) and a loop of independent single commands is a batch. **Fix:** move the sequence into an application process (a method on the application system that takes the intent and performs the dispatches) and let the handler only parse and call it; for multi-step rules prefer a saga (deriver) so every step is an event reaction.

### "Why does cqrs-lint flag system.Limit without system.OrderBy (P016)?"

**P016 `limit-without-order`** (high confidence): you see `capped read "<collection>" (system.Limit without system.OrderBy): the engine returns an arbitrary subset, so the page content is not stable across runs or engines` (when the result is sorted afterwards the message adds: `the result is sorted after truncation, so the sort only orders an arbitrary subset`).

**Cause:** a capped `system.Find` carries no `system.OrderBy`, so which rows land in the page follows the engine's undefined row order and differs across runs and engines; `system.Unlimited` or `system.Exact` next to `system.Limit` does not silence the rule, while an opts... spread does (the option set is unknown at the call site). **Fix:** pass `system.OrderBy(field, system.Asc)` before `system.Limit`, or read the whole collection with `system.Unlimited` and sort in Go.

### "Why does cqrs-lint now flag my system.Find as an uncapped read (F031)?"

**F031 `scan-without-limit` extension** (one warning per module scope, the first uncapped read only): you see `Uncapped read (a metaengine Scan without WithLimit or a system.Find without Limit/Unlimited/Exact) silently truncates at 100 rows; larger collections return wrong (partial) results`.

**Cause:** the nudge used to coach only metaengine reader Scans; it now also coaches a generic `system.Find` whose options carry no `system.Limit`, `system.Unlimited` or `system.Exact`, because an unbounded read silently truncates at 100 rows and page 101 never knows rows are missing. The rule stays silent once the operator sets the store-wide ceiling `metaengine.WithDefaultLimit`. **Fix:** pass `metaengine.WithLimit(n)` (WithLimit(0) for intentionally unbounded) or `system.Limit(n)`; make the full read explicit with `system.Unlimited`, or `system.Exact` to turn truncation into an error. The Scan half is the "Scan only returns 100 rows" pitfall above.

### "Why does cqrs-lint call my SortOnField declaration dead (F034)?"

**F034 `declared-sort-never-applied`** (severity info, medium confidence): you see `Declared sort/filter on "<collection>" is never applied: no read of the collection passes system.OrderBy/Where or a reader WithSort/WithFilter, so the planned index or ordering is unused`.

**Cause:** a `metaengine.Query` declaration carries `metaengine.SortOnField` or `metaengine.FilterOnField` (which ask the planner for an ordered layout or an index) but no read applies the sort or filter, so the declaration is dead configuration and the planned index is never used; the code is correct, only the declaration is unused. **Fix:** pass `system.OrderBy`/`system.Where` on the `system.Find` that reads the collection, or `metaengine.WithSort`/`metaengine.WithFilter` on the typed reader, or drop the declaration and sort in Go. An option spread into a read (opts...) is invisible to the scan: waive that site with `//cqrs-lint:ignore(F034)` plus a reason.
