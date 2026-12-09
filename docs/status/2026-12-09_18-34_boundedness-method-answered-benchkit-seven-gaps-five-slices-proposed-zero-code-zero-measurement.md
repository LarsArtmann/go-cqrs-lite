# Status 2026-12-09 18:34: boundedness method answered, benchkit gap list and five slices proposed; zero code, zero measurement

**Scope.** Session type: read-only analysis (two chat questions about boundedness and the benchmark tooling). No code changed, nothing built, nothing measured. This report describes `0a27ba075` (`git rev-parse --short HEAD` at report time; tree clean, `git status --short | wc -l` = 0 before this file existed).

**Verified here** (each by a command or a file read in this session):

- Code read, not run: `benchkit/v4/{cpu_unix,cpu_other,metrics,runner_concurrent,result,environment,env_linux,benchtest}.go`, `benchkit/v4/runner.go:80-145`, `benchkit/v4/report.go:60-95,290-335`, `benchkit/v4/artifacts.go:90-175`, `benchkit/v4/sweep.go:1-257`, `cmd/cqrs-bench/v4/flags.go:53-54`, `scripts/benchmark-regression.sh:1-60`, `docs/adr/0090-benchkit-evidence-metrics.md:1-70`, `FEATURES.md:535-660`, `TODO_LIST.md:2207-2300`, `.agents/skills/go-cqrs-lite/SKILL.md`.
- Toolchain facts, grepped in `$(go env GOROOT)` = go1.27.4 after `source scripts/go-env.sh`: `syscall.Rusage` fields (`src/syscall/ztypes_linux_amd64.go:73-90`, `ztypes_darwin_amd64.go:37-54`), `runtime/metrics` keys (`src/runtime/metrics/description.go:108,157,168,295,363,431,472,507`), `ReadMemStats` stops the world (`src/runtime/mstats.go:358`), `testing.B.Loop` (`src/testing/benchmark.go:502`).
- `go tool trace` help: `-pprof` types `net`, `sync`, `syscall`, `sched`. `go help testflag`: `-benchmem`, `-blockprofile`, `-blockprofilerate`, `-cpuprofile`, `-memprofile`, `-memprofilerate`, `-mutexprofile`, `-mutexprofilefraction`, `-trace`.
- Host probes: `which` found `perf`, `strace`, `bpftrace`, `benchstat`; absent were `/usr/bin/time`, `likwid-perfctr`, `pcm-memory`, `hyperfine`, `offcputime-bpfcc`. `cat /proc/loadavg` gave `85.30 107.33 120.53` on 32 cores. `ls /proc/pressure` gave `cpu io irq memory`.
- Report-time probes: `sysctl -n kernel.perf_event_paranoid` = `2`; `lscpu` reported `AMD RYZEN AI MAX+ 395`; `perf stat -M TopdownL1 -- true` answered `Cannot find metric or group 'TopdownL1'`; `perf stat -e cycles,instructions -- true` exited without error (only the output tail was captured, the counts were not read); `cat /proc/self/io` showed `rchar wchar syscr syscw read_bytes write_bytes cancelled_write_bytes`; `man 2 getrusage` printed nothing.

**NOT verified here:**

- Nothing was built, tested or benchmarked. Load was 85 on 32 cores; the repo's own gate (`benchmark-regression.sh --max-load`, default = CPU count) would refuse, and any number would describe the compile storm.
- The proposal's core hypothesis is untested: that rusage and `/proc/self/io` deltas sort our backends (memory, sqlite, pebble) into distinct bound classes.
- Remembered, not run: the Maxrss unit (KiB on Linux, bytes on darwin); `perf stat -d`; `pprof -sample_index=alloc_space`; `strace -c -w`; `GOMEMLIMIT`; `GOGC=off`; fsync waits not being attributed in `/proc/self/io`; accuracy of `Rusage.Inblock/Oublock` for `RUSAGE_SELF`; frame pointers being on by default in Go binaries.
- Not looked at: an AMD equivalent of TopdownL1 (`perf list` not run), PMU access on CI runners, whether `references/recipes.md` already carries a performance recipe, whether `benchkit_test.go` (2,274 lines) is in scope of the file-size gate (it is not in `scripts/file-size-baseline.txt`), anything outside benchkit, cqrs-bench and the benchmark gate.

## TL;DR

- Two questions answered in chat; this report is the first durable artifact of the session.
- benchkit measures latency well and cannot answer "what is this bound by?": seven gaps, each with a file:line.
- Five ranked improvement slices proposed; none implemented; nothing measured.
- One recipe I gave is wrong for this machine (`perf stat -M TopdownL1` fails on this AMD host) and two claims were stated without a source.
- Section (f) lists 50 next tasks (20 core, 30 later or brainstorm); section (g) asks three questions.
- Nothing from (f) is in `TODO_LIST.md` yet (instruction: wait).

## Self-review

### What did you forget?

