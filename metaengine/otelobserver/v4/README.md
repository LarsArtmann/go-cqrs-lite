# metaengine/otelobserver

OpenTelemetry instruments for [metaengine](.) — health-transition counters
(ADR-0137: engine quarantine, reactivation, health probes, catch-up rebuilds)
plus fold and execute latency histograms. Dashboard metrics instead of log
lines you grep after the incident.

```go
import (
    "github.com/larsartmann/go-cqrs-lite/metaengine/otelobserver/v4"
    cqrsotel "github.com/larsartmann/go-cqrs-lite/otel/v4"
)

store, _ := metaengine.Plan(engines, queries...)
obs, err := otelobserver.Attach(store, cqrsotel.NewMeter("cqrs"))
```

## Instruments

| Instrument                         | Attributes                                    | Meaning                                                    |
| ---------------------------------- | --------------------------------------------- | ---------------------------------------------------------- |
| `cqrs.metaengine.quarantine.total` | `engine`                                      | Engine quarantined after N classified failures             |
| `cqrs.metaengine.reactivate.total` | `engine`, `reason`                            | Quarantine lifted: `manual` / `catchup` / `probe-fallback` |
| `cqrs.metaengine.probe.total`      | `engine`, `outcome`                           | Health probe result: `ok` / `fail`                         |
| `cqrs.metaengine.catchup.total`    | `engine`, `outcome`                           | Catch-up rebuild attempt: `ok` / `fail`                    |
| `cqrs.metaengine.catchup.replayed` | `engine`                                      | Events replayed into a rebuilding engine                   |
| `cqrs.metaengine.fold`             | `collection`, `event_type`, `kind`, `outcome` | Fold latency in ms; `outcome` is `ok` / `fail`             |
| `cqrs.metaengine.execute`          | `collection`, `pattern`, `outcome`            | Execute latency in ms; `outcome` is `ok` / `fail`          |

All instruments are prefixed `cqrs.` so `cqrsotel.NewCQRSViews()` applies
where relevant. The histograms use unit `ms`, matching the bus tier's
`cqrs.operation.duration`. The Prometheus exporter appends the unit to the
series name, so they scrape as `cqrs_metaengine_fold_milliseconds_bucket` /
`cqrs_metaengine_execute_milliseconds_bucket`.

## Wiring

- `Attach(store, meter)` — one call; merges with any hooks the store already
  has (fold/execute metrics keep working) via `metaengine.Hooks.Merge`.
- `New(meter)` + `metaengine.WithHooks(store, obs.Hooks())` — manual wiring
  when you compose hook sets yourself.

Hooks fire after the health mutex is released; observers must not call back
into the Store (meters and loggers are always safe).
