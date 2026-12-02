# Status: policy command, fleet census and hook guards landed; full verify blocked by a pre-existing build failure

**Report time:** 2026-12-02 07:33 CET (from `date`) · **HEAD:** `6f50c2c33` on `master`, 2 authored commits ahead of `origin/master` (`e3f689aef`, `6f50c2c33`); I pushed nothing, the daemon did
**Predecessor:** [06:50 report](2026-12-02_06-50_policy-command-shipped-and-fixed-fleet-census-mechanized-hook-sync-guarded.md) (the same session, written before the final attribution work; this report supersedes it)
**Plan:** [2026-11-28 SUPERB plan](../planning/2026-11-28_19-00_SUPERB-default-best-architecture-lint-policy-lock-system-defaults-keys-fleet-pareto-plan.md)
**Load at report time:** load1 82, load5 102 on 32 cores (the whole session ran at 85 to 133)
**Scope:** this session only (04:26 to 07:33). Nothing outside it was researched.

## TL;DR

- Five code commits and one docs commit. Every one went through the full pre-commit hook, none bypassed.
- The `policy` command shipped, and using it immediately exposed a real defect in it (false "no violations" from a config-less cwd). Fixed with a regression test the same session.
- M80 is done and M81 has its first row. The census is now one command and the fleet set is no longer arguable.
- The full `#verify` did NOT run green. It cannot, on any commit: `nix run .#build` fails inside the `iroh-go` dependency. That failure exists at the pre-session base `062b5de89` too.
- 16 of the 21 gates I could run individually are green on a clean worktree at my HEAD. The 5 red ones are all red at the base as well.

## a) Fully done