1. To run what I recommend. My first answer named `perf stat -M TopdownL1`, `likwid-perfctr` and `pcm-memory` as the standard recipe. `TopdownL1` does not exist on this AMD host and three of the named tools are not installed. I checked tool availability only in the second turn and the TopdownL1 failure only at report time.
2. To label unverified claims. I wrote "Maxrss is KiB on Linux and bytes on darwin" as fact after my own grep for a source came back empty. The heading "Checked against the local go1.27.4 toolchain" covered about half of that table.
3. A design caveat I had worked out and then dropped from the answer: fsync wait time is not attributed in `/proc/self/io`, so slice 3 can report zero I/O bytes for exactly the fsync-heavy phase where the verdict matters.
4. To persist anything. Both answers exist only in chat until this report.
5. To write the data model as a type. The `Result.Usage` proposal is prose, not reviewable code.
6. Harvest. Section (f) is not in `TODO_LIST.md`.

### What could you have done better?

1. One real measurement instead of zero. A single `cqrs-bench run` for the memory and the sqlite backend, wrapped in rusage and `/proc/self/io` capture, would have turned seven plausible gaps into demonstrated ones. I declined because of the load, which protects latency numbers but is not needed for signal shape. A tiny profile labeled "shape only, not decision-grade" was available.
2. Host-first recipes: check the CPU vendor and the installed tools before recommending a command.
3. One blocking question earlier. I ended with a recommendation that still needs the owner's API decision (question 1 in section (g)); asking it first would have saved a round trip.
4. Shorter answers with the verdict in the first line.
5. Checking the skill references for an existing performance recipe before proposing a new one.

### What can you still improve (in your own behavior)?

1. Verify, then say: every tool flag in an answer is either executed once on this host or labeled "not run here".
2. For "Can we improve X?" prompts, state the ambiguity in one line and default to the step that produces evidence without touching API.
3. Persist findings to the repo in the same turn (TODO rows or a report), never chat only.
4. Carry the verified-versus-remembered split from this scope line into every answer.
5. Write proposed data models as Go type sketches inside a doc.

### Did you lie?

No deliberate lie. Three overclaims, all listed under (d): a recipe that fails on this host, an unsourced unit claim, and a verification heading that covered half its table.

### Tests, removals, scope

No tests written (no code). Nothing removed. Scope stayed inside the two questions; no scope creep into the repo.

## a) FULLY DONE

Nothing in the repo was changed by the analysis, so "done" here means analysis deliverables and this report.

| Item                                                                                  | Evidence                                                        | Scope                              |
| ------------------------------------------------------------------------------------- | --------------------------------------------------------------- | ---------------------------------- |
| Boundedness method answered (wall time split, signal table, perturbation test, traps) | Chat answer 1; restated in Appendix A so it survives the chat   | Conversation only                  |
| Go-specific tool table                                                                | Chat answer 2; restated in Appendix B with a checked column     | Conversation only                  |
| benchkit and cqrs-bench gap analysis, seven gaps                                      | Each gap read in source with line numbers; table in section (e) | `benchkit/v4`, `cmd/cqrs-bench/v4` |
| Five ranked improvement slices with honesty limits                                    | Chat answer 2; table in section (e)                             | Proposal only                      |
| Tool-claim verification set                                                           | Scope line above lists every command                            | Host and go1.27.4                  |
| Host tooling inventory                                                                | `which` probe, listed in the scope line                         | This machine                       |
| This report plus its row in the live-reports index                                    | `docs/status/README.md`, new first row                          | Docs                               |

## b) PARTIALLY DONE

| Item                             | Works now                                                                             | Still open                                                                                                       | Blocker             | Effort                          |
| -------------------------------- | ------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ------------------- | ------------------------------- |
| Go tool table                    | 8 rows; trace types, `go test` flags, metrics keys, `b.Loop` checked                  | Rows for `perf stat -d`, `pprof -sample_index`, `strace -c -w`, `GOMEMLIMIT`, `GOGC=off` are remembered, not run | None                | S                               |
| benchkit boundedness proposal    | Seven gaps with file:line; five slices ranked                                         | No Go type sketch, no ADR, no decision on where the verdict lives (question 1)                                   | Owner decision      | M for ADR and types, L for code |
| PMU viability on this host       | `perf_event_paranoid` = 2; basic counters open without error; TopdownL1 absent on AMD | Counts were not read; no AMD metric group searched; CI runners unknown                                           | None                | S                               |
| Generic recipes versus this host | `perf`, `strace`, `bpftrace`, `benchstat` present                                     | Three recommended tools absent; off-CPU recipe needs a bpftrace variant                                          | None                | S                               |
| Handoff                          | This report lists 50 next tasks                                                       | Not harvested into `TODO_LIST.md`                                                                                | Instruction to wait | S                               |

## c) NOT STARTED

