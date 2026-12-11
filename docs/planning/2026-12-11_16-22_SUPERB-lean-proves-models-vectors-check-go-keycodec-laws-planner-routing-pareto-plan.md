# SUPERB — Lean proves the models, vectors check Go: keycodec laws first, then planner routing (2026-12-11, CET)

> **STATUS: PLAN, not executed.** Started 2026-12-11 07:20 CET, finished
> 16:22 CET; the session was interrupted between the first half and section 4,
> so every time-sensitive fact was re-checked at 16:14. `master` was at
> `b0541d968`, level with `origin/master` (other sessions pushed during the
> day; two of their pushes carry an auto-commit snapshot of this file without
> section 4, which this version replaces under its finish-time name).
> Commissioned by the owner's planning template (write the plan, commit, push)
> after a session answered "How could we apply Lean to this in a smart way?" and
> filed the [04:53 status report](../status/2026-12-11_04-53_lean-application-answered-keycodec-laws-proven-in-a-spike-one-comment-refuted-nothing-landed.md).
> Sources: that report's section f (39 ranked rows) and its sections d and e
> (two Critical side findings). Owner queue: **D51** (next free decision id at
> 16:14). Next free ADR number: **0172**. Nothing in this plan has been run
> except the fact checks in section 1.4. Host load while writing: 132 / 140 /
> 155 on 32 CPUs at 07:20 and 91 / 136 / 187 at 16:14, so no duration measured
> today is decision-grade. Shape follows
> the [benchkit boundedness plan](2026-12-09_21-15_SUPERB-benchkit-boundedness-evidence-pareto-plan.md).

## 0. The one-line thesis

Lean cannot see Go, so it proves small pure models and committed JSON vectors
check the Go code against them; this plan lands that loop where a proof already
exists (the keycodec v2 escape laws, proven in a spike this morning), repeats
it for the planner's routing (open T14), and only then spends on the cheaper
law inventory, after closing the two Critical side findings (a test package
that has not compiled for hours, three unharvested status reports) because
every later gate depends on them.

## 1. Context

### 1.1 The outcome

At the end, a reader can run one command, `nix run .#check-laws`, and get a
green or a red answer to "do the laws we claim about the key codec and the
planner still hold, and does the Go code still agree with the models?". The
false impossibility claim in shipped code is gone and replaced by a tested
statement. The backlog of three status reports is in `TODO_LIST.md`, where
the next session can find it. `benchkit/v4` compiles.

### 1.2 What "the result" means (the 100%)

1. Each of the 39 rows of section f in the 04:53 report is in exactly one of
   three states: **done** (a command output proves it), **dropped** (a written
   verdict in section 11), or **waiting** (a named owner answer in section 9).
2. `docs-gates freshness .` returns rc=0.
3. `cd benchkit/v4 && GOWORK=off go vet ./...` returns rc=0.
4. The keycodec model is tied to the Go code by a test that fails when either
   side drifts (M07, M08).
5. Every new gate has a `--self-test` that was shown to go red on a planted
   fault.

### 1.3 Is / is not

| Is in scope                                                       | Is not in scope                                                                                   |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| A `spec/lean/` directory outside `go.work`, Lean 4.35.0 core only | Mathlib, `elan` downloads, a `lean-toolchain` file, cgo, any Go to Lean bridge                    |
| Proofs of laws; JSON vectors as the only link to Go               | Proofs of implementation choices, SQL dialects, drivers, timing, network protocols                |
| One flake app with a self-test; one CI job                        | A Lean package per module; a `laws/` Go module; Lean inside `#verify` before its cost is measured |
| The two Critical side findings: benchkit compile error, harvest   | Anything else in benchkit; the D50 questions of the benchkit plan                                 |
| A reference model for the planner (T14), with a kill check first  | Rewriting the planner, or a model of calibration, folds or vector paths                           |
| New tests and one comment correction in `metaengine/v4/keycodec`  | Any change to exported Go API (so no api golden regen is expected)                                |

### 1.4 Verified current state

| Fact                                                                                                                              | Evidence                                                                                                                                                                                                                                    |
| --------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Keycodec v2 escape laws are proven for the two-segment shape; no `sorry`                                                          | 04:53 report scope table: `lean` exit 0, six `#print axioms` lines each `[propext, Quot.sound]`; sha256 `87602edb…f75c3` (06:2x)                                                                                                            |
| `escape.go:15-18` states a false impossibility claim ("no single-escape scheme can" preserve byte order)                          | theorem `key_lt` in the spike; 7.8 million brute-forced tuples (04:53 report)                                                                                                                                                               |
| `v2_law_test.go:145-146` says "for ANY segment content" above a test that samples                                                 | file read at 07:20 and 16:14 (`rapid.Check` below the comment; the phrase is on line 146)                                                                                                                                                   |
| No production code calls the 22 exported v2 builders yet; the A9 migration is pending                                             | `v2.go:10-13` status comment; `rg` for non-test callers (05:5x)                                                                                                                                                                             |
| `benchkit/v4` does not compile on master: `parseVmHWM` is declared twice                                                          | 07:20 and 16:14: `usage.go:232` (`(uint64, bool)`) and `usage_unix_test.go:118` (`int64`, takes `*testing.T`); call at `:61`; `go vet` rc=1 at 05:4x                                                                                        |
| Three status reports are unharvested; the docs freshness gate is red                                                              | 04:53 report: 18:57 has 23 flagged rows, 05:05 has 19, 04:53 has 39; rc=1 (05:5x); 16:14: `docs-gates freshness .` still reports 19 unharvested in the 05:05 report                                                                         |
| `docs/status/README.md` and the 18:57 report are not dprint-clean                                                                 | 04:53 report scope table (06:0x); `dprint check` rc=20 again at 16:14                                                                                                                                                                       |
| T14 is open; A9 is open                                                                                                           | `TODO_LIST.md:2814` and `TODO_LIST.md:611` (both lines confirmed at 16:14: the A9 row and the T14 row)                                                                                                                                      |
| Next free ids: D51, ADR 0172                                                                                                      | 07:20 and 16:14: `TODO_LIST.md:77` is D50; the highest ADR file is `0171`                                                                                                                                                                   |
| No `spec/` directory, no `lakefile`, no `lean-toolchain`, `.gitignore` has no `.lake` entry; one tracked `.lean` file (the spike) | 07:20 and 16:14: `ls -d spec`, `git ls-files`, `rg lake .gitignore`                                                                                                                                                                         |
| Lean 4.35.0 is in the locked nixpkgs and already in the local store; `Lean.Json` is in core; `lake`, `leanchecker` are there      | 04:53 report scope table (two `nix eval` runs, `ls`, `lean --version`)                                                                                                                                                                      |
| The kernel reduces Float arithmetic in 4.35.0 (the earlier "Float is opaque" reason was wrong)                                    | 04:53 report section a, item 7 (probe at 05:22)                                                                                                                                                                                             |
| Bounded `decide` works but needed `set_option maxRecDepth 8000` for 729 traces                                                    | 04:53 report scope table (04:3x)                                                                                                                                                                                                            |
| Gate-script conventions: `mkApp "name" [ pkgs … ]` in `flake.nix`, scripts under `scripts/` with `--self-test`                    | 07:20 and 16:14: `flake.nix:1824` (`check-cycles`), `flake.nix:1870` (`check-nix-hashes`)                                                                                                                                                   |
| Scripts this plan calls exist                                                                                                     | 07:20 and 16:14: `scripts/check-doc-links.sh`, `check-changelog-symbols.sh`, `check-adr-numbering.sh`; `metaengine/v4/adttest/pagination_conformance.go:133`; `CHANGELOG.md:667` holds the sqlite tiebreak entry (it was line 666 at 05:5x) |
| `v2_law_test.go` has 181 lines, `v2.go` 123, `escape.go` 83                                                                       | 07:20 and 16:22: `wc -l` (the 350-line gate is no constraint for a new test file)                                                                                                                                                           |
| `.docs-gates.json` skips `audit-all`; cadence is 20 struck rows, 190 unarchived, 75 oldest days                                   | 07:20: file read                                                                                                                                                                                                                            |

### 1.5 Hard rules (breaking one fails the task)

- **H1** No `rm`, no plain `mv`, no `git checkout`, no `git reset --hard`:
  `trash`, `git mv`, `git switch`, `git restore`.
- **H2** `source scripts/go-env.sh` before every `go` or BuildFlow command.
- **H3** No new `go.mod`: the spec lives outside `go.work`. The 106-module
  count is gate-derived.
- **H4** No `lean-toolchain` file and no `elan`: Lean comes from the locked
  nixpkgs only (4.35.0). Core only, no Mathlib.
- **H5** No exported Go API changes. If one becomes unavoidable: api golden
  regen in the same edit.
