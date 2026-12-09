> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

`syscall.Getrusage` already returns peak RSS, page faults, context switches and the user/sys split on every Unix run. benchkit sums the first two fields into one number, prints it once, and drops the rest. This slice keeps the data and derives the one ratio that splits a run into on-CPU and off-CPU time.

## Problem

```text
// benchkit/v4/cpu_unix.go:11-21 (0a27ba075)
func cpuTimeProc() uint64 {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return 0
	}

	userNs := uint64(usage.Utime.Sec)*1e9 + uint64(usage.Utime.Usec)*1e3
	sysNs := uint64(usage.Stime.Sec)*1e9 + uint64(usage.Stime.Usec)*1e3

	return userNs + sysNs
}
```

`syscall.Rusage` on Linux and darwin also holds `Maxrss`, `Minflt`, `Majflt`, `Nswap`, `Nvcsw`, `Nivcsw` (`src/syscall/ztypes_linux_amd64.go:73-90`, `ztypes_darwin_amd64.go:37-54`, go1.27.4). None is read.

What exists today:

- `Result.CPU` is a `ResourceStats` of nanoseconds over the whole suite (`benchkit/v4/result.go:288-298`).
- It is rendered as one duration (`benchkit/v4/report.go:309`) and nowhere else: not in the benchstat list (`benchkit/v4/artifacts.go:99-158`), not in `reportSuiteResult` (`benchkit/v4/benchtest.go`), not in the comparison table (`benchkit/v4/report_comparison.go`), not in the sweep table (`benchkit/v4/sweep.go:145`).
- No utilization is derived: CPU seconds over wall seconds, or over workers.

## Design

```text
// run deltas, process-wide
type Usage struct {
	UserNS, SysNS            uint64 // on-CPU time, split: compute versus kernel
	PeakRSSBytes             uint64 // ru_maxrss: all memory, not only the Go heap
	MinorFaults, MajorFaults uint64 // major = pages read from storage
	VoluntarySwitches        uint64 // blocked: I/O, lock, channel, sleep
	InvoluntarySwitches      uint64 // preempted: more runnable work than CPUs
	Swaps                    uint64
}
```

- [ ] `cpuTimeProc` returns the whole `syscall.Rusage`; `cpuTime()` stays as a wrapper. The two calls per run already happen (`benchkit/v4/runner.go:106` and the end-of-run call in `finalizeResult`).
- [ ] `Result.Usage` with the fields above.
- [ ] Derived: `BusyCores` (CPU seconds over wall seconds), `CPUShare` (busy cores over `min(Workers, GOMAXPROCS)`), `SysShare`, `VoluntarySwitchesPerOp`, `MajorFaultsPerOp`.
- [ ] `Classify` with four values: `CPU`, `OffCPU`, `MemoryPressure`, `Inconclusive`. Thresholds documented next to the code.
- [ ] Text report: CPU line with the split and the share, an RSS line, faults, switches, one verdict line.
- [ ] `allMetrics`: append `cpu_ns/op`, `sys_ns/op`, `busy_cores`, `max_rss_bytes`, `vol_switches/op`, append-only so the `MetricNames()` order pins hold (`benchkit/v4/variation_rigor_test.go:128,155`).
- [ ] `ExpectedJSONFields()` (`benchkit/v4/artifacts.go:257`) for the nested object; decide the schema version bump.
- [ ] `reportSuiteResult`, comparison table, sweep table.
- [ ] Non-Unix stub returns an explicit unavailable marker, so `auditZeroValues` warns instead of printing zeros.
- [ ] Tests: delta math, zero workers, zero GOMAXPROCS, zero duration, `Classify` table.
- [ ] FEATURES row, CHANGELOG `[Unreleased]`, `benchkit/README.md`, api golden regen if the type is exported.

## Limits the verdict must keep

| Signal             | What it cannot tell                                                                                      |
| ------------------ | -------------------------------------------------------------------------------------------------------- |
| Voluntary switches | Lock waits and I/O waits look the same. The verdict stays `OffCPU` until the I/O counters land (slice 3) |
| rusage overall     | Memory bandwidth and memory latency are invisible without PMU counters (slice 5): `Inconclusive`         |
| `ru_maxrss`        | The unit differs per platform (unverified; see the verification issue)                                   |

Exported API or report-layer only until v5 is the first question in the owner-decisions issue. Slice 1 can start as a report-layer derivation either way.

## To verify

- `go test ./benchkit/v4 -run 'Usage|Classify'` green, including the zero-value edge cases.
- Expected, unmeasured until the evidence run: a memory-backend run reports `CPU` with a share near 1.0; a sqlite run does not.

Part of #**EPIC**.

💘 Generated with Crush
