> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

The method for classifying a benchmark as CPU, memory or I/O bound exists only in a chat and a status report. The skill's Benchmarking section covers statistical rigor, the benchkit README documents CPU as one number, and half the tools the generic recipe names are not installed on the machine where the benchmarks run.

## Problem

- `.agents/skills/go-cqrs-lite/SKILL.md:57-104` (Benchmarking): CLI usage and statistical rigor (`--repeat`, variation, benchstat). Nothing on what a run is bound by.
- `benchkit/README.md:183,280-281`: "CPU: process user+sys time via `syscall.Getrusage`".
- `docs/adr/0090-benchkit-evidence-metrics.md` (first 70 lines read): correctness assertions, GC and allocation metrics, derived rates, statistical reliability. No CPU or off-CPU metric in that part.
- Host probe 2026-12-09 (`which`): `perf`, `strace`, `bpftrace`, `benchstat` present; `/usr/bin/time`, `likwid-perfctr`, `pcm-memory`, `offcputime-bpfcc` absent. `perf stat -M TopdownL1` fails on this AMD host.
- Method summary and tool table with their check state: `docs/status/2026-12-09_18-34_boundedness-method-answered-benchkit-seven-gaps-five-slices-proposed-zero-code-zero-measurement.md`, Appendices A and B.

## Design

- [ ] Skill recipe "classify the bound" in the Benchmarking section: wall-time split, IPC, memory limits, the perturbation test.
- [ ] `benchkit/README.md`: `Usage`, the verdict vocabulary, its limits (lock versus I/O; bandwidth needs PMU).
- [ ] ADR extending ADR-0090: data model, verdict vocabulary, why rusage cannot split a lock wait from an I/O wait.
- [ ] `docs/benchmarks/README.md`: host capability matrix, each line backed by a command that ran (input from the verification issue).

## To verify

- `cd cmd/doc-check/v4 && GOWORK=off go run . ../../../SKILL.md ../../../.agents/skills/go-cqrs-lite/references/*.md ../../../AGENTS.md` exits 0.

Part of #__EPIC__.

💘 Generated with Crush