- **H6** Every new gate script has a `--self-test`, and the self-test is
  shown red on a planted fault before it counts.
- **H7** Go files stay under 350 lines and functions under 30. New tests go
  into new files where the old one would grow near the limit.
- **H8** No new `time.Sleep` in tests; every skip carries a reason.
- **H9** `#verify` runs exclusively, never next to another heavy job.
- **H10** Timing numbers come from a quiet window
  (`nix run .#quiet-window-run -- CMD`), never from a loaded host.
- **H11** Other sessions edit `benchkit/`, `TODO_LIST.md` and
  `docs/status/README.md` right now: re-read before each edit, keep diffs
  minimal, never reformat a file this plan does not own.
- **H12** Harvest mechanics: `docs-gates freshness . --pre-flight` before
  writing rows, `--land-parity` after; reword the new rows, never the old
  items.
- **H13** A comment that says "never", "always" or "no X can" needs a test,
  a proof file, or the word "believed".
- **H14** Kill criterion for every spec: a spec that needs more than one day
  of maintenance per API change is dropped.
- **H15** ADR numbering gate before and after adding the ADR.
- **H16** Root `CHANGELOG.md` only; every cited `pkg.Symbol` passes
  `bash scripts/check-changelog-symbols.sh`.
- **H17** Authored commits at phase boundaries (one per wave); intra-wave
  edits ride the auto-commit daemon.
- **H18** No speculative rewrites. Do not verschlimmbessern: every change
  leaves the repo no worse than it was.

### 1.6 Design decisions

| ID   | Decision                                                                                                                                                                                                                                            | Why                                                                                                                                   |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| DD1  | `spec/lean/` at the repo root: `KeyCodec.lean` (the moved spike), `Oracle.lean`, later `Planner/Model.lean` and `Laws/*.lean`                                                                                                                       | Keeps Go gates and the module count untouched; one place for every law                                                                |
| DD2  | Dependency-free `lakefile.toml`: one `lean_lib`, one `lean_exe` named `oracle`                                                                                                                                                                      | Nothing to fetch, so the gate can run without a network                                                                               |
| DD3  | The oracle prints JSON (`Lean.Json`) in two modes: `axioms` (theorem, axiom list) and `vectors` (inputs and expected outputs). The script fails on any axiom outside {`propext`, `Quot.sound`}, on a missing required theorem, and on a vector diff | An allow-list is stricter than "no `sorryAx`" (it also catches `Classical.choice`); machine-readable output beats grepping build logs |
| DD4  | Vectors are committed at `metaengine/v4/keycodec/testdata/lean_keycodec_vectors.json`; a Go table test consumes them; `check-laws --vectors` diffs a fresh run against the committed file                                                           | The Go test runs without Lean; the diff gate catches drift on either side                                                             |
| DD5  | Honesty line (ADR 0172): Lean proves the model; vectors check the Go code against the model on finite inputs. A law is "proved" for the model and "checked" for the code                                                                            | Prevents the spike from becoming a ghost system: a proven model nothing checks Go against                                             |
| DD6  | Planner costs are an abstract ordered type, not `Float`                                                                                                                                                                                             | IEEE semantics are the wrong subject for a routing proof (the earlier "kernel cannot reduce Float" reason was false and is not used)  |
| DD7  | `decide` is a smoke test only; its `maxRecDepth` cost is written down next to it                                                                                                                                                                    | Measured: default depth failed on 729 traces                                                                                          |
| DD8  | The planner model gets a kill check before any proof: if no real `metaengine.Store` configuration can match a small model, T14 is recorded as documentation-only and M13, M14 stop                                                                  | A model of a richer system that nothing can compare against is a ghost                                                                |
| DD9  | `check-laws` is a separate app and CI job. It is NOT added to `#verify` in this plan                                                                                                                                                                | A new toolchain must not put the main gate at risk before its cost is measured (M09 decides with numbers)                             |
| DD10 | Comment fix defaults to "correct the comment only"; the conservative rule ("v2 ordering gates iteration order, never correctness") stays. The A9 evaluation (M06) is a separate verdict                                                             | Cheap to do both; neither assumes the other's outcome                                                                                 |

## 2. Pareto breakdown

**How the shares are computed.** Each of the 39 rows of the 04:53 report gets
a weight from its own impact label: Critical 8, High 4, Medium 2, Low 1. The
total is 95 points. A medium task inherits the weights of the rows it closes
(a row split over two tasks splits its weight). Effort is the plan's minutes.

**This backlog is flatter than the classic curve.** The three Critical rows
alone (a non-compiling test package, 81 unharvested rows across three reports,
an owner decision) cost 220 minutes. There is no 23-minute slice (a literal
1% of the 2,315 planned minutes) that delivers half of the result. The best
24 minutes are m03.7 (the comment fix, 12 min, row 11) and m01.4 (the D51 row,
12 min, row 3): 10 of 95 points, 11%.