| Item                                                                                | Why not                                                 | Still wanted?                                           |
| ----------------------------------------------------------------------------------- | ------------------------------------------------------- | ------------------------------------------------------- |
| Slice 1: full rusage deltas, derived on-CPU share, `Classify` verdict               | Treated the question as exploration; API home undecided | Yes, recommended first                                  |
| Slice 2: GC CPU share from `runtime/metrics`; drop the `ReadMemStats` poll          | Same                                                    | Yes                                                     |
| Slice 3: `/proc/self/io` and pressure-stall deltas                                  | Same                                                    | Yes                                                     |
| Slice 4: block, mutex and trace profile flags; sweep speedup and saturation columns | Same                                                    | Yes                                                     |
| Slice 5: optional `perf stat` re-exec for IPC and cache misses                      | Same, plus question 2                                   | Owner call                                              |
| One empirical run (memory versus sqlite under rusage and `/proc/self/io`)           | Load 85 on 32 cores                                     | Yes, first thing in a quiet window                      |
| ADR extending ADR-0090 with the data model and verdict vocabulary                   | Depends on question 1                                   | Yes                                                     |
| Verdict threshold calibration campaign                                              | Needs a quiet window                                    | Yes                                                     |
| HARVEST of section (f) into `TODO_LIST.md`                                          | Instruction to wait                                     | Yes, before the session ends (AGENTS.md "Close a Wave") |
| FEATURES and CHANGELOG rows                                                         | Not owed while no code changes                          | Only with the code                                      |
| Skill recipe "classify the bound" in the Benchmarking section                       | Not started                                             | Yes                                                     |

## d) TOTALLY FUCKED UP!

The repo is not damaged: no file outside this report and the index row was touched. Everything below is a defect in what I told the user.

| Defect                                                                                                                                                                                                             | Severity                                                        | Root cause                                                               | Mitigation                                                                                                                             |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------- | ------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
| Answer 1 step 2 depends on `perf stat -M TopdownL1`. On this host it fails: `Cannot find metric or group 'TopdownL1'` (report-time run). The "executing versus stalled" step has no verified tool on this machine. | Medium: the user hits an error following the recipe             | Generic recipe from memory; host CPU vendor never checked before writing | Use IPC from `perf stat -e cycles,instructions` plus cache-miss counters (not run); search AMD metric groups with `perf list` (task 1) |
| "Maxrss is KiB on Linux and bytes on darwin" stated as fact. No source checked then; `man 2 getrusage` is empty here; still unverified.                                                                            | Medium: a wrong unit would mislabel peak memory by 1024x        | Asserted after an empty grep                                             | Verify (task 2); encode the unit in the field name either way                                                                          |
| Heading "Checked against the local go1.27.4 toolchain" over half the table; `perf stat -d`, `pprof -sample_index`, `strace -c -w`, `GOMEMLIMIT`, `GOGC=off` were not checked                                       | Medium: trust cost                                              | One verification batch covered only part of the rows                     | Scope line convention (this report); finish the checks (task in b)                                                                     |
| Answer 1 recommended tools missing here: `likwid-perfctr`, `pcm-memory` (Intel-only, useless on this AMD host either way), `offcputime` (BCC)                                                                      | Low to medium: recipe not runnable as written                   | No `which` before recommending                                           | `bpftrace` is installed; task 45 and task 47                                                                                           |
| Zero empirical evidence for the proposal                                                                                                                                                                           | Medium: the discriminating power of the signals is a hypothesis | Declined under load 85 on 32 cores                                       | One quiet-window run (task 5)                                                                                                          |
| Dropped caveat: fsync waits are absent from `/proc/self/io`; slice 3's "I/O bytes" can read zero for a WAL SQLite phase                                                                                            | Medium for the design                                           | Reasoned about, then left out while composing                            | Verify with a 20-line program (task 23); make sys share and switches first-class in the verdict                                        |

## e) WHAT WE SHOULD IMPROVE!

### benchkit and cqrs-bench: seven gaps

| Gap                                                                                                                          | Evidence                                                                                                | Fix            |
| ---------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | -------------- |
| 1. CPU is one lump: user+sys summed, printed as one duration, absent from benchstat, comparison, sweep and `b.ReportMetric`  | `benchkit/v4/cpu_unix.go:11-22`, `report.go:309`, `artifacts.go:99-158`, `benchtest.go`, `sweep.go:145` | Slice 1        |
| 2. Memory is Go heap only: `Maxrss`, faults and switches are fetched and dropped; peak is a 100 ms poll that stops the world | `metrics.go:208,238-248`, `runtime/mstats.go:358`, `result.go:288-298`                                  | Slices 1 and 2 |
| 3. No I/O counters: off-CPU time cannot be split into I/O, lock or channel waits                                             | No `/proc/self/io` read anywhere in benchkit (rg)                                                       | Slice 3        |
| 4. `GCPercent` counts only stop-the-world pauses                                                                             | `runner_concurrent.go:88`                                                                               | Slice 2        |
| 5. Sweeps print latency columns only; boundedness is concluded by hand                                                       | `sweep.go:145`; hand verdict at `docs/benchmarks/2026-07-31_backend-comparison.md:85,142`               | Slice 4        |
| 6. Profiling flags are CPU and heap only                                                                                     | `cmd/cqrs-bench/v4/flags.go:53-54`                                                                      | Slice 4        |
| 7. Memory-bandwidth bound is undetectable without PMU counters                                                               | No perf integration                                                                                     | Slice 5        |

