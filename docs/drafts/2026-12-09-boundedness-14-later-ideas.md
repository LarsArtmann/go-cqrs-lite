> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Three ideas that only make sense once the per-run signals exist. Listed so they are not lost; none is committed.

## Problem

- Resource counters are taken once per suite (`finalizeResult`, `benchkit/v4/runner_concurrent.go`); the write phase may be I/O-bound while the read phase is CPU-bound and the report shows one number.
- `SoakResult` tracks GC pause drift and allocation growth (`FEATURES.md:595`), not resident memory or major faults, so a capacity leak outside the Go heap is invisible.
- Resource ratios have no history; the nightly bench compares latency medians against a baseline.

## Design

- [ ] Per-phase resource snapshots (write, read, durability) so the verdict is per phase.
- [ ] Soak: resident-set trajectory and major-fault rate in `SoakResult` (`benchkit/v4/soak.go`).
- [ ] Nightly: record the resource ratios to detect bound drift across commits.

## To verify

- A sqlite run reports the write phase and the read phase with different verdicts whenever the per-phase capture says they differ.

Part of #**EPIC**.

💘 Generated with Crush