| Tier (owner's label)       | Tasks                                         | Result share  | Effort            | What it buys                                                                                                                  |
| -------------------------- | --------------------------------------------- | ------------- | ----------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| 1% (smallest set over 51%) | M00 to M08, M10, M12 (11 tasks)               | 54 / 95 = 57% | 960 min = 41.5%   | Green benchkit, harvested backlog, tested order law, spec directory with a gate, model tied to Go, seq families, ADR and docs |
| 4% (to 64% and beyond)     | + M13a, M13b, M13c, M14, M09, M23 (6 tasks)   | 69 / 95 = 73% | 1,510 min = 65.2% | Planner reference model with five laws and its Go check, CI job, format gate and old reports drained                          |
| 20% (to 80% and beyond)    | + M15, M18, M11 (3 tasks)                     | 81 / 95 = 85% | 1,705 min = 73.6% | Snapshot, upcaster and envelope theorems, tombstone and lifecycle proofs, tag prefix-freeness                                 |
| Remaining to 100%          | + M16, M17, M19, M20, M21, M22, M24 (7 tasks) | 95 / 95       | 2,315 min = 100%  | Pagination, idempotency and quarantine proofs, core/v5 desk-check, law index, claims hygiene, close-out                       |

**Where the plan's time goes, honestly:** 26% of the effort (610 minutes)
buys the last 15% of the result. If the session runs out of time, it runs out
there, by design.

## 3. Comprehensive plan: medium tasks (30 to 100 min each)

Sorted by importance, then impact, then dependency, then effort. The table
order is the execution order. "Items" are the row numbers of section f in the
04:53 report. 27 tasks, **2,315 minutes (38 h 35 min)**.

| ID   | Task                                                                                                                                                                                              | Tier | Min | Impact   | Effort     | Customer value                                                             | Gate                                                |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- | --- | -------- | ---------- | -------------------------------------------------------------------------- | --------------------------------------------------- |
| M00  | `benchkit/v4` compiles again: rename the test helper `parseVmHWM` (`usage_unix_test.go:118`) to `mustVmHWMKB`, delegate to the production parser (`usage.go:232`), fix the call at `:61` (item 2) | 1%   | 45  | Critical | S          | Every fleet run of `#test` or `#verify` gets a green benchkit              | `go vet` and `go test -short` rc=0 in `benchkit/v4` |
| M01  | Harvest this report's 39 rows into `TODO_LIST.md`; write the D51 row (items 1, 3)                                                                                                                 | 1%   | 75  | Critical | M          | Owner: the decision is on record; the gate stops being red for this report | `--pre-flight`, `--land-parity`, `--explain-item`   |
| M02  | Harvest the 05:05 (19 rows) and 18:57 (23 rows) reports (item 1)                                                                                                                                  | 1%   | 100 | Critical | M          | Owner: `docs-gates freshness .` rc=0                                       | same                                                |
| M03  | Go-only order laws in a new `v2_order_test.go`; fix `escape.go:15-18`; reword `v2_law_test.go:145-146` (items 4, 11, 28)                                                                          | 1%   | 90  | High     | S to M     | A9 migration: the order claim is tested, the false comment is gone         | keycodec tests green; mutation check red            |
| M04  | `spec/lean/` skeleton: `git mv` the spike to `KeyCodec.lean`, `lakefile.toml`, README, `.lake/` ignored, `lean4` in the dev shell (items 5, 15)                                                   | 1%   | 100 | High     | M          | Contributors: a re-checkable spec, one command                             | `lake build` clean; sha256 unchanged after the move |
| M05  | `nix run .#check-laws`: oracle `axioms` mode, script with allow-list and `--self-test`; `lake check` verdict (items 5, 35, 39)                                                                    | 1%   | 90  | High     | M          | A gate that fails on `sorry`                                               | app rc=0; self-test red on a planted `sorry`        |
| M06  | A9 evaluation: can sort orders and keyset cursors ride v2 keys; verdict into the A9 row (item 12)                                                                                                 | 1%   | 90  | Medium   | M          | The A9 design decides on evidence                                          | verdict written with file anchors                   |
| M07  | Oracle `vectors` mode; committed `testdata/lean_keycodec_vectors.json` (item 6)                                                                                                                   | 1%   | 90  | High     | M          | The model becomes executable                                               | two runs, `cmp` identical                           |
| M08  | Go vector consumer `lean_vectors_test.go`; `check-laws --vectors` drift gate (item 6)                                                                                                             | 1%   | 90  | High     | M          | A codec change that breaks a law fails CI                                  | Go tests green; mutation red                        |
| M09  | CI job `check-laws` with a cached lake build; budget from a quiet-box run (items 14, 37)                                                                                                          | 4%   | 100 | Medium   | M          | The gate holds when nobody is looking                                      | job green; budget written down                      |
| M10  | Seq-suffixed families: the `%020d` tail, injectivity and order under `0 ≤ seq < 10^20`, the negative counterexample, vectors (item 7)                                                             | 1%   | 100 | High     | M          | A9: four more builders tied to proofs                                      | `check-laws --vectors` green                        |
| M11  | Tag prefix-freeness for the eleven v2 tags by `decide`; Go pair table (item 13)                                                                                                                   | 20%  | 45  | Medium   | S          | Range scans cannot bleed across families                                   | `check-laws` green                                  |
| M12  | ADR 0172 (honesty line, kill criterion, toolchain rules), AGENTS.md bullet and Quick Reference row, module-map line, FEATURES and CHANGELOG rows (items 8, 36)                                    | 1%   | 90  | High     | S to M     | Contributors know what is proved and what is not                           | ADR gate; doc-check zero warnings                   |
| M13a | T14, part 1: kill check, then the planner model: engines, abstract ordered cost, role, quarantine (item 9)                                                                                        | 4%   | 100 | High     | L (1 of 3) | T14 gets a reference model, or an honest stop                              | `lake build` clean                                  |
| M13b | T14, part 2: laws L1 to L3: no quarantined or shadow target; a reroute target is planner-eligible; read and fold-write reroute agree                                                              | 4%   | 100 | High     | L (2 of 3) | Routing properties hold for every input, not for samples                   | axioms in the allow-list                            |
| M13c | T14, part 3: laws L4 and L5: order-independent ties, hysteresis band; cost-type note (items 9, 25)                                                                                                | 4%   | 60  | High     | L (3 of 3) | same                                                                       | same                                                |
| M14  | T14, Go half: planner vectors, `rapid` "plan equals model", reword `TODO_LIST.md:2814` (item 10)                                                                                                  | 4%   | 100 | High     | M          | The real planner is checked against the model                              | `rapid` green; mutation red                         |
| M15  | Law inventory: snapshot equals replay, upcaster composition, envelope idempotence (items 16 to 18)                                                                                                | 20%  | 90  | Medium   | S each     | The 2026-06-29 brainstorm's laws become theorems                           | `check-laws` green                                  |
| M16  | Pagination law with the premise "cursor key is total and rebuildable" (item 19)                                                                                                                   | rest | 90  | Medium   | M          | Cursor bugs get a named premise                                            | `check-laws` green                                  |
| M17  | Idempotency contract as an induction proof over all traces (item 20)                                                                                                                              | rest | 100 | Medium   | M          | Three implementations share one proved contract                            | `check-laws` green                                  |
| M18  | Tombstone and rebirth; lifecycle partition: rejections are never dead-lettered (items 21, 22)                                                                                                     | 20%  | 60  | Medium   | S          | ADR-0114 and ADR-0117 properties hold for every trace                      | `check-laws` green                                  |
| M19  | Health quarantine: non-qualifying failures never count, no timeout reactivation (item 23)                                                                                                         | rest | 90  | Medium   | M          | ADR-0137 holds for every trace                                             | `check-laws` green                                  |
| M20  | `core/v5` type desk-check: representable-but-illegal states of `Record.Payload` and `StreamRef` (item 24)                                                                                         | rest | 90  | Medium   | M          | Fewer illegal states frozen at T26                                         | table plus TODO rows                                |
| M21  | Law index in `spec/lean/README.md`, banner on the 2026-06-29 brainstorm, two ROADMAP rows (items 26, 27, 32, 33)                                                                                  | rest | 75  | Low      | M          | One table says what is proved, sampled, unchecked                          | `check-doc-links.sh` green                          |
| M22  | Claims hygiene: re-verify the single-source research claims; report-only tripwire for absolute prose in comments (items 34, 38)                                                                   | rest | 75  | Low      | S to M     | No doc cites an unverified claim                                           | tripwire `--self-test` red on a planted sentence    |
| M23  | Housekeeping: `nix fmt` on the 18:57 report and the status index, `--audit-all`, archive verdict (items 29 to 31)                                                                                 | 4%   | 90  | Low      | M          | Format gate green; older reports drain                                     | `dprint check`; `--land-parity`                     |
| M24  | Close-out: gate sweep, changed-set tests, one `#verify`, revision log, TODO ticks                                                                                                                 | all  | 90  | (all)    | M          | Owner: proof that it is done                                               | rc=0 list in section 11                             |

**Totals:** 27 tasks; 1% tier 11 tasks / 960 min; 4% tier 6 tasks / 550 min;
20% tier 3 tasks / 195 min; rest 7 tasks / 610 min (the close-out's 90 are
inside). Waves: W0 220, W1 90, W2 280, W3 180, W4 335, W5 360, W6 180, W7
250, W8 165, W9 255.

**Gated on the owner (section 9):** when D51 (a) is "no", M04, M05, M07 to
M19, M21 and the Lean parts of M09 to M12 are dropped; when it is "keycodec
only", M13 and M14 are dropped. M02 needs answer (c). M03's comment fix and
M06 run under the default of answer (b).

## 4. Fine breakdown: tasks of at most 12 minutes each

**207 tasks, 2,315 minutes**, same order as section 3. `Dep` names the row or
the medium task a row needs first; `-` means none. The pareto skill's cap of
150 fine tasks cannot hold under the owner's 12-minute rule (2,315 ÷ 12 = 193
rows is the floor), so the owner's two constraints win. Every row ends in
something checkable: a file, a command, a return code.

### W0: unblock (M00, M01, M02), 220 minutes

| ID    | Task                                                                                                                                                                                                                                                                                                                                             | Min | Dep          |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ------------ |
| m00.1 | Preconditions: `git status --short benchkit/v4` and `git log -3 -- benchkit/v4/usage.go benchkit/v4/usage_unix_test.go` show that nobody is mid-edit; baseline `cd benchkit/v4 && source ../../scripts/go-env.sh && GOWORK=off go vet ./...` returns rc=1 and names both declarations. If another session is mid-edit: stop M00 and leave a note | 12  | -            |
| m00.2 | Rename the test helper at `usage_unix_test.go:117` to `mustVmHWMKB`; it calls the production parser, fails on `!ok`, returns `int64(bytes / 1024)`                                                                                                                                                                                               | 12  | m00.1        |
| m00.3 | Update the call at `usage_unix_test.go:61`; format the file                                                                                                                                                                                                                                                                                      | 9   | m00.2        |
| m00.4 | `GOWORK=off go vet ./...` rc=0 and `GOWORK=off go test -short -count=1 .` rc=0 in `benchkit/v4`; record both return codes                                                                                                                                                                                                                        | 12  | m00.3        |
| m01.1 | `docs-gates freshness . --dump-items <04:53 report>` into `build/`; the 39 rows are the checklist                                                                                                                                                                                                                                                | 10  | -            |
| m01.2 | `docs-gates freshness . --pre-flight`; record rc and every refused wording                                                                                                                                                                                                                                                                       | 11  | m01.1        |
| m01.3 | Map each of the 39 rows: own TODO row, or "routed to plan Mxx"; write the mapping into section 11                                                                                                                                                                                                                                                | 12  | m01.2        |
| m01.4 | Re-read the decision table in `TODO_LIST.md` (D50 sits at line 77); confirm D51 is free; write the D51 row with the three questions, their defaults and the tasks each one gates                                                                                                                                                                 | 12  | -            |
| m01.5 | Write the plan pointer row; annotate T14 (`TODO_LIST.md:2814`) and A9 (`TODO_LIST.md:611`) with the plan's task ids                                                                                                                                                                                                                              | 12  | m01.3, m01.4 |
| m01.6 | `docs-gates freshness . --land-parity`; `--explain-item` on one new row; reword until green                                                                                                                                                                                                                                                      | 12  | m01.5        |
| m01.7 | `git diff --stat TODO_LIST.md`: only the intended rows moved (another session edits this file)                                                                                                                                                                                                                                                   | 6   | m01.6        |
| m02.1 | `--dump-items` for the 05:05 and the 18:57 report; expect 19 and 23 rows                                                                                                                                                                                                                                                                         | 10  | M01          |
| m02.2 | `--pre-flight` on the current tree; note the anchor tokens it names                                                                                                                                                                                                                                                                              | 8   | m02.1        |
| m02.3 | Classify the 05:05 rows: own row, routed to an existing row, not this plan's to judge                                                                                                                                                                                                                                                            | 12  | m02.2        |
| m02.4 | Classify the 18:57 rows the same way                                                                                                                                                                                                                                                                                                             | 12  | m02.3        |
| m02.5 | Rows already done in code: tick with done-at evidence (`git log -S`, a test name)                                                                                                                                                                                                                                                                | 12  | m02.4        |
| m02.6 | Write the TODO rows for the 05:05 items that need one                                                                                                                                                                                                                                                                                            | 12  | m02.5        |
| m02.7 | Write the TODO rows for the 18:57 items that need one                                                                                                                                                                                                                                                                                            | 12  | m02.6        |
| m02.8 | `--land-parity`; `--explain-item` for one row per report                                                                                                                                                                                                                                                                                         | 12  | m02.7        |
| m02.9 | `docs-gates freshness .`: record rc and the remaining count (`--audit-all` is M23)                                                                                                                                                                                                                                                               | 10  | m02.8        |

