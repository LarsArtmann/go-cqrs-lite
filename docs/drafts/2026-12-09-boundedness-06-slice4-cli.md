> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

The off-CPU profile lane does not exist in `cqrs-bench` and the sweeps cannot show scaling. Only `--cpuprofile` and `--memprofile` are offered, so a run that is blocked has no profile that shows where, and the one boundedness conclusion in the docs was written by hand from a sweep table.

## Problem

```text
// cmd/cqrs-bench/v4/flags.go:53-54 (0a27ba075)
CPUProfile  string  `default:"" flag:"cpuprofile" help:"Write a CPU profile to file"`
MemProfile  string  `default:"" flag:"memprofile" help:"Write a heap profile to file"`
```

No block profile, mutex profile or execution trace. `go test` has all three (`-blockprofile`, `-mutexprofile`, `-trace`; `go help testflag`, go1.27.4), and `go tool trace -pprof=` turns a trace into a `net`, `sync`, `syscall` or `sched` blocking profile.

The sweep table header (`benchkit/v4/sweep.go:145`):

```text
param, "WriteP50", "WriteP99", "LoadP50", "GCMaxPau", "Allocs/op", "WrtAmp", "Heap",
```

No throughput, no speedup, no on-CPU share. The conclusion "already CPU-saturated at 1 worker" was derived by a person from the data (`docs/benchmarks/2026-07-31_backend-comparison.md:85,142`); the tool prints no such line.

## Design

- [ ] Flags `--blockprofile`, `--mutexprofile`, `--trace` in `flags.go` and `profiling.go`, honoring the teardown-order contract (`cmd/cqrs-bench/v4/profiling_test.go:24`).
- [ ] `PrintSweep` (`benchkit/v4/sweep.go:132-197`): throughput, speedup against the first point, parallel efficiency, on-CPU share per point.
- [ ] `SaturationPoint`: the smallest worker count with under 10 percent marginal throughput gain, plus its on-CPU share, printed as one line ("flat at 73 percent on-CPU: serialization or lock", "flat near 100 percent: CPU-saturated").
- [ ] Re-derive the 2026-07-31 conclusion with that line in a quiet window; relates to the supersede note tracked at `TODO_LIST.md:2217`.
- [ ] Document the sweep defaults; add a metric selector to `cqrs-bench sweep` (`cmd/cqrs-bench/v4/cmd_sweep.go`).
- [ ] CLI table in FEATURES, CHANGELOG `[Unreleased]`, skill Benchmarking section.

## To verify

- `cqrs-bench run --backend memory --trace out.trace` produces a trace that `go tool trace -pprof=sched` accepts.
- A worker sweep with at least two points prints a saturation line.

Part of #__EPIC__.

💘 Generated with Crush
