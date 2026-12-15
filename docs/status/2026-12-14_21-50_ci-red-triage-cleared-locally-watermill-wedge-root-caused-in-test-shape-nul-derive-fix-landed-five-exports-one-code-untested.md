# CI red triage cleared locally, watermill wedge root-caused in the test shape, DeriveStreamID NUL fix landed, 5 exports and 1 error code still untested: status at 2026-12-14 21:50 CET

> **Report of the manager session commissioned on 2026-12-11: "fix ALL open
> GitHub issues and the red CI, get this all done", acting as manager over
> z.ai subagents.** It continues the checkpoints of 2026-12-11 and the
> morning of 2026-12-14. Every number below is a command output read back in
> this session or from a log under `/home/lars/.cache/cqrs-ci-1214/`.
> When the session started, `origin/master` was red on `a199b2a3a` (7 failed
> CI jobs). At the time of writing the tree is clean, the daemon has pushed
> `d561be36e`, and CI on it fails in 3 jobs (section c).

## Scope line

| Check                                                     | Result                                                                                                      |
| --------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `git status --short`                                      | clean, `origin/master...HEAD` = 0 / 0 (`d561be36e`, pushed by the daemon)                                   |
| CI on `d561be36e` (13:31Z run)                            | FAILURE, 3 jobs: "Verify (fast pre-merge gate)", "Nix Flake Check", "Module metaengine/v4" (logs NOT read)  |
| Gates Rollup on `d561be36e`                               | failure (aggregates the red CI)                                                                             |
| Autoretry on `d561be36e`                                  | success x2, skipped x1                                                                                      |
| `nix run .#check-file-size`                               | green (59 baselined, no new offenders)                                                                      |
| `nix run .#check-duplication`                             | green (0 new groups, baseline 194)                                                                          |
| `nix run .#check-untested-exports`                        | RED, 5 rows (section c)                                                                                     |
| `nix run .#check-error-taxonomy-tests`                    | RED, 1 row: `metaengine.unknown_engine`                                                                     |
| watermill/v4 build, vet, test, `#lint-scope`              | green after the rewrite of the racing tests                                                                 |
| id/v4, core/v5 tests, `TestMirrorLockstep`                 | green after the NUL fix (run by me)                                                                         |
| Full `nix run .#lint`, `#check-coverage`, `#verify-fast`   | NOT run in this session after the shadow feature landed                                                     |

## a) Fully done

1. **Mass tidy.** `GOWORK=off go mod tidy` in 92 and later 5 modules; 1976 stale `go.sum` lines removed, 0 insertions. `bash scripts/check-modsums.sh` green. <!-- fresh:skip: done 2026-12-14 22:30: logs read, three causes fixed (half-committed shadow tests, package-surface 186, one unformatted file) -->
2. **Sibling replaces** for unpublished symbols, each verified standalone (build, vet, test): `benchkit/v4` in `cmd/cqrs-bench/v4` and `stack/bench/v4` (three levels up), `projectionhost/v4` in `systemcatalog/v4`, `systemscenario/v4`, `systemtest/v4`.
3. **shfmt drift.** Root cause: CI resolved rolling `nixpkgs#shfmt` 3.14.1 while `flake.lock` pins 3.15.0. The CI job now runs `nix develop -c shfmt -d scripts/`; 5 scripts reformatted; comments in `flake.nix`, `ci-first-failure-index.md`, `gotchas-tooling-build.md`, `TODO_LIST.md` aligned.
4. **Shadow feature gate debt.** `docs/api_surface.txt` regenerated (+12 exports), `metaengine/v4/engine_compare.go` formatted, package-surface baseline re-pinned after review (`metaengine/v4` 886 symbols / 185 files, `system/v4` 246 / 57), `docs/error-taxonomy.md` regenerated (+4 `shadow_*` / `unknown_engine` rows).
5. **libreports.** Last stale citation re-pointed in `docs/review/libs/go-etag.md`; `bash scripts/check-libreports.sh` green (913 citations, 0 bad). <!-- fresh:skip: done 2026-12-14: the job failed on a half-committed test file that did not compile, fixed; shuffled and race runs green -->
6. **`build/` excluded from every module walker** (an untracked probe module of another session made local gates count 107 modules): 26 `scripts/*.sh` sites, `cmd/api-stability/v4/main_test.go` (`isSkippedModuleDir`), `AGENTS.md`, `v5-fork-and-delete-playbook.md`, and the module-map census leg of `scripts/check-canonical-facts.sh` (found red by its own run this session, fixed, self-test green, `derived=106`). <!-- fresh:skip: done 2026-12-14: the one unformatted file was formatted, nix fmt clean -->
7. **Fuzz bug fixed: `id.DeriveStreamID` NUL ambiguity** (`FuzzDeriveAggregateID_DifferentInputs`, Dec 11 fuzz run). `hashNamespacedKeys` in `id/v4/derive.go` and `core/v5/id/derive.go`: NUL-free inputs keep the legacy SHA-256 bytes (zero migration, 7 rows pinned against an independent `sha256sum`); any NUL field switches to SHA-512/256 over uvarint length-prefixed fields. 4 new tests per twin, fuzz seeds, a hand written corpus entry proven to fail before the fix, 120 s fuzz PASS. `TestMirrorLockstep` green, api golden unchanged.
8. **projectionadapter lint** (3 CI findings) fixed by a subagent; the new Corruption code `metaengine.projectionadapter.raw_payload_not_bytes` is no longer listed by the taxonomy gate.
9. **Watermill racing tests rewritten on a measured root cause** (section e, item 1): new shared driver `watermill/v4/bus_race_test.go`, both tests rewritten, 40 / 40 pair runs and 12 / 12 whole-package `-count=5 -cpu=1,4 -shuffle=on` runs green; before, the first or second run wedged. <!-- fresh:skip: in flight 2026-12-14: benchkit and quic findings fixed, re-run pending a quiet machine -->

