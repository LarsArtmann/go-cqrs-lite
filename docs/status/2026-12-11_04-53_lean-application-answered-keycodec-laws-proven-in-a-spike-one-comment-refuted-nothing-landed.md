# Lean applied to go-cqrs-lite: question answered, keycodec laws proven in a spike, one code comment refuted, nothing landed: status at 2026-12-11 04:53 CET

> **Report of the session that answered the owner question "How could we apply
> <https://lean-lang.org/> to this in a smart way?".** It was an exploration
> question. The session changed no Go code. What it left in the repo is this
> report, one attached Lean file and one index row in
> [`README.md`](README.md). No earlier report of this session exists. When
> the session started, the newest report was the
> [18:57 boundedness report](2026-12-10_18-57_boundedness-execution-53-of-150-micro-tasks-done-phase-1-code-complete-gates-not-run-nine-hours-lost-to-provider-limit.md);
> two defects found there are still open and are repeated in section d. While
> this report was written, a parallel session filed the
> [05:05 object-centric lineage report](2026-12-11_05-05_object-centric-lineage-view-prototype-filed-static-render-verified-interactions-untested-original-sketch-lost.md),
> which is now the newest; the default docs freshness check judges that one,
> not this one. Its findings are not mine and were not reviewed.

## Scope line

**Verified in this session** (every line below is a command output read back,
not a memory; "by reading" marks the exceptions):

| Check                                                                                                                                                                                                           | Result                                                                                                                                                                                                                                          |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `nix eval --raw --impure --expr '(builtins.getFlake (toString ./.)).inputs.nixpkgs.legacyPackages.x86_64-linux.lean4 …'` (two runs, 1m28s and 1m17s); `command -v lean lake leanc lean4checker`                 | `lean4-4.35.0` and `elan` in the locked nixpkgs; the output `/nix/store/y4gc7as7p7p161wsiq8r33zclw43nff8-lean4-4.35.0` is already in the store ("STORE: present", no download, no build); none of the four binaries is on `PATH`                |
| `ls` of that output's `bin`; `ls src/lean/Lean/Data/Json.lean`; `lean --version`                                                                                                                                | `cadical lake lean leanc leanchecker leanexport leanir leanmake leantar`; the JSON module is in core; `Lean (version 4.35.0, Release)`                                                                                                          |
| `lean KeyCodec.lean` in `/tmp/lean-spike/` (five compile runs between about 03:5x and 04:09, the last one clean), and again from the repo path at 05:3x                                                         | exit 0, 8 lines of output: two `#eval` results and six `#print axioms` lines, each `[propext, Quot.sound]`; no error, no warning. Wall time 34.3 s, 35.0 s, 1.2 s, 21.6 s, 22.6 s                                                               |
| `cmp` of the attached file against the verified spike; `sha256sum`                                                                                                                                              | identical; `87602edb8d0e92e2f4874c8a675dcfedd20610ed13f9daee2af3d2eebf1f75c3`; 392 lines                                                                                                                                                        |
| `lean Decide.lean` (three runs, 04:3x)                                                                                                                                                                          | exit 0 once `set_option maxRecDepth 8000` was set; at the default depth the kernel stopped with "maximum recursion depth has been reached"; 729 traces of length 6, 1,093 with the shorter ones                                                 |
| Float probe at 05:22 (`rfl`, `decide`, `native_decide` on `(1.0 + 2.0 : Float) = 3.0` and `< 3.5`)                                                                                                              | exit 0: the 4.35.0 kernel reduces Float addition and comparison; `#print Float.add` shows a definition over a model, not an opaque constant                                                                                                     |
| `python3` brute force of the escape scheme, re-implemented in Python (not a call into `keycodec`)                                                                                                               | 2,801 strings (length 0 to 4 over the 7 bytes 0x00, 0x01, 0x02, 0x30, 0x31, 0x7F, 0xFF): 0 round-trip failures, 0 separators inside escaped text, 0 order violations; 7,845,601 two-segment tuples: 0 joined-key order violations, 0 collisions |
| `git blame -L 12,18 -- metaengine/v4/keycodec/escape.go`; `rg` for the same claim under `metaengine/v4/keycodec`, `docs/adr`, `TODO_LIST.md`, `FEATURES.md`, `CHANGELOG.md`                                     | all seven lines come from `2fcbe59c4` (2026-10-23); the claim is written nowhere else                                                                                                                                                           |
| `rg` for formal-methods terms (Lean, `lakefile`, TLA+, Apalache, Alloy, Dafny, Kani, model check, theorem prover)                                                                                               | the first 100 hits are all `rapid` property tests; no formal-methods artefact was seen. The list was truncated at 100, so "none exists" is not proven                                                                                           |
| `docs-gates freshness .` at 04:5x, before this report existed (baseline)                                                                                                                                        | rc=1: "23 unharvested open §f item(s)" in the 18:57 report                                                                                                                                                                                      |
| `rg -n 'keycodec\.[A-Za-z]+V2\(' --type go -g '!*_test.go'` outside `keycodec` (05:5x)                                                                                                                          | no production caller of any v2 builder                                                                                                                                                                                                          |
| `docs-gates freshness .` and `docs-gates freshness . --dump-items <this report>` (05:5x, after this report existed)                                                                                             | rc=1, judging the 05:05 report: "19 unharvested open §f item(s)"; this report: "39 open item(s) extracted", none harvested                                                                                                                      |
| `dprint check` on the status index, the 18:57 report and the 05:05 report (06:0x)                                                                                                                               | index and 18:57 report "not formatted"; 05:05 report clean                                                                                                                                                                                      |
| `dprint check docs/status/README.md <18:57 report>`                                                                                                                                                             | (04:5x) "2 not formatted files"; the 18:57 index row had one cell where the table has two                                                                                                                                                       |
| `cd benchkit/v4 && GOWORK=off go vet ./...` at 05:4x (1m18s, after `source scripts/go-env.sh`); `git show HEAD:…` for both files; `git log -S` for each declaration                                             | rc=1: `vet: ./usage_unix_test.go:118:6: parseVmHWM redeclared in this block`. Both declarations are in `HEAD`: the test helper since `7003d2a46` (12-10 01:07), the production helper since `fb002a244` (12-10 23:17)                           |
| gopls diagnostics attached to the editor's tool results                                                                                                                                                         | the same four benchkit errors on every tool call of the session; the `go vet` row above confirms them                                                                                                                                           |
| By reading: `escape.go`, `v2.go`, `v2_law_test.go`, `engine_health.go`, `roles.go`, `runtime_backend.go`, `TODO_LIST.md` rows 611 and 2814, the 2026-06-29 brainstorm, the archived testing-improvements status | the file and line references in this report                                                                                                                                                                                                     |

