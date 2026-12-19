# Five red CI jobs on 0f1a6c35f fixed locally and re-verified, 92 go.sum files tidy again, final three gates queued in quiet windows: status at 2026-12-15 08:26 CET

> **Report of the same manager session as the [06:02 report](2026-12-15_06-02_shadow-tests-and-ci-causes-landed-docs-closed-out-machine-load-400-blocks-the-final-gates.md),
> covering 06:02 to 08:26.** Every line is a command output read in that
> window. The tree is clean and equals `origin/master` (`3b7ab2005`, 0 ahead, 0 behind). CI for that head is queued on GitHub at 08:26; the result is not known. Load average 86 to 110 at 08:26.

## Scope line

| Check                                                        | Result                                                                                                                                                                             |
| ------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `git status --short`, `origin/master...HEAD`                 | clean; 0 / 0 on `3b7ab2005`                                                                                                                                                        |
| load average at 08:26                                        | 86 / 85 / 97 (32 cores)                                                                                                                                                            |
| CI on `0f1a6c35f` (pushed 05:38Z)                            | 5 failed jobs: Nix Flake Check, Verify (fast pre-merge gate), Shell Format Drift, Module go.mod/go.sum Tidy, Module cmd/api-stability/v4. Gates Rollup failure. Benchmarks success |
| all 5, after my fixes, local re-check                        | format check exit 0; shfmt `-d` exit 0; `cmd/cqrs-bench/v4` lint 0 issues; `check-modsums` 106 of 106 tidy; `TestEveryModuleGoSumIsTidy` ok                                        |
| CI on `3b7ab2005`                                            | queued (CI, Dependabot Updates in progress); Autoretry success and skipped                                                                                                         |
| `verify-fast` at load 172 to 200 (earlier)                   | exit 1, ONE failure: `cmd/cqrs-lint/v4` hit the 5 minute package limit on `TestMultiModuleBuildContext_*`                                                                          |
| the same two tests standalone at load 200                    | pass (package 879.6 s)                                                                                                                                                             |
| `#check-coverage` at load 172 to 200                         | exit 1, 4 rows that are tests not finishing under load (no baseline touched)                                                                                                       |
| quiet-window chain (lint, coverage, verify-fast, ceiling 45) | started 08:05 at load 89, still waiting for the window at 08:26 (logs `~/.cache/cqrs-ci-1214/i-*.log`)                                                                             |

## a) Fully done

1. **All five red CI jobs on `0f1a6c35f` have a root cause and a fix, each re-verified locally** (logs under `~/.cache/cqrs-ci-1214/ci2/job1..5.log`):
   - Nix Flake Check: `cmd/cqrs-bench/v4/profiling_test.go` unformatted. `nix fmt` changed 1 file; format check exit 0.
   - Verify (fast pre-merge gate): the same file, 3 findings (gofumpt, 2 whitespace). Lint now 0 issues.
   - Shell Format Drift: 5 scripts drifted (`check-error-taxonomy-tests.sh`, `check-readme-deprecated.sh`, `check-rule-count.sh`, `check-versions-manifest.sh`, `probe-proxy-tags.sh`). `nix develop -c shfmt -w scripts/`; `-d` exit 0.
   - Module go.mod/go.sum Tidy and Module cmd/api-stability (`TestEveryModuleGoSumIsTidy`): 92 modules were not tidy. `GOWORK=off go mod tidy` in each of the 92 listed modules removed 1974 lines; gate green.
2. **`verify-fast` read back in full**: every package passed except `cmd/cqrs-lint/v4`, which timed out at the 5 minute package limit while two tests ran 4m32s. Both pass standalone; no test change needed.
3. Everything listed as done in the 06:02 report stays done.

## b) Partially done

1. **The final three gates** (full lint, coverage, verify-fast): queued inside `nix run .#quiet-window-run --ceiling 45` since 08:05; the window has not opened (load 86 to 110). No result yet.
2. **CI green on GitHub**: fixes are pushed, CI is queued. The 3 jobs red on `d561be36e` were green on `0f1a6c35f` except Verify (for the new reason above).

## c) Not started

1. Nightly Gates and Gates Rollup on the new head (Rollup is red for `0f1a6c35f` by construction).
2. Verifying the 7 reported defects (F-1214a to g in TODO_LIST).
3. The Go scheduler reproducer, the boundedness family, #187.
4. Archiving the 118+ live status reports.

## d) Broken or wrong