### W1: Go only (M03), 90 minutes

| ID    | Task                                                                                                                                                                                                                                              | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m03.1 | Read `key_lt` and `joinSegs_lt` in the spike; read `adversarialSegment` (`v2_law_test.go:22`) and the three `rapid` laws (lines 127, 147, 166); write the theorem's premise as the test's doc comment                                             | 12  | -     |
| m03.2 | New file `metaengine/v4/keycodec/v2_order_test.go`: `TestEscapePreservesOrder`, a fixed table over 0x00, 0x01, 0x02, 0x30, 0x31, 0x7F, 0xFF, the empty segment and prefix pairs                                                                   | 12  | m03.1 |
| m03.3 | Its `rapid` form: random pairs from `adversarialSegment`; `Escape(a)` compares against `Escape(b)` exactly as `a` compares against `b`                                                                                                            | 12  | m03.2 |
| m03.4 | `TestMapKeyV2PreservesTupleOrder`: fixed table over (collection, key) pairs, including the v1 collision pair                                                                                                                                      | 12  | m03.3 |
| m03.5 | Its `rapid` form over pairs of tuples                                                                                                                                                                                                             | 12  | m03.4 |
| m03.6 | `cd metaengine/v4 && source ../../scripts/go-env.sh && GOWORK=off go test -count=1 ./keycodec/`: green; mutation: invert one expectation, see red, restore                                                                                        | 12  | m03.5 |
| m03.7 | Rewrite `escape.go:15-18` to the true statement (order is preserved: 0x00 becomes `01 30`, 0x01 becomes `01 31`, a monotone prefix code); keep the conservative rule; cite the two tests; reword `v2_law_test.go:145-146` to say the test samples | 12  | m03.6 |
| m03.8 | `GOWORK=off go vet ./...` rc=0; the whole keycodec package green; record both                                                                                                                                                                     | 6   | m03.7 |

### W2: the spec loop (M04, M05, M06), 280 minutes

| ID    | Task                                                                                                                                                            | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m04.1 | Confirm D51 (a) is not "no" (the TODO row or an owner message); `rg -n -e elan -e lean4 -e leanPackages flake.nix`: what the dev shell carries today            | 10  | M01   |
| m04.2 | `git mv docs/status/lean-keycodec-laws-spike-2026-12-11.lean spec/lean/KeyCodec.lean`; `sha256sum` still `87602edb…f75c3`                                       | 10  | m04.1 |
| m04.3 | `lake help` from the store output: confirm the lakefile keys (`lean_lib`, `lean_exe`, `root`) on 4.35.0                                                         | 12  | m04.2 |
| m04.4 | Write `spec/lean/lakefile.toml`: name, one `lean_lib`, one `lean_exe` named `oracle`; no dependencies; no `lean-toolchain` file                                 | 12  | m04.3 |
| m04.5 | `lake build` in `spec/lean`: builds with no error and no warning                                                                                                | 12  | m04.4 |
| m04.6 | `.gitignore`: add `.lake/`; `git status` shows no build output                                                                                                  | 8   | m04.5 |
| m04.7 | `flake.nix` dev shell: add `pkgs.lean4` from the locked nixpkgs, no `elan`; `nix develop -c lean --version` prints 4.35.0                                       | 12  | m04.6 |
| m04.8 | Write `spec/lean/README.md`: what it proves, what it does not, the gate command, the kill criterion, the vector contract                                        | 12  | m04.7 |
| m04.9 | Repair the moved-file link in the 04:53 report with a dated note; `bash scripts/check-doc-links.sh`; `nix fmt`, then `git status` shows only the intended files | 12  | m04.8 |
| m05.1 | `spec/lean/Oracle.lean`: `axioms` mode prints one `{"theorem": …, "axioms": […]}` object per required name through `Lean.Json`                                  | 12  | M04   |
| m05.2 | The oracle exits 1 and names the first missing theorem                                                                                                          | 12  | m05.1 |
| m05.3 | `lake exe oracle axioms` on the pristine spec: six objects, each `[propext, Quot.sound]`                                                                        | 6   | m05.2 |
| m05.4 | `scripts/check-laws.sh`: build, run the oracle, a `jq` filter for any axiom outside {`propext`, `Quot.sound`}; fail with theorem and axiom                      | 12  | m05.3 |
| m05.5 | Flake app `check-laws` with `mkApp`, beside `check-cycles` (`flake.nix:1824`); `nix run .#check-laws` rc=0; wall time recorded                                  | 12  | m05.4 |
| m05.6 | `--self-test`: a planted `sorry` fails; a renamed theorem fails as missing; the pristine copy passes                                                            | 12  | m05.5 |
| m05.7 | Mutation-test the self-test: disable the axiom filter, the self-test must go red; restore                                                                       | 12  | m05.6 |
| m05.8 | `lake check` once in `spec/lean`: record rc, time and the verdict (in or out of the gate) in the README                                                         | 12  | m05.7 |
| m06.1 | Read the A9 row (`TODO_LIST.md:611`) and the design docs it cites; note every place that assumes segment byte order is not preserved                            | 12  | -     |
| m06.2 | `rg -l -e UserKeyBytes -e keyset -e cursor metaengine -g '*.go'`: where cursors and sort orders are built                                                       | 12  | m06.1 |
| m06.3 | Read two cursor builders (sqlite and one LSM engine); note the key parts and the tiebreak they use                                                              | 12  | m06.2 |
| m06.4 | Read the sqlite tiebreak entry in `CHANGELOG.md` ("MapScan tiebreaks on the map key", line 667 on 2026-12-11): which premise it violated                        | 12  | m06.3 |
| m06.5 | Write the verdict: sort orders on v2 keys yes or no; keyset cursors on v2 keys yes or no; each with its precondition                                            | 12  | m06.4 |
| m06.6 | List what a v2-riding cursor still needs (seq tail, a total order, prefix-scan compatibility)                                                                   | 12  | m06.5 |
| m06.7 | Write the verdict into the A9 row and into section 11                                                                                                           | 12  | m06.6 |
| m06.8 | Follow-up TODO row with file anchors, or "no row" recorded                                                                                                      | 6   | m06.7 |

### W3: tie the model to the code (M07, M08), 180 minutes

