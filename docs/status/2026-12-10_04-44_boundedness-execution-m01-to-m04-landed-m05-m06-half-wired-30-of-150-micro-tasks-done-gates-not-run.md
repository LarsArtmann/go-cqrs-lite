# Status 2026-12-10 04:44: boundedness plan validated, execution at M04, 30 of 150 micro tasks done, gates not run

> **Scope line.** This report covers ONE session: the boundedness epic (#190 to #204), from
> the plan file to the execution state at report time. It is not a project status.
>
> **Verified here (fresh commands, this session):**
>
> - `date` at report time: 2026-12-10 04:44:01 CET. HEAD `03b7a860c` (master; the code it describes
>   is `86987f28f`, the commit before it, which only adds this report), working tree clean, 5 commits
>   ahead and 0 behind `origin/master` (no fetch since 2026-12-09 22:35).
> - `benchkit/v4` at HEAD: `gofmt -l .` empty; `GOWORK=off go build ./... && go vet ./...`
>   silent; `GOWORK=off go test -run` over 15 patterns (the new usage, verdict, snapshot and
>   report tests plus JSON schema, metric names, CPU consistency, RunSuiteRepeated, the
>   comparison and markdown tables) prints `ok` in 5.3 s; `GOOS=windows GOARCH=amd64
>   CGO_ENABLED=0 go vet .` silent. Log: `build/status-verify-benchkit.log` (gitignored).
> - `bash scripts/check-file-size.sh`: "no new offenders, no growth". Production files in
>   `benchkit/v4`: 47 by `ls *.go | grep -vc _test.go`.
> - `stack/bench/v4`: `go test ./stack/bench/v4/ -run TestRunSuite_ReportsUsageMetrics -count=1`
>   in workspace mode prints PASS.
> - Baseline before any edit: the full benchkit suite, run twice from one frozen test binary.
>   Run 1 FAILED (`TestCompare_ThreeBackends`, 150 s context deadline, load average 106 to 143
>   on 32 cores). Run 2 exited 0. Log: `build/benchkit-baseline-full.log` (gitignored).
> - Plan validation: `python3 build/validate_plan.py` reports 27 medium tasks, 150 micro tasks,
>   1,554 minutes, every micro task at most 12 minutes, every dependency resolvable. The mermaid
>   graph renders (`mmdc`, 244 KB SVG).
> - Two scratch probes exist only in the gitignored `build/` tree:
>   `build/bound-capture.txt` (M01) and `build/proc-io-probe.txt` (m06.4).
>
> **NOT verified here:**
>
> - Lint. No linter ran on any changed file.
> - The package-surface gate command. Only the file count was measured (47); the symbol count
>   (112) was not re-measured.
> - The full benchkit suite after the edits, race runs, the `cqrs-bench` test suite, and the
>   `stack/bench` suite beyond one test.
> - api golden, doc-check, md-go, changelog-symbols, untested-exports, coverage, duplication,
>   test-sleep, test-skip, erraudit gates.
> - The M12 change (`cqrs-bench` profile flags, commit `c63a722a8`) was verified only by its
>   worker: five tests matching `Profil` passed under `GOWORK=off` in `cmd/cqrs-bench/v4`. The
>   manager did not re-run them.
> - Any absolute number. The host load was 100 to 160 on 32 cores for most of the session
>   (21 at report time), so every measurement is shape only.
> - darwin. Only the Windows cross-vet ran.

---

## a) FULLY DONE

| # | What                                                                                                                                                                                                                                                                                                                                                                                                                                              | Evidence                                                          | Scope                                                                                                                 |
| - | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| 1 | Plan v2: mechanical validation fixed four defects of v1 (M02 sums to 82 min, not 72; total 1,554 min, not 1,544; 151 micro tasks merged to 150; the 20 percent tier sentence was wrong)                                                                                                                                                                                                                                                           | validator output; plan revision log v2                            | `docs/planning/2026-12-09_21-15_SUPERB-benchkit-boundedness-evidence-pareto-plan.md`, pushed to origin at `7137e189f` |
| 2 | M01 zero-code capture: memory 346 percent on-CPU (multi-threaded runtime), sqlite 68, pebble 34, under load 103 to 159. The three backends separate, so the epic is a go                                                                                                                                                                                                                                                                          | `build/bound-capture.txt` (gitignored)                            | `cmd/cqrs-bench` binary in `build/`                                                                                   |
| 3 | M02 (8 of 9 micro tasks): `usageSnapshot` in `cpu_unix.go` and its `cpu_other.go` stub; `deriveUsage`, `countUp`, `clamp01`, `perOp` in new `usage.go`; runner rewired to snapshot at the start and the end of the timed region; `cpuTime` and `cpuTimeProc` deleted; seven fields on `Result`; seven JSON keys; six benchstat rows; `usage_test.go` and `usage_unix_test.go` (the Linux maxrss unit is pinned against `/proc/self/status` VmHWM) | targeted tests `ok`; Windows vet silent                           | `benchkit/v4`                                                                                                         |
| 4 | M02 room: four mechanical moves instead of the planned three. `benchtest.go` merged into `run.go`, JSON field helpers split into `json_schema.go`, `MixedResult` moved to `phases_mixed.go`, `manifest.go` merged into `artifacts.go`. File count 47, unchanged                                                                                                                                                                                   | file-size gate green                                              | `benchkit/v4`                                                                                                         |
| 5 | M03 (6 of 6): unexported `classify` with five values and provisional thresholds, `Result.Bound` assigned last in `finalizeResult`, 13-row table, host-load, configured-line, zero-GOMAXPROCS and documented-values tests, plus a real-run test                                                                                                                                                                                                    | `TestClassify`, `TestBoundValues`, `TestRun_SetsBound` pass       | `benchkit/v4`                                                                                                         |
| 6 | M04 (5 of 8): text report prints `CPU: ... (NN% on-CPU, NN% sys)`, `RSS:`, `Csw:` and `Bound:`; `reportSuiteResult` reports `cpu-share`, `sys-share`, `B/peak-rss`; comparison and markdown tables carry `OnCPU` and `Bound`; tests for the report lines and the `go test -bench` line                                                                                                                                                            | `TestPrintReport_*` pass; stack/bench test PASS in workspace mode | `benchkit/v4`, `stack/bench/v4`                                                                                       |
| 7 | One pre-existing bug fixed in a line this work touched: the markdown FAILED row had no trailing newline and glued the next backend onto its line                                                                                                                                                                                                                                                                                                  | `TestPrintMarkdown` passes; no dedicated test yet                 | `benchkit/v4/report_comparison.go`                                                                                    |
| 8 | m06.4 probe: a 4 KiB write moves `wchar` and `syscw`; fsync moves only `write_bytes` (32 KiB); 50 write-plus-fsync rounds spent 923 ms in Sync against `syscw` +50 and `write_bytes` +1.86 MB. An fsync-bound wait is invisible in the write-call count                                                                                                                                                                                           | `build/proc-io-probe.txt` (gitignored)                            | `build/procio/main.go`                                                                                                |
| 9 | m08.1 and m08.2 in part: `ru_maxrss` is KiB on this Linux (pinned by test); this AMD host has no Intel topdown group but has `stalled-cycles-frontend`, `backend_cycles_idle`, `cache-misses`                                                                                                                                                                                                                                                     | `perf list` output read at 04:2x                                  | host facts for the capability matrix                                                                                  |

Process facts: 35 workers dispatched, all 35 reported, about 1.24 US dollars in total, every brief
one item with one verification command and a 5-line report.

## b) PARTIALLY DONE

| # | What works now                                                                                                                                                                                                                                                                                 | What remains open                                                                                                                                                                                                                                                                                 | Blocker                                  | Effort |
| - | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------- | ------ |
| 1 | M05 GC CPU share: `gcCPUSeconds` and `heapObjectsBytes` readers exist; the 100 ms heap poll no longer calls `ReadMemStats` (it stopped the world at `src/runtime/mstats.go:358`); `Result.GCCPUShare`, its JSON key and benchstat row exist; `usage.go` derives the share                      | `cpu_unix.go` does not fill `gcCPUNS` yet, so the share is always 0 today; test "GC share is at least the stop-the-world share" (m05.2); sampler peak test and the doc of the two end-of-run `ReadMemStats` calls (m05.4)                                                                         | none                                     | S      |
| 2 | M06 `/proc/self/io`: `readProcIO` and `parseProcIO` exist in `usage.go`; `WriteSyscalls` and `WriteBytes` on `Result` with keys and benchstat rows; `classify` has its `io` branch, resting on storage bytes per event (1 KiB per event, provisional), not on calls per event as the plan said | `cpu_unix.go` does not call `readProcIO` yet, so `io` can never fire and the three JSON fields are always 0; fixture tests for the parser (m06.3); `io` rows in the classify table (m06.5); the fsync hole in `doc.go` and the README (m06.6); `deriveWaitSignals` and `parseProcIO` have no test | none (the rewrite landed as `86987f28f`) | S      |
| 3 | M12 code landed: `run` accepts `--blockprofile`, `--mutexprofile` and `--trace`; `startProfiling` takes a `profileTargets` struct, starts the trace first and stops it last (`profiling.go`, 159 lines); the two call sites in `profiling_test.go` follow                                      | no test covers the three new profiles (m12.3); the flag tables at `cmd/cqrs-bench/v4/README.md:53` and `FEATURES.md:644` still list only the two old flags (m12.4); the manual `go tool trace` check (m12.5)                                                                                      | none                                     | S      |
| 4 | m02.9: the benchstat rows exist                                                                                                                                                                                                                                                                | the package-surface gate command was not run; 112 symbols is an expectation, not a measurement                                                                                                                                                                                                    | none                                     | S      |
| 5 | The plan file is validated and pushed                                                                                                                                                                                                                                                          | its text now differs from the code in seven places (see e1) and has no v3 revision row                                                                                                                                                                                                            | none                                     | S      |

## c) NOT STARTED

117 of 150 micro tasks. By medium task:

| Task                                                  | State       | Note                                                                                                                                                                 |
| ----------------------------------------------------- | ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| m02.1                                                 | not started | the fleet check (does `exhaustruct_v5` in `~/projects/file-and-image-renamer` cover `benchkit.Result`?) was skipped by the manager; risk R2 of the plan is unchecked |
| m04.6, m04.7, m04.8                                   | not started | evidence-columns test for `OnCPU` and `Bound`, `cqrs-bench` render tests, race runs                                                                                  |
| M07                                                   | not started | capture doc in `docs/benchmarks/`, first threshold check; needs the new build in workspace mode                                                                      |
| M08 (rest)                                            | not started | darwin citation, CI PMU, ratio stability run, host matrix, tick #191                                                                                                 |
| M09                                                   | not started | the ADR                                                                                                                                                              |
| M10                                                   | not started | FEATURES, CHANGELOG, README, api golden, doc-check                                                                                                                   |
| M11, M13, M14, M15, M16, M17, M18, M20, M21, M22, M23 | not started | the tail                                                                                                                                                             |
| M19                                                   | not started | gated on D50 a                                                                                                                                                       |
| M24, M25, M26, M27                                    | not started | close-out gates, owner pack, cut pass, record the outcome                                                                                                            |

## d) TOTALLY FUCKED UP

Nothing is broken as far as the commands in the scope line reach. The items below are the
honest damage report.

| # | What                                                                                                                                                                                                                                                                                                                           | Severity                                                        | Root cause                                                                                                               | Mitigation                                                        |
| - | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------- |
| 1 | **The feature is invisible to every consumer.** `cmd/cqrs-bench/v4` and `stack/bench/v4` pin `benchkit/v4 v4.7.0` with no replace. Under `GOWORK=off` they compile the published benchkit. Until benchkit is tagged and the pins are swept, `cqrs-bench run` prints the old report. The plan has no task for that release wave | high (the deliverable does not reach the user)                  | the plan was written against the working tree and never asked how a consumer receives a library change                   | add a tag wave plus pin sweep to the plan; see question 3         |
| 2 | **Half-landed fields.** `writeBytes`, `writeSyscalls` and `gcCpuShare` are in the JSON schema and always 0 until `cpu_unix.go` fills them                                                                                                                                                                                      | medium (ghost fields if the work stopped here)                  | the model landed in parallel with its reader                                                                             | the fill is a 10-line item, ready to dispatch                     |
| 3 | **No authored commit, nothing pushed since the plan.** All executed work sits in `chore: auto-commit` commits of the daemon; 4 commits are local only                                                                                                                                                                          | medium                                                          | the daemon commits faster than a phase boundary comes; the manager chose not to push a half-phase tree with lint not run | authored commit and push after lint and docs                      |
| 4 | **Unrecorded deviations.** The plan still says three file moves, `vol_switches/op`, `peak-rss-bytes`, five report lines and an `io` rule on write calls. The code has four moves, `voluntary_switches_per_op`, `B/peak-rss`, four report lines and an `io` rule on storage bytes                                               | medium (the plan misleads its next reader)                      | execution outran the revision log                                                                                        | one v3 row and per-section annotations (m27.2)                    |
| 5 | **`runner.go` sits exactly at its ratchet cap** (478 of 478) and `result.go` has 6 lines of room (344 of 350)                                                                                                                                                                                                                  | medium (the next field or the next runner line breaks the gate) | the rewiring cost one line more than planned                                                                             | move `phaseSteps` out now (m20.1) instead of late                 |
| 6 | **One existing test failed before anyone edited anything.** `TestCompare_ThreeBackends` hit its 150 s context deadline under load; the same binary passed on the second run                                                                                                                                                    | low (a load flake, not a regression)                            | a shared host at 3 to 5 times its CPU count                                                                              | the quiet-window tooling; do not read one red run as a regression |
| 7 | **The two evidence files are gitignored.** The M01 capture and the fsync probe exist only under `build/` on this machine                                                                                                                                                                                                       | low (evidence can be lost)                                      | scratch by design                                                                                                        | copy both into the committed capture doc (M07)                    |

## e) WHAT WE SHOULD IMPROVE

### What I forgot

1. **m02.1.** I reasoned about the one fleet consumer that builds a `benchkit.Result` literal
   and never ran the check. It is a 5-minute read of one `.golangci.yml`.
2. **The GOWORK decision table.** I briefed the `stack/bench` test with `GOWORK=off`, which
   compiles the published pin; the worker reported a false failure. Workspace mode from the
   repository root passed. Every brief for a consumer module must carry the mode explicitly.
3. **The revision log.** Deviations happened and were not written down as they happened.
4. **The release path.** Nobody asked how `cqrs-bench` gets the new benchkit.

### What I could have done better

1. **Plan arithmetic.** v1 shipped with a wrong task sum, a wrong total and a wrong tier
   sentence. The validator caught all of it before execution; it should exist before the first
   draft, not after.
2. **My own test expectation was wrong once.** I pinned "unknown CPU count treats any load as
   busy"; the product treats an unknown count as one CPU, which is right. A worker found it,
   the test was corrected. A spec written in prose needs a table checked against the code.
3. **Brief hygiene.** Several briefs carried a wrong expected line count (workers flagged each),
   and one brief had a confusing passage that I had to verify by hand.
4. **Report lines.** The plan said five lines; four carry the same information. Decide the
   surface in the design step and write the plan from it.
5. **Parallel model and reader.** I dispatched the `usage.go` model before `cpu_unix.go` could
   fill it, which is item d2. Order additions so a field never exists without its filler, or
   land both in one item.
6. **Lint last.** Twelve files changed and no linter has seen them. Lint per item is cheaper
   than lint per phase.

### What to improve next

1. A short brief template with fixed lines: file, GOWORK mode, verification command, report
   format. It removes the mode mistake and the count slips.
2. A 20-line pre-flight checklist for a plan: arithmetic validated, consumer module modes named,
   release path named, evidence files committed somewhere.
3. Run `nix run .#lint-scope` and the package-surface gate after every medium task, not once
   at the end.
4. Write the revision-log row in the same minute as the deviation.

## f) Up to 50 things to get done next

Ranked: finish and prove what is on disk first, then the rest of the chain, then the tail.

| #  | Task                                                                                                                                                                                                                                              | Impact   | Effort | Category      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- |
| 1  | Fill `usageSnapshot()` in `cpu_unix.go` with the `/proc/self/io` counters and the GC CPU time                                                                                                                                                     | Critical | S      | Feature       |
| 2  | Tests: `parseProcIO` fixture and missing file, `io` rows in the classify table, GC share at least the stop-the-world share, sampler peak test, doc of the two end-of-run `ReadMemStats` calls                                                     | Critical | S      | Quality       |
| 3  | m02.1: read `~/projects/file-and-image-renamer/.golangci.yml` and confirm `exhaustruct_v5` does not cover `benchkit.Result`                                                                                                                       | Critical | S      | Quality       |
| 4  | `GT_LINT_MODULES="benchkit/v4 cmd/cqrs-bench/v4 stack/bench/v4" nix run .#lint-scope`; fix every finding                                                                                                                                          | Critical | M      | Quality       |
| 5  | `nix run .#check-package-surface` (expect 112 and 47) and `cd cmd/api-stability/v4 && GOWORK=off go run . --update` (expect an empty diff)                                                                                                        | Critical | S      | Quality       |
| 6  | m04.6: extend `TestPrintComparison_EvidenceColumns` with `OnCPU` and `Bound`; a test for the markdown columns and the FAILED-row newline                                                                                                          | High     | S      | Quality       |
| 7  | m04.7: `cqrs-bench` render and compare tests in workspace mode; update goldens for the new lines only                                                                                                                                             | High     | M      | Quality       |
| 8  | m04.8: `-race` test runs for benchkit, `cqrs-bench` (workspace mode) and `stack/bench`                                                                                                                                                            | High     | M      | Quality       |
| 9  | Finish M12: a test for the three new profiles (m12.3), the flag tables in the `cqrs-bench` README and in FEATURES (m12.4), the `go tool trace` check (m12.5)                                                                                      | High     | S      | Feature       |
| 10 | m06.6: the fsync hole in `doc.go` (two sentences) and the same paragraph in `benchkit/README.md`                                                                                                                                                  | High     | S      | Documentation |
| 11 | Plan v3: revision row and per-section notes for the seven deviations (four moves, `usage.go`, metric and unit names, four report lines, `io` on storage bytes, CPU window over the timed region only, `perOp` location)                           | High     | S      | Documentation |
| 12 | CHANGELOG `[Unreleased]` rows for slices 1 to 4, citing `pkg.Symbol`s, with the CPU window note (`cpu` now excludes warmup and the two forced GCs)                                                                                                | High     | S      | Documentation |
| 13 | FEATURES rows for every new field and metric; `benchkit/README.md` Resources section and metric list; sample tables in `doc.go`, ADR-0090 and ROADMAP                                                                                             | High     | M      | Documentation |
| 14 | Authored commit at the phase boundary with a detailed message, then push (4 daemon commits are local only)                                                                                                                                        | Critical | S      | Cleanup       |
| 15 | M07: build the CLI in workspace mode, capture memory, sqlite and pebble, write `docs/benchmarks/2026-12-10_boundedness-capture.md` with the M01 and probe evidence copied in, link it from `docs/benchmarks/README.md`, check the thresholds once | High     | M      | Documentation |
| 16 | Run `#check-untested-exports`, `#check-coverage`, `#check-duplication`, `#check-test-sleeps`, `#check-test-skips`, `#erraudit`, `#check-md-go` over the changed modules                                                                           | High     | M      | Quality       |
| 17 | M25: D50 a and D50 b in the TODO_LIST owner sheet; one comment on #204                                                                                                                                                                            | Medium   | S      | Documentation |
| 18 | M08 rest: darwin `ru_maxrss` citation, the AMD capability line, CI PMU (unknown until measured), ratio CoV run in a quiet window, host matrix in `docs/benchmarks/README.md`, tick #191                                                           | Medium   | M      | Documentation |
| 19 | M09: ADR "benchkit says what a run was bound by", index row, numbering and md-go gates                                                                                                                                                            | Medium   | M      | Documentation |
| 20 | M20.1 now, not late: move `phaseSteps()` from `runner.go` to `phases.go` to regain ratchet room                                                                                                                                                   | Medium   | S      | Cleanup       |
| 21 | One progress comment on #190: 30 of 150 micro tasks done, what landed, what is half wired                                                                                                                                                         | Medium   | S      | Documentation |
| 22 | M11: pressure-stall deltas on `Environment`, `memoryPressure` from a real stall (5 steps)                                                                                                                                                         | Medium   | M      | Feature       |
| 23 | M13: sweep columns and the saturation line (6 steps)                                                                                                                                                                                              | Medium   | L      | Feature       |
| 24 | M14: one quiet-machine rule for benchkit and both gate scripts, as a behavior-preserving shared env file plus a pin test (7 steps)                                                                                                                | Medium   | L      | Cleanup       |
| 25 | M15: one metric registry behind the five surfaces (6 steps)                                                                                                                                                                                       | Medium   | L      | Cleanup       |
| 26 | M16: gate stable resource ratios and a bound-drift report (6 steps)                                                                                                                                                                               | Medium   | L      | Feature       |
| 27 | M17: calibration campaign in quiet windows; set the thresholds; annotate the 2026-09-19 variation doc (6 steps)                                                                                                                                   | Medium   | M      | Documentation |
| 28 | M18: `system-sqlite` with a parity run, then the other system-backed backends (7 steps)                                                                                                                                                           | Medium   | L      | Feature       |
| 29 | M20 rest: per-phase snapshots and verdict map (6 steps)                                                                                                                                                                                           | Medium   | L      | Feature       |
| 30 | M21: soak capacity drift, peak RSS and major faults per iteration (4 steps)                                                                                                                                                                       | Medium   | M      | Feature       |
| 31 | M22: skill recipe, FAQ entry, benchmarks README (5 steps)                                                                                                                                                                                         | Medium   | M      | Documentation |
| 32 | M23: re-derive the 2026-07-31 concurrency conclusion with the saturation line (4 steps)                                                                                                                                                           | Low      | M      | Documentation |
| 33 | M19: `cqrs-bench perf`, fail soft, using the generic `cache-misses` event on AMD hosts (6 steps; gated on D50 a)                                                                                                                                  | Low      | L      | Feature       |
| 34 | M24: close-out gates, lint scope, `verify-fast`, TODO_LIST pointer row, one comment per issue (7 steps)                                                                                                                                           | High     | M      | Quality       |
| 35 | M26: read the three reports as a first-time reader and cut every line that changes no decision (3 steps)                                                                                                                                          | Medium   | S      | Cleanup       |
| 36 | M27: tick the children of #190, annotate the plan per section, write the closing status report (3 steps)                                                                                                                                          | Medium   | S      | Documentation |
| 37 | Tag wave: benchkit, then `cqrs-bench`, `stack/bench` and the other consumers by pin sweep, with a per-module test run before each tag (not in the plan)                                                                                           | Critical | M      | Cleanup       |
| 38 | Decide whether soak mode (`--soak`) shares the runner path, so the usage fields are derived there too (feeds M21)                                                                                                                                 | Medium   | S      | Bug           |
| 39 | Confirm the bench gate is untouched: `benchmarks/latency-ceilings.txt`, `NOISE_HEADLINE`, `THRESHOLD`                                                                                                                                             | Medium   | S      | Quality       |
| 40 | A `usage_unix_test.go` case for the `/proc/self/io` reader on Linux (`ioOK` true)                                                                                                                                                                 | Medium   | S      | Quality       |
| 41 | Re-read the three new doc comments in `result.go` against what the numbers really measure (`SysShare` is kernel time, not only syscalls)                                                                                                          | Low      | S      | Documentation |
| 42 | Brief template with the GOWORK line (see e)                                                                                                                                                                                                       | Medium   | S      | Cleanup       |
| 43 | Ask for one quiet window and re-run M01 with the new build; the present capture is shape only                                                                                                                                                     | Low      | M      | Documentation |
| 44 | Decide on spending one CI run to learn whether the GitHub runner allows `perf stat` (m08.3)                                                                                                                                                       | Low      | S      | Documentation |
| 45 | Delete the scratch directories `build/procio/` and `build/bound-*` once the evidence is in the committed capture doc                                                                                                                              | Low      | S      | Cleanup       |
| 46 | Restart gopls in any session that reports "duplicate declarations" in `benchtest.go`: the file is gone, the LSP cache is stale                                                                                                                    | Low      | S      | Cleanup       |
| 47 | Re-validate the plan after the v3 revision (`python3 build/validate_plan.py` still passes)                                                                                                                                                        | Low      | S      | Documentation |
| 48 | After the tag wave: read one `cqrs-bench run --backend memory` text report and one JSON file as the consumer, end to end                                                                                                                          | High     | S      | Quality       |
| 49 | Harvest this section into TODO_LIST.md (one pointer row to #190 and the plan) so it does not die in this file                                                                                                                                     | Medium   | S      | Documentation |
| 50 | Write down in `docs/agents/gowork-modes.md` one example of a consumer-module test that needs workspace mode (the stack/bench lesson) if no such example exists                                                                                    | Low      | S      | Documentation |

## g) Questions I cannot answer myself

1. **D50 a.** Is the PMU slice (M19, `cqrs-bench perf`) wanted now? "Execute it all" reads
   as yes; the plan gated it on your answer and recommends staying without it until a run is
   busy, shows no I/O and no lock evidence, and still scales badly.
2. **D50 b.** For "Can we improve X?" prompts, should the agent implement the safe first slice,
   stop at a proposal, or measure first and then propose? My recommendation is measure first;
   this session is the evidence (M01 took 27 minutes and confirmed the whole epic). The answer
   becomes one sentence in AGENTS.md.
3. **Release scope.** Is a tag wave with a pin sweep (benchkit, then its consumers) part of
   "execute it all", or does the release stay a separate commission? Without it, `cqrs-bench`
   keeps printing the old report whatever this plan lands. Related: may master be pushed at
   phase boundaries while the plan is half executed, or only at the end?
