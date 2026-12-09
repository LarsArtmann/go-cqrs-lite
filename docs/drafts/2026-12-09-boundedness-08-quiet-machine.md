> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Three tools decide "is this machine quiet enough to benchmark" with three different rules, and all three read the one-minute load average, which lags. One shared rule plus the kernel's pressure-stall counters removes both problems.

## Problem

| Tool                              | Rule                                                     | Source                                                                                                   |
| --------------------------------- | -------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| benchkit                          | load1 above 1.0 x CPUs warns                             | `benchkit/v4/environment.go:10`                                                                          |
| `scripts/benchmark-regression.sh` | load1 and load5 below the CPU count                      | `scripts/benchmark-regression.sh:44`                                                                     |
| `scripts/calibration-gate.sh`     | load1 and load5 below 5 (absolute ceiling, `--max-load`) | `scripts/calibration-gate.sh:9-17,39,84-87` (read 2026-12-09 21:00; `TODO_LIST.md:1458` says load1 only) |

A one-minute average is slow in both directions: it stays high for minutes after a storm ends (good windows refused) and stays low for the first seconds of a storm that just started (polluted runs accepted). During the analysis the host read `85.30 107.33 120.53` on 32 cores (`cat /proc/loadavg`), a storm that was ending while the one-minute value was still far above the gate.

`/proc/pressure` exists here with `cpu io irq memory`. Its `total=` values are cumulative stall time, which makes the delta over a window an instantaneous signal by comparison.

## Design

- [ ] One function that decides "quiet" from load1, load5 and the pressure-stall rates; benchkit, the regression gate and the calibration gate share its thresholds through one file.
- [ ] Pin the thresholds between Go and shell the way the noise headline set is pinned (`TestHeadlineMetricNames_MatchesGateScriptLiteral`, `benchkit/v4/polish_tail_test.go:233`).
- [ ] Report the pressure deltas in `Environment` next to `LoadAvg1` and `LoadAvg1End`.
- [ ] `--self-test` on the gate scripts with a planted pressure fixture.

## To verify

- Changing the shared threshold changes all three tools, proven by one test.
- Fixture cases: a just-ended storm (high load1, zero stall delta) is accepted with a warning; a just-started storm (low load1, rising stall delta) is refused.

Part of #190.

💘 Generated with Crush
