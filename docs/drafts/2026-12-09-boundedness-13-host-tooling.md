> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Three tools the standard boundedness recipes rely on are missing on the benchmark machine, so each check starts with an install. Two of the three have a substitute that is already installed or one script away.

## Problem

`which` on 2026-12-09: `perf`, `strace`, `bpftrace` and `benchstat` are on `PATH`; `/usr/bin/time`, `likwid-perfctr`, `pcm-memory`, `hyperfine` and `offcputime-bpfcc` are not. `pcm-memory` is Intel-only and useless on this AMD host either way.

## Design

- [ ] GNU `time` and `likwid` in the devShell, or documented one-off `nix shell` lines in `docs/benchmarks/README.md`.
- [ ] `scripts/bench-bound.sh`: one command wrapping `perf stat`, `/proc/self/io` and `/proc/pressure/*` around a `cqrs-bench run` and printing the verdict table; an interim until the PMU slice lands. With `--self-test`; the adopting gate is chosen when the script lands.
- [ ] An off-CPU `bpftrace` script for Go binaries (the BCC `offcputime` equivalent), since `bpftrace` is installed.

Per AGENTS.md a new script that calls `go` must self-source `scripts/go-env.sh`; this one calls the built CLI only.

## To verify

- `scripts/bench-bound.sh --self-test` passes.
- One run of the wrapper on the memory backend prints a table with a verdict line and no install step before it.

Part of #**EPIC**.

💘 Generated with Crush