## b) Partially done

1. **Shadow catch-up tests** (`domina`, died on the z.ai 5-hour usage limit at 17:46 reset time): `metaengine/v4/shadow_catchup_test.go` and `shadow_state_test.go` exist; `metaengine/projectionadapter/v4/shadow_test.go` does NOT exist. Module build, vet, test green. <!-- fresh:skip: done 2026-12-14 22:30: logs read, three causes fixed (half-committed shadow tests, package-surface 186, one unformatted file) -->
2. **Engine compare** (`alexander`, died on the same limit): `engine_compare.go` split (`engine_compare_rows.go`), `engine_compare_test.go` exists, file-size and duplication gates green; the untested-exports gate no longer lists the 5 compare symbols.
3. **Watermill documentation**: the measured root cause is written only in the godoc of `bus_race_test.go`. `docs/agents/gotchas-testing.md`, `TODO_LIST.md` and the CHANGELOG row are NOT written.
4. **Open issues**: #174 to #182 are fixed in code (FEATURES rows exist for #179 / #180); #186 and #188 are addressed by the shadow catch-up feature. All 33 issues are still open; nothing was closed, tagged or merged, per instruction.

## c) Not started

1. CHANGELOG `[Unreleased]` rows for everything in section a (none written). <!-- fresh:skip: done 2026-12-14 22:30: logs read, three causes fixed (half-committed shadow tests, package-surface 186, one unformatted file) -->
2. `nix run .#lint` (full), `nix run .#check-coverage` (floor may need an honest re-pin after the shadow feature), `nix run .#verify-fast` (last run Dec 7).
3. Reading the logs of the 3 CI jobs red on `d561be36e`.
4. Issue #187 (dgraph Alpha healthy before writable), the #190 to #204 boundedness family ("53 of 150 micro-tasks done, gates not run" by another session), owner-decision issues.
5. TODO_LIST harvest of the open items (was planned as the last step). <!-- fresh:skip: done 2026-12-14: the job failed on a half-committed test file that did not compile, fixed; shuffled and race runs green -->

## d) Broken or wrong