**NOT verified in this session** (so none of it is claimed):

- The Lean model is a transcription by reading of `escape.go` and `v2.go`. No Go code ran against it: the real `keycodec.Escape`, `Unescape` and `MapKeyV2` were not executed on the model's inputs. The brute force used a Python re-implementation of the scheme.
- Only the two-segment key shape is modelled. The four seq-suffixed builders, the ten scan prefixes and the cross-family behaviour of the eleven v2 tags are not.
- No `lake` project was built (single files with `lean` only). No flake app, no CI leg, no JSON oracle executable and no vector file exists.
- No planner or routing model exists. Targets 2 to 6 of the answer are proposals.
- The research snapshot in section a, item 6, comes from one subagent. I re-verified four of its facts (the 4.35.0 packaging, the binaries, the JSON module, and the Float claim, which my probe contradicts). The rest is single-source.
- The benchkit breakage was confirmed with `go vet` only. No test ran, nothing was fixed, the session that owns it was not identified, and I did not look at CI.
- The 05:05 report and the index edits of the other session were not reviewed.
- `docs-gates run .` (whole battery), `--audit-all`, `nix fmt`, `nix run .#check-md-go`, doc-check: not run.
- No gate of the Go matrix ran. Nothing of this session needed one.
- The session start was not measured. The times below are reconstructed from file times and the research agent's run time.

**Commit this report describes:** `c749bb343` (master, `git rev-parse --short HEAD` at 06:24; it was `a76047975` at 04:53 when the report was requested and `fb5a86b61` at 05:44 when the first draft was written). The session authored no commit; the auto-commit daemon commits its files. Host load was 68 / 58 / 64 on 32 CPUs at 04:53 and 140 / 163 / 151 at 05:44. Every duration in this report is distorted by that load.

## The answer this session gave (record, so it is not lost)

**Verdict:** Lean cannot see Go. The smart use is to prove the models and test the code against them. It is worth spending only where a law is universal, a violation is silent, the logic is small and pure, and Go can be checked against the model.

| Rank | Target                                          | What Lean would prove                                                                                                                                                                                                                | Why it beats what exists                                                                                                             |
| ---- | ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------ |
| 1    | `keycodec` v2 (`metaengine/v4/keycodec/v2.go`)  | `Unescape (Escape s) = s`, no separator in escaped text, the join is injective, keys sort in tuple order, the v1 collision as a counterexample                                                                                       | `v2_law_test.go` samples with `rapid`; the A9 migration (`TODO_LIST.md:611`) is about to make v2 the disk format of every LSM engine |
| 2    | Planner routing, open T14 (`TODO_LIST.md:2814`) | never routes to a quarantined or shadow engine; a reroute target is one the planner could pick (`engine_health.go:243-249`); read and fold-write reroute agree (`runtime_backend.go:302-309`); deterministic ties; hysteresis bounds | T14 asks for a reference model; these properties need quarantine, ties and capabilities at once                                      |
| 3    | Law inventory of the 2026-06-29 brainstorm      | snapshot equals replay as fold associativity with the exact version boundary; upcaster chain composition; envelope idempotence                                                                                                       | the brainstorm asked for formal statements; T06 later found behaviour coverage, so these are cheap formalizations                    |
| 4    | Cursor pagination                               | pages stitched by last-row cursor cover the dataset exactly once, given an explicit "cursor key is total and rebuildable" premise                                                                                                    | that premise is what the M06/F22 sqlite tiebreak bug violated (`CHANGELOG.md:666`)                                                   |
| 5    | Small state machines                            | induction proofs over all traces for the idempotency contract, tombstone and rebirth, command lifecycle, health quarantine                                                                                                           | `rapid` samples; a proof covers every trace. Bounded `decide` is a smoke test only (see the recursion-depth row above)               |
| 6    | `core/v5` types (free window)                   | the Go-representable-but-illegal states of `Record.Payload{Data, Enc}` and `StreamRef`                                                                                                                                               | a type desk-check before T26 freezes the shape                                                                                       |

