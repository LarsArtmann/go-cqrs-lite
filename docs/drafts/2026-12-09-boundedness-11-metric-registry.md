> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Adding one metric to benchkit means editing five places, and the last resource metric that was added reached only one of them: the CPU time is measured, printed as a duration, and never compared. A single descriptor table makes that impossible.

## Problem

| Surface          | Where                                                | Has `CPU`?           |
| ---------------- | ---------------------------------------------------- | -------------------- |
| benchstat list   | `allMetrics`, `benchkit/v4/artifacts.go:99-158`      | no                   |
| `b.ReportMetric` | `reportSuiteResult`, `benchkit/v4/benchtest.go`      | no                   |
| text report      | `printResourcesSection`, `benchkit/v4/report.go:309` | yes, as one duration |
| comparison table | `benchkit/v4/report_comparison.go`                   | no                   |
| sweep table      | `PrintSweep`, `benchkit/v4/sweep.go:145`             | no                   |

The name universe is pinned in three tests (`benchkit/v4/variation_rigor_test.go:128,155`, `benchkit/v4/polish_tail_test.go:106-127,233`). They protect the names, not their presence across surfaces.

## Design

- [ ] One unexported descriptor: name, unit, extractor, headline flag, phase group.
- [ ] `allMetrics`, `reportSuiteResult` and the tables iterate the descriptors.
- [ ] The order pins keep passing unchanged (append-only history).
- [ ] A test that fails when a descriptor is missing from a surface.

Independent of the slices. Doing it first makes the rusage slice a one-line addition per metric.

## To verify

- `go test ./benchkit/v4` green with the three name-pin tests untouched.
- A descriptor added on a scratch branch shows up in all five outputs without further edits.

Part of #**EPIC**.

💘 Generated with Crush
