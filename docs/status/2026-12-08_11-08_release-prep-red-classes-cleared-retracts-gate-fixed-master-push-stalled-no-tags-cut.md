# Status 2026-12-08 11:08 — release prep: every known red class fixed, master push stalled 18.5 h, no tag cut

> **Scope.** Written from this session's own run (2026-12-07 15:20 → 2026-12-08 11:08). **Verified by command in this session:** the failed-job logs of CI runs `47811108668` (`e640de86e`), `47839226357` (`f016c6e3c`), `47862246537` (`0733aa9c9`); Nightly Gates `47747236965` and `47984247263`; `search/v4` tests 25 separate runs; `nix fmt -- --no-cache --fail-on-change` on 12 files; `shfmt -d scripts/` (3.14.1); the twelve light gates listed in (a); the retracts gate self-test against the new and the pre-fix gate; `check-changelog-coverage`, `check-md-go`. **NOT verified:** anything on CI for the current HEAD, because `origin/master` is still `0733aa9c9` and 24 commits are unpushed; the full `#verify`; `check-coverage`, `check-duplication`, `check-generated-artifacts`, `integration-dgraph` locally (CI covered the first two at `f016c6e3c` only); `watermill/v4` tests after a loop change another session made at 23:57; `check-cue-config` after another session's edit; `search/v4` lint after that module's test file churned; the go-finding-canary result. **Pinned:** `HEAD=914fa376e`, `origin/master=0733aa9c9`, newest tag still `search/v4.0.0` (2026-12-06). Two Z.ai subagents died on the provider's 5-hour usage limit at 20:40; their results do not exist.

## The task

"Get it all done": clear every blocker, cut Wave A (7 trains) and Wave B (30 trains) with compat twins, smoke, pin-sweep, close-out. **State: no tag cut, CHANGELOG and FEATURES untouched, nothing pushed.** What this session did is clear the red classes and find two blockers that are not code: the push stall and a second session working the same list.

## What happened, in order

| Time (CET) | Event |
| ---------- | ----- |
| 12-07 15:20 | Resumed. HEAD `f016c6e3c`, CI run on it still running. Working tree held one foreign edit (`go-finding-canary.yml`). |
| 15:25–16:00 | Read the logs of CI `47811108668` (on `e640de86e`): five red jobs, four root causes. |
| 16:35 | Found that a parallel session had already fixed those four classes (`json.Deterministic(true)` in `search/v4`, formatting, `probe-proxy-tags.sh`, `doc-annotations` regex). Verified each myself instead of re-fixing. |
| 16:45–17:30 | CI on `f016c6e3c`: 139 of 142 jobs green; red = one unformatted file plus three lint findings. Benchmarks noise gate failed once, passed on retry. |
| 17:30–20:40 | Dispatched four Z.ai subagents (one item each). One delivered (ROADMAP rule count). Two found their item already done by the parallel session. Two died at 20:40: provider usage limit, reset 04:04. |
| 18:00–21:00 | CI on `0733aa9c9`: red = exactly two dead functions. |
| 20:41–23:00 | Worked solo (dispatch unavailable): light gates, baseline prune, retracts gate fix, 7 of 13 citations. |
| 21:42 → now | Found master unpushed: the daemon's `go build ./...` build gate keeps restarting under load (seen 21:42 and 11:08). |
| 12-08 04:08 | Nightly Gates on `0733aa9c9`: repeat leg green, self-heal job red at the versions-manifest step. |
| 12-08 11:08 | This report. |

## a) FULLY DONE

