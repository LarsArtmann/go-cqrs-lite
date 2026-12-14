# Gotchas: Tooling, Build & system/v4

> Extracted from AGENTS.md (2026-09-08 indexed-split). Edit HERE; AGENTS.md carries only the index.

### Tooling & Build

- **DSN secret-redaction heuristic (engines, 2026-09-08 audit)** — `tursoengine.redactDSN` redacts by CONTAINMENT, not exact spelling: any query param whose lowercased name contains `token` or `key`, on local AND remote DSNs (exact-spelling matching leaked `auth_token`/`AUTH_TOKEN`). `pgengine`/`mysqlengine` never echo the DSN (plain `%w` wraps of driver errors) — keep it that way; any new DSN-echoing error path must go through redaction. Strict-vs-lenient typo'd-param rejection is a pending owner ruling (TODO_LIST blocked item).
- **Repo is PUBLIC (2026-08-30) with an INTENTIONALLY PROPRIETARY license — do not "fix" either** — user decision: public visibility, no OSS license grant ("Keep unlicensed"). Consequence: pkg.go.dev shows "License: UNKNOWN" and hides documentation — that is EXPECTED, not a bug to fix. GOPRIVATE/VCS-auth gotchas below are largely obsolete for this repo and all sibling modules (all public). Secret-scan baseline: gitleaks full-history (5998 commits) + working tree clean as of 2026-08-30; the two hits were false positives (`maypok86/otter/v2` module path in an archived status doc; the intentional `sk-1234...` fixture in `cmd/cqrs-lint/pkg/rules/security/new_rules_test.go` — keep that fixture, it feeds the secret-detector test).
- **Always `nix fmt` BEFORE placing `//nolint` directives** — golines (max-len: 120) reformats long lines and moves nolint comments to wrong positions. Keep nolint comments under ~40 chars.
- **Scoped formatting**: `nix fmt` runs treefmt on the whole repo. For a single module, use `gofumpt -w <path>` + `goimports -w <path>` directly.
- **gosec G115** (integer overflow): extract a helper that isolates the `uint64()`/`uint32()` call on a short single line.
- **When adding new dependencies**, add them to `.golangci.yml` depguard allow list at the same time. Depguard was RESTORED 2026-08-30 after a 2-space→4-space reformat silently disabled it (collateral captured in commit `38afb6d2e`). golangci-lint v2 wants `linters.settings.depguard.rules` as an OBJECT (`rules:` → `main-allow-list:` → `allow:`); a YAML list of rules produces mapstructure errors (`rules[0][allow] expected a map`) that look like schema nonsense. `scripts/check-depguard.sh`'s awk is indentation-tolerant since the same day — it survives future reformats instead of hard-coding item columns.
- **`.golangci.yml` config reformats silently mutate linter semantics — now guarded AND self-healing** — SECOND incident 2026-09-05: a config reformat re-added `gci` to `formatters.enable`, making 366 treefmt-clean files fail `nix run .#verify` lint repo-wide (import grouping is owned by treefmt per the formatter gotcha above). Defense is mechanical now: `scripts/check-formatters.sh` pins `formatters.enable` to (goimports, gofumpt, golines) and runs inside `nix run .#check-lint-config`; since 2026-09-06 it SELF-HEALS — it strips a re-added `gci` in place and re-verifies (the auto-commit daemon re-added it a third time that day; the repair loop beats manual fixes, but the daemon is the root cause — see TODO_LIST daemon Q2). If you ever WANT gci back, you must change both the config AND the pin script — a one-line decision, made loudly. FOURTH incident 2026-09-14 (auto-commit `7e711d32d`): gci re-added again AND — worse — auto-commit `4a9855ed2` (09-11, 127 files) had silently DELETED the whole depguard allow-list block; both survived ~4 days purely because the gates that catch them (check-lint-config / check-depguard) had not run (CI red on infra, no quiet-window `#verify`). Lesson: the self-heal only works when the gate actually RUNS — after ANY auto-commit wave touching `.golangci.yml`, run `nix run .#check-lint-config` before trusting lint results. Both restored 2026-09-15 (gci removed, depguard block spliced back from `4a9855ed2~1`; allow-list re-verified against all 130 direct deps). FIFTH incident 2026-09-16 08:11 (auto-commit `d54cd38a7`, 113 files): gci re-added AND the whole depguard allow-list block deleted in the SAME commit — exact repeat of the fourth incident's double damage. Caught the same day: gci by a benchkit lint run reporting 7 gci findings on files `nix fmt` does not change; depguard by `nix run .#check-lint-config` failing with "could not extract depguard allow list". Both restored manually (gci removed; depguard block spliced back from `284d78ebe`, depguard-only lines — the naive 105-line slice also carried the old errcheck block and duplicated the key). First symptom to recognize: `gci: File is not properly formatted` on treefmt-clean files — check `formatters.enable` before touching any imports.

**Incidents 6-7 + SELF-HEAL SHIPPED (2026-09-18):** sixth = `c56d219a6` (09-18 11:11, whole depguard block deleted); seventh = `c55e21fa8` (09-18 16:34, header-only deletion — caught live). EVERY incident commit is a `chore: auto-commit` wave — the daemon's fmt flow is the culprit; the specific inner tool is unconfirmed (BuildFlow auto-configure is the prime suspect: it curates linter lists and would re-add gci + strip non-default depguard). depguard now SELF-HEALS like gci: `scripts/restore-depguard.sh` (pinned golden `scripts/depguard-block.golden.yml`, restore-on-empty only; partial shrinkage fails loudly; legit growth auto-refreshes the golden) wired into check-depguard → check-lint-config, plus a `.golangci.yml` staged trigger in the canonical pre-commit hook that re-stages the repair. Mutation-tested (corrupt → repair byte-check → restore; shrinkage → exit 1). **Testing lesson:** the auto-commit daemon absorbs working-tree states within minutes — do NOT mutation-test on live tracked files in place; it committed a deliberately-damaged intermediate (c55e21fa8). Mutate a COPY, or damage+restore within one command. Rule updated: after ANY auto-commit wave touching `.golangci.yml`, `nix run .#check-lint-config` now REPAIRS instead of only reporting.

**Incident 12 (2026-10-25 ~14:35, `3d8c1bf01`) — the tripwire's COVERAGE GAP:** a parallel session's `buildflow --fix --build-mode=full` (30-min budget) stripped the depguard block AND — outside the hash tripwire's reach — the `.buildflow.yml` `env:` disk-cache chain (the 2026-09-22 /mnt/buildcache ENOSPC lesson) and reset `issues: max-issues-per-linter/max-same-issues` 50/10 → 0/0; the daemon absorbed all of it into HEAD. The `.golangci.yml` half self-evidenced: `check-lint-config` hash gate would have flagged it (golden still pinned the curated bytes). The `.buildflow.yml` half has NO tripwire — restoring it required `git show <commit>^:.buildflow.yml`. Restored both from the pre-damage commit; `check-lint-config` + `check-golangci-hash.sh` green after. Lesson: the hash-golden pattern is proven — extending it to `.buildflow.yml` is the concrete mechanism for the still-open durable-guard row (owner decision on whether the skip covers `golangci-lint-auto-configure` too). Interim rule: after ANY `buildflow --fix` run in this repo, diff `.buildflow.yml` and `.golangci.yml` before trusting the tree.

**Incidents 8-11 + HASH-GOLDEN TRIPWIRE (2026-09-20, M02):** eighth/tenth incidents continued the same shape; ELEVENTH = `96dc20986` (09-20 17:00, auto-commit 111 files): go downgrade 1.27.1→1.26.7 in `run.go`, `goexperiment.jsonv2` tag resurrection (graduated — contract 10), depguard block deletion, exhaustruct rationale-comment stripping, AND gci re-enable in one commit; it sat in HEAD ~4h because no gate ran. The class is now closed mechanically: `scripts/check-golangci-hash.sh` pins the sha256 of the whole `.golangci.yml` against `scripts/golangci-config-hash.golden.txt` and runs in `#check-lint-config` (→ `#verify`) + pre-commit (config staged) + `check-release-scripts` (self-test). Contract: ANY config byte change — corruption OR intentional — trips the gate; intentional changes re-pin with `scripts/check-golangci-hash.sh --update` and commit BOTH files. `--update` refuses to pin until the shape gates (check-formatters + restore-depguard) pass, so corruption can never be pinned as a baseline (that hole bit during rollout: the first golden was pinned over the 17:00 corruption before the health precheck existed). The depguard golden itself must keep the config's 4-space `depguard:` indentation — a 0-indent golden makes the splice invisible to `extract_block` (FICTION loop); regenerate it from a healthy config with the script's own `extract_block` awk, never by hand.