### The five slices

| Slice | Change                                                                                                                                                                                                                                                    | Size            |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------- |
| 1     | Keep the full rusage deltas (user, sys, peak RSS, minor and major faults, voluntary and involuntary switches, swaps). Derive busy cores, on-CPU share per worker, sys share. Add a `Classify` verdict: `CPU`, `OffCPU`, `MemoryPressure`, `Inconclusive`. | Small           |
| 2     | GC CPU share from `runtime/metrics` `/cpu/classes/gc/total:cpu-seconds`; replace the `ReadMemStats` poll with `runtime/metrics.Read`.                                                                                                                     | Small           |
| 3     | Linux-only counters (build-tagged like `env_linux.go`): `/proc/self/io` bytes and syscalls per op; pressure-stall deltas from `/proc/pressure/{cpu,memory,io}`.                                                                                           | Small to medium |
| 4     | CLI: `--blockprofile`, `--mutexprofile`, `--trace`. Sweep table: throughput speedup, on-CPU share, saturation point.                                                                                                                                      | Small           |
| 5     | `--perf`: re-exec under `perf stat` to attach IPC and last-level-cache miss rate; fails soft without a PMU.                                                                                                                                               | Medium          |

Verdict limits that must be documented with the code:

- Voluntary switches count lock waits and I/O waits alike, so the verdict is `OffCPU` unless syscall or I/O evidence says `IO`.
- Without PMU data, memory bandwidth stays `Inconclusive`.
- fsync wait time is invisible to `/proc/self/io` (remembered, unverified); it shows as off-CPU and sys time only.

### Process and design improvements (mine and the tooling's)

| Problem                                                 | Impact                                | Fix                                                                                                        |
| ------------------------------------------------------- | ------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| Recipes written from memory, not from a run on the host | One recipe already failed here        | Verify, then say; keep a host capability matrix in `docs/benchmarks/README.md`                             |
| Answers of about 30 lines with the verdict at the end   | Reader pays before learning the point | Verdict line first                                                                                         |
| "Can we improve X?" handled as exploration only         | One lost round trip                   | Settle implement versus propose (question 3 in (g)) and ask the API question (question 1) before proposing |

### Split brains noticed while reading (not fixed, not researched further)

| Concept                          | Places it lives                                                                                                                                                                                      | Risk                                                                                                                          |
| -------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| "Is the machine quiet"           | `benchkit/v4/environment.go:10` (load1 above 1.0 x CPUs warns), `scripts/benchmark-regression.sh:44` (load1 and load5 below CPU count), `TODO_LIST.md:1458` (calibration gate asserts load1 below 5) | Three thresholds drift apart; a run can pass one and fail another                                                             |
| "Write amplification"            | `result.go:313` is a file-size ratio; slice 3 would add measured write traffic                                                                                                                       | Two notions under one name; the new one needs its own name                                                                    |
| `ResourceStats`                  | `result.go:288-298`: one unit-less triple used for nanoseconds (CPU) and bytes (memory), with `Resident` meaningful for memory only                                                                  | Weak type; units live in field names of the caller                                                                            |
| Metric surface                   | `artifacts.go:99-158`, `benchtest.go`, `report.go:302-311`, `report_comparison.go`, `sweep.go:145`                                                                                                   | One new metric needs four or five edits; CPU reached one of them                                                              |
| Load average as the quiet signal | Lagging one-minute average in both gates                                                                                                                                                             | Refuses good windows right after a storm, passes bad ones right after a storm starts; pressure-stall deltas are instantaneous |

### Ghost systems noticed (capability present, never used for a decision)

| Capability                                                                              | Value if integrated                                                                        | Cost                              |
| --------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ | --------------------------------- |
| `Result.CPU.Delta` (`cpu_unix.go`)                                                      | On-CPU share, busy cores: the CPU versus off-CPU split                                     | Zero new syscalls                 |
| rusage fields already fetched: `Maxrss`, `Minflt`, `Majflt`, `Nvcsw`, `Nivcsw`, `Nswap` | Peak RSS including mmap and cgo memory, fault and block counts                             | Zero new syscalls                 |
| `GOMAXPROCSSweep` and `WorkerSweep` (`sweep.go`)                                        | Machine-derived saturation point and speedup curve                                         | Columns plus one derived function |
| `ColdReadLatency`                                                                       | The only I/O-flavored latency today; a natural input to the `IO` verdict                   | Wire into `Classify`              |
| `FactoryFromSystem` (already tracked: `TODO_LIST.md:2926`)                              | New signals would cover `system.New` deployments instead of only the deprecated v1 presets | Existing open item                |

All five should be integrated: they are inputs to the verdict the user asked for.

### Other observations (unverified, one line each)