| ID    | Task                                                                                                                                      | Min | Dep   |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m07.1 | Fix the vector JSON shape in `spec/lean/README.md`: fields, bytes as decimal ints, case names                                             | 10  | M05   |
| m07.2 | `Oracle.lean`: enumerate the byte alphabet {0x00, 0x01, 0x02, 0x30, 0x31, 0x7F, 0xFF} to depth 3 (400 segments)                           | 12  | m07.1 |
| m07.3 | Emit per-segment cases: the `escape` output, and `key [collection, key]` for pairs                                                        | 12  | m07.2 |
| m07.4 | Emit order pairs: adjacent pairs plus a deterministic stride, each with the expected sign                                                 | 12  | m07.3 |
| m07.5 | Emit the v1 collision pair and its two distinct v2 keys as named cases                                                                    | 12  | m07.4 |
| m07.6 | `lake exe oracle vectors` into `metaengine/v4/keycodec/testdata/lean_keycodec_vectors.json`; run twice, `cmp`: identical; size under 1 MB | 12  | m07.5 |
| m07.7 | Hand-check five vectors, among them `MapKeyV2("a", "\x00b")` = `[109, 50, 0, 97, 0, 1, 48, 98]`                                           | 10  | m07.6 |
| m07.8 | `nix run .#check-laws` rc=0; every theorem the vectors rely on is on the required list                                                    | 10  | m07.7 |
| m08.1 | `metaengine/v4/keycodec/lean_vectors_test.go`: decode the JSON, bytes from decimal ints                                                   | 12  | M07   |
| m08.2 | `TestLeanVectorsEscape`: for every case `Escape(in)` equals `escaped` and `Unescape(escaped)` equals `in`                                 | 12  | m08.1 |
| m08.3 | `TestLeanVectorsKey`: `MapKeyV2` bytes equal the vector; `TestLeanVectorsOrder`: the `bytes.Compare` sign equals the vector's sign        | 12  | m08.2 |
| m08.4 | Run with `-v`, count the cases; mutation: flip one byte in the JSON, the test fails naming the case; restore                              | 12  | m08.3 |
| m08.5 | `check-laws.sh --vectors`: regenerate into a temp file and `diff` against the committed file                                              | 12  | m08.4 |
| m08.6 | Self-test leg: a planted oracle change makes `--vectors` fail                                                                             | 12  | m08.5 |
| m08.7 | `GOWORK=off go vet ./...` rc=0 in metaengine/v4; `nix run .#check-test-sleeps`: no new finding                                            | 12  | m08.6 |
| m08.8 | `nix run .#check-file-size` and `.#check-untested-exports`: green (no new export)                                                         | 6   | m08.7 |

### W4: widen and document (M09, M10, M11, M12), 335 minutes

| ID    | Task                                                                                                                                                                                          | Min | Dep           |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------- |
| m09.1 | Quiet-box timing: `nix run .#quiet-window-run -- nix run .#check-laws`, three runs; record the median                                                                                         | 12  | M05, M08      |
| m09.2 | Same for `--vectors` and for `--self-test`                                                                                                                                                    | 12  | m09.1         |
| m09.3 | Budget = 3 × median + 60 s floor; `rg -n -e check-cycles -e check-nix-hashes .github/workflows`: how `ci.yml` runs a script gate                                                              | 12  | m09.2         |
| m09.4 | Add the `check-laws` job in that shape: nix shell, `.lake/` cached, `nix run .#check-laws --vectors`                                                                                          | 12  | m09.3         |
| m09.5 | "No network at test time": prove it locally where a network namespace is available; otherwise record the fetch-free proof (dependency-free lakefile, nix-store inputs) and say which was done | 12  | m09.4         |
| m09.6 | Workflow lint (`actionlint` if the repo has it, else a YAML parse); `rg` whether `gates-rollup.yml` lists the gates and add the job there if so                                               | 12  | m09.5         |
| m09.7 | `nix fmt`; `git status` shows only the workflow files                                                                                                                                         | 10  | m09.6         |
| m09.8 | First CI run after the next push: record duration and cache hit; if the session may not push, record "job added, first run pending"                                                           | 12  | m09.7         |
| m09.9 | Decision with numbers: `check-laws` into `#verify`, yes or no; record in section 11                                                                                                           | 6   | m09.8         |
| m10.1 | Read the four seq-suffixed builders in `v2.go` and the string form; write each as a Lean definition with the same parts in the same order                                                     | 12  | M05           |
| m10.2 | `formatSeq`: 20-wide zero padding; theorem: the width is 20 below 10^20                                                                                                                       | 12  | m10.1         |
| m10.3 | Theorem: injective in (segments, seq) under the bound                                                                                                                                         | 12  | m10.2         |
| m10.4 | Theorem: fixed segments, `seq₁ ≤ seq₂` if and only if `key₁ ≤ key₂`, under the bound                                                                                                          | 12  | m10.3         |
| m10.5 | Counterexample: a negative counter under `%020d` does not sort numerically; a Go test pins that behaviour                                                                                     | 12  | m10.4         |
| m10.6 | `#print axioms` on the new theorems: allow-list only; add them to the required list                                                                                                           | 12  | m10.5         |
| m10.7 | Oracle: vectors for the four families (escape and seq cases; seq 0, 1 and 10^20 minus 1)                                                                                                      | 12  | m10.6         |
| m10.8 | Go: extend `lean_vectors_test.go` to the seq families; green                                                                                                                                  | 12  | m10.7, M08    |
| m10.9 | `nix run .#check-laws --vectors` green; mutation: change one seq digit, red; restore                                                                                                          | 4   | m10.8         |
| m11.1 | List the eleven v2 family tags from `v2.go` with source lines; `tags` as a Lean list; a `decide` proof that no tag is a prefix of another                                                     | 12  | M04           |
| m11.2 | `#print axioms`: allow-list only; note `maxRecDepth` if it had to be raised                                                                                                                   | 9   | m11.1         |
| m11.3 | Go table test: every ordered pair of distinct tags, neither is a prefix of the other; keycodec tests green; `go vet`                                                                          | 12  | m11.2         |
| m11.4 | README law table row; required list; `nix run .#check-laws` green                                                                                                                             | 12  | m11.3         |
| m12.1 | `nix run .#check-adr-numbering` (0172 free); read ADR 0171 for the house shape                                                                                                                | 12  | M03, M06, M08 |
| m12.2 | ADR 0172: context, decision, the honesty line (DD5)                                                                                                                                           | 12  | m12.1         |
| m12.3 | ADR 0172: toolchain rules (H4), the gate, the kill criterion (H14), out of scope, consequences                                                                                                | 12  | m12.2         |
| m12.4 | ADR README index row (title equals the H1); `check-adr-numbering` after: green                                                                                                                | 10  | m12.3         |
| m12.5 | AGENTS.md: one Internal Contracts bullet (proves, does not, gate, kill criterion) and one Quick Reference row                                                                                 | 12  | m12.4         |
| m12.6 | `docs/agents/module-map.md`: one line, `spec/lean/` is not a Go module                                                                                                                        | 8   | m12.5         |
| m12.7 | FEATURES.md row; CHANGELOG `[Unreleased]` Added row; `bash scripts/check-changelog-symbols.sh`                                                                                                | 12  | m12.6         |
| m12.8 | `cd cmd/doc-check/v4 && source ../../scripts/go-env.sh && GOWORK=off go run . ../../../AGENTS.md`: zero warnings; `bash scripts/check-doc-links.sh`                                           | 12  | m12.7         |

### W5: the planner, T14 (M13a, M13b, M13c, M14), 360 minutes

