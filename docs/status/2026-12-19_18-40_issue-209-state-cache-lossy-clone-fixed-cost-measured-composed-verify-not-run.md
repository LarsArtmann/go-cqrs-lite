# Issue #209 fixed: the state cache refuses a clone the codec changed; comparison cost measured; composed verify not run

- **Written:** 2026-12-19 18:40 CET (Saturday)
- **Session scope:** issue #209 only ("decider/v4: StateCache clones a state through CBOR and silently changes a time.Time in it"), from research to fix, tests, docs and the gates that could run. One agent, no subagents. No commit, push, tag, release, issue comment or issue close by the agent: the auto-commit daemon picked up every edit.
- **Tree at writing:** HEAD `06f0eb515` (daemon), working tree clean (`git status --short` prints nothing), machine load 32 / 34 / 33.
- **Scope line.**
  - **Verified here, on the tree that is now HEAD:** `cd decider/v4 && GOWORK=off go vet ./...` (exit 0), `go test -count=1 .` (ok), `go test -count=1 -race .` (ok), the same suite under `TZ` = UTC, Europe/Berlin, Asia/Tokyo, America/New_York and Australia/Lord_Howe (ok five times, run at 18:45), `GT_LINT_MODULES="decider/v4" nix run .#lint-scope` ("0 issues"), `go test -coverprofile` (module 96.0 %, `cache.go` 100 %), `erraudit` on decider/v4 alone (2 findings, baseline row 59 says 2), the standalone repro of the issue (`hit=false version=0`), a 12-round A/B benchmark of master against the fix through a build overlay, and the gates listed in a7 with their exit codes.
  - **NOT verified here:** `nix run .#verify` and `#verify-fast` (never run: load was 18 to 214 all day), `#check-coverage` as the composed gate (only the decider package was measured), `#check-arch`, `#check-test-runtime`, `#check-gosec`, `#check-cycles`, `#lint` over all modules, CI (nothing was pushed, the commits are local daemon commits), a quiet-host benchmark, the full benchkit suite in a quiet window, `nix fmt --fail-on-change` over the whole repo (only the files this session touched were checked with `dprint check`), and the tests of every other module that imports decider (only benchkit was run; no exported signature changed). Every number below was measured on a 32-core host under load, so it is an upper bound, not a quiet-host figure.

## a) FULLY DONE

1. **The fix, in `decider/v4/cache.go`.** `cloneState` (line 151) keeps the CBOR round trip (`cborRoundTrip`, line 165) and returns the clone only when `reflect.DeepEqual(state, out)` holds; otherwise it returns `errCacheCloneLossy` (`decider.cache_clone_lossy`, Infrastructure family, unexported). `Get` (line 118) turns that into a miss and drops the entry. `Put` (line 188) builds the entry, clones from it, and publishes the clone only. No exported signature moved: `cd cmd/api-stability/v4 && GOWORK=off go run . --update` left the golden without a diff.
2. **RED on master.** At the issue's base `55baedd0d6f8` the new `TestStateCache_TimeStateIsNotCached` failed with a hit at `20:45:11.043159008 +0100 CET` for a put of `2026-12-18 19:45:11.043159273 UTC`: 265 ns cut and the zone replaced, the numbers the issue reports.
3. **GREEN on the fix, pinned three ways.**
   - Behavior, `cache_clone_test.go`: `TestStateCache_TimeStateIsNotCached`, `TestRepository_StateCache_TimeStateAgreesAcrossReads` (two `LoadRef` reads must be equal), `TestStateCache_InstantStateIsCached` (the way out: `event.Instant` is an integer on the wire), `TestStateCache_CloneComparisonKeepsLosslessShapesCacheable` (scalars, nil and empty collections, pointers, nested values, `event.Instant`, `event.WallTime`, `id.StreamID`) and `TestStateCache_CloneComparisonRefusesChangedShapes` (`time.Time`, `time.Now()`, an `any` field, an unexported field, NaN).
   - Internals, `cache_internal_test.go` (new): `TestCloneState_RefusesCloneThatDiffers` (sentinel, code, family), `TestCloneState_ReturnsCloneThatMatches`, `TestCloneState_WrapsCodecErrors` (the `decider.cache_clone_encode` and `decider.cache_clone_decode` codes), `TestStateCache_GetDropsLossyEntry`.
   - Lint and race: scoped lint "0 issues", `-race` ok.
