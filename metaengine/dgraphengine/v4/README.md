# metaengine/dgraphengine — Dgraph-Backed Engine

[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/go-cqrs-lite/metaengine/dgraphengine/v4.svg)](https://pkg.go.dev/github.com/larsartmann/go-cqrs-lite/metaengine/dgraphengine/v4)

Dgraph-backed [metaengine](README.md) Engine. Native graph traversal and
full-text search: **GraphBackend** and **SearchBackend** are first-class
citizens — no degradation, no emulation. Pure Go (dgo gRPC client, no CGo).

```bash
go get github.com/larsartmann/go-cqrs-lite/metaengine/dgraphengine/v4
```

## Why Dgraph?

| ADT       | Complexity      | Degraded? | Notes                        |
| --------- | --------------- | --------- | ---------------------------- |
| Map       | O(logN)         | No        | @index(exact) point lookup   |
| Counter   | O(1)            | No        | Atomic read-modify-write     |
| Graph     | O(degree^depth) | **No**    | **Dgraph's native strength** |
| Set       | O(logN)         | No        | @index(exact) membership     |
| SortedMap | O(N)            | Yes       | Scan + Go-side sort          |
| Search    | O(logN)         | **No**    | **@index(term) full-text**   |

## Implemented Backends

- `MapBackend` — key-value storage via Dgraph nodes with @index(exact)
- `CounterBackend` — atomic counters via transactional read-modify-write
- `ScanBackend` — filtered/sorted scans (Go-side filter/sort)
- `GraphBackend` — **native graph edges with @reverse, O(degree^depth) traversal**
- `SetBackend` — set membership via @index(exact)
- `SearchBackend` — **full-text search via @index(term) + anyofterms()**

## Graph operations

An edge is stored in ONE direction: `GraphAddEdge` writes `Edge.From -> Edge.To`
as a single quad, and `GraphNeighbors` follows that stored direction, the same
answer every other engine gives. `GraphNeighborsUndirected` follows edges both
ways. It walks the edge predicate's `@reverse` index level by level, with one
round trip per hop level and at most 256 frontier nodes per query.

Databases written before this contract (issue #184) hold both directions of
every edge in the forward predicate. On those edges `GraphNeighbors` keeps
answering both ways until the collection is rebuilt (reset and replayed, or
re-created). `GraphRemoveEdge` deletes one quad, so on such a collection the
mirror quad of an edge stays until the rebuild.

## Usage

```go
import dgraphengine "github.com/larsartmann/go-cqrs-lite/metaengine/dgraphengine/v4"

// Connect to a Dgraph Alpha server
eng, err := dgraphengine.New("localhost:9080")
if err != nil {
    log.Fatal(err)
}
defer eng.Close()

// Use with the metaengine planner
store, err := metaengine.Plan([]metaengine.Engine{eng},
    metaengine.Query[Input, Output]("my_query",
        metaengine.On(MyEvent{}, func(e MyEvent) (string, Output) {
            return e.ID, Output{...}
        }),
    ),
)
```

## Profile

- **Persistence**: Persistent (survives restarts)
- **Replication**: Single-leader (RAFT consensus per group)
- **NsPerOp**: 10,000 ns (gRPC + WAL fsync)
- **NsPerRead**: 8,000 ns (gRPC + index lookup)

Pure Go (no CGo): uses the [dgo v240](https://github.com/dgraph-io/dgo)
gRPC client.

## Version compatibility

- **Engine + all non-vector ADTs**: Dgraph v21+ (Map/Set/Counter/Graph/Log/
  StreamLog/Search predicates are plain typed predicates).
- **Vector ADT (VectorBackend)**: **Dgraph v24+** — `cqrs.vector_values` is a
  `float32vector` predicate, a type older servers reject. The vector schema
  is applied LAZILY on first vector use, so a pre-v24 server still boots the
  engine and serves every other ADT; the first vector operation fails with
  an actionable `vector predicates require Dgraph v24+` error instead.
  Native ANN (`similar_to` + hnsw index) is a tracked ROADMAP item and will
  carry the same v24+ floor.

## Concurrency & contention

Every SetJson mutation writes Dgraph's `dgraph.type` predicate, so ALL
parallel writers against one Alpha are conflict partners — concurrent
committers abort each other's transactions, and a schema Alter is rejected
with "Pending transactions found" while transactions are in flight. The
engine absorbs this class instead of leaking it:

- **Standalone ops** retry via `retryOnContention` (6 attempts, exponential
  backoff 15ms→240ms plus jitter). Retriable errors are transaction aborts
  and pending-transaction Alter rejections; anything else surfaces
  immediately. Construction-time schema applies (`New`, `ensureEdgeSchema`)
  retry the same way — they are idempotent.
- **`RunInTx`** serializes transactions (one active transaction per engine,
  nesting rejected). Ops inside a transaction are NOT retried in place: an
  abort surfaces to the caller, who re-runs the whole transaction — partial
  side effects are discarded atomically.

The matcher and retry schedule are pinned by `transaction_retry_test.go`
(`TestIsContentionError`, `TestRetryOnContention_*`).

### Observing contention retries

Retries are silent by default (correct for tests, invisible in production).
Wire any counter — OTel included — from the outside; the engine deliberately
carries no metrics dependency (production-dep budget: 3, enforced by
`check-arch`):

```go
eng, err := dgraphengine.New(addr,
    dgraphengine.WithContentionObserver(func(attempt int) {
        contentionRetries.Add(ctx, 1) // e.g. cqrs.dgraph.contention_retry
    }))
```

The observer fires once per retry with the 1-based attempt number;
non-contention failures never fire it.

## Reset (ADR-0136)

The engine implements `metaengine.EngineResetter`: `ResetEngine` deletes
every engine-owned node (all nodes carrying an engine `dgraph.type`) and
drops every dynamically-created `cqrs.edge.*` predicate, returning to the
empty post-construction state for a full journal replay. Foreign data in a
shared cluster is never touched. Journal sequences are UnixNano timestamps,
so post-replay entries always sort after pre-reset ones — pre-reset
resumption tokens stay valid.

## Temporal reads (versioned cells)

Not supported: this engine does not implement `metaengine.VersionedStorage`,
so as-of reads (`MapGetAsOf` and friends) are unavailable — temporal requests
fail loudly rather than silently returning current-state data, and the planner's
`temporal-asof` rule WARNs on as-of usage here. See
[ADR-0141](../../../docs/adr/0141-native-temporal-versioned-cells.md) for the
versioned-cells design and the engines that implement it (memory, sqlite,
bigtable).

## Testing

Tests require a running Dgraph instance. Set `DGRAPH_ADDR` (default:
`localhost:9080`). Tests skip gracefully when Dgraph is unavailable.

```bash
# Start Dgraph (e.g., via Docker)
docker run -d -p 9080:9080 dgraph/dgraph:latest dgraph alpha

# Run tests
DGRAPH_ADDR=localhost:9080 go test ./...
```

Cross-engine parity is verified via `adttest.RunMatrix` against the
memory engine.

## ADR-0142 capability refusal: DueClaim / Dedup

This engine deliberately does NOT serve `ADTDueClaim` or `ADTDedup`, and its
`Profile()` records both in `RefusedADTs` with reasons (never silence). DQL
upserts cannot atomically fence concurrent claimers — there is no `SKIP
LOCKED` equivalent and no CAS-with-expiry, so a due-claim race between two
workers can double-fire; a dedup check-and-set needs exactly that atomicity.
Route timers/queues/dedup to a claimkit-backed engine (sqlite, postgres,
mysql, duckdb, turso) or a Map-runtime engine (memory, pebble, bbolt,
badger) — `metaengine` planning never schedules claim/dedup work here, and
the `capability_audit` test pins the refusal so the omission cannot drift.