1. **The go.sum files flip-flop.** I tidied 92 modules on 2026-12-14 (1976 lines). At 01:14 today all 92 go.sum files had the `X/go.mod h1:` lines back (commits `dff49f0e9` and about 90 siblings), only insertions, no go.mod change, and CI failed the tidy job. I tidied them again (1974 lines). I did NOT find which process re-adds them. Candidates: `go work sync` in another session (AGENTS.md ground rule 2 describes exactly this signature) or a workspace-mode build with `-mod=mod`. The ping-pong also shows on a single module: `command/v4/go.sum` had the 9 lines added on 12-10, removed 12-11, added again 01:14 today, removed by me now. Until the writer is found, every tidy job can go red again at any time.
2. **Machine load 86 to 418 for the whole session.** It produced one void `verify-fast` (a lint package timeout), one void coverage run, and one lint timeout on a module with 0 findings. None of the three final gates has a clean run.
3. **My `add-status-row.sh` call** for the 06:02 report was followed by no `nix fmt` at that time; the README link check passed, the format check passed later.
4. **Five shell scripts were reformatted by me** although another session had touched them; format only, no content change.

## e) What to improve

1. **Find and stop the go.sum re-writer.** A pre-commit hook refuses an untidy staged go.sum (`scripts/check-staged-modsums.sh`), but it passes a sum that is a superset. The check-modsums job catches it only after push. The hook should run the same tidy diff as the job, or AGENTS.md should name the writer once found.
2. **Load guard on the gates**: wrap lint, coverage and verify in `quiet-window-run` by default in the flake apps (I had to do it by hand; the window never opened in 20 minutes at ceiling 45).
   2b. **`cmd/cqrs-lint/v4` needs more than 5 minutes under load**: its two multi-module tests build real packages. Either a per-package budget exception in `#verify-fast` or a lighter fixture.
3. **Coverage gate should fail differently when tests failed during the measurement** (4 false regressions in one run).
4. **`go-env.sh` should run the iroh LTO strip** (still not done).
5. **Subagent defect lists need a verification pass** before they rot.
6. **Archive status reports** (more than 118 live).

## f) Next (ranked)

1. Read the quiet-window chain results (`i-lint.log`, `i-coverage.log`, `i-verify-fast.log`); fix root causes if any.
2. Read CI on `3b7ab2005` once it runs; confirm all jobs green.
3. Identify the process that re-added the go.mod hash lines at 01:14 (check other sessions' shell history, `go work sync`, workspace builds); then fix or document it.
4. Trigger `nightly-gates.yml`, then `gates-rollup.yml`; read the repeat leg for the watermill racing tests.
5. Add `bash scripts/check-modsums.sh` to the pre-commit path for go.sum changes, or raise the staged check to an exact tidy diff.
6. Add the iroh LTO strip to `scripts/go-env.sh`.
7. Raise or exempt the `cmd/cqrs-lint/v4` package timeout under load, or speed up `TestMultiModuleBuildContext_*`.
8. Make the coverage gate distinguish timed-out tests from lost coverage.
9. Add a load guard to the lint, coverage and verify flake apps.
10. Verify F-1214a (`compareRowsByValue`: identical engines unequal) and file it if real.
11. Verify F-1214b (shadow write holds the per-query fold lock).
12. Verify F-1214c to f (promotion, re-add, `recordProgress` without caller, cancelled catch-up).
13. Verify F-1214g (`search/v4` weight 0, empty term, negative radius).
14. Write the Go scheduler reproducer (T-1214a); probe go1.27.5.
15. Add the production note to the watermill skill (T-1214c).
16. Decide T-1214b (pressure-stall code in benchkit).
17. Run `#check-test-sleeps` and `#check-test-skips` on the new shadow and racing tests.
18. Run `#check-api-stability` and `#check-md-go` once on the pushed head.
19. Run `cd cmd/doc-check/v4 && GOWORK=off go run .` after the doc edits.
20. Owner: D-1214a close #163, #170, #174 to #182.
21. Owner: D-1214b merge or close Dependabot PR #189 (Dependabot Updates workflow is running on the new head).
22. Owner: D-1214c #204 and #187.
23. Owner: D-1214d the package-surface re-pin to 186.
24. Check the 2 shadow test functions over 30 physical lines against the function-size rule.
25. Re-run `#check-duplication` after any further test growth.
26. Archive finished status reports down to 10 live.
27. Re-run `bash scripts/check-libreports.sh` after the doc edits.
28. Triage the boundedness family #190 to #204.
29. Reproduce #187 on an ephemeral Dgraph.
30. Record the quic LTO requirement in AGENTS.md until go1.27.5.
31. Run `nix run .#check-release-scripts` (the 5 reformatted scripts are gate scripts; their self-tests were not re-run after the shfmt pass).
32. Confirm the nightly `#test-repeat` leg on GitHub for the rewritten racing tests.

## g) What I cannot find out myself

1. The quiet window never opened in 20 minutes at ceiling 45 (load 86 to 110). Should I keep waiting for lint, coverage and `verify-fast`, or do you want the other load sources stopped?
2. I found that all 92 go.sum files were rewritten at 01:14 today but not by which session or command. Was that you (a `go work sync` or a workspace build), and should I add the exact tidy check to the pre-commit hook so it cannot land again?
3. May I close #163, #170 and #174 to #182 and merge or close Dependabot PR #189 once CI is green?
