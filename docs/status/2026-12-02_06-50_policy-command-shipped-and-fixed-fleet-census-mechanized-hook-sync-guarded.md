# Status: `policy` command shipped and then fixed, fleet census mechanized, hook-sync guarded

**Report time:** 2026-12-02 06:50 CET (from `date`) · **HEAD:** `e3f689aef` on `master`
**Predecessor:** [tidy gate guarded, policy command in flight](2026-12-02_04-26_tidy-gate-guarded-policy-command-embedded-parity-fixed-three-commits-unpushed.md). This report covers 04:26 to 06:50: the predecessor's "exact next steps" 1 to 4 and 8, plus the plan tasks M80 (done) and the first M81 trend row.
**Plan:** [2026-11-28 SUPERB plan](../planning/2026-11-28_19-00_SUPERB-default-best-architecture-lint-policy-lock-system-defaults-keys-fleet-pareto-plan.md). **Committed this session: 4 commits.**

## Commits (all authored, hook green on every one)

| Commit      | What                                                                                                                                                                                                                                                                      | Paths |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- |
| `78a25b739` | `cqrs-lint policy [--path] [--format text\|json]`: every owner-policy violation, JSON array as the census data source; README, CHANGELOG, api golden (+17 exports), package-surface row re-pinned 194 to 204, errname exclusion, CLI probe with self-test fault injection | 27    |
| `13b5a9e74` | **A defect found by using the new command**: `policy --path DIR` from a config-less cwd judged tag defaults and reported "no violations" for a project with three. Root cause, regression test, probe hardened                                                            | 7     |
| `c57a86c65` | `scripts/census-lint-configs.sh` + `scripts/lib/census_lint_configs{,_selftest}.py`; first evidence artifact + trend file; FEATURES row (owner policy had none); TODO M80 done, M81 open; `#check-release-scripts` runs the self-test                                     | 10    |
| `e3f689aef` | `scripts/check-hook-sync.sh` (+mutation-tested `--self-test`), wired into the hook and `#check-release-scripts`; ADR-0170 dated evidence addendum; two TODO rows (BuildFlow upstream two-tick, `--toolchain` tidy)                                                        | 10    |

Push state: the auto-git daemon has pushed everything up to `c57a86c65`; `e3f689aef` is local only. I pushed nothing.

## Verified here (fresh commands, this session)

```text
cd cmd/cqrs-lint/v4 && GOWORK=off go test ./... -count=1      20/20 ok, three times (after each commit)
cd cmd/api-stability/v4 && go test -run 'TestEvery|TestMirrorLockstep'   ok
GT_LINT_MODULES="cmd/cqrs-lint/v4" bash scripts/lint-scope.sh            0 issues (after 4 fixes: errname, 2 golines, SA4006)
nix run .#check-{package-surface,file-size,untested-exports,arch,lint-config}   green
bash scripts/check-cqrs-lint-cli.sh [--self-test]                        both green, twice
bash scripts/check-staged-modsums.sh via the REAL hook, throwaway worktree  untidy event/v4 go.mod REFUSED rc=1 naming the module and repair; tidy ACCEPTED rc=0
bash scripts/census-lint-configs.sh --self-test                          green; 11 mutants, 11 caught (2 assertions tightened after survivors)
bash scripts/check-hook-sync.sh --self-test                              green; 3 mutants, 3 caught (1 tightened after a survivor); fired live on commit e3f689aef
nix run .#check-release-scripts                                         all green with both new self-tests in it
nix run .#check-{adr-numbering,md-go,canonical-facts}                    green
```

## Facts established