- `benchkit/v4/benchkit_test.go` is 2,274 lines and is not in `scripts/file-size-baseline.txt`; the gate's scope for test files was not checked.
- `docs/status/README.md` is titled "Live reports index" and holds about 647 rows while an `archived/` directory exists; "live" may be the wrong word. Not checked against the docs-health rules.
- The latency gate compares medians only; a change that moves the bottleneck class without moving the median is invisible to it.

## f) Up to 50 things to get done next

Scope note: this list covers only the benchmarking and boundedness area this session touched. It is not a project-wide top 50; CI, release and module state were not examined. Tier: `V` verify first, `S1` to `S5` the five slices, `G` gate and process, `D` docs, `H` host tooling, `B` brainstorm (ROADMAP fuel, not a commitment).

| #  | Task                                                                                                                                                                                                                                                       | Impact | Effort | Category      | Tier |
| -- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ | ------ | ------------- | ---- |
| 1  | Run `perf list` and one `perf stat` on this AMD host; find the metric group that replaces TopdownL1 or confirm IPC plus cache-miss counters are the only option; write it into `docs/benchmarks/README.md`                                                 | High   | S      | Documentation | V    |
| 2  | Verify the Maxrss unit on Linux and darwin (man page source or a 15-line Go test) and encode the unit in the field name                                                                                                                                    | High   | S      | Bug           | V    |
| 3  | Confirm PMU access here and on a CI runner (one `perf stat -e cycles,instructions` each); decides whether slice 5 is viable                                                                                                                                | Medium | S      | Quality       | V    |
| 4  | Measure the cross-run CoV of the candidate load-robust ratios (syscalls per op, sys share, faults per op) with `--repeat 10` in a quiet window                                                                                                             | High   | M      | Quality       | V    |
| 5  | Run `cqrs-bench` for memory and sqlite once in a quiet window with rusage and `/proc/self/io` captured; confirm the two backends separate                                                                                                                  | High   | S      | Quality       | V    |
| 6  | `cpu_unix.go`: return a full `syscall.Rusage` snapshot; keep `cpuTime()` as a wrapper                                                                                                                                                                      | High   | S      | Feature       | S1   |
| 7  | Add `Usage` to `result.go`: user ns, sys ns, peak RSS bytes, minor and major faults, voluntary and involuntary switches, swaps (run deltas)                                                                                                                | High   | S      | Feature       | S1   |
| 8  | Derive busy cores, on-CPU share per worker (busy cores over min of workers and GOMAXPROCS), sys share, voluntary switches per op, major faults per op                                                                                                      | High   | S      | Feature       | S1   |
| 9  | Add `Classify` with vocabulary `CPU`, `OffCPU`, `MemoryPressure`, `Inconclusive`; document thresholds                                                                                                                                                      | High   | M      | Feature       | S1   |
| 10 | Render the new numbers in `printResourcesSection` (`report.go:302-311`): CPU line with user, sys, busy cores, on-CPU share; RSS; faults; switches; a verdict line                                                                                          | High   | S      | Feature       | S1   |
| 11 | Append benchstat metrics `cpu_ns/op`, `sys_ns/op`, `busy_cores`, `max_rss_bytes`, `vol_switches/op` in `allMetrics` (`artifacts.go:99-158`), append-only so `MetricNames()` order holds (`variation_rigor_test.go:128,155`, `polish_tail_test.go:106-127`) | High   | S      | Feature       | S1   |
| 12 | Extend `ExpectedJSONFields()` (`artifacts.go:257`) for the nested object; decide the schema-version bump                                                                                                                                                   | Medium | S      | Feature       | S1   |
| 13 | `reportSuiteResult` (`benchtest.go`): report the new rates with `b.ReportMetric`                                                                                                                                                                           | Medium | S      | Feature       | S1   |
| 14 | Comparison tables (`report_comparison.go`): add an on-CPU share column and a verdict column                                                                                                                                                                | Medium | S      | Feature       | S1   |
| 15 | `cpu_other.go`: return an explicit "unavailable" marker so the zero-value audit warns instead of printing zeros                                                                                                                                            | Medium | S      | Quality       | S1   |
| 16 | Tests: rusage delta math, derived-rate edge cases (zero workers, zero GOMAXPROCS, zero duration), `Classify` table tests                                                                                                                                   | High   | S      | Quality       | S1   |
| 17 | Add GC CPU nanoseconds and share from `/cpu/classes/gc/total:cpu-seconds`; keep `GCPercent` and document that it is stop-the-world only                                                                                                                    | High   | S      | Feature       | S2   |
| 18 | Replace the 100 ms `ReadMemStats` poll (`metrics.go:206-260`) with `runtime/metrics.Read` of `/memory/classes/heap/objects:bytes`; test that peak tracking still works                                                                                     | High   | S      | Quality       | S2   |
| 19 | Decide and document whether the end-of-run `ReadMemStats` calls (`runner_concurrent.go:29,64`) stay (they sit outside the timed region)                                                                                                                    | Low    | S      | Documentation | S2   |
| 20 | Scheduler-latency share from the `/sched/latencies:seconds` histogram delta as a CPU-contention signal                                                                                                                                                     | Medium | M      | Feature       | S2   |
| 21 | `io_linux.go` and `io_other.go`: read `/proc/self/io` before and after the run                                                                                                                                                                             | High   | S      | Feature       | S3   |
| 22 | Derive read syscalls per op, write syscalls per op, write bytes per op; give the last one a name distinct from `Disk.WriteAmplification`                                                                                                                   | High   | S      | Feature       | S3   |
| 23 | Verify the fsync caveat with a 20-line Go program (write, fsync, read `/proc/self/io`), then document it                                                                                                                                                   | High   | S      | Documentation | S3   |
| 24 | `pressure_linux.go`: pressure-stall total deltas for cpu, memory and io (some and full), rendered next to `LoadAvg1`                                                                                                                                       | High   | S      | Feature       | S3   |
| 25 | cgroup v2 variant: `memory.pressure`, `io.pressure`, `cpu.pressure` and `memory.current` over `memory.max` for container limits                                                                                                                            | Medium | M      | Feature       | S3   |
| 26 | Upgrade `Classify` to emit `IO` and `MemoryCapacity` once syscall, fault and pressure evidence exists                                                                                                                                                      | High   | M      | Feature       | S3   |
| 27 | Flags `--blockprofile`, `--mutexprofile`, `--trace` in `flags.go` and `profiling.go`, honoring the teardown-order contract (`profiling_test.go:24`)                                                                                                        | High   | S      | Feature       | S4   |
| 28 | `PrintSweep` (`sweep.go:132-197`): add throughput, speedup versus the first point, parallel efficiency and on-CPU share per point                                                                                                                          | High   | S      | Feature       | S4   |
| 29 | `SaturationPoint`: smallest worker count with under 10 percent marginal throughput gain, plus its on-CPU share, printed as one verdict line                                                                                                                | High   | M      | Feature       | S4   |
| 30 | Re-derive the 2026-07-31 concurrency conclusion (`docs/benchmarks/2026-07-31_backend-comparison.md:85,142`) with that line in a quiet window                                                                                                               | Medium | S      | Documentation | S4   |
| 31 | Document the sweep defaults and add a metric selector to `cqrs-bench sweep` (`cmd_sweep.go`)                                                                                                                                                               | Low    | S      | Documentation | S4   |
| 32 | `cqrs-bench perf -- run ...`: exec `perf stat -x,` around the run, parse the CSV, attach instructions, cycles, IPC and last-level-cache misses per op                                                                                                      | Medium | M      | Feature       | S5   |
| 33 | Verdict upgrade from PMU data: low IPC with high cache misses per op gives a memory-stall hint; bandwidth stays `Inconclusive` without uncore counters                                                                                                     | Medium | S      | Feature       | S5   |
| 34 | Make the perf path fail soft: missing binary or denied PMU records a Warning, never a failed run                                                                                                                                                           | High   | S      | Quality       | S5   |
| 35 | Heuristic without PMU: allocation bytes per op divided by ns per op as an implied write bandwidth, printed as a labeled heuristic                                                                                                                          | Low    | S      | Feature       | S5   |
| 36 | Extend `scripts/benchmark-regression.sh` with the resource ratios proven stable by task 4                                                                                                                                                                  | High   | M      | Quality       | G    |
| 37 | Bound-drift gate: warn or fail when the verdict changes between baseline and current for a gated benchmark                                                                                                                                                 | High   | M      | Feature       | G    |
| 38 | Calibration campaign in a quiet window: memory, sqlite, pebble, turso and bbolt, write and load phases, to set the verdict thresholds                                                                                                                      | High   | L      | Quality       | G    |
| 39 | Cross the benchkit bridge (existing `TODO_LIST.md:2926`): build cqrs-bench factories on `FactoryFromSystem` so the signals cover `system.New`                                                                                                              | High   | M      | Feature       | G    |
| 40 | One shared definition of "quiet machine" across benchkit, the regression gate and the calibration gate, with pressure-stall deltas as the instantaneous signal                                                                                             | Medium | M      | Cleanup       | G    |
| 41 | Skill recipe "classify the bound" in the Benchmarking section (`.agents/skills/go-cqrs-lite/SKILL.md:57-104`); run doc-check                                                                                                                               | High   | S      | Documentation | D    |
| 42 | `benchkit/README.md`: document `Usage`, the verdict vocabulary and its limits                                                                                                                                                                              | Medium | S      | Documentation | D    |
| 43 | ADR extending ADR-0090: data model, verdict vocabulary, why rusage cannot split lock waits from I/O waits                                                                                                                                                  | Medium | M      | Documentation | D    |
| 44 | `docs/benchmarks/README.md`: host capability matrix for this machine and how to get each missing tool                                                                                                                                                      | Medium | S      | Documentation | D    |
| 45 | GNU `time` and `likwid` in the devShell, or documented one-off `nix shell` lines                                                                                                                                                                           | Low    | S      | Cleanup       | H    |
| 46 | `scripts/bench-bound.sh`: one command wrapping `perf stat`, `/proc/self/io` and pressure files around a `cqrs-bench run` until slice 5 lands                                                                                                               | Medium | S      | Feature       | H    |
| 47 | An off-CPU bpftrace script for Go binaries, since BCC is not installed                                                                                                                                                                                     | Medium | M      | Feature       | H    |
| 48 | Per-phase resource snapshots (write, read, durability) so the verdict is per phase, not whole suite                                                                                                                                                        | High   | M      | Feature       | B    |
| 49 | Soak additions: RSS trajectory and major-fault rate in `SoakResult` (`soak.go`) to catch capacity drift                                                                                                                                                    | Medium | M      | Feature       | B    |
| 50 | Nightly history of the resource ratios to detect bound drift across commits                                                                                                                                                                                | Low    | L      | Feature       | B    |

