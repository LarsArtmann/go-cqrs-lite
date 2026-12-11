# SUPERB — Lean proves the models, vectors check Go: keycodec laws first, then planner routing (2026-12-11, CET)

> **STATUS: PLAN, not executed.** Written 2026-12-11 07:20 CET on `master` at
> `576911449` (8 commits ahead of `origin/master`, all from other sessions).
> Commissioned by the owner's planning template (write the plan, commit, push)
> after a session answered "How could we apply Lean to this in a smart way?" and
> filed the [04:53 status report](../status/2026-12-11_04-53_lean-application-answered-keycodec-laws-proven-in-a-spike-one-comment-refuted-nothing-landed.md).
> Sources: that report's section f (39 ranked rows) and its sections d and e
> (two Critical side findings). Owner queue: **D51** (next free decision id at
> 07:20). Next free ADR number: **0172**. Nothing in this plan has been run
> except the fact checks in section 1.4. Host load while writing: 132 / 140 /
> 155 on 32 CPUs, so no duration measured today is decision-grade. Shape follows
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

| Is in scope                                                                                                         | Is not in scope                                                                                                |
| ------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| A `spec/lean/` directory outside `go.work`, Lean 4.35.0 core only                                                   | Mathlib, `elan` downloads, a `lean-toolchain` file, cgo, any Go to Lean bridge                                  |
| Proofs of laws; JSON vectors as the only link to Go                                                                 | Proofs of implementation choices, SQL dialects, drivers, timing, network protocols                              |
| One flake app with a self-test; one CI job                                                                          | A Lean package per module; a `laws/` Go module; Lean inside `#verify` before its cost is measured               |
| The two Critical side findings: benchkit compile error, harvest                                                     | Anything else in benchkit; the D50 questions of the benchkit plan                                                |
| A reference model for the planner (T14), with a kill check first                                                    | Rewriting the planner, or a model of calibration, folds or vector paths                                         |
| New tests and one comment correction in `metaengine/v4/keycodec`                                                    | Any change to exported Go API (so no api golden regen is expected)                                             |

### 1.4 Verified current state

