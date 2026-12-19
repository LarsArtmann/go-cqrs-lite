# benchkit — Factory-Driven Benchmarking Suite

[![Go Reference](https://pkg.go.dev/badge/github.com/larsartmann/go-cqrs-lite/benchkit/v4.svg)](https://pkg.go.dev/github.com/larsartmann/go-cqrs-lite/benchkit/v4)

Factory-driven benchmarking suite for go-cqrs-lite — the performance
equivalent of `stack/contracttest`.

A deployer provides ONE of two factories, and benchkit runs realistic write,
read, read-model, and projection workloads while collecting latency
percentiles, throughput, memory deltas, and storage footprint:

- **`FactoryFromSystem`** — adapt a `*system.System` deployment (the
  ADR-0123 composition root). Phases the system does not own (kv-backed
  read models) are SKIPPED with recorded warnings, never fabricated.
- **`Factory`** — a function returning a fresh `*stack.Bundle` from a
  `stack/*` preset (the deprecated v1 composition root, removed in v5).

```bash
go get github.com/larsartmann/go-cqrs-lite/benchkit/v4
```

## Quick start (system.New — the ADR-0123 default)

```go
import (
    "github.com/larsartmann/go-cqrs-lite/benchkit/v4"
    "github.com/larsartmann/go-cqrs-lite/system/v4"
)

// SystemFactory mirrors your production system.New call — benchmarks run
// against the SAME engines the binary uses.
deploy := func(ctx context.Context) (*system.System, error) {
    return system.New(ctx, domainConfig(), deploymentConfig())
}

result, err := benchkit.Run(ctx, benchkit.Config{
    Profile:     benchkit.ProfileDev,
    PayloadSize: 256,
}, benchkit.FactoryFromSystem(deploy))
if err != nil { ... }

benchkit.PrintReport(os.Stdout, result)
```

`FactoryFromSystem` works with `benchkit.Compare` the same way — map engine
names to system factories for a side-by-side of real deployments.

## Quick start (stack presets — legacy v1, removed in v5)

```go
import (
    "github.com/larsartmann/go-cqrs-lite/benchkit/v4"
    "github.com/larsartmann/go-cqrs-lite/stack/memory/v4"
    "github.com/larsartmann/go-cqrs-lite/stack/pebble/v4"
    "github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"
)

result, err := benchkit.Run(ctx, benchkit.Config{
    Profile:     benchkit.ProfileDev,
    PayloadSize: 256,
}, func() (*stack.Bundle, error) {
    return sqlite.New(filepath.Join(dir, "bench.db"))
})
if err != nil { ... }

benchkit.PrintReport(os.Stdout, result)
```

## Cross-backend comparison

```go
import (
    "github.com/larsartmann/go-cqrs-lite/benchkit/v4"
    "github.com/larsartmann/go-cqrs-lite/stack/memory/v4"
    "github.com/larsartmann/go-cqrs-lite/stack/pebble/v4"
    "github.com/larsartmann/go-cqrs-lite/stack/sqlite/v4"
)

results, err := benchkit.Compare(ctx, config, map[string]benchkit.Factory{
    "memory": func() (*stack.Bundle, error) { return memory.New() },
    "sqlite": func() (*stack.Bundle, error) { return sqlite.New(":memory:") },
    "pebble": func() (*stack.Bundle, error) { return pebble.New(t.TempDir()) },
})

benchkit.PrintComparison(os.Stdout, results)
```

Output:

```
Backend Comparison
=============================================================================================================================================================================
Backend      WriteP50   WriteP99    LoadP50    LoadP99    ColdP50   GCMaxPau  TailR     A/op   WrtAmp     CoV%  Noisy        RAM       Heap       Disk  OnCPU           Bound
-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------
memory          160ns      3.1µs      1.1µs      3.6µs      1.2µs      175µs   3.3x       12        -        -      -    1.2 MiB    5.4 MiB        0 B   100%             cpu
sqlite         42.8µs    143.3µs     32.6µs    260.8µs     32.6µs      210µs   8.0x       58        -        -      -    2.5 MiB    7.2 MiB        0 B    52%          offCpu
pebble         10.9µs      110µs     59.8µs       80µs     72.4µs     1.17ms   1.3x      214    10.2x        -      -    3.8 MiB     12 MiB    1.2 MiB    34%              io
```

## CLI

```bash
# Run a single backend
cqrs-bench run --backend sqlite --dsn ":memory:" --profile dev

# Compare all local backends
cqrs-bench compare --profile small --format markdown

# JSON output for CI/trend tracking
cqrs-bench run --backend pebble --dir /tmp/bench --profile small --format json

# CBOR codec
cqrs-bench run --backend pebble --dir /tmp/bench --profile small --codec cbor

# Mixed payload sizes (models real event-size distributions)
cqrs-bench run --backend pebble --profile small --payload-sizes 64,256,1024,4096

# Multi-sample averaging (median of N runs, reduces 20% variance)
cqrs-bench run --backend memory --profile small --repeat 5

# Crash-recovery benchmark (close, reopen, reload all streams)
cqrs-bench run --backend sqlite --dsn /tmp/bench.db --profile small --recovery

# Production replay (benchmark reads + projections on existing data)
cqrs-bench run --backend sqlite --dsn /tmp/existing.db --profile dev --replay

# Soak test (sustained run for leak/degradation detection)
cqrs-bench run --backend memory --profile dev --soak 5m

# Isolate phases (skip snapshot/cache or the e2e journey)
cqrs-bench run --backend sqlite --dsn ":memory:" --profile dev --skip-snapshot
cqrs-bench run --backend sqlite --dsn ":memory:" --profile dev --skip-journey --skip-query

# Postgres backend (requires --dsn)
cqrs-bench run --backend postgres --dsn "postgres://user:pass@localhost:5432/bench?sslmode=disable" --profile dev

# Version
cqrs-bench --version
```

Build: `go build ./cmd/cqrs-bench/...`

See [ADR-0060](../../docs/adr/0060-benchkit-design-decisions.md) for design rationale.

## Named profiles

| Profile      | Streams | Events/Stream | Total | Concurrent |
| ------------ | ------: | ------------: | ----: | ---------: |
| `Dev`        |     100 |             5 |   500 |          1 |
| `Small`      |   1,000 |            10 |   10K |          4 |
| `Medium`     |  10,000 |            50 |  500K |         16 |
| `Large`      | 100,000 |           100 |   10M |         32 |
| `Stress`     |  10,000 |           500 |    5M |         64 |
| `WriteHeavy` |  10,000 |           100 |    1M |         32 |
| `ReadHeavy`  |  10,000 |           100 |    1M |         32 |
| `Analytical` |  10,000 |            10 |  100K |         16 |

`Analytical` uses `ReadRatio=0.9` (9 read passes) and `JournalScans=5`
(repeated full-journal scans) to model OLAP-style dashboard/aggregation workloads.

## Metrics collected

- **Write latency**: P50/P75/P90/P95/P99/P100/Mean around `EventSink.Save()`
- **Read latency**: P50-P100 around `EventSource.Load()`
- **Cold-read latency**: first read pass isolated (OS page cache miss → disk I/O)
- **Journal scans**: `ReadAll()` and `ReadFrom()` wall time (multi-pass when `Profile.JournalScans > 1`)
- **Read model**: kv.Store `Set()` and `Get()` latency percentiles
- **Projection**: lag, events processed — uses a real kv.Store-backed counting projection (Get+Set per event)
- **Journey** (`JourneyLatency`): end-to-end publish→projection→query round trip (one event to a fresh stream + synchronous projection + typed query dispatch). Reports projection and query legs separately.
- **Query dispatch**: `query.Dispatcher` overhead for hit (registered handler), miss (unregistered type), and paginated result paths
- **Snapshot/cache**: decider Load under cold replay (full fold), snapshot load (`EveryNEvents`), and state-cache hit/miss — with correctness assertions across strategies
- **Metaengine** (M17): Counter ADT Apply+ExecuteTyped + Map ADT Apply+Scan+PointRead+ConcurrentApply — measures planner overhead, collection scan cost, and write contention
- **Recovery**: close+reopen+reload time and recovered events (when `Config.Recovery` is set)
- **Throughput**: events/sec sustained during write phase
- **Statistical reliability**: coefficient of variation (CoV), standard deviation, `RepeatIsReliable` flag (CoV < 10% = trustworthy). Use `Repeat > 1` to enable. `Result.MetricVariation` extends this to EVERY measured metric, not just throughput (see [Repeats and statistical rigor](#repeats-and-statistical-rigor)).
- **GC pauses**: cycle count, max/mean/total pause duration — reveals whether tail latency is caused by the backend or by Go's GC
- **Allocations**: total alloc count + bytes — correlates with GC pressure
- **Derived rates**: AllocsPerOp, BytesPerOp, GCPercent (stop-the-world pause time as a percent of wall time; `GCCPUShare` is the total GC CPU share of the run's CPU time), TailRatio (P99/P50)
- **Write amplification**: `DatabaseBytes / EventBytes` ratio — reveals LSM amplification
- **Data integrity**: post-write read-back verification of 20 sampled streams (count, payload decode, version sequence). Zero errors = trustworthy data.
- **Memory**: peak heap allocation via `runtime.MemStats`, plus the resident peak `PeakRSSBytes` (getrusage `ru_maxrss` normalized to bytes, native heap of cgo backends included)
- **Storage**: on-disk database size (when DiskPath configured)
- **CPU**: process user+sys time via `syscall.Getrusage` (Unix), stub on non-Unix. The same start and end readings also yield the on-CPU share (`CPUShare`), the system share (`SysShare`) and the GC CPU share (`GCCPUShare`)
- **Bound**: `Result.Bound`, what the run was bound by: `cpu`, `offCpu`, `memoryPressure`, `io` or `inconclusive` (see [Resources and what the run was bound by](#resources-and-what-the-run-was-bound-by))
- **Environment**: Go version, OS/arch, CPU model (`/proc/cpuinfo` on Linux), GOMAXPROCS, total RAM, 1-minute load average at run start (`Environment.LoadAvg1`; a run started with load > CPU count records an oversubscription warning)

## Testing.B integration

Use `benchkit.RunSuite` to run benchmarks via Go's standard `testing.B`:

```go
import "github.com/larsartmann/go-cqrs-lite/stack/memory/v4"

func BenchmarkBenchkitSuite_Memory(b *testing.B) {
    benchkit.RunSuite(b, benchkit.Config{
        Profile: benchkit.ProfileDev,
    }, func() (*stack.Bundle, error) {
        return memory.New()
    })
}
```

Run with: `go test -bench=BenchkitSuite -benchtime=1x ./stack/bench/...`

Custom metrics are reported via `b.ReportMetric`: throughput, write/load
latency percentiles, journal scan time, projection events, recovery time.

## Design

The tool mirrors `contracttest.Factory` — the deployer provides the Bundle
factory, and the tool never imports a backend driver. Switching backends is a
one-line factory change.

Latency percentiles use a sorted-slice collector with reservoir sampling
(10K entries) for large workloads, keeping memory bounded at ~80KB per
collector regardless of workload size.

### Warmup isolation

When `Config.Warmup > 0`, the factory is called a **second time** to create a
throwaway Bundle for warmup writes. Warmup events never enter the measurement
store, so journal scans, ReadAll counts, and projection metrics reflect only
the measurement workload. The `Result.WarmupEvents` field reports how many
events were written during warmup.

### Codec-aware payload sizing

The `Generator` uses the configured codec (JSON or CBOR) to measure payload
size, not hardcoded JSON. This ensures payloads are the correct byte size
regardless of encoding. For JSON, payloads are within 2 bytes of target; for
CBOR, within 5 bytes (due to string-header boundary crossings).

### Skipping phases

```go
config := benchkit.Config{
    Profile:          benchkit.ProfileDev,
    SkipReads:        true,   // skip stream loads + journal scans
    SkipReadModels:   true,   // skip kv.Store Set/Get benchmark
    SkipProjections:  true,   // skip projection phase
    SkipJourney:      true,   // skip publish→projection→query round trip
    SkipQuery:        true,   // skip typed query dispatch phase
    SkipSnapshot:     true,   // skip snapshot/cache hit-rate phase
}
```

The journey, query, and snapshot phases also skip automatically when the
bundle lacks the required capabilities (e.g. memory backend without
ReadModels, or EventSink that is not an `event.Store`).

### Config validation

`Run()` validates the config before starting: `Profile.Streams`,
`Profile.EventsPerStream`, and `Profile.BatchSize` must all be > 0.
Invalid configs return `ErrInvalidConfig` (classified as Rejection).

### Error classification

All benchkit errors use the [go-error-family](https://github.com/larsartmann/go-error-family)
6-family taxonomy: `ErrInvalidConfig` (Rejection), `ErrFactoryFailed` /
`ErrNilBundle` / `ErrIncompleteBundle` (Infrastructure), `ErrWarmupFailed`
(Transient). Phase errors are wrapped with `errorfamily.WrapTransient`.

### DiskSizer interface

Backends that report their own disk size implement `DiskSizer`:

```go
type DiskSizer interface {
    DiskSize() int64 // -1 = not available
}
```

The `durabilityPhase` checks `DiskSize() >= 0` before using the value. When not
available (-1), it falls back to walking `Config.DiskPath`. The Pebble preset
wires `backend.DiskUsage()` (computed from Metrics level sizes + WAL) via
`stack.WithDiskSize()` at construction time.

### Resources and what the run was bound by

CPU time is measured via `syscall.Getrusage` (Unix) at the start and end of
the timed region. This provides microsecond resolution, replacing the previous
`/proc/self/stat` parsing which had 10ms tick resolution and returned `n/a`
for fast benchmarks. On non-Unix platforms (Windows, wasm), a stub returns 0.

The run also gets a verdict: `Result.Bound` names what it was bound by and takes
exactly five values, `cpu`, `offCpu`, `memoryPressure`, `io` and `inconclusive`.
It rests on these `Result` fields, read at both ends of the timed region:

| Field                                                     | What it measures                                                                                                                 | Source                                             |
| --------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------- |
| `CPUShare`, `SysShare`                                    | on-CPU share (0 to 1): process CPU time over wall time times `Workers`; the system part of that CPU time                         | `getrusage` user and sys time                      |
| `GCCPUShare`                                              | share of the CPU time the garbage collector used, pauses included. `GCPercent` stays the stop-the-world pause share of wall time | runtime metric `/cpu/classes/gc/total:cpu-seconds` |
| `PeakRSSBytes`                                            | resident high-water mark in bytes (Linux reports KiB, darwin bytes)                                                              | `getrusage` `ru_maxrss`                            |
| `MajorFaults`, `VoluntarySwitches`, `InvoluntarySwitches` | major page faults and context switches of the timed region                                                                       | `getrusage`                                        |
| `WriteSyscalls`, `WriteBytes`                             | write calls and bytes sent to the storage layer                                                                                  | `/proc/self/io` (Linux only)                       |

Thresholds are provisional, not calibrated yet. The first match wins:

1. `inconclusive`: no usage snapshot exists (non-Unix platforms), the run
   burned no CPU time, the duration is zero, or the host was oversubscribed
   (load average above the run's load warning line) at the start or at the
   end of the run.
2. `memoryPressure`: 0.01 major page faults per written event or above.
3. `cpu`: an on-CPU share of 0.80 or above.
4. `io`: below the CPU share, 1024 storage bytes or more per written event.
5. `offCpu`: below the CPU share with no such writes.

`io` is decided on storage bytes per written event, never on write calls:
measured 2026-12-10 on btrfs, a 4 KiB write moved the write-call counter by 1,
while 50 fsync calls spent 923 ms inside the syncs and moved the write-call
counter by exactly 50 and the storage byte counter by 1,859,584. The wait of an
fsync-bound phase is invisible in write calls and visible in bytes.

Two limits on reading the numbers:

- **Peak RSS never falls**: a process-wide high-water mark, so in a
  comparison (several backends in one process) a later backend reports at
  least the peak of an earlier one. For cgo backends (duckdb) it includes
  the native heap, which is the wanted number.
- **The usage window is the timed region only**: warmup, the forced collections
  and the resident-heap measurement after the run are outside it. The
  write-phase heap poll reads `/memory/classes/heap/objects:bytes` through
  `runtime/metrics` and no longer stops the world; the two end-of-run
  `ReadMemStats` calls sit outside the timed region.

The Resources block of the text report for a run that waited on storage:

```
CPU:   486.57ms (62% on-CPU, 38% sys)
RSS:   48 MiB resident peak, 0 major page faults
Csw:   1,504 voluntary, 12 involuntary context switches
Bound: io
```

Machine-readable surfaces use their own names. JSON keys: `cpuShare`,
`sysShare`, `gcCpuShare`, `peakRssBytes`, `majorFaults`, `voluntarySwitches`,
`involuntarySwitches`, `writeSyscalls`, `writeBytes` and `bound`.
`go test -bench` units: `cpu-share`, `sys-share` and `B/peak-rss`.
Benchstat rows: `cpu_share`, `sys_share`, `gc_cpu_share`, `peak_rss_bytes`,
`major_faults`, `voluntary_switches_per_op`, `involuntary_switches_per_op`,
`write_syscalls_per_op` and `write_bytes_per_op`.

### Multi-sample averaging (`--repeat N`)

Single-run throughput has ~20-25% variance on the memory backend (GC and OS
thread scheduling). Set `Config.Repeat > 1` to run N iterations and report the
median result with min/max throughput spread. The median result carries full
metrics; `Result.RepeatCount`, `Result.RepeatMin`, `Result.RepeatMax`, and
`Result.RepeatSamples` provide the distribution.

### Repeats and statistical rigor

`RunRepeated(ctx, config, factory)` returns a `RepeatedResult`: every run
(`Runs`), the median (`Median`, annotated with the `Repeat*` fields), and
per-metric cross-run dispersion via `Result.MetricVariation` — mean,
population StdDev, CoV, and per-run samples for EVERY measured metric, not
just throughput. A metric whose CoV exceeds `VariationThreshold` (10%) is
flagged `Reliable=false`; `NoisyMetricNames` lists them worst-first and
`RepeatedResult.Reliable()` reports the overall verdict.

```go
repeated, err := benchkit.RunRepeated(ctx, config, factory)
if err != nil { /* ... */ }
if !repeated.Reliable() {
    log.Warnf("noisy metrics, re-run before comparing: %v", repeated.NoisyMetrics())
}
benchkit.WriteBenchstatRepeated(os.Stdout, repeated) // one sample per run per metric
```

`WriteBenchstatRepeated` emits one benchstat line per run per metric — the
sample count `benchstat` needs before it will report a confidence interval.
`WriteBenchstat` (single result) emits one line per metric and can only be
compared as point estimates. Raw per-run data also serializes on request:
`RepeatedResult.WriteRepeatedJSON` writes the complete structured record
(median + runs + dispersion), `WriteManifestRepeated` embeds it in a
`SuiteManifest` as `Runs[]`, and `cqrs-bench run --format manifest
--include-runs` opts in from the CLI (file grows N-fold — that is why it is
opt-in).

Inside `go test -bench` benchmarks, `RunSuiteRepeated(b, config, factory)` is
the one-call form of the same rigor: it runs the suite `Config.Repeat` times
and reports the median run's metrics PLUS every metric's cross-run CoV as a
`<metric>_cov%` custom metric — a `go test -bench -count=N` run gives
benchstat the medians and their dispersion together, and noisy metrics
(CoV >= `VariationThreshold`) are logged as `NOISY` lines for `-v` runs.
`HeadlineMetricNames()` returns the metric names whose noise the regression
gate watches (kept in lockstep with `scripts/benchmark-regression.sh` by
test), and `Config.ReservoirSize` bounds each phase's latency reservoir
(default 10,000 samples; 0 = library default — exact P100/Min always
survive reservoir eviction).

Percentile semantics: P50-P99 are nearest-rank estimates over the bounded
reservoir sample; `P100` is the exact worst observed latency and `Min` the
exact fastest (both tracked on every `Record`), so reservoir eviction can
lose neither end of the run — and `Mean/Min` approximates how much scheduling
and contention add on top of the backend. For small-n runs (dev profiles,
smoke tests) the nearest-rank estimates are coarse — a 5-sample P99 IS the
max. `Config.InterpolatedPercentiles: true` (CLI `--interpolated-percentiles`)
switches P50-P99 to linear interpolation between neighboring samples; off by
default so large runs keep exact reservoir semantics.

Load provenance is recorded at BOTH ends: `Environment.LoadAvg1` (run start)
and `Environment.LoadAvg1End` (run finish). A run that starts quiet but ends
oversubscribed warns that its later phases are polluted. The oversubscription
line itself is configurable via `Config.LoadWarnThreshold` (load-per-CPU
ratio, default 1.0) for boxes that always run hot.

Downstream tooling that needs the metric-name contract (benchstat
post-processors, dashboards) uses `MetricNames()`: every benchstat-compatible
name benchkit can emit, in stable phase-grouped report order. Comparison
surfaces state dispersion honestly: `Result.NoisyMetricCount` feeds the
compare table's Noisy column, `PrintComparisonVariation` writes the
per-backend stability footer (single-run backends are omitted — the missing
row IS the caveat).

### Mixed payload sizes

Models real workloads where events vary from small status updates to large
events with embedded collections. `NewMixedGenerator(seed, sizes, codec)` picks
a size uniformly at random per event. CLI: `--payload-sizes 64,256,1024,4096`.
The result reports the distribution mean in `PayloadBytes` and the full
distribution in `PayloadSizes`. See
[scaling report](../../docs/status/archived/2026-07-24_19-30_event-size-scaling-benchmark.md).

### Soak testing (`--soak`)

Run the workload repeatedly for a fixed duration to detect memory leaks and
performance degradation. Each iteration runs a full benchmark with a fresh
Bundle, then forces a GC and records heap usage:

```bash
cqrs-bench run --backend memory --profile dev --soak 5m
```

The `SoakResult` reports drift metrics across iterations:

- **HeapGrowthBytes** / **HeapLeakRate** (bytes/iteration) — a sustained
  positive rate indicates a memory leak.
- **ThroughputDriftPct** — percentage change in throughput from first to last
  iteration (negative = degradation).
- **ThroughputCoV** / **WriteP99CoV** — cross-iteration dispersion across ALL
  iterations. Drift compares only the endpoints and can hide a bimodal soak
  (alternating fast/slow iterations drift ~0% while being garbage); a CoV
  above the variation threshold means the drift numbers are not
  decision-grade.
- **WriteP99DriftPct** — percentage change in write P99 latency (positive =
  latency regression).
- **JourneyP99DriftPct** / **QueryHitP99DriftPct** / **CacheHitP99DriftPct** —
  per-phase P99 latency drift across iterations (zero when the phase is skipped).

Use a small profile (`ProfileDev`) for fast iterations and more data points.
Progress is written to stderr; the final result goes to stdout.

## Related Modules

- [**stack**](../../stack/v4/README.md) — `Bundle` presets that factories produce
- [**cmd/cqrs-bench**](../../cmd/cqrs-bench/v4/README.md) — CLI tool built on benchkit
- [**stack/bench**](../../stack/bench/v4/README.md) — Bundle overhead benchmarks