HARVEST routing proposal once instructions allow: tiers `V`, `S1`, `S2` (items 1 to 20) go to `TODO_LIST.md` now; `S3` to `S5` and `G` after questions 1 and 2 are answered; `H` and `B` (items 45 to 50) are ROADMAP fuel.

## g) Questions I cannot answer myself

1. **Where does the verdict live?** Should `Result.Usage` and `Classify` become exported, api-stability-tracked benchkit API on the v4 train now, or stay a report-layer and CLI derivation until v5? Tried: FEATURES marks benchkit EXPERIMENTAL while it is a tagged module; AGENTS.md contract 5 requires an api golden regen for any surface change; I found no statement on whether benchkit v4 may grow surface. This is a product decision and it decides the shape of slice 1.
2. **Is PMU-level classification wanted?** Do you want memory-stall and cache-miss data (slice 5, a `perf` re-exec plus a quiet-window calibration budget on this storm-prone machine), or is CPU versus off-CPU versus memory-pressure enough? Tried: `perf` opens basic counters here (`perf_event_paranoid` = 2) but TopdownL1 is absent on this AMD host and CI runner access is unknown. The cost is knowable; the value to you is not.
3. **"Can we improve X?" prompts: implement or propose?** Your rules cut both ways ("explain first, don't auto-implement" for approach questions; "a plan without execution is failure" for tasks). I chose proposal-only and you then asked what I forgot. For the next such prompt, should I start the safe first slice immediately? Tried: reread both rules in the global and project AGENTS.md; they do not resolve this prompt.

