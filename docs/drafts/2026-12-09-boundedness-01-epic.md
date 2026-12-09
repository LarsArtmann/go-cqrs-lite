> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

benchkit measures latency and throughput well and cannot answer the question behind every backend comparison: is this run CPU-bound, blocked (I/O, a lock, a channel), or under memory pressure? Most of the answer is already fetched through `getrusage` and then dropped. This issue tracks the children that close the gap, in the order they should land.

## Problem

Read at `0a27ba075` (Go 1.27.4, AMD Ryzen AI MAX+ 395, 32 cores):

| Gap                                                                                                                                              | Evidence                                                                                                                    |
| ------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------- |
| CPU is one lump: user+sys summed, printed as one duration, absent from benchstat, comparison, sweep and `b.ReportMetric`                         | `benchkit/v4/cpu_unix.go:11-21`, `benchkit/v4/report.go:309`, `benchkit/v4/artifacts.go:99-158`, `benchkit/v4/sweep.go:145` |
| Memory is the Go heap only: `Maxrss`, faults and context switches are fetched and dropped; the peak poll stops the world inside the timed region | `benchkit/v4/metrics.go:208,238-248`, Go 1.27.4 `src/runtime/mstats.go:358`                                                 |
| No I/O counters, so off-CPU time cannot be split into I/O, lock and channel waits                                                                | no `/proc/self/io` read in `benchkit/v4`                                                                                    |
| `GCPercent` counts stop-the-world pauses only                                                                                                    | `benchkit/v4/runner_concurrent.go:88`                                                                                       |
| Sweeps print latency columns only; boundedness is concluded by hand                                                                              | `benchkit/v4/sweep.go:145`, `docs/benchmarks/2026-07-31_backend-comparison.md:85,142`                                       |
| Profiling flags are CPU and heap only                                                                                                            | `cmd/cqrs-bench/v4/flags.go:53-54`                                                                                          |
| No PMU path, so a memory-stall bound is invisible                                                                                                | no `perf` integration in `benchkit/v4` or `cmd/cqrs-bench/v4`                                                               |

Nothing was measured: the host ran at load 85 on 32 cores during the analysis. Every threshold in the children is a hypothesis until the evidence run lands.

## Children

- [ ] #191 Verification and evidence run
- [ ] #192 Slice 1: rusage deltas, on-CPU share, `Classify`
- [ ] #193 Slice 2: GC CPU share, no stop-the-world poll
- [ ] #194 Slice 3: `/proc/self/io` and pressure-stall deltas
- [ ] #195 Slice 4: off-CPU profile flags, sweep speedup and saturation
- [ ] #196 Slice 5: optional `perf stat` re-exec
- [ ] #197 One definition of "quiet machine"
- [ ] #198 Gate: resource ratios and bound drift
- [ ] #199 cqrs-bench on `FactoryFromSystem`
- [ ] #200 One metric registry
- [ ] #201 Docs: recipe, README, ADR, host matrix
- [ ] #202 Host tooling
- [ ] #203 Later ideas
- [ ] #204 Owner decisions

## Order

1. Verification and evidence run first: it decides whether the signals separate the backends at all.
2. Slices 1 and 2: zero new syscalls, unit-testable without a quiet machine.
3. Slice 3, then the gate work, then slice 4. Slice 5 waits on the PMU decision.

## Decisions needed

Blocking, tracked in the owner-decisions child: where the verdict lives in the API (exported on the v4 train or report-layer only until v5), and whether PMU-level classification is wanted at all.

## To verify

- One `cqrs-bench run` per backend (memory, sqlite, pebble) prints a verdict line beside the rusage, `/proc/self/io` and pressure-stall deltas it rests on.
- `cqrs-bench sweep` prints a saturation point with its on-CPU share.

Source: `docs/status/2026-12-09_18-34_boundedness-method-answered-benchkit-seven-gaps-five-slices-proposed-zero-code-zero-measurement.md`.

💘 Generated with Crush