| Item                                                                                                                                                                                                                                                                                     | Evidence                                                                                              |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `cqrs-lint policy [--path] [--format text\|json]`, README (quickstart, formats sentence, matrix row, Owner policy section), CHANGELOG, api golden (+17 exports), package-surface row re-pinned 194 to 204, errname exclusion, CLI probe + self-test fault                                | `78a25b739`, 27 paths; suite 20/20; `TestEvery` + `TestMirrorLockstep` ok; `lint-scope` 0 issues      |
| The config-less-cwd defect: `readPolicyTarget` reads the target's config from `--path`; `applyConfigOverrides` split into rebind + `normalizeConfig` (lint behaviour unchanged); regression test `TestPolicyCommand_BindsTargetFromConfiglessCwd`; probe now runs from a config-less cwd | `13b5a9e74`; mutation-tested (old behaviour red, fix green)                                           |
| Tests naming 9 previously untested exports (`ReadProjectConfig`, `ReadProjectPolicyConfig`, `PolicyViolations`, `ErrRefusedReason`, `KindWaiverBadUntil/Duplicate/NoReason`)                                                                                                             | `project_config_readers_test.go`, `TestViolations_KindPerFault`; untested-exports went 9 to 8 at HEAD |
| M80 `scripts/census-lint-configs.sh` + `scripts/lib/census_lint_configs{,_selftest}.py`; `--bin/--json/--latest/--self-test`; self-test in `#check-release-scripts` (python3 added to that app's closure)                                                                                | `c57a86c65`; 11 mutants, 11 caught                                                                    |
| First evidence artifact + trend file; FEATURES row for the owner policy (there was none); TODO M80 done, M81 open; AGENTS quick-reference row                                                                                                                                            | `docs/evidence/lint-config-census-2026-12-02_05-40.json`, `lint-config-census-trend.txt`              |
| Hook-sync guard `scripts/check-hook-sync.sh` (+ mutation-tested `--self-test`), wired into the hook (fires when `scripts/pre-commit.sh` is staged) and `#check-release-scripts`; installed copy re-synced through `install-hooks.sh`                                                     | `e3f689aef`; 3 mutants, 3 caught; fired live on its own commit                                        |
| Hook guard exercised for real: throwaway worktree, untidy `event/v4/go.mod` REFUSED rc=1 naming module and repair, tidy ACCEPTED rc=0                                                                                                                                                    | 04:50, real hook, worktree removed afterwards                                                         |
| ADR-0170 dated evidence addendum (reconcile rule: added, nothing rewritten)                                                                                                                                                                                                              | `e3f689aef`                                                                                           |
| TODO rows: BuildFlow `go-work-sync` two-tick, `check-modsums.sh --toolchain`, pre-existing red window                                                                                                                                                                                    | `e3f689aef`, `6f50c2c33`                                                                              |
| Status reports 04:26 (bannered as superseded) and 06:50, both indexed                                                                                                                                                                                                                    | `6f50c2c33`                                                                                           |

## b) Partially done

- **f3 `#verify`.** Blocked (see d). 16/21 gates green individually; the load-guarded whole-repo `#lint` and `#check-coverage` were not run at all under that load. The verdict for my commits is therefore "every attributable gate green", not "verify green".
- **M81 trend line.** One row exists. The loop (re-run after each release, append a row) is a TODO row, not a mechanism; nothing reminds anyone.
- **ADR-0170 count.** The addendum is in. The predecessor's "about 21" phrase does not exist in the ADR body; I could not find it, so nothing was corrected there.
- **`check-untested-exports`.** Mine are all named. The 8 `search/v4` symbols remain (foreign).

## c) Not started

- Plan order after this: M19, M20, M14 to M18, W2.
- M82/M83 (spread the two guards, final exclusive `#verify`).
- M73 to M75 (config-less repos, hand-wired v4 repos), M77, M78.
- Fixing the five pre-existing red gates and the `iroh-go` build failure. Recorded, not touched.

## d) Totally fucked up (what went wrong in this session)

1. **I shipped `policy` with a defect that its own tests could not see.** `78a25b739` went in with the cwd binding bug. The unit tests and the CLI probe both sat in `cmd/cqrs-lint/v4/`, a directory that carries its own `.cqrs-lint.json`, so the rebind happened to fire and everything passed. Found only because I ran the real binary from a scratch dir while building the census. Had the census trusted it, it would have recorded a false "0 violations" fleet. Fixed in `13b5a9e74`.
2. **I nearly dismissed the build failure as "unrelated".** First reaction to the iroh LTO error was "I touched no iroh". Then `git diff --stat` showed my very first commit had modified `metaengine/irohengine/v4/go.mod`. I only have the right to call it pre-existing because I then built the base commit and got the identical error. The first claim was a guess; the second is a fact.
3. **First census included the library's own worktree** (`go-cqrs-lite-issues`). Artifact written, then corrected and re-run (35 to 33 configs). The first artifact was trashed, not committed.
4. **First draft of the census script was garbage**: duplicated Python body, a stray `main()`, a corrupted character. Trashed and rewritten as bash entry + Python module.
5. **Two self-test mutants survived** (census runner rc; hook-sync missing-file). Both were assertions that passed for the wrong reason. Fixed, but only because I mutation-tested; without that both would be decoration.
6. **A commit was refused by the hook** because the hook's lint-config self-heal rewrote `.golangci.yml` after I had pinned its hash. Correct behaviour; I lost one round trip.
7. **`git status` showed 18 foreign modified files mid-session.** Handled correctly (read, classified, left alone), but it means the last commits were made on a tree someone else was editing. The formatter also reformatted two of my just-committed files.
8. **The `docs/status/README.md` diff re-padded the entire 239-row table** because my long report titles widened the column. Reviewing that diff is noise for anyone reading history.

## e) What we should improve

- **`rebindForeignCwdConfig` has a known hole for lint too.** `TestRebindForeignCwdConfig_NoCwdConfigIsNoop` pins that a lint run from a config-less cwd ignores the target's config. That is deliberate, but it means `cqrs-lint --path ~/projects/X` silently lints without X's rules disables when the cwd has no config. The README says "cd, or --config". A `--path` that does not bind the target's own config is a trap; the owner should decide whether lint should bind like `policy` now does.
- **The CLI probe script runs from the caller's cwd.** `check-cqrs-lint-cli.sh` inherits the repo root's config, so every probe in it is blind to cwd-binding regressions. The policy probe now `cd`s to a config-less dir; the others do not.
- **Fleet census counts directories, not repositories.** 33 includes 4 `crm-stage-*` worktrees. The trend line will move when someone adds a worktree, not only when someone adopts. A `--dedupe-worktrees` mode would give the repository count.
- **23 of 26 refused reasons are in `scorecard.waivers[].reason`.** The hand-read report and the TODO rows talk mostly about `rules.disable-reasons`. The adoption wave should target the waiver fields first.
- **The census is run by hand.** A nightly timer (there is a `scripts/nightly/` family already) would make M81 a fact instead of an intention.
- **`.golangci.yml` quote style is unstable**: a foreign pass flipped quotes on 7 lines, the hook's self-heal flipped them back. Two tools disagree about one file. Not mine, but it will bite the next person who pins the hash.
- **`#verify` has a single hard-wired `#build` in its preflight.** One CGo dependency's prebuilt static library makes the whole composed proof unrunnable for every commit and every session. The iroh engine is optional for consumers; the preflight could build the non-CGo set first and fail with a precise message.
- **Evidence JSON is pretty-printed at indent 1 and 3,291 lines.** It is committed to the repo and reformatted by formatters. `json.dump(indent=1)` then a formatter reflow means churn on every run.
- **The status index table is one shared column.** Long titles re-pad 239 rows. Shorter titles, or a separate "latest" list at the top, would keep diffs readable.

## f) Up to 50 next items

Ordered by my judgment of value over effort. First six are this session's loose ends.

1. Owner answer: may the two local commits be pushed (the daemon will do it anyway).
2. Owner answer: should `cqrs-lint --path` bind the target's config like `policy` does, or stay cwd-bound?
3. Owner answer: file BuildFlow `go-work-sync` upstream, or keep the local skip only?
4. Address `iroh-go` LTO build failure: bump the pin, or allow the section in the nix CGo check. Until then `#verify` is dead for everyone.
5. Fix the five pre-existing red gates (one TODO row lists all six findings with file:line).
6. Make every probe in `check-cqrs-lint-cli.sh` run from a config-less cwd, not only the policy one.
7. Re-run `#verify` through `scripts/verify-chain.sh` once 4 is fixed, on a clean worktree.
8. Re-read CI after the daemon pushes `e3f689aef` and `6f50c2c33`.
9. `census-lint-configs.sh --dedupe-worktrees`: report repositories beside directories.
10. Nightly systemd timer for the census, appending to the trend file (M81 as a mechanism).
11. Compact, stable evidence output (one line per repo, or `indent=None` with sorted keys) so formatters cannot churn it.
12. Adoption wave: the 23 `scorecard.waivers[].reason` entries with refused classes, in the 10 repos that hold them.
13. Adoption wave: 50 locked-rule disables (F005 11, F032 8, S002 7, F004 6, F007 6, S006 4, F003 3, S003 3, D013 2).
14. Record the first real `policy.owner-waivers` entry in a fleet repo; zero exist today.
15. `cqrs-lint policy`: a `--fail-on kind` filter so a CI job can gate on locked disables only.
16. Make `#verify`'s preflight separate "non-CGo build" from "CGo build" so one CGo dep cannot block everything.
17. `check-modsums.sh --toolchain`: run tidy under ambient go AND nix go.
18. BuildFlow upstream: rebuild the `go-work-sync` repro against upstream HEAD (tick 1 of 2).
19. BuildFlow upstream: file it (tick 2 of 2).
20. M19 (next in plan order).
21. M20.
22. M14 to M18 (detector truth packs).
23. M82: spread DiscordSync's documented-disables test and bank-sync's audit marker to the other config holders.
24. M83: final exclusive `nix run .#verify`.
25. M73 to M75: the 29 config-less repos and the hand-wired v4 repos.
26. M78: re-test D005, V006, C040 at current pins.
27. M77: cqrs-gen re-spike in profileagent.
28. Decide the `.golangci.yml` quote-style owner (dprint vs hook self-heal) and pin one.
29. Shorten status report titles in the index, or add a "latest 10" list above the full table.
30. D45 lock rollout (owner decision outstanding).
31. D44, D46, D47 (owner decisions outstanding).
32. `search/v4`: name the 8 untested exports in a test, or freeze with a reason.
33. `search/v4/score_test.go:159`: give the `t.Skip` a reason.
34. `docs/error-taxonomy.md`: add `metaengine.or_groups_need_go_scan`.
35. A test that names `projectionhost.dlq_corrupt_failed_at` and `dlq_corrupt_event_id`.
36. `#check-cue-config`: find which schema/fixture pair `cue vet` rejects.
37. Rename the evidence artifact to drop the wall-clock minute from the filename if the trend file already points at it (optional; keeps `git mv` history clean).
38. `policy` text output: the boxed `ERROR Owner policy violations: N` panel repeats the count after the list; decide whether to suppress it for this command.
39. README "Non-consumer projects" section: mention that non-consumer configs are now held to the policy (the CHANGELOG says it; the README says it only in the Owner policy section).
40. `analyzer` package at 204 exported symbols, ceiling 150: split `project_config*.go` readers from scoring, or accept and document the ceiling breach.
41. ADR-0170: a one-line "how to re-run the census" pointer in Evidence (the addendum names the script but not the command).
42. `docs/research/` still has no index README (noted in AGENTS; unrelated to this session, listed because it was noticed in the deep-dive banner).
43. The stray root `require golang.org/x/tools` writer is still unknown (from the previous report).
44. `check-hook-sync.sh`: also run it in `#verify-fast` so a drifted installed copy is caught outside commit time.
45. `census_lint_configs.py`: `direct_requires` scans depth 3 with glob per repo; cache the go.mod list if the fleet grows.
46. Pin the `policy` JSON shape with a golden test so a census artifact from an older binary can be told apart (add `"schema": 1` to the artifact).
47. Add the census summary line to the nightly lint report so the trend is visible where people look.
48. Consider `cqrs-lint policy --format sarif` so the violations show up as Code Scanning alerts in the fleet's CI.
49. Write down the "tests inherit the package directory's `.cqrs-lint.json`" trap in `gotchas-testing.md` (I did not add it; it is a real trap for the next subcommand).
50. Owner: decide whether worktree configs (`crm-stage-*`) should be counted in the fleet set at all.

## g) Questions I cannot answer myself

1. **Should `cqrs-lint --path DIR` bind DIR's own `.cqrs-lint.json` when the process cwd has none?** Today it deliberately does not (`TestRebindForeignCwdConfig_NoCwdConfigIsNoop`), and `policy` now deliberately does. Two commands, two answers. Changing lint is a behaviour change for every caller who relies on cwd binding; I cannot decide the contract.
2. **The `iroh-go` build failure: bump the pin, or relax the nix CGo LTO check?** Either is a policy decision about a CGo dependency I did not touch and whose upstream I have not researched. Until one is chosen, `#verify` cannot run for anyone.
3. **May I push `e3f689aef` and `6f50c2c33`?** The auto-git daemon pushes on its own schedule and has already pushed the four earlier commits. I pushed nothing and will not without a yes.

## What I verified, exactly

```text
cd cmd/cqrs-lint/v4 && GOWORK=off go test ./... -count=1        20/20 ok, after each code commit
cd cmd/api-stability/v4 && go test -run 'TestEvery|TestMirrorLockstep'   ok
GT_LINT_MODULES="cmd/cqrs-lint/v4" bash scripts/lint-scope.sh    0 issues
nix run .#check-{go-version,nix-hashes,file-size,package-surface,cycles,flake-lock-coherence,arch,modsums,lint-config,test-sleeps,test-matrix,systemscenario-adoption,md-go,api-stability,turso-version}   16 OK on clean worktree at e3f689aef
nix run .#check-{untested-exports,test-skips,error-taxonomy,error-taxonomy-tests,cue-config}   5 FAIL at e3f689aef AND at 062b5de89
nix run .#build                                                   FAIL: iroh-go LTO, identical at e3f689aef and 062b5de89
bash scripts/check-cqrs-lint-cli.sh [--self-test]                 green
bash scripts/census-lint-configs.sh --self-test                   green, 11/11 mutants caught
bash scripts/check-hook-sync.sh --self-test                       green, 3/3 mutants caught
bash scripts/check-staged-modsums.sh through the real hook        untidy refused rc=1, tidy accepted rc=0
nix run .#check-release-scripts                                  green with both new self-tests
nix run .#check-adr-numbering; bash scripts/check-canonical-facts.sh; bash scripts/check-todo-list-hygiene.sh   green
```

Not run: whole-repo `#lint`, `#check-coverage`, `#test`, `#test-race` (load 85 to 133 all session).

## In the tree right now, not mine

19 entries: the concurrent dedup session's in-flight work (18 modified files: `art-dupl:accept` on core/v5 twins, `.art-dupl-baseline.json`, `slices.Sorted(maps.Keys(...))` in catalog and `pkg/policy/policy.go`) and its untracked 06:36 report. Read, classified, left alone.