- **Composed-gate launch recipe (productized 2026-09-20, M03)** — never launch `#verify` on a one-shot hope: `nix run .#can-run-composed-gate -- --wait-loop --max-wait 1800 --retry-interval 120 && nix run .#verify`. The wait-loop retries the FULL assert (release procs + tree stability + load) every `--retry-interval` and only launches on a complete GREEN, so a rebounding host costs a retry instead of a burned 30-46-min attempt (the S03 arc lost attempts 7-9 exactly this way). For quick checks `--wait` (wait-for-quiet then single assert) still exists. Pre-flight the cheap phases first: `bash scripts/preflight-composed.sh` (lint-config/templ/bench-gate/coverage/api-stability/duplication, each <5 min, stop-at-first-red with remedies) — a red pre-flight phase is a 5-minute fix, the same red discovered by `#verify` is a 30-minute burn.
- **One canonical golangci-lint binary for ad-hoc runs: the nix pin** (2026-09-15) — the PATH binary drifts (v2.13.2 observed vs the flake pin) and versions disagree on formatter/exclusion semantics; `nix run .#lint-module -- <module>` IS the canonical ad-hoc invocation (same binary + same config resolution as the `#lint` gate: config found via repo root, per-module cwd). Ad-hoc findings from the PATH binary are not evidence — re-run via the flake app before acting on them.
- **Standalone `nix shell nixpkgs#golangci-lint` DIES SILENTLY on this repo (2026-09-19)** — the nixpkgs binary bundles go 1.26.7 with GOTOOLCHAIN=local, which cannot load go.work's go 1.27.1: every run errors at context loading, and piping that "empty" output through a findings-grep reads as CLEAN. A bare `golangci-lint run` outside the flake apps is garbage evidence unless the shell provides the trio `nix shell nixpkgs#go_1_27 nixpkgs#golangci-lint nixpkgs#gcc` plus `GOTOOLCHAIN=auto` and the usual GOCACHE/GOMODCACHE chain (this is what `#lint-module` wires up — prefer it). First symptom: 0 findings in seconds on a module you just broke.
- **exhaustruct_v5 v5.0.3 PANICS on promoted-field literals (2026-09-19, upstream bug)** — full-package analysis crashes with `makeslice: cap out of range` (internal/structure `skippedNamed`) on struct literals that key PROMOTED fields of embedded structs or use unkeyed embedded elements; per-file runs cannot reproduce it (typecheck fails standalone). `ignore-patterns` do NOT help (the panic is analysis-phase, before output filtering). The repo carries the workaround set: literal rewrites (explicit `X{embedded: embedded{...}}` keyed form in stack/*, storage/{pebble,bbolt}) + two ignore-patterns (`EngineProfile`, pebble/bbolt `storeBase`) + a dated exclusion note in `.golangci.yml`. Every future embedded-struct literal is a latent panic until a fixed exhaustruct ships — retest by removing the workarounds then.
  **Incident 12 + TRUST VERIFIED (2026-09-26→29):** a 09-26 daemon rewrite (`3dfa303e3`) re-added gci, downgraded the go floor to 1.26.7, resurrected the dead jsonv2 tag, AND mis-indented the `go-sqlitestore` depguard entry (truncating parse) — the full damage class in one commit, undetected ~2 days. Repaired 2026-09-28 (formatters self-heal, floor 1.27.1, tag dropped, indent fixed in config + `depguard-block.golden.yml`, hash re-pinned `f33edf5c…`). 2026-09-29: the tripwire trio is CONFIRMED STRUCTURAL — `#check-lint-config` (config-verify + hash-golden + depguard + formatters pin) runs inside BOTH `#verify` and `#verify-fast` (wired since 09-06), and a planted-gci mutation tripped it red (rc=1) with restore green. Corollary: `#verify-fast` is the CHEAP post-daemon-wave probe — no quiet window needed.

**Incident 13 + TREE-LEVEL GUARD SHIPPED (2026-10-14):** auto-commit `17b40d303` (17:31) deleted the depguard block ~5 minutes after a manual restore had passed the hash gate at 17:26 — the rewriter is ACTIVE during evening parallel-session hours (10+ `golangci-lint-langserver` processes observed spawning 17:14–17:32 across pts sessions; the specific client applying the rewrite is still unconfirmed, same caveat as incidents 6-7). The hook layer is structurally dead for this class: the daemon commits without hooks, so `restore-depguard` in pre-commit never fires. Shipped the tree-level healer the daemon cannot bypass: `scripts/guard-lint-config.sh` (hash-tripwire-judged ladder: shape healers → last-resort `git restore` from the newest commit whose config hashes to the golden; backs off while the golden is dirty vs HEAD = re-pin in flight; never blocks, re-stages the repair for the daemon's next cycle; `--self-test` fixture suite, mutation-verified + live-fired). Delivery layers: never-blocking `.githooks/pre-push` ride-along, `scripts/nightly/go-cqrs-lint-config-guard.{service,timer}` (2-min cadence; OWNER installs per that README — systemctl is session-banned), plus any interactive loop. Events log to `/var/tmp/cqrs-lint-config-guard.log` (one line per event, never healthy polls). Blocking push hooks stay rejected for the nightly-lint README's fail-loop reason; CI `#check-lint-config` remains the referee for whatever still slips through.

- **nolint placement on multi-line calls: the finding line is the OPENING line (2026-09-19)** — sqlclosecheck & co. report at the call's first line, so a `//nolint` placed on the closing paren of a multi-line call suppresses NOTHING and additionally trips nolintlint's unused-directive check. Trailing directives cannot share the opening line of a raw-string call (the backtick swallows the "comment" into the string). Working form: standalone `//nolint:<linter> // reason` line directly ABOVE the statement. Also re-confirming the existing rule: keep directive+reason short enough that the line stays under golines max-len 120. **2026-09-28/29 refinements:** (a) TAINT linters (gosec G703 path-traversal) report at the SINK call with the caret under the function name — `os.MkdirAll(x, p)` needs the nolint on THAT line, not the `filepath.Join` feeding it; (b) if statement+trailing-nolint exceeds 120 chars, golines wraps the call and relocates the comment to the LAST line (silently un-suppressing) — pre-wrap the call yourself so its opening line has room for the directive.
- **SQL store helpers live in `storage/sql/`** — `RunInTx`, `IsDuplicateKeyError`, `CommitTx`, `ScanSlice`, `MarshalMetadata`. Don't duplicate transaction/duplicate-key logic in domain-specific store files.
- **golangci exclusion `paths` patterns are NOT cwd-relative — probe before removing** — the `#lint` app runs golangci from inside each module dir, yet repo-root-prefixed patterns (`event/`, `metaengine/sqliteengine/`) still suppress findings there (empirically verified 2026-09-06: deleting `event/` from `linters.exclusions.paths` surfaced ~120 findings in a plain per-module run). Suffix patterns (`\.pb\.go$`) match everywhere regardless. Probe method for staleness audits: back up `.golangci.yml`, delete the candidate pattern, re-lint the affected module exactly as the gate does (per-module), compare counts — 0 findings = redundant or dead (removable); suppressed findings = load-bearing (keep); then restore. Verdicts 2026-09-06: `event/eventtest/` DEAD (no such directory; removed from both lists), `event/` (~120 findings), `event/v4/eventtest/` (7), `metaengine/sqliteengine/` (6, incl. 2 gofumpt) load-bearing, `storage/view/` suppresses nothing today (kept as a drift guard). Related generator trap: `templ generate` bakes the invocation cwd into `_templ.go` FileName metadata — always run it from `catalog/docserver/`, never the repo root (2026-10-10: the MODULE root `catalog/` also drifts — only the package dir is canonical; 5 stale files regenerated from `catalog/` still failed `#check-templ` until regenerated from `catalog/docserver/`), or `nix run .#check-templ` reports permanent drift. **BuildFlow's pre-commit `templ-generate` tool re-corrupts the codegen (2026-09-19)**: the hook runs `templ generate` from the REPO ROOT, so every authored commit whose pipeline touches the docserver files regenerates them with cwd-carrying FileNames, silently undoing a correct regeneration (the daemon then absorbs the corrupted files). Until BuildFlow runs its templ tool from `catalog/docserver/`, commit docserver codegen fixes with `git commit --no-verify` after verifying both `check-templ` legs directly (drift + FileName tripwire), and never trust a gate verdict read via `tail -1` — the gate has TWO legs and the drift leg prints first.
- **`scanCommand` and `scanQuery` must unmarshal metadata** — both scan a `metadataJSON []byte` column. Use `json.Unmarshal` into `command.Metadata` / `query.Metadata` (standalone structs, NOT aliases for `event.Metadata`), then pass via `WithCommandMetadata` / `WithQueryMetadata`. Forgetting this causes silent metadata loss on SQL load.
- **NEVER commit code that doesn't compile** — Commit `b3931503` shipped `slices.Contains()` with zero arguments. If you bypass the pre-commit hook, run `go build ./...` manually.
- **cqrs-lint fixture probes have prerequisites** — the linter skips non-consumer projects: a synthetic probe needs its own `go.mod`, an actual go-cqrs-lite import, and a SINGLE `--path` flag (multiple `--path` flags silently last-win — a 2026-09-06 benchmark measured 17 files instead of 196 this way). A probe that prints nothing may have been SKIPPED, not passed; assert the analyzed-file count.
- **In-repo examples are SELF-LINT-SKIPPED by cqrs-lint (V007/F030 never fire on them)** — `IsCQRSModulePath` matches by PATH PREFIX, so `github.com/larsartmann/go-cqrs-lite/example/...` counts as "the library itself" and consumer-coaching rules silently skip. Scanning `example/*` in place ALWAYS reports clean, violation or not (probe-proven 2026-09-11: an injected `event.TombstoneMark{}` violation passed the strict scan). To scan an example as a consumer, scan a throwaway COPY with the module line rewritten to a consumer path (see `TestExamples_AreV5Clean` in `cmd/cqrs-upgrade/examples_test.go`). Consequence: any manual "strict scan of the examples was green" run done in-place was a false green.
- **`go build -o` into a throwaway dir when a script builds main packages** — a bare `go build ./...` writes main-package binaries INTO the module directory, silently dirtying the tree after a successful release cut (found in BOTH release scripts 2026-09-11). `-o` refuses "no main packages to build" on library-only modules, so a fallback to the plain build is mandatory, not cosmetic — order: try `-o "$tmp"`, fall back to plain build, and the fallback still compiles (broken library code still aborts).
- **Re-View before editing files other processes write (daemon, annotate scripts)** — the auto-commit daemon and the docs-health annotation assets rewrite files between your reads; a stale-read edit is rejected by an mtime guard ("file modified since last read"). Treat the rejection as a refresh signal, not an error: re-View the target region, then retry with freshly copied text (hit twice on 2026-09-11 applying post-script banners). Corollary: never reconstruct long `old_string`s from memory — always copy from a fresh View.
- **Insert-before-symbol edits must re-include the anchored header (2026-10-08, ×2)** — anchoring an insert on a function's header line and supplying a `new_string` that does NOT end with the original header verbatim REPLACES the header: the body below is orphaned and the file stops parsing. Hit twice in one session (mysql `scanMySQLJSONValues`, claimkit `claimsDDL`); caught instantly by vet/build both times. Rule: for an insert-before, `new_string` = new code + the original header text exactly; the edit tool consumes `old_string` entirely, so anything of it you still need must survive in `new_string`. For whole-symbol insertion prefer `lsp_replace_symbol` `add_before`/`add_after`, which resolves symbol boundaries and cannot clobber headers.
- **`go/printer`'s `ExprString` elides variadic call args** — generating source text from AST expressions via `ExprString` produced non-compiling `evt.Type(...)` (2026-09-06, C003 fix generation). Derive call-argument text explicitly instead of trusting `ExprString`.
- **Verification gate: `nix run .#verify`** — build + vet + test + race + lint + doc-check + doc-assertions. Run before tagging releases.
- **"Stale GREEN" anti-pattern** — every session that changes code, go.mod, or docs must run `nix run .#verify` (or at minimum `nix run .#verify-fast`) before claiming GREEN. A stale GREEN claim is worse than no claim.
- **Exit codes after pipes lie** — `cmd | tail -N; echo "EXIT=$?"` prints tail's exit code, not cmd's (and `PIPESTATUS[0]` can come back empty in this shell). A golangci run with 11 issues printed `EXIT=0` this way. Always capture gates as `cmd > /tmp/x.log 2>&1; echo $?` and grep the full log — never trust a `| tail` view or a post-pipe `$?`.
- **Never run integration suites concurrently with `#verify`** — benchkit's timing tests (Duration=10ms abort bound) and the per-package `-timeout=5m` are load-sensitive; a concurrent Dgraph soak produced 3 benchkit + 1 duckdb false failures (~25 min wasted). Run the full gate exclusively, nothing else heavy running.
- **Kill the exclusive gate BEFORE editing tracked files** (M22/F054, 2026-11-09) — a running `#verify`/integration suite reads the tree it started on but ratchets and coverage baselines snapshot mid-run state; editing under it invalidates the run's stable-tree premise AND the partial output must never be read as a verdict (the 2026-11-08 audit's killed background verify). Sequence: gate finishes or is killed → edit → rerun. CI runs are NOT in this class — they check out their own SHA; local edits under a running CI run are safe.
- **Subagent provider preflight before fan-out** (M22/F055, 2026-11-09) — the 2026-11-08 brutal audit lost its four parallel audit subagents entirely to provider rate limits/billing before any produced a report. Before dispatching N subagents in one batch, run ONE cheap probe subagent first (or check provider status/credits); stagger large fan-outs instead of firing all N at once.
- **Per-task gate discipline (from session-4's three wasted verify cycles)** — a task commit ends with the gates its diff can affect: api golden (`cmd/api-stability … --update`) + per-module lint + `check-duplication` for code; `doc-check` for skill docs; `check-changelog-symbols.sh` for CHANGELOG edits. Never batch them into one mega-verify at session end and never bill a task green on gates you have not run for THAT task's diff.
- **Background jobs: write to a file, poll, auto-kill** — `cmd > /path/on-disk.log 2>&1` then poll the file on a timer; NEVER launch with `| tail` (fully buffered → invisible → an 8-hour wedge), and wrap live-server suites in `timeout -k 15 <bound>` because dgraph alpha ignores SIGTERM during drain. Log files go on disk (`~/.cache/go-tmp/`), not /tmp tmpfs.
- **LSP phantom `/mnt/buildcache` diagnostics are ambient-env bleed** — the tool shell exports `GOLANGCI_LINT_CACHE=/mnt/buildcache/golangci-lint` (broken mount), which golangci-lint-langserver inherits despite `~/.config/crush/crush.json` setting a valid `GOLANGCI_LINT_CACHE` in its `env` block. The diagnostics are noise; `go build` + CLI golangci (with the disk-cache env chain) are authoritative.
- **Orphaned QEMU poisons every later `#integration-mysql-vm` run** — a crashed nixos-test-driver leaves `qemu-system-x86_64` alive holding `/run/user/1000/vm-state-machine` (qmp socket); the next run's `machine.start()` dies with a QMP `ConnectionResetError` and tests talk to a semi-dead orphaned VM where MySQL connections reset after ~16s (even untouched stack/mysql tests fail this way). Fix: `pkill -f qemu-system-x86_64` + `rm -rf /run/user/1000/vm-state-machine /run/user/1000/shared-xchg`, then re-run. For MySQL-flavored SQL verification without the VM, use the userspace MariaDB on :33061 (see Testing section) — `idempotency/sqlstore` integration tests are proven green there.
- **Storage-engine data-visibility quirks**: pebble `Close()` does NOT flush memtables — a write-count assertion after close/reopen under-reports unless `Flush()` is called first; bbolt mmap-remaps the file in 32KB-ish pages so `FileSize()` is quantized (never assert exact on-disk size), AND bbolt suites/benches need `TMPDIR=/tmp` (tmpfs) on btrfs/ZFS machines — the mmap+fsync workload times out at 10min on CoW filesystems (2026-09-04); MySQL-VM integration: probe liveness with the server's own client (`mysqladmin ping` via the forwarded port 33070), NOT /dev/tcp; the VM needs `GOWORK=off` from the module dir (workspace mode picks up the VM-unfriendly default path); all VM tests share ONE database — never assume per-test isolation.
- **turso-go GROUPED materialized views return SILENTLY WRONG SUMs once a group is updated by a second transaction (upstream, 2026-09-07, repro verified)** — a grouped `SUM(json_extract(...))` view matches its base table exactly within ONE transaction; from the SECOND transaction on, groups spanning multiple transactions lose part of their delta (at 2k rows: 3 of 316 groups each miss ~half their sum; constant 430.50 delta at ≥1.3k rows), collapsing at ~27k rows (view reports 496,034 vs true 1,308,429 while reads succeed — verified on v0.7.2 through v0.8.3, re-verified on v0.8.1 2026-10-01, on v0.8.2 2026-10-08, and on v0.8.3 2026-11-05 with the identical 430.50 delta at 2k rows). SCALAR SUM views stayed exact in every test. Consequence for OUR feature: `MaterializedViewSpec` with `GroupBy` is UNSAFE beyond a single transaction's rows on tursogo ≤ v0.8.3 — operators must not trust grouped views at scale until upstream fixes; scalar views are the safe shape. Single-sourced citation: the verified range lives ONLY in `metaengine.TursoGoIVMVerifiedThrough` (`metaengine/materialized_view_versions.go`) — the Doctor WARN renders it and `nix run .#check-turso-version` fails on any live doc/test citation naming a different version (run it after every live re-verification). One-command release check: `metaengine/tursoengine/ivm_repro_test.go` behind `-tags ivmrepro` (asserts defects A/B/C PRESENT — a failure there is the flip signal). Full flip procedure: `docs/turso-go-ivm-fix-flip-runbook.md`. Full characterization + repro: `docs/research/2026-09-07_turso-go-ivm-commit-failure-issue-draft.md`.
- **turso-go v0.7.2 COMMIT failure on IVM writes (upstream, 2026-09-07, repro verified)** — `turso: error: Transaction error: cannot commit - no transaction is active` fires **deterministically at ~27,000 cumulative view-maintained rows per process**: every write transaction through a materialized view after that total aborts at COMMIT, from fresh database files too (verified 24/24 rounds at exactly chunk 27000: 50k rows × 1 grouped view × 316 groups). Below the wall behavior is probabilistic — large single transactions (≥~5k statements) through many views (≥~6) fail earlier, prior scan activity in the process shrinks the budget, grouped views fail before scalar ones. Data committed before an abort is intact (clean rollback); plain (view-less) engines never fail at any size. Chunking to ≤1k statements/tx is necessary but NOT sufficient past the wall — bulk loads must keep TOTAL view-maintained writes per process under ~27k (rotate process/file). Ready-to-file upstream draft with self-contained repro: `docs/research/2026-09-07_turso-go-ivm-commit-failure-issue-draft.md`; bench guards in `seedInTxE` (`metaengine/tursoengine/matview_bench_test.go`). Through tursoengine the wall onset sits at ~24k-25k (not 27k — scan activity and the engine's per-row SQL shift it; treat the position as workload-sensitive). POST-ABORT READS THROUGH THE SAME ENGINE LIE: after a failed COMMIT the zombie transaction stays open on the single pooled connection (the PR #8257 mechanism), so a MapGet there can see the aborted chunk's rows AND further same-engine writes are rejected — a connection-state artifact, NOT persistence and NOT durable file poisoning; judge rollback only after closing and reopening the file fresh, which accepts writes again (`TestIVMReproDefectC_CommitAbortsAtRowWall` pins all three behaviors).
- **Turso terminology + the embedded-only driver (2026-09-07)** — "Turso Database" is the Rust SQLite rewrite (MIT, beta dropped at 0.7); libSQL is the legacy C fork. The `turso.tech/database/tursogo` `database/sql` driver (name `turso`) opens EMBEDDED Turso Database engines only — it has NO remote Hrana/`libsql://` client, so tursoengine's remote-DSN handling is a planner-level prior, not a wire client. Turso Cloud BYOK keys cannot be presented by a pure-remote Go connection at all; the sync engine's struct config (`TursoSyncDatabaseConfig.RemoteEncryptionKey`, base64) is the only encrypted-cloud path and is operator-managed today. Embedded encryption (experimental upstream, `tursoengine.WithEncryption`): HEX keys locally vs BASE64 keys on Cloud — mixing formats fails cryptically; DSN params `encryption_cipher`/`encryption_hexkey` require `experimental=encryption`; wrong keys fail explicitly (`Decryption failed for page=N`, the AEAD tag). `redactDSN` contract: any query param whose name contains `key` plus `authToken`/`token` is redacted on BOTH local and remote DSNs (local DSNs used to bypass redaction entirely — that is where encryption keys ride).
- **Host toolchain may be older than go.work requires** — `go: go.work requires go >= 1.26.6 (running go 1.26.5)` means prefix the command with `GOTOOLCHAIN=auto` (the newer toolchain is already cached). The same error in gopls/golangci LSP diagnostics is noise; `go build` is authoritative.
- **gopls `stdversion` warnings on `encoding/json/v2` symbols are LSP noise** (2026-09-10, triaged via real builds) — `json.Marshal requires go1.27 or later (file is go1.26)` fires on every `encoding/json/v2` import (e.g. `system/adapter_*.go`) because stdversion checks the module's `go` directive. RESOLVED 2026-09-19: all modules are on go 1.27.1, so these warnings are gone; keep the lesson (verify with real builds before "fixing" imports). `GOWORK=off go build` + `go vet` were green; do not "fix" these by downgrading imports. Same class for the two `go mod tidy` diagnostics: `go mod tidy` itself is authoritative — if it keeps a flagged indirect require (e.g. `integration`'s genproto), the module graph needs it.
- **gopls `go-humanize is not in your go.mod file` is LSP noise** (2026-10-08, triaged via real builds; STILL firing in every session's diagnostics) — gopls reports `github.com/dustin/go-humanize is not in your go.mod file` against `benchkit/report_format.go` and `metaengine/{engine_stats,explain}.go` while `go.mod` line 6 requires it in BOTH modules and `GOTOOLCHAIN=auto GOWORK=off go build ./...` is green. This false alarm produced a wrong "standalone build broken" claim in the 2026-10-08 module audit (caught by the build itself — the lesson: never state an LSP diagnostic as fact when a one-command build check exists). Same family as the stdversion/tidy noise above: gopls workspace state is advisory; `go build`/`go mod tidy` are authoritative.
- **gopls/golangci `unused` + `gci` warnings in `example/graph-native` are LSP noise** (2026-10-10, triaged via module tests) — stale per-file analysis flags `follow`/`unfollow`/`FollowCmd`/event-type consts as unused when they ARE used cross-file (`domain.go` → `composition.go`/`main.go`/`scenario_test.go`), plus a `gci` import-ordering complaint the treefmt layout satisfies. `cd example/graph-native && go test ./... -count=1` is green. Do NOT "fix" by deleting the symbols; an LSP restart clears the stale view. Same family as the go-humanize/stdversion entries: `go build`/`go test` are authoritative.
- **Committed go.work must stay CI-loadable — NO `../` sibling use-entries** (2026-09-03/04) — CI has no sibling checkouts, so every plain `go` command in every job fails at workspace load. The no-externals invariant is GATED by the go-work-sync CI job + `scripts/check-workspace-sync.sh`; co-dev siblings belong in a LOCAL UNTRACKED go.work. After any dependency-graph change: `go work sync` + full-repo `go mod tidy` sweep as ONE scripted wave, then re-run the sync check.
- **Workspace-mode alloc assertions see sibling working trees** — alloc-count tests (`TestAllocs_NewEvent_*`) resolve `../go-codec` through `go.work`, so untagged sibling perf work shifts counts and workspace gates go RED while `GOWORK=off` is GREEN. The F46 resolution (2026-09-06): go-codec's envelope fast path is TAGGED (v0.2.0), its tree is clean, and the alloc pins are upper-bound budgets (`allocs > 3`), not exact equality — keep that style for any pin touching dependency code; diagnose by running the failing test both ways before suspecting your diff.
- **/tmp tmpfs fills up (48G, shared) — link jobs die with "no space left on device"** — set `GOTMPDIR=$HOME/.cache/go-tmp` (plus `TMPDIR` for the linker; the go-env.sh default since 2026-10-28) on workspace-wide `go test ./...` runs. Never delete /tmp/bigtest (unknown ownership); `trash-empty` reclaims ~6.6G when needed.
- **Cache env chain is DISK-BACKED since 2026-08-30; retargeted to go's real defaults 2026-10-28 (the /tmp chain is DEAD — do not restore it)** — /mnt/buildcache is re-broken (mkdir: no such device) AND /tmp proved fatal: a 48G shared tmpfs where 22 users' trash (`.Trash-1000` held 37G) causes ENOSPC that kills links/cgo AND corrupts golangci/go caches, producing PHANTOM lint errors ("undefined: json" in files that compile fine — after ANY ENOSPC, wipe caches before diagnosing). The mandatory chain for every go/nix command (source `scripts/go-env.sh`; the old /home/lars/projects/.gocache-disk chain churned the snapshotted QLC root — SystemNix storage row 184):
  ```
  export GOCACHE=$HOME/.cache/go-build GOMODCACHE=$HOME/go/pkg/mod GOPATH=$HOME/go GOTOOLCHAIN=auto GOLANGCI_LINT_CACHE=$HOME/.cache/golangci-lint GOTMPDIR=$HOME/.cache/go-tmp TMPDIR=$HOME/.cache/go-tmp
  ```
  Build scratch (go-link-*, benchkit/pebble test dirs) MUST go to disk via TMPDIR/GOTMPDIR. nix run apps inherit these. golangci still needs GOLANGCI_LINT_CACHE set explicitly (it derives from GOCACHE's PARENT otherwise and lands on /mnt/buildcache).
- **`ephemeral-*.sh` script env passthrough strips inner quotes** — `TEST_ARGS="-run 'X|Y' -v"` reaches `${TEST_ARGS}` UNQUOTED, so the single quotes become part of the pattern and match nothing ("no tests to run"). Pass regex alternation WITHOUT inner quotes. TEST_TIMEOUT bounds go test AND the script's `timeout` wrapper.
- **NEVER use `git checkout <commit> -- .`** — destructively overwrites the working tree. Use `git worktree add /tmp/work <commit>` instead.
- **Tool-shell false negatives on live servers** — `/dev/tcp/127.0.0.1/<port>` redirections silently fail in the tool shell (mvdan/sh has no /dev/tcp), reporting a healthy server as DOWN; probe with the server's own client instead (`mysqladmin ping` for MariaDB/MySQL). `kill` is not a builtin there — use `/run/current-system/sw/bin/kill <pid>`. A mysqld whose datadir was trashed keeps serving from unlinked inodes with all its old state; before diagnosing "corruption" or "mystery stale data", check `pgrep -a mysqld` + process start time vs datadir mtime, kill, and restart on a fresh datadir.
- **Generated markdown must be formatter-excluded at BOTH layers — RULES.md's re-padder was dprint, not treefmt** (2026-09-08, root cause corrected): the earlier note blamed treefmt, but treefmt has NO markdown formatter — the table re-padding came from `dprint.json`'s markdown plugin (the daemon/BuildFlow reformat layer). `**/RULES.md` is now excluded there next to `**/CHANGELOG.md`, and `TestRULESMD_Fresh` is stable with the generator's minimal-table output. Lesson generalized: when a freshness test fights a formatter, identify the ACTUAL mutating layer (treefmt programs ≠ dprint ≠ BuildFlow) before choosing the fix; and where a comment or doc must co-name rule IDs or enum members with code, add a completeness meta-test so the drift fails CI instead of rotting silently (S-family split-brain pattern).

### system/v4 (composition root)

- Full review done 2026-08-17 (5×P1 + actionable P2/P3, each with regression tests); design-level follow-ups live in TODO_LIST "system/v4 Full-Code-Review Follow-Ups" + `docs/adr/archived/2026-08-17_system-v4-review-proposals.md` (all 8 proposals resolved; archived by docs-health 6th pass).
- `Get`s dispatch by name, `Count`s by input type — same input type across two `Get`s is fine; two `Count()` projections on one input type still collide.
- Fan-out buses are positional — `MultiBus.Publishers()[0]` is always the local bus.
- ACK keys are `rule:target` (e.g. `durability-downgrade:<role>`); guard emission with `isAcknowledged`.
- `CachedEventStore` invalidates on write (`Save`/`AppendBatch` evict the stream key); wrap any new write path the same way.
- cqrs-lint C025 in system/ is a false-positive batch (`WorkerState.LastError` is a string — no error operand to wrap). Don't "fix" into noise.

- **doc-check must resolve the repo root from RELATIVE starts too** — CI
  invokes it from `cmd/doc-check` with `../../`-style args; a resolver that
  only handles absolute paths silently mis-resolves every alias dir (no
  error, wrong targets). Pinned by `TestFindRepoRootFromPath_RelativePaths`
  (2026-09-20); the fix climbs from `filepath.Abs(start)` but accepts
  relative starts that climb to any dir containing `.git` (dir OR worktree
  file).

- **`kill` is an unsupported builtin in the Crush tool shell (mvdan/sh)** —
  `command -v kill` resolves it, but any invocation returns rc=2
  "kill: unsupported builtin" (hidden by `2>/dev/null`, looking like
  success). Use `/run/current-system/sw/bin/pkill -9 -f <pattern>` — it
  worked first try after two no-op "kill" rounds let three duplicate
  release-smoke trees hammer the host (2026-09-20).
- **`tag-release.sh --smoke` inherits the caller's Go env** — a shell with
  `GOTOOLCHAIN=local` makes every proxy poll fail invisibly (the probe's
  `go list` dies on go.work's 1.27.1 requirement, reads as "proxy does not
  serve" for ~2 minutes). Run smokes with `GOTOOLCHAIN=auto` (2026-09-20);
  the probe already clears GOFLAGS/GOPRIVATE but not GOTOOLCHAIN.
- **`grep -q` + `set -o pipefail` turns success into SIGPIPE failure**
  (2026-09-20): `producer | grep -q needle` lets grep exit on first match;
  a producer with more output to write dies with rc=141, and pipefail makes
  that the pipeline's status — `if ! producer | grep -q …` then enters the
  FAILURE branch on a successful match. Gate self-tests must capture output
  first (`out="$(producer)" || true; grep -q … <<<"$out"`), never race a
  pipe against `grep -q`. Bit the check-readme-deprecated self-test leg 1.
- **`| head` under pipefail is the same landmine, audited 2026-10-01**:
  the scripts-wide sweep found 9 sites; the one REAL correctness bug was
  `probe-proxy-tags.sh`'s ELF sniff — `unzip -p | head -c 4 | grep` closes
  the pipe after 4 BYTES, so any zip entry larger than the pipe buffer
  SIGPIPEs unzip (141) and a DETECTED poisoned ELF read as "clean"
  (mutation-verified 300KB entry). Fix pattern: `(set +o pipefail; …)`
  around pipelines whose producer's early death is expected and irrelevant,
  `|| true` on failure-reporting lines. Also fixed same day:
  `fp-sweep.sh`'s `| tee /dev/stdout >/dev/null` (fd1 redirected first, so
  /dev/stdout resolves to /dev/null — stdout mode NEVER printed) and
  `calibration-drift.sh` validating its baseline artifact below the
  load/CoW gates and four go-test dumps (fail fast; self-test was
  env-dependent on TMPDIR-btrfs).
- **GNU sed 4.10: `"${n}i\\"` is a silent no-op** (2026-09-20): in double
  quotes the script text arrives as `16i\` which inserts NOTHING (and still
  rewrites the file — mtime moves, so the edit "looks done"); the working
  one-line forms are single-quoted `'16i\\'` or double-quoted `"${n}i\\\\"`.
  A 12-file sweep silently no-op'd this way and was caught only by
  re-verifying line content (never trust rc alone for sed -i).
- **Docs-authoring claims checklist** (2026-09-21, from the watermill-skill
  trigger evals): `cmd/doc-check` verifies `pkg.Symbol` references and file:line
  cites — it does NOT verify inline factual assertions. Before landing a doc
  that states an env var name, a default value, a numeric threshold, or "X
  registers Y", grep the source for that exact claim (two invented details — a
  wrong env name and a driver-registration that lives elsewhere — were caught
  in one FEATURES row draft only because the author re-checked their own
  citations). The check is one grep per claim; skip it and the doc lies with a
  valid-looking citation next to it.
- **md-go-validator gate (`check-md-go`): baseline is BINARY-VERSION-COUPLED**
  (2026-09-21). The canonical invocation is `nix run .#check-md-go`, which runs
  the flake-packaged binary pinned by `flake.lock` (`inputs.md-go-validator`,
  GitHub master). The host-level `/run/current-system/sw/bin/md-go-validator`
  can be OLDER and disagree on individual blocks (observed: host 64724e8 flags
  104 archived errors, master flags 103 — one fence parses clean on master).
  Consequences: (a) regenerate the baseline ONLY through the app
  (`nix run .#check-md-go -- --update-baseline`), never with a bare host
  binary — a host-generated baseline mixes versions and can shadow a real new
  error; (b) after bumping the flake input, expect possible drift and re-pin
  via the same app command; (c) a bare `bash scripts/check-md-go.sh` may
  false-fail on a stale host binary — that is the signal to use the app.
  Mechanics worth knowing: the tool keys baseline signatures on ABSOLUTE
  paths (`validatePath` → `filepath.Abs`), so the committed
  `scripts/md-go-baseline.txt` is repo-RELATIVE and the script re-absolutizes
  it with `sed "s|^|$PWD/|"` at run time (portable across machines/CI).
  Exit codes: 0 = green; 1 = errors exist (INCLUDING during `--save-baseline`
  — under `set -e`, `|| true` the save call or the script dies mid-update);
  the tool also auto-loads `.md-go-validator.yaml` from the CWD. Policy:
  live docs use an in-fence `// skip-validate` line (first line of the fence;
  keeps Go highlighting — prefer it over demoting fences to ``text);
  `scripts/md-go-baseline.txt` may only reference `*/archive*/` paths
  (enforced); wrong-language fences are fenced as text, not go (``
  fences for non-Go content use the right tag: `go.mod`/`go.work` files are fenced as `text`, JSON as `json`).
- **BuildFlow#30: full-run golangci step can self-deadlock on multi-module repos (upstream, 2026-10-03)** — with 24+ modules, `buildflow`'s full-run golangci step fans out per-module child invocations CONCURRENTLY, and the loser aborts on golangci-lint's own file lock ("parallel golangci-lint is running"; `--max-concurrency 1` does NOT help — the fan-out is intra-step). Verified diagnosis on go-aichat (LarsArtmann/BuildFlow#30); this repo is the largest exposure in the fleet. This repo's CANONICAL gate is unaffected (`nix run .#verify` / `#lint-module` apps do their own per-module serialization). If you run `buildflow --build-mode full` here anyway, use the serial-primed resume recipe (from go-aichat AGENTS.md): prime each module's result cache with serial scoped runs (`buildflow -s "golangci-lint [root]"`, then per-module qualifiers), then `buildflow --build-mode full --resume` — the cached children satisfy the aggregate step. When upstream fixes #30, delete this bullet.

## go.work directive must lead (or match) the member sweep — ambient-go gates fail quietly otherwise (2026-09-21)

The 2026-09-19 sweep moved all 96 member `go.mod`s to `go 1.27.1` but left
`go.work` at `go 1.27`. Workspace-mode `go`/gopls tolerate the gap while the
selected toolchain is >= 1.27.1 (nix `go_1_27`), but `GOTOOLCHAIN=auto`
against host go (1.26.7) selects exactly the DIRECTIVE version (1.27.0),
which then fails workspace consistency against the 1.27.1 members:
`module X requires go >= 1.27.1, but go.work lists go 1.27`. Gates that run
`nix run` with the ambient PATH go (e.g. `#check-coverage`) died on this.
Fixed by bumping the go.work directive to `1.27.1` (2026-09-21): the
directive is the CONTRACT — keep it at the max of the member sweep, never
behind it. Golangci-lint LSP/CLI noise ("running go 1.26.7") is the same
class: the binary's build-go, not the workspace, is the limiting side.

## Test-dropping junk files with control-char names — the daemon commits them, tags freeze them (2026-09-28)

A test run that opens a SQLite (or any) database with a garbage DSN creates
`<name>` + `<name>-wal` files in the package CWD. When the names are raw
control bytes (`\006`, `P\021B`) they are INVISIBLE in normal `ls` and
`git status` output — but the auto-commit daemon sees them and commits them
(added 2026-09-19/09-21 in `metaengine/tursoengine/`), and any tag cut while
they exist freezes them into the module zip (they sat inside the
`tursoengine/v4.2.0` tag tree; the tag was deleted and the proxy never
ingested it — `@v/v4.2.0.mod` 404s). Forensics 2026-09-28: the current
suite cannot reproduce the leak (a full run leaves the tree clean), so the
producer was some 09-19/09-20-era garbage DSN; the drop set was `\006`,
`\006-wal`, `P\021B`, `P\021B-wal` (removed in `2d1669f78`).

Discipline:

- Before ANY tag wave: `git status --short` AND `ls | cat -v` (or `ls -b`)
  in module dirs — control-char names only show up that way.
- `scripts/tag-release.sh`'s `tag_zip_content_check` already REJECTS zips
  with ELF/binary entries — that guard is what catches this class; never
  bypass it.
- `scripts/probe-proxy-tags.sh` (weekly) re-verifies every module's
  `@latest` zip for binary entries — the long-horizon backstop.
- If a poisoned tag was already pushed: delete the tag FAST (the proxy
  caches zips forever, but it also caches 404-absence); never re-push the
  same version name; cut the next patch version instead.

## Go 1.27 generic methods break treefmt formatters (2026-10-10)

`system/schema_declarations.go` uses a Go 1.27 generic method
(`func (s *SchemaSet) Event[T any](...)`). The go1.27 compiler accepts it
(the module builds and tests green), but gofumpt/goimports/golines all
parse with an older go/parser generation and fail with
`method must have no type parameters` (line 61:26) — which fails the WHOLE
`nix fmt` / BuildFlow `nix-fmt` step (treefmt aborts the batch).

- Verified 2026-10-10: gofumpt v0.12.0 is upstream LATEST (nixpkgs matches);
  no formatter release parses generic methods yet.
- Fix in place: `flake.nix` treefmt `settings.excludes` carries
  `system/schema_declarations.go` (same pattern as the `*_templ.go`
  exclusion). The file gets NO formatter coverage meanwhile — keep it
  hand-formatted.
- Drop the exclude when gofumpt/golines ship generic-methods support
  (reproduce check: `gofumpt -l system/schema_declarations.go`).

## BuildFlow environment notes (2026-10-11 branch-consolidation session)

- **Sandboxed treefmt check needs the go toolchain on PATH** —
  `checks.format` is `(config.treefmt.build.check self).overrideAttrs`
  with `nativeBuildInputs ++ [goPkg]` (DiscordSync flake pattern;
  `treefmt.flakeCheck = false`). Without it, goimports tries to DOWNLOAD
  go1.27 in the network-less sandbox. Do NOT add `GOTOOLCHAIN=local` /
  `GOFLAGS=-mod=mod` here: they change goimports' module resolution and
  regroup ~200 correctly-formatted files (verified).
- **treefmt v2 mtime cache lies after daemon commits** — local `nix fmt`
  can report 0 changed while a full sandbox pass finds hundreds. When the
  format check disagrees with local runs, converge with
  `nix fmt -- --no-cache` (53s full pass) and let the daemon commit.
- **System govulncheck is built with go1.26 and cannot analyze go1.27
  code** — `nix shell nixpkgs#govulncheck` works. Run BuildFlow without
  stale system tools shadowing PATH, or the govulncheck step fails with
  "package requires newer Go version".
- **lychee needs GITHUB_TOKEN** for private-repo links (fleet
  authenticate-vs-exclude policy undecided per BuildFlow doctor); without
  it the step exits 2 on 404s.
- **license-check is skip_steps'd** — the repo is PROPRIETARY by design;
  go-licenses fails deterministically on the LarsArtmann module zips.
- **mysql-nspawn is NOT a flake check anymore** — it requires the
  `uid-range` system feature (opt-in via scripts/enable-nspawn-support.sh)
  and made every `nix flake check`/BuildFlow run red on hosts without it.
  `nix run .#integration-mysql-nspawn` (QEMU fallback) remains;
  `checks.mysql-vm` covers the same health test portably.
- **Dgraph 25.x dropped `zero --idx` and has no `zero --postings`** —
  nixpkgs dgraph bumps break the dgraph-vm unit flags ("unknown flag");
  zero now takes `--raft "idx=1"` (default) and postings is alpha-only.
- **BuildFlow doctor's pseudo-version-hygiene check is a false positive
  for /v4 module paths** — it wants zero-pseudo requires on intra-repo
  replaces, but `go mod edit` rejects v0 on /v4 paths ("should be v4"),
  and BuildFlow's own go-mod-normalize cannot apply it either. The repo
  convention is tag-pinned replaced requires; ignore that doctor entry
  until BuildFlow special-cases major-version paths. UPDATE 2026-10-12:
  ACTING on the hint (sed to a zero pseudo-version) broke FIVE downstream
  sibling-replace consumers with `unknown revision 000000000000` — an
  intra-repo-replaced require MUST pin at the newest REAL tag (e.g.
  `metaengine/sqliteengine/v4 v4.5.3`); never normalize it.
  UPDATE 2026-11-10: the special-casing landed — BuildFlow's
  `isWithinRepoReplace` (pseudo_version_hygiene.go) constrains ONLY `.`
  /`./dir` replace targets; `../sibling` dev-overrides like this repo's
  engine replaces are deliberately exempt, so the entry cannot fire on
  them (verified live: `buildflow doctor` rc=0, check ✓ over 101
  go.mods, tag-pinned `sqliteengine v4.8.0`). The never-normalize
  doctrine above STANDS; the "ignore that doctor entry" instruction is
  retired — a future FAIL of this check names a REAL `./`-replace drift
  and must be fixed, not ignored.
- **Scope BuildFlow runs when only one step is needed — the full dev
  pipeline rewrites go.sums repo-wide** — its `go-work-*` steps rewrote
  21 modules' go.sums in one run (2026-10-12, re-tidied by hand), and
  `nix-hash-fix` + `go-mod-update` fail chronically. `buildflow -s
  golangci-lint` runs lint alone (lint stayed green through the whole
  incident). Doctor fix-hints can name apps this flake lacks (`nix run
  .#deps` does not exist) — verify a hint command against the flake
  before running it.

## Concurrent-session edits + planning-doc fences (2026-10-10, schema-evolution stream)

Two micro-disciplines that each cost a failed edit this stream:

- **RE-VIEW shared files before EVERY edit while concurrent sessions run.**
  The edit tool's staleness guard rejected CHANGELOG.md, registry.go, and
  scanner_calls.go edits three times — each time the concurrent session (or
  the auto-commit daemon) had touched the file after my last read. A blind
  retry with the same old_string wastes a round trip; re-`view` the exact
  region first. Also true cross-repo: cqrs-htmx harness files drifted while
  being read.
- **Planning-doc pseudo-code fences carry `// skip-validate` IN the fence**
  (policy since 2026-09-21, `scripts/check-md-go.sh`): the md-go gate parses
  every live `go` fence under docs/. Intentional pseudo-code without the
  marker fails the gate; frozen history lives in
  `scripts/md-go-baseline.txt`. The same gate covers `.agents/skills/**`
  markdown now — recipe fences added there must parse (or be classified as
  skips in the recipes catalog).

## Fleet-roll traps: stale FODs and same-binary path divergence (2026-10-12, N05 session)

- **A nix FOD's store path is derived from its EXPECTED hash — keeping the
  old hash after a rev bump silently builds the OLD source.** Rolling a
  `fetchFromGitHub`/`buildGoModule` pin (pbx-lens cqrs-lint block) and
  leaving the previous hash as a "placeholder" makes nix reuse the old
  store output: the build "succeeds", tests pass, and the pinned RULE never
  registers. The hash dance REQUIRES a distinct wrong placeholder (e.g.
  all-A base64 `sha256-AAAAAAAA...`), then paste the `got:` hash; the
  `vendorHash` leg repeats the same dance independently. ALWAYS verify the
  built binary actually registers the new rule (`cqrs-lint rules | grep
  P015`) before trusting a pin roll.
- **Two subcommands of the same binary can disagree because ONE normalizes
  its inputs — diff the input preparation, not the core logic.** The
  browser-history gate failed as `cqrs-lint .` green + `cqrs-lint doctor`
  red on the same tree/env/binary: lint absolutized `cfg.Path` in its
  command entry; doctor passed `.` verbatim into `BuildContext`, whose
  per-module feature-profile keys inherited the relative form and never
  matched `ProfileForFile`'s absolute finding positions (silent fallback to
  the root module's profile). Fixed at the source (BuildContext
  canonicalizes, 2026-10-12); the debugging lesson stands: when two paths
  through shared logic produce different results, instrument the SHARED
  function's ENTRY (both callers) before theorizing about the shared logic
  itself — the divergence was invisible inside the function.
- **Reproducing another repo's nix gate locally: run BOTH stages in ONE
  shell before trusting any env replica.** Half-replicated envs (ambient
  `GOWORK` leakage, wrong `go` on PATH, missing `GOEXPERIMENT=jsonv2`)
  produce plausible-but-wrong findings universes; a debug dump collected
  under a replica can send the investigation toward phantom causes. The
  reliable recipe: `nix develop -c bash -c 'unset GOWORK; export
  GOEXPERIMENT=jsonv2; <binary> ...'` in the target repo, validated by
  matching the gate's own lint-stage output (file/suppression counts) FIRST.
- **shfmt has SEVERAL potential authorities on this box; only ONE is CI's
  (2026-10-14, authority re-pinned 2026-12-11)** — the authority is the
  flake.lock-pinned shfmt of the dev shell (3.15.0 since the 2026-12-10 lock
  move), which the CI drift job runs as `nix develop -c shfmt -d scripts/`.
  It was the ROLLING `nix shell nixpkgs#shfmt` until 2026-12-11: the registry
  resolved that to 3.14.1 on CI runners and to 3.15.0 locally, and the two
  versions indent pipeline continuations differently, so four scripts were red
  on one side and one on the other. `~/.local/bin/shfmt` is 3.13.1, and
  treefmt carries NO shfmt program at all. Formatting scripts with any other
  binary reds CI on heredoc-then placement (probe-proxy-tags.sh, twice).
  RULE: format and check scripts/ ONLY via `nix develop -c shfmt -w|-d
  scripts/` (inside an active dev shell a bare `shfmt` is the same binary).
  DO NOT "unify" by adding `shfmt.enable = true` to treefmt
  programs without an options pin: treefmt's shfmt preset includes
  simplifications (quote-removal in `[[ ]]`, double→single echo strings) and
  re-indents — a 2026-10-14 trial churned 99 of 101 scripts (7693 lines) and
  had to be reverted file-by-file; CLI-normalizing with `shfmt -w scripts/`
  does NOT undo simplifications (they are content, not layout). A pinned
  treefmt options match is rowed in TODO_LIST.
- **`check-coverage` is load-sensitive: a mid-run load spike produces PHANTOM
  coverage drift (2026-10-14)** — the composed chain's 19:0x leg failed with
  6 modules "drifted" -2.2..-4.6% (command/dispatcher/id/kv/metaengine/schema)
  while those modules had ONLY go.sum tidies (dispatcher: ZERO commits since
  the 10-13 baseline). Re-run on the quieter box: every module at exactly
  0.0% delta, baseline stands. Mechanism: the composed gate admits at
  load<10, but a storm re-intensifying during the ~30 min coverage run
  starves timing-sensitive tests and measured (not written) coverage drops.
  Before chasing coverage drift: check load history, check the modules'
  recent commits, and RE-RUN the gate quietly — only a stable reproduction
  justifies a re-pin.
- **The CI workflow had NEVER been green (0/1736 runs) and the structural
  wall was job timeouts, not test content (2026-10-14)** — the `check` (Nix
  Flake Check) job's 15-min budget cold-covered only through ~2 min of the
  race leg (fmt 0:25 + build 3:13 + vet 0:59 + test 7:49 observed in run
  38619781576; test and race each carry their own `-timeout=30m`), and the
  informational `benchmark` job (15 min) can never hold `#bench`'s internal
  30-min go timeout plus ~9 min cold setup. Raised check 15→60 and benchmark
  15→45 with evidence comments in ci.yml. COROLLARY: the check-job TAIL
  (lint onward, ~18 gate steps) had NEVER executed in CI — before declaring
  a tree referee-ready, pre-verify those steps locally (they are exactly the
  scripts `nix run .#check-*` wraps); the first such sweep caught the
  engine-caps red below, hidden for 4 days behind the timeout wall.
- **Never formatter-align GENERATED docs — regenerate them (2026-10-14)** —
  docs/engine-capabilities.md is emitted by
  scripts/check-engine-capabilities.sh with UNALIGNED single-space pipe
  tables; the aligned/padded form that landed in 9d31b8e07 (2026-10-10,
  dprint's markdown plugin is configured at repo root — or hand-alignment)
  broke the gate's textual diff for 4 days, invisibly, because the gate runs
  ONLY in the CI check job (behind the timeout wall above) and in NO local
  verify chain (`#verify`/`#verify-fast` do not include
  check-engine-capabilities). Fixed via `--update` regen; the doc is now in
  dprint.json excludes. RULE: single-source generated docs
  (engine-capabilities.md, canonical-facts output, api-stability goldens)
  regenerate — never hand- or formatter-align, and when adding a new
  script-generated doc, exclude it from every formatter on day one.
- **Autoretry does NOT cancel CI runs (suspicion refuted 2026-10-14)** —
  autoretry.yml has no `concurrency:` block (so its own runs share no group)
  and only calls rerun-failed-jobs guarded on conclusion=failure &&
  attempt=1; the rerun of referee #2 (attempt 2, 16:24→16:54Z) completed
  hours before run #3 even started. Run #3's "cancelled" conclusion
  decomposes entirely into two 15-min job timeouts (Perf Benchmarks 15m14s,
  Nix Flake Check 15m13s — staggered starts, both wall-clock ~15m) plus one
  genuine Verify-fast coverage failure. A job-level timeout shows
  conclusion=cancelled with "##[error]The operation was canceled" — do not
  read "cancelled" as an external kill without checking step timelines
  (`gh api .../jobs/$ID --jq '.steps[]'`).
- **`golines` disagrees with itself: treefmt vs golangci (hit 2026-10-18,
  catalog/architecture; CURED 2026-11-05)** — treefmt ran golines with ITS
  defaults (max-len 100) while golangci's `formatters.golines` is pinned
  `max-len: 120`, so the two rendered the same file differently at the
  margin: `nix fmt` reports "0 changed" while `golangci-lint` fails the
  file with "File is not properly formatted (golines)" — and worse, any
  101-120 col line got SPLIT by `nix fmt`, relocating trailing nolint
  comments and silently un-suppressing findings (5 lint/fmt rounds burned
  2026-11-04/05 re-deriving this; TODO_LIST:294 had documented it since
  2026-10-25 — read the lesson rows FIRST). CURE (shipped): treefmt's
  golines now carries `--max-len=120` in `flake.nix` (the
  `settings.formatter.golines.options` block), aligning both formatters.
  If the divergence ever returns, check that option block first; the old
  per-file workaround (`golines -w <file>` directly) is obsolete.
- **Plan-vs-reality count reconciliation (2026-11-04, #114 near-miss)** —
  a handoff or plan claiming "N open issues" is a STALE PROJECTION, not a
  fact: the sweep trusted "25", the live count was 23 issues + 1 (#114,
  caught only on a final re-count). Before any sweep/triage session:
  enumerate with the tool (`gh issue list --limit 300 --json number`),
  reconcile against the claimed count, and treat every discrepancy as a
  hidden item. Same rule applies to module counts, tag counts, and gate
  counts in handoff docs.
- **Arm verify-chains LAST; build binaries to /tmp (2026-10-17,
  architecture-reference session)** — (a) the verify-chain's 60-second
  tree-stability window plus the auto-commit daemon's cadence make "arm
  early, work meanwhile" self-defeating: the chain logged 24 gate refusals
  and died without ever running `#verify`. Order: finish ALL tree-changing
  work → commit → go quiet → arm. (b) `go build ./cmd/x/` leaves the
  binary in the tree and the daemon commits it within ~2 minutes (an
  8.4 MB artifact slipped into history that way; removed in `0aab92f33`).
  Always `go build -o /tmp/<name> ./cmd/x/` in this repo.

## /mnt/buildcache disk-full ops runbook (2026-10-23 incident, 53G reclaimed)

- **When `/mnt/buildcache` hits 100%, the failure modes are indirect** — link jobs die with ENOSPC, caches corrupt, and golangci emits PHANTOM lint errors ("undefined:" in files that compile fine). Before diagnosing ANY weird build/lint failure, `df -h /mnt/buildcache`. Reclaim order that worked (53G, 2026-10-23): `trash /mnt/buildcache/golangci-lint` (28G — it fully regenerates), `trash /mnt/buildcache/tmp` (4G, scratch), then `nix run .#build` to warm what matters. The 48G /tmp tmpfs is a DIFFERENT surface (its own gotcha above) — /tmp got wiped MID-SESSION again on 2026-10-23 (MariaDB datadir + a proof worktree vanished between two commands): treat everything under /tmp as already-deleted, keep re-init recipes one copy-paste away, and put proof worktrees under `~/projects/` (e.g. `.cqrs-wt-*`), not /tmp.

## Queue-module lint findings that vanish on re-run — daemon race DISPROVEN, capture is the cure (2026-10-25)

- **The 10-25 composed-verify lint flake (queue/queue-sqlite/queue-postgres findings gone on immediate re-run ×2) was NOT the auto-commit daemon racing the linter**: git-log correlation shows ZERO daemon commits touching `queue/*` during the 12:50–14:06 flake window (today's queue-touching commits: 03:28, 07:17, then 14:14+ — all outside it). Remaining suspects, unproven: host resource pressure (load1 ≈100 from parallel sessions during the window) stressing golangci typecheck, or a same-shape transient as the badger first-run pin failure. Both incidents now share the standing order: **an uncaptured one-off failure is lost evidence** — on next recurrence, capture the FULL golangci output to a file BEFORE re-running (`nix run .#lint-module ... 2>&1 | tee build/lint-flake-<ts>.log`), then decide. The findings text from 10-25 is unrecoverable (clipped by `tail`), so this row records a disproven hypothesis and a capture protocol, not a root cause.

## A rebuilt binary blocks the push only after the module moves (2026-11-11)

- **Symptom**: `git push` dies with `GH001: Large files detected` /
  `File cmd/cqrs-bench/v4/cqrs-bench is 164.10 MB`, so `git sync` stops with
  "pre-receive hook declined". Root cause is NOT the build: the 2026-11-10
  move of `cmd/*` modules under `cmd/*/v4/` left the fixed `.gitignore`
  entries (`cmd/cqrs-bench/cqrs-bench`, `cmd/cqrs-upgrade/cqrs-upgrade`)
  matching nothing, so the auto-commit daemon's `git add -A` heuristic
  tracked five rebuilt binaries (api-stability 18 MB, cqrs-bench 164 MB,
  cqrs-gen 18 MB, cqrs-upgrade 11 MB, doc-check 18 MB) in ONE
  `chore: auto-commit` commit. The 100 MB pre-receive limit is what finally
  surfaced it; four of the five would have been accepted silently.
- **Fix that landed**: `.gitignore` now globs the module directory
  (`cmd/*/*/cqrs-bench` etc.) instead of a fixed pre-move path, and the
  in-flight commits were rewritten with
  `git filter-branch --index-filter 'git rm -r --cached --ignore-unmatch <paths>' -- origin/master..master`
  (only the 13 unpushed commits; `origin/master` stayed an ancestor, so the
  push stayed a fast-forward — no force push).
- **Before rewriting, prove the scope**: `git ls-tree -r -l <ref>` over
  `origin/master..master` piped through `awk '$4 > 50000000'` shows every
  oversized blob; `git ls-tree -r origin/master --name-only` shows which of
  them the remote already has (those are NOT fixable without rewriting
  published history + every release tag — `example/standard-topology/*` and
  the root `standard-topology` binary are in that permanent class).
- **Standing rule**: after ANY `cmd/*`/`example/*` directory move, re-check
  `git check-ignore --no-index -v <new-binary-path>` for each tool before the
  next push (`--no-index` is required: `git check-ignore` says nothing for a
  path git is already tracking).

## The runner's PATH go can be older than the module floor (2026-11-20)

- **Symptom**: `TestBuildContext_SubtreeRunUsesEnclosingModuleProfile` failed in
  CI on every attempt while passing locally in every env combination (warm/cold
  cache, ±GOEXPERIMENT, ±race). GitHub bumped the ubuntu-26.04 runner image's
  default PATH go to 1.26.11 on 2026-11-18; the module floor is 1.27.2, so CI's
  test binary is built by a downloaded toolchain but its `go list` SUBPROCESSES
  resolve `go` from PATH. A test sandbox whose go.mod directive exceeds PATH go
  must toolchain-switch, and a sandbox that also sets `GOPROXY=off` blocks the
  download — the switch dies and the sandbox degrades. Sibling sandboxes pinned
  `go 1.26.4` never tripped it; only the `go 1.27` one did.
- **Fix that landed**: sandboxes in test files must be hermetic end to end —
  local `replace` stub modules for external deps (no cache, no network), go
  directives below the weakest PATH go that can build the suite. `go 1.21`
  directives + a stub `event` module made the subtree test 100× faster (18s →
  0.08s) and runner-proof.
- **Standing rule**: a test that spawns `go` with a restricted env
  (GOPROXY=off/GOWORK=off) must not depend on module-cache warmth or on the
  runner's PATH go version. Reproduce with `nix run nixpkgs#go_1_26` before
  calling a CI-only failure "flaky".

## A directory move needs a repo-wide sweep of cd-chains AND script module lists (2026-11-20)

- **Symptom**: the 2026-11-15 /v4 reorganization was path-swept for the
  depth-3-cwd jobs (three fixes, commit 159818b9a) but TWO more classes
  survived for five days: (a) chained cds INSIDE one step (`cd storage/v4` then
  `cd ../stack/postgres/v4` — one up instead of two, resolving to
  storage/stack/...); (b) SCRIPT-side module lists (`ephemeral-pg.sh` still
  said bare `storage`, which matched no packages and failed the whole
  ephemeral-PG battery with only a warning line in a 7-module log).
- **Fix that landed**: both repaired and verified (ci.yml postgres job,
  ephemeral-pg.sh PG_MODULES); the whole ephemeral battery is green locally
  end to end.
- **Standing rule**: after ANY module directory move, sweep (1) every
  workflow's cd chains per STEP (relative paths chain across lines within one
  `run:` block — count ups from the FINAL cd, not the checkout root), (2) every
  script that hard-codes module dirs (grep scripts/ for the old path as a
  WORD — bare pre-move names match nothing loudly only in some shells), and
  (3) go.mod requires whose pins resolve by tag shape at the moved path (the
  v4.21.0 compat-only tag is unresolvable from cmd/cqrs-lint/v4 forever).

## The /v4 path class also hides in $ROOT constructions — sweep the whole scripts/ tree, not the failing script (2026-11-22)

- **Symptom**: after the 2026-11-15 move, THREE more `$REPO_ROOT/<module>`
  constructions failed one at a time across three sessions:
  `scripts/calibration-drift.sh`'s dump loop (fixed), its bench loop (the SAME
  bug, found only after the next CI run — fixed in a second commit), and
  `scripts/build-docserver-css.sh`'s `CATALOG_DIR="$REPO_ROOT/catalog"`
  (stale-artifact failure on Verify-fast ~40 min into a run). Each fix was
  made in isolation; each time the identical pattern sat in a sibling line or
  script.
- **Fix that landed**: all three re-pointed to the post-move paths
  (`metaengine/$mod/v4`, `catalog/v4`); the calibration leg then went green
  for the first time since the move.
- **Standing rule**: when ONE `$ROOT`-constructed pre-move path is found,
  grep the ENTIRE scripts/ tree (and .github/workflows) for the pattern class
  in the SAME edit — `rg 'REPO_ROOT/<module>' scripts/` for every moved
  module — never fix just the failing line. The class has now bitten 4+ times
  (see also the 2026-11-20 entry above for the cd-chain and module-list
  variants).

## Jobs that run go outside nix inherit the runner's PATH go — install setup-go from go.mod (2026-11-22)

- **Symptom**: the scheduled-Benchmarks calibration leg failed on every
  dispatch with export-data errors the workspace never produces locally: the
  job installs only nix, and its inline `go run` steps resolved `go` from the
  runner PATH (1.26.x) which cannot read the 1.27.2 workspace's export data.
  Locally `source scripts/go-env.sh` hides the entire class.
- **Fix that landed**: the job gained a `setup-go` step resolved from go.mod
  (`go-version-file`), which is also the standing pattern for ANY workflow
  step that invokes go directly rather than through a flake app.
- **Standing rule**: a workflow step that runs `go` without the nix-provided
  toolchain must pin `setup-go` with `go-version-file` — the runner's default
  PATH go drifts (see the 2026-11-20 PATH-go entry for the same class from
  the test-spawn side).

## Run actionlint BEFORE pushing any workflow YAML edit (2026-11-22)

- **Symptom**: a `timeout-minutes` key inserted at the job header while the
  original trailing copy stayed produced a DUPLICATE key — GitHub rejected
  the whole workflow file (every job of the run died in <1s as "workflow file
  issue"), burning a full CI candidate. `actionlint` at
  `/run/current-system/sw/bin/actionlint` catches duplicate keys (and
  expression errors) in one second — it was run only AFTER the push.
- **Standing rule**: any `.github/workflows/*.yml` diff gets
  `actionlint .github/workflows/<file>` locally BEFORE the push that carries
  it; it is part of the pre-push candidate checklist
  (docs/status/2026-11-22_14-53_ci-heal-round3-honest-closeout-status.md §e.1).

## erraudit `lint`: the enforce flags were decorative before v0.8.0, and v0.8.0 sees more (2026-11-26)

- **Symptom**: removing the vendored v0.7.0 tarball (`tools/erraudit/`; owner
  ruling: latest release in CI, the installed binary locally) turned the
  all-modules sweep from a long-standing zero into thousands of findings.
  Three separate causes, each verified against both binaries:
  1. `--enforce-go-error-family` (like every `--enforce-*` flag) could not
     produce a finding on `erraudit lint` before v0.8.0 (erraudit CHANGELOG
     0.8.0 "Fixed": the lint merge ran the AST policy pass only under
     `--enforce-generic-return`). The v0.7.0 binary prints nothing and exits
     0 on `id/v4` even with `--no-suppress`. The gate's "zero findings" record
     (2026-09-13 to 2026-11-26) was vacuous.
  2. The JS/TS detectors joined `erraudit lint` in v0.8.0 and are NOT covered
     by `--disable-extensions`: 25 hits in the vendored bundles
     (`catalog/v4/docserver/static/asyncapi-react.js`, `scalar.js`), the class
     the 2026-11-04 version-skew guard was added for. `--modules=none` does
     not scope them: the root run still reported all 25.
  3. Nested-module fan-out is the default since v0.8.0: a run in the repo
     root analyzes every nested `go.mod`, so the root row equals the sum of
     all other rows (2023 = 2023 in the first pin).
- **Fix that landed**: `scripts/erraudit-sweep.sh` is the one implementation
  for CI and `nix run .#erraudit`. It measures each module with
  `--modules=none --exclude docserver/static`, counts findings from
  `--format json`, and ratchets every module against
  `scripts/erraudit-baseline.txt` (shrink-only; first pin 2026-11-26: 1998
  findings in 65 modules: 1722 `fmt.Errorf`, 248 `errors.New`, 27
  `errors.Join`, 1 `legacy_is`). GREW, NEW, ERROR, DANGLING and BAD-ROW fail;
  DOWN passes and asks for `--update-baseline`. The counts were identical
  across three runs of the installed master build (cb96501) and across the
  v0.8.0 release binary.
- **Standing rules**: (a) a zero from an opt-in linter flag is unproven
  until a planted violation has fired (erraudit's own CI pins expected
  counts per mode for this reason); (b) after an erraudit upgrade run
  `nix run .#erraudit` BEFORE `--update-baseline` and read every GREW row,
  the update path lists rows that grew and never re-pins them silently;
  (c) CI installs `@latest` while the machine runs the SystemNix master
  build, so the two can differ by unreleased erraudit commits, which is why
  the baseline header names the pinning version.

## cqrs-gen output is a pinned surface: regenerate in the same edit (2026-11-26)

- **Three pins go red together.** Any change to what `cmd/cqrs-gen/v4`
  writes must land with `example/goal-shaped-app/cqrs_gen.go`
  (`TestDogfoodIsFresh`, plus the `cqrs-gen-output` leg of
  `nix run .#check-generated-artifacts`), the output fence of
  `cmd/cqrs-gen/v4/README.md` (`TestReadme_ShowsRealOutput`) and the goldens
  in `generate_test.go`. Regenerate with a locally built binary:
  `cd cmd/cqrs-gen/v4 && GOWORK=off go build -o /tmp/cqrs-gen . &&
  /tmp/cqrs-gen --catalog ../../../example/goal-shaped-app`. The README fence
  is the generator's output for the README's own first `go` fence (the
  marker example).
- **No release train to protect.** `cmd/cqrs-gen/v4` is listed in
  `scripts/untagged-trains.txt` (zero fleet consumers), so the generated
  surface may change freely; the dogfood is the only in-repo consumer.
- **Go 1.27 AST trap (cqrs-lint):** a spread call argument is no longer an
  `*ast.Ellipsis` in `CallExpr.Args`. The parser stores the plain element in
  `Args` and records the `...` position in `CallExpr.Ellipsis`; detect a
  forwarding call with `call.Ellipsis.IsValid()` (B032 does). `*ast.Ellipsis`
  nodes still appear in variadic parameter types and in `[...]T` lengths.
- **Lint and generated code:** a finding inside a generated file cannot be
  fixed in place, so fix the rule or the generator instead. B009 and B010
  skip files with the generated-code header; B032 does not judge a
  constructor that forwards an option list; F005 counts only a schema
  version beyond the first (stamping version 1 is what D013 asks for and
  what the generator derives by default).
- **Format per file while another session shares the tree.** `nix fmt . -- <path>`
  ignores the path and formats the whole tree, which rewrites files another
  session has in flight; run `gofumpt -w`, `goimports -local
  github.com/larsartmann/go-cqrs-lite -w` and `golines --max-len=120` on the
  changed files instead.

## A branch sync can set `core.bare` on the shared config while a hook-driven commit runs (2026-11-28)

A `git commit` through the pre-commit hook in a linked worktree came out with 7,306 deletions from an index of 109 entries. Another session's branch sync had set `core.bare` on the shared config in between, so the hook's staging step saw no working tree. Caught before the push by reading the commit output; discarded with `git reset --mixed`.

- Before any authored commit in a shared tree: `git config --get core.bare` must print nothing (or `false`), and `git worktree list` must resolve.
- Build the commit from a verified tree instead of trusting the hook: `git write-tree`, then `git diff-tree -r --name-status <parent> <tree>` must list the intended files and zero deletions, then `git commit-tree` and `git update-ref HEAD` (the plan's M04 protocol).
- Read `git show --stat HEAD` before every push. A commit that deletes thousands of lines was never intended here.

## The pre-commit hook re-stages files another session left modified (2026-11-28)

`git commit -m msg -- <own paths>` still ran the hook, which staged an unrelated modified file from the working tree (a README row of another session). Amended with plumbing (`git commit-tree` on a tree built from the own paths only).

- A shared dirty tree is the normal state of this repo. Commit own paths only, and verify the commit's file list before it leaves the machine.
- Never stash, restore or reset the other session's files to make the tree clean.

## `go-env.sh` exports `TMPDIR` to the build-cache SSD: it leaks into anything you measure from that shell (2026-11-30)

`scripts/go-env.sh` sets `GOTMPDIR` and `TMPDIR=/mnt/buildcache/go-tmp` (ext4 on a USB SATA SSD, shared with the Go build cache). A NATS JetStream spike started from a shell that had sourced the script therefore stored its stream on that SSD while the report said "tmpfs / RAM-backed"; `os.MkdirTemp("")` honours `TMPDIR`. The cost table built from those runs was wrong by an order of magnitude and was re-measured on three media with an explicit `TMPDIR` per run.

- Keep `go-env.sh` for `go build`/`go test`; for any measurement of a storage medium, set `TMPDIR` explicitly per run and have the program PRINT its store/data path in the output header.
- Never type a benchmark number from scrollback: redirect every run to a file, keep the files, and generate tables from them by script. Four quoted runs of which one was kept is an anecdote.
- Measure `scrollHeight` before claiming a "full page render inspected"; tile the whole height.
- Verify absence/open-state claims ("no such symbol", "still an open row") against the artifact the claim is about (`rg` over the tree, the workflow file), not against another TODO row.

## `/tmp` is swept every four hours: nothing that must outlive a task goes there (2026-12-11)

`tmp-cleanup.timer` starts `tmp-cleanup.service` every four hours (`OnUnitActiveSec=4h`). The unit's description is "Remove stale top-level entries in /tmp untouched for >4h + the on-tmpfs trash", and it can write to `/tmp` only (`ReadWritePaths=/tmp`). Two losses in one day fit it exactly: the original lineage sketch (`/tmp/cqrs-lineage-sketch/`, created 2026-12-10 19:04, listed present at 00:52, gone at 03:15; the 01:13 run logged "removed 876 stale entries") and a planning session's probe scripts (written 07:30 to 08:10, gone by 15:35; the 13:21 run). Neither was a reboot (`uptime`: 9 days) and neither was ever in git. The status report of 05:05 still says "cause unknown"; its annotation is planned as m12.5 of `docs/planning/2026-12-11_17-01_SUPERB-lineage-view-works-real-shipped-pareto-plan.md`.

- Anything that must outlive a step goes under the gitignored `build/` directory or into the tree, committed in the same step. `/tmp` is for files whose loss costs nothing.
- `trash` is no safekeeping for `/tmp` files either: the same service purges the aged on-tmpfs trash.
- A shell that sourced `scripts/go-env.sh` puts its temp files on `TMPDIR=/mnt/buildcache/go-tmp` instead, where this timer cannot reach them. That is the other trap (section above); say which of the two a measurement used.
- Evidence commands: `systemctl cat tmp-cleanup.timer tmp-cleanup.service` and `journalctl -u tmp-cleanup.service --since yesterday`.
