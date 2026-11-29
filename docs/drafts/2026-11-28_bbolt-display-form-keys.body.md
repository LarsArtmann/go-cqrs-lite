> [!NOTE]
> This filing was drafted by GLM (glm-5.3-flash) via Crush from an AI-run investigation, not at my request.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[2026-11-28T16:05+01:00]`

## Problem

id/v4.7.1 added a brand name to the stream marker:

```go
// id/v4/stream_id.go (v4.7.1+)
func (StreamMarker) Name() string { return "StreamMarker" }
```

That flips `StreamID.String()` to the prefixed display form `StreamMarker:<value>`, and storage/bbolt builds journal keys by formatting `%s` on `ref.ID`:

```go
// storage/bbolt/v4/store.go (eventKey / streamPrefix)
return fmt.Appendf(nil, "%s:%s:%010d", ref.Type, ref.ID, version.Int())
return fmt.Appendf(nil, "%s:%s:", ref.Type, ref.ID)
```

`StreamRef.StreamKey()`'s own doc says the bare form is the storage form on purpose — "keys are storage-facing, and the branded display form in `String()` must never reach a database" (`id/v4/stream_type.go`). The low-level EventStore contradicts that since id v4.7.1: journals written before the change (keys `View:proj:page--theme--viewport:0000000001`) stop loading, silently. `Load` seeks the prefix `View:StreamMarker:proj:…`, finds nothing, returns `(nil, nil)` — so `Repository.LoadRef` hands back the INITIAL state and a consumer fold quietly loses its whole history. New appends then land under display-form keys and fork the stream.

## Repro (verified 2026-11-28, storage/bbolt v4.2.3 + id v4.7.4, Go 1.27.3)

bbolt journal written by id v4.6.2, read with id v4.7.4:

| step                          | result                                                              |
| ----------------------------- | ------------------------------------------------------------------- |
| raw `cqrs_events` bucket      | 7 rows keyed `View:discordsync:Settings--dark--desktop:0000000001`… |
| `EventStore().Load(ctx, ref)` | 0 events, nil error (display-form prefix misses every row)          |
| `Repository.LoadRef`          | initial state, version 0 — silent history loss                      |

`ParseStreamID` strips the `StreamMarker:` prefix on input, so the display-string round-trip holds — but storage keys never pass through a parse, so nothing repairs them. Same failure shape at storage/bbolt v4.2.2 and at upstream HEAD (`eventKey` still formats `%s` on `ref.ID`), so it is NOT a regression in one consumer pin.

## Fix / Proposal

1. `eventKey` / `streamPrefix` / `streamUpperBound` format `ref.ID.Get()` (or `ref.StreamKey()`) instead of `%s` on the branded ID.
2. A sticky legacy fallback in `Load`/`LoadFromVersion` — seek the bare prefix, then the display prefix — would keep pre-v4.7.1 journals readable; the system adapters already do this ("sticky legacy-key fallback"), the low-level store does not.
3. A conformance test pinning the on-disk key shape `{type}:{bareID}:{version}` would have caught this at the module boundary; the consumer-side golden fixture is what caught it here.

Consumer impact: vision-review-agent pinned the whole family back to id v4.6.2 + storage/bbolt v4.2.2 and deferred catalog/v4 (cqrs-lint F032) until this lands, since every importable catalog/v4 release requires id ≥ v4.7.4.

---

💘 Generated with Crush

Assisted-by: Crush:glm-5.3-flash