## Appendix A: the method (preserved from chat answer 1)

Principle: wall time = on-CPU time + off-CPU time. Decompose top-down; the bound is the first saturated resource.

1. On-CPU versus off-CPU: `perf stat -d ./app` reports `task-clock`; compare with wall time times threads. Off-CPU dominant means blocked on I/O, a lock or paging (off-CPU stacks, Go execution trace). On-CPU dominant means go to step 2.
2. Executing versus stalled: IPC and cache misses; topdown metric groups where the vendor provides them. High IPC with few misses is CPU-bound; low IPC with many last-level misses is memory-bound.
3. Which memory limit: real DRAM throughput against platform peak separates bandwidth-bound from latency-bound (high misses, low throughput: pointer chasing, poor locality). Major faults, swap traffic and memory pressure separate capacity-bound.

| Bound                            | Signature                                                                                                      |
| -------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| CPU                              | Busy cores at 100 percent, high IPC, user time high, iowait low                                                |
| Memory bandwidth                 | Cores busy but IPC low, DRAM throughput near peak                                                              |
| Memory latency or cache capacity | High cache misses, DRAM throughput well below peak                                                             |
| Memory capacity                  | Swap in and out, major faults, reclaim CPU, resident set at the limit                                          |
| I/O                              | Low CPU, off-CPU dominant; block I/O shows as iowait and device utilization, network I/O never shows as iowait |

Confirm by changing one resource and re-measuring: a faster CPU helps means CPU-bound; more memory channels means bandwidth-bound; more RAM means capacity-bound; a faster disk or more concurrent requests means I/O-bound. Thread scaling works too: the speedup stops at the first saturated resource.

Traps: iowait is idle time and drops to zero when other threads fill the cores; network I/O is usually latency-bound, fixed by concurrency rather than a faster NIC; phases differ, so profile per phase; `/proc/pressure/{cpu,memory,io}` ranks resources directly by stall time.

## Appendix B: Go-specific tools (preserved from chat answer 2, with the real check state)