- **The `policy --path` defect class:** a lint run binds its config from the process cwd and repairs that only when the cwd carries a config of its own (`TestRebindForeignCwdConfig_NoCwdConfigIsNoop` pins that as deliberate for lint). The policy command inherited it. Its unit tests and the CLI probe both sat in `cmd/cqrs-lint/v4/`, which has its own `.cqrs-lint.json`, so the rebind happened to fire and both passed. The census was the first caller from a config-less cwd and would have recorded a false "0 violations" fleet.
- **First mechanical census** (`docs/evidence/lint-config-census-2026-12-02_05-40.json`, fleet set fixed: `<FLEET_ROOT>/*/.cqrs-lint.json`, depth 1, hidden and `go-cqrs-lite*` excluded, worktrees flagged): **33 configs, 205 disable entries, 76 violations across 26 repos, 0 owner waivers.** 50 locked-rule disables (F005 11, F032 8, S002 7, F004 6, F007 6, S006 4, F003 3, S003 3, D013 2), 26 refused-class reasons. **23 of the 26 refused reasons sit in `scorecard.waivers[].reason`**, 3 in `rules.disable-reasons`. Reproduces the five earlier real-run facts exactly (crm 5, crush-daily 5, journal 3, bank-sync 1, webphone 0). Seven clean: BuildFlow, InboxClean, PapDashboard, Zlota44, browser-history, go-credentials-store, webphone.
- **The grep and the linter disagree on purpose:** the rejected-premise grep over `rules.disable-reasons` finds 2 (KeyHolderAI B014, F009: premises on non-locked rules); the linter's refused-class count is 26. The grep is the cross-check, the linter the authority.
- **Worktrees in the set:** 2 groups (crm + 4 stage worktrees, cqrs-htmx + w3). Flagged, not deduplicated, so 33 counts directories, not repositories.

## In flight, not mine

A concurrent dedup/modernize sweep left 18 files modified in the working tree (`art-dupl:accept` on core/v5 copy-forward twins, `.art-dupl-baseline.json` re-pin, `slices.Sorted(maps.Keys(...))` in catalog, `pkg/policy/policy.go`, `scanner_calls_batch_test.go`). Not committed by me, not reverted. It also reformatted two of my just-committed files (ruff + JSON indent); those landed in `e3f689aef` after verifying the evidence JSON is semantically identical.

## `#verify` (f3): BLOCKED by a pre-existing build failure, not by my commits

`scripts/verify-chain.sh` refused at preflight: `scripts/verify-docs.sh` fails at `nix run .#build` with `iroh-go: disallowed LTO section ".llvmbc" in #cgo LDFLAGS` (the dependency's prebuilt `libiroh.a`). **Reproduced byte-identically at the pre-session base `062b5de89`** in a clean worktree, so it predates this session; the first tidy commit only removed indirect requires from `metaengine/irohengine/v4/go.mod` and did not move the iroh-go version. Until that is addressed, `#verify` cannot go green on any commit (the preflight step is hard-wired).

What I ran instead, on a clean detached worktree at `e3f689aef`, every gate `#verify` contains except the broken build and the load-guarded whole-repo `#lint`/`#check-coverage`:

| Gate                                                                                                                                                                                                                                                                                           | HEAD `e3f689aef`                           | base `062b5de89`                                 |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------ | ------------------------------------------------ |
| check-go-version, check-nix-hashes, check-file-size, check-package-surface, check-cycles, check-flake-lock-coherence, check-arch, check-modsums, check-lint-config, check-test-sleeps, check-test-matrix, check-systemscenario-adoption, check-md-go, check-api-stability, check-turso-version | OK                                         | not run                                          |
| check-untested-exports                                                                                                                                                                                                                                                                         | FAIL, 8 (all `search/v4`)                  | FAIL, 9 (one fewer: my test named `DisabledSet`) |
| check-test-skips                                                                                                                                                                                                                                                                               | FAIL, 1 (`search/v4/score_test.go:159`)    | FAIL, same                                       |
| check-error-taxonomy                                                                                                                                                                                                                                                                           | FAIL (`metaengine.or_groups_need_go_scan`) | FAIL, same                                       |
| check-error-taxonomy-tests                                                                                                                                                                                                                                                                     | FAIL, 2 (`projectionhost.dlq_corrupt_*`)   | FAIL, same                                       |
| check-cue-config                                                                                                                                                                                                                                                                               | FAIL                                       | FAIL, same                                       |

Sixteen green; five red, each reproduced identically at the base, none in a file this session touched. Recorded as one TODO_LIST row.

## Still owed

- `#verify` once the iroh-go LTO build failure is addressed (TODO row). Re-read CI after the daemon pushes `e3f689aef`.
- The `search/v4` symbols on the untested-exports gate (8, foreign, pre-existing).
- The status report 04:26 is bannered as superseded; this file and both banners are uncommitted.

## Owner questions, unchanged

1. May I push `e3f689aef` (the daemon will anyway; I pushed nothing)?
2. D45 lock rollout.
3. BuildFlow `go-work-sync`: file upstream, or keep the local skip only? (TODO row has the two ticks.)
4. D44, D46, D47 still open.

## Next in plan order

M19, M20, M14 to M18, W2.