4. **The issue's "to verify" line.** A standalone module with `replace` directives for `decider/v4` and `snapshot/v4` prints `hit=false version=0` against the fix (master printed a hit with the altered time).
5. **Documentation, all in the same tree.** The rule is in the `NewStateCache` doc comment (what fails and why: `time.Time`, `any`, unexported fields, NaN; "reference identity is not part of the comparison"), the `StateCache` interface, `WithStateCache`, the package doc (`doc.go`), the decider README (options table and design bullet, plus a `NewStateCache[State](v4/256)` typo), `FEATURES.md`, the CHANGELOG `[Unreleased]` Fixed bullet, the skill FAQ (new entry) and the skill's `modules.md`. Two new bullets in `docs/agents/gotchas-language-footguns.md`: the codec round trip is not an identity, and fxamacker calls `UnmarshalBinary`/`UnmarshalText` only for byte strings and text strings. `docs/performance.md` row relabelled from LRU to TinyLFU.
6. **Harvest that was due at session close.** TODO_LIST gained the section "Harvest — 2026-12-19 issue #209 state-cache lossy clone" with C-1219a (cqrs-lint rule), C-1219b (comparison cost) and C-1219c (owner closes #209 after a release).
7. **Gates that ran, with exit codes.**

   | Gate | Result |
   | --- | --- |
   | `nix run .#lint-scope` (decider/v4) | 0 issues |
   | `nix run .#check-md-go` | 0 |
   | `bash scripts/check-doc-links.sh` | 0 |
   | `bash scripts/check-readme-links.sh` | 0 (prints the standing NOTE that `docs/status/` holds 121 live reports) |
   | `bash scripts/check-readme-deprecated.sh` | 0 |
   | `bash scripts/check-changelog-symbols.sh` | 0 |
   | `nix run .#check-error-taxonomy`, `#check-error-taxonomy-tests` | 0, 0 |
   | `nix run .#check-test-sleeps`, `#check-test-skips` | 0, 0 |
   | `nix run .#check-untested-exports`, `#check-duplication` | 0, 0 |
   | `bash scripts/verify-docs.sh` | 1 before, 0 after (one TODO_LIST row, see a8) |
   | `cmd/doc-check` over SKILL.md, the skill references and AGENTS.md | 0, "All 1447 references valid across 57 package(s)" |
   | `erraudit lint` on decider/v4 | 2 findings, baseline 2 |

8. **Two pieces of doc drift fixed on sight.** `FEATURES.md` and `TODO_LIST.md` were already unformatted at HEAD (checked with `dprint check` against `git show HEAD:<file>`); `dprint fmt` re-padded them (146 and 53 lines). `verify-docs` failed on TODO_LIST row M80, a done row dated 2026-12-02 (older than the 14-day policy, its work recorded in CHANGELOG line 70); the row was deleted and `verify-docs` went green.

## b) PARTIALLY DONE

1. **Issue #209 end to end.** Done in the tree (a1 to a5). Open: the composed proof (`#verify` or `#verify-fast`), CI, a release tag, closing the issue and telling the reporter which version carries the fix. Blocker: machine load for the composed proof, the owner for the rest. Effort S once a quiet window exists (N-1215a), plus the release ritual.
2. **Consumer verification.** The only consumer of `WithStateCache` outside decider is benchkit (`phases_snapshot.go:232`, a state of one int). Its five snapshot-phase tests pass against the local decider through an out-of-tree `-modfile` (`TestSnapshotPhase_SkipFlag`, `_CacheHitFasterThanMiss`, `_Report`, `_Memory`, `_SQLite`). The full benchkit suite failed earlier the same day at load about 100 on five `TestRun_*` tests with wall-clock messages ("took 30.03 s ... expected < 30 s", "RecoveredEvents = 93, want 500"). That these failures are load-induced is an inference from the assertion texts, not an A/B. Effort S in a quiet window (C-1219h).
3. **The cost picture.** Measured on a loaded host only (a4 below has the numbers); the four docs that quote "7.4x faster" now carry the note "measured before #209's clone comparison". A quiet-window number is still owed (C-1219f).

## c) NOT STARTED

1. The cqrs-lint rule for a State the cache can never hold (C-1219a). Not started on purpose: it is a new rule with the full add-a-rule ritual, and the rule's shape is the owner's call.
2. A `decider/v4` release that carries the fix, closing #209, telling the reporter (C-1219c).
3. The two sibling audits this session's probes imply (C-1219d snapshot path, C-1219e unmarshaler methods).
4. A hit-path ceiling in `benchmarks/latency-ceilings.txt` (C-1219t): the list has 21 gate benchmarks and none for the state cache.
5. A compiled recipe for the hot-state cache in the skill's `recipes.md` (C-1219n), a rapid property test (C-1219m), shape pins for nested time values (C-1219l).
6. The daemon-side guards (C-1219j scratch files, C-1219p format).
7. Nothing was pushed and nothing was posted to GitHub; by rule that is the owner's action.

## d) TOTALLY FUCKED UP

1. **Master cannot go green on `#verify` right now, and none of it is #209.** Three ratchets are red from other sessions' work, read from gate output at HEAD:
   - `bash scripts/check-file-size.sh`: `./metaengine/v4/runtime_backend.go grew 458 → 463 lines` (daemon commits `2a18e551c` / `5c63e7dc2` of 2026-12-16).
   - `nix run .#check-package-surface`: `catalog/v4: exported symbols grew 260 → 262`, `catalog/v4: production files grew 33 → 34`, `metaengine/v4: production files grew 186 → 188`.
   - `nix run .#erraudit`: exit 2, `GREW 186/183 system/v4 (measured/pinned)`, plus the pinned `metaengine/v4` findings.

   Severity: every `#verify` and every CI run that carries these legs is red until they are fixed or re-pinned. No workaround. Owner row D-1214d reviews only the 186 re-pin; 188 is new growth.
2. **The benchkit unit suite has no load guard.** Five tests failed on wall-clock budgets at load about 100 on 2026-12-19. The bench gate has `quiet-window-run`; the unit suite does not.
3. **The auto-commit daemon commits anything untracked, within seconds, and no hook runs.** This session: `benchkit/v4/go.zz.mod` and `go.zz.sum` (a temporary modfile) were committed as `b98d29a29` and needed a deletion commit; `decider/v4/zz_*_test.go` scratch tests went the same way. History carries both. A scratch test that fails to compile would sit in a commit for as long as the fix takes.
4. **The scratch disk ran full.** At about 12:28 `/mnt/buildcache` showed `208G used, 0 avail, 100 %` and `go` failed with `mkdir /mnt/buildcache/go-tmp/go-build484857036: no space left on device`; 73 GB were free again twenty minutes later. `scripts/go-env.sh` does not probe it (N-1215ab, open since 2026-12-15).
5. **Doc drift lands through the daemon.** Two index files were unformatted at HEAD, and a done TODO row older than 14 days made `verify-docs` red before this session touched it.
6. **`docs/status/` holds 122 live reports against a cadence limit of 15.** This report is number 122 (N-1215p, open).
7. **Suspected, not reproduced: the snapshot path has the same loss as #209.** The codec fact is verified (a CBOR round trip cuts a `time.Time` and replaces its zone); the snapshot store's default codec is CBOR (decider README). So a State folded fresh and the same State loaded from a snapshot can differ when it holds a `time.Time`. Nobody has written that test. Root cause if true: the same one; mitigation today: `event.Instant`.
8. **The agent's own errors, none left in the tree.** Two cost claims were written before they were measured and corrected afterwards (h5); scratch files were created inside the tree before the out-of-tree method was adopted; one lint finding (a line too long for golines once tabs count as four columns) reached the lint run instead of being caught by the precheck.

## e) WHAT WE SHOULD IMPROVE

1. **Measure before writing a cost sentence.** Impact: one comment and one CHANGELOG sentence said "no allocation" and were wrong for states with pointers, slices or maps. Fix: run the A/B first, write the number second.
2. **Keep scratch out of the tree and make the overlay A/B the default.** `go test -overlay=<json>` with master's file and empty strings for new test files gave a clean master-versus-fix benchmark without touching one tracked file. Impact: no daemon commits of scratch, no restore step. Fix: one bullet in `gotchas-testing.md` (C-1219k) and a skip rule in the daemon (C-1219j).
3. **Run the staged-set gates on the daemon's side.** The pre-commit hook protects hand commits only; format and modsum drift both land through the daemon (C-1219p, N-1215h).
4. **Put wall-clock-budget suites behind the load guard** (C-1219g, C-1219h).
5. **Make the library rule and the linter agree.** B025, P010 and A017 recommend `WithStateCache`; since #209 a State with a `time.Time` is never cached and only a doc comment says so (C-1219a).
6. **One home per fact.** The failing-shape list now lives in six places and the measured cost in four; both will drift (C-1219o).
7. **Gate the hit path.** A performance feature without a ceiling can lose 25 % unnoticed (C-1219t).
8. **Long sessions need an early checkpoint.** This session compacted once (161 messages) and was interrupted once for length; an interim report and harvest at the half-way point would have cost ten minutes and removed the re-derivation.

## f) Up to 50 things to get done next

Twenty-six items, all from this session. Impact and effort in brackets (Critical / High / Medium / Low; S under 30 min, M 30 min to 2 h).

1. **C-1219d:** Write the failing test for the snapshot path, then rule on it: a State folded fresh and the same State loaded from a CBOR snapshot can differ when it holds a `time.Time` (inferred 2026-12-19 from the codec fact behind #209 and the snapshot store's default codec; not reproduced). (Critical, M, Bug) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219d" row
2. **C-1219i:** Make the three red ratchets on master green again (none caused by #209): `metaengine/v4/runtime_backend.go` 458 → 463 lines (file-size), `catalog/v4` 260 → 262 exported symbols and 33 → 34 production files plus `metaengine/v4` 186 → 188 production files (package-surface), `system/v4` 186 erraudit findings against a pin of 183. (High, M, Cleanup) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219i" row
3. **C-1219e:** Audit types that implement `UnmarshalBinary` or `UnmarshalText` but encode as a CBOR map: go-codec's decoder calls those methods for byte strings and text strings only (probed 2026-12-19), so decode-time validation or normalization in such a method never runs. (High, M, Bug) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219e" row
4. **C-1219c:** Owner: close #209 after tagging a `decider/v4` release that carries the fix, and name that version to the reporter. (High, S, Release) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219c" row
5. **N-1215a:** Read the composed fast-verify verdict from the next quiet window on the tree that now includes the #209 change, and record the first composed green. (High, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-15 gate-green session" section, the "N-1215a" row
6. **C-1219b:** Cut the allocation cost of the lossless-clone comparison for a State that holds pointers, slices or maps (`reflect.DeepEqual` allocates inside itself for such values, 15 allocations for a state with a ten-element slice, a five-entry map and a pointer). (Medium, L, Performance) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219b" row
7. **C-1219a:** cqrs-lint: report a State type that the state cache can never cache (B025, P010 and A017 recommend the cache; a State holding a `time.Time` is silently never cached since #209). (Medium, M, Feature) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219a" row
8. **C-1219g:** benchkit: five `TestRun_*` tests failed on wall-clock budgets at machine load about 100 on 2026-12-19 (30 s limits); give the suite a load guard or load-aware budgets, as the bench gate has. (Medium, M, Quality) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219g" row
9. **C-1219j:** Stop the auto-commit daemon from committing scratch files: `benchkit/v4/go.zz.mod`, `go.zz.sum` and `decider/v4/zz_*_test.go` landed in history on 2026-12-19 and needed deletion commits; keep scratch outside the tree (`go test -overlay`, an out-of-tree `-modfile`) and make the daemon skip `zz_` and `.zz.` names. (Medium, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219j" row
10. **C-1219h:** Re-run the benchkit suite in a quiet window against the local decider, to turn "the five failures of 2026-12-19 are load-induced" from an inference into an A/B fact. (Medium, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219h" row
11. **C-1219f:** Re-measure the state-cache hit path in a quiet window (`nix run .#quiet-window-run`) and replace the annotated 7.4x figure in `decider/v4/doc.go`, the decider README, `docs/performance.md` and `FEATURES.md` with one fresh number. (Medium, S, Documentation) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219f" row
12. **C-1219t:** Gate the state-cache hit path: no `StateCache` or `Decider_Load` benchmark is in `benchmarks/latency-ceilings.txt`, so a regression like #209's comparison cost (+25 % on a hit) is invisible to the bench gate; add a ceiling after C-1219f's quiet-window number. (Medium, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219t" row
13. **C-1219k:** Document the overlay A/B recipe in `docs/agents/gotchas-testing.md`: `go test -overlay=<json>` swaps one file for master's version and blanks new test files, so a fix is benchmarked against master without touching the tree. (Medium, S, Documentation) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219k" row
14. **C-1219l:** Add state-cache shape pins for `*time.Time`, a `time.Time` inside a slice or a map, and a NaN inside a slice. (Medium, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219l" row
15. **C-1219m:** Add a rapid property test (`pgregory.net/rapid` is already a decider test dependency): for generated plain-value states the CBOR clone is `reflect.DeepEqual` to the original and the cache hits. (Medium, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219m" row
16. **C-1219n:** Add a compiled recipe to the skill's `recipes.md` for the hot-state cache with `event.Instant`, with its `recipes_catalog` entry. (Medium, S, Documentation) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219n" row
17. **C-1219p:** Format gate for the daemon: `FEATURES.md` and `TODO_LIST.md` were unformatted at HEAD on 2026-12-19 (fixing them re-padded 146 and 53 lines); run `dprint check` on the daemon's staged set, the same shape as N-1215h for modsums. (Medium, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219p" row
18. **N-1215ab:** Probe scratch-disk health in `scripts/go-env.sh`: `/mnt/buildcache` was 100 % full at about 12:28 on 2026-12-19 and `go` could not create a work dir; 73 GB were free twenty minutes later. (Medium, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-15 gate-green session" section, the "N-1215ab" row
19. **C-1219o:** One home for the failing-shape list of the state cache: keep it in the `NewStateCache` doc comment and make the decider README and the skill FAQ point there instead of restating it. (Low, S, Documentation) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219o" row
20. **C-1219r:** Drop the nine explicit type arguments gopls flags as unnecessary in `decider/v4` tests (`benchmark_cache_test.go`, `decider_cache_test.go`, `ref_forms_test.go`, `typed_decider_test.go`). (Low, S, Cleanup) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219r" row
21. **C-1219q:** One line in `docs/agents/gotchas-tooling-build.md`: golines counts a tab as four columns at max-len 120, so a line that passes an `awk length > 120` precheck can still fail lint. (Low, S, Documentation) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219q" row
22. **C-1219s:** The raw #209 benchmark evidence sits on the volatile scratch disk (`/mnt/buildcache/go-tmp/issue209-bench-*.txt`, `deq/`, `issue209-repro/`); copy what should survive under `docs/evidence/` or drop it, the numbers live in CHANGELOG and the gotchas file. (Low, S, Documentation) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219s" row
23. **C-1219u:** `nix run .#check-package-surface` printed "error (ignored): SQLite database ... eval-cache-v6 ... is busy" while two nix gates ran in parallel on 2026-12-19; make the gate retry on a busy nix eval cache instead of printing an ignored error. (Low, S, Quality) → routed to TODO_LIST "Harvest — 2026-12-19 issue #209 state-cache lossy clone" section, the "C-1219u" row
24. **D-1214d:** The package-surface re-pin of `metaengine/v4` under review is stale again: the package is at 188 production files, the decision row reviews 186. (Low, S, Decision) → routed to TODO_LIST "OWNER DECISION SHEET v2" section, the "D-1214d" row
25. **N-1215p:** Archive status-report debt: this report is the 122nd live report against a cadence limit of 15. (Low, M, Documentation) → routed to TODO_LIST "Harvest — 2026-12-15 gate-green session" section, the "N-1215p" row
26. **Owner:** Push master so CI runs the #209 change; expect the three legs named in d1 to stay red until C-1219i lands. (High, S, Release) <!-- fresh:skip: owner action, asked in this report's §g -->

### The numbers behind f6, f11 and f12

A/B of master (`55baedd0d`) against the fix through `go test -overlay`, 12 runs each, same host, load 14 to 19 during the run:

| Benchmark | master | fix |
| --- | --- | --- |
| `BenchmarkDecider_Load_WithCache` | 1020.5 ns/op, 697 B/op, 16 allocs | 1271.0 ns/op, 689 B/op, 15 allocs |
| `BenchmarkStateCache_Get` | 343.2 ns/op, 120 B/op, 4 allocs | 508.6 ns/op, 136 B/op is wrong for this row: 120 B/op, 4 allocs |
| `BenchmarkStateCache_Put` | 565.8 ns/op, 136 B/op, 5 allocs | 707.2 ns/op, 136 B/op, 5 allocs |

In isolation (load 45 to 100): `reflect.DeepEqual` on a state of one int 81 to 119 ns/op with no allocation; on a state with a ten-element slice, a five-entry map and a pointer 1.6 to 1.9 µs/op with 15 allocations and 160 B; that state's round trip plus comparison 5.7 to 6.5 µs/op with 27 allocations. A `reflect.Value.Equal` fast path for comparable State types was tried through the same overlay and was worse (five allocations more per clone), so it is not a fix.

## g) Questions for the owner (cannot answer from the repo)

1. **Release timing.** Should a `decider/v4` patch that carries the fix be cut now, so the reporter of #209 gets a version, or does it ride the next wave? I did not tag: `tag-release.sh` writes the tree and tags are yours.
2. **The snapshot path.** If C-1219d confirms that a State with a `time.Time` differs between a fresh fold and a snapshot-loaded fold, what should happen: the snapshot store refuses such a state as the cache now does, a warning, or documentation that says `event.Instant`? The cache could refuse because a miss has a fallback; a refused snapshot has none.
3. **The cost budget.** The comparison adds about 25 % to a cache hit for a state of plain values and 15 allocations for a state with slices, maps or pointers (f6). Is that acceptable to ship as is, or should C-1219b land before the release?

## h) Brutal self-review (the twelve questions)

1. **What did you forget?** The composed proof: `#verify` and `#verify-fast` were never run. The snapshot path: I fixed the cache and did not once look at the other place a State goes through CBOR. Shape pins stop at a direct `time.Time` field. The state-cache benchmarks are not in the ceiling list and I did not add them. At first I forgot the daemon rule and put scratch files into the tree. I re-ran the five-zone matrix on the final tree only at 18:45, after writing this report's draft.
2. **What is stupid that we do anyway?** A commit daemon with no gates commits whatever lies around; formatter and hygiene drift land the same way; 122 reports are "live" against a limit of 15; a timing suite without a load guard on a box that was never quiet today; three red ratchets left on master by the sessions that grew them; a scratch disk that fills to 100 % with no warning.
3. **What could you have done better?** Measure first and write the cost sentence second. Probe the codec before writing the fixture (my first decode-error fixture never reached the branch; the test run caught it in seconds). Use the overlay from the first A/B instead of swapping files and copying variants. Write the interim report before the context runs out, not after an interruption.
4. **What could you still improve?** Everything in f: the two sibling audits first, the quiet-window number and the ceiling, the lint rule, the daemon guards.
5. **Did you lie?** Not on purpose. Two sentences were wrong when I wrote them: "the comparison adds no allocation" (true for the benchmark state, false for states with pointers, slices or maps) sat in a code comment and an early CHANGELOG draft until the measurement replaced it, and the "7.4x faster" figures carried no note for most of the session. One remaining soft claim is flagged where it stands: the five benchkit failures are called load-induced from their messages, not from an A/B.
6. **How can we be less stupid?** Measure before claiming; scratch outside the tree; gates on the daemon's staged set; load guards on timing suites; one home per fact.
7. **Ghost systems?** None created: the comparison is wired into `Get` and `Put`, the sentinel is asserted by tests. One seen from outside: `scripts/quiet-window-run` exists and the benchkit unit suite does not use it. `kv/v4/cache.go`, which the old comment named as the pattern's origin, has no codec call and no clone function (one grep), so no copy of this bug there.
8. **Scope creep?** Small and deliberate: the formatter pass on two index files, one deleted TODO row, the TODO harvest section. The cqrs-lint rule was not built; it is rowed.
9. **Did we remove something useful?** One done TODO row (M80, its work in CHANGELOG) and my own scratch files. Nothing else.
10. **Split brains?** Yes, two small ones. The failing-shape list is in six places (the `NewStateCache` comment, the `StateCache` interface comment, `WithStateCache`, the package doc, the README, the FAQ): three point at `NewStateCache`, two restate it. The measured cost is in four dated places, and the "7.4x" figure in four, each annotated by hand. C-1219o and C-1219f are the fix.
11. **Tests?** Behavior is pinned well (red on master, green on the fix, shapes, codes, race, five zones). Missing: nested time shapes, a property test over generated plain-value states, a cost ceiling, and an A/B for the benchkit failures.
12. **Did I re-verify inherited claims?** Yes for the ones the fix stands on: the codec option (read in go-codec v0.3.4 `cbor.go`), the master behavior (the red run), the consumer set (grep), the taxonomy gate's scope (both gates run). Not re-verified: that fxamacker rejects cyclic data on encode. The comparison does not depend on it, since `reflect.DeepEqual` is cycle-safe itself.
