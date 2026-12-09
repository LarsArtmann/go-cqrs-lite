> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

`GCPercent` reports stop-the-world pause time as the GC cost, which leaves out background mark and assists, and the 100 ms heap poll calls `runtime.ReadMemStats`, which stops the world inside the region being timed. Both have a stdlib replacement in `runtime/metrics`.

## Problem

```text
// benchkit/v4/runner_concurrent.go:87-90 (0a27ba075)
if r.result.Duration > 0 {
	r.result.GCPercent = float64(r.result.GCTotalPause) /
		float64(r.result.Duration) * 100
}
```

`GCTotalPause` is `PauseTotalNs`, the stop-the-world part only. The field doc says "percentage of wall-clock time spent in GC pauses" (`GCPercent`, `benchkit/v4/result.go`), so the name is honest; the number still understates GC when assists and background mark dominate.

```text
// benchkit/v4/metrics.go:206-208 (0a27ba075)
func readMemStats() memSnapshot {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
```

`resourceSampler.start` calls it every 100 ms (`benchkit/v4/metrics.go:238-248`), during the write phase. `ReadMemStats` stops the world (go1.27.4 `src/runtime/mstats.go:358`: `stw := stopTheWorld(stwReadMemStats)`), so the sampler can put a pause into the latency samples it is meant to observe. Not measured: the size of that pause in our runs.

Keys that exist in go1.27.4 (`src/runtime/metrics/description.go`): `/cpu/classes/gc/total:cpu-seconds` (line 108), `/memory/classes/heap/objects:bytes` (line 363), `/sched/latencies:seconds` (line 472).

## Design

- [ ] GC CPU nanoseconds and share from `/cpu/classes/gc/total:cpu-seconds`; keep `GCPercent` and state in its doc that it is stop-the-world only.
- [ ] Replace the poll's `ReadMemStats` with `runtime/metrics.Read` of `/memory/classes/heap/objects:bytes`; test that peak tracking still works.
- [ ] Decide and document whether the two end-of-run `ReadMemStats` calls (`benchkit/v4/runner_concurrent.go:29,64`) stay; they sit outside the timed region.
- [ ] Scheduler wait: delta of the `/sched/latencies:seconds` histogram as a CPU-contention signal.
- [ ] FEATURES row, CHANGELOG `[Unreleased]`, `benchkit/README.md`.

## To verify

- Test: a run under heavy GC pressure reports a GC CPU share clearly above its stop-the-world share.
- Bench: write-phase P100 with the sampler on versus off, 10 repeats each, in a quiet window.

Part of #**EPIC**.

💘 Generated with Crush