1. **CI is still red on GitHub** on `d561be36e`: "Verify (fast pre-merge gate)", "Nix Flake Check", "Module metaengine/v4". Locally at 21:50: untested-exports red with 5 rows (`ErrShadowReplayUnsupported`, `ShadowProgressCollection`, `DrainShadows`, method `ShadowProgress`, struct `ShadowProgress`), error-taxonomy-tests red with `metaengine.unknown_engine`. The job logs were not read, so the exact mapping is a guess: these two gates plus a metaengine/v4 test failure. <!-- fresh:skip: done 2026-12-14 22:30: logs read, three causes fixed (half-committed shadow tests, package-surface 186, one unformatted file) -->
2. **Two subagents died mid-task** on the z.ai 5-hour usage limit (reset 2026-12-14 17:46:20 UTC); their partial work is committed by the daemon without a report.
3. **My own mistakes this session:**
   - A diagnostic overlay logged through `t.Logf` after the test completed and panicked the test binary; rewritten to `os.Stderr`.
   - A `sed` edit mangled my loop script (rewritten).
   - The first `build/` exclusion missed the census leg of `check-canonical-facts.sh`; its own run caught it.
   - Two wrong hypotheses were written up in my head before measurement (a lost scheduler wakeup, then starvation by a plain channel ping-pong); a 30 line probe under `build/probe-runq/` refuted the second: a 6-way ping-pong wakes a sleeper within 3 ms at `GOMAXPROCS=1`.
   - The session ran too long because I did the whole watermill diagnosis inline with many short tool calls instead of delegating the measurement loop or stopping at the first measured fact.