| ID     | Task                                                                                                                                                                                               | Min | Dep        |
| ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------- |
| m13a.1 | Kill check, time-boxed: find the smallest real `metaengine.Store` configuration whose routing a small model can match; none found: record "documentation-only" in the T14 row and stop M13 and M14 | 12  | M05        |
| m13a.2 | Read `TODO_LIST.md:2814`; list what T14 asks of a reference model                                                                                                                                  | 8   | m13a.1     |
| m13a.3 | Read `metaengine/v4/engine_health.go:243-270` and `metaengine/v4/runtime_backend.go:302-309`; write each property as an English sentence                                                           | 12  | m13a.2     |
| m13a.4 | Read `metaengine/v4/roles.go:78` and the capability check in `routableLocked`; list the inputs                                                                                                     | 12  | m13a.3     |
| m13a.5 | Abstraction premise: which planner inputs the model ignores (calibration, hysteresis, folds, vector paths); write it down                                                                          | 8   | m13a.4     |
| m13a.6 | `spec/lean/Planner/Model.lean`: `Engine`, `Role`, `Cost` (abstract, ordered, DD6), `quarantined`                                                                                                   | 12  | m13a.5     |
| m13a.7 | `eligible`: role fits, not quarantined, supports the ADT                                                                                                                                           | 12  | m13a.6     |
| m13a.8 | `plan`: the least-cost eligible engine; ties go to the smallest index                                                                                                                              | 12  | m13a.7     |
| m13a.9 | `#eval` on three engine sets (their outputs are the first expected plans); `lake build` clean; `check-laws` green                                                                                  | 12  | m13a.8     |
| m13b.1 | State L1: the plan never names a quarantined or shadow engine; fix the model where `eligible` leaks                                                                                                | 12  | M13a       |
| m13b.2 | Prove L1 by induction over the candidate list                                                                                                                                                      | 12  | m13b.1     |
| m13b.3 | Define `reroute`: the plan after one engine is marked quarantined                                                                                                                                  | 12  | m13b.2     |
| m13b.4 | State and prove L2: a reroute target is one the planner could pick (`engine_health.go:243-249`)                                                                                                    | 12  | m13b.3     |
| m13b.5 | State and prove L3: read reroute and fold-write reroute agree (`runtime_backend.go:302-309`)                                                                                                       | 12  | m13b.4     |
| m13b.6 | Helper lemmas: the minimum of a filtered list is in the list; a smaller eligible set shrinks the result set                                                                                        | 12  | m13b.5     |
| m13b.7 | `#print axioms` for L1 to L3; add them to the required list; `check-laws` green                                                                                                                    | 12  | m13b.6     |
| m13b.8 | README: each law beside its English sentence and its code anchor                                                                                                                                   | 12  | m13b.7     |
| m13b.9 | Every law not provable as stated: record the gap as a finding (model wrong or code wrong) in section 11                                                                                            | 4   | m13b.8     |
| m13c.1 | Read the tie rule and `WithRoutingHysteresis` and `WithRoutingMinDelta`; write L4 and L5 as English                                                                                                | 12  | M13b       |
| m13c.2 | State and prove L4: the plan depends on the engine set, not on the list order                                                                                                                      | 12  | m13c.1     |
| m13c.3 | Model the hysteresis switch with `delta : Cost`; state and prove L5a: no switch inside the band                                                                                                    | 12  | m13c.2     |
| m13c.4 | State and prove L5b: the challenger wins beyond the band, if the code says so                                                                                                                      | 12  | m13c.3     |
| m13c.5 | Cost-type note (DD6) with the Float probe result; axioms; required list; `check-laws` green                                                                                                        | 12  | m13c.4     |
| m14.1  | Go harness: build the `metaengine.Store` from the kill check with test engines and declared costs                                                                                                  | 12  | M13c       |
| m14.2  | Pin one fixed routing case through the public read for "which engine serves this query" (plan or explain API)                                                                                      | 12  | m14.1      |
| m14.3  | Oracle `planner` mode: engine sets and expected plans as JSON                                                                                                                                      | 12  | m14.2      |
| m14.4  | Commit the planner vectors; run twice, `cmp`: identical                                                                                                                                            | 8   | m14.3      |
| m14.5  | Go table test: the committed planner vectors, real planner equals the model                                                                                                                        | 12  | m14.4, M08 |
| m14.6  | `rapid` generator for engine sets inside the abstraction premise                                                                                                                                   | 12  | m14.5      |
| m14.7  | `rapid` law "plan equals model": a fixed seed first, then the default                                                                                                                              | 12  | m14.6      |
| m14.8  | Mutation: make the model prefer a quarantined engine, the Go test fails; restore                                                                                                                   | 8   | m14.7      |
| m14.9  | Reword `TODO_LIST.md:2814`; record every mismatch the `rapid` run found as a finding with a reproducer                                                                                             | 12  | m14.8      |

### W6: cheap laws (M15, M16), 180 minutes

| ID    | Task                                                                                                                                                  | Min | Dep   |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m15.1 | `spec/lean/Laws/Snapshot.lean`: `foldl` over events; the snapshot at version v is the fold of the first v events                                      | 12  | M05   |
| m15.2 | Theorem: folding the prefix and then the suffix equals folding the whole list                                                                         | 12  | m15.1 |
| m15.3 | Check the version boundary against the Go `Apply` loop (a snapshot at v carries v events); align the statement                                        | 12  | m15.2 |
| m15.4 | `Laws/Upcaster.lean`: composition; theorem: `u₁₂ ∘ u₂₃ = u₁₃`                                                                                         | 12  | m15.3 |
| m15.5 | Read the Go upcaster chain builder (composition order); align the theorem                                                                             | 12  | m15.4 |
| m15.6 | `Laws/Envelope.lean`: theorem: `unwrap (wrap payload codec) = (payload, codec)`                                                                       | 12  | m15.5 |
| m15.7 | Read ADR-0044 and the Go `WrapEncode` and `UnwrapDecode`; note where the premise is stronger than the code                                            | 12  | m15.6 |
| m15.8 | Axioms; required list; `check-laws`; README law rows with anchors                                                                                     | 6   | m15.7 |
| m16.1 | Read `adttest.RunPaginationConformance` (`metaengine/v4/adttest/pagination_conformance.go:133`) and the cursor encoding; write the premise as English | 12  | M05   |
| m16.2 | `Laws/Pagination.lean`: the dataset as a strictly sorted list (total order, distinct keys)                                                            | 12  | m16.1 |
| m16.3 | `page`: the first n rows strictly after the cursor key                                                                                                | 12  | m16.2 |
| m16.4 | `stitch`: state the theorem: pages up to the first short page cover the suffix exactly once                                                           | 12  | m16.3 |
| m16.5 | Prove the theorem                                                                                                                                     | 12  | m16.4 |
| m16.6 | Corollary: no duplicates; counterexample: a key that is not total breaks it                                                                           | 12  | m16.5 |
| m16.7 | Relate to the sqlite tiebreak bug (`CHANGELOG.md`, line 667 on 2026-12-11): which premise failed                                                      | 12  | m16.6 |
| m16.8 | Axioms; required list; `check-laws`; README row; one-line cross-reference in the Go conformance test's doc comment                                    | 6   | m16.7 |

### W7: state machines (M17, M18, M19), 250 minutes

| ID    | Task                                                                                                                                                                                    | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m17.1 | Read the "Idempotent Receiver" contract (`docs/DOMAIN_LANGUAGE.md`) and the shared contract tests; list the operations and their returns                                                | 12  | M05   |
| m17.2 | `Laws/Idempotency.lean`: state (key to expiry), `Op`, `step`                                                                                                                            | 12  | m17.1 |
| m17.3 | Traces and `run`; `#eval` on three traces as a sanity check                                                                                                                             | 12  | m17.2 |
| m17.4 | I1: at most one success per key before a tick passes; state it                                                                                                                          | 12  | m17.3 |
| m17.5 | Prove I1 by induction                                                                                                                                                                   | 12  | m17.4 |
| m17.6 | I2 and I3: `Seen` is true after a record until expiry; `Record` never extends; state both                                                                                               | 12  | m17.5 |
| m17.7 | Prove I2                                                                                                                                                                                | 12  | m17.6 |
| m17.8 | Prove I3                                                                                                                                                                                | 12  | m17.7 |
| m17.9 | Bounded `decide` over traces of length at most 5 as a cross-check (note `maxRecDepth`); axioms; required list; `check-laws`; README row                                                 | 4   | m17.8 |
| m18.1 | Read ADR-0114 and the `listing.StatusMiddleware` transitions; write the state table                                                                                                     | 12  | M05   |
| m18.2 | `Laws/Tombstone.lean`: state, events, `step`; theorem: delete is idempotent and rebirth restores; prove                                                                                 | 12  | m18.1 |
| m18.3 | Bounded `decide` over traces of length at most 6 as a smoke test                                                                                                                        | 12  | m18.2 |
| m18.4 | Read the `commandlifecycle` rejection partition (`DefaultRejectionFamilies`, `WithRejectionFamilies`); `Laws/CommandLifecycle.lean`: theorem, a rejection is never dead-lettered; prove | 12  | m18.3 |
| m18.5 | Axioms; required list; `check-laws`; README rows                                                                                                                                        | 12  | m18.4 |
| m19.1 | Read ADR-0137 and `engine_health.go`: qualifying families, threshold, reset rule, reactivation inputs                                                                                   | 12  | M05   |
| m19.2 | `Laws/Quarantine.lean`: streak, state, events (failure family, success, probe ok, reactivate, timeout), `step`                                                                          | 12  | m19.1 |
| m19.3 | `#eval` the ADR's scenarios                                                                                                                                                             | 8   | m19.2 |
| m19.4 | Q1: a non-qualifying failure leaves the streak unchanged; state and prove                                                                                                               | 12  | m19.3 |
| m19.5 | Q2: quarantine only after N consecutive qualifying failures; state it                                                                                                                   | 12  | m19.4 |
| m19.6 | Prove Q2 by induction on the trace                                                                                                                                                      | 12  | m19.5 |
| m19.7 | Q3: a quarantined engine stays quarantined under failures and timeouts; state and prove                                                                                                 | 12  | m19.6 |
| m19.8 | Axioms; required list; `check-laws`; README row                                                                                                                                         | 10  | m19.7 |

### W8: desk-check and index (M20, M21), 165 minutes

