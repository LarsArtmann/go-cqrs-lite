# SUPERB — Benchkit Says What a Run Is Bound By (2026-12-09 21:15 CET)

> **STATUS: PLAN, not executed.** Nothing in §3 or §4 has been built.
> **Planned at** `HEAD=1cdac7272` (master). A concurrent session has catalog and
> systemscenario files in flight; they are not this plan's.
> **Commission:** owner order of 2026-12-09 20:40 (Pareto 1, 4, 20; medium tasks
> of 30 to 100 minutes; micro tasks of at most 12 minutes; plan file with an
> execution graph; commit; push).
> **Sources:** tracking issue #190 and its children #191 to #204;
> `docs/status/2026-12-09_18-34_boundedness-method-answered-benchkit-seven-gaps-five-slices-proposed-zero-code-zero-measurement.md`
> (the 50 tasks this plan covers); ADR-0090; `benchkit/README.md`; the code lines
> in §1.4.
> **Owner queue:** TODO_LIST owner decision sheet **D50**, added when M25 runs
> (D49 is taken by the causal-edges plan of 2026-12-09 13:10).
> **Method:** pareto-planning skill. Step 0 done 20:40 to 21:15: no benchkit,
> cqrs-bench or gate commit since `0a27ba075`; all 15 issues open; CHANGELOG
> `[Unreleased]` carries nothing on the subject. Corrections in §6.

---

## 0. The one-line thesis

The numbers that say what a benchmark run is bound by are fetched on every Unix
run and thrown away. Keep them, print one share and one verdict, and prove it
on three backends before anything else: 23 percent of this plan's minutes buy
four fifths of the result, and the package's own ratchets dictate the shape.

---

## 1. Context

### 1.1 The outcome

Every benchkit report (text, JSON, benchstat, the `go test -bench` line, the
comparison and the sweep) states what its run was bound by, with the numbers it
rests on: CPU, off-CPU, memory pressure, I/O, or inconclusive. The verdict never
claims more than its signals can show, and the claims behind it are verified on
this host.

### 1.2 What "the result" means here

Decision value, not feature count: can the owner read one line per run and know
where to look next? 100 percent is every child of #190 closed.

### 1.3 What this plan is and is not

Is: evidence first, then the smallest honest signal set, then the surfaces,
then the tail.

Is not: a new dependency, a new exported type, a new benchkit file, a gate that
fails before its thresholds are calibrated, a PMU path before the owner asks.

### 1.4 Verified current state (read in source 2026-12-09)

| Fact                                                                                                                    | Evidence                                                                                                                  |
| ----------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| CPU time is summed into one number; `Maxrss`, faults and switches are read and dropped                                  | `benchkit/v4/cpu_unix.go:11-21`; fields at `src/syscall/ztypes_linux_amd64.go:73-90`                                      |
| The CPU number is rendered once and reaches none of the other surfaces                                                  | `benchkit/v4/report.go:309`; absent from `artifacts.go:99-158`, `benchtest.go:83`, `report_comparison.go`, `sweep.go:145` |
| The heap peak is a 100 ms poll that calls `ReadMemStats`, which stops the world                                         | `benchkit/v4/metrics.go:208,238-248`; `src/runtime/mstats.go:358`                                                         |
| `GCPercent` is stop-the-world time only                                                                                 | `benchkit/v4/runner_concurrent.go:87-90`                                                                                  |
| No `/proc/self/io` reader exists in benchkit                                                                            | `rg '/proc/self' benchkit/v4` hits two comment lines                                                                      |
| `cqrs-bench` profiles CPU and heap only                                                                                 | `cmd/cqrs-bench/v4/flags.go:53-54`, `profiling.go:14`                                                                     |
| `system-memory` already runs through `FactoryFromSystem`; eight backends do not                                         | `cmd/cqrs-bench/v4/backend_embedded.go:37-63`, `backend.go:37-103`                                                        |
| Three "quiet machine" rules: load1 above 1.0 x CPUs warns; load1 and load5 below the CPU count; load1 and load5 below 5 | `benchkit/v4/environment.go:10`, `scripts/benchmark-regression.sh:44,363`, `scripts/calibration-gate.sh:9-17,39`          |

The constraints that shape every task:

| Constraint                         | Now                | Limit                 | Consequence                                        |
| ---------------------------------- | ------------------ | --------------------- | -------------------------------------------------- |
| benchkit exported symbols          | 112                | 112                   | no new exported type, function, method or constant |
| benchkit production files          | 47                 | 47                    | no new file unless two are merged first            |
| `benchkit/v4/artifacts.go` lines   | 347                | 350                   | JSON keys and metric names need room first         |
| `benchkit/v4/result.go` lines      | 329                | 350                   | about 20 lines of room                             |
| `benchkit/v4/benchkit.go` lines    | 328                | 350                   | about 20 lines of room                             |
| `benchkit/v4/metrics.go` lines     | 319                | 350                   | about 30 lines of room                             |
| `benchkit/v4/runner.go` lines      | 475                | 478 (baselined)       | three lines of growth                              |
| `benchkit/v4/report.go` lines      | 362                | 401 (baselined)       | 39 lines of room                                   |
| `cmd/cqrs-bench/v4/store.go` lines | 348                | 350                   | two lines of growth                                |
| cqrs-bench files and symbols       | 29 files, 1 symbol | 40 files, 150 symbols | new files are allowed there                        |

Sources: `scripts/package-surface-baseline.txt:12`,
`scripts/file-size-baseline.txt:13,24,39`, 112 `benchkit/v4` rows in
`docs/api_surface.txt`, `wc -l`.

### 1.5 Hard rules the repo imposes

- Fields of an exported struct are not symbols: the api golden lists
  declarations and methods, no field. New data rides on `Result`, `Environment`
  and `SoakSample` as exported fields.
- Metric names are append-only. `TestMetricNames_StableUniverse`
  (`benchkit/v4/variation_rigor_test.go:125`) pins the first name, uniqueness
  and the fresh copy; `TestHeadlineMetricNames_MatchesGateDefault` and
  `TestHeadlineMetricNames_MatchesGateScriptLiteral`
  (`benchkit/v4/polish_tail_test.go:109,233`) pin the headline set.
- JSON keys are listed one per line in `ExpectedJSONFields`
  (`benchkit/v4/artifacts.go:257`), top level only.
- Every gate green today stays green: file size, package surface, untested
  exports, coverage, duplication, test sleeps, test skips, test runtime,
  erraudit, md-go, doc-check.
- One fleet consumer builds a `benchkit.Result` literal:
  `~/projects/file-and-image-renamer/bench/run.go:95-102`, keyed, five fields.
  That repo enables `exhaustruct_v5` (`.golangci.yml:40,145`), which cannot be
  enforcing exhaustiveness on `benchkit.Result` today, or that literal would
  fail. m02.1 confirms the scope.

### 1.6 Design decisions (so nothing gets worse)