**Wiring proposed:** `spec/lean/` with a dependency-free `lakefile.toml`, outside
`go.work`, so the 106-module gates stay untouched; a `nix run .#check-laws`
app that runs `lake build`, fails on `sorryAx`, and emits JSON vectors through
`lake exe`; Go table tests that consume the vectors; an ADR that states the
honesty line (Lean proves the model, vectors check Go against it).

**Don'ts:** port Go or link through cgo; verify SQL dialects, drivers or
timing; take Mathlib for these laws; expect reusable protocol models; prove
implementation choices instead of laws.

## Progress at a glance

| Question of the session                 | State                                                                                                                                                                           |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| How could Lean be applied here?         | answered in chat at about 04:45; recorded in the section above                                                                                                                  |
| Does it work with the repo's toolchain? | yes, measured: Lean 4.35.0 from the locked nixpkgs, core only, seconds per compile                                                                                              |
| Does a proof find anything?             | yes: one false impossibility claim in `escape.go:15-18`; four laws hold for the two-segment shape                                                                               |
| Landed in the repo                      | only the attached spike and this report. No spec directory, gate, TODO row, decision row or ADR                                                                                 |
| Harvested into `TODO_LIST.md`           | no. Three reports in a row are unharvested: 18:57 (23 items flagged), 05:05 (19), this one (39 open rows). `docs-gates freshness` returns rc=1 and judges only the 05:05 report |

