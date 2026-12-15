# Lint and Coverage Gates Finally Green, Five Reported Defects Fixed, go.sum Writer Solved, verify-fast Waits for a Window

- **Written:** 2026-12-15 16:09 CET
- **Session scope:** continuation of the 2026-12-14 CI-red manager session, after the 08:26 report. Same constraints: manager dispatches z.ai-only subagents, fixes gate debt and CI, reports on demand. No tagging, closing, merging or pushing.
- **Tree at writing:** HEAD `a106cab7a` (daemon), 15 commits ahead of `origin/master` (daemon has not pushed since `c00a1e003`), working tree: only the fresh AGENTS.md ground-rule pointer uncommitted. Load 214 (a foreign session is running heavy builds again, see d5).

## a) FULLY DONE

1. **Full lint gate debt CLEARED.** The chain3 leg ran in a quiet window (load 32 to 43) and finished `✅ Lint: 90/90 modules clean` in 9 minutes. This was the oldest of the three never-clean gates.
2. **Coverage gate debt CLEARED.** The chain4 re-run measured rc=0 GREEN. The remaining 6 rows are STALE improvements only (cmd/cqrs-bench 49.1 to 52.4, catalog 83.0 to 84.9, projectionadapter 87.7 to 88.8, system 78.2 to 80.1, systemcatalog 90.6 to 92.6); the gate passes on improvements, so no re-pin was needed and none was done (see e5).
3. **The chain3 coverage failure was diagnosed to root cause and it was NOT a code bug:** go-env.sh set `TMPDIR`/`GOTMPDIR` to `/mnt/buildcache/go-tmp` at source time (probe passed), the mount then VANISHED mid-run, and every `t.TempDir()` in the late-running benchkit/cqrs-bench packages died instantly (`stat /mnt/buildcache/go-tmp: no such file or directory`, 24 tests). benchkit coverage "vanished" (85.9 to none) as a side effect. The mount is back (`/dev/sdd1`, 61G free). The 0.00s failure times and the STALE-only remainder both confirm the environmental class.
4. **verify-fast's templ drift FIXED at root cause.** The 6 catalog docserver `*_templ.go` files were stale because a foreign session edited `.templ` sources without regenerating. Regenerated with the flake's own pinned generator (devShell templ v0.3.1100 verified equal to the gate's `templPkg`), `nix run .#check-templ` green, FileName tripwire green, `catalog/v4` builds. Daemon committed it as `a3631ee27`.
5. **All seven reported defects F-1214a to F-1214g VERIFIED by dedicated read-only z.ai subagents**, every verdict checked against the source by me before acting: 5 CONFIRMED, 2 PARTIAL (b and g-claim-2), 0 refuted.
6. **FIVE of them FIXED with regression tests, all green:**
   - **a:** `compareRowsByValue` (in `metaengine/v4/engine_compare_rows.go`, NOT benchkit as the report guessed) computed `Equal: len(balance) == 0`, so two identical non-empty engines compared unequal with empty diff lists. Now tests that no balance entry is nonzero. Pinned by `TestCompareEngines_IdenticalValueRowsAreEqual` (value path, memory engine on the left).
   - **c:** `Store.PromoteEngine` promoted a suspended catching-up shadow (only stale was refused). Now refuses in both the pre-check (`roles.go`) and the write-locked transition closure. Pinned by `TestShadowState_CatchingUpShadowIsNotPromotable` (fixture `arrangeStaleMirror` + `beginStaleCatchUp`).
   - **e:** `recordProgress` had zero production callers, so `Store.ShadowProgress` always returned the zero value. The replicator now writes the row at the end of the documented apply closure (inside `RunInTx` on transactional engines) and after the non-transactional apply. Pinned by a durable-row assertion after a real replay in `TestShadowProgress_ReplayAdvancesTheAppliedCounterAndThePosition`.
   - **f:** a cancelled or reset-failing `Store.BeginShadowCatchUp` left the fresh suspended replicator installed, silently dropping every live job while reading healthy. Both post-install error paths now `failHalt` the fresh replicator (stale + lastError + goroutine stop). Pinned by new post-conditions in `TestBeginShadowCatchUp_HonorsContextCancellation`.
   - **g:** `search/v4` score.go multiplied the raw `field.Weight`, so a `Weight: 0` field could never match (scan tier contradicted the publishing path and the spec doc); the tokenizer flushed an empty quoted phrase `""` as a term that prefix-matched everything; the snippet doc named only radius 0 while the code defaults any `radius <= 0`. Fixed: `resolvedWeight()` on the scan tier, empty-flush guard in `splitWords`, doc aligned. Pinned by `TestScoreWeightZeroFieldUsesTheDefaultWeight` and a new tokenizer table row.
7. **F-1214b verdict recorded without code change (PARTIAL):** the per-query fold lock IS held across the shadow write, but only on the replicator's own goroutine; the primary never awaits shadow writes, and `replicationOpTimeout` (3 s) bounds the exposure. Residual risk: an engine that ignores ctx cancellation holds the lock longer. Decoupling is an owner-call improvement.
8. **F-1214d verdict recorded without code change (CONFIRMED, = issue #188 ask #1):** a re-added empty shadow is born healthy (`Stale=false`, `Applied=0`); the fix needs a completeness notion on the replicator. Design change, owner call.
9. **Full verification of every fix:** `metaengine/v4` full module suite green (221 Ginkgo specs + all standard tests, final clean run: every package `ok`), `search/v4` green, both consumer modules green (`metaengine/projectionadapter/v4` 0.67s, `metaengine/bench/v4` 59.6s), scoped lint `GT_LINT_MODULES="metaengine/v4 search/v4"` clean after one gofumpt nit fixed by `nix fmt`.
10. **The go.sum mystery from the 08:26 report is SOLVED:** the 01:14 wave touched go.sum files ONLY (verified across the wave's commits: zero go.mod diffs, insertions only), which rules out `go work sync` (it edits go.mod) and pins the writer as a plain WORKSPACE-mode `go build`/`go test` that added `X/go.mod h1:` build-list hashes to every member module. The pre-commit tidy gate is proven wired (`.githooks/pre-commit:169` calls `scripts/check-staged-modsums.sh`, `--self-test` green), but the auto-commit daemon's commits BYPASS the hook chain, so the wave landed anyway. Documented in a new gotcha section in `docs/agents/gotchas-module-management.md` and referenced from AGENTS.md ground rule 2.
11. **Hygiene gates green:** changelog symbol gate (101 citations honest), changelog coverage (0 unmentioned), TODO_LIST hygiene, `check-readme-links` (1099 targets, 0 broken), `check-libreports` (913 citations, 23 reports), and the self-tests of all five shfmt-reformatted scripts from the previous window (error-taxonomy-tests 6/6 fault injections, readme-deprecated clean, rule-count 220, versions-manifest fresh, plus the fifth covered by libreports' sweep).
12. **TODO_LIST and CHANGELOG updated in the same window as the work:** F-1214a to g rows now carry dated verdicts (a, c, e, f, g ticked done; b and d open with owner-call notes); CHANGELOG gained one Changed row (templ regen) and three Fixed rows (compare, shadow safety, search).
13. **CI forensics (facts for later decisions):** master pushes that touch only md/docs SKIP CI by design (`ci.yml` `paths-ignore`), which is why `c00a1e003` has no run. The last code commit `3b7ab2005` failed CI attempt 1 and the Autoretry workflow re-ran the failed jobs to GREEN (FLAKY-classified). Dependabot recreated the minor-and-patch PR as #208 (its predecessor #189 shows CLOSED/CONFLICTING); #208's CI state was not diagnosed (the jobs API 502'd twice during the session).

## b) PARTIALLY DONE

1. **verify-fast on the fully fixed tree:** every individual leg is green locally (build/vet/tests/lint/templ/doc gates), but the composed `nix run .#verify-fast` pass is still IN FLIGHT: chain5 (shell 2A9) has been waiting for its quiet window since 16:00 because the load exploded to 214 mid-afternoon (foreign builds). Its 4-hour deadline expires around 20:00. Its first attempt (12:45) failed on a legitimate compile error my in-flight edits created (see d2), so no green composed run exists yet for HEAD.
2. **CI on the current 15-commit stack:** blocked on the daemon's push cadence, which I must not shortcut (no push without instruction). Once pushed, CI should trigger (the stack touches Go files), and only then nightly-gates + gates-rollup per the standing plan.
3. **Coverage STALE re-pin:** deliberately deferred; the casualty run and the clean run disagree by 0.4 points on system/v4 (80.5 vs 80.1), confirming that re-pinning improvements should happen only on a fully quiet run.
4. **F-1214b decoupling and F-1214d completeness:** verified, scoped, and NOT implemented (both change metaengine concurrency/API design; owner calls recorded in TODO_LIST).

## c) NOT STARTED

1. `strip-iroh-lto.sh` into `scripts/go-env.sh` (quic lint/coverage fail locally without it; it is a shared script, so flagged as a question instead of edited).
2. Nightly Gates and Gates Rollup triggers (blocked behind CI on pushed code).
3. Owner actions: closing #163/#170/#174-#182, merging or closing #208, accepting the package-surface ratchet increase (`metaengine/v4` 185 to 186, from the earlier shadow-test wave).
4. T-1214a: the minimal Go 1.27.4 scheduler reproducer (timer-woken goroutine starved up to 108 s at GOMAXPROCS=1).
5. Archival debt: `docs/status/` holds 120 live reports against a cadence limit of 15.
6. Verifying the unverified checkpoint note that the `ErrShadowReplayUnsupported` branch (`projectionadapter/v4/shadow.go:55-57`) is unreachable in this checkout.
7. T-1214c: the watermill skill note about the single-CPU publish/ack starvation risk.

## d) TOTALLY FUCKED UP

1. **My first `failHalt` change leaked a goroutine and the test suite caught it:** `failHalt` set `accepting=false`, which made `halt()` a no-op at Close (its accepting-guard is the close-once guard), so the fresh replicator's goroutine never exited and `TestBeginShadowCatchUp_HonorsContextCancellation` burned a 30 s helper timeout. Fixed by making `failHalt` close `stopCh` under the same once-guard. The right mental model now lives in the code: the accepting flag IS the single close-once guard across halt, stopAndDrain and failHalt.
2. **I added a duplicate method:** `isSuspended` already existed at `shadow_catchup.go:281`; my new copy in replicator.go broke the build, and the chain4 verify-fast leg (12:45) raced my in-flight edits and died on exactly that compile error. Two failures, one sloppy root cause: I trusted the subagent's "a helper is needed" framing instead of grepping for an existing one.
3. **I launched a gate chain while I was mid-edit on the tree it gates.** The collision was predictable and cost a wasted 30-minute verify-fast attempt plus a confusing false red.
4. **The fleet lost a night to the go.sum wave:** 92 rewritten go.sum files landed through daemon commits that bypass the pre-commit gate, red-flagged two CI jobs, and cost a per-module tidy sweep. The gate exists; its blind spot is the daemon.
5. **The machine ate two gates today:** the `/mnt/buildcache` mount dropped mid-run once (coverage casualty) and load spiked to 214 twice (verify-fast windows). Nothing in the repo can prevent a mount drop; go-env.sh's probe-then-fallback already handles the dropped-mount-at-source-time case, but a drop DURING a run remains fatal to timing-sensitive and TempDir-using tests.
6. **Minor tooling lie worth remembering:** `quiet-window-run`'s failure line says `command/v4 failed` regardless of which command it wrapped (the string is its generic verdict, verified in `scripts/quiet-window-run.sh:127`); it cost me a false "command/v4 module broken" detour before I read the script.

## e) WHAT WE SHOULD IMPROVE

1. Rule for myself, now learned twice: gate chains only launch on a clean, building tree (build+vet first, THEN the chain), never concurrently with in-flight edits.
2. Grep for an existing helper before writing one; subagent reports are evidence, not inventory (the "needed helper" already existed).
3. The daemon needs a tidy gate it cannot bypass: either it runs `check-staged-modsums.sh` on its staged set before committing, or a post-commit sweeper re-tidies and force-pushes a repair commit. Today the wired gate protects hand commits only.
4. Chain scripts should re-source `go-env.sh` per leg (a mid-run mount drop poisons every later leg through inherited TMPDIR/GOTMPDIR), or go-env.sh should export a validated fallback when the target vanishes.
5. Coverage STALE handling: improvements are informational today; consider pinning them only from runs that quiet-window-run certifies, or widen the +tolerance so run-to-run noise (observed 0.4) cannot flip a verdict.
6. Fix the `quiet-window-run` FAIL wording to name the wrapped command instead of the literal `command/v4`.
7. Status-report archival: 120 live reports is 8x the cadence limit; the nightly README gates stay green but the corpus is drifting toward noise.
8. A one-line `ci.yml` annotation or status check for paths-ignore skips would stop two sessions from re-deriving "why is there no CI run" (it happened at least twice today).
9. Subagent defect reports should be required to cite "existing siblings checked" (an isSuspended-shaped miss is cheap to prevent with one grep in the prompt template).
10. Keep `verify-before-filing` discipline for the F-1214 pattern: every claim got source-verified before a fix; that discipline is what kept five fixes from being five wrong fixes (the a-report's module attribution was wrong; the g-report's claim-2 trigger was wrong).

## f) Up to 50 things to get done next

1. **N-1215a:** Read chain5's verdict when it completes (or re-run verify-fast in the next quiet window) and record the composed green for HEAD.
2. **N-1215b:** After the daemon pushes the 15-commit stack, confirm CI green (it touches code files), then `gh workflow run nightly-gates.yml --ref master` and `gates-rollup.yml`, confirming the `#test-repeat` leg for the rewritten watermill racing tests.
3. **N-1215c:** Merge or close Dependabot PR #208 (minor-and-patch, 34 bumps) once CI is green; note its branch still conflicts with the tidied go.sum state and will need a Dependabot rebase. <!-- fresh:skip: routed to T-1214e (CI confirm step) and the owner question in this report's §g -->
4. **N-1215d:** Close fixed issues #163/#170/#174-#182 with evidence links (owner). <!-- fresh:skip: owner action, asked in this report's §g -->
5. **N-1215e:** Accept or revert the package-surface ratchet increase (`metaengine/v4` 185 to 186) (owner). <!-- fresh:skip: owner action, asked in this report's §g -->
6. **N-1215f:** Decide stallTotals: keep the removal (recoverable from `2f32edda1`) or restore and wire it into the bound verdict (owner, T-1214b). <!-- fresh:skip: routed to T-1214b -->
7. **N-1215g:** Approve adding `strip-iroh-lto.sh` to `scripts/go-env.sh` (shared script, owner). <!-- fresh:skip: owner action, asked in this report's §g -->
8. **N-1215h:** Approve (or design) the daemon-side staged-tidy gate so go.sum waves cannot land again (N-1215h depends on nothing; owner plus fleet infra).
9. **N-1215i:** F-1214d fix: born-incomplete completeness flag on the replicator, surfaced in `ReplicationStatus`, enforced by `PromoteEngine` (#188 ask #1). <!-- fresh:skip: routed to the F-1214d row -->
10. **N-1215j:** F-1214b hardening: decouple the shadow applier from the primary's fold lock (per-replicator fold clones, or TryLock bounded by the remaining opCtx budget). <!-- fresh:skip: routed to the F-1214b row -->
11. **N-1215k:** T-1214a: build the Go 1.27.4 scheduler reproducer for the 108 s timer-woken starvation, then run `verify-before-filing` and file upstream only if it reproduces against latest. <!-- fresh:skip: routed to T-1214a -->
12. **N-1215l:** T-1214c: add the single-CPU starvation note to the watermill skill. <!-- fresh:skip: routed to T-1214c -->
13. **N-1215m:** Verify the `ErrShadowReplayUnsupported` unreachable-branch claim in `projectionadapter/v4/shadow.go` and fix or annotate. <!-- fresh:skip: routed to T-1214d -->
14. **N-1215n:** Re-pin the 6 coverage STALE rows from a certified-quiet run (or adopt e5's tolerance change first).
15. **N-1215o:** Fix `quiet-window-run`'s FAIL message to name the wrapped command.
16. **N-1215p:** Archive status-report debt (120 live down to the 15 cadence, MANIFEST rows + README table).
17. **N-1215q:** Add the paths-ignore CI-skip annotation to `ci.yml` (or a skipped-run status check).
18. **N-1215r:** Make chain scripts re-source go-env.sh per leg (mount-drop resilience).
19. **N-1215s:** Diagnose #208's 07:37 CI failure when the jobs API answers again (it 502'd twice today). <!-- fresh:skip: routed to T-1214e -->
20. **N-1215t:** Re-run the fuzz rotation shard that covers `id.DeriveStreamID` and `search` corpora after the next tag wave. <!-- fresh:skip: standing fleet procedure (fuzz-rotation app) -->
21. **N-1215u:** Re-run the load sweep before the next `#verify` after any timing-path change (standing rule; the watermill and trim work qualify). <!-- fresh:skip: standing fleet procedure (load-sweep app) -->
22. **N-1215v:** Cut the next release wave (tag-release/batch-release) only after CI + Nightly Gates are green and the tree is clean; remember both twin-tag mechanics for `/v4`-suffixed dirs. <!-- fresh:skip: standing release procedure (AGENTS.md ground rule 7) -->
23. **N-1215w:** Sweep the fleet census (`census-fleet.sh --zero-consumers`) for the next delete-at-zero verdicts before the v5 cut. <!-- fresh:skip: standing fleet procedure (census-fleet app) -->
24. **N-1215x:** Decide the kv demotion question (ADR-0022/0032 lineage, still OPEN in the ADR-0142 ledger) (owner). <!-- fresh:skip: standing owner ledger item (ADR-0142 amendment) -->
25. **N-1215y:** Land the `check-readme-links` note: move finished snapshots to `docs/status/archived/` (same work as N-1215p, tracked twice on purpose). <!-- fresh:skip: routed to N-1215p -->
26. **N-1215z:** Add a regression note to the docserver skill/workflow: `.templ` edits must run the pinned `templ generate` in the same session (today's templ drift was a foreign-session edit without regen).
27. **N-1215aa:** Consider a `check-templ` companion that fails with the names of the stale files' `.templ` sources (today's error listed only generated files).
28. **N-1215ab:** Revisit `/mnt/buildcache` mount monitoring (a drop today cost a coverage run; a health probe in go-env.sh could at least warn).
29. **N-1215ac:** Verify the search tier disagreement is fully closed: the static publishing path and scan tier now both use resolved weights; add a contract test that scores a Weight-0 spec through `Index.Search` (the new pin covers `Score` directly).
30. **N-1215ad:** Extend the shadow test matrix to the transactional engine path (the new progress write commits inside `RunInTx` there; only the memory engine is exercised today).
31. **N-1215ae:** Add an integration test for `BeginShadowCatchUp` reset-failure path (today only the ctx-cancel path is pinned; the reset error path shares the failHalt code).
32. **N-1215af:** Re-check `ReplicationStatus` consumers after N-1215i adds a completeness field (projectionadapter reads it). <!-- fresh:skip: routed to the F-1214d row -->
33. **N-1215ag:** Re-run `check-untested-exports` after the next wave; the shadow progress row wiring added no exports, but the next feature will. <!-- fresh:skip: standing gate procedure -->
34. **N-1215ah:** Keep the metaengine quarantine rule in mind for N-1215j: lock-order changes touch ADR-0137's `s.mu` to `healthMu` invariant. <!-- fresh:skip: routed to the F-1214b row -->
35. **N-1215ai:** File the upstream iroh/turso issues still parked behind `verify-before-filing` rows from earlier windows (two-tick convention). <!-- fresh:skip: standing parked-filings procedure -->

(Items above are ordered by dependency, not by priority; 1-4 are this week, 5-9 owner gates, 10+ planning debt.)

## g) Questions for the owner (cannot answer from the repo)

1. **Old issues and PR #208:** once CI is green on the pushed stack, may I prepare the closing comments for #163/#170/#174-#182 (with per-issue evidence links) for YOUR final click, and do you want #208 merged after a Dependabot rebase, or closed in favor of a hand-rolled dependency bump at the next release wave? Also: accept the package-surface re-pin (`metaengine/v4` 185 to 186)?
2. **stallTotals:** the dead pressure-stall reading in `benchkit/v4/environment.go` stays removed (recoverable from `2f32edda1`); should it be restored and wired into the bound verdict instead (T-1214b)?
3. **Two shared-infrastructure approvals:** (a) may I add `bash scripts/strip-iroh-lto.sh` to `scripts/go-env.sh` so quic lint/coverage stop failing locally? (b) may I draft the daemon-side staged-tidy check (or the post-commit sweeper) so a workspace-mode build can never land another 92-file go.sum wave?

WAIT FOR INSTRUCTIONS.