| #  | Decision                                                                                                                                                                                                                                      | Why                                                                                           |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| D1 | New data are flat exported fields on `Result` (`CPUShare`, `SysShare`, `PeakRSSBytes`, `MajorFaults`, `VoluntarySwitches`, `InvoluntarySwitches`, `GCCPUShare`, `WriteSyscalls`, `WriteBytes`, `Bound`), as the file's 80 existing fields are | zero ratchet cost; JSON additive; the house style                                             |
| D2 | `Bound` is a plain string with five documented values (`cpu`, `offCpu`, `memoryPressure`, `io`, `inconclusive`); the constants stay unexported                                                                                                | a typed enum is one symbol the package cannot afford; the JSON value is what consumers key on |
| D3 | The classifier is unexported (`classify`); thresholds are named constants, labeled provisional until M17 calibrates them                                                                                                                      | no verdict ships as fact before a capture backs it                                            |
| D4 | `/proc` readers carry no build tags: `os.ReadFile`, missing file means unavailable (darwin and Windows report unavailable, nothing breaks)                                                                                                    | no stub file, no tag pair, one code path                                                      |
| D5 | Three mechanical moves create the room, each covered by the existing suite: `Run` and `Compare` join the `testing.B` adapters in `run.go`; the JSON field helpers move to `json_schema.go`; `MixedResult` moves to `phases_mixed.go`          | the alternative is raising a ratchet baseline                                                 |
| D6 | No gate changes what fails CI until M16, and M16 only gates ratios whose stability M08 measured                                                                                                                                               | a gate on unmeasured numbers is noise with a red badge                                        |
| D7 | Nothing touches `HeadlineMetricNames`, `NOISE_HEADLINE`, `THRESHOLD`, the ceilings file or a benchmark baseline                                                                                                                               | those are the owner's calibrated numbers                                                      |
| D8 | Stdlib only: `syscall`, `runtime/metrics`, `os`, `strconv`                                                                                                                                                                                    | benchkit's dependency budget is not this plan's to spend                                      |
| D9 | Everything new is advisory; `--strict` behaves exactly as today                                                                                                                                                                               | verdicts inform, they do not block, until the owner says otherwise                            |

---

## 2. Pareto breakdown

Percentages are shares of the plan's 1,554 minutes. "Result" is §1.2.

### The 1% that delivers 51%: the zero-code capture

Four steps, 27 minutes (1.7 percent): build the CLI once, run `perf stat`
around the memory and the sqlite backend, divide task-clock by wall time times
workers. It answers the question for this host before a line of benchkit
changes, and it is the go or no-go for everything else: if the two backends do
not separate, the epic closes.

- `perf` is installed; `perf stat` opened basic counters on 2026-12-09.
- task-clock against wall time is the on-CPU share; context switches and page
  faults come from the same run.

### The 4% that delivers 64%: the tool keeps the rusage

Plus four steps, 36 minutes (63 in total, 4.1 percent): the snapshot in
`cpu_unix.go`, the two calls where one stands today, `CPUShare` and `SysShare`
on `Result` with their JSON keys, the tests. From then on every JSON result on
every backend carries the split.

### The 20% that delivers 80%: verdict, surfaces, evidence, inventory

M01, M02, M03, M04, M07 and M10 in full: 358 minutes (23.0 percent). One word
per run, five lines in the text report, the same numbers in benchstat,
`go test -bench` and the comparison view, thresholds checked once against a
real capture, FEATURES and CHANGELOG honest.

### The next 15%: the verdict becomes honest for I/O and GC

M05, M06, M08, M09: 216 minutes (13.9 percent), about 92 percent of the result.
`io` becomes a verdict backed by syscall counts, GC cost becomes the total, the
five unchecked claims are checked, the ADR writes the limits down.

### The other part, to 100%

The tail: 980 minutes, 63.1 percent of the effort for the last 8 percent of the
result. Pressure stalls, profile flags, sweep saturation, one quiet rule, the
registry, the gate, calibration, system-backed backends, per-phase verdicts,
soak drift, the skill recipe, the cut pass, the close-out. Stop after the "next
15 percent" unless a trigger in §10 fires.

---

## 3. Comprehensive plan: medium tasks (30 to 100 min each)

Impact: 5 stars is the keystone. Effort: S at most 30 min, M 31 to 60, L 61 to
100. Sorted by tier, then impact; tier order is 1%, 4%, 20%, next (the next 15
percent), owner (waits on an owner answer), tail, gated (waits on D50 a). A
task's minutes are the sum of its micro tasks in §4.