| Fact                                                                                                                              | Evidence                                                                                                                            |
| --------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| Keycodec v2 escape laws are proven for the two-segment shape; no `sorry`                                                          | 04:53 report scope table: `lean` exit 0, six `#print axioms` lines each `[propext, Quot.sound]`; sha256 `87602edb…f75c3` (06:2x)     |
| `escape.go:15-18` states a false impossibility claim ("no single-escape scheme can" preserve byte order)                          | theorem `key_lt` in the spike; 7.8 million brute-forced tuples (04:53 report)                                                        |
| `v2_law_test.go:145` says "for ANY segment content" above a test that samples                                                     | file read at 07:20 (`rapid.Check` below the comment)                                                                                 |
| No production code calls the 22 exported v2 builders yet; the A9 migration is pending                                              | `v2.go:10-13` status comment; `rg` for non-test callers (05:5x)                                                                       |
| `benchkit/v4` does not compile on master: `parseVmHWM` is declared twice                                                          | 07:20: `usage.go:232` (`(uint64, bool)`) and `usage_unix_test.go:118` (`int64`, takes `*testing.T`); call at `:61`; `go vet` rc=1 at 05:4x |
| Three status reports are unharvested; the docs freshness gate is red                                                              | 04:53 report: 18:57 has 23 flagged rows, 05:05 has 19, 04:53 has 39; rc=1 (05:5x)                                                   |
| `docs/status/README.md` and the 18:57 report are not dprint-clean                                                                  | 04:53 report scope table (06:0x)                                                                                                    |
| T14 is open; A9 is open                                                                                                           | `TODO_LIST.md:2814` and `TODO_LIST.md:611` (read 07:20 through the 04:53 report's anchors)                                           |
| Next free ids: D51, ADR 0172                                                                                                      | 07:20: `TODO_LIST.md:77` is D50; the highest ADR file is `0171`                                                                      |
| No `spec/` directory, no `lakefile`, no `lean-toolchain`, `.gitignore` has no `.lake` entry; one tracked `.lean` file (the spike) | 07:20: `ls -d spec`, `git ls-files`, `rg lake .gitignore`                                                                           |
| Lean 4.35.0 is in the locked nixpkgs and already in the local store; `Lean.Json` is in core; `lake`, `leanchecker` are there        | 04:53 report scope table (two `nix eval` runs, `ls`, `lean --version`)                                                                |
| The kernel reduces Float arithmetic in 4.35.0 (the earlier "Float is opaque" reason was wrong)                                     | 04:53 report section a, item 7 (probe at 05:22)                                                                                     |
| Bounded `decide` works but needed `set_option maxRecDepth 8000` for 729 traces                                                     | 04:53 report scope table (04:3x)                                                                                                    |
| Gate-script conventions: `mkApp "name" [ pkgs … ]` in `flake.nix`, scripts under `scripts/` with `--self-test`                      | 07:20: `flake.nix:1824` (`check-cycles`), `flake.nix:1870` (`check-nix-hashes`)                                                      |
| Scripts this plan calls exist                                                                                                     | 07:20: `scripts/check-doc-links.sh`, `check-changelog-symbols.sh`, `check-adr-numbering.sh`; `metaengine/v4/adttest/pagination_conformance.go:133` |
| `v2_law_test.go` has 181 lines, `v2.go` 123, `escape.go` 83                                                                        | 07:20: `wc -l` (the 350-line gate is no constraint for a new test file)                                                             |
| `.docs-gates.json` skips `audit-all`; cadence is 20 struck rows, 190 unarchived, 75 oldest days                                   | 07:20: file read                                                                                                                    |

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

| ID   | Decision                                                                                                                                                                                     | Why                                                                                                                                 |
| ---- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| DD1  | `spec/lean/` at the repo root: `KeyCodec.lean` (the moved spike), `Oracle.lean`, later `Planner/Model.lean` and `Laws/*.lean`                                                                  | Keeps Go gates and the module count untouched; one place for every law                                                                |
| DD2  | Dependency-free `lakefile.toml`: one `lean_lib`, one `lean_exe` named `oracle`                                                                                                               | Nothing to fetch, so the gate can run without a network                                                                             |
| DD3  | The oracle prints JSON (`Lean.Json`) in two modes: `axioms` (theorem, axiom list) and `vectors` (inputs and expected outputs). The script fails on any axiom outside {`propext`, `Quot.sound`}, on a missing required theorem, and on a vector diff | An allow-list is stricter than "no `sorryAx`" (it also catches `Classical.choice`); machine-readable output beats grepping build logs |
| DD4  | Vectors are committed at `metaengine/v4/keycodec/testdata/lean_keycodec_vectors.json`; a Go table test consumes them; `check-laws --vectors` diffs a fresh run against the committed file       | The Go test runs without Lean; the diff gate catches drift on either side                                                             |
| DD5  | Honesty line (ADR 0172): Lean proves the model; vectors check the Go code against the model on finite inputs. A law is "proved" for the model and "checked" for the code                       | Prevents the spike from becoming a ghost system: a proven model nothing checks Go against                                              |
| DD6  | Planner costs are an abstract ordered type, not `Float`                                                                                                                                      | IEEE semantics are the wrong subject for a routing proof (the earlier "kernel cannot reduce Float" reason was false and is not used) |
| DD7  | `decide` is a smoke test only; its `maxRecDepth` cost is written down next to it                                                                                                              | Measured: default depth failed on 729 traces                                                                                         |
| DD8  | The planner model gets a kill check before any proof: if no real `metaengine.Store` configuration can match a small model, T14 is recorded as documentation-only and M13, M14 stop            | A model of a richer system that nothing can compare against is a ghost                                                                |
| DD9  | `check-laws` is a separate app and CI job. It is NOT added to `#verify` in this plan                                                                                                          | A new toolchain must not put the main gate at risk before its cost is measured (M09 decides with numbers)                            |
| DD10 | Comment fix defaults to "correct the comment only"; the conservative rule ("v2 ordering gates iteration order, never correctness") stays. The A9 evaluation (M06) is a separate verdict        | Cheap to do both; neither assumes the other's outcome                                                                                 |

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

| Tier (owner's label)      | Tasks                                                            | Result share | Effort             | What it buys                                                                                                                       |
| ------------------------- | ---------------------------------------------------------------- | ------------ | ------------------ | ---------------------------------------------------------------------------------------------------------------------------------- |
| 1% (smallest set over 51%) | M00 to M08, M10, M12 (11 tasks)                                  | 54 / 95 = 57% | 960 min = 41.5%    | Green benchkit, harvested backlog, tested order law, spec directory with a gate, model tied to Go, seq families, ADR and docs       |
| 4% (to 64% and beyond)     | + M13a, M13b, M13c, M14, M09, M23 (6 tasks)                      | 69 / 95 = 73% | 1,510 min = 65.2%  | Planner reference model with five laws and its Go check, CI job, format gate and old reports drained                                |
| 20% (to 80% and beyond)    | + M15, M18, M11 (3 tasks)                                        | 81 / 95 = 85% | 1,705 min = 73.6%  | Snapshot, upcaster and envelope theorems, tombstone and lifecycle proofs, tag prefix-freeness                                       |
| Remaining to 100%          | + M16, M17, M19, M20, M21, M22, M24 (7 tasks)                    | 95 / 95       | 2,315 min = 100%   | Pagination, idempotency and quarantine proofs, core/v5 desk-check, law index, claims hygiene, close-out                            |

**Where the plan's time goes, honestly:** 26% of the effort (610 minutes)
buys the last 15% of the result. If the session runs out of time, it runs out
there, by design.

## 3. Comprehensive plan: medium tasks (30 to 100 min each)

Sorted by importance, then impact, then dependency, then effort. The table
order is the execution order. "Items" are the row numbers of section f in the
04:53 report. 27 tasks, **2,315 minutes (38 h 35 min)**.

| ID   | Task                                                                                                                                                                                                        | Tier | Min | Impact   | Effort     | Customer value                                                               | Gate                                                                  |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- | --- | -------- | ---------- | ---------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| M00  | `benchkit/v4` compiles again: rename the test helper `parseVmHWM` (`usage_unix_test.go:118`) to `mustVmHWMKB`, delegate to the production parser (`usage.go:232`), fix the call at `:61` (item 2)              | 1%   | 45  | Critical | S          | Every fleet run of `#test` or `#verify` gets a green benchkit                 | `go vet` and `go test -short` rc=0 in `benchkit/v4`                    |
| M01  | Harvest this report's 39 rows into `TODO_LIST.md`; write the D51 row (items 1, 3)                                                                                                                             | 1%   | 75  | Critical | M          | Owner: the decision is on record; the gate stops being red for this report   | `--pre-flight`, `--land-parity`, `--explain-item`                      |
| M02  | Harvest the 05:05 (19 rows) and 18:57 (23 rows) reports (item 1)                                                                                                                                             | 1%   | 100 | Critical | M          | Owner: `docs-gates freshness .` rc=0                                          | same                                                                  |
| M03  | Go-only order laws in a new `v2_order_test.go`; fix `escape.go:15-18`; reword `v2_law_test.go:145` (items 4, 11, 28)                                                                                          | 1%   | 90  | High     | S to M     | A9 migration: the order claim is tested, the false comment is gone           | keycodec tests green; mutation check red                               |
| M04  | `spec/lean/` skeleton: `git mv` the spike to `KeyCodec.lean`, `lakefile.toml`, README, `.lake/` ignored, `lean4` in the dev shell (items 5, 15)                                                              | 1%   | 100 | High     | M          | Contributors: a re-checkable spec, one command                               | `lake build` clean; sha256 unchanged after the move                    |
| M05  | `nix run .#check-laws`: oracle `axioms` mode, script with allow-list and `--self-test`; `lake check` verdict (items 5, 35, 39)                                                                                 | 1%   | 90  | High     | M          | A gate that fails on `sorry`                                                   | app rc=0; self-test red on a planted `sorry`                           |
| M06  | A9 evaluation: can sort orders and keyset cursors ride v2 keys; verdict into the A9 row (item 12)                                                                                                             | 1%   | 90  | Medium   | M          | The A9 design decides on evidence                                             | verdict written with file anchors                                     |
| M07  | Oracle `vectors` mode; committed `testdata/lean_keycodec_vectors.json` (item 6)                                                                                                                              | 1%   | 90  | High     | M          | The model becomes executable                                                   | two runs, `cmp` identical                                             |
| M08  | Go vector consumer `lean_vectors_test.go`; `check-laws --vectors` drift gate (item 6)                                                                                                                         | 1%   | 90  | High     | M          | A codec change that breaks a law fails CI                                     | Go tests green; mutation red                                          |
| M09  | CI job `check-laws` with a cached lake build; budget from a quiet-box run (items 14, 37)                                                                                                                      | 4%   | 100 | Medium   | M          | The gate holds when nobody is looking                                         | job green; budget written down                                        |
| M10  | Seq-suffixed families: the `%020d` tail, injectivity and order under `0 ≤ seq < 10^20`, the negative counterexample, vectors (item 7)                                                                         | 1%   | 100 | High     | M          | A9: four more builders tied to proofs                                         | `check-laws --vectors` green                                          |
| M11  | Tag prefix-freeness for the eleven v2 tags by `decide`; Go pair table (item 13)                                                                                                                              | 20%  | 45  | Medium   | S          | Range scans cannot bleed across families                                       | `check-laws` green                                                    |
| M12  | ADR 0172 (honesty line, kill criterion, toolchain rules), AGENTS.md bullet and Quick Reference row, module-map line, FEATURES and CHANGELOG rows (items 8, 36)                                               | 1%   | 90  | High     | S to M     | Contributors know what is proved and what is not                              | ADR gate; doc-check zero warnings                                     |
| M13a | T14, part 1: kill check, then the planner model: engines, abstract ordered cost, role, quarantine (item 9)                                                                                                     | 4%   | 100 | High     | L (1 of 3) | T14 gets a reference model, or an honest stop                                 | `lake build` clean                                                    |
| M13b | T14, part 2: laws L1 to L3: no quarantined or shadow target; a reroute target is planner-eligible; read and fold-write reroute agree                                                                          | 4%   | 100 | High     | L (2 of 3) | Routing properties hold for every input, not for samples                      | axioms in the allow-list                                               |
| M13c | T14, part 3: laws L4 and L5: order-independent ties, hysteresis band; cost-type note (items 9, 25)                                                                                                            | 4%   | 60  | High     | L (3 of 3) | same                                                                           | same                                                                   |
| M14  | T14, Go half: planner vectors, `rapid` "plan equals model", reword `TODO_LIST.md:2814` (item 10)                                                                                                              | 4%   | 100 | High     | M          | The real planner is checked against the model                                 | `rapid` green; mutation red                                            |
| M15  | Law inventory: snapshot equals replay, upcaster composition, envelope idempotence (items 16 to 18)                                                                                                            | 20%  | 90  | Medium   | S each     | The 2026-06-29 brainstorm's laws become theorems                               | `check-laws` green                                                    |
| M16  | Pagination law with the premise "cursor key is total and rebuildable" (item 19)                                                                                                                              | rest | 90  | Medium   | M          | Cursor bugs get a named premise                                                | `check-laws` green                                                    |
| M17  | Idempotency contract as an induction proof over all traces (item 20)                                                                                                                                          | rest | 100 | Medium   | M          | Three implementations share one proved contract                                | `check-laws` green                                                    |
| M18  | Tombstone and rebirth; lifecycle partition: rejections are never dead-lettered (items 21, 22)                                                                                                                | 20%  | 60  | Medium   | S          | ADR-0114 and ADR-0117 properties hold for every trace                          | `check-laws` green                                                    |
| M19  | Health quarantine: non-qualifying failures never count, no timeout reactivation (item 23)                                                                                                                     | rest | 90  | Medium   | M          | ADR-0137 holds for every trace                                                  | `check-laws` green                                                    |
| M20  | `core/v5` type desk-check: representable-but-illegal states of `Record.Payload` and `StreamRef` (item 24)                                                                                                     | rest | 90  | Medium   | M          | Fewer illegal states frozen at T26                                             | table plus TODO rows                                                  |
| M21  | Law index in `spec/lean/README.md`, banner on the 2026-06-29 brainstorm, two ROADMAP rows (items 26, 27, 32, 33)                                                                                              | rest | 75  | Low      | M          | One table says what is proved, sampled, unchecked                               | `check-doc-links.sh` green                                            |
| M22  | Claims hygiene: re-verify the single-source research claims; report-only tripwire for absolute prose in comments (items 34, 38)                                                                               | rest | 75  | Low      | S to M     | No doc cites an unverified claim                                                | tripwire `--self-test` red on a planted sentence                      |
| M23  | Housekeeping: `nix fmt` on the 18:57 report and the status index, `--audit-all`, archive verdict (items 29 to 31)                                                                                             | 4%   | 90  | Low      | M          | Format gate green; older reports drain                                         | `dprint check`; `--land-parity`                                        |
| M24  | Close-out: gate sweep, changed-set tests, one `#verify`, revision log, TODO ticks                                                                                                                             | all  | 90  | (all)    | M          | Owner: proof that it is done                                                   | rc=0 list in section 11                                               |

**Totals:** 27 tasks; 1% tier 11 tasks / 960 min; 4% tier 6 tasks / 550 min;
20% tier 3 tasks / 195 min; rest 6 tasks / 610 min; close-out 90 min.

**Gated on the owner (section 9):** M04, M05, M07 to M19, M21 need D51
answer (a) to be "keycodec only" (then M13, M14 are dropped) or "keycodec plus
planner". M02 needs answer (c). M03's comment fix and M06 run under the
default of answer (b).

<!-- FINE-PART-1 -->

<!-- FINE-PART-2 -->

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

| #  | Statement                                                                                                           | Correction                                                                                                                                             |
| -- | ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| E1 | "Most Float ops do not reduce in the kernel" (chat answer, 04:45)                                                   | False for 4.35.0 (probe at 05:22). DD6 uses an abstract ordered cost for another reason                                                               |
| E2 | Item 39 names `docs/status/lean-keycodec-laws-spike-2026-12-11.lean`                                                | The path changes in M04; from M05 on the check is `nix run .#check-laws`. Until then item 39 stays a one-time check                                   |
| E3 | Items 5 and 15, 14 and 37, 26 and 27 and 32 and 33, 29 to 31, 34 and 38 read as separate rows                          | Each group is one landing; they are one medium task each                                                                                               |
| E4 | Item 3 reads as "wait for the owner"                                                                                 | The row is written in M01 with a default (DD9 of the 04:53 answer, section 9 here); work that needs the answer waits, the rest does not                 |
| E5 | The 04:53 report lists no close-out task                                                                             | Added as M24: a plan without a closing gate run repeats the "nothing in a living doc" finding                                           |
| E6 | The pareto skill allows 150 fine tasks at 15 minutes                                                                 | The owner's 12-minute rule over 2,315 minutes forces at least 193 rows; the owner's two constraints win (section 4 has 207)                            |
| E7 | "Next free" ids can be taken by a parallel session at any time                                                       | D51 and 0172 were free at 07:20; M01 and M12 re-check before writing                                                                                   |
| E8 | The 2026-12-09 benchkit plan's D50 is pending                                                                        | Not this plan's decision; nothing here depends on it                                                                                                   |

## 7. Verification protocol

**A task is done only when a command says so.** Every medium task ends with
at least one command whose return code is written into section 11. A row
without a recorded return code is not done.

| Kind of task          | Proof of done                                                                                                                       |
| --------------------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| Go change (M00, M03)  | `GOWORK=off go vet ./...` and `GOWORK=off go test -count=1 ./…` rc=0 in the module; a mutation (one inverted expectation) goes red   |
| Spec (M04, M10, M11, M13, M15 to M19) | `nix run .#check-laws` rc=0; every theorem's axioms inside the allow-list; the theorem is on the required list         |
| Model to code (M07, M08, M14) | committed vectors, two identical runs, Go test green, planted fault red                                                     |
| Gate or script (M05, M08, M09, M22) | `--self-test` green on the pristine tree and red on the planted fault; mutation of the script's own check goes red      |
| Docs (M01, M02, M06, M12, M20, M21, M23) | `docs-gates freshness .` rc=0, `bash scripts/check-doc-links.sh`, `bash scripts/check-changelog-symbols.sh`, ADR gate, doc-check zero warnings |
| Close-out (M24)      | the rc=0 list of section 11; one exclusive `nix run .#verify`                                                                        |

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

| #  | Risk                                                                                                                | Likelihood | Impact   | Mitigation                                                                                                     |
| -- | ------------------------------------------------------------------------------------------------------------------- | ---------- | -------- | -------------------------------------------------------------------------------------------------------------- |
| R1 | The owner answers D51 (a) with "no"                                                                                  | low        | high     | M04, M05, M07 to M19 and M21 are dropped, recorded in section 11; M03, M06, M20, M22 to M24 survive unchanged   |
| R2 | The planner model is too abstract to compare against the real planner (a ghost model)                               | medium     | medium   | Kill check is the first row of M13a (DD8); worst case is a documentation-only verdict, not a wasted week         |
| R3 | `lake` integration surprises: lakefile schema, cache location, a fetch attempt                                        | medium     | medium   | `lake help` probe before writing the lakefile (m04.3); dependency-free lakefile; app inputs are nix packages only |
| R4 | `nix fmt` reformats the new TOML or walks into `.lake/`                                                               | medium     | low      | `.lake/` in `.gitignore` before the first build; `nix fmt` run and committed in m04.9                          |
| R5 | Timings are meaningless on a loaded host                                                                              | high       | medium   | H10: quiet-window runs for every number that becomes a budget                                                 |
| R6 | A parallel session edits the same file (benchkit, `TODO_LIST.md`, status index)                                      | high       | medium   | H11; M00 has an explicit precondition row; minimal diffs                                                      |
| R7 | The harvest pre-flight refuses a wording                                                                              | medium     | low      | H12: reword the new row, never the old item                                                                   |
| R8 | Vector file growth                                                                                                   | low        | low      | Enumerated alphabet to depth 3 plus a fixed stride; 1 MB cap (m07.6)                                         |
| R9 | The `git mv` breaks links in the 04:53 report                                                                         | certain    | low      | m04.9 repairs the link with a dated note and runs `check-doc-links.sh`                                       |
| R10 | An ADR number or decision id is taken by a parallel session                                                           | medium     | low      | E7: gates before and after (H15)                                                                              |
| R11 | Lean API drift when the nixpkgs input moves                                                                           | low        | low      | The gate catches it at build time; the flake lock is the pin                                                  |
| R12 | Scope creep into Mathlib or protocol models                                                                           | medium     | high     | H4, H18 and section 10; the kill criterion (H14)                                                              |
| R13 | Pushing publishes other sessions' commits (8 ahead at plan time)                                                     | certain    | low      | Requested by the owner for the plan commit; later pushes follow H17 and the repo's flow                      |

## 9. Owner ruling pack

**D51, three answers. Each has a default, so work can start without them.**

| Part | Question                                                                                                                | Options                                            | Default (used until overruled)                 | What waits for it                          |
| ---- | ----------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------- | ---------------------------------------------- | ------------------------------------------ |
| (a)  | Lean in this repo: how far? A spec directory is a lasting non-Go dependency (dev shell toolchain, one CI job, maintenance on every codec change) | no; keycodec only; keycodec plus planner            | keycodec plus planner                           | M04, M05, M07 to M19, M21                  |
| (b)  | The refuted comment and the A9 constraint                                                                               | correct the comment only; also re-evaluate A9      | both: comment in M03, A9 verdict in M06         | nothing                                     |
| (c)  | Harvest now? 81 rows are unharvested across three reports; the gate is red                                              | all three now; this report only; leave              | all three (M01, M02)                            | M02                                         |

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

| Version | Time (CET)       | Change                                                              | Evidence                                |
| ------- | ---------------- | ------------------------------------------------------------------- | --------------------------------------- |
| v1      | 2026-12-11 07:20 | Plan written: 27 medium tasks, 207 fine tasks, 2,315 minutes        | fact checks in section 1.4 (07:20 runs) |