| # | Item | Evidence |
| - | ---- | -------- |
| 1 | Every red CI job on three commits read and classified | Logs of `47811108668`, `47839226357`, `47862246537`: `search/v4` map-order flake, five unformatted files, `probe-proxy-tags.sh` heredoc, one whitespace file, three lint findings |
| 2 | `search/v4` flake (nondeterministic `json.Marshal` of map fields) | 25 separate `go test -count=1` runs, 0 failures (fix by the parallel session) |
| 3 | Formatting and shfmt at HEAD | `nix fmt -- --no-cache --fail-on-change` on the 12 flagged or edited files: 0 changed; `shfmt -d scripts/` rc=0 |
| 4 | Whole-repo lint at `0733aa9c9` measured: 2 findings, both dead functions | CI verify-fast lint stage; `knownInstanceRole` and `runesEqual` removed by the parallel session; subagent re-verified `systemcatalog/v4`: build, vet, test, lint all exit 0 |
| 5 | ROADMAP rule count 219 → 220 | `check-rule-count.sh` rc=0 |
| 6 | Skip reason for `search/v4/score_test.go` | `check-test-skips.sh` rc=0 (fixed by another session) |
| 7 | Tests for the 10 untested exports | `check-untested-exports.sh` rc=0, 0 new symbols (tests written by the parallel session) |
| 8 | Frozen untested-exports baseline pruned | `--update`: 1064 → 1028 rows (36 stale rows removed); re-check rc=0 |
| 9 | `check-retracts-shipped.sh` false "NO tags" fixed | It read only the `<dir>/vX.Y.Z` tag form; `command/v4`, `storage/v4`, `stack/postgres/v4`, `metaengine/badgerengine/v4` have tags only in the twin form, and two of them moved directory after their tag. Gate now reads both tag forms and locates the go.mod by module path. Repo run: 6 modules checked, 0 violations. Self-test grew from 3 to 6 cases, 12 of 12 checks pass; against the pre-fix gate (`2dbd77649`) the three new cases fail. shellcheck and shfmt clean |
| 10 | 7 of 13 stale citations in `docs/review/libs/` | `go-output.md`: 90 ok, 0 bad (5 fixed, dated re-point note); `go-cqrs-lite.md`: 2 fixed, same note style |
| 11 | Light gates green at `914fa376e` | rc=0 for: rule-count, test-skips, untested-exports, retracts-shipped, versions-manifest, doc-annotations, readme-links, readme-deprecated, changelog-symbols, adr-numbering, file-size; earlier the same evening also modsums, changelog-coverage, md-go |
| 12 | Release tooling read in full | `scripts/tag-release.sh` (777 lines), `scripts/lib/release_common.sh`, `batch-release.sh` header and manifest handling |
| 13 | Benchmarks noise gate on `f016c6e3c` | Transient: run `47854242000` succeeded |
| 14 | Previous status report and its index row | `docs/status/2026-12-07_13-35_…md` |

## b) PARTIALLY DONE

| # | Item | State |
| - | ---- | ----- |
| 1 | Citations | 6 of 13 remain: `go-etag.md`, `httputil.md`, `httputil-server-timing.md` (the cited recipe entries moved to `cmd/doc-check/v4/recipes_catalog_meta4.go`; new lines known: go-etag 9, 23, 36, 43, 56; server_timing 11, 25, 38, 45, 57, 71, 78; httputil root 10), `go-appkit.md` ×2 (`eventservice.go:447` and `:294`, the file is now 266 lines; new location not looked up), `templ-components.md` (`layout.templ:59`, file is now 55 lines; new line not looked up) |
| 2 | Watermill Close wedge ("D9", nightly repeat leg) | Read all four lock layers (`b.mu`, `publishWG`, GoChannel `subscribersLock` + per-topic lock, `subscriber.sending`) and could not find the cycle. A GLM-5.4 investigation was dispatched and died on the usage limit. Observed: another session changed `runCommandLoop` at 23:57 to a blocking receive that acks every message; the event-bus twin still has the `select` with `ctx.Done()`; no test was added and I did not run the package since |
| 3 | Green CI run on master | Expected green at HEAD (both lint findings gone, formatting clean) but unmeasured: origin is 24 commits behind |
| 4 | Nightly Gates | On `0733aa9c9`: repeat leg green; self-heal job red at "README versions section is stale". That is fixed at HEAD (`versions-manifest --check` rc=0). Every step after it in that job never ran: cqrs-vm, pin-sweep report, calibration drift, calibration baseline |
| 5 | `check-cue-config` | Another session edited the script and `system/v4/config.cue` between 22:04 and 23:14; I did not run the gate before or after |
| 6 | go-finding-canary | Another session changed the sibling-checkout path (`../../` → `../../../`); no run exists since; untriaged |
| 7 | Subagent management | 4 dispatched: 1 delivered, 2 no-ops (item already done), 2 killed by the provider |
| 8 | CHANGELOG, FEATURES | Nothing written |