| Question                         | Tool                                                                                               | Checked here?                                  |
| -------------------------------- | -------------------------------------------------------------------------------------------------- | ---------------------------------------------- |
| On-CPU versus off-CPU            | `runtime/trace`, `go tool trace -pprof={net,sync,syscall,sched}`; `-blockprofile`, `-mutexprofile` | Yes                                            |
| GC share                         | `runtime/metrics` `/cpu/classes/gc/total:cpu-seconds` delta                                        | Key exists; not measured                       |
| Memory bandwidth from allocation | `-benchmem`; heap profile with `-sample_index=alloc_space`                                         | Flag not run                                   |
| Memory capacity                  | Heap profile `inuse_space`, `/gc/heap/live:bytes`; `GOMEMLIMIT` as the perturbation test           | Key exists; env not run                        |
| Syscall and I/O volume           | `/proc/self/io` (fields confirmed), `strace -c -w`, `perf trace -s`                                | Only the file was read                         |
| CPU-bound versus memory-stall    | `perf stat -d`; topdown metric groups                                                              | TopdownL1 fails on this AMD host; `-d` not run |
| A/B confidence                   | `-count=10` plus `benchstat`                                                                       | Binary present; not run                        |
| Perturbation                     | `GOMAXPROCS` sweep, `GOGC=off`                                                                     | Not run                                        |

For the pure-Go engines a page-cache hit costs system time, not iowait, so "I/O bound" shows as sys share plus syscall off-CPU time.

## State at handoff

- Written: this report and one new first row in the live-reports index of `docs/status/README.md`.
- Formatting: `dprint fmt` (0.64.3, repo `dprint.json`) ran on both files; `nix fmt` on both then reported "traversed 2 files, formatted 0 files (0 changed)". The whitespace-only re-padding of the three index rows below mine is that formatter run; no words changed.
- Not done by me: no commit, no harvest into `TODO_LIST.md`, no code. The auto-commit daemon committed both files at 18:45:46 as `6832cfee2`.
- Noticed, not mine, untouched: a concurrent session is active in this tree. `docs/api_surface.txt` gained 9 symbols in `catalog/v4` and `system/v4` at 18:39 and `system/v4/causal_gate.go` appeared untracked at 18:48.
- Session is paused and waiting for instructions.

## Filed issues (added after the owner's order "File GitHub issues for this all")

| Issue | Covers                                                                                |
| ----- | ------------------------------------------------------------------------------------- |
| #190  | Tracking issue: seven gaps, children, order, decisions                                |
| #191  | Verification of the five unchecked claims plus the evidence run (tasks 1 to 5 and 23) |
| #192  | Slice 1 (tasks 6 to 16)                                                               |
| #193  | Slice 2 (tasks 17 to 20)                                                              |
| #194  | Slice 3 (tasks 21 to 26)                                                              |
| #195  | Slice 4 (tasks 27 to 31)                                                              |
| #196  | Slice 5 (tasks 32 to 35)                                                              |
| #197  | One definition of "quiet machine" (task 40)                                           |
| #198  | Gate: resource ratios, bound drift, calibration (tasks 36 to 38)                      |
| #199  | cqrs-bench on `FactoryFromSystem` (task 39; overlaps `TODO_LIST.md:2926`)             |
| #200  | One metric registry (split brain "metric surface")                                    |
| #201  | Docs (tasks 41 to 44)                                                                 |
| #202  | Host tooling (tasks 45 to 47)                                                         |
| #203  | Later ideas (tasks 48 to 50)                                                          |
| #204  | Owner decisions (the three questions of section (g))                                  |

- Bodies: `docs/drafts/2026-12-09-boundedness-*.md`, 15 files, identical to the posted bodies; each passed the voice checker with 0 FAIL and 0 WARN. Duplicate search over open and closed issues found nothing for benchkit, boundedness, rusage or `FactoryFromSystem`.
- Checked and deliberately not filed: `benchkit_test.go` (2,274 lines) is outside the file-size gate by design (`scripts/check-file-size.sh:30` excludes `*_test.go`); the "Live reports index" has no documented cadence rule in this repo.
- Still open: the `TODO_LIST.md` harvest. One pointer row to #190 would replace a 50-row harvest, and `TODO_LIST.md:2926` now duplicates #199.

## Errata (2026-12-09 21:00 CET, found while planning)

- **Wrong claim, mine:** #199 said `FactoryFromSystem` had no caller in `cqrs-bench`, and the ghost-systems table above lists it as never integrated. False. The `system-memory` backend has called it since `0b4d58409` (2026-11-26), `cmd/cqrs-bench/v4/backend_embedded.go:37-63`. The claim came from AGENTS.md's summary of the 2026-11-22 audit, which I repeated without a re-check. Fixed forward: #199 rewritten to the real remainder (eight backends without a system-backed sibling), AGENTS.md line annotated, `TODO_LIST.md:2926` re-framed.
- **Imprecise claim, mine:** #197 described the calibration gate as "load1 below 5". The script gates load1 and load5 against an absolute ceiling (`scripts/calibration-gate.sh:9-17`). #197 corrected.
- **A constraint the proposal ignored:** benchkit is pinned at both package-surface ratchets (112 exported symbols and 47 production files, `scripts/package-surface-baseline.txt:12`), and `artifacts.go` is at 347 of 350 lines. The plan of 2026-12-09 21:15 works inside them: flat exported fields on `Result`, no new exported type, no new benchkit file.