| ID    | Task                                                                                                                                                                                 | Min | Dep                     |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ----------------------- |
| m20.1 | Read the `Record.Payload` and `StreamRef` definitions in core/v5                                                                                                                     | 10  | -                       |
| m20.2 | Enumerate payload states: data empty or not, encoding unknown, json or cbor, wrapped or not; mark the legal ones per ADR-0166                                                        | 12  | m20.1                   |
| m20.3 | Find every constructor and bridge that builds a `Payload`; which illegal states can each produce                                                                                     | 12  | m20.2                   |
| m20.4 | Decide per illegal state: unrepresentable, rejected at the boundary, tolerated; with file and line                                                                                   | 12  | m20.3                   |
| m20.5 | Same for `StreamRef`: the zero value is not a stream member; which fields can disagree                                                                                               | 12  | m20.4                   |
| m20.6 | Where a state is a finite enum: a `decide` fact; otherwise record why it is skipped                                                                                                  | 12  | m20.5                   |
| m20.7 | Write the table as a dated note in the type-finalization plan's addendum (`docs/planning/2026-11-19_20-52_SUPERB-v5-core-type-finalization-pareto-plan.md`); never rewrite that plan | 12  | m20.6                   |
| m20.8 | One TODO row per state that needs a guard before T26, with anchors                                                                                                                   | 8   | m20.7                   |
| m21.1 | `spec/lean/README.md` law table: law, status (proved, sampled, unchecked), file, code anchor; fill the keycodec rows                                                                 | 12  | M10, M11                |
| m21.2 | Planner rows, with the honest status after M13 and M14                                                                                                                               | 12  | M14                     |
| m21.3 | Law inventory, pagination and state-machine rows                                                                                                                                     | 12  | M15, M16, M17, M18, M19 |
| m21.4 | The brainstorm's seven laws: map each to a row or to "unchecked"                                                                                                                     | 8   | m21.3                   |
| m21.5 | Dated banner on the 2026-06-29 brainstorm page (`docs/brainstorming/archive/2026-06-29_twenty-year-bet-laws-of-event-sourcing.html`): edit, do not reformat                          | 12  | m21.4                   |
| m21.6 | ROADMAP rows: the planner-law spec as the follow-up to T14; bounded `decide` smoke tests with the `maxRecDepth` cost                                                                 | 12  | m21.5                   |
| m21.7 | `bash scripts/check-doc-links.sh`; `nix fmt` on the touched markdown                                                                                                                 | 7   | m21.6                   |

### W9: hygiene, housekeeping, close-out (M22, M23, M24), 255 minutes

| ID    | Task                                                                                                                                                                    | Min | Dep   |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m22.1 | List the single-source research claims and where each is cited (upstream 4.36.0, `grind`, `bv_decide`, `leanPackages` with Mathlib, CSLib contents, a Go bridge)        | 10  | M12   |
| m22.2 | Probe on 4.35.0 with ten-line files: `grind`, `bv_decide`, `omega`                                                                                                      | 12  | m22.1 |
| m22.3 | Probe `leanPackages` and Mathlib in the locked nixpkgs; upstream's stable version from a local source, with date                                                        | 12  | m22.2 |
| m22.4 | CSLib and the Go bridge: "not re-verified, not cited", unless a doc cites them                                                                                          | 8   | m22.3 |
| m22.5 | Correct or label every sentence that rests on an unverified claim                                                                                                       | 12  | m22.4 |
| m22.6 | Tripwire script: search comments under `metaengine/` for absolute prose ("no single", "never", "cannot", "always"); report-only, with a baseline file and `--self-test` | 12  | -     |
| m22.7 | Run once; triage each finding: fix, cite a test or proof, or write "believed" (H13)                                                                                     | 9   | m22.6 |
| m23.1 | `git status --short docs/status`: is another session editing the index or the 18:57 report; `dprint check` on both as the baseline                                      | 12  | M02   |
| m23.2 | Fix the 18:57 index row's empty cell by content, not only by padding                                                                                                    | 12  | m23.1 |
| m23.3 | `nix fmt` on those two files only; `dprint check` green                                                                                                                 | 12  | m23.2 |
| m23.4 | `docs-gates freshness . --audit-all` under a quiet window; capture the output                                                                                           | 12  | m23.3 |
| m23.5 | Classify what it names: harvested already, stale (done in code), open                                                                                                   | 12  | m23.4 |
| m23.6 | Tick stale items with done-at evidence; write TODO rows for open, unrouted ones                                                                                         | 12  | m23.5 |
| m23.7 | `--land-parity`; `docs-gates freshness .`: record rc                                                                                                                    | 12  | m23.6 |
| m23.8 | Archive verdict: live reports against 190 unarchived and 75 oldest days; record "no archive needed" or run the archive ritual                                           | 6   | m23.7 |
| m24.1 | `nix run .#check-laws --vectors` and `--self-test`: green                                                                                                               | 12  | all   |
| m24.2 | `check-nix-hashes`, `check-adr-numbering`, `check-md-go`, `bash scripts/check-doc-links.sh`: green                                                                      | 12  | m24.1 |
| m24.3 | `check-test-sleeps`, `check-test-skips`, `check-untested-exports`: no new finding                                                                                       | 12  | m24.2 |
| m24.4 | `check-file-size`, `check-duplication`, `check-package-surface`: green                                                                                                  | 12  | m24.3 |
| m24.5 | `check-coverage`: floors hold                                                                                                                                           | 12  | m24.4 |
| m24.6 | Changed-set module tests with `GOWORK=off`: metaengine/v4 and benchkit/v4                                                                                               | 12  | m24.5 |
| m24.7 | `nix run .#verify`, once, exclusively (H9): rc=0                                                                                                                        | 12  | m24.6 |
| m24.8 | Section 11 row per medium task with evidence; TODO ticks; CHANGELOG rows complete (`check-changelog-symbols.sh`); `docs-gates freshness .` rc=0                         | 6   | m24.7 |

## 5. Execution graph (mermaid)

```mermaid
flowchart LR
  D51{"D51 (a): Lean scope"}
  subgraph W0["W0 unblock, no Lean"]
    m00["M00 benchkit compiles"]
    m01["M01 harvest this report, D51 row"]
    m02["M02 harvest two older reports"]
  end
  subgraph W1["W1 Go only"]
    m03["M03 order laws, comment fix"]
  end
  subgraph W2["W2 spec loop"]
    m04["M04 spec/lean skeleton"]
    m05["M05 check-laws gate"]
    m06["M06 A9 evaluation"]
  end
  subgraph W3["W3 tie model to code"]
    m07["M07 oracle vectors"]
    m08["M08 Go vector test, drift gate"]
  end
  subgraph W4["W4 widen and document"]
    m09["M09 CI job"]
    m10["M10 seq families"]
    m11["M11 tag prefix-freeness"]
    m12["M12 ADR 0172, docs"]
  end
  subgraph W5["W5 planner, T14"]
    m13a["M13a model, kill check"]
    m13b["M13b laws L1 to L3"]
    m13c["M13c laws L4 to L5"]
    m14["M14 Go half"]
  end
  subgraph W6["W6 cheap laws"]
    m15["M15 snapshot, upcaster, envelope"]
    m16["M16 pagination"]
  end
  subgraph W7["W7 state machines"]
    m17["M17 idempotency"]
    m18["M18 tombstone, lifecycle"]
    m19["M19 quarantine"]
  end
  subgraph W8["W8 desk-check and index"]
    m20["M20 core/v5 desk-check"]
    m21["M21 law index, ROADMAP"]
  end
  subgraph W9["W9 hygiene and close-out"]
    m22["M22 claims hygiene"]
    m23["M23 housekeeping"]
    m24["M24 close-out"]
  end
  m01 --> m02
  m01 -->|"writes the D51 row"| D51
  D51 -->|"not 'no'"| m04
  m03 -->|"comment cites the moved file"| m04
  m04 --> m05
  m05 --> m07
  m07 --> m08
  m08 --> m09
  m05 --> m10
  m05 --> m11
  m06 --> m12
  m03 --> m12
  m08 --> m12
  m05 --> m13a
  m13a --> m13b
  m13b --> m13c
  m13c --> m14
  m05 --> m15
  m05 --> m16
  m05 --> m17
  m05 --> m18
  m05 --> m19
  m10 --> m21
  m11 --> m21
  m14 --> m21
  m15 --> m21
  m12 --> m22
  m02 --> m23
  m00 --> m24
  m09 --> m24
  m12 --> m24
  m14 --> m24
  m16 --> m24
  m17 --> m24
  m18 --> m24
  m19 --> m24
  m20 --> m24
  m21 --> m24
  m22 --> m24
  m23 --> m24
```

**Reading the graph.** Three chains run independently after W0: the Go-only
chain (M03, M06, M20), the spec chain (M04 → M05 → M07 → M08 → M09), and the
planner chain (M05 → M13a → M13b → M13c → M14). A session with two
subagents can run the Go-only chain beside the spec chain; nothing in one
chain edits a file of the other, except M12 (the ADR), which waits for M03,
M06 and M08.

## 6. Errata (stale or wrong statements this plan corrects)