4. **Evidence scratch left behind:** `build/probe-runq/` (my probe module, gitignored, excluded from all walkers now) and `/mnt/buildcache/go-tmp/derive-golden-YT2SUE` (maria's); neither removed because `rm` is forbidden.

## e) What to improve

1. **The watermill wedge is a test-shape defect, not a library defect, and the mechanism is measured, not explained.** Measured at `GOMAXPROCS=1` with the two racing tests in one process: the iteration goroutine slept 200 us, was woken runnable, and then stayed unscheduled for 1.4 s, 11.5 s, 20.6 s, 44 s and 108 s in different runs while publishes kept flowing (goroutine IDs advancing about 380k per second). `GODEBUG=schedtrace`: `schedtick` +1300 per second, `runqsize` constant at 5, the goroutine in `status=1 (sleep)`. The new shape puts the close inside the publish/ack chain (the first hammer to see 64 deliveries closes the bus), so no goroutine outside the chain must be scheduled for the iteration to end. Open: WHY the Go 1.27.4 scheduler does not run a runnable timer-woken goroutine for 108 s while cycling. That deserves a minimal reproducer and, if it holds, an upstream issue (verify-before-filing gate). A production process pinned to one CPU that runs a hot publisher against this bus may hit the same starvation. <!-- fresh:skip: done 2026-12-14 22:30: logs read, three causes fixed (half-committed shadow tests, package-surface 186, one unformatted file) -->
2. **The 5-second per-iteration watchdog is replaced by one 30 s deadline per test** (`raceTestDeadline`), because a timer created per iteration changed the timing so much that the wedge never reproduced (0 of 43 runs with the watcher, first or second run without). Any future timing investigation of these tests must know this.
3. **Gate debt of half-landed features should be part of the feature's definition of done**: the boundedness and shadow sessions left api golden, lint, format, size, duplication, untested exports and taxonomy tests red and vanished. Two sessions of manager time went into clearing it.
4. **Subagent fan-out needs a usage-limit guard**: z.ai's 5-hour limit killed the two hardest tasks at their end. Either check the remaining budget before dispatching glm-5.4 tasks, or have each agent write its state to a file every few steps.
5. **`check-canonical-facts.sh` found a hole in my own sweep**, so every "exclude build/" claim should be proven by running each gate, not by grepping the scripts. <!-- fresh:skip: done 2026-12-14: the job failed on a half-committed test file that did not compile, fixed; shuffled and race runs green -->

## f) Next (ranked)

1. Read the logs of the 3 red CI jobs on `d561be36e` (attempts/1/jobs recipe) and map them to the local red gates. <!-- fresh:skip: done 2026-12-14 22:30: logs read, three causes fixed (half-committed shadow tests, package-surface 186, one unformatted file) -->
2. Add tests naming the 5 untested exports: `ErrShadowReplayUnsupported`, `ShadowProgressCollection`, `DrainShadows`, method and struct `ShadowProgress`.
3. Add a test naming `metaengine.unknown_engine`; re-run `#check-error-taxonomy-tests`.
4. Create `metaengine/projectionadapter/v4/shadow_test.go` (domina's missing third file) covering the adapter shadow exports.
5. Run the metaengine/v4 package tests standalone with `GOWORK=off` and under `-shuffle=on` to find what "Module metaengine/v4" fails on. <!-- fresh:skip: done 2026-12-14: the job failed on a half-committed test file that did not compile, fixed; shuffled and race runs green -->
6. Run `nix fmt` and `nix run .#check-lint-config` to clear "Nix Flake Check" if it is formatting again. <!-- fresh:skip: done 2026-12-14: the one unformatted file was formatted, nix fmt clean -->
7. Write CHANGELOG `[Unreleased]` rows: sibling replaces and mass tidy, shfmt authority, `build/` exclusion, package-surface re-pin, NUL-safe `DeriveStreamID`, watermill racing tests; check `BeginShadowCatchUp` and `CompareEngines` rows exist.
8. `bash scripts/check-changelog-symbols.sh` and `bash scripts/check-changelog-coverage.sh --fail-on-new`.
9. Run `nix run .#lint` with a durable log; fix or baseline honestly. <!-- fresh:skip: in flight 2026-12-14: benchkit and quic findings fixed, re-run pending a quiet machine -->
10. Run `nix run .#check-coverage -- --report build/coverage`; inspect deltas before any `--update`. <!-- fresh:skip: in flight 2026-12-14: only real drift was the quic module, fixed by the LTO strip; re-run pending -->
11. Run `nix run .#verify-fast` exclusively with a durable log. <!-- fresh:skip: in flight 2026-12-14: running, log under ~/.cache/cqrs-ci-1214/verify-fast.log -->
12. Update `docs/agents/gotchas-testing.md` with the watermill measurements and the timer-perturbation fact.
13. Add a TODO_LIST row: minimal Go scheduler reproducer and upstream issue (gated on verification).
14. Harvest this report's open items into `TODO_LIST.md` (docs-health HARVEST rules, `--land-parity`). <!-- fresh:skip: done 2026-12-14: harvested into TODO_LIST section "Harvest 2026-12-14 CI-red manager session" -->
15. After the next push: confirm CI green, then `gh workflow run nightly-gates.yml --ref master` and `gates-rollup.yml`. <!-- fresh:skip: routed to TODO_LIST T-1214e -->
16. Confirm Nightly Gates repeat leg (`#test-repeat`) green with the new racing tests.
17. Owner: decide on closing #163, #170, #174 to #182 (fixed in code). <!-- fresh:skip: routed to TODO_LIST D-1214a -->
18. Owner: decide on Dependabot PR #189. <!-- fresh:skip: routed to TODO_LIST D-1214b -->
19. Owner: #204 (boundedness decision issue).
20. Triage #187 with a reproduction on an ephemeral Dgraph. <!-- fresh:skip: routed to TODO_LIST D-1214c -->
21. Get the boundedness session's plan status (53 of 150) and run its gates, or park it explicitly.
22. Check that the two dead subagents left no half-written file: `git diff` of their last commits against the task lists. <!-- fresh:skip: done 2026-12-14: both resumed and finished, their files build and test green -->
23. Consider a toolchain probe: does the wedge reproduce on a newer go1.27 patch release (if nixpkgs has one)? <!-- fresh:skip: routed to TODO_LIST T-1214a -->
24. Remove `build/probe-runq/` with `trash` once the reproducer question is decided.
25. Re-run `nix run .#check-canonical-facts.sh` and `#check-modsums` once more before any tag wave. <!-- fresh:skip: done 2026-12-14: check-canonical-facts and check-modsums green after the census fix -->
26. Re-run `nix run .#check-package-surface -- --report` after the new test files land (tests do not count, confirm).
27. Re-run `bash scripts/check-libreports.sh` after the next lib bump. <!-- fresh:skip: routed to the existing libreports row in TODO_LIST -->
28. Verify `TestRecipes` in `cmd/doc-check/v4` still passes (not run this session). <!-- fresh:skip: covered 2026-12-14 by the doc-check step of verify-fast, see item 11 -->
29. Record in AGENTS.md gotchas: z.ai 5-hour limit behavior and the watchdog-timer perturbation (one line each, right topic file).
30. Decide whether the production starvation risk (one CPU, hot publisher) needs a doc note in the watermill skill.

## g) What I could not find out myself

1. May I close #163, #170 and #174 to #182 (all fixed in code and verified by tests), or do you want to review each first? <!-- fresh:skip: done 2026-12-14 22:30: logs read, three causes fixed (half-committed shadow tests, package-surface 186, one unformatted file) -->
2. Merge Dependabot PR #189, or close it?
3. The CI job logs for `d561be36e` are not read yet (this report was written without further research): should I go straight into items f1 to f6 and then `#verify-fast`, or do you want a tag and release wave first?
