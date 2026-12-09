> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

The benchmark gate fails on a latency or throughput median that moved, on noise and on absolute ceilings. A change that moves the bottleneck class without moving the median (an extra `fsync` on a path that was already slow, a lock that serializes a phase that had headroom) passes it.

## Problem

`scripts/benchmark-regression.sh` today:

| Gate             | Setting                                                                       | Source                                                |
| ---------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------- |
| Median delta     | 25 percent per benchmark                                                      | `THRESHOLD="25"`, line 100                            |
| Absolute ceiling | 3x the committed baseline median                                              | `--ceiling-factor`, `benchmarks/latency-ceilings.txt` |
| Noise            | cross-run CoV above 10 percent on `write_throughput write_p50_ns load_p50_ns` | `NOISE_HEADLINE`, line 147                            |
| Load             | load1 and load5 below the CPU count                                           | line 44                                               |

No resource ratio is gated. Slices 1 and 3 add candidates that do not depend on scheduler wait: syscalls per op, write bytes per op, minor faults per op. Their stability is unmeasured; the verification issue measures it.

## Design

- [ ] Gate the resource ratios whose cross-run CoV the verification issue proves stable; candidates: syscalls per op, write bytes per op, minor faults per op.
- [ ] Bound-drift report when the `Classify` verdict changes between baseline and current for a gated benchmark; whether it fails or warns is the second owner decision.
- [ ] Calibration campaign in a quiet window (memory, sqlite, pebble, turso, bbolt; write and load phases) to set the verdict thresholds; results under `docs/benchmarks/`.
- [ ] `--self-test` with a planted baseline whose verdict differs from the current result.

## To verify

- A fixture run with one added `fsync` per op flips the gated ratio and the verdict while the median stays inside 25 percent; the gate reports both.

Part of #**EPIC**.

💘 Generated with Crush
