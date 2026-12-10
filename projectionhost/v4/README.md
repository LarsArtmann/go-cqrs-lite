# projectionhost — Managed Projection Host

[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/go-cqrs-lite/projectionhost/v4.svg)](https://pkg.go.dev/badge/github.com/larsartmann/go-cqrs-lite/projectionhost/v4)

Managed lifecycle for projection workers — the "last loop every consumer rewrites."

```bash
go get github.com/larsartmann/go-cqrs-lite/projectionhost/v4
```

## What It Does

Wraps journal reads, projection handlers, checkpoint tracking, and failure
handling into a single embeddable component:

- **Per-projection goroutines** — each projection runs independently
- **Crash auto-restart** with exponential backoff
- **Checkpoint persistence** — survives restarts, no event loss
- **Dead-letter queue** — non-retryable poison captured, checkpoint advances;
  retryable failures restart and fail loudly when the restart budget is spent
- **Health/liveness** — `Status()` reports per-worker state with lag
- **Per-projection lag** — `LagPerProjection()` for dashboards
- **Graceful drain** — `Stop()` waits for in-flight events

## Quick Start

```go
host, _ := projectionhost.New(journal, checkpointStore,
    projectionhost.WithBatchSize(100),
    projectionhost.WithDeadLetterStore(dlqStore, 3),
)
host.Register(&UserProjection{})
host.Register(&OrderProjection{})

go host.Start(ctx)
// ... run your application ...
host.Stop() // graceful drain
```

## Key Types

| Type                    | Purpose                                           |
| ----------------------- | ------------------------------------------------- |
| `Host`                  | Manages projection workers, lifecycle, and health |
| `WorkerState`           | Point-in-time snapshot of a worker's state        |
| `DeadLetterStore`       | Interface for poison-message capture              |
| `MemoryDeadLetterStore` | In-memory DLQ for dev/test                        |

## Configuration Options

| Option                              | Default  | Description                                                                              |
| ----------------------------------- | -------- | ---------------------------------------------------------------------------------------- |
| `WithMaxRestarts(n)`                | 5        | Max restarts per worker (-1 = unlimited)                                                 |
| `WithBackoff(initial, max)`         | 1s, 30s  | Exponential backoff between restarts                                                     |
| `WithBatchSize(n)`                  | 100      | Events read per journal batch                                                            |
| `WithDeadLetterStore(s, threshold)` | disabled | Poison-message capture after N retries                                                   |
| `WithSubscriber(bus)`               | disabled | Live event processing after the journal drain                                            |
| `WithLiveDeliveryAfterCatchUp()`    | off      | Order live delivery behind the catch-up drain; non-blocking subscribers only             |

## Status & Lag

```go
for _, s := range host.Status() {
    fmt.Printf("%s: %s (processed=%d, errors=%d, lag=%s)\n",
        s.Name, s.Status, s.Processed, s.Errors, s.Lag)
}

// Per-projection lag for dashboards:
for name, lag := range host.LagPerProjection() {
    gauge.WithLabelValues(name).Set(float64(lag.Milliseconds()))
}

// Aggregate lag (max across all workers):
gauge.Set(float64(host.LagDuration().Milliseconds()))
```

Worker states: `idle`, `running`, `live`, `backoff`, `draining`, `stopped`, `failed`.

## Reset

Rebuild a projection from scratch after fixing a handler bug:

```go
host.Stop()
// Drop checkpoint + call Resettable.Reset + optionally purge DLQ:
host.Reset(ctx, "users", projectionhost.WithPurgeDeadLetters())
host.Start(ctx) // replays from zero — same host, fresh workers
```

Reset clears the checkpoint BEFORE the projection resets, so a crash
mid-reset can only cause idempotent re-projection, never skipped events.
Stop→Start on the same host rebuilds the workers (their `Status()` counters
reset); `ForceStop(ctx)` bypasses the graceful drain when a handler hangs.
`CheckStaleness(d)` returns a Transient error when lag exceeds `d` or a
worker has failed — use it as a read-time freshness guard.

## Design

The Host reads directly from `event.SeekableJournal` — it does NOT depend on
Watermill or any message bus. This keeps it a pure library component. For live
streaming (push-based event delivery), use the `watermill/CatchUpSubscriber`
alongside the Host.

### Live delivery order

Without `WithLiveDeliveryAfterCatchUp()`, a worker's live bus handler and its
post-subscription catch-up drain share one mutex that only serializes them: a
newer live event can be applied before an older journaled one that the drain
is still reading, and an overwrite-style fold (an unconditional insert, for
example) then loses the newer state.

With the option, a live event that reaches the handler while the catch-up
drain of that phase is still running waits until the drain completed; an
event the drain already applied is not applied again, however long the
drain is (it does not depend on the 1024-entry seen ring); and if the
worker context is cancelled or the worker is stopped while an event
waits, the event is not applied (the journal keeps it for the next
catch-up). Only NON-BLOCKING subscribers qualify: their `SubscribeAll`
registers the handler and returns (in-process buses, including
`github.com/larsartmann/go-cqrs-lite/watermill/v4` `EventBus`). With a
blocking `SubscribeAll` (NATS, Postgres LISTEN/NOTIFY, a raw Watermill
subscription) the call never returns, the catch-up drain never runs and
every live event would wait forever. Two live events published
concurrently (two publishers at the same time) are not ordered against
each other; per-stream order is the publisher's job. `system.New` sets the
option itself whenever it built the bus, so `system/v4` consumers get the
ordering by default; a hand-built host opts in explicitly:

```go
host, err := projectionhost.New(journal, cpStore,
    projectionhost.WithSubscriber(bus),               // bus.SubscribeAll registers and returns
    projectionhost.WithLiveDeliveryAfterCatchUp(),    // live delivery waits for the catch-up drain
)
```

## Related Modules

- [**event**](../../event/v4/README.md) — `SeekableJournal` that the Host reads from
- [**projection**](../../projection/v4/README.md) — `Projection` interface that workers run
- [**watermill**](../../watermill/v4/README.md) — `CatchUpSubscriber` for live push delivery alongside the Host
- [**dedup**](../../dedup/v4/README.md) — Ring buffer for replay-to-live dedup in the Host
- [**kv**](../../kv/v4/README.md) — Typical read-model backend for materialized projections
- [**stack**](../../stack/v4/README.md) — `Materialize[V,K]` projection builder used with the Host
