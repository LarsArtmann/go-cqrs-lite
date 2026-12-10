## 6. Advanced Patterns

> **Contents:**
>
> - [§6.1 Tombstone Soft-Delete & Rebirth](#61-tombstone-soft-delete--rebirth)
> - [§6.2 Command & Query Persistence (audit trail)](#62-command--query-persistence-audit-trail)
> - [§6.3 Stream Listing](#63-stream-listing-read-model-for-all-streams)
> - [§6.4 Watermill Integration](#64-watermill-integration)
> - [§6.5 Turso Offline-First](#65-turso-offline-first)
> - [§6.6 Pebble as KV Store](#66-pebble-as-kv-store)
> - [§6.7 Code Generation (cqrs-gen)](#67-code-generation-cqrs-gen)
> - [§6.8 gRPC Transport](#68-grpc-transport-remote-commandquery-dispatch--removed)
> - [§6.9 Managed Projection Host](#69-managed-projection-host-crash-restart--checkpoint--dlq)
> - [§6.10 Scenario-Testing DSL](#610-scenario-testing-dsl-givenwhenthen)
> - [§6.11 Scheduled Commands / Durable Deadlines](#611-scheduled-commands--durable-deadlines)
> - [§6.12 Reactive Command Derivation (deriver)](#612-reactive-command-derivation-deriver)
> - [§6.13 Graph-Native Read Models (metaengine Graph ADT; legacy: graph)](#613-graph-native-read-models-metaengine-graph-adt-legacy-graph)
> - [§6.14 Prometheus Metrics Export](#614-prometheus-metrics-export-prometheus)
> - [§6.15 SSE Streaming vs CatchUpSubscriber](#615-sse-streaming-vs-catchupsubscriber--which-replay-path)
> - [§6.16 Metaengine SSE & Cursor Pagination](#616-metaengine-sse-streaming--cursor-pagination-metaengine)
> - [§6.16b Failure Modes — read first](#616b-failure-modes--read-first)
> - [§6.17 Flight Recorder](#617-flight-recorder--execution-trace-capture-flightrecorder)
> - [§6.18 Command Lifecycle as Event Streams](#618-command-lifecycle-as-event-streams-commandlifecycle--adr-0117)
> - [§6.19 Operator-Driven Layout Planning](#619-operator-driven-layout-planning-metaengine--adr-0124)
> - [§6.20 Point-in-Time Reads: Versioned Cells & AsOf Routing](#620-point-in-time-reads-versioned-cells--asof-routing-metaengine--adr-0141)

### 6.1 Tombstone Soft-Delete & Rebirth

```go
// Delete: append a deletion event to the stream (ADR-0114)
deleted, _ := event.New("user.deleted", streamID, "User", version, UserDeleted{})
store.Save(ctx, ref, []event.Event{deleted}, expectedVersion)

// Detect: use listing/ with a type-driven status classifier
reader := listing.NewInMemoryStreamReader(journal,
    listing.WithStatusClassifier(listing.NewStatusClassifier(
        []event.Type{"user.deleted"}, nil,
    )),
)
page, _ := reader.ListWithStatus(ctx, listing.ListOptions{})
// page.Items[i].Status → listing.StatusActive | listing.StatusTombstoned

// Rebirth: emit a new event after the deletion event
// See example/taskmanager/ for the full tombstone + rebirth cycle
```

### 6.2 Command & Query Persistence (audit trail)

```go
// Persist commands for audit/replay
cmd, _ := command.NewPersistedCommand("user.create", ref, payload)
cmdStore.Save(ctx, ref, cmd)              // CommandSink
cmds, _ := cmdStore.Load(ctx, ref)        // CommandSource
var journal command.CommandJournal = cmdStore        // ReadAll (global)
var seekable command.SeekableCommandJournal = cmdStore // ReadFrom(afterCmdID, limit)

// Persist queries
pq, _ := query.NewPersistedQuery("user.get", payload)
qStore.SaveQuery(ctx, pq)                 // QuerySink
queries, _ := qStore.LoadQueries(ctx, after) // QuerySource
```

### 6.3 Stream Listing (read model for all streams)

```go
import (
    "github.com/larsartmann/go-cqrs-lite/listing/v4"
    "github.com/larsartmann/go-cqrs-lite/storage/v4"
)

// In-memory reader (consumes a Journal to track stream statuses)
reader := listing.NewInMemoryStreamReader(journal)
builder := listing.NewListBuilder(reader)

// For SQL-backed listing, register the projection with the runner:
// proj, _ := storage.NewStreamProjection(ctx, db, "stream_listing", dialect)
// runner.Register(proj)

// reader.List() → []StreamListing with Status: Active | Deleted
```

### 6.4 Watermill Integration

> Broker powers/tradeoffs/limits, backend selection matrix, and the
> troubleshooting table live in the sibling **watermill skill**
> (`.agents/skills/watermill/SKILL.md`) — load it for any cross-process
> delivery question.

```go
// Bridge go-cqrs-lite events to a Watermill router
publisher := watermill.NewPublisherAdapter(bus)      // wraps event.Publisher
subscriber := watermill.NewSubscriberAdapter(bus)     // wraps event.Bus
messages, _ := subscriber.Subscribe(ctx, "user.created")
// Use with standard Watermill handler funcs
```

#### 6.4.1 Broker Backends (NATS / Redis / ValKey / Kafka) — the sanctioned path

No native `transport/nats/` or `transport/redis/` modules exist — and none are
planned (ADR-0025, superseded). The `watermill/` adapter is broker-agnostic:
inject any Watermill-compatible `message.Publisher`/`message.Subscriber` from
the official plugins ([watermill-nats](https://github.com/ThreeDotsLabs/watermill-nats),
[watermill-redisstream](https://github.com/ThreeDotsLabs/watermill-redisstream),
Kafka, Google Pub/Sub, …).

```go
// Direction 1: publish cqrs events TO a broker (JetStream shown)
pub := watermill.NewEventPublisher(natsPublisher, "cqrs.events") // event.Publisher
cmdPub := watermill.NewCommandPublisher(natsPublisher, "cqrs.commands")

// Direction 2: full EventBus/CommandBus over a broker backend
bus, _ := watermill.NewEventBus(
    watermill.WithBackend(natsPublisher, natsSubscriber, natsCloser),
)
cmdBus, _ := watermill.NewCommandBus(
    watermill.WithCommandBackend(/* publisher, subscriber, closer */),
)
```

For the JetStream recipe (stream config, subject mapping `cqrs.events.<type>`,
durable consumers, CatchUpSubscriber replay integration), see
`docs/planning/nats-transport-design.md`.

### 6.5 Turso Offline-First

```go
import "github.com/larsartmann/go-cqrs-lite/storage/turso/v4"

// Offline-first: local embedded Turso Database with background sync to Turso cloud
db, _ := turso.OpenSync(ctx, "file:local.db", "libsql://my-db.turso.io", authToken)
backend, _ := turso.NewBackend(db)
// Or without sync: db, _ := turso.Open("file:local.db")
```

### 6.6 Pebble as KV Store

```go
import (
    "github.com/cockroachdb/pebble"
    cqrspebble "github.com/larsartmann/go-cqrs-lite/storage/pebble/v4"
)

db, _ := pebble.Open(dir, &pebble.Options{})               // raw cockroachdb/pebble
kvStore, _ := cqrspebble.NewKVStore(db, cqrspebble.WithSyncWrites())
defer kvStore.Close()
kvStore.Set([]byte("k"), []byte("v"))
val, _ := kvStore.Get([]byte("k"))
```

### 6.7 Code Generation (cqrs-gen)

`cqrs-gen` derives the wiring a marked message implies, and nothing else: no
folds, no projections, no placement ([ADR-0168](../../../../docs/adr/0168-cqrs-gen-derives-message-wiring.md)).
A marker carries the **wire name**; one `cqrs_gen.go` is written per package.

```go
//cqrs:command user.create
type CreateUserCmd struct {
    *command.BasicCommand
    Name string
}

//cqrs:event user.created v2
type UserCreated struct {
    UserID id.StreamID
}
```

```bash
go install github.com/larsartmann/go-cqrs-lite/cmd/cqrs-gen/v4@master

# the train cuts no releases: @latest is the 2026-10 generator that predates
# this contract, and the binary must be on PATH for go generate
cqrs-gen --catalog ./...   # typed constructors, registration, catalog declarations
cqrs-gen --catalog --check ./...   # CI gate: the directive's flags; fail on a missing or stale file
```

Per marked struct it derives a typed constructor (`NewX` for a command or
query that embeds the library envelope, `NewXEvent` for an event, stamping the
marker's schema version), the composition-root registration (`RegisterXCmd(sys,
streamType, decide)`, `RegisterX(sys, handler)`) and, with `--catalog`, a
`CatalogMessages()` function. A hand-written `NewX` is kept. The full contract:
[`cmd/cqrs-gen/v4/README.md`](../../../../cmd/cqrs-gen/v4/README.md).

### 6.8 gRPC Transport (remote command/query dispatch) — REMOVED

> `transport/grpc` was deprecated (ADR-0127) and **deleted 2026-10-17**
> (delete-at-zero: zero fleet consumers; pinned v4 tags still resolve from
> the module proxy). For remote command/event distribution use the
> `watermill/` bridge (`NewCommandPublisher`, `WithBackend`) over a broker;
> for plain gRPC, bridge your dispatcher over grpc-go directly.
> Symbol-by-symbol migration table:
> [`MIGRATION-grpc-to-v5.md`](../../../../docs/MIGRATION-grpc-to-v5.md).

### 6.9 Managed Projection Host (crash-restart + checkpoint + DLQ)

The "last loop every consumer rewrites", now a library module. Composes any
`event.SeekableJournal` + `event.CheckpointStore` + your `projection.Projection`s
into a managed lifecycle with per-projection goroutines, exponential-backoff
restarts, persisted checkpoints, and a poison-message dead-letter queue.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/projection/v4"
    "github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
)

// journal: any event.SeekableJournal (MemoryStore, SQLEventStore, pebble.EventStore, ...)
// cpStore: event.CheckpointStore (storage/memory's MemoryCheckpointStore, SQLCheckpointStore, ...)
host, _ := projectionhost.New(journal, cpStore,
    projectionhost.WithBatchSize(100),
    projectionhost.WithDeadLetterStore(projectionhost.NewMemoryDeadLetterStore(), 3), // poison after 3 retries
)
_ = host.Register(&UserProjection{})   // Register returns error; Name() must be unique
_ = host.Register(&OrderProjection{})

go host.Start(ctx)    // one goroutine per projection; crash auto-restart + exponential backoff
defer host.Stop()     // graceful drain (30s timeout)

for _, s := range host.Status() {     // health snapshot per worker
    fmt.Printf("%s: %s processed=%d errors=%d restarts=%d\n",
        s.Name, s.Status, s.Processed, s.Errors, s.Restarts)
}
// Worker states: idle, running, backoff, draining, stopped, failed.
// Reads directly from event.SeekableJournal — NO message-bus dependency.
// For live (push) delivery alongside replay, pair with watermill/CatchUpSubscriber.

// Projection lag metric (register as Prometheus gauge):
lag := host.LagDuration() // time.Duration since last processed event
```

#### Projectionhost lifecycle (replay → live → DLQ)

Understanding the lifecycle prevents common integration mistakes:

1. **Host starts** → spawns one goroutine per registered projection.
2. **Replay phase** → reads events from `SeekableJournal` in batches (`WithBatchSize`).
   Each event is passed to `projection.Handle(ctx, evt)`.
3. **Checkpoint advance** → after each successful event, the checkpoint is persisted.
4. **Live transition** → when the journal catch-up completes, the host transitions
   to the subscriber (if `WithSubscriber` was configured). Event-ID dedup prevents
   double-processing at the replay→live boundary. Ordering is NOT automatic: add
   `WithLiveDeliveryAfterCatchUp()` for non-blocking subscribers; `system.New`
   does it for you.
5. **Error handling (family-gated)** → on `Handle` error the error family decides:
   Rejection/Corruption (non-retryable poison) exhausts `WithMaxRestarts` retries,
   then the event goes to the dead-letter store (`WithDeadLetterStore`) and the
   worker advances to the next event. Transient/Infrastructure (retryable) failures
   never quarantine — the worker enters exponential backoff (`WithBackoff`) and
   re-reads the same event; when the restart budget is exhausted the worker lands
   loudly in `failed` state (`WithOnFailed` fires, `CheckStaleness` reports stale).
6. **Poison messages** → only non-retryable events land in the DLQ. Use
   `host.ReplayDeadLetters(ctx, projectionName)` to retry after fixing the handler.
7. **Stop → Start rebuild** → `Start` after `Stop` works on the SAME host: fresh
   workers are built and `Status()` counters reset. `ForceStop(ctx)` bypasses the
   graceful drain when a handler hangs.

#### SQL-backed dead-letter store (survives restarts)

The in-memory `MemoryDeadLetterStore` is development-only. For production, implement
the `DeadLetterStore` interface against SQL:

```go
// DeadLetterStore interface (implement for SQL persistence):
//   Store(ctx, DeadLetterEntry) error
//   List(ctx, projectionName string) ([]DeadLetterEntry, error)
//   Delete(ctx, projectionName, eventID string) error
//   Purge(ctx, projectionName string) error

// Example: SQLDeadLetterStore implements DeadLetterStore over *sql.DB
type SQLDeadLetterStore struct { db *sql.DB }

// Wire it into the host:
host, _ := projectionhost.New(journal, cpStore,
    projectionhost.WithDeadLetterStore(&SQLDeadLetterStore{db: db}, 3),
)
// Poison messages survive restarts. Replay them after fixing the handler:
_ = host.ReplayDeadLetters(ctx, "user-projection")
```

#### Projectionhost + EventBus + CatchUpSubscriber (live delivery)

The projectionhost drains the journal then idles. For live push delivery, pair it
with `watermill.CatchUpSubscriber`. The two coexist without conflict:

```go
// 1. Existing EventBus for live event delivery
bus := watermill.NewEventBus()

// 2. Projectionhost reads from the journal (replay + checkpoint)
host, _ := projectionhost.New(seekableJournal, cpStore,
    projectionhost.WithBatchSize(500),
)

// 3. CatchUpSubscriber for projections that need replay→live handoff
catchUp, _ := watermill.NewCatchUpSubscriber(seekableJournal, liveSub, cpStore, logger)

// 4. Wire projections:
//    - Simple projections: register with host (reads journal directly)
//    - Ordered projections: consume catchUp.Subscribe() from a single goroutine
_ = host.Register(&UserProjection{})
go host.Start(ctx)

msgs, _ := catchUp.Subscribe(ctx, "user.created")
go func() {
    for msg := range msgs {
        orderProjection.Handle(ctx, watermill.MessageToEvent("user.created", msg))
        msg.Ack()
    }
}()
```

**⚠️ ORDERING:** `projectionhost` workers run sequentially within a single projection
(one goroutine per projection, FIFO from journal). For ordered multi-projection
delivery, consume the `CatchUpSubscriber` output channel from a single goroutine.

**⚠️ LIVE DELIVERY IS NOT ORDERED BEHIND THE CATCH-UP DRAIN BY DEFAULT:** for
hand-built hosts, a worker's live bus handler and its post-subscription
catch-up drain share one mutex (`handleMu`) that only serializes them: a newer
live event can be applied before an older journaled one that the drain is
still reading. An overwrite-style fold (an unconditional insert, for example)
then loses the newer state. Add `WithLiveDeliveryAfterCatchUp()`: live
delivery then waits behind the drain, an event the drain already applied is
not applied again, and a worker cancel or stop while an event waits leaves it
unapplied (the journal keeps it for the next catch-up). Only for NON-BLOCKING
subscribers whose `SubscribeAll` registers the handler and returns (in-process
buses, including `github.com/larsartmann/go-cqrs-lite/watermill/v4`
`EventBus`): with a blocking `SubscribeAll` (NATS, Postgres LISTEN/NOTIFY, a
raw Watermill subscription) the call never returns, the catch-up drain never
runs and every live event would wait forever. `system.New` sets the option
itself whenever it built the bus, so `system/v4` consumers get the ordering by
default; a hand-built host opts in explicitly:

```go
host, err := projectionhost.New(journal, cpStore,
    projectionhost.WithSubscriber(bus),               // bus.SubscribeAll registers and returns
    projectionhost.WithLiveDeliveryAfterCatchUp(),    // live delivery waits for the catch-up drain
)
```

**⚠️ WATERMARK ORDERING ASSUMPTION:** the catch-up watermark dedup compares event
IDs (ULIDs, time-sortable). Cross-process clock skew can mint an event whose ID
sorts below the watermark — it is suppressed live and stays missing until the
next restart, where replay from the checkpoint recovers it. The staleness window
is bounded by the producer's skew; recovery is automatic on restart.

#### Projection idempotency (at-least-once delivery)

Event delivery is **at-least-once** — the same event may be replayed after a crash
or restart. Your projection handlers MUST be idempotent. Common patterns:

```go
// Pattern 1: INSERT OR REPLACE (SQLite) — last-write-wins
sink.Upsert(ctx, "users", storage.Row{"id": userID, "name": name})

// Pattern 2: INSERT OR IGNORE — first-write-wins (created events)
sink.Ensure(ctx, "users", storage.Row{"id": userID, "created_at": ts})

// Pattern 3: Content-hash tracking — verify before applying
// Store a hash of the last applied event ID; skip if already seen.
```

The `WithSubscriber` dedup handles the replay→live boundary, but NOT cross-restart
replay idempotency. Your handlers must handle both cases.

### 6.10 Scenario-Testing DSL (Given/When/Then)

Fluent BDD for deciders and projections — no store or bus needed, just pure functions.

```go
import "github.com/larsartmann/go-cqrs-lite/scenario/v4"

// Decider: pure fold + pure decide
scenario.Given[incrementCmd, counterState](t, foldCounter, counterState{},
    mustEvent(evtIncremented)).            // pre-existing events folded into state
    When(incrementCmd{}, decideIncrement).  // pure decide function
    Then(evtIncremented)                    // asserts emitted event TYPES
// Variants:
//   .ThenError(target)                 // asserts decide returns an error wrapping target
//   .ThenState(fold, initial, expected)// folds produced events, asserts final state

// GivenState: convenience variant (no unused Cmd type parameter)
scenario.GivenState[CounterState](t, foldCounter, counterState{},
    mustEvent(evtIncremented)).
    When(nil, func(s counterState, _ any) ([]event.Event, error) { return []event.Event{evtIncremented}, nil }).
    Then("counter.incremented")

// Projection: feed events, assert no error
scenario.GivenProjection(t, &UserProjection{}, evt1, evt2).ThenNoError()
scenario.GivenProjection(t, &BrokenProj{}, badEvt).ThenError() // expects >= 1 error
```

When the wiring itself is under test, the system-level twin takes over:
`systemscenario` (ADR-0153) boots a REAL `system.New` with the production
DomainConfig/DeploymentConfig — dispatch, journal diffs, poll-awaited
queries, captured command chains (sagas), and manual-clock timer firing.
See recipes.md §2.43 for the full walkthrough; the mapping:

| scenario/v4 (functional core)      | systemscenario (system tier)              |
| ---------------------------------- | ----------------------------------------- |
| `Given(t, apply, initial, events)` | `Given(events...)` (journal + bus seed)   |
| `When(cmd, decide)`                | `When(cmd)` (real dispatch)               |
| `Then(types)`                      | `Then(types...)` (journal diff)           |
| `ThenQueryResult(fn, want)`        | `ThenQuery(fn, want)` (awaits projection) |
| `ThenError(target)`                | `ThenError`/`ThenErrorFamily`             |
| vacuous guard                      | vacuous guard (ported)                    |

### 6.11 Scheduled Commands / Durable Deadlines

Classic ES need — "cancel the order 30 minutes after creation if still unpaid" — as a
library primitive. `TimerStore` persists timers across restarts; `Scheduler` polls and
dispatches. Scheduling is idempotent (same `TimerID` is a no-op), so it is safe to
re-schedule on command retry.

```go
import "github.com/larsartmann/go-cqrs-lite/scheduling/v4"

store := scheduling.NewMemoryTimerStore()
sched := scheduling.New(store, func(ctx context.Context, t scheduling.Timer) error {
    return cmdDispatcher.Dispatch(ctx, t.Payload.(CancelOrderCmd))
},
    scheduling.WithPollInterval(500*time.Millisecond),
    scheduling.WithMaxRetries(5),
)

_ = store.Schedule(ctx, scheduling.Timer{
    ID:      "order-123-timeout",
    FireAt:  time.Now().Add(30 * time.Minute),
    Payload: CancelOrderCmd{OrderID: "123"},
})
_ = store.Cancel(ctx, "order-123-timeout") // order paid → cancel the timeout

go sched.Start(ctx) // polls Due(), dispatches via callback, MarkFired(); retries failures
```

### 6.12 Reactive Command Derivation (deriver)

Derive commands from events — the reactive link that replaces hand-rolled
sagas. A `Deriver` is a pure function: event → zero or more commands. Derivers
compose with `.Then()` (fan-out) and `.Filter()` (event-type matching), and
wire into the event bus as a catch-all subscriber. Safe for at-least-once
delivery: the same event always produces the same commands, so idempotency at
the command handler deduplicates replays.

```go
import "github.com/larsartmann/go-cqrs-lite/deriver/v4"

// A deriver: user.created → send welcome email + sync to CRM
sendWelcomeEmail := deriver.Deriver(
    func(_ context.Context, evt event.Event) ([]command.Command, error) {
        cmd, err := command.New("email.send_welcome", evt.StreamID())
        if err != nil {
            return nil, err
        }
        return []command.Command{cmd}, nil
    },
)
syncToCrm := deriver.Deriver(
    func(_ context.Context, evt event.Event) ([]command.Command, error) {
        cmd, err := command.New("crm.upsert_user", evt.StreamID())
        if err != nil {
            return nil, err
        }
        return []command.Command{cmd}, nil
    },
)

// Compose (fan-out) + filter (only user.created) + wire into the bus
composed := sendWelcomeEmail.Then(syncToCrm).Filter("user.created")
bus.SubscribeAll(composed.AsHandler(cmdDispatcher))
// ADR-0040: functional/composable API over a declarative rule registry.
```

### 6.13 Graph-Native Read Models (metaengine Graph ADT; legacy: graph)

**The modern path (v5 direction, ADR-0123):** model relations as domain
events and fold them into `metaengine.Edge` records inside a
`metaengine.Query[Q,R]`. The planner classifies the query as the Graph ADT
(`ReadTraversal`) and routes depth-limited traversals to the deployed
engine — sqlite/turso/pg/mysql/duckdb run recursive CTEs over
`meta_graph_edges`, Dgraph runs native `@recurse`, badger prefix-scans BFS,
everything else takes the `metaengine.GraphBFS` fallback. Retraction is
deletion-as-domain-event (ADR-0114): an `EdgeRemoval` fold removes exactly
the edge the retracted fact added.

```go
// sample/sample2 are zero-value payload types registered per event type;
// edgeFold/removeFold are the fold funcs returning Edge/EdgeRemoval.
query := metaengine.Query[Reachability, []string]("follow_graph",
    metaengine.OnRecordTyped("user.followed", sample, edgeFold),      // → metaengine.Edge
    metaengine.OnRecordTyped("user.unfollowed", sample2, removeFold), // → metaengine.EdgeRemoval
)
// declared via system.RawQuery(query) in DomainConfig.Projections;
// reads via metaengine.ExecuteTyped[Reachability, []string](ctx, sys.MetaEngine(), in)
```

Copy-paste recipe with the full composition-root wiring:
[recipes.md §2.44](recipes.md#244-graph-native-read-models--edge-folds-traversal-retraction-system--metaengine).
Behavior-verified reference application (runnable main + systemscenario BDD
suite): [`example/graph-native`](../../../../example/graph-native/domain.go).

**Engine support:** memory, sqlite, turso, postgres, mysql, duckdb
(recursive CTE), badger (prefix-scan BFS + undirected), dgraph (native
`@recurse`), iroh (programmatic `irohengine.Replicated` wrapper — NOT a
registry driver) — **pebble and bbolt do NOT support ADTGraph** (the planner
fails graph queries on them with an unsupported error). Graph capability is
per-feature, not all-or-nothing: duckdb adds and traverses edges but has no
`GraphRemoveEdge` and no undirected traversal. The generated, gated
per-engine matrix (graph / edge removal / undirected / CGo):
[docs/engine-capabilities.md](../../../../docs/engine-capabilities.md).
Undirected traversal (`Undirected: true` input field) is an optional
capability (`metaengine.HasUndirectedGraphSupport`): engines without it
report the missing capability instead of guessing.

**Known limitation — flat node identity in `graphadapter`:** the in-memory
`metaengine/graphadapter` bridge (engine name `graph-memory`) stamps every
node with the same label/`id` key prop, so distinct node TYPES (User vs
Task) share one namespace. Escape hatch: `Adapter.Driver()` returns the
underlying `graph.MemoryDriver` for label-rich direct reads
(`Traverse`/`Neighbors`/`ShortestPath`). The engine-backed path (sqlite,
dgraph, ...) does not use graphadapter and is unaffected.

**Known limitation — label-less edges (ADR-0156):** `metaengine.Edge` is a
flat `{From, To}` pair with identity `(collection, From, To)` — edges carry
no relationship type. Model multi-relational graphs as ONE COLLECTION PER
RELATION (one fold each); `Adapter.Driver()` remains the escape hatch for
native label/predicate access. Labeled edges are a v5 candidate gated on a
named fleet consumer need ([ADR-0156](../../../../docs/adr/0156-graph-edge-labels-at-v5.md)).

**Reads are NOT abstracted (ADR-0038):** writes are portable (openCypher
MERGE semantics), reads are engine-native by design. The only
`graph.GraphDriver` implementation shipped is the in-memory reference
`MemoryDriver` (Go-native read API); a Neo4j/Memgraph driver would expose
its native Cypher/Gremlin directly, but none ships — implement
`graph.GraphDriver` yourself and validate with the `graph/graphtest`
contract suite.

**Legacy tier (DEPRECATED, removed in v5 — ADR-0123):** `graph.GraphProjection`
(with `Handler`, `WithSchema`, `NewGraphProjection`) merges events into
nodes and edges through a `graph.GraphSink` directly, outside the planner.
Read it only to migrate existing v4 code; edges-only reads move to the
metaengine Graph ADT above.

```go
import "github.com/larsartmann/go-cqrs-lite/graph/v4"

driver := graph.NewMemoryDriver()
proj, _ := graph.NewGraphProjection("discord-graph", driver,
    func(ctx context.Context, evt event.Event, sink graph.GraphSink) error {
        var p MessageCreated
        _ = json.Unmarshal(evt.Payload(), &p)
        msgRef := graph.NodeRef{Label: "Message", KeyProp: "id", KeyValue: p.ID}
        sink.MergeNode(msgRef, map[string]any{"created_at": p.CreatedAt})
        // Auto-creates endpoint nodes — handlers need not pre-merge.
        sink.MergeEdge(graph.EdgeRef{Type: "AUTHORED_BY", From: msgRef,
            To: graph.NodeRef{Label: "User", KeyProp: "id", KeyValue: p.AuthorID}}, nil)
        // The recursive edge — relational tier needs WITH RECURSIVE CTE.
        if p.ReplyToMessageID != "" {
            sink.MergeEdge(graph.EdgeRef{Type: "REPLY_TO", From: msgRef,
                To: graph.NodeRef{Label: "Message", KeyProp: "id", KeyValue: p.ReplyToMessageID}},
                map[string]any{"at": p.CreatedAt})
        }
        return nil // atomic: all merges commit or all roll back
    }, []event.Type{"MESSAGE_CREATED"})
// proj implements projection.Projection → register with projectionhost or any runner.

// Schema validation (opt-in, ADR-0039) — catch typos at the sink boundary:
schema := &graph.Schema{
    Nodes: []graph.NodeType{{Label: "User", KeyProp: "id", Properties: []graph.PropertyType{{Name: "name"}}}},
    Edges: []graph.EdgeType{{Type: "AUTHORED_BY", FromLabel: "Message", ToLabel: "User"}},
}
proj, _ = graph.NewGraphProjection("graph", driver, handler, types, graph.WithSchema(schema))

// Read API (MemoryDriver only — Go-native predicates, NOT a query language)
ancestors := driver.Traverse(msgRef, "REPLY_TO", -1)   // BFS unlimited depth
neighbors, edges := driver.Neighbors(centerRef)          // 1-hop adjacency
path, _ := driver.ShortestPath(userA, userB)             // BFS shortest path
```

### 6.14 Prometheus Metrics Export (prometheus)

OTel→Prometheus bridge: expose all CQRS metrics (command/event/query) at the
standard `/metrics` endpoint. Wraps the OTel Prometheus exporter so any
`middleware.NewOTelMetricsRecorder` instruments are automatically exposed.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/prometheus/v4"
    "go.opentelemetry.io/otel"
)

provider, handler, _ := prometheus.Setup() // one call: MeterProvider + /metrics handler
defer provider.Shutdown(context.Background())
otel.SetMeterProvider(provider.AsMeterProvider())

// Expose /metrics for Prometheus scraping
mux.Handle("/metrics", handler)

// Custom registry (multi-tenant / shared)
provider, handler, _ = prometheus.Setup(prometheus.WithRegistry(myRegistry))
```

---

### 6.15 SSE Streaming vs CatchUpSubscriber — Which Replay Path?

> **Deletion notice (2026-10-17):** `transport/http` was deleted under ADR-0127 +
> ADR-0152's zero-consumer rule; only old pinned v4 tags still resolve from the
> module proxy. The `SSEBroker` column below is **historical migration context**.
> On current master, compose [`go-sse`](https://github.com/larsartmann/go-sse)
> over `event.Bus` + `event.SeekableJournal` for browser event-log streaming.

`go-sse` (current) and `watermill.CatchUpSubscriber` solve the
**catch-up problem**: deliver historical events (replay) then seamlessly
transition to live events. They share the same dedup ring and batched journal
read patterns. **Pick based on where events need to arrive:**

| Need                              | `go-sse` endpoint (historical `SSEBroker` shape)                                      | CatchUpSubscriber (`watermill`)                                                                  |
| --------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| **Destination**                   | Browser / HTTP client (text/event-stream)                                             | Watermill message channel (in-process or broker)                                                 |
| **Transport**                     | HTTP/1.1 or HTTP/2, unidirectional                                                    | Any Watermill subscriber (GoChannel, NATS, Kafka, Redis)                                         |
| **Reconnect protocol**            | Native `Last-Event-ID` header                                                         | Manual: checkpoint store persists last-processed EventID                                         |
| **Bidirectional?**                | No (server→client only)                                                               | No (but the broker can be bidirectional if you publish back)                                     |
| **Throughput target**             | ~100s–1000s of clients per broker                                                     | 1 consumer per topic (projections are sequential)                                                |
| **Ordering guarantee**            | Per-client FIFO (single handler goroutine)                                            | Per-topic FIFO (single goroutine per subscription)                                               |
| **Backpressure when client slow** | Non-blocking send, event dropped (configurable)                                       | Channel-buffered, blocks publisher when full (or use GoChannel `BlockPublishUntilSubscriberAck`) |
| **Replay cap**                    | `WithReconnectJournal(journal, limit)` + `WithReplayTimeout` + `WithReplayByteBudget` | Unbounded batched streaming (500/batch), checkpoint-driven                                       |
| **Metrics**                       | `WithReplayMetrics` (duration, events, incomplete counters)                           | Span attributes only                                                                             |
| **Best for**                      | UI dashboards, notification feeds, browser push                                       | Server-side projections, integrations, async workers                                             |

**Rule of thumb:**

- **Browser/client-facing** → compose `go-sse` (the deleted broker's wire/replay patterns — `Last-Event-ID`, heartbeats, replay budgets — are the migration blueprint). Pair with a reverse proxy (Nginx/Cloudflare) that supports SSE.
- **Server-side projections / integrations** → `CatchUpSubscriber` + `projectionhost.Host`. Survives crashes, checkpoint-persisted, routes through any Watermill-compatible broker for multi-instance scaling.

**Both are ordered within a single client/subscription.** Neither is a queue — use Watermill with a real broker (NATS/Kafka) if you need competing consumers.

**Anti-pattern:** Routing ordered projections through the Watermill Router
(parallelism=1 still has per-message goroutine overhead). Consume the
`CatchUpSubscriber` output channel from a single goroutine instead. See
`example/taskmanager` for the correct pattern.

**Payload transforms (CBOR→JSON for browsers):** When events use CBOR encoding,
browsers cannot parse the raw bytes. Apply one payload transform on **every
delivery path** — live stream, journal replay, and reconnect backfill — using
the current `codec.TranscodeToJSON` primitive (recipes §2.15); the deleted
broker's `WithPayloadTransform`/`BackfillHandlerWithTransform` were wrappers
around that same contract. The transform receives the event/payload and returns
wire bytes; it must be read-only (no mutation).

### 6.16 Metaengine SSE Streaming & Cursor Pagination (metaengine)

The metaengine ships its own lightweight SSE streaming and pagination,
separate from a browser event-log endpoint. Use it when you want to
stream **projected values** (not raw events) directly from a `metaengine.Store`.

**SSE with Last-Event-ID reconnection:**

```go
watcher := metaengine.NewWatcher[TaskView](store, "tasks")
watcher.WithReplay(1000) // enable reconnection
defer watcher.Close()

http.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
    _ = metaengine.ServeSSE(w, r, watcher,
        metaengine.WithSSETimeout(30*time.Minute),
        metaengine.WithSSEReplayLimit(500),
    )
})
```

Key differences from a raw event-log endpoint (the deleted `transport/http.SSEBroker` shape):

| Aspect            | `metaengine.ServeSSE`                  | raw event-log endpoint (go-sse) |
| ----------------- | -------------------------------------- | ------------------------------- |
| **Source**        | Watcher (projected values)             | Event bus (raw events)          |
| **Replay**        | In-memory ring buffer (`SSEReplay[V]`) | Journal-backed (persistent)     |
| **Dedup**         | `dedup.Ring` (bounded)                 | `dedup.Ring` (bounded)          |
| **Cross-process** | No (in-process watcher)                | Yes (journal + bus)             |
| **Payload**       | Projected value (JSON)                 | Raw event payload               |

**Cursor pagination with prefetch cache:**

```go
reader := metaengine.NewReader[TaskView](store, "tasks").
    WithPrefetch(metaengine.NewPrefetchCache())

page1, cursor1, _ := reader.ScanPage(ctx,
    metaengine.WithSort("Title", false), metaengine.WithLimit(20))

// cursor1.Encode() → base64 string for HTTP ?cursor=...
page2, _, _ := reader.ScanPage(ctx,
    metaengine.WithSort("Title", false), metaengine.WithLimit(20),
    metaengine.WithCursorString(cursor1.Encode()))
```

The `PrefetchCache` is thread-safe and normalizes cache keys through
`Cursor.Encode()`, so `WithCursor(raw)` and `WithCursorString(encoded)`
hit the same cache entry.

A reader created per request opts in per call with the
`metaengine.WithPrefetch(cache)` scan option (metaengine v4.21.0+);
`WithPrefetch(nil)` turns caching off for a single call. Keys are
SHAPE-qualified (collection + filters + sort + cursor), so a page cached for one
filter/sort is never served to a different query shape, and `cache.Len()` shows
whether the cache is actually being used.

---

### 6.16b Failure Modes — read first

These are the failure modes we see most often. Read them before reaching for an advanced pattern.

- **Replaying the full journal on every restart.** If you use `bus.SubscribeAll` without a `CheckpointStore`, projections re-process the entire event history each boot. Pair it with a `SeekableJournal` + checkpoint so you resume from where you left off (see §6.9 Managed Projection Host).
- **Snapshot without schema evolution.** A snapshot serializes state at a point in time. If your event payload shape changes, loading an old snapshot + replaying post-snapshot events can double-apply a transform or miss fields. Always run an upcasting source transform (`event.DecorateStore(store, nil, schema.UpcastSourceTransform(...))`) **and** snapshot together — the upcaster runs on read, before the snapshot is applied.
- **Signing after encryption.** If you sign the ciphertext, you can only detect tampering of the encrypted blob, not the original event. The correct order: sign the **plaintext** event, then encrypt. On read: decrypt first, then verify the signature. (recipes §2.6 + §2.7 document this ordering.)
- **Using `deriver` for orchestration that needs compensation.** Derivers are deterministic event→command functions — great for fan-out (welcome email + CRM sync from `user.created`). They are NOT a replacement for a saga that must compensate on failure. If you need rollback semantics, model it as its own event-sourced stream.
- **Forgetting that `graph` projections don't tombstone-mark.** The `listing/` tombstone-aware status model (advanced §6.3) works on the relational/KV tier. Graph projections need their own deletion handling in the projection handler — a soft-deleted stream won't auto-prune its edges.
- **Treating `projectionhost` DeadLetterStore as permanent storage.** The in-memory DLQ is for crash-restart durability within a process. For multi-instance durability, back it with a SQL dead-letter store. Poison messages replay automatically on host restart unless explicitly acked.

### 6.17 Flight Recorder — Execution Trace Capture (flightrecorder)

Go 1.25's `runtime/trace.FlightRecorder` buffers the last few seconds of
execution trace in memory. When a problem is detected, snapshot the trace
window for offline analysis with `go tool trace`.

**Core module** (zero-dep, stdlib only):

```go
recorder, _ := flightrecorder.New(
    flightrecorder.WithMinAge(10*time.Second),
    flightrecorder.WithFile("crash.trace"),
)
recorder.Start()
defer recorder.Close()
```

**Integration points** — every CQRS layer has a flight recorder hook:

| Layer              | Option                              | Trigger fires on                 |
| ------------------ | ----------------------------------- | -------------------------------- |
| Command middleware | `middleware.CommandFlightRecorder`  | Per-dispatch latency/error       |
| Event middleware   | `middleware.EventFlightRecorder`    | Per-handler latency/error        |
| Query middleware   | `middleware.QueryFlightRecorder`    | Per-query latency/error          |
| Decider            | `decider.WithFlightRecorder[State]` | Execute latency/error            |
| Projection host    | `projectionhost.WithFlightRecorder` | Terminal worker failure          |
| Stack bundle       | `stack.WithFlightRecorder`          | Lifecycle management + discovery |

**Key constraints:**

- Only 1 active recorder per process (`ErrAlreadyEnabled` on double `Start()`)
- Once-semantics: first trigger captures, rest are no-ops (call `Reset()` for multiple)
- Snapshot context is checked pre-write (not during — `WriteTo` doesn't accept ctx)
- `Recorder` implements `io.Closer` — participates in `stack.Bundle.Close()` shutdown ordering

See [ADR-0089](../../../../docs/adr/0089-flight-recorder.md) for design rationale.

### 6.18 Command Lifecycle as Event Streams (commandlifecycle — ADR-0117)

Track the full lifecycle of every command as durable event streams. Instead of
ephemeral logs, commands emit lifecycle events (`received`, `rejected`, `failed`, `retried`,
`dead-lettered`, `completed`) that feed pre-built projections: dead-letter
queue, retry counts, failure log, rejection log, and processing-time metrics.

**Why event streams instead of a side table?** Lifecycle data lives in the same
EventStore as domain events — same durability, same replay semantics, same
projections. A dead-lettered command survives a crash; the DLQ projection is
rebuilt from the event log on restart.

**Two middleware layers** wrap the retry middleware:

```go
import "github.com/larsartmann/go-cqrs-lite/commandlifecycle/v4"
import "github.com/larsartmann/go-cqrs-lite/middleware/v4"

recorder := commandlifecycle.NewRecorder(eventStore)
outer, attempt := commandlifecycle.New(recorder)

dispatcher.Use(
    outer,                           // wraps everything: received, completed, dead-lettered, rejected
    middleware.CommandRetry(config), // retry logic in the middle
    attempt,                         // per-attempt: failed, rejected, retried
)
```

- **Outer middleware** fires `command.received` before dispatch and
  `command.completed` / `command.dead-lettered` / `command.rejected` after.
- **Attempt middleware** fires `command.failed` (or `command.rejected` for
  rejection-family errors — see below) and `command.retried` around
  each retry attempt.

**Rejections vs failures**: an error classified into a rejection family
(default: `errorfamily` Rejection and Conflict — "no state changed; caller
must act") emits `command.rejected` instead of `command.failed` and is NOT
dead-lettered: rejected commands never retry and never land in the DLQ. The
contract is overridable with `commandlifecycle.WithRejectionFamilies(...)`;
`RejectedPayload` stamps the family and error code for audit.

**Query the projections** (via metaengine — see §2.19 in recipes.md for the
full API):

```go
import "github.com/larsartmann/go-cqrs-lite/commandlifecycle/projections/v4"

// Dead-letter queue: which commands exhausted all retries?
result, _ := metaengine.ExecuteTyped[projections.DeadLetterQuery, projections.DeadLetterEntry](
    ctx, store, projections.DeadLetterQuery{CommandID: "01J..."},
)
```

| Lifecycle event         | Emitted when                                        | Projection     |
| ----------------------- | --------------------------------------------------- | -------------- |
| `command.received`      | Server accepts command                              | ProcessingTime |
| `command.rejected`      | Rejection-family error (never retried, never DLQed) | RejectionLog   |
| `command.failed`        | Single attempt fails (non-rejection)                | FailureLog     |
| `command.retried`       | Before each retry                                   | RetryCount     |
| `command.dead-lettered` | All retries exhausted (non-rejection)               | DLQ            |
| `command.completed`     | Command processed successfully                      | ProcessingTime |

Use `commandlifecycle.WithStrict()` when lifecycle tracking must not silently
fail (auditable systems). See [ADR-0117](../../../../docs/adr/0117-command-lifecycle-as-events.md).

### 6.19 Operator-Driven Layout Planning (metaengine — ADR-0124)

The developer declares Commands + Events + Queries; the **operator** chooses
how projections are physically stored at deployment time via four priority
levers. The planner scores Embed vs Normalize against the engine's cost profile
and picks the lowest weighted cost.

See [recipes.md](recipes.md) §2.21b "Operator-Driven Layout Planning" for
copy-paste code, the engine-type × priority decision matrix, and the audit-trail
API; §2.30 "Operator Priority Routing" for the per-deployment priority levers
and their YAML form. Design doc:
[`docs/planning/METAENGINE-LAYOUT-PLANNING-MODEL.md`](../../../../docs/planning/METAENGINE-LAYOUT-PLANNING-MODEL.md)
and [ADR-0124](../../../../docs/adr/0124-operator-driven-layout-planning.md).

### 6.20 Point-in-Time Reads: Versioned Cells & AsOf Routing (metaengine — ADR-0141)

"What was this value at time T?" — answered by the read model itself, without
replaying the event log. Versioned cells keep per-key history in the engine
(memory version chains, SQLite `meta_cell_versions`, BigTable native
timestamped cells); the temporal contract is uniform across engines:

- **as-of read** = the latest cell with `ts <= T`; zero-value `AsOf` = latest (a plain read)
- **delete** = a timestamped tombstone cell (as-of reads before the delete still see the value)
- **same-millisecond writes** collapse last-writer-wins; out-of-order arrival is legal
- **retention never prunes the newest version** — trimming history can never change the present

Declare temporal intent via the reserved `AsOf` input field on a query struct
(see [core.md](core.md) §3.10); the `temporal-asof` planner rule routes the
point lookup to the engine's temporal read and emits a WARN diagnostic at plan
time when the target engine does not version cells. Non-versioned engines fail
loudly on direct temporal reads (`VersionedStorage` / `CellHistoryReader`) —
never a silent wrong answer. Event folds stamp every write with
`metaengine.CellTimestamp` (Stored → Received → Created precedence), so
replayed projections keep their original temporal order.

Copy-paste wiring (per-engine versioning options, `MapGetAsOf`, `MapHistory`):
[recipes.md](recipes.md) §2.37. Engine capability matrix incl. BigTable's
GC-policy retention knob:
[`metaengine/bigtableengine/README.md`](../../../../metaengine/bigtableengine/v4/README.md).
Design: [ADR-0141](../../../../docs/adr/0141-native-temporal-versioned-cells.md).

### 6.21 Data Products: Ports, Replication, and Contract Evolution

The data-mesh view of a bounded context: a typed, owned dataset with
declared INPUT ports (how facts arrive), OUTPUT ports (how consumers read),
and CONTRACTS that version. The full conformance story lives in
[docs/architecture-understanding/2026-09-24_data-mesh-conformance-mapping.md](../../../../docs/architecture-understanding/2026-09-24_data-mesh-conformance-mapping.md);
the working example is `example/mesh-demo`.

**Input ports = journal-as-outbox replication (ADR-0146).** Cross-domain
data flows are NEVER federated queries — a domain that needs another
domain's facts subscribes to the producing journal. The event journal IS
the outbox ([ADR-0016](../../../../docs/adr/0016-outbox-pattern.md)):
the append-only log is the publication record, and
`watermill.CatchUpSubscriber` (§6.15) is the reference consumer — durable
checkpoint, crash-restart, broker-routable delivery. The consuming domain
folds replicated facts into its OWN projections, on engines its operator
picked; the dependency is declared as a coeffect + a `DataProduct.Inputs`
entry so governance sees it.

**Output ports = serving surfaces.** Two shapes: `metaengine.ServeSSE[V]`
pushes materialized query results to browsers (§6.16 — live-updating views
off a `Watcher`, recent-window replay, `Last-Event-ID` reconnect), and
query execution over planned tables/point-lookups serves request/response
consumers (§2.27/2.28 recipes). The `catalog.Query` declaration documents
the surface in the same catalog that renders the data product.

**Contract evolution = version bumps + upcasting.** A `DataContract` (typed
output on a `DataProduct`) versions with the event it serves: bump the
message `Version` when the payload SHAPE changes, add a `Changelog` entry
so the rendered history explains it, and keep old consumers whole with
`schema` upcasting (`UpcastSourceTransform` — register `v1 → v2` payload
rewriters so stored events decode into the current Go type; see
[schema module](../../../../schema/v4)). EventCatalog renders every version
side-by-side; consumers pin the version they actually handle
(`Ref{ID, Version}`). The golden rule: contracts only ever WIDEN within a
major version — additive fields, never renames; breaking changes are a new
version, not an edit.

## 7. Tooling Surface: doctor JSON + verification apps (v4.10.0 wave)

**cqrs-lint BuildFlow tool** (v4.11.0, 2026-09-17): `pkg/toolspec` registers
cqrs-lint into the go-finding toolsdk default registry on import — a BuildFlow
host adds one blank import and discovers Detect (206 rules, working dir from
`finding.WithWorkingDir`) + Repair (the `--fix` pipeline: safe structural
C-series rewrites; BuildFlow re-measures by re-detecting). Recipe:
cmd/cqrs-lint/README.md "BuildFlow Integration".

**cqrs-lint `--fix` outcome report + confidence semantics** (v4.11.0):

- `--fix` prints a stderr per-finding report (tally + sorted
  status/location/rule lines, provider errors verbatim). Stderr-only —
  JSON/SARIF stdout stays parseable. Outcomes dedupe to the first per
  finding ID (post-fix re-detection repeats are pre-fix-AST artifacts).
- `--min-confidence` accepts `none|low|medium|high|full` or a decimal
  (e.g. `0.6`); the comparison is inclusive `>=` and unrecognized input is
  a hard, actionable rejection (it used to silently act as `low`).
- C019 stamps `c019:<StateType>` GroupIDs; text/markdown gain a "Related
  findings" section when any finding is grouped.
- Deliberate non-features: no `--correlate` (go-finding's Correlate skips
  same-tool pairs — nothing to correlate in a single-tool linter) and no
  LSP server yet (conversion proven; transport awaiting demand).

**`cqrs-lint scorecard` is a modernization ratchet (2026-10-09)** — the grade
has teeth BY DESIGN (mission: drive consumers toward maximal, most-modern
usage); grade pain is fixed by honesty/auditability/aim, never by softening:

- **Composition credit** — persistence rows (`stack/sqlite`, `stack/memory`,
  `storage`, …) count as used when the backend is wired via a
  `metaengine/*engine` import, a raw driver import, or `system.New`
  (evidence string names the path). Kills false-MISSING rows for composed
  apps; direct imports always win.
- **Waivers** (`.cqrs-lint.json` `scorecard.waivers`: `key`/`reason`/
  `trigger`) — recorded refusals render in a WAIVED section, leave the
  coverage denominator, and error when waiving used/irrelevant modules.
  Reason mandatory; a trigger-less waiver renders a visible shame suffix.
  Waivers resolve from the SCORED project's config (cwd config fills only
  unrecorded keys); a detectable trigger arrival (server/async-bus/transport
  in the profile) flags the waiver `TRIGGER LIKELY FIRED` for re-litigation.
  `--scorecard-threshold` gates the waiver-adjusted coverage.
- **Modernity grade** (Legacy/Partial/Modern) — headlines beside breadth:
  Modern = v5-clean AND (`system.New` composition OR metaengine declarative
  pushdown). A low-breadth Modern app is a perfect consumer, not a deficient
  one. Legacy = any v5-removed surface: v5-removed APIs, deprecated
  transports, or stack-surface imports (engine presets + `stack.Bundle`,
  deleted per ADR-0123 — counted in the DEPRECATED SURFACES panel as
  `stack_preset_uses`). Emitted in text/markdown/JSON/SARIF
  (`modernityGrade`, `waivedCount`; SARIF also carries the panel counts
  `removedApiUses`/`deprecatedTransportUses`/`stackPresetUses`, all
  `omitempty` so clean runs stay byte-identical).
- **Multi-module projects are scored project-wide** (2026-10-09) — stack-
  surface counts, `system.New`/pushdown composition signals, and the
  Modernity inputs are the UNION across every per-`go.mod` profile, because
  the canonical wiring often lives in a dedicated submodule
  (`cqrs-htmx/systemadapter`, `go-appkit/cqrs`) while the primary module
  carries none of it. Store-kind resolution keeps its documented
  primary-wins semantics; only the composition/legacy signals union.
- **JSON output schema** (`--format json`; `omitempty` fields absent when
  zero):

| Field                           | Type     | Meaning                                                                         |
| ------------------------------- | -------- | ------------------------------------------------------------------------------- |
| `summary.used_count`            | int      | Rows with status `used` (incl. composition credit)                              |
| `summary.relevant_total`        | int      | Denominator: used + missing (waivers leave it)                                  |
| `summary.coverage_percent`      | int      | `used_count / relevant_total`                                                   |
| `summary.grade`                 | string   | Breadth grade (Minimal/Sparse/Fair/Good/Excellent)                              |
| `summary.modernity_grade`       | string   | Legacy/Partial/Modern (see above)                                               |
| `summary.waived_count`          | int      | Waived rows (present when > 0)                                                  |
| `used[]`/`missing[]`/`waived[]` | []object | `{key, display_name, category, status, evidence?, suggestion?}`                 |
| `metaengine`                    | object   | `{detected, engines?, pushdown_adopted, suggestion?}`                           |
| `deprecated`                    | object   | `{removed_api_uses, deprecated_transport_uses, stack_preset_uses, suggestion?}` |
| `recommendations[]`             | []string | Up to 3 coaching lines from the missing list                                    |

**`cqrs-lint doctor --format json`** emits a machine-readable report
(module-rule findings, engine coverage, severity overrides). Key order is
DETERMINISTIC since the 2026-09-08 wave (`encoding/json/v2` emits map
iteration order, unlike v1 which sorted — the severity-override map now
marshals with sorted keys), so consumer scripts can diff outputs byte-for-byte.

Schema (top level; `omitempty` fields absent unless noted):

| Field                | Type     | Meaning                                                                                                                                                                          |
| -------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `path`               | string   | Analyzed directory (absolute)                                                                                                                                                    |
| `configFile`         | string   | Resolved `.cqrs-lint.json` path (present when `configFound`)                                                                                                                     |
| `configFound`        | bool     | Config file existed                                                                                                                                                              |
| `parentConfigs`      | []string | Ancestor-dir configs merged for rule disables (monorepos)                                                                                                                        |
| `preset`             | string   | Active preset name                                                                                                                                                               |
| `severityFloor`      | string   | Effective min severity (preset floor applies)                                                                                                                                    |
| `minConfidence`      | string   | Effective min confidence                                                                                                                                                         |
| `rulesTotal`         | int      | Catalog size                                                                                                                                                                     |
| `rulesActive`        | int      | After preset/config disables                                                                                                                                                     |
| `rulesDisabled`      | int      | Total disabled                                                                                                                                                                   |
| `disabledFromPreset` | []string | Rule IDs the preset disabled                                                                                                                                                     |
| `disabledFromConfig` | []string | Rule IDs config disabled                                                                                                                                                         |
| `severityOverrides`  | map      | ruleID → severity (sorted keys)                                                                                                                                                  |
| `features`           | object   | Detected feature profile (config `features` shape PLUS detection-only fields: `stackPresets`, metaengine engines/pushdown)                                                       |
| `modules`            | []object | Per-`go.mod` profiles: `{module, profile}`                                                                                                                                       |
| `audit`              | object   | With `--audit-suppressions`/`--prune-suppressions`: `{total, active, stale, unknownRule, entries[], fix?}`; `fix` (prune mode) carries `{dryRun, removed[], skipped[], files[]}` |

**Repo verification apps** (contributors; run via `nix run .#<app>`):

- `#check-csp` — browser validation of the docserver CSP policy (nix chromium, no npm network).
- `#check-eventcatalog` — render-validation of the EventCatalog export.
- `CALIB_DUMP=1 go test ./metaengine/<engine> -run TestCalibrationConstantsDump` — prints the SHIPPED `Profile().ReadCosts` values live; `scripts/calibration-drift.sh` consumes them so the baseline doc can never drift from code.