| #  | Statement                                                                                                                                  | Correction                                                                                                                                                      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| E1 | "Most Float ops do not reduce in the kernel" (chat answer, 04:45)                                                                          | False for 4.35.0 (probe at 05:22). DD6 uses an abstract ordered cost for another reason                                                                         |
| E2 | Item 39 names `docs/status/lean-keycodec-laws-spike-2026-12-11.lean`                                                                       | The path changes in M04; from M05 on the check is `nix run .#check-laws`. Until then item 39 stays a one-time check                                             |
| E3 | Items 5 and 15, 14 and 37, 26 and 27 and 32 and 33, 29 to 31, 34 and 38 read as separate rows                                              | Each group is one landing; they are one medium task each                                                                                                        |
| E4 | Item 3 reads as "wait for the owner"                                                                                                       | The row is written in M01 with a default (section 9); work that needs the answer waits, the rest does not                                                       |
| E5 | The 04:53 report lists no close-out task                                                                                                   | Added as M24: a plan without a closing gate run repeats the "nothing in a living doc" finding                                                                   |
| E6 | The pareto skill allows 150 fine tasks at 15 minutes                                                                                       | The owner's 12-minute rule over 2,315 minutes forces at least 193 rows; the owner's two constraints win (section 4 has 207)                                     |
| E7 | "Next free" ids can be taken by a parallel session at any time                                                                             | D51 and 0172 were free at 07:20 and at 16:14; M01 and M12 re-check before writing                                                                               |
| E8 | The 2026-12-09 benchkit plan's D50 is pending                                                                                              | Not this plan's decision; nothing here depends on it                                                                                                            |
| E9 | The 04:53 report cites `CHANGELOG.md:666` for the sqlite tiebreak entry and `v2_law_test.go:145` for the "for ANY segment content" comment | The entry moved to line 667 during the day; the comment starts on line 145 and the phrase is on line 146. This plan cites both by content and line, as of 16:14 |

## 7. Verification protocol

**A task is done only when a command says so.** Every medium task ends with
at least one command whose return code is written into section 11. A row
without a recorded return code is not done.

| Kind of task                             | Proof of done                                                                                                                                  |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| Go change (M00, M03)                     | `GOWORK=off go vet ./...` and `GOWORK=off go test -count=1 ./…` rc=0 in the module; a mutation (one inverted expectation) goes red             |
| Spec (M04, M10, M11, M13, M15 to M19)    | `nix run .#check-laws` rc=0; every theorem's axioms inside the allow-list; the theorem is on the required list                                 |
| Model to code (M07, M08, M14)            | committed vectors, two identical runs, Go test green, planted fault red                                                                        |
| Gate or script (M05, M08, M09, M22)      | `--self-test` green on the pristine tree and red on the planted fault; mutation of the script's own check goes red                             |
| Docs (M01, M02, M06, M12, M20, M21, M23) | `docs-gates freshness .` rc=0, `bash scripts/check-doc-links.sh`, `bash scripts/check-changelog-symbols.sh`, ADR gate, doc-check zero warnings |
| Close-out (M24)                          | the rc=0 list of section 11; one exclusive `nix run .#verify`                                                                                  |

**Negative checks that must stay true:**

- No file under a `/v4` module changes an exported symbol (api golden is
  untouched: `cd cmd/api-stability/v4 && GOWORK=off go test -run TestEvery .`
  stays green).
- No new `go.mod`, no `lean-toolchain`, no `elan` in the dev shell.
- `.lake/` is ignored: `git status` shows no build output.
- The moved spike keeps its sha256 until a theorem is deliberately changed.

**Order of the wave gate:** the cheap checks first (`check-nix-hashes`,
`check-adr-numbering`, `check-md-go`, `check-doc-links.sh`, the three test
gates, the three size gates), then `check-coverage`, then the changed-set
module tests, then `#verify` alone.

## 8. Risks

| #   | Risk                                                                                  | Likelihood | Impact | Mitigation                                                                                                                               |
| --- | ------------------------------------------------------------------------------------- | ---------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------- |
| R1  | The owner answers D51 (a) with "no"                                                   | low        | high   | M04, M05, M07 to M19, M21 and the Lean parts of M09 to M12 are dropped, recorded in section 11; M00 to M03, M06, M20, M22 to M24 survive |
| R2  | The planner model is too abstract to compare against the real planner (a ghost model) | medium     | medium | Kill check is the first row of M13a (DD8); worst case is a documentation-only verdict, not a wasted week                                 |
| R3  | `lake` integration surprises: lakefile schema, cache location, a fetch attempt        | medium     | medium | `lake help` probe before writing the lakefile (m04.3); dependency-free lakefile; app inputs are nix packages only                        |
| R4  | `nix fmt` reformats the new TOML or walks into `.lake/`                               | medium     | low    | `.lake/` in `.gitignore` before the first build; `nix fmt` run and committed in m04.9                                                    |
| R5  | Timings are meaningless on a loaded host                                              | high       | medium | H10: quiet-window runs for every number that becomes a budget                                                                            |
| R6  | A parallel session edits the same file (benchkit, `TODO_LIST.md`, status index)       | high       | medium | H11; M00 has an explicit precondition row; minimal diffs                                                                                 |
| R7  | The harvest pre-flight refuses a wording                                              | medium     | low    | H12: reword the new row, never the old item                                                                                              |
| R8  | Vector file growth                                                                    | low        | low    | Enumerated alphabet to depth 3 plus a fixed stride; 1 MB cap (m07.6)                                                                     |
| R9  | The `git mv` breaks links in the 04:53 report                                         | certain    | low    | m04.9 repairs the link with a dated note and runs `check-doc-links.sh`                                                                   |
| R10 | An ADR number or decision id is taken by a parallel session                           | medium     | low    | E7: gates before and after (H15)                                                                                                         |
| R11 | Lean API drift when the nixpkgs input moves                                           | low        | low    | The gate catches it at build time; the flake lock is the pin                                                                             |
| R12 | Scope creep into Mathlib or protocol models                                           | medium     | high   | H4, H18 and section 10; the kill criterion (H14)                                                                                         |
| R13 | Pushing publishes what other sessions committed since the last push                   | certain    | low    | Requested by the owner for the plan commit (master was level with origin at 16:14); later pushes follow H17 and the repo's flow          |

## 9. Owner ruling pack

**D51, three answers. Each has a default, so work can start without them.**

| Part | Question                                                                                                                                         | Options                                       | Default (used until overruled)          | What waits for it         |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------- | --------------------------------------- | ------------------------- |
| (a)  | Lean in this repo: how far? A spec directory is a lasting non-Go dependency (dev shell toolchain, one CI job, maintenance on every codec change) | no; keycodec only; keycodec plus planner      | keycodec plus planner                   | M04, M05, M07 to M19, M21 |
| (b)  | The refuted comment and the A9 constraint                                                                                                        | correct the comment only; also re-evaluate A9 | both: comment in M03, A9 verdict in M06 | nothing                   |
| (c)  | Harvest now? 81 rows are unharvested across three reports; the gate is red                                                                       | all three now; this report only; leave        | all three (M01, M02)                    | M02                       |

Not this plan's: D50 (benchkit boundedness plan).

## 10. Not planned

- Porting Go to Lean, a Go to Lean bridge, cgo, FFI.
- Mathlib, `elan`, a `lean-toolchain` file, a Lean toolchain download in CI.
- Verifying SQL dialects, drivers, timing, network protocols, consensus, CRDTs.
- A Lean package per module; a `laws/` Go module; `check-laws` inside `#verify`
  (revisited in m09.9 with numbers).
- Rewriting the planner; a model of calibration, folds or vector paths.
- Skill-reference changes: the spec is contributor-facing, AGENTS.md owns it.
- Editing the 2026-06-29 brainstorm beyond a dated banner.
- Anything in benchkit except the compile error; the D50 questions.
- Changes to exported Go API, to `go.work`, or to the module count.

## 11. Plan revision log

A later session appends one row per medium task: DONE, DIFFERENT, DROPPED or
WAITING, with the command and return code as evidence. Original text stays.

| Version | Time (CET)                | Change                                                                                                                   | Evidence                                                                                                                                                                             |
| ------- | ------------------------- | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| v1      | 2026-12-11 07:20 to 16:22 | Plan written: 27 medium tasks, 207 fine tasks, 2,315 minutes; facts re-checked at 16:14 after an eight-hour interruption | fact checks in section 1.4 (07:20 and 16:14 runs)                                                                                                                                    |
| v1.1    | 2026-12-11 16:54          | Verification of the plan document itself                                                                                 | script: 27 medium tasks and 207 fine tasks both sum to 2,315 min, no fine task above 12, per-task sums equal; `scripts/check-doc-links.sh`: 2 targets, 0 broken; `dprint check` rc=0 |
