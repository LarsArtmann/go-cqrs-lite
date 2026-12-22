# getting-started — go-cqrs-lite in a Single File

The simplest useful example: a complete event-sourced counter with a
metaengine-backed read model.

## What It Demonstrates

The full CQRS pipeline:

```
Command → Decider → Event Store → Projection Host → metaengine → Read Model
```

### Key Insight: Separation of Deployer and Consumer

- **Deployer** picks infrastructure in ONE place: `DeploymentConfig` engines
  and roles (in-memory here).
- **Consumer** defines the domain: events, state, decide function, and folds.
- Swap `memory` to `sqlite`, `postgres`, or `pebble` by changing one
  `EngineConfig` line. The domain code doesn't change.

## Run It

```bash
cd example/getting-started
GOWORK=off go run main.go
```

Output:

```
Counter <ulid>: value=10 (expected 10)
```

## How It Works

1. **Deployer declares engines**: `DeploymentConfig` maps a `primary` engine
   (memory here) and binds it to the `source-of-truth` and `projections`
   roles. `buildSystem(dsn)` is the only function an operator changes.
2. **Consumer registers the decider + command**: `system.RegisterDecider`
   wires the fold; `system.RegisterCommand` maps `IncrementCmd` to a
   `system.Execute` Op. The dispatcher routes by command type.
3. **Consumer declares the read model as a fold**: `metaengine.Query` with
   ONE absolute row per event, keyed by the event's ID (`counter_increments`),
   registered via `system.DomainConfig.Projections`.
4. **Projection host applies events**: started explicitly, it replays the
   journal and then follows live events into the metaengine store.
5. **Query the total**: `TypedReader.GroupedSum(ctx, "value", "counter")`
   sums the rows per counter (the total is derived, never stored), so the
   example reads its counter's entry once the projection converges.

> **The counter test is the at-least-once canary.** Event delivery to
> projections is at-least-once BY DESIGN (the journal replay and the live
> subscription overlap; a crash can reprocess the last checkpoint window).
> That is why the read model keeps one absolute row per event instead of a
> running total: a re-delivered event rewrites the same row and cannot add
> up. `TestGettingStarted_CounterValue` pins the outcome: `value > 10` means
> the read model holds more rows than events (rows keyed by anything but the
> event's ID), `value < 10` means events were lost between journal and
> projection (pin drift / replay gap). Neither is flakiness; the failure
> message names the seam. `TestGettingStarted_CounterSurvivesReplay` replays
> the same events twice on top of the live read model and pins that the
> total stays 10 with still one row per event.

## Swap to Persistent Storage

```go
// buildSystem(ctx, dsn) — change ONE EngineConfig line:
engine := system.EngineConfig{Driver: "memory"}
// To:
engine := system.EngineConfig{Driver: "sqlite", DSN: "counter.db"}
// Backends self-register via init(); each backend the deployment might use
// needs one blank import (see the sqliteengine import in main.go).
```

## Related

- [**readme-quickstart**](../readme-quickstart/) — Even simpler: just a command handler and decider, no projections
- [**metaengine-quickstart**](../metaengine-quickstart/) — Map, graph, and vector projections over the metaengine pipeline
- [**taskmanager**](../taskmanager/) — Flagship example: full HTTP service with all modules wired
