> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Whether a busy run is executing or stalled on memory cannot be read from rusage; it takes hardware counters (instructions per cycle, last-level-cache misses). `cqrs-bench` has no path to them. This slice adds an optional one and fails soft where the counters are missing.

## Problem

- No `perf` integration in `benchkit/v4` or `cmd/cqrs-bench/v4` (`rg -i 'perf stat|perf_event'`).
- This host: `kernel.perf_event_paranoid` = 2; `perf stat -e cycles,instructions -- true` exited 0 (counts not read); `perf stat -M TopdownL1 -- true` fails with `Cannot find metric or group 'TopdownL1'` (AMD host, the group is Intel-only).
- CI runners: PMU access unknown.
- DRAM bandwidth counters (uncore) usually need a lower paranoid level or a capability; not checked here. Without them the bandwidth stays unmeasured and only a memory-stall hint is possible.

## Design

- [ ] `cqrs-bench perf -- run ...`: exec `perf stat -x,` around the run, parse the CSV, attach instructions, cycles, IPC and last-level-cache misses per op to the result.
- [ ] Verdict upgrade from PMU data: low IPC with high cache misses per op gives a memory-stall hint; bandwidth stays `Inconclusive` without uncore counters.
- [ ] Fail soft: a missing binary or a denied PMU records a Warning, never a failed run.
- [ ] Document what works on AMD (the verification issue's `perf list` result) and what CI can expect.
- [ ] Optional heuristic without PMU: allocation bytes per op over ns per op as an implied write bandwidth, labeled as a heuristic.

Waits on the PMU decision in the owner-decisions issue.

## To verify

- On a machine without `perf` on `PATH`, the run completes and carries one warning.
- Two runs of the same backend report an IPC inside the run-to-run CoV that the verification issue records.

Part of #__EPIC__.

💘 Generated with Crush
