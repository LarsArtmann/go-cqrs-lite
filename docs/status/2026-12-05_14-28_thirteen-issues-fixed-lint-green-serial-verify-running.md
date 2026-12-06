# Status 2026-12-05 14:28: thirteen issues fixed in tree, lint green, serial verify running

Scope: this session only (lint cleanup of the 13-issue campaign + start of the full gate run).
Supersedes `2026-12-05_12-56_thirteen-issues-fixed-in-tree-12-lint-findings-open-full-gates-not-run.md`.

## a) Fully done

| Item                                                                         | Evidence                                                                                                      |
| ---------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| 12 golangci findings fixed across 6 files (see table below)                  | `GT_LINT_MODULES="cmd/cqrs-lint/v4 catalog/v4 systemcatalog/v4" nix run .#lint-scope` → 3/3 modules, 0 issues |
| `nix fmt`                                                                    | 6 files formatted, 0 changed                                                                                  |
| Code for 13 issues (#163, #167, #168, #170, #174–#182) with regression tests | owning module suites green (carried over from earlier in the session)                                         |
| CI red root cause addressed (iroh LTO strip, fuzz seeds, status row)         | commits `524cca524`, `7ab2ed74a`, `a44b8a65b`, `20ca839fa`                                                    |

Lint fixes, one subagent per file:

| File                                                   | Finding                                        | Fix                                                                                                           |
| ------------------------------------------------------ | ---------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `cmd/cqrs-lint/v4/pkg/rules/architecture/e014_e015.go` | 3× gochecknoglobals + modernize slicescontains | house-style `//nolint:gochecknoglobals // read-only lookup set` (same as e016/e023); loop → `slices.Contains` |
| `cmd/cqrs-lint/v4/pkg/rules/adoption/f033.go`          | prealloc                                       | `scopes := coachingScopes(ctx)` + `make([]finding.Finding, 0, len(scopes))`                                   |
| `cmd/cqrs-lint/v4/stale_audit_scope_e2e_test.go`       | staticcheck S1021                              | merged `var out string` with its assignment                                                                   |
| `catalog/v4/docserver/eventcatalog_rows.go`            | gochecknoglobals                               | existing nolint directive was on the closing-brace line; moved onto the `var` line                            |
| `catalog/v4/docserver/eventcatalog_groups.go`          | wsl_v5                                         | blank line between `var at int` and the `groups, at = …` assignment                                           |
| `systemcatalog/v4/enrich.go`                           | nolintlint + prealloc                          | removed stale `nolint:exhaustive`; `opts` preallocated from `cfg.enrichers[kind]`                             |

## b) Partially done

- **Full verify**: `nix run .#verify-serial` started 14:24 CET as background job 345, still running at 14:30 (pid alive). No result yet.
- **README link gate**: `check-readme-links.sh` reports one error: `docs/status/README.md` links the 12-56 status report, which exists on disk but was untracked in git at check time. A daemon commit absorbs it; the gate must be re-run afterwards. This report adds a second such row.
- **Working tree**: ~52 modified files uncommitted at 14:28 (the integration pass: API golden, CHANGELOG, baselines, skill refs, the six lint files). Relying on the auto-commit daemon.

## c) Not started

- `#check-coverage`, `#check-arch`, `#erraudit`, `#check-error-taxonomy`, `#check-gosec`, `#check-untested-exports` on this tree (queued behind verify, which must run exclusively).
- `nix run .#integration-dgraph` live run for #168 (only the query-shape unit test exists).
- Issue comments on the 13 issues; closing; module tags (catalog/v4, systemcatalog/v4, system/v4, event/v4, sqliteengine/v4, dgraphengine/v4, cqrs-lint/v4, core/v5).
- Re-run of Benchmarks and CI workflows to confirm the LTO strip on go1.27.4.
- #180 "Domains" stat card (grouping shipped; the card was not built).
- Harvest of next items into TODO_LIST.

## d) Went wrong

- **Lint was not run per subagent** during the issue campaign: 12 findings reached the parent. Fixed by running `lint-scope` myself before dispatching fixes; should be a standing step.
- **Status report written before lint was clean** (12-56 report title already stale); this file supersedes it.
- **Background job output is invisible until the end** because the command pipes through `tail -80`; no `build/verify-chain-*.log` to poll. Next time redirect to a durable log file.
- **Load 57 at verify start**; fell to 12 by 14:28. Verify started inside a load spike, so its runtime is inflated.
- **No git history discipline**: four daemon commits mix six issues each. Not repairable without the user's answer (question 2).

## e) What to improve

- Run `lint-scope` on every touched module before a subagent reports, not after.
- Always redirect long gate output to `build/<gate>-<ts>.log` so progress can be checked.
- `check-readme-links.sh` should skip status rows whose target exists on disk but is uncommitted, or the status ritual should write the report and the row only when a commit is imminent.
- The `gochecknoglobals` suppression-by-directive pattern is now in four architecture rule files; a shared `isNamedReceiver`-style helper package for read-only lookup sets would remove the need for the directives.

## f) Next (ordered)

1. Read job 345 result; fix anything red.
2. `bash scripts/check-readme-links.sh` after the daemon commits the two status reports.
3. `nix run .#check-coverage` (new tests in 9 modules likely move package floors; `--update` only on real improvement).
4. `nix run .#check-arch`.
5. `nix run .#erraudit`.
6. `nix run .#check-error-taxonomy`.
7. `nix run .#check-gosec`.
8. `bash scripts/check-untested-exports.sh` (6 foreign `search/v4` symbols red; see question 3).
9. `bash scripts/check-test-skips.sh` (`search/v4/score_test.go:159`, foreign).
10. `bash scripts/check-canonical-facts.sh` (missing row for the 2026-12-04 d2 status report, foreign).
11. `nix run .#integration-dgraph` for #168.
12. `nix run .#test-all-backends` (graph pin changes touch sqlite/turso; #167 pinned CTEs on other SQL engines untested).
13. `nix run .#check-engine-capabilities` (the `graphPinned` probe may change the generated matrix).
14. `nix run .#check-package-surface` after the lint edits (baseline was re-pinned before them).
15. `nix run .#check-duplication` (the `eventcatalog_rows.go`/`enrich.go` edits are small, but the gate is cheap).
16. `nix run .#check-file-size`.
17. `nix run .#check-test-runtime` (verify's GT_JSON run feeds it; new e2e test adds seconds).
18. `nix run .#check-test-sleeps`.
19. `nix run .#check-adr-numbering` (no ADR was written for #176/#181 rule changes; decide if one is needed).
20. Comment on the 13 issues with fix summary + owning commit.
21. Tag the 8 modules via `tag-release.sh`/`batch-release.sh` after per-module `GOWORK=off go test -count=1 ./...` over the changed set.
22. Re-run the `ci.yml` and `benchmarks.yml` workflows; confirm the iroh strip step on go1.27.4.
23. Remove the strip step once the CI runner is on go1.27.5 (golang/go#83126).
24. Build the #180 Domains stat card or close #180 as shipped-without-card.
25. Run `cmd/api-stability` `TestEvery` after the daemon commit (golden and code must land together).
26. `TestMirrorLockstep` after the same commit (allowlist row for `event/v4 Unwrap`).
27. `system/v4` `Unwrap` test under GOWORK=off once event/v4 is tagged (it skips until then).
28. `tursoengine` graph path: confirm the `INDEXED BY` pin does not regress the IVM/turso plan cache.
29. Harvest this file's items 20–29 into `TODO_LIST.md`.
30. `FEATURES.md` row check for #179 theming and #180 grouping (only rule count and override wording were touched).
31. Skill `recipes.md` fence catalog: the theming/grouping paragraph passed doc-check, but `TestRecipesCatalogCoversFile` was not run.
32. CHANGELOG `[Unreleased]`: 9 Fixed rows cite symbols; `check-changelog-symbols.sh` green at 12:56, re-run after any further edits.
33. `docs/api_surface.txt` vs `cmd/api-stability` golden: confirm both carry the same 9 new exports.
34. Live `#check-csp` and `#check-eventcatalog` (docserver layout was wrapped by `docsShell` for #179).
35. `#check-architecture-reference` (redaction contract over the 11 rewrapped layout sites).
36. `scripts/strip-iroh-lto.sh --self-test` once more inside `nix run .#check-release-scripts`.
37. `#check-fuzz`-equivalent: run the three new fuzz targets for 30s each to prove the CI seeds parse.
38. `#check-lint-config` (golangci config hash unchanged by the nolint additions; verify anyway).
39. Decide the fate of the four mixed daemon commits (question 2).
40. #168: after the live dgraph run, record the timing before/after in the issue comment.
41. #163: record the 50k-row backfill timing (~180µs) in the issue comment.
42. #167: record 2.17s → 1.56ms in the issue comment with the `EXPLAIN QUERY PLAN` diff.
43. Close the stale 12-56 status report (superseded by this file) in `docs/status/README.md`.
44. `bash scripts/census-fleet.sh` is NOT needed (no deletions this session); skip.

## g) Questions for the owner

1. Close the 13 issues now with a fix comment, or only at tag time?
2. Keep the four daemon commits (`524cca524`, `7ab2ed74a`, `a44b8a65b`, `20ca839fa`) as-is, or rewrite into one commit per issue?
3. `search/v4` is red on `check-untested-exports` (6 symbols) and `check-test-skips` (`score_test.go:159`), and the 2026-12-04 d2 status report lacks a canonical-facts row. Another session's work: leave alone, or fix?

## Session facts

- HEAD at report time: `20ca839fa`; ~52 uncommitted files.
- Load: 57 at 14:21, 12 at 14:28, 16 at 14:30.
- Subagents: 6 z.ai `glm-5.3-flash`, one file each; all reported green on their own package.