| Time (CET)     | What happened                                                                              |
| -------------- | ------------------------------------------------------------------------------------------ |
| about 02:50    | session start (reconstructed from the research agent's run time)                           |
| 02:50 to 04:40 | research subagent: 1h48m53s, 67 tool calls, $0.04 when checked                             |
| about 02:55    | repo read: 2026-06-29 brainstorm, planner routing code, `keycodec`; first `nix eval`       |
| about 03:10    | brute force: first run killed (an O(n²) loop over 7.8 million tuples), second run finished |
| about 03:55    | Lean API probe, then the spike                                                             |
| 04:09          | spike clean on its fifth compile run                                                       |
| 04:37          | `decide` toy example passes with `maxRecDepth 8000`                                        |
| about 04:45    | chat answer delivered                                                                      |
| 04:53          | report requested (`date`), skills loaded, freshness baseline taken                         |
| 05:05          | a parallel session files its report; the index is edited several times afterwards          |
| 05:22          | Float probe                                                                                |
| 05:30 to 05:50 | attachment copied and re-verified, benchkit `go vet`, this report                          |
| 05:58 to 06:25 | index row added, gates re-run, report corrected                                            |

## a) FULLY DONE

Nothing in this list touched production code.

1. **The question is answered and now recorded.** The verdict, the six ranked targets, the wiring and the don'ts are in the section "The answer this session gave". Evidence: that section. Scope: documentation only.
2. **A machine-checked spec of the keycodec v2 escape laws is in the repo.** File: [`lean-keycodec-laws-spike-2026-12-11.lean`](lean-keycodec-laws-spike-2026-12-11.lean), 392 lines, Lean 4.35.0 core only, no Mathlib. It proves: `unescape_escape` (`Unescape (Escape s) = s` for every input), `escape_mem` (escaped text never contains the separator), `joinSegs_injective` (a joined key decodes to exactly one tuple), `escape_lt_append`, `joinSegs_lt` and `key_lt` (keys of one family sort in tuple order), plus two `example`s that state the v1 collision as a counterexample. Supporting lemmas: `escapeByte_two`, `unescape_cons`, `takeUntil0_append`, `from0_append`, `prefix_split`, `ltB_antisymm`, `ltB_append_self`, `escapeByte_decides`, `escape_lt_append`. Evidence: `lean` exit 0 from the repo path; six `#print axioms` lines, each `[propext, Quot.sound]`, so there is no `sorry`. Reproduce with `/nix/store/y4gc7as7p7p161wsiq8r33zclw43nff8-lean4-4.35.0/bin/lean docs/status/lean-keycodec-laws-spike-2026-12-11.lean`.
3. **One claim in shipped code is refuted.** `metaengine/v4/keycodec/escape.go:15-18` says byte order is not preserved across segments with special bytes and that no single-escape scheme can preserve it. `key_lt` proves the opposite for the implemented scheme (`0x00` becomes `01 30`, `0x01` becomes `01 31`, a monotone prefix code), and the brute force agrees on 7.8 million tuples. The comment is unchanged; see section c and question 2.
4. **The toolchain question is settled by measurement.** Lean 4.35.0 is in the locked nixpkgs and already in the local store; `lake`, `leanchecker` and the core JSON module are there; a proof of this class needs nothing else and compiles in seconds. Evidence: the first five rows of the scope table.
5. **The repo anchors for the proposal are collected.** T14 is open (`TODO_LIST.md:2814`); A9 is open (`TODO_LIST.md:611`); `v2.go:10-13` says no engine calls the v2 builders yet (its status comment; `rg` finds no non-test caller of a `*V2` builder outside `keycodec`); `v2_law_test.go` pins the laws by table cases and `rapid` sampling; the 2026-06-29 brainstorm lists seven laws with "Zero of seven" checked and no `laws/` module exists; the archived testing-improvements status says T06 was already covered and T14 was not started; the routing comments at `engine_health.go:243-249` and `runtime_backend.go:302-309` state two properties in prose.
6. **Ecosystem snapshot, reported by a research subagent** (single-source unless listed in the scope table). Upstream stable is 4.36.0; core automation is `omega`, `grind`, `decide`, `simp`; `Lean.Json` is in core; nixpkgs' `leanPackages` can manage Mathlib as a Nix dependency; CSLib is a computer-science library with labelled transition systems and bisimulation but no consensus, isolation or CRDT models; no Lean to Go bridge was found; `@[implemented_by]` swaps an implementation without proving it equal; the FRO roadmap lists software verification as a headline. Cost: 1h48m53s, 67 tool calls, $0.04.
7. **One wrong sentence of the chat answer is corrected.** The answer said to model planner costs as an abstract ordered type because "most Float ops do not reduce in the kernel". That reason came from the subagent. My probe shows the opposite for 4.35.0:

   ```lean
   example : (1.0 + 2.0 : Float) = 3.0 := by rfl
   example : (1.0 + 2.0 : Float) < 3.5 := by decide
   ```

   Both pass. The recommendation stands for a different reason (IEEE semantics are the wrong subject for a routing proof), but the stated reason was false.
8. **The evidence is no longer only in `/tmp`.** The spike is attached beside this report as a byte-identical copy and compiles from its repo path. Evidence: the `cmp` and `sha256sum` row of the scope table.

## b) PARTIALLY DONE

1. **Keycodec laws: the two-segment shape is proven, the rest of the v2 family is not.** Works: items 2 and 3 of section a. Open: the four seq-suffixed builders (`MultimapKeyV2`, `LogKeyV2`, `StreamKeyV2`, `JournalKeyV2`, each ending in a `%020d` counter), the ten scan prefixes, prefix-freeness across the eleven family tags, and the string-form `StreamSeqKeyV2`. `v2.go` has 22 exported functions; 11 build full keys. Blocker: none. Effort: M.
2. **Model-to-code link: by reading only.** Works: the model is executable (`#eval key [109, 50] [[97], [0, 98]]` prints `[109, 50, 0, 97, 0, 1, 48, 98]`, which is what the expression in `MapKeyV2("a", "\x00b")` builds). Open: a Go test that runs the real `keycodec` functions on inputs generated from the Lean definitions. Blocker: none for a hand-written table, the `lake exe` oracle for generated vectors. Effort: S for the table, M for the oracle.
3. **Durable artifact: attached under `docs/status/`, not in a spec directory.** Works: the file is committed by the daemon and re-checkable with one command. Open: `spec/lean/`, `lakefile.toml`, the `check-laws` flake app and a CI leg. Blocker: owner decision (question 1). Effort: M.
4. **Planner model (T14): proposal only.** Works: the five laws and their code anchors are written down. Open: everything else. Blocker: owner decision (question 1). Effort: L.
5. **Research snapshot: seven questions answered by a subagent.** Works: the answers exist and are summarized in section a, item 6. Open: I re-verified four facts and refuted part of one; the others are single-source. Effort: S each.
6. **Harvest of this report: not done.** Works: section f is written as a ranked list with impact, effort and category. Open: the `TODO_LIST.md` rows. Blocker: the request ended with "then wait for instructions" (question 3). Effort: M.

## c) NOT STARTED

| Item                                                                                       | Why not started                                                             | Still wanted?                 |
| ------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------- | ----------------------------- |
| `spec/lean/` directory, `lakefile.toml`, `nix run .#check-laws`, CI leg                    | exploration question; a lasting non-Go dependency is an owner decision      | yes, first step of the answer |
| T14 reference model in Lean and its Go vector test                                         | same decision                                                               | yes                           |
| Law inventory theorems: snapshot equals replay, upcaster composition, envelope idempotence | ranked third; cheaper after the spec directory exists                       | probably                      |
| Pagination cursor law with an explicit premise                                             | ranked fourth                                                               | probably                      |
| State machine proofs: idempotency, tombstone and rebirth, lifecycle partition, quarantine  | ranked fifth                                                                | after targets 1 and 2         |
| `core/v5` type desk-check                                                                  | ranked sixth; useful only before T26                                        | yes, time-boxed               |
| Fix the comment at `escape.go:15-18`                                                       | the correction may relax an A9 constraint; owner call (question 2)          | yes                           |
| `TODO_LIST.md`: pointer row, decision row, A9 row annotation                               | report-then-wait instruction (question 3)                                   | yes                           |
| ADR for "Lean proves the model, vectors check Go"                                          | part of landing                                                             | yes, with the spec directory  |
| CHANGELOG and FEATURES rows                                                                | nothing shipped                                                             | not applicable                |
| benchkit duplicate declaration                                                             | another session's in-flight area; not mine to edit                          | yes, by its owner (section d) |
| `nix fmt` over the 18:57 report and, if still needed, the status index                     | another session's file; the index was being edited by that session at 06:06 | yes, by whoever owns them     |

## d) TOTALLY FUCKED UP

1. **The `benchkit/v4` test package does not compile on master, and has not for about six hours.** `parseVmHWM` is declared twice in one package: `usage.go:232` as `func parseVmHWM(status string) (uint64, bool)` and `usage_unix_test.go:118` as `func parseVmHWM(t *testing.T, status string) int64`; line 61 of the test calls the second with the first in scope. `cd benchkit/v4 && GOWORK=off go vet ./...` returns rc=1. Both declarations are in `HEAD` (`7003d2a46` at 01:07 and `fb002a244` at 23:17 on 12-10). Severity: every `go test` in `benchkit/v4` fails before the first test runs, so `#test`, `#test-race` and `#verify` are red in that module. Root cause: two sessions (the 18:57 report names workers on `usage_unix_test.go` and a usage snapshot change) added same-named helpers; no full suite ran afterwards, as that report's section d, item 3, says. Mitigation: none taken. I did not touch it: it is not my change and a session may be mid-edit.
2. **The session left its only evidence in `/tmp` for about 80 minutes.** From 04:09 to about 05:30 the proven spec existed only at `/tmp/lean-spike/KeyCodec.lean`. A reboot would have erased it and the chat answer would have had nothing behind it. Fixed while writing this report (section a, item 8). Root cause: I called the spike a throwaway and cited it as evidence in the same breath.
3. **I stated one false fact in the chat answer.** "Most Float ops do not reduce in the kernel" was inherited from the research subagent. The ten-second probe that refutes it is in section a, item 7. Severity: low, the conclusion survives for another reason. Root cause: I passed on an inherited claim without re-verifying it, with the tool that could verify it already downloaded.
4. **A shipped code comment states a false impossibility claim.** `escape.go:15-18` (in `metaengine/v4.20.0`, "escape laws"). Severity: low today, because the code assumes less than is true. It matters because the comment is in the correctness core of the pending A9 disk-format migration, and the law file beside it samples four laws and pins nothing about order. Root cause: written from intuition on 2026-10-23 and never checked. Mitigation: none; still unfixed.
5. **Three status reports in a row are unharvested and the docs freshness gate is red.** Baseline at 04:5x: 23 unharvested open §f items in the 18:57 report, rc=1. At 05:5x the default check judged the 05:05 report: 19 unharvested, rc=1. This report adds 39 open rows (`--dump-items`). Because the default check judges only the newest report, the items of the two older reports are visible only through `--audit-all`, which `.docs-gates.json` skips. Root cause: sessions write reports without harvesting (the 18:57 report's section e, item 11, says so about itself). Recorded here so the drift is not hidden by my report.
6. **`docs/status/README.md` and the 18:57 report are not dprint-clean.** At 04:5x: "2 not formatted files" and the 18:57 index row had one cell where the table has two. At 06:0x, after the 05:05 session rebuilt and padded the index and I added my row, both are still reported "not formatted". The CI format gate will flag them. I ran `dprint` only on this report, because the other session was editing the index at 06:06.
7. **The host is saturated.** Load average 140 / 163 / 151 on 32 CPUs at 05:44. `nix eval` took 77 to 88 seconds, a 392-line Lean file 20 to 45 seconds instead of about one, and the first brute force was killed. Not a repo defect, but no duration measured today is decision-grade.
8. **My own slips, no damage.** The first brute force compared every pair of 7.8 million tuples and would never have finished (killed, rewritten as an adjacent-pair check). The spike needed five compile runs for avoidable reasons: `Sep` is taken by a core typeclass, `obtain` is not in core, `List.mem_cons_self` takes no explicit arguments in 4.35.0, `if_pos` and `if_neg` are deprecated, `::` binds tighter than `++`, and a prefix-form join needs a different split lemma than a terminated one. The `decide` toy failed once on a missing `BEq`. I checked the research agent's status once although the harness says not to wait on it.
9. **Nothing of the session is in a living doc.** No `TODO_LIST.md` row, no decision row, no ADR. Until this report, about three hours of work existed only in the chat. Partly fixed by this report; the rows are still open (section f, item 1).

## e) WHAT WE SHOULD IMPROVE

What I forgot, what I could have done better, what is still worth improving:

1. **What did you forget?** To put the spike in the repo as soon as I cited it. To write this report and its index row right after the answer. To record a decision row. To re-verify the Float claim. To run `date` at the start. To model the other eleven builders before calling the keycodec laws proven. To check whether the order finding changes the A9 design before advertising it. To run one `go vet` when the benchkit errors first appeared instead of ignoring them for two hours.
2. **What is stupid that we do anyway (seen this session, not researched):**
   - Comments state theorems nobody checks. Three read today: two in the routing code (`engine_health.go:243-249`, `runtime_backend.go:302-309`) and one in `escape.go:15-18`. The third is false.
   - `v2_law_test.go:145` says "for ANY segment content" above a test that samples.
   - `v2.go` exports 22 builders and prefixes since v4.20.0 and no production code calls them (`rg`: no non-test caller outside `keycodec`) (a bridge built and not crossed; scheduled as A9).
   - Each new status report hides the previous report's unharvested items from the default freshness check, and the check that would see them is skipped in `.docs-gates.json`.
   - A test package sat non-compiling on master for six hours without anyone running the suite.
   - The status index had two row shapes at 04:5x and is still not dprint-clean at 06:0x.
3. **What could you have done better?** Probe first: a ten-line API probe should have been step one of the Lean work; it was step three, and it cost two of the five compile runs. Scope the research agent to the three questions that mattered, or skip it: of its seven answers I used a handful, and one was wrong for our version. Write the report in the same turn as the answer. Verify the benchkit errors on sight.
4. **What could you still improve?** Everything in section f. The first six items close the gaps that matter: harvest, the benchkit compile error, the owner decision, the order law as Go tests, a spec directory with a gate, and a test that ties Go to the model.
5. **Did you lie?** Not on purpose. One false statement by inheritance (Float), corrected in section a, item 7. Every claim in this report is labelled as a command output, a reading, or a subagent report.
6. **How can we be less stupid?** A comment that says "never", "always" or "no X can" needs a test, a proof file, or the word "believed". A five-minute proof gate for the small pure cores makes such sentences checkable.
7. **Ghost systems.** The spike would be one if left as it is: a proven model that nothing checks Go against. Its value exists only with the vector test and the gate, so either wire it (section f, items 5 and 6) or drop it. Pre-existing and known: the v2 keycodec family. Never built: the `laws/` module of the 2026-06-29 brainstorm; this proposal is its natural revival.
8. **Scope creep.** Partly. The question was "how could we apply Lean". A proof spike was justified: it turned a belief into a theorem and refuted a comment. The research agent was not: 1h48m for facts I mostly did not use. The blast radius before this report was zero (no repo file touched).
9. **Did we remove something useful?** No. Only my own probe files under `/tmp` were trashed.
10. **Split brains.** One created by design and three found. Created: the Lean `Escape` and `key` are a second definition of the Go codec and will drift without the vector test. Found: `escape.go:15-18` against the code's behaviour; `v2_law_test.go:145` against its sampling; the one-cell and two-cell index rows (padded by the 05:05 session; the 18:57 row keeps an empty second cell).
11. **Tests.** No Go test changed. The Lean file is checked by the kernel. The missing test is the one that runs Go against the model; section f, item 4, is the version that needs no Lean.
12. **Did I re-verify inherited claims?** Partly. Verified by command: the nixpkgs version, the store binaries, the JSON module, the Float claim (refuted), and five API facts by compiler error. Not re-verified: the other research answers, listed under "NOT verified".

Process improvements this session suggests:

13. **A spike cited as evidence is attached in the same turn** (precedent: `deriver-deadlock-stacks-2026-10-09.txt` in this directory). `/tmp` and the gitignored `build/` do not count.
14. **When adding a status report, record the previous report's unharvested count** in the scope line, because the default gate switches to the new file.
15. **For Lean here:** core only, no Mathlib; costs as an abstract ordered type; `decide` as a smoke test with its recursion-depth cost written down; the honesty line in an ADR; a kill criterion for every spec.
16. **One `go vet` per touched module before a report says "green"**, which is what the 18:57 report's section d, item 3, already asks for.

## f) Next tasks (39, ranked)

| #  | Task                                                                                                                                                                                                                                                           | Impact   | Effort | Category      |
| -- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | ------ | ------------- |
| 1  | Harvest the open §f items of the three newest reports into `TODO_LIST.md` (this one: 39 rows; 05:05: 19 flagged; 18:57: 23 flagged) (`docs-gates freshness . --pre-flight` before writing, `--land-parity` after); until then `docs-gates freshness` stays red | Critical | M      | Cleanup       |
| 2  | `benchkit/v4`: resolve the duplicate `parseVmHWM` (`usage.go:232`, `usage_unix_test.go:118`), then `cd benchkit/v4 && GOWORK=off go vet ./...`; owner is whoever is active in benchkit                                                                         | Critical | S      | Bug           |
| 3  | Owner decision on Lean in this repo (question 1): no, keycodec only, or keycodec plus planner; record it as the next free decision row in `TODO_LIST.md`                                                                                                       | Critical | S      | Documentation |
| 4  | Add the order law to the existing sampling suite, no Lean needed: `TestEscapePreservesOrder` and `TestMapKeyV2PreservesTupleOrder` in `v2_law_test.go` (`bytes.Compare` over random pairs from `adversarialSegment`)                                           | High     | S      | Quality       |
| 5  | Land `spec/lean/`: `git mv` the attachment, a dependency-free `lakefile.toml`, a flake app `nix run .#check-laws` that runs `lake build` and fails on `sorryAx`; gated on item 3                                                                               | High     | M      | Feature       |
| 6  | Tie the model to the code: a `lake exe` oracle over `Lean.Json` emits vectors, a Go table test in `metaengine/v4/keycodec` runs the real `Escape`, `Unescape` and `MapKeyV2` on them, a drift gate                                                             | High     | M      | Quality       |
| 7  | Extend the spec to the seq-suffixed families (`MultimapKeyV2`, `LogKeyV2`, `StreamKeyV2`, `JournalKeyV2`): the `%020d` tail, with the `0 ≤ seq` premise written down (negative values do not sort numerically under zero padding)                              | High     | M      | Feature       |
| 8  | ADR with the honesty line and the kill criterion: Lean proves the model, vectors check Go against it; a spec that needs more than a day of maintenance per API change is dropped                                                                               | High     | S      | Documentation |
| 9  | T14 in Lean: the planner reference model (engines, an abstract ordered cost, native-ADT support, role, quarantine) with the five laws; reword `TODO_LIST.md:2814`; gated on item 3                                                                             | High     | L      | Feature       |
| 10 | T14's Go half: randomized engine sets and expected plans exported as vectors, and a `rapid` test "plan equals model"                                                                                                                                           | High     | M      | Quality       |
| 11 | Fix `escape.go:15-18` once question 2 is answered; cite the spec file and the theorem names; if only the comment changes, keep the conservative rule and say why                                                                                               | Medium   | S      | Documentation |
| 12 | Evaluate what order preservation buys the A9 migration (`TODO_LIST.md:611`): can keyset cursors and sort orders ride v2 keys; write the verdict into the A9 row                                                                                                | Medium   | M      | Documentation |
| 13 | Prove cross-family tag prefix-freeness for the eleven v2 tags as a finite `decide` fact; `TestV1RangeUntouchedByV2` pins one pair today                                                                                                                        | Medium   | S      | Feature       |
| 14 | CI leg for `check-laws` with a cached `lake` build and no network at test time; set the budget from a quiet-box run                                                                                                                                            | Medium   | M      | Quality       |
| 15 | `lean4` in the dev shell through the locked nixpkgs (4.35.0), never through `elan` downloads; gated on item 3                                                                                                                                                  | Medium   | S      | Quality       |
| 16 | Snapshot equals replay as a theorem with the exact version boundary, the "killer law" of the 2026-06-29 brainstorm                                                                                                                                             | Medium   | S      | Feature       |
| 17 | Upcaster chain composition (`u₁₂ ∘ u₂₃ = u₁₃`) as a theorem                                                                                                                                                                                                    | Medium   | S      | Feature       |
| 18 | ADR-0044 envelope idempotence (`WrapEncode` after `UnwrapDecode`) as a theorem                                                                                                                                                                                 | Medium   | S      | Feature       |
| 19 | Pagination law: pages stitched by last-row cursor cover the dataset exactly once, given the premise "cursor key is total and rebuildable"; cross-reference `adttest.RunPaginationConformance`                                                                  | Medium   | M      | Feature       |
| 20 | Idempotency contract as an induction proof over all traces, shared by the three implementations of "Idempotent Receiver"                                                                                                                                       | Medium   | M      | Feature       |
| 21 | Tombstone and rebirth state machine proof                                                                                                                                                                                                                      | Medium   | S      | Feature       |
| 22 | Command lifecycle partition proof: rejections are never dead-lettered (`DefaultRejectionFamilies`)                                                                                                                                                             | Medium   | S      | Feature       |
| 23 | Health quarantine proof (ADR-0137): non-qualifying failures never count; no timeout reactivation                                                                                                                                                               | Medium   | M      | Feature       |
| 24 | `core/v5` type desk-check: list the Go-representable-but-illegal states of `Record.Payload{Data, Enc}` and `StreamRef`; time-boxed, before T26                                                                                                                 | Medium   | M      | Quality       |
| 25 | Note in the T14 spec: costs as an abstract ordered type, with the Float probe result recorded                                                                                                                                                                  | Low      | S      | Documentation |
| 26 | The law index the 2026-06-29 brainstorm asked for: one table with law, status (proved, sampled, unchecked) and file, under `spec/lean/README.md`                                                                                                               | Low      | M      | Documentation |
| 27 | Dated banner on the 2026-06-29 brainstorm: law status, the Lean proposal, this report                                                                                                                                                                          | Low      | S      | Documentation |
| 28 | `v2_law_test.go:145`: once item 6 lands, cite the proof file beside "for ANY segment content"                                                                                                                                                                  | Low      | S      | Documentation |
| 29 | `nix fmt` over the 18:57 report and the status index (both still "not formatted" at 06:0x)                                                                                                                                                                     | Low      | S      | Cleanup       |
| 30 | `docs-gates freshness . --audit-all` once on a quiet box; harvest what it names                                                                                                                                                                                | Low      | M      | Cleanup       |
| 31 | Archive pass: 117 live `.md` reports (115 before today's two) against a `max_unarchived` of 190                                                                                                                                                                | Low      | L      | Cleanup       |
| 32 | ROADMAP row: a Lean spec of the planner laws as the strategic follow-up to T14                                                                                                                                                                                 | Low      | S      | Documentation |
| 33 | ROADMAP row: bounded `decide` smoke tests for small state machines, with the `maxRecDepth` cost noted                                                                                                                                                          | Low      | S      | Documentation |
| 34 | Re-verify the single-source research claims before any doc cites them (upstream 4.36.0, `grind`, `bv_decide`, `leanPackages` with Mathlib, CSLib contents, Go bridge)                                                                                          | Low      | S      | Documentation |
| 35 | Check whether `lake check` (a recheck with `leanchecker`, shipped in 4.35.0) belongs in `check-laws`; the command was not run                                                                                                                                  | Low      | S      | Quality       |
| 36 | AGENTS.md bullet for `spec/lean/`: what it proves, what it does not, the gate command; gated on item 3                                                                                                                                                         | Low      | S      | Documentation |
| 37 | Quiet-box timing of the spec build before any CI budget is set (today 1.2 s to 45 s under load)                                                                                                                                                                | Low      | S      | Quality       |
| 38 | A tripwire for absolute prose in comments under `metaengine/` ("no single", "never", "cannot") that asks for a test, a proof or the word "believed"                                                                                                            | Low      | S      | Quality       |
| 39 | After any change to `escape.go`: `lean docs/status/lean-keycodec-laws-spike-2026-12-11.lean` must still print six `[propext, Quot.sound]` lines                                                                                                                | Low      | S      | Quality       |

The `decide` toy from the session, kept here because its file was not
attached. The property is arbitrary; the point is the cost of the kernel
evaluator on about a thousand short traces:

```lean
inductive Op where | put | del | tick
  deriving BEq

def allTraces : Nat → List (List Op)
  | 0 => [[]]
  | n + 1 => (allTraces n).flatMap fun t => [Op.put :: t, Op.del :: t, Op.tick :: t]

def step (present : Bool) : Op → Bool
  | .put => true
  | .del => false
  | .tick => present

def invariant (t : List Op) : Bool := !(t.foldl step false && t.all (· == .del))

set_option maxRecDepth 8000 in
example : ∀ n ≤ 6, ∀ t ∈ allTraces n, invariant t := by decide

#eval (allTraces 6).length
```

## g) Questions I cannot answer myself

1. **Lean in this repo: yes, and how far?** What I tried: I priced the first target end to end (toolchain, proof, time), so what is left is a preference, not a fact. A spec directory is a lasting non-Go dependency: a dev-shell toolchain, one CI leg, maintenance on every codec change. Answer needed: "no", "keycodec only", or "keycodec plus planner".
2. **The refuted comment and the A9 constraint.** What I tried: I read `escape.go`, `v2.go`, `v2_law_test.go` and the A9 row (`TODO_LIST.md:611`); I did not read the A9 design documents, which was out of scope for this report. The false claim sits under a constraint ("sort orders and keyset cursors ride user keys") that the migration may not need. Answer needed: (a) correct the comment only, or (b) re-evaluate the constraint inside A9.
3. **Harvest now or on instruction?** What I tried: I wrote section f with the pre-flight rule in mind and did not touch `TODO_LIST.md`, because the request ends with "then wait for instructions". State: 39 rows here, 19 flagged in the 05:05 report and 23 in the 18:57 report are unharvested; `docs-gates freshness` returns rc=1. Answer needed: "harvest all three now", "yours only", or "leave".