| ID  | Task                                                                                                                                    | Tier  | Min | Impact | Effort | Customer value                                                                   | Gate                                                  |
| --- | --------------------------------------------------------------------------------------------------------------------------------------- | ----- | --- | ------ | ------ | -------------------------------------------------------------------------------- | ----------------------------------------------------- |
| M01 | Zero-code evidence capture: `perf stat` around memory, sqlite and pebble; on-CPU share per run (#191)                                   | 1%    | 36  | 5      | M      | the owner reads what the three main backends are bound by before any code exists | a window without a compile storm for absolute numbers |
| M02 | Keep the rusage: snapshot, `CPUShare`, `SysShare`, `PeakRSSBytes`, faults, switches on `Result`; three mechanical moves for room (#192) | 4%    | 82  | 5      | L      | every JSON result on every backend carries the split                             | none                                                  |
| M03 | Derived rates and the verdict: unexported `classify`, `Result.Bound`, provisional thresholds, table tests (#192)                        | 20%   | 60  | 5      | M      | one word per run that says where to look                                         | M02                                                   |
| M04 | Surfaces: text report lines, `b.ReportMetric`, comparison columns; three module suites green (#192)                                     | 20%   | 84  | 4      | L      | text, `go test -bench` and compare views all show it                             | M03                                                   |
| M07 | Evidence table and first threshold check in a quiet window (#191)                                                                       | 20%   | 48  | 4      | M      | thresholds come from a capture, not a guess                                      | M04, quiet window                                     |
| M10 | FEATURES, CHANGELOG, benchkit README, api golden, doc-check (#192, #201)                                                                | 20%   | 48  | 3      | M      | the inventory stops lying                                                        | M06                                                   |
| M06 | `/proc/self/io`: write syscalls and bytes per run, the `io` verdict, the fsync probe (#194)                                             | next  | 54  | 4      | M      | an fsync-bound phase stops reading as "slow CPU"                                 | M02, M03                                              |
| M08 | Verify the five claims: Maxrss unit, AMD metric group, CI PMU, ratio stability, host matrix (#191)                                      | next  | 60  | 4      | M      | the recipe stops resting on memory                                               | M06, quiet window for m08.4                           |
| M05 | GC CPU share from `runtime/metrics`; the heap poll stops calling `ReadMemStats` (#193)                                                  | next  | 42  | 3      | M      | GC cost is the total, not the stop-the-world part                                | M02                                                   |
| M09 | ADR "benchkit says what a run is bound by", extending ADR-0090 (#201)                                                                   | next  | 60  | 3      | M      | the model decision is written once                                               | M07                                                   |
| M25 | Owner ruling pack D50: PMU slice, agent default for "can we improve" prompts (#204)                                                     | owner | 30  | 5      | S      | two decisions in one place                                                       | none                                                  |
| M18 | `system-sqlite` with a parity run, then seven system-backed backends (#199 remainder)                                                   | tail  | 80  | 4      | L      | the eight preset-bound engines get a `system.New` entry point                    | none                                                  |
| M20 | Per-phase snapshots: `phaseSteps` leaves `runner.go`, a per-phase verdict map (#203)                                                    | tail  | 84  | 3      | L      | write and read phases get their own verdict                                      | M03                                                   |
| M14 | One definition of "quiet machine" for benchkit and both gate scripts (#197)                                                             | tail  | 84  | 3      | L      | one threshold change reaches all three tools                                     | none                                                  |
| M13 | Sweep columns (throughput, speedup, on-CPU share) and the saturation line (#195)                                                        | tail  | 66  | 3      | L      | a sweep prints where scaling stops                                               | M04                                                   |
| M16 | Gate: stable resource ratios and a bound-drift report (#198)                                                                            | tail  | 72  | 3      | L      | a bottleneck-class change becomes CI-visible                                     | M08                                                   |
| M17 | Calibration campaign: five backends, thresholds set, capture doc (#198)                                                                 | tail  | 60  | 3      | M      | verdict thresholds carry provenance                                              | M07, quiet window                                     |
| M11 | Pressure-stall deltas on `Environment`; `memoryPressure` from a real stall (#194)                                                       | tail  | 54  | 3      | M      | host pressure sits in the result next to the load average                        | M06                                                   |
| M12 | CLI off-CPU profile flags: block, mutex, trace (#195)                                                                                   | tail  | 48  | 3      | M      | a blocked run has a profile that shows where                                     | none                                                  |
| M22 | Skill recipe, FAQ entry, benchmarks README (#201)                                                                                       | tail  | 48  | 3      | M      | the next agent reads the recipe instead of re-deriving it                        | M10                                                   |
| M24 | Close-out: eight gates, lint scope, `verify-fast`, TODO pointer, issue comments (#190)                                                  | tail  | 72  | 3      | L      | nothing lands red                                                                | everything before it                                  |
| M26 | Consumer read-through and cut pass (#190)                                                                                               | tail  | 30  | 3      | S      | the report keeps only lines that change a decision                               | M24                                                   |
| M15 | One metric registry behind the five surfaces (#200)                                                                                     | tail  | 72  | 2      | L      | a metric cannot reach one surface and miss four                                  | M04, M06, M13                                         |
| M21 | Soak capacity drift: peak RSS and major faults per iteration (#203)                                                                     | tail  | 42  | 2      | M      | a leak outside the Go heap becomes visible                                       | M02                                                   |
| M23 | Re-derive the 2026-07-31 concurrency conclusion with the saturation line (#195, #201)                                                   | tail  | 36  | 2      | M      | a hand-written verdict gets a machine-derived date                               | M13, quiet window                                     |
| M27 | Record the outcome: epic ticks, plan annotations, status report (#190)                                                                  | tail  | 30  | 2      | S      | the next session starts from facts                                               | M26                                                   |
| M19 | `cqrs-bench perf`: optional `perf stat` re-exec, fail soft (#196)                                                                       | gated | 72  | 2      | L      | a memory-stall hint on machines with a PMU                                       | D50 a                                                 |

Totals: 27 tasks, 1,554 minutes (about 25.9 hours) of active work. Quiet-window
waiting is not counted.

---

## 4. Fine breakdown: tasks of at most 12 minutes each (150 tasks)

`Dep` names the micro task a step waits on; a medium task waits on the tasks
named in §3. Go steps run after `source scripts/go-env.sh`. `QW` marks a step
that needs a quiet window (`nix run .#quiet-window-run -- ...`).

### M01: zero-code evidence capture (5)

| ID    | Task                                                                                                                                                                                                     | Min | Dep          |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m01.1 | Build the CLI once: `cd cmd/cqrs-bench/v4 && GOWORK=off go build -o ../../../build/cqrs-bench .`                                                                                                         | 8   | —            |
| m01.2 | `perf stat -e task-clock,context-switches,page-faults,cycles,instructions -- build/cqrs-bench run --backend memory --profile dev --format json --output build/bound-memory.json`; keep the `perf` output | 6   | m01.1        |
| m01.3 | Same for `--backend sqlite --dir build/bound-sqlite` into `build/bound-sqlite.json`                                                                                                                      | 6   | m01.1        |
| m01.4 | On-CPU share per run: task-clock in ms divided by wall seconds times 1000 times workers; write both lines with switches and faults to `build/bound-capture.txt`                                          | 7   | m01.2, m01.3 |
| m01.5 | Same for `--backend pebble --dir build/bound-pebble`; append; note that absolute numbers need a quiet window                                                                                             | 9   | m01.1        |

### M02: keep the rusage (9)

| ID    | Task                                                                                                                                                                                                                                                                      | Min | Dep          |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m02.1 | Fleet check: the `benchkit.Result` literals in `~/projects/file-and-image-renamer/bench/run.go:95-102` and `cmd/cqrs-bench/v4/compare_run.go:44` are keyed; read that repo's `exhaustruct_v5` block (`.golangci.yml:145`) and confirm it does not cover `benchkit.Result` | 8   | —            |
| m02.2 | `cpu_unix.go`: `rusageSnapshot` beside `cpuTimeProc` (user ns, sys ns, maxrss, minflt, majflt, nswap, nvcsw, nivcsw, ok); `cpu_other.go`: the stub returns `ok=false`                                                                                                     | 10  | —            |
| m02.3 | `runner.go`: the `startCPU uint64` field becomes a snapshot field on the same line (file at 475 of 478); `run` captures it; `finalizeResult` takes the end snapshot                                                                                                       | 8   | m02.2        |
| m02.4 | `result.go`: `CPUShare` and `SysShare` with one-line docs (329 plus 6 lines); derive both in `finalizeResult`; two keys in `ExpectedJSONFields` (`artifacts.go` at 349 of 350)                                                                                            | 8   | m02.3        |
| m02.5 | New `benchkit/v4/usage_test.go` (test files are outside both ratchets): delta math, share with 1 and 4 workers, the unavailable stub                                                                                                                                      | 10  | m02.4        |
| m02.6 | Room 1: move the content of `benchtest.go` into `run.go` (merged imports, `gofmt`), then `trash benchtest.go`; the module tests stay green                                                                                                                                | 10  | m02.5        |
| m02.7 | Room 2: move `ExpectedJSONFields` and `VerifyJSONFields` into new `json_schema.go` (the file count stays 47); add the new keys there                                                                                                                                      | 10  | m02.6        |
| m02.8 | Room 3: move `MixedResult` to `phases_mixed.go`; add `Bound`, `PeakRSSBytes`, `MajorFaults`, `VoluntarySwitches`, `InvoluntarySwitches` to `Result`; derive them in `finalizeResult`                                                                                      | 10  | m02.4        |
| m02.9 | `artifacts.go`: append `cpu_share`, `sys_share`, `peak_rss_bytes`, `major_faults`, `vol_switches/op` to `allMetrics`; `nix run .#check-file-size` and `#check-package-surface` (112 and 47 unchanged)                                                                     | 8   | m02.7, m02.8 |

### M03: derived rates and the verdict (6)

| ID    | Task                                                                                                                                                            | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m03.1 | `runner_concurrent.go`: per-op rates (voluntary switches per op, major faults per op) as unexported helpers used by the classifier                              | 8   | m02.8 |
| m03.2 | Unexported constants for the five values; `classify(r *Result) string` with the provisional thresholds as named constants                                       | 12  | m02.8 |
| m03.3 | Wire: `r.result.Bound = classify(&r.result)` at the end of `finalizeResult`                                                                                     | 6   | m03.2 |
| m03.4 | Table tests: `cpu` (share 0.9, no faults), `offCpu` (share 0.3), `memoryPressure` (major faults or swaps), `inconclusive` (unavailable snapshot, zero duration) | 12  | m03.3 |
| m03.5 | Edge tests: zero workers, zero GOMAXPROCS, zero duration, a share above 1 clamps to 1                                                                           | 10  | m03.4 |
| m03.6 | One-line doc on `Bound` naming the values; `go vet`; `GT_LINT_MODULES="benchkit/v4" nix run .#lint-scope`                                                       | 12  | m03.5 |

### M04: surfaces (8)

| ID    | Task                                                                                                                                                 | Min | Dep                 |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------- |
| m04.1 | `printResourcesSection` (`report.go`, 362 of 401): the CPU line shows user, sys and share; new lines for RSS, faults and switches; one `Bound:` line | 12  | m03.3               |
| m04.2 | Test: render a fixed `Result` and assert the five new lines                                                                                          | 12  | m04.1               |
| m04.3 | `reportSuiteResult` (in `run.go` after m02.6): `b.ReportMetric` for `cpu-share`, `sys-share`, `peak-rss-bytes`                                       | 8   | m02.9               |
| m04.4 | `stack/bench/v4`: a test that the `go test -bench` output line carries the three metrics                                                             | 10  | m04.3               |
| m04.5 | `report_comparison.go`: an on-CPU share column and a bound column in `printComparisonRow` and `PrintMarkdown`                                        | 12  | m04.1               |
| m04.6 | Update `TestPrintComparison` and `TestPrintComparison_EvidenceColumns`                                                                               | 10  | m04.5               |
| m04.7 | `cmd/cqrs-bench/v4`: `render*.go` tests stay green; no golden changes beyond the new lines                                                           | 12  | m04.1, m04.5        |
| m04.8 | `GOWORK=off go test ./... -count=1 -race` in benchkit, cqrs-bench and stack/bench                                                                    | 8   | m04.4, m04.6, m04.7 |

### M05: GC CPU share and the poll (5)

| ID    | Task                                                                                                                                                                 | Min | Dep   |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m05.1 | `metrics.go` (319 of 350): a `runtime/metrics` sample of `/cpu/classes/gc/total:cpu-seconds`; baseline in `run`, end in `finalizeResult`; `GCCPUShare` on `Result`   | 10  | m02.8 |
| m05.2 | Test: on a run that collected, `GCCPUShare` is at least the stop-the-world share                                                                                     | 10  | m05.1 |
| m05.3 | The sampler poll reads `/memory/classes/heap/objects:bytes` through `runtime/metrics` instead of `ReadMemStats`; the peak logic is unchanged                         | 8   | —     |
| m05.4 | Test: the sampler still reports a peak at least the baseline heap; the two end-of-run `ReadMemStats` calls stay and their doc says they sit outside the timed region | 8   | m05.3 |
| m05.5 | `GCPercent` doc: stop-the-world pauses only; `GCCPUShare` is the total                                                                                               | 6   | m05.1 |

### M06: `/proc/self/io` (6)

| ID    | Task                                                                                                                                                           | Min | Dep          |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m06.1 | `environment.go`: `readProcValues(path string, keys ...string)` through `os.ReadFile`; a missing file reports unavailable; no build tags                       | 10  | —            |
| m06.2 | Capture `syscw`, `write_bytes` and `syscr` at run start and end; `WriteSyscalls` and `WriteBytes` on `Result`; keys in `json_schema.go`                        | 10  | m06.1, m02.7 |
| m06.3 | Parse tests on the `cat /proc/self/io` text of 2026-12-09 as a fixture, plus the missing-file case                                                             | 8   | m06.2        |
| m06.4 | Scratch program, not committed: write 4 KiB, `fsync`, read `/proc/self/io` before and after; record whether `write_bytes` moves and that the wait is invisible | 10  | m06.1        |
| m06.5 | `classify`: the `io` branch (low share, write syscalls per op at or above 1, high sys share); tests                                                            | 10  | m06.2, m03.3 |
| m06.6 | `doc.go`: the fsync hole in two sentences quoting the m06.4 result; the same paragraph in `benchkit/README.md`                                                 | 6   | m06.4        |

### M07: evidence table and first threshold check (4)

| ID    | Task                                                                                                                                                                                        | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m07.1 | QW: run memory, sqlite and pebble with the new build, `--repeat 3 --format json --output build/bound-<backend>.json`                                                                        | 12  | m04.8 |
| m07.2 | Write `docs/benchmarks/2026-12-10_boundedness-capture.md`: per backend the share, sys share, switches, faults, write bytes and verdict, with a provenance line per the calibration protocol | 12  | m07.1 |
| m07.3 | Compare the verdicts with the m01.4 capture; adjust the provisional thresholds once; update the table tests                                                                                 | 12  | m07.2 |
| m07.4 | `nix fmt` on the new doc; `nix run .#check-md-go`; link it from `docs/benchmarks/README.md`                                                                                                 | 12  | m07.2 |

### M08: verify the five claims (6)

| ID    | Task                                                                                                                                                             | Min | Dep                 |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------- |
| m08.1 | `ru_maxrss` unit: a 12-line Go program allocating 64 MiB prints `Maxrss` on this host; cite the getrusage(2) text for darwin; keep the field name `PeakRSSBytes` | 10  | —                   |
| m08.2 | `perf list` on this AMD host: is there any topdown metric group? Record the group or "IPC plus cache misses"                                                     | 10  | —                   |
| m08.3 | CI PMU: run `perf stat -e cycles,instructions -- true` in CI only if an existing debug workflow allows it; otherwise record "unknown"                            | 10  | —                   |
| m08.4 | QW: `cqrs-bench run --repeat 10 --format benchstat` for memory and sqlite; read the CoV of `cpu_share`, `sys_share` and the write syscall rate with `benchstat`  | 12  | m06.2               |
| m08.5 | `docs/benchmarks/README.md`: host capability matrix, each line with the command behind it                                                                        | 10  | m08.1, m08.2, m08.3 |
| m08.6 | Tick the boxes in #191 with one terse comment per result                                                                                                         | 8   | m08.4, m08.5        |

### M09: ADR (6)

| ID    | Task                                                                                                                               | Min | Dep          |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m09.1 | `nix run .#check-adr-numbering`; take the next free number (0171 belongs to the concurrent plan)                                   | 4   | —            |
| m09.2 | Re-read ADR-0090 whole and list what it requires of a new evidence metric                                                          | 10  | —            |
| m09.3 | Context: the seven gaps, the ratchet numbers (112 and 47), the M07 capture                                                         | 12  | m09.2, m07.2 |
| m09.4 | Decision: flat exported fields, `Bound` as a documented string, an unexported classifier, provisional thresholds until calibration | 12  | m09.3        |
| m09.5 | Consequences and limits: lock versus I/O, bandwidth needs a PMU, no new symbols or files, JSON additive                            | 10  | m09.4        |
| m09.6 | ADR row in `docs/adr/README.md` (title equals H1); `#check-adr-numbering`; `#check-md-go`                                          | 12  | m09.5        |

### M10: docs rows (5)

| ID    | Task                                                                                                                                                      | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m10.1 | FEATURES: one benchkit row per new field (`CPUShare`, `SysShare`, `PeakRSSBytes`, `Bound`, `WriteSyscalls`, `WriteBytes`)                                 | 12  | m06.2 |
| m10.2 | CHANGELOG `[Unreleased]`: one row per slice citing `pkg.Symbol`s; `bash scripts/check-changelog-symbols.sh`                                               | 10  | m10.1 |
| m10.3 | `benchkit/README.md`: the Resources section, the verdict values, the limits                                                                               | 12  | m10.1 |
| m10.4 | `cd cmd/api-stability/v4 && GOWORK=off go run . --update` (expect no symbol change); `go test -run TestEvery .`                                           | 8   | m10.2 |
| m10.5 | `cd cmd/doc-check/v4 && GOWORK=off go run . ../../../SKILL.md ../../../.agents/skills/go-cqrs-lite/references/*.md ../../../AGENTS.md` with zero warnings | 6   | m10.3 |

### M11: pressure-stall deltas (5)

| ID    | Task                                                                                                                                    | Min | Dep          |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m11.1 | `environment.go`: parse the `full` line of `/proc/pressure/{cpu,memory,io}` into totals                                                 | 10  | m06.1        |
| m11.2 | `Environment` (`benchkit.go`, 328 of 350): `StallCPUNs`, `StallMemoryNs`, `StallIONs`; capture beside `detectLoadAvg1` at start and end | 10  | m11.1        |
| m11.3 | Fixture tests on the `/proc/pressure/*` text of the planning day; the missing-file case                                                 | 10  | m11.2        |
| m11.4 | `classify`: `memoryPressure` also on a memory `full` delta above zero; tests                                                            | 12  | m11.2, m06.5 |
| m11.5 | `printEnv` prints the three deltas; a report test                                                                                       | 12  | m11.2        |

### M12: off-CPU profile flags (5)

| ID    | Task                                                                                                                | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m12.1 | `flags.go`: `--blockprofile`, `--mutexprofile`, `--trace` on `runFlags`                                             | 8   | —     |
| m12.2 | `profiling.go`: `startProfiling` takes five paths; the trace starts first and stops last                            | 12  | m12.1 |
| m12.3 | Extend `TestStartProfiling_TeardownOrderFlushesBeforeClose`: the trace parses, block and mutex files are gzip pprof | 12  | m12.2 |
| m12.4 | Help text, FEATURES CLI row, CHANGELOG row                                                                          | 8   | m12.2 |
| m12.5 | Manual check: `go tool trace -pprof=sched` on a trace from a memory run prints a profile                            | 8   | m12.3 |

### M13: sweep columns and saturation (6)

| ID    | Task                                                                                                                | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m13.1 | `PrintSweep` (`sweep.go`, 257 of 350): throughput, speedup against the first point, on-CPU share                    | 12  | m04.5 |
| m13.2 | Unexported `saturationPoint`: the first worker count with under 10 percent marginal throughput gain, plus its share | 12  | m13.1 |
| m13.3 | One printed line per sweep: "saturated at N workers, X percent on-CPU" with the reading hint                        | 10  | m13.2 |
| m13.4 | Tests: a linear curve, a flat curve, two points, failed points                                                      | 12  | m13.3 |
| m13.5 | `cmd/cqrs-bench/v4/render_sweep.go` and its tests for the new columns                                               | 12  | m13.1 |
| m13.6 | `sweepFlags` gains a `--metric` selector that defaults to throughput; one help line                                 | 8   | m13.4 |

### M14: one definition of "quiet machine" (7)

| ID    | Task                                                                                                                       | Min | Dep          |
| ----- | -------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m14.1 | Write the rule in one paragraph (load ceilings per machine class plus a pressure-stall rate) at the top of the shared file | 12  | —            |
| m14.2 | `scripts/quiet-machine.env`: the numbers in one shell-sourced, Go-readable place                                           | 12  | m14.1        |
| m14.3 | benchkit reads it; `oversubscribed` (`environment.go`) uses the shared numbers                                             | 12  | m14.2        |
| m14.4 | `benchmark-regression.sh` `load_gate()` reads it; `--max-load` keeps overriding                                            | 12  | m14.2        |
| m14.5 | `calibration-gate.sh` reads it; its golden FAIL message stays byte-identical or is re-pinned with a mutation test          | 12  | m14.2        |
| m14.6 | Pin test in the style of `TestHeadlineMetricNames_MatchesGateScriptLiteral`: the Go numbers equal the file's               | 12  | m14.3        |
| m14.7 | `--self-test` of both scripts on planted fixtures                                                                          | 12  | m14.4, m14.5 |

### M15: one metric registry (6)

| ID    | Task                                                                                                 | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------- | --- | ----- |
| m15.1 | Unexported `metricDef` slice (name, unit, extractor, headline flag, surfaces) for the existing names | 12  | m02.9 |
| m15.2 | `allMetrics` iterates the slice; `MetricNames()` stays byte-identical; the three pins pass untouched | 12  | m15.1 |
| m15.3 | `reportSuiteResult` iterates the slice for the metrics it reports today                              | 12  | m15.2 |
| m15.4 | The comparison and sweep columns come from the same slice                                            | 12  | m15.3 |
| m15.5 | Presence test: a metric marked for a surface appears there                                           | 12  | m15.4 |
| m15.6 | Delete the dead hand lists; file-size and duplication gates green                                    | 12  | m15.5 |

### M16: gate ratios and bound drift (6)

| ID    | Task                                                                                                                              | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m16.1 | Pick the ratios with a CoV under 10 percent from m08.4; candidates are the write syscall rate, write bytes per op and `cpu_share` | 12  | m08.4 |
| m16.2 | `benchmark-regression.sh`: compare the picked ratios between a baseline file and `--noise-current`, threshold 25 percent          | 12  | m16.1 |
| m16.3 | Bound drift: a verdict that differs from the baseline prints one report line (warn, not fail, until D50 says otherwise)           | 12  | m16.2 |
| m16.4 | `--self-test` with a planted baseline: one added `fsync` per op flips the ratio while the median stays inside 25 percent          | 12  | m16.3 |
| m16.5 | Header docs and usage lines of the script                                                                                         | 12  | m16.4 |
| m16.6 | One real gate run on a quiet window; record the outcome                                                                           | 12  | m16.5 |

### M17: calibration campaign (6)

| ID    | Task                                                                                                                                         | Min | Dep          |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m17.1 | Matrix into the capture doc: memory, sqlite, pebble, turso, bbolt; `dev` and `medium`; three repeats                                         | 6   | m07.3        |
| m17.2 | QW: run memory and sqlite                                                                                                                    | 12  | m17.1        |
| m17.3 | QW: run pebble, turso and bbolt                                                                                                              | 12  | m17.2        |
| m17.4 | Set the thresholds from the table; update the classify table tests; one addendum line in the ADR                                             | 12  | m17.2, m17.3 |
| m17.5 | Tick the boxes in #198 with a comment linking the table                                                                                      | 6   | m17.4        |
| m17.6 | Annotate `docs/benchmarks/2026-09-19_backend-comparison-variation.md` as the row at `TODO_LIST.md:2217` asks, if the window was quiet enough | 12  | m17.2        |

### M18: system-backed backends (7)

| ID    | Task                                                                                                                        | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m18.1 | New `cmd/cqrs-bench/v4/backend_system.go`: `openSystemSQLite` in the `openSystemMemory` shape (`backend_embedded.go:37-63`) | 12  | —     |
| m18.2 | Register `system-sqlite` (alias `sys-sq`) in `backendRegistry()`; an `inherentSkippedPhases` entry in `gate.go`             | 8   | m18.1 |
| m18.3 | Tests mirroring the `system-memory` ones (`compare_test.go:75`, `gate_test.go:31-34`, `backend_test.go:111`)                | 12  | m18.2 |
| m18.4 | Parity run of `sqlite` and `system-sqlite` back to back in one window; record the order of magnitude and the skipped phases | 12  | m18.3 |
| m18.5 | The other seven as `system-<engine>`, each only where `system.New` supports the engine                                      | 12  | m18.4 |
| m18.6 | FEATURES, CHANGELOG, the skill's Benchmarking section; doc-check                                                            | 12  | m18.5 |
| m18.7 | Close `TODO_LIST.md:2926` against #199; one comment on #199                                                                 | 12  | m18.6 |

### M19: `cqrs-bench perf` (6, gated on D50 a)

| ID    | Task                                                                                                              | Min | Dep   |
| ----- | ----------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m19.1 | New `cmd/cqrs-bench/v4/cmd_perf.go`: exec `perf stat -x, -o <file> -- <self> run ...`; pass the exit code through | 12  | m08.2 |
| m19.2 | Parse the CSV: cycles, instructions, IPC, `LLC-load-misses`                                                       | 12  | m19.1 |
| m19.3 | Print them beside the run's verdict; `IPC` and `LLCMissesPerOp` on `Result` only if the owner wants them in JSON  | 12  | m19.2 |
| m19.4 | Fail soft: no `perf` on `PATH` or a denied PMU records one warning and the run result stays intact                | 12  | m19.1 |
| m19.5 | Tests with a shell stub on `PATH` for both paths                                                                  | 12  | m19.4 |
| m19.6 | Command registration in `main.go`, help, FEATURES row, CHANGELOG row                                              | 12  | m19.3 |

### M20: per-phase snapshots (7)

| ID    | Task                                                                                                      | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------- | --- | ----- |
| m20.1 | Move `phaseSteps()` out of `runner.go` (475 of 478) into `phases.go` (276 lines); tests green             | 12  | m02.9 |
| m20.2 | The `runPhases` loop takes a snapshot before and after each step without growing `runner.go` past 478     | 12  | m20.1 |
| m20.3 | Per-phase shares in a runner map; `Result.PhaseBounds map[string]string` (`json:"phaseBounds,omitempty"`) | 12  | m20.2 |
| m20.4 | `classify` per phase; tests with two fake phases that differ                                              | 12  | m20.3 |
| m20.5 | Report: one line per phase under the verdict; a test                                                      | 12  | m20.4 |
| m20.6 | The key in `json_schema.go`; benchstat names per phase stay out                                           | 12  | m20.5 |
| m20.7 | FEATURES and CHANGELOG rows                                                                               | 12  | m20.6 |

### M21: soak capacity drift (4)

| ID    | Task                                                                           | Min | Dep   |
| ----- | ------------------------------------------------------------------------------ | --- | ----- |
| m21.1 | `SoakSample` (`soak.go`, 288 of 350): `PeakRSSBytes`, `MajorFaults`            | 10  | m02.8 |
| m21.2 | Capture both per iteration in `RunSoak`                                        | 10  | m21.1 |
| m21.3 | Trend: the RSS slope in `computeSoakTrends`; `PeakRSSDriftPct` on `SoakResult` | 10  | m21.2 |
| m21.4 | Tests; one line in `soak_report.go`                                            | 12  | m21.3 |

### M22: skill recipe and benchmarks README (5)

| ID    | Task                                                                                                                                                                 | Min | Dep   |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m22.1 | `.agents/skills/go-cqrs-lite/SKILL.md` Benchmarking section: a 12-line "what is the run bound by" recipe (the verdict line, the five numbers, the perturbation test) | 12  | m10.3 |
| m22.2 | `references/faq.md`: "The benchmark is slow; what is it bound by?" pointing at the recipe                                                                            | 12  | m22.1 |
| m22.3 | doc-check over SKILL.md, the references and AGENTS.md, zero warnings                                                                                                 | 8   | m22.2 |
| m22.4 | `docs/benchmarks/README.md`: how to read the capture doc and the host matrix                                                                                         | 8   | m08.5 |
| m22.5 | FEATURES docs row; CHANGELOG row                                                                                                                                     | 8   | m22.3 |

### M23: re-derive the 2026-07-31 conclusion (4)

| ID    | Task                                                                                                                                    | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m23.1 | QW: a worker sweep on memory and sqlite with the saturation line                                                                        | 12  | m13.4 |
| m23.2 | A dated note under `docs/benchmarks/2026-07-31_backend-comparison.md:85,142` carrying the machine-derived line; the original text stays | 12  | m23.1 |
| m23.3 | A note at `TODO_LIST.md:2217` linking the capture; tick #195                                                                            | 6   | m23.2 |
| m23.4 | `nix run .#check-md-go`; the docs gates                                                                                                 | 6   | m23.2 |

### M24: close-out gates and harvest (7)

| ID    | Task                                                                                                         | Min | Dep            |
| ----- | ------------------------------------------------------------------------------------------------------------ | --- | -------------- |
| m24.1 | `nix run .#check-file-size` and `nix run .#check-package-surface`: benchkit still reads 112 and 47           | 12  | all code tasks |
| m24.2 | `nix run .#check-untested-exports` and `nix run .#check-coverage`                                            | 12  | m24.1          |
| m24.3 | `nix run .#check-duplication`, `#check-test-sleeps`, `#check-test-skips`, `#check-test-runtime`, `#erraudit` | 12  | m24.2          |
| m24.4 | `GT_LINT_MODULES="benchkit/v4 cmd/cqrs-bench/v4 stack/bench/v4" nix run .#lint-scope`                        | 12  | m24.3          |
| m24.5 | QW: `nix run .#verify-fast`                                                                                  | 12  | m24.4          |
| m24.6 | `TODO_LIST.md`: one pointer row to #190; drop the rows this plan closed                                      | 6   | m24.5          |
| m24.7 | One terse comment per issue (#190 to #204): what landed, what is deferred                                    | 6   | m24.6          |

### M25: owner ruling pack (3)

| ID    | Task                                                                                                                                                                         | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m25.1 | Add D50 to the TODO_LIST owner sheet: D50 a (PMU slice) and D50 b (agent default for "can we improve" prompts), each with options, recommendation, landing                   | 10  | —     |
| m25.2 | Record on #204 that question 1 is settled by the ratchet unless overruled: 112 symbols and 47 files leave no room for an exported type                                       | 8   | m25.1 |
| m25.3 | The owner answers; record each verdict with its date; the D50 b answer becomes one sentence in AGENTS.md; on a yes to D50 a, M19 starts, on a no, #196 closes as not planned | 12  | m25.2 |

### M26: consumer read-through and cut pass (3)

| ID    | Task                                                                                                                              | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m26.1 | Run memory, sqlite and pebble once; read each text report as a first-time reader; list every line that does not change a decision | 12  | m24.5 |
| m26.2 | Cut or merge what the list names; the three report tests stay green                                                               | 12  | m26.1 |
| m26.3 | Record the cuts in the plan revision log                                                                                          | 6   | m26.2 |

### M27: record the outcome (3)

| ID    | Task                                                                                                 | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------- | --- | ----- |
| m27.1 | Tick the children in #190; close what landed                                                         | 8   | m26.2 |
| m27.2 | Annotate this plan per section (DONE, DIFFERENT, NOT SHIPPED) as the planning-doc procedure requires | 12  | m27.1 |
| m27.3 | A status report in `docs/status/` with the capture table and the remaining tail                      | 10  | m27.2 |

---

## 5. Execution graph (mermaid)

```mermaid
flowchart TD
  subgraph T1["1 percent to 51 percent: the zero-code capture"]
    M01["M01 perf stat capture"]
  end
  subgraph T2["4 percent to 64 percent: the tool keeps the rusage"]
    M02["M02 rusage snapshot and fields"]
  end
  subgraph T3["20 percent to 80 percent: verdict, surfaces, evidence, inventory"]
    M03["M03 classify and Bound"]
    M04["M04 surfaces"]
    M07["M07 evidence table"]
    M10["M10 FEATURES, CHANGELOG, README"]
  end
  subgraph T4["Next 15 percent: honest for IO and GC"]
    M05["M05 GC CPU share"]
    M06["M06 proc self io"]
    M08["M08 verify five claims"]
    M09["M09 ADR"]
  end
  subgraph OWN["Owner ruling D50"]
    M25["M25 ruling pack"]
  end
  subgraph TAIL["Tail to 100 percent"]
    M11["M11 pressure stalls"]
    M12["M12 profile flags"]
    M13["M13 sweep saturation"]
    M14["M14 one quiet rule"]
    M15["M15 metric registry"]
    M16["M16 gate ratios"]
    M17["M17 calibration"]
    M18["M18 system backends"]
    M20["M20 per-phase verdicts"]
    M21["M21 soak drift"]
    M22["M22 skill recipe"]
    M23["M23 re-derive 2026-07-31"]
    M24["M24 close-out gates"]
    M26["M26 cut pass"]
    M27["M27 record outcome"]
  end
  subgraph GATED["Gated on D50 a"]
    M19["M19 cqrs-bench perf"]
  end
  M01 --> M02
  M01 --> M07
  M02 --> M03
  M03 --> M04
  M04 --> M07
  M07 --> M10
  M02 --> M05
  M02 --> M06
  M03 --> M06
  M06 --> M08
  M06 --> M11
  M07 --> M09
  M07 --> M17
  M08 --> M16
  M04 --> M13
  M03 --> M20
  M02 --> M15
  M02 --> M21
  M13 --> M23
  M10 --> M22
  M05 --> M24
  M09 --> M24
  M11 --> M24
  M12 --> M24
  M13 --> M24
  M14 --> M24
  M15 --> M24
  M16 --> M24
  M17 --> M24
  M18 --> M24
  M20 --> M24
  M21 --> M24
  M22 --> M24
  M23 --> M24
  M24 --> M26
  M26 --> M27
  M25 --> M19
  M19 --> M27
```

Reading order for a cold session: M01, then M02 to M04, then M07 and M10. That
chain needs no owner answer. M12, M14 and M18 are independent of the chain and
can run in parallel with it. Everything in the tail waits on M24 before it is
called done.

---

## 6. Errata (claims corrected by this plan's research)

| #  | Earlier claim                                                                                  | Correction                                                                                                                                                                            | Evidence                                                                           |
| -- | ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| E1 | Issue #199 and the 2026-12-09 status report: `FactoryFromSystem` has no caller in `cqrs-bench` | Wrong since 2026-11-26: the `system-memory` backend calls it. The remainder is eight backends without a system-backed sibling. #199 rewritten, the report annotated                   | `cmd/cqrs-bench/v4/backend_embedded.go:37-63`, `backend.go:45`, commit `0b4d58409` |
| E2 | AGENTS.md, audit summary of 2026-11-22: "`FactoryFromSystem` uncalled by cqrs-bench"           | Stale; annotated in place on 2026-12-09                                                                                                                                               | AGENTS.md, Deep-Dive Reports, first bullet                                         |
| E3 | Issue #197: the calibration gate asserts "load1 below 5"                                       | It asserts load1 and load5 below an absolute ceiling of 5 (v2 of 2026-09-13). #197 corrected                                                                                          | `scripts/calibration-gate.sh:9-17,39`                                              |
| E4 | Status report and #192: add a `Result.Usage` struct and an exported `Classify`                 | Not without raising a ratchet baseline: the package is at 112 of 112 symbols and 47 of 47 files. Flat fields, an unexported classifier, three mechanical moves (D1 to D5)             | `scripts/package-surface-baseline.txt:12`, `docs/api_surface.txt`                  |
| E5 | Status report: an exported `SaturationPoint`                                                   | Unexported, same reason (M13)                                                                                                                                                         | as E4                                                                              |
| E6 | Status report: per-phase snapshots edit `runner.go`                                            | `runner.go` is baselined at 478 lines and sits at 475; `phaseSteps` moves out first (M20)                                                                                             | `scripts/file-size-baseline.txt:24`                                                |
| E7 | Status report tasks 46 and 47: a `bench-bound.sh` wrapper and an off-CPU bpftrace script       | Superseded before they exist: M01 needs zero code, M02 to M04 put the numbers in the tool, `--trace` plus `go tool trace -pprof=` gives Go off-CPU stacks (M12). Not planned, see §10 | `go tool trace` help on go1.27.4                                                   |
| E8 | `TODO_LIST.md:1458`: the calibration gate asserts the 1-min load below 5                       | Stale wording; the script gates load1 and load5. M14 rewrites that row with the shared rule                                                                                           | as E3                                                                              |
| E9 | The 2026-12-09 status report called the proposal "API home undecided"                          | Decided by constraint, not preference: the ratchet leaves fields as the only zero-cost home. D50 lets the owner overrule at the price of a baseline re-pin                            | as E4                                                                              |

---

## 7. Verification protocol (definition of done per task)

Every task that touches Go:

1. Tests for the new behavior run green with `-race` in their own module
   (`cd benchkit/v4 && GOWORK=off go test ./... -count=1 -race`; same for
   `cmd/cqrs-bench/v4` and `stack/bench/v4`).
2. `nix run .#check-package-surface` still reports 112 and 47 for benchkit;
   `nix run .#check-file-size` is green (no file past its line in §1.4).
3. `nix run .#check-untested-exports` is green: every new exported field is
   named by a test.
4. The api golden is regenerated in the same edit
   (`cd cmd/api-stability/v4 && GOWORK=off go run . --update`); the expected
   diff is empty, because fields are not symbols. A non-empty diff means a
   symbol appeared: stop and re-read §1.4.
5. `GT_LINT_MODULES="<changed modules>" nix run .#lint-scope` is green.
6. A CHANGELOG `[Unreleased]` row cites the new `pkg.Symbol`
   (`bash scripts/check-changelog-symbols.sh`).
7. New tests use fixtures, never `t.Skip`, and never sleep
   (`#check-test-skips`, `#check-test-sleeps`).
8. Hand-commit at the phase boundary with a real message (owner ruling
   2026-11-03); intra-phase edits ride the daemon; `git add` names this plan's
   paths only.

Tasks that touch docs: `nix fmt` leaves the file unchanged,
`nix run .#check-md-go` passes, `bash scripts/check-readme-links.sh` passes,
doc-check reports zero warnings.

Tasks marked QW run inside `nix run .#quiet-window-run -- ...`; a run outside
a quiet window is recorded as "shape only".

Wave gate after M04: `nix run .#verify-fast` once, on a quiet machine.

---

## 8. Risks

| #   | Risk                                                                  | Handling                                                                                                                               |
| --- | --------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| R1  | A step adds a symbol or a file to benchkit and turns the ratchet red  | §1.4 limits are in every micro task; m24.1 is the explicit check                                                                       |
| R2  | The fleet consumer's `exhaustruct_v5` does cover `benchkit.Result`    | m02.1 reads its config first; if it does, the new fields move to `Environment` or that repo gets a one-line exclusion in the same wave |
| R3  | The daemon commits a half-finished move (m02.6, m02.7, m20.1)         | Each move is one micro task closed by a green test run; hand-commit right after                                                        |
| R4  | The concurrent session edits the same TODO_LIST rows                  | Re-View before each edit; the D50 number is re-checked at m25.1                                                                        |
| R5  | No quiet window for days (load 85 to 207 observed)                    | QW steps are isolated (m07.1, m08.4, m16.6, m17.2, m17.3, m23.1, m24.5); everything else proceeds; absolute numbers wait               |
| R6  | The text report change breaks a render test or a golden               | m04.7 runs them before anything else builds on the lines                                                                               |
| R7  | Provisional thresholds mislabel a real run                            | The report says "provisional" until M17; the ADR records the calibration date                                                          |
| R8  | The `runtime/metrics` poll changes the peak semantics                 | m05.4 compares the peak on both readers; the swap is one micro task and reverts alone                                                  |
| R9  | The registry refactor (M15) regresses a name                          | It runs last among code tasks, the three pins stay untouched, and it is one commit                                                     |
| R10 | `perf` is absent or denied on CI                                      | M19 is gated and fails soft; M08.3 records the fact before M19 starts                                                                  |
| R11 | cgo backends (duckdb) report a peak RSS that includes the native heap | That is the wanted number; one sentence in the README (m10.3) says so                                                                  |

---

## 9. Owner ruling pack (D50)

Each row: the question, the options, the recommendation, what it unlocks.

| # | Question                                                                                                                | Options                                                                                             | Recommendation                                                                                                                                                   | Unlocks                   |
| - | ----------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------- |
| a | Is PMU-level classification wanted? (#204 question 2)                                                                   | build `cqrs-bench perf` now; stay with CPU, off-CPU, memory pressure and I/O; decide after the tail | Stay without it for now. The honest verdict needs no PMU; reopen when a run is busy, shows no I/O and no lock evidence, and still scales badly                   | M19                       |
| b | For "Can we improve X?" prompts, does the agent implement the safe first slice or stop at a proposal? (#204 question 3) | implement; propose; measure first                                                                   | Measure first, then propose: the cheapest measurement that can prove the idea wrong (M01 here took 27 minutes and would have killed or confirmed the whole epic) | one sentence in AGENTS.md |

Settled by constraint unless overruled: #204 question 1 (where the verdict
lives). The ratchet leaves exported fields as the only zero-cost home.

---

## 10. Not planned in this plan (and what reopens it)

| Dropped task                                                   | Why                                                                                            | Reopens when                                                  |
| -------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ------------------------------------------------------------- |
| Scheduler-latency share from `/sched/latencies:seconds` (#193) | No decision consumes it; the share and the switches already say "waited"                       | A sweep is flat with a share under 0.8 and no I/O evidence    |
| cgroup v2 pressure and limit fields (#194)                     | No benchmark runs in a limited container today                                                 | The first containerized benchmark run                         |
| Allocation-bandwidth heuristic (#196)                          | A labeled guess beside measured numbers invites misreading                                     | Never on its own; the PMU slice answers the question properly |
| GNU time and likwid in the devShell (#202)                     | The rusage lands in the tool (M02); the host matrix names the one-off `nix shell` line instead | A likwid-only counter becomes necessary                       |
| `scripts/bench-bound.sh` wrapper (#202)                        | Superseded before it exists (E7)                                                               | Never                                                         |
| Off-CPU bpftrace script (#202)                                 | `--trace` plus `go tool trace -pprof=` covers Go (M12)                                         | A non-Go workload needs it                                    |
| Nightly resource-ratio history (#203)                          | No bound drift has been observed; the gate work (M16) comes first                              | Two releases after the tail, with one observed drift          |

---

## 11. Plan revision log

| Date             | Change                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-09 21:15 | v1: planned after the boundedness analysis and the 15 filed issues; 27 medium tasks, 150 micro tasks, 1,544 minutes; errata E1 to E9; D50 defined; eight tasks deliberately not planned                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| 2026-12-09 21:53 | v2: mechanical validation before execution. M02's nine micro tasks sum to 82 minutes, not 72 (the medium row and the total said 72 and 1,544; now 82 and 1,554); the fine list had 151 tasks against the 150 the heading claimed (m25.3 and m25.4 merge into one 12-minute task); the 20 percent tier is the six whole tasks M01, M02, M03, M04, M07 and M10, 358 minutes at 23.0 percent, which the v1 sentence described wrongly; M10 moves into its tier block so the table follows its own sort rule                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| 2026-12-10 21:45 | v3: execution deviations of the first three tiers (M01 to M08, M10, M12), recorded while they happened. (1) Four mechanical moves, not three: `benchtest.go` merged into `run.go`, the JSON field helpers moved to new `json_schema.go`, `MixedResult` moved to `phases_mixed.go`, and `manifest.go` merged into `artifacts.go`; the derived rates and the classifier live in a new `usage.go` instead of `runner_concurrent.go` (m03.1); benchkit stays at 47 production files and 112 exported symbols. (2) The `/proc/self/io` reader is `readProcIOFrom(path)` behind `readProcIO`, so the parser is tested on a fixture; the generic `readProcValues` of m06.1 was not built. (3) `classify` takes the load warning ratio and answers `inconclusive` when the host was oversubscribed at the start or the end of the run (`Environment.LoadAvg1End` is new), because a descheduled process looks like a waiting one. (4) The `io` verdict keys on storage bytes per event (1 KiB or more), not on write calls, because `fsync` is not a write call (m06.5). (5) Benchstat names: `voluntary_switches_per_op`, `involuntary_switches_per_op`, `write_syscalls_per_op` and `write_bytes_per_op` instead of `vol_switches/op`; the `go test -bench` unit is `B/peak-rss` instead of `peak-rss-bytes` (m02.9, m04.3). (6) The text report prints four resource lines, not five: the CPU line carries both shares, then follow `RSS:` (resident peak and major faults on one line), `Csw:` and `Bound:` (m04.1). (7) The heap poll body moved into `(*resourceSampler).sample()` so the peak logic is tested per tick (m05.3). (8) Not planned, found by m08.4: `benchstatValue` in `artifacts.go` keeps the decimals of shares and ratios in benchstat rows; before, every row printed with `%.0f` and `cpu_share` read `1` or `0`. (9) Not planned, found by a test added for m04.6: a failed comparison row collapses its error onto one line in the text table and in the markdown table. (10) m05.2's invariant reads "GC CPU time at least the stop-the-world pause time"; the planned wording compared a share of CPU time with a share of wall time. (11) m07.1 and m08.4 ran outside a quiet window (host load 16 to 135 on 32 CPUs for two days): shape only, thresholds unchanged; the quiet-window reruns stay open and M16 and M17 wait for them |