## c) NOT STARTED

- Wave A (7 trains) and Wave B (30 trains): no `--dry-run`, no tag, no push.
- Dependabot #183: diff and CI not read.
- Issue comments (#141, #179, #180, #182), final manifest `--check --remote`, tag audit, close-out report.
- `check-generated-artifacts`, `check-coverage`, `check-duplication`, `integration-dgraph` at HEAD.
- `nix run .#check-release-scripts` (it now carries the new retracts self-test).
- TODO_LIST harvest of either report; CONTRIBUTING checklist; gotchas updates; `.golangci.yml` ownership rule; committed drift-audit script.
- `metaengine/mysqlengine/v4/explain.go`: the parallel session's lint fix changed `make([]string, 0, 3+len(opts.Specs))` to `make([]string, 0, len(opts.Specs))`, which under-sizes the slice by the three fixed columns. Lint is clean; a named constant would be the right fix.

## d) TOTALLY FUCKED UP, and what I forgot

| # | Problem | Impact | Owner |
| - | ------- | ------ | ----- |
| 1 | **Master push stalled 18.5 hours.** `origin/master` is `0733aa9c9` (12-07 16:36); local is 24 commits ahead. The auto-commit daemon restarts its `go build ./...` build gate under load (seen 21:42 and 11:08) | CI is blind to every fix since 16:36. No green run, so no tag under my own rule | daemon, not this session |
| 2 | **Two sessions manage the same list.** The parallel session removed the dead functions, wrote the exports tests, ran the manifest update, edited the cue gate, changed the command-bus loop | 2 of my first 4 dispatches were no-ops; lint ran on its half-edited file; nobody owns the cut | both |
| 3 | **Provider limit killed the hard investigation** and one more agent at 20:40 | 2.5 hours of manager time became solo work; the wedge has no diagnosis | this session |
| 4 | Nightly self-heal stops at its first red gate, and prints `SKIP: md-go-validator not on PATH` | Gates after the red one never run; the md-go gate does not run in that job at all | repo |
| 5 | `check-libreports` and `check-retracts-shipped` run in no workflow | The retracts gate lied for months unnoticed | repo |
| 6 | Local treefmt cache marks a file formatted after a `--fail-on-change` run even though nothing was written | A second check reports "0 changed" on an unformatted file; `--no-cache` is required | repo quirk |
| 7 | GitHub API returns 502 for 100-job pages, and `gh run view --log` refuses jobs of a running run | About 15 minutes lost before switching to 25-per-page and the REST job-log endpoint | external |

**What I forgot:** I assumed "daemon pushes" and did not look at `origin/master` for five hours. I dispatched four agents without checking the provider quota. I did not finish the last six citations although I had three of them reduced to exact line numbers. I did not re-run lint on `search/v4` after its test file churned. I called the `edit` tool twice without a prior `view` and both were refused. My helper scripts in `/tmp` vanished twice and were rewritten three times. I never wrote down per-module counts for the whole-repo lint.

**What I could have done better:** check each item's state right before dispatching (I did that only after the first two no-ops). Fetch the push state at the start of every work block. Write the status report before a 22-hour block instead of after. Use symbol names rather than line numbers when re-pointing citations, so the next code move does not stale them again.

**Lies and ghost systems noticed:** the D9 watchdog comment calls a 5-second budget "the honest fix"; it is a detector, the hang is still there. The versions table is a generated region inside the hand-edited README, which is what the nightly red was about. `.golangci.yml` still oscillates between two sessions. `scripts/probe-proxy-tags.sh` and `.github/workflows/go-finding-canary.yml` were edited by another session while I read them.

## e) WHAT WE SHOULD IMPROVE

1. **One manager per task.** Either a claim file per item (`build/claims/<item>`) that both sessions check, or the owner stops one session. Duplicated management cost more than the work it saved.
2. **Push must not depend on a build gate that can starve.** Bound the daemon's gate in time and fail loud, or let master push fast-forward regardless and let CI referee.
3. **Check the provider quota before a dispatch batch**, and keep the solo fallback ready.
4. **Commit the tooling this task needs repeatedly:** a CI failed-jobs-and-logs fetcher, a light-gates runner, the release drift audit. All three existed only in `/tmp` and two are already gone.
5. **Nightly self-heal should aggregate.** Run every gate, report all reds, then exit non-zero; install the md-go validator in that job.
6. **Put `check-libreports` and `check-retracts-shipped` into a workflow.** A gate that runs nowhere is a comment.
7. **Cite symbols, not lines, in audit reports** (or record the commit per citation): 13 citations went stale from one file split.
8. **Decide the bus Close order with a test.** `Close()` cancels the subscription before `publishWG.Wait()`; a deterministic test with a blocking handler would pin whether that is safe, for both buses.
9. **Fix lint findings at the right level:** a named constant for the three fixed aggregate columns instead of an under-sized preallocation.
10. **Document the treefmt cache trap** (`--no-cache` for any check that must be trusted).
11. **Tagging restores the whole tree.** `tag-release.sh` ends with `git restore --staged --worktree .`; any edit in flight during a cut is silently reverted. Cuts need a frozen tree: no subagents, no second session.
12. **One status report per work block, written before the context fills.**

## f) Next things (50, ordered)

**Phase 1 — get HEAD measured**

| # | Item | Impact | Effort |
| - | ---- | ------ | ------ |
| 1 | Resolve the push stall: fix or bound the daemon's build gate, or push master by hand with approval | blocks everything | small |
| 2 | Watch the CI run on the pushed HEAD; triage anything red | release gate | small |
| 3 | Trigger Nightly Gates by hand after the push (`workflow_dispatch` exists); make it green | rollup gate | small |
| 4 | Triage go-finding-canary after the path fix | red workflow | small |
| 5 | Confirm the Benchmarks noise gate on HEAD | rollup gate | small |
| 6 | Run `nix run .#check-cue-config` and its `--self-test` after the other session's edit | unknown gate | small |

**Phase 2 — finish the blockers**

| # | Item | Impact | Effort |
| - | ---- | ------ | ------ |
| 7 | Re-point the three recipe citations to `recipes_catalog_meta4.go` (lines above) | gate green | small |
| 8 | Locate `buildSystem` and `defaultDeployment` in go-appkit; fix `go-appkit.md` ×2 | gate green | small |
| 9 | Fix `templ-components.md` `layout.templ:59` | gate green | small |
| 10 | `bash scripts/check-libreports.sh` → rc=0 | gate green | trivial |
| 11 | Watermill wedge: re-dispatch the GLM-5.4 investigation (quota is back) and review the 23:57 loop change | nightly flake, real hang | medium |
| 12 | Decide whether `runEventLoop` takes the same change; pin with a test | twin symmetry | small |
| 13 | `explain.go`: named constant for the three fixed columns | code quality | trivial |
| 14 | `GT_LINT_MODULES=… bash scripts/lint-scope.sh` on `search/v4`, `watermill/v4`, `systemcatalog/v4`, `metaengine/mysqlengine/v4` | lint green | small |
| 15 | `GOWORK=off go test -race -count=1 ./...` in `watermill/v4` after the loop change | unverified edit | medium |

**Phase 3 — heavy gates**

| # | Item | Impact | Effort |
| - | ---- | ------ | ------ |
| 16 | `nix run .#check-coverage` | floor | medium |
| 17 | `nix run .#check-duplication` | clone gate | medium |
| 18 | `nix run .#check-generated-artifacts` (in the background, no short timeout) | freshness | medium |
| 19 | `nix run .#check-release-scripts` (carries the new retracts self-test) | release scripts | medium |
| 20 | `nix run .#lint-module -- watermill/v4 integration` | tagged-file lint | small |

**Phase 4 — release content**

| # | Item | Impact | Effort |
| - | ---- | ------ | ------ |
| 21 | CHANGELOG `[Unreleased]` rows: erraudit conversion, typed-nil fix, mesh-demo fix, `search/v4` deterministic encoding, watermill loop change, retracts gate fix | release truth | medium |
| 22 | Re-run the release drift audit at HEAD (which trains have production changes since their tag); the earlier audit is gone | wave plan | medium |
| 23 | CHANGELOG Wave A sections in the `## [module/vX — title (N tags)] — date` form; `check-changelog-symbols.sh` | release truth | medium |
| 24 | FEATURES rows for #179, #180, #182 and the `search/v4` change | inventory | small |
| 25 | Read Dependabot #183 and its CI; decide before or after the waves | dependency | small |
| 26 | `bash scripts/check-versions-manifest.sh --update` right before the wave; `bash scripts/check-readme-links.sh` | freshness | trivial |

**Phase 5 — cut**

| # | Item | Impact | Effort |
| - | ---- | ------ | ------ |
| 27 | Freeze the tree: clean, daemon-committed, no agent or second session editing | safety | trivial |
| 28 | `scripts/tag-release.sh --dry-run` for every Wave A train | safety | small |
| 29 | Wave A in order: `event/v4` v4.16.0 → `metaengine/v4` v4.27.1 → `metaengine/sqliteengine/v4` v4.10.1 → `system/v4` v4.21.0 → `catalog/v4` v4.17.0 → `systemcatalog/v4` v4.2.0; `cmd/cqrs-lint/v4` v4.23.0 independent | release | medium |
| 30 | Push both tags per train, `--smoke`, `nix run .#pin-sweep` between levels | release | medium |
| 31 | Wave B: `decider/v4` and `middleware/v4` first, then the rest in dependency order, one invocation per level | release | large |
| 32 | `scripts/batch-release.sh --smoke-all <manifest>` | release | small |
| 33 | `bash scripts/check-versions-manifest.sh --check --remote` and `bash scripts/tag-release.sh --audit --baseline scripts/audit-tag-baseline.txt` | release | small |
| 34 | `bash scripts/check-retracts-shipped.sh` after the wave | retracts shipped | trivial |
| 35 | Issue comments (#141, #179, #180, #182); load `github-voice` first | fleet | small |
| 36 | Close-out status report | record | small |

**Phase 6 — stop the recurrence**

| # | Item | Impact | Effort |
| - | ---- | ------ | ------ |
| 37 | Commit `scripts/ci-run-report.sh` (failed jobs plus logs, 25-per-page, REST logs) | every future triage | small |
| 38 | Commit a light-gates runner script | every future check | small |
| 39 | Commit the release drift-audit script | every wave | small |
| 40 | `#check-release-readiness` flake app: one command for all pre-flight gates | release safety | medium |
| 41 | `.golangci.yml` ownership rule in AGENTS.md | stop the oscillation | small |
| 42 | Move the versions table out of the hand-edited README into a generated file | stop the nightly red | medium |
| 43 | CONTRIBUTING release checklist: twin tags, push before dependents, the tree-restore hazard | release safety | small |
| 44 | `gotchas-tooling-build.md`: treefmt `--no-cache`, API 502 and 25-per-page, logs of running runs | tooling | small |
| 45 | `gotchas-testing.md`: D9 wedge status and what was tried | testing | small |
| 46 | Nightly self-heal: run all gates and aggregate; md-go validator on PATH | gate coverage | medium |
| 47 | Add `check-libreports` and `check-retracts-shipped` to a workflow | gate coverage | small |
| 48 | Citation sweep: symbol-based citations or a per-citation commit | doc churn | medium |
| 49 | Bound the daemon's push build gate in time and fail loud (daemon repo) | push stalls | small |
| 50 | Harvest this section into TODO_LIST (docs-health HARVEST) when instructed | backlog | small |

## g) Questions I cannot answer myself

1. **Push.** The auto-commit daemon has not pushed master for 18.5 hours (24 commits; its build gate keeps restarting). May I run `git push origin master` myself (a fast-forward of 24 daemon commits), or do you want the daemon fixed first?
2. **Ownership.** A second session is executing the same list (it removed the dead functions, wrote the export tests, changed the command-bus loop at 23:57). Which session owns the release cut? Should I stop taking items it may be on, or keep to unclaimed ones only?
3. **Release gate.** Is a green CI run on the pushed HEAD enough to cut Wave A, or do you also want a local `#verify-serial` exit 0 first (about 7.5 hours, false-fails above load ~100)? And are `core/v5` (its first tag ends the free window) and `metaengine/dgraphengine/v4` in this wave or not (my default: not)?
