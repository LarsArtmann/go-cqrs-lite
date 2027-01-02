# metaengine/projectionadapter — Projection Bridge

[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4.svg)](https://pkg.go.dev/github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4)

Wraps a [`metaengine.Store`](README.md) as a [`projection.Projection`](../../../projection/v4/README.md),
so cost-planned stores can be registered with [`projectionhost.Host`](../../../projectionhost/v4/README.md)
and process events through the standard projection lifecycle (checkpoint, retry, DLQ).

```bash
go get github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4
```

## When to Use

You have a `metaengine.Store` (cost-based storage planner) and want to feed it
events from a `projectionhost.Host` — the managed projection runner with crash-restart,
checkpointing, and dead-letter queues.

Without this adapter, you would need to manually wire `Store.Apply` calls into
a projection handler. The adapter does this for you, handling payload decoding
and event-type routing.

## Quick Example

```go
import (
    "github.com/larsartmann/go-cqrs-lite/metaengine/v4"
    "github.com/larsartmann/go-cqrs-lite/metaengine/projectionadapter/v4"
    "github.com/larsartmann/go-cqrs-lite/projectionhost/v4"
)

// 1. Plan your store (see metaengine README for full example)
store, _ := metaengine.Plan(engines, query, folds...)

// 2. Wrap as a projection
proj := projectionadapter.New("tasks-projection", store, nil)
// nil decoder → the store decodes each payload itself: JSON or CBOR, per fold
// sample type (Store.ApplyEncodedRecord)

// 3. Register with projection host
host, _ := projectionhost.New(journal, checkpointStore)
_ = host.Register(proj)
go host.Start(ctx)
```

## Decoding: none by default, and that is fine

With no decoder configured the adapter hands the raw payload bytes to
`Store.ApplyEncodedRecord`. The store detects the codec (JSON or CBOR) and each
fold decodes the bytes into its own sample type, so `metaengine.OnRecordTyped`
folds work without any consumer decoder.

```go
// Zero-config: correct for typed folds, JSON and CBOR alike.
proj := projectionadapter.New("tasks", store, nil)
```

A consumer decoder is only needed when the fold types cannot be derived from
the sample (for example when the projection expects a shape the event payload
does not carry).

## Custom Payload Decoder

Provide a `PayloadDecoder` when you want to control the decode yourself:

```go
proj := projectionadapter.New("tasks", store, func(eventType string, payload []byte) (any, error) {
    switch eventType {
    case "task.created":
        var e TaskCreated
        err := json.Unmarshal(payload, &e)
        return e, err
    case "task.deleted":
        var e TaskDeleted
        err := json.Unmarshal(payload, &e)
        return e, err
    default:
        return nil, fmt.Errorf("unknown event type: %s", eventType)
    }
})
```

The decoded value is passed to `Store.Apply`, which routes it to all registered
queries that listen for that event type.

## Typed Decoder (recommended)

For typed folds (`metaengine.OnRecordTyped`), build a `*TypeDecoder` from
per-event-type registrations. `Register` wraps the decoded payload in
`EventWithID[E]`, so folds also see the stream ID:

```go
decoder := projectionadapter.NewTypeDecoder(
    projectionadapter.Register(event.Type("task.created"), TaskCreated{}),
    projectionadapter.Register(event.Type("task.deleted"), TaskDeleted{}),
)

// fold sample type is then EventWithID[TaskCreated]:
//   func(_ record.Record, evt projectionadapter.EventWithID[TaskCreated]) metaengine.Record
```

`RegisterString("task.created", TaskCreated{})` accepts plain strings.
Use `RegisterPlain(event.Type("task.created"), TaskCreated{})` instead when
that fold accepts the payload directly; wrapped and plain registrations can
coexist in one decoder. Empty payloads produce the payload type's zero value.
Wire the decoder through `system.DomainConfig.ProjectionTypeDecoder` (see the
skill's `references/recipes.md` §2.44 for the end-to-end path).

## Design Notes

- **Separate package**: This adapter lives in its own module to keep the core
  `metaengine` package free of `event/` and `projection/` imports. The codec
  vocabulary itself is shared (both depend on go-codec), so a payload is
  decoded with the same codec that produced it.
- **Event types auto-derived**: `New()` calls `store.EventTypes()` to discover
  which event types the planned queries listen to. No manual registration needed.
- **ADR-0062**: See [`docs/adr/0062-metaengine-dependency-boundary.md`](../../../docs/adr/0062-metaengine-dependency-boundary.md)
  for the module-boundary rationale, and [ADR-0161](../../../docs/adr/0161-encoded-ingress-producer-codec.md)
  for the decoding contract (why the producer's codec wins over a JSON
  normalization).

## Related Modules

- [**metaengine**](README.md) — The Store being wrapped
- [**projection**](../../../projection/v4/README.md) — The `Projection` interface implemented
- [**projectionhost**](../../../projectionhost/v4/README.md) — The managed host that runs projections
- [**event**](../../../event/v4/README.md) — Event types consumed by the decoder
