# SUPERB — cqrs-lint learns CQRS/ES semantics: replay-idempotent folds, journal-truth guards, the process boundary, read ordering (2026-12-21 01:45 CET)

> **STATUS: PLAN, not executed.** Nothing in §3 or §4 has been built.
> **Planned at** `HEAD=fb1e21ff1` (master).
> **Commission:** owner order of 2026-12-21 (Pareto 1, 4, 20; medium tasks of 30
> to 100 minutes; micro tasks of at most 12 minutes; plan file with an execution
> graph at `docs/planning/`; commit; push). Execution starts after approval of
> this document and the owner answers in §6.
> **Sources:** the crm review
> `crm/docs/reviews/2026-11-26_13-10_cqrs-command-event-sourcing-review.html`
> (verdict 3.2 of 5, six gaps); the crm plan
> `crm/docs/planning/2026-12-20_20-15_SUPERB-cqrs-ddd-event-sourcing-hardening-pareto-plan.md`
> (32 tasks); two cqrs-lint runs on crm (installed v4.22.2 and a HEAD build) and
> its scorecard, evidence in `~/.cache/cqrs-lint-crm-learn/`; one read-side and
> one write-side inspection of crm with commit-verified shapes; the linter
> sources and tests cited in §1.3; fleet greps of §1.4.
> **Owner queue:** TODO_LIST owner decision sheet rows **D53 to D57**, added when
> L01 runs (D52 is the latest today; renumber if a parallel session takes one).
> **Method:** pareto-planning skill. Step 0 done: TODO_LIST harvest "2026-12-01
> default-best-architecture plan" (overlaps in §10), the 2026-11-28 lint-policy
> plan, the status reports of 2026-12-19 and 2026-12-20, the crm plan.
> **Two deviations from the skill, both ordered or bounded:** the owner asked
> for a Markdown file with a mermaid graph, not the skill's HTML report; the fine
> table has 208 rows against the skill's default ceiling of 150 (errata E-6).

---

## 0. The one-line thesis

cqrs-lint reports zero findings on a repository whose event-sourcing review
found six defect classes; ten of them are AST-visible shapes that this plan
turns into rules, starting with the one the library itself teaches.

---

## 1. Why this plan exists

### 1.1 What the linter saw, and what was there

| Measure                                        | Value                                                                                                                                                           | Source                                            |
| ---------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| Rules in the linter                            | 220 across 10 categories                                                                                                                                        | `cmd/cqrs-lint/v4/pkg/rules/meta_test.go:26`      |
| Findings on crm production code, installed bin | 0 (107 inline suppressions)                                                                                                                                     | `~/.cache/cqrs-lint-crm-learn/run.txt`            |
| Findings on crm production code, HEAD build    | 0; the 24 reported findings all sit in `scripts/graph-bench/dualwrite/`, a nested module the config's `exclude: ["graphbench/"]` does not name                  | `~/.cache/cqrs-lint-crm-learn/run-head.txt`       |
| Scorecard on crm                               | Adoption 11 of 29 relevant modules (37%), Modernity Legacy, "Pushdown: adopted (FilterOnField/SortOnField)", "Metaengine: used" with `dgraphengine` as evidence | `~/.cache/cqrs-lint-crm-learn/scorecard.txt:2-27` |
| Review verdict on the same code                | 3.2 of 5, six gaps, three P1 findings, 32 remediation tasks                                                                                                     | crm review and plan                               |

The linter checks library-API hygiene and module adoption. It has no rule on
CQRS/ES semantics: replay idempotence, where a write may read from, where a
multi-command rule lives, how a capped read is ordered.

### 1.2 The six gaps and the shapes behind them

Shapes are from crm at the cited commits; crm is being fixed by a parallel
session, so "fixed" names the commit that removed the shape.

| Gap (crm review)                             | Shape in code                                                                                                                                       | crm evidence                                                                                                                   | State at `5fc84bf4`                                                                  |
| -------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| F1 counters double under replay              | fold closure returns `metaengine.Delta` (or `metaengine.Append`); the engine applies a relative upsert (`metaengine/sqliteengine/v4/queries.go:96`) | six projections in `internal/app/projections.go`                                                                               | fixed in `0d6f647a`                                                                  |
| F7 write guards read projections             | read accessor (`GetContact`, `FindContacts`, `FindCompanies`) whose result selects refuse-or-dispatch, lexically before a dispatch                  | `33cc5dba`: `machineapi/deal_contacts.go:50-59`, `contacts_handlers.go:188-193`, `:732-740`, `companies_family.go:27-28`       | 14 read sites remain in three handler files                                          |
| read-modify-write from a read (T10)          | replacement-semantics command literal with fields copied from a `Get*` result, then dispatched                                                      | `33cc5dba`: `machineapi/companies.go:487-494` (`UpdateCmd{Email: view.Email, ...}`)                                            | `app/emailsync.go:497`, `machineapi/twenty.go:511`, `machineapi/companies.go:206`    |
| F6 multi-command flows in handlers           | handler (`http.ResponseWriter`, `*http.Request`) with several dispatch sites or a dispatch inside `for`                                             | `774aa2c9~1`: `httpapi/import.go` four row loops (up to 4 dispatches per row), `machineapi/twenty_patch.go` leg loop (up to 9) | `httpapi/deals_handlers.go` create plus origin; orphaned `httpapi/import.go` helpers |
| F8 capped reads without order                | `SortOnField` declared on a `metaengine.Query`, no read passes `system.OrderBy`                                                                     | pre-fix `internal/app/projections.go:809, 855`                                                                                 | fixed in `14cff468`                                                                  |
| F11 replay guard in memory                   | `seen map[string]struct{}` under a mutex on a request path, no engine dedup call                                                                    | `774aa2c9~1`: `httpapi/server.go` (`replayed`)                                                                                 | fixed in `774aa2c9` (durable `DedupCheckAndRecord`)                                  |
| F12 coeffect rules blind to metaengine folds | `OnRecord*` arms are never registered as projections                                                                                                | `cmd/cqrs-lint/v4/pkg/analyzer/scanner_calls.go:269-323`                                                                       | gap                                                                                  |

### 1.3 Library facts this plan builds on (verified at `fb1e21ff1`)

| Fact                                                                                                                                                                                                      | Evidence                                                                                                                                     |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `system.Find` orders only on an explicit `OrderBy`; without `Limit` or `Unlimited` a scan stops at 100 rows                                                                                               | `system/v4/runtime.go:83-96`, `:147-149`; `metaengine/v4/execute.go:283-287`                                                                 |
| F031 matches only `Scan`, so `system.Find` without a cap is unlinted on the canonical path                                                                                                                | `cmd/cqrs-lint/v4/pkg/rules/adoption/f031.go:94`                                                                                             |
| Pushdown adoption credit keys on `FilterOnField`/`SortOnField` calls alone, so a decorative declaration earns it                                                                                          | `cmd/cqrs-lint/v4/pkg/analyzer/feature_detect_helpers.go:255`                                                                                |
| `metaengine.QueryDeclInfo` records name, input and output type; fold arms are not scanned                                                                                                                 | `cmd/cqrs-lint/v4/pkg/analyzer/scanner_metaengine.go:10-67`                                                                                  |
| Event-type constants resolve by bare name (`TypeConstValues`); cross-package collisions are a documented limitation                                                                                       | `cmd/cqrs-lint/v4/pkg/analyzer/scanner_consts.go`, `scanner_converters.go`                                                                   |
| `ScorecardWaiver` has `Key`, `Reason`, `Trigger` and no date; owner waivers have `Until` and expiry is a policy violation                                                                                 | `cmd/cqrs-lint/v4/pkg/analyzer/project_config_settings.go:146-159`, `cmd/cqrs-lint/v4/pkg/policy/policy.go:59-68`                            |
| The library's own relative folds: `commandlifecycle.RetryCount` (Delta), `FailureLog` and `RejectionLog` (Append), `example/taskmanager` `task_counts_by_status` (Delta, 4 arms), one benchkit bench fold | `commandlifecycle/projections/v4/projections.go:86-115`, `example/taskmanager/metaengine.go:43-72`, `benchkit/v4/phases_metaengine.go:59-65` |
| `projections.All()` wires those lifecycle projections into every `system.WithCommandLifecycle` consumer                                                                                                   | `system/v4/lifecycle.go:62-63`                                                                                                               |
| The recipes teach Delta counters without the replay caveat that `readmodels.md` states                                                                                                                    | `.agents/skills/go-cqrs-lite/references/recipes.md:1601`, `:1901`; `readmodels.md:79-96`                                                     |
| `SKILL.md:18` says `Delta` is deprecated; the source carries no `Deprecated:` marker                                                                                                                      | `.agents/skills/go-cqrs-lite/SKILL.md:18`, `metaengine/v4/types.go:50`                                                                       |
| A new rule lands through seven pins (detector, register, catalog, RULES.md, count pins, api golden, suite)                                                                                                | AGENTS.md "Add a Lint Rule"; its paths lack `/v4` (TODO_LIST row "v4-move invocation sweep")                                                 |
| Count pins live in five places: `meta_test.go`, the linter README (two lines), `FEATURES.md`, `docs/DOMAIN_LANGUAGE.md`, `RULES.md`                                                                       | grep `\b220\b`                                                                                                                               |
| CI runs the linter on its own source with `--strict-load --fail-on-stale-suppressions`; BuildFlow's budget for this repo is `cqrs-lint: 0`                                                                | `.github/workflows/ci.yml:490-500`, `.buildflow.yml:49`                                                                                      |
| Latest linter tag                                                                                                                                                                                         | `cmd/cqrs-lint/v4.22.3`; the next releases are v4.23.0 and v4.24.0                                                                           |

### 1.4 Fleet exposure (non-test Go files under `~/projects`, go-cqrs-lite forks excluded)

| Signal                                                     | Repositories                                                                                                               |
| ---------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `metaengine.Delta`                                         | crm (before `0d6f647a`), universal-workflow, sperrmuell-direct, go-taskqueue                                               |
| `metaengine.Append`                                        | crm, media-atlas                                                                                                           |
| `system.Find[`                                             | crm, touchbase, index                                                                                                      |
| `OnRecord*` folds (the registry of L10 starts to see them) | crm, webphone (11 files), nsfw-classifier (6), PapDashboard (5), plugmarket (4), journal (4), dnsblockd (4), bank-sync (4) |

### 1.5 Not verified, and what verifies it

- How many new findings each rule produces on each fleet repository: L13.
- Whether `E006`, `E018` and `C040` produce real gaps or noise once they see metaengine arms: L11.
- The precision of `C047`, `D020` and `D021`: L22 and L23, each ends in a keep-or-drop note.
- Line numbers in crm are those of the commit named beside them; the tree moved three times during this research (`14cff468`, `774aa2c9`, `0d6f647a`).

---

## 2. Pareto view

The shares are judgments about value, not measurements. "Value" is: a green
cqrs-lint run says something about event-sourcing correctness.

### The 1% that delivers 51%

**`C045 non-idempotent-fold`, and fix the folds the library owns (L02, L03).**
One signature match with no false-positive surface. The pattern is taught by
the library (recipes, the flagship example, `commandlifecycle`), so four fleet
repositories besides crm carry it today. Every copy corrupts a number on a
replay and nothing reports it. 160 minutes.

### The 4% that delivers 64%

**+ the write-path resolver and `E024 write-guard-reads-projection` (L04, L05).**
"Commands decide from journal truth, never from a projection" is the
primitive the crm plan's T01, T02 and T11 all rest on. The resolver is reused
by `E025` and `E026`. 350 minutes in total.

### The 20% that delivers 80%

**+ the remaining semantic rules, made safe to ship (L06 to L15).**
`E025`, `E026`, `P016`, the F031 extension, `F034`, the fold-arm registry with
the `E006`/`E018`/`C040` retarget, `C046`, the fleet noise gate, docs, the
first release. 1,100 minutes in total; by hours this tier is most of the plan
because a rule that is wrong on one fleet repository makes every gate there
red.

### The other 20% (to 100%)

crm on the new version (L16), `E027`, `E028`, waiver expiry, adoption evidence
scope, the dispatch seam for B032, `C047`, two gated spikes, the second
release, closure (L17 to L25). 660 minutes.

| Lever     | Tasks                           | Minutes        | Share of hours |
| --------- | ------------------------------- | -------------- | -------------- |
| 1% (51%)  | L02, L03                        | 160            | 9%             |
| 4% (64%)  | + L04, L05                      | 350            | 19%            |
| 20% (80%) | + L06 to L15                    | 1,100          | 59%            |
| other 20% | W0 (L00, L01) + W4 (L16 to L25) | 750            | 41%            |
| Total     | 26 tasks                        | 1,850 (30.8 h) | 100%           |

If only one thing is done, do L02 and L03. If one focused week is available,
do the 20% lever and schedule W4.

---

## 3. Comprehensive plan — 26 medium tasks (30 to 100 minutes each)

Sorted by Pareto lever, then impact, then effort. The two record tasks come
last. `Imp` is impact 1 to 5, `Cust` is customer value 1 to 5 (the customer is
every fleet repository running the linter), `Est` is minutes, `Dep` lists
dependencies. Every micro task of §4 sums to `Est`.

| Rank | ID  | Task                                                                                                                                                                                                                                                                                                                                                                                                                                         | Outcome / acceptance                                                                                                                                                                                                                                                  | Imp | Cust | Est | Dep                       | Lever         |
| ---- | --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---- | --- | ------------------------- | ------------- |
| 1    | L02 | `C045 non-idempotent-fold`: a fold whose handler returns `metaengine.Delta` or `metaengine.Append`, or increments a read-model field, is reported once per `metaengine.Query` declaration; `warning`, confidence `high` for the sentinel kinds and `medium` for the increment signal                                                                                                                                                         | Detector, behavior tests with positive and negative fixtures of the crm shapes, catalog row, register, RULES.md, count pins (221), api golden; a mutant that fires on insert folds fails the tests                                                                    | 5   | 5    | 70  | none                      | 1%            |
| 2    | L03 | Fix the folds the library owns: `example/taskmanager` counts become idempotent rows plus `GroupedCount`; `commandlifecycle` and `benchkit` relative folds get inline ignores with the replay caveat in their doc comments; both Delta recipes carry the caveat                                                                                                                                                                               | Self-lint of this repo prints no C045 finding; example and `commandlifecycle` suites green; `TestRecipes` and doc-check green; CHANGELOG row; ROADMAP row for the v5 lifecycle-log redesign                                                                           | 5   | 5    | 90  | L02                       | 1%            |
| 3    | L04 | Write-path resolver in `cmd/cqrs-lint/v4/pkg/rules/lintutil`: dispatch sites (method names `Dispatch`, `DispatchTyped`, `ExecuteCommand`; `Execute` only off the `metaengine` qualifier), one- and two-hop same-package wrappers, read accessors by fixpoint over the read APIs (`system.Get/Find/GetCount`, `metaengine.Execute*`, typed-reader methods), and a classification of how a read's result is used (guard, command field, other) | Unit tests on the crm shapes (`dispatchForm`, `cliDispatch` to `dispatchAs`, `GetContact`, `FindContacts`, `companyByID`); a plain `return err` after a read is not a guard; analysis time on one fleet repository measured before and after                          | 5   | 5    | 100 | none                      | 4%            |
| 4    | L05 | `E024 write-guard-reads-projection`: a read accessor whose result selects between refusing and dispatching, before the dispatch; the uniqueness-scan variant (a `Find*` result scanned for a match before a create) reports at confidence `high`; `warning`                                                                                                                                                                                  | Tests, catalog, register, RULES.md, count pins; self-lint triage of this repo; remedy names the four sanctioned classes (journal-fold, claim, domain-decide, convergence-check)                                                                                       | 5   | 5    | 90  | L04                       | 4%            |
| 5    | L06 | `E025 whole-state-command-from-read`: a `*Cmd` literal (or one embedding an `*Input`) with at least one field sourced from a read result in the same function, reaching a dispatch; `warning`, confidence `high` at three or more fields                                                                                                                                                                                                     | Tests, catalog, register, RULES.md, count pins, CHANGELOG row; self-lint triage                                                                                                                                                                                       | 4   | 4    | 70  | L04                       | 20%           |
| 6    | L07 | `E026 process-in-delivery-layer`: a function with an `*http.Request` or `http.ResponseWriter` parameter that reaches two or more dispatch sites, or one inside a `for`; `warning`, confidence `high`                                                                                                                                                                                                                                         | Tests (the import row loops, the PATCH leg loop, the handler-plus-helper shape; a single dispatch and an application process are negative); catalog, register, RULES.md, count pins, CLI contract check, CHANGELOG row                                                | 4   | 5    | 90  | L04                       | 20%           |
| 7    | L08 | `P016 limit-without-order` (`system.Limit` without `system.OrderBy` in one `system.Find`, and sort-after-truncation) and the F031 extension to `system.Find` without `Limit`, `Unlimited` or `Exact`; `warning`, confidence `high`                                                                                                                                                                                                           | Tests for both rules, RULES.md text for F031, count pins, self-lint triage of this repo's two `system.Find` call sites                                                                                                                                                | 4   | 4    | 60  | none                      | 20%           |
| 8    | L09 | `F034 declared-sort-never-applied`: a `SortOnField` (or `FilterOnField`) on a `metaengine.Query` that no read of that collection applies; `info`, confidence `medium`; pushdown adoption credit now needs one applied read site                                                                                                                                                                                                              | Tests (literal and const collection names, `system.OrderBy`/`Where`, reader `WithSort`/`WithFilter`), doctor test for the credit change, count pins                                                                                                                   | 3   | 4    | 80  | none                      | 20%           |
| 9    | L10 | Fold-arm registry: `scanMetaengineQueryDecl` records every `On`/`OnTyped`/`OnRecord`/`OnRecordTyped` arm with its event type (literal, const, `string(Const)`, converter, generic fold helper), its handler and its return kind, and registers them as projections                                                                                                                                                                           | Unit tests on the crm shapes (26 event types through one generic helper); registry counts unchanged on this repo except for the intended additions; analysis-time bench recorded                                                                                      | 4   | 4    | 100 | none                      | 20%           |
| 10   | L11 | `E006`, `E018` and `C040` read the fold-arm registry; fleet read of the delta                                                                                                                                                                                                                                                                                                                                                                | Tests for the three rules in the metaengine shape; per-repository delta table for seven fleet repositories; every delta classed as real gap or false positive; executes the "E006 declarative projections" item of TODO_LIST M17 and the `C040` half of M16           | 4   | 4    | 80  | L10                       | 20%           |
| 11   | L12 | `C046 memory-only-replay-guard`: a seen-keys map (`map[string]struct{}` or `map[string]bool`) checked on a request path in a module with a persistent store, with no `DedupCheckAndRecord`/idempotency call; `warning`, confidence `medium`                                                                                                                                                                                                  | Tests (durable-first shape and rate limiter are negative), catalog, register, RULES.md, count pins, CHANGELOG row                                                                                                                                                     | 3   | 4    | 60  | none                      | 20%           |
| 12   | L13 | Fleet noise gate: run the HEAD linter with only the new rules over every fleet repository that has a `.cqrs-lint.json`; triage every finding                                                                                                                                                                                                                                                                                                 | `docs/evidence/cqrs-lint-semantic-rules-noise-<date>.md` with one row per repository and rule; no rule ships with an unexplained false positive; a rule above 20% false positives ships at `info` or is pulled; expected red list per repository for the release note | 5   | 5    | 80  | L02, L05 to L09, L11, L12 | 20%           |
| 13   | L14 | Docs and inventory for the wave: RULES.md, README counts and rows, `FEATURES.md`, `docs/DOMAIN_LANGUAGE.md`, CHANGELOG entries that cite `pkg.Symbol`s, explain cards, skill references (three conventions and one pitfall row per rule), `IMPROVEMENT_IDEAS.md` items 136, 145 and 208, the `/v4` paths of AGENTS.md "Add a Lint Rule"                                                                                                      | `cd cmd/doc-check/v4 && GOWORK=off go run . …` exit 0; `bash scripts/check-changelog-symbols.sh` green; `TestRecipes` green; `nix run .#check-md-go` green                                                                                                            | 3   | 4    | 80  | L02 to L12                | 20%           |
| 14   | L15 | Release `cmd/cqrs-lint/v4.23.0` (227 rules)                                                                                                                                                                                                                                                                                                                                                                                                  | Module suite green; `scripts/tag-release.sh` dry-run then the real run (two tags); tags and master pushed; the module proxy serves the version; CHANGELOG heading; census trend row                                                                                   | 4   | 5    | 50  | L13, L14                  | 20%           |
| 15   | L16 | crm on v4.23.0, after its parallel wave lands: pin bump, then fix or classify every new finding (four-class reason on each inline ignore); stale waiver texts removed                                                                                                                                                                                                                                                                        | crm's lint gate prints "No findings. Clean."; tests for touched code green; one commit in crm, own paths only                                                                                                                                                         | 4   | 5    | 80  | L15, crm tree quiet       | other 20%     |
| 16   | L17 | `E027 engine-internal-table-sql`: a SQL string literal naming a `meta_*` table outside the engine modules; `warning`, confidence `high`                                                                                                                                                                                                                                                                                                      | Tests (crm `journalcheckpoint` shapes; non-SQL mention and engine files are negative), catalog, register, RULES.md, count pins, CHANGELOG row                                                                                                                         | 3   | 3    | 50  | none                      | other 20%     |
| 17   | L18 | `E028 delivery-adapter-cross-import`: a package with request-handling functions imports another such package of the same module; `warning`, confidence `high`                                                                                                                                                                                                                                                                                | Tests (the `machineapi` to `httpapi` shape; a views-only package is negative; the `func(r *http.Request) error` handler form counts), catalog, register, RULES.md, count pins, CHANGELOG row                                                                          | 3   | 3    | 50  | none                      | other 20%     |
| 18   | L19 | Waiver expiry: `ScorecardWaiver` gains `until` and `reviewed`; an expired waiver is a policy violation; the scorecard renders both dates                                                                                                                                                                                                                                                                                                     | Config, policy and render tests; explain and README text; fleet check on the 34 configs; crm's two waivers get dates once D56 is answered; CHANGELOG row                                                                                                              | 3   | 2    | 80  | none                      | other 20%     |
| 19   | L20 | Adoption evidence is scoped to the analyzed module: an import used only by a nested module no longer credits the root repository's scorecard                                                                                                                                                                                                                                                                                                 | Fixture test (root plus nested bench module); a `go.work` library self-lint keeps its credit; crm's Metaengine row names a real importer; CHANGELOG row                                                                                                               | 3   | 2    | 60  | none                      | other 20%     |
| 20   | L21 | Declared dispatch seam (config key `rules.dispatch-seam`): B032 stops asking for per-site trace options on commands that reach the seam; the doctor counts the sites that bypass it                                                                                                                                                                                                                                                          | Config validation, B032 tests, doctor test, explain text; crm declares `app.System.Dispatch` and drops its B032 disable; CHANGELOG row                                                                                                                                | 3   | 2    | 70  | none                      | other 20%     |
| 21   | L22 | `C047 fold-aliasing`: a fold appends to, or assigns, a slice carried by the input state without a clone; `warning`, confidence `medium`; keep or drop by fleet precision                                                                                                                                                                                                                                                                     | Tests, fleet precision on the nine `OnRecord` repositories, keep-or-drop note in the execution log, RULES.md, count pins                                                                                                                                              | 2   | 3    | 70  | L10                       | other 20%     |
| 22   | L23 | Two gated spikes: `D020 edge-only-invariant-validation` (a `Parse<Field>` vocabulary called only from transport packages while the decider stores the field verbatim) and `D021 stale-doc-counts` (a documented count of events, commands or projections that disagrees with the scanner)                                                                                                                                                    | One precision table per candidate on five repositories; each is kept (catalog, register, tests) or dropped with an `IMPROVEMENT_IDEAS.md` entry carrying the numbers                                                                                                  | 2   | 2    | 100 | none                      | other 20%     |
| 23   | L24 | Release `cmd/cqrs-lint/v4.24.0` (230 rules, 232 if both spikes are kept); BuildFlow and fleet pin bumps                                                                                                                                                                                                                                                                                                                                      | Same receipts as L15; BuildFlow pin bump committed in its repository; each fleet pin bump is one commit with that repository's gate green, or a recorded instruction under D46                                                                                        | 4   | 4    | 50  | L16 to L23                | other 20%     |
| 24   | L25 | Closure: composed verify, execution log, TODO_LIST strikes, status row                                                                                                                                                                                                                                                                                                                                                                       | `nix run .#verify` green (exclusive); `#check-coverage`, `#check-untested-exports`, `#check-package-surface` green for the new files; this file's §11 complete                                                                                                        | 3   | 2    | 50  | L24                       | other 20%     |
| 25   | L01 | Harvest this plan into `TODO_LIST.md` (section "Harvest — 2026-12-21 semantic-linter plan"), the decision sheet rows D53 to D57, and a ROADMAP pointer                                                                                                                                                                                                                                                                                       | Every open L-ID has a home; TODO_LIST 1,850 minutes reconcile with §3                                                                                                                                                                                                 | 3   | 1    | 40  | approval                  | record        |
| 26   | L00 | Write this plan with both task tables and the execution graph                                                                                                                                                                                                                                                                                                                                                                                | This file; gates green; committed and pushed                                                                                                                                                                                                                          | 3   | 1    | 50  | none                      | record (done) |

---

## 4. Micro tasks, at most 12 minutes each

Sorted by wave and dependency order. A step ends with the check named in its
row, or the task stops. Minutes per task equal `Est` in §3.

### 4.1 W0 record

| Sub   | Micro task                                                                               | Min | Verify / output                                                       |
| ----- | ---------------------------------------------------------------------------------------- | --- | --------------------------------------------------------------------- |
| L00.1 | Research the linter, the crm shapes and the library facts of §1                          | 12  | §1 tables filled with file:line                                       |
| L00.2 | Fix the Pareto tiers and the wave split                                                  | 10  | §2                                                                    |
| L00.3 | Write §3                                                                                 | 8   | 26 rows, every `Est` between 30 and 100                               |
| L00.4 | Write §4                                                                                 | 10  | every row at most 12 minutes; sums equal §3                           |
| L00.5 | Draw the graph, run the doc gates, commit, push                                          | 10  | `nix fmt` changes only this file; `#check-md-go` green; commit pushed |
| L01.1 | Read the TODO_LIST harvest format and the decision sheet; confirm the next free D number | 6   | note                                                                  |
| L01.2 | Write the harvest section with every open L-ID                                           | 12  | section exists                                                        |
| L01.3 | Write the decision sheet rows D53 to D57                                                 | 10  | five rows                                                             |
| L01.4 | Add the ROADMAP pointer                                                                  | 6   | bullet                                                                |
| L01.5 | Run the TODO_LIST gates (`nix run .#check-canonical-facts.sh`, docs index checks)        | 6   | green                                                                 |

### 4.2 W1, the 1% lever: replay-idempotent folds

| Sub    | Micro task                                                                                                                                                              | Min | Verify / output                                          |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------------------------------- |
| L02.1  | Read `metaengine/v4/fold.go` and `record_fold.go:154-170`; write positive fixtures: a Query with a `Delta` arm (the crm stage-count shape) and one with an `Append` arm | 12  | fixtures fail before the detector exists                 |
| L02.2  | Write the increment-signal fixtures: a classic handler with `s.Count++`; a local accumulator as negative                                                                | 10  | fixtures                                                 |
| L02.3  | Write negatives: insert pair `(string, V)`, update fold with assignment only, an engine calling `CounterIncrement`, test files                                          | 10  | fixtures                                                 |
| L02.4  | Implement `pkg/rules/correctness/c045.go`: one finding per Query declaration, anchored at the first relative arm, message names the arm count                           | 12  | behavior tests green                                     |
| L02.5  | Catalog row and `register.go` entry                                                                                                                                     | 6   | `TestRuleSeverityMatchesCatalog` green                   |
| L02.6  | Run the behavior suite and the mutant check (a detector that fires on insert folds must fail)                                                                           | 10  | mutant fails, healthy twin clean                         |
| L02.7  | Regenerate RULES.md; bump the five count pins to 221                                                                                                                    | 6   | `TestRULESMD_Fresh`, `TestAllDetectorsInstantiate` green |
| L02.8  | Regenerate the api golden; run the module suite and the self-lint command                                                                                               | 4   | green; self-lint lists the library-owned hits for L03    |
| L03.1  | Inventory every `Delta` and `Append` fold outside the engine modules, with file:line                                                                                    | 6   | list in the execution log                                |
| L03.2  | Read the taskmanager example's read sites and tests for `task_counts_by_status`                                                                                         | 6   | note                                                     |
| L03.3  | Convert `task_counts_by_status` to one row per task keyed by task ID; read the counts with `GroupedCount`                                                               | 12  | example builds                                           |
| L03.4  | Update the example's read sites and tests; run the example suite                                                                                                        | 12  | green                                                    |
| L03.5  | `commandlifecycle`: doc comments on `RetryCount`, `FailureLog`, `RejectionLog` state the replay caveat and the reset contract                                           | 10  | doc-check green                                          |
| L03.6  | `commandlifecycle`: inline `//cqrs-lint:ignore(C045)` with a reason naming the v4 contract; run the module and `system` suites                                          | 8   | green                                                    |
| L03.7  | `benchkit` and `metaengine/v4/enginetest`: inline ignores with reasons                                                                                                  | 6   | green                                                    |
| L03.8  | Add the replay caveat to both Delta recipes (`recipes.md:1601`, `:1901`); run `TestRecipes` and doc-check                                                               | 12  | green                                                    |
| L03.9  | ROADMAP or TODO_LIST row for the v5 lifecycle-log redesign (key entries by event ID); CHANGELOG `[Unreleased]` row for the example                                      | 12  | `check-changelog-symbols` green                          |
| L03.10 | Self-lint of the whole repository; no C045 finding is active                                                                                                            | 6   | clean                                                    |

### 4.3 W2, the 4% lever: journal truth on the write path

| Sub   | Micro task                                                                                                                                                                              | Min | Verify / output                  |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------- |
| L04.1 | Read `P015`, `E014` and `analyzer/helpers.go`; decide where the resolver lives (lintutil exports test helpers only today)                                                               | 10  | note in the execution log        |
| L04.2 | Dispatch-site detection by method name; `Execute` counts only off the `metaengine` qualifier; tests on the crm direct shapes                                                            | 12  | unit tests green                 |
| L04.3 | Wrapper resolution, one and two hops, by same-package function name; tests on `dispatchForm` and `cliDispatch` to `dispatchAs`                                                          | 12  | unit tests green                 |
| L04.4 | Read-API seed list and the accessor fixpoint (depth 3); tests on `GetContact`, `FindContacts`, `companyByID`                                                                            | 12  | unit tests green                 |
| L04.5 | Result-use classification: guard (the result selects refuse or dispatch), command field, other; a plain `return err` is not a guard                                                     | 12  | unit tests green                 |
| L04.6 | Negatives: a read after the dispatch; a read whose result only reaches a template; test files skipped                                                                                   | 10  | unit tests green                 |
| L04.7 | Receiver checks through TypesInfo when the context has it; fall back to name matching                                                                                                   | 12  | unit tests green                 |
| L04.8 | Module suite and lint of `cmd/cqrs-lint/v4`                                                                                                                                             | 10  | green                            |
| L04.9 | Analysis-time measurement on one fleet repository, before and after                                                                                                                     | 10  | two numbers in the execution log |
| L05.1 | Fixtures: the existence guard (`GetContact`, then a refusal, then a dispatch), the uniqueness scan (`FindContacts` scanned for an email, then a create), the kind guard (`companyByID`) | 12  | fixtures fail first              |
| L05.2 | Negatives: a `*StateFromJournal` fold guard; a read used only to render; dispatch before read                                                                                           | 10  | fixtures                         |
| L05.3 | Detector `pkg/rules/architecture/e024.go` on the resolver; the remedy names the four sanctioned classes                                                                                 | 12  | behavior tests green             |
| L05.4 | Uniqueness-scan variant at confidence `high`                                                                                                                                            | 10  | behavior tests green             |
| L05.5 | Catalog row and register entry                                                                                                                                                          | 6   | catalog tests green              |
| L05.6 | Behavior suite and mutant check (a detector that fires without a following dispatch must fail)                                                                                          | 10  | mutant fails                     |
| L05.7 | Self-lint of this repository; list every E024 hit in `example/` and `systemtest/`                                                                                                       | 12  | list                             |
| L05.8 | Triage the hits: fix an example that really guards from a projection, or ignore with a reason                                                                                           | 12  | self-lint clean                  |
| L05.9 | RULES.md, count pins, api golden                                                                                                                                                        | 6   | green                            |

### 4.4 W3, the 20% lever: the remaining rules, made safe to ship

| Sub    | Micro task                                                                                                                                                                                                                                 | Min | Verify / output                  |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | -------------------------------- |
| L06.1  | Fixtures: `UpdateCmd` with four fields from a view; one field from a view; narrow `SetCompanyCmd` as negative; form values as negative                                                                                                     | 12  | fixtures                         |
| L06.2  | Detector `architecture/e025.go` on the resolver: a `*Cmd` literal (or one embedding an `*Input`) with a field sourced from a read, reaching a dispatch                                                                                     | 12  | behavior tests green             |
| L06.3  | Confidence tiers: three or more sourced fields is `high`                                                                                                                                                                                   | 8   | tests green                      |
| L06.4  | Catalog row and register entry                                                                                                                                                                                                             | 6   | green                            |
| L06.5  | Behavior suite and mutant (a literal that never reaches a dispatch must not fire)                                                                                                                                                          | 8   | mutant fails                     |
| L06.6  | Self-lint triage of this repository                                                                                                                                                                                                        | 12  | clean or ignored with reasons    |
| L06.7  | RULES.md, count pins, api golden                                                                                                                                                                                                           | 6   | green                            |
| L06.8  | CHANGELOG row                                                                                                                                                                                                                              | 6   | symbols gate green               |
| L07.1  | Fixtures: a handler with two direct dispatches; a dispatch inside `for`; a dispatch through a one-hop helper; negatives: one dispatch, an application-process method, a test file; the `func(r *http.Request) error` form                  | 12  | fixtures                         |
| L07.2  | Detector `architecture/e026.go`: request-handling signature plus dispatch-site count from the resolver                                                                                                                                     | 12  | behavior tests green             |
| L07.3  | In-loop detection                                                                                                                                                                                                                          | 8   | tests green                      |
| L07.4  | Catalog row and register entry                                                                                                                                                                                                             | 6   | green                            |
| L07.5  | Behavior suite and mutant (a threshold of one flags single-dispatch handlers and must fail)                                                                                                                                                | 8   | mutant fails                     |
| L07.6  | Self-lint of this repository; list the hits in `example/` HTTP handlers                                                                                                                                                                    | 12  | list                             |
| L07.7  | Triage: fix or ignore with reasons                                                                                                                                                                                                         | 12  | clean                            |
| L07.8  | RULES.md, count pins, api golden                                                                                                                                                                                                           | 6   | green                            |
| L07.9  | `bash scripts/check-cqrs-lint-cli.sh`                                                                                                                                                                                                      | 6   | green                            |
| L07.10 | CHANGELOG row                                                                                                                                                                                                                              | 8   | symbols gate green               |
| L08.1  | Fixtures for P016: `Limit` without `OrderBy`; with `OrderBy`; `Unlimited`; an `opts...` spread (skipped); sort after a capped `Scan`                                                                                                       | 12  | fixtures                         |
| L08.2  | Detector `performance/p016.go`                                                                                                                                                                                                             | 12  | behavior tests green             |
| L08.3  | F031 extension: `system.Find` without `Limit`, `Unlimited` or `Exact`; tests for the four shapes                                                                                                                                           | 10  | tests green                      |
| L08.4  | P016 catalog row and register entry; F031 text in RULES.md                                                                                                                                                                                 | 6   | green                            |
| L08.5  | Behavior suites and mutants for both rules                                                                                                                                                                                                 | 6   | mutants fail                     |
| L08.6  | Self-lint triage: this repository's two `system.Find` call sites                                                                                                                                                                           | 8   | clean                            |
| L08.7  | RULES.md, count pins, api golden                                                                                                                                                                                                           | 6   | green                            |
| L09.1  | Fixtures: a declaration with `SortOnField` and a read of the same collection with `OrderBy` (negative) and without it (positive); a const-ident collection name; the `Where` case for `FilterOnField`                                      | 12  | fixtures                         |
| L09.2  | Collection-name resolution: literal, const identifier through `TypeConstValues`, same-package const scan                                                                                                                                   | 12  | tests green                      |
| L09.3  | Applied-site scan: `system.Find` options `OrderBy` and `Where`; reader `WithSort` and `WithFilter`                                                                                                                                         | 12  | tests green                      |
| L09.4  | Detector `adoption/f034.go` and its message                                                                                                                                                                                                | 12  | behavior tests green             |
| L09.5  | Catalog row and register entry                                                                                                                                                                                                             | 6   | green                            |
| L09.6  | Pushdown adoption credit needs one applied read site; doctor test                                                                                                                                                                          | 10  | doctor golden regenerated        |
| L09.7  | Behavior suite and mutants                                                                                                                                                                                                                 | 6   | mutants fail                     |
| L09.8  | Self-lint triage                                                                                                                                                                                                                           | 6   | clean                            |
| L09.9  | RULES.md, count pins, api golden                                                                                                                                                                                                           | 4   | green                            |
| L10.1  | Read `scanner_metaengine.go`, `scanner_calls.go` and the three consumers; design the fold-arm record                                                                                                                                       | 12  | note                             |
| L10.2  | Scan fold-constructor calls inside a Query declaration, with the `metaengine` qualifier check                                                                                                                                              | 12  | unit tests green                 |
| L10.3  | Event-type resolution: literal, const identifier, `string(Const)`, converter helper (reuse `ResolveConverterRoutedEventIDs`)                                                                                                               | 12  | unit tests green                 |
| L10.4  | Generic fold helpers (`revisionFold[P](eventType)`): record the helper, resolve the event type at the call site's first argument                                                                                                           | 12  | unit tests green                 |
| L10.5  | Return-kind classification: Delta, Append, pair, update with `prev`, Edge, removal sentinel                                                                                                                                                | 10  | unit tests green                 |
| L10.6  | Register arms as projections so `E006`, `E018` and `C040` read them                                                                                                                                                                        | 10  | registry tests green             |
| L10.7  | Unit tests on the crm shapes (26 event types through one helper)                                                                                                                                                                           | 12  | green                            |
| L10.8  | Regression run: this repository's registry counts change only by the intended additions                                                                                                                                                    | 10  | table in the execution log       |
| L10.9  | Analysis-time bench before and after (the 2.0 s to 7.4 s regression of TODO_LIST is the precedent)                                                                                                                                         | 10  | two numbers                      |
| L11.1  | Fixtures in the metaengine shape: an event with no arm anywhere, an arm for a never-emitted type, a dead arm                                                                                                                               | 12  | fixtures                         |
| L11.2  | Retarget E006                                                                                                                                                                                                                              | 10  | tests green                      |
| L11.3  | Retarget E018                                                                                                                                                                                                                              | 10  | tests green                      |
| L11.4  | Retarget C040 (fold switch and arms)                                                                                                                                                                                                       | 12  | tests green                      |
| L11.5  | Behavior suites and mutants                                                                                                                                                                                                                | 8   | mutants fail                     |
| L11.6  | Fleet read: run the HEAD linter on webphone, nsfw-classifier, PapDashboard, plugmarket, journal, dnsblockd, bank-sync; count the E006, E018 and C040 deltas                                                                                | 12  | counts                           |
| L11.7  | Triage every delta as real gap or false positive; tighten the detector or record the class                                                                                                                                                 | 12  | note                             |
| L11.8  | RULES.md text and count pins; strike "E006 declarative projections" in TODO_LIST M17 and the `C040` half of M16                                                                                                                            | 4   | green                            |
| L12.1  | Fixtures: a seen-keys map under a mutex on a request path with no engine call (positive); durable-first with map fallback (negative); a rate limiter's `map[string][]time.Time` (negative); a module without a persistent store (negative) | 12  | fixtures                         |
| L12.2  | Detector `correctness/c046.go`                                                                                                                                                                                                             | 12  | behavior tests green             |
| L12.3  | Catalog row and register entry                                                                                                                                                                                                             | 6   | green                            |
| L12.4  | Behavior suite and mutant                                                                                                                                                                                                                  | 12  | mutant fails                     |
| L12.5  | Self-lint triage                                                                                                                                                                                                                           | 8   | clean                            |
| L12.6  | RULES.md, count pins, api golden                                                                                                                                                                                                           | 6   | green                            |
| L12.7  | CHANGELOG row                                                                                                                                                                                                                              | 4   | symbols gate green               |
| L13.1  | Build the HEAD linter into `~/.cache/cqrs-lint-fleet/`; list the repositories: latest `docs/evidence/fleet-census-*.json` intersected with those holding a `.cqrs-lint.json`                                                               | 10  | list                             |
| L13.2  | Run each repository with its own config and JSON output, one Go process at a time, filtered to the new rule IDs                                                                                                                            | 12  | raw JSON under `~/.cache/`       |
| L13.3  | Tabulate repository by rule                                                                                                                                                                                                                | 10  | table                            |
| L13.4  | Triage each finding: real defect, false positive, needs a lower confidence                                                                                                                                                                 | 12  | verdict per finding              |
| L13.5  | Fix the detectors or lower confidence for the false-positive classes; re-run                                                                                                                                                               | 12  | re-run table                     |
| L13.6  | Write `docs/evidence/cqrs-lint-semantic-rules-noise-<date>.md`                                                                                                                                                                             | 10  | file committed                   |
| L13.7  | Apply the rule: above 20% false positives a rule ships at `info` or is pulled                                                                                                                                                              | 6   | decision per rule                |
| L13.8  | Expected red list per repository for the release note                                                                                                                                                                                      | 8   | list                             |
| L14.1  | Regenerate RULES.md; `TestRULESMD_Fresh`                                                                                                                                                                                                   | 4   | green                            |
| L14.2  | Linter README: counts, the per-category table, one row per new rule                                                                                                                                                                        | 10  | count tests green                |
| L14.3  | `FEATURES.md` row, `docs/DOMAIN_LANGUAGE.md` count and Tooling line                                                                                                                                                                        | 8   | `check-canonical-facts` green    |
| L14.4  | CHANGELOG `[Unreleased]` entry per rule citing `pkg.Symbol`s; run `bash scripts/check-changelog-symbols.sh`                                                                                                                                | 12  | green                            |
| L14.5  | Explain cards and RULES.md anchors for the new rules                                                                                                                                                                                       | 10  | explain tests green              |
| L14.6  | Skill references: `core.md` conventions (folds are idempotent; write paths decide from journal truth; multi-command rules are application processes), one `faq.md` pitfall row per rule                                                    | 12  | doc-check green                  |
| L14.7  | `IMPROVEMENT_IDEAS.md`: close items 136, 145 and 208 with commit references                                                                                                                                                                | 8   | file updated                     |
| L14.8  | `cmd/doc-check` on SKILL.md, the references and AGENTS.md                                                                                                                                                                                  | 4   | exit 0                           |
| L14.9  | AGENTS.md "Add a Lint Rule": the `/v4` paths (the TODO_LIST "v4-move invocation sweep" row owns the class)                                                                                                                                 | 6   | doc-check green                  |
| L14.10 | Recipe gate `cd cmd/doc-check/v4 && GOWORK=off go test -run TestRecipes .`                                                                                                                                                                 | 6   | green                            |
| L15.1  | `cd cmd/cqrs-lint/v4 && GOWORK=off go test ./... -count=1`                                                                                                                                                                                 | 6   | green                            |
| L15.2  | `nix run .#check-package-surface` and `#check-untested-exports`                                                                                                                                                                            | 4   | green or baselined with a reason |
| L15.3  | `source scripts/go-env.sh; ./scripts/tag-release.sh cmd/cqrs-lint/v4 v4.23.0 "..." --dry-run`                                                                                                                                              | 6   | dry-run clean                    |
| L15.4  | The real tag run (two tags on one commit)                                                                                                                                                                                                  | 6   | tags exist                       |
| L15.5  | Push master and both tags; `--smoke` proxy check                                                                                                                                                                                           | 8   | proxy serves the version         |
| L15.6  | From a scratch module: `go list -m github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4@v4.23.0`                                                                                                                                           | 6   | resolves                         |
| L15.7  | CHANGELOG heading for v4.23.0; `versions.json` and the README latest line                                                                                                                                                                  | 6   | versions gate green              |
| L15.8  | `bash scripts/census-lint-configs.sh`; append the trend row (TODO_LIST M81)                                                                                                                                                                | 8   | row appended                     |

### 4.5 W4, the other 20%: hardening

| Sub    | Micro task                                                                                                                                                                                             | Min | Verify / output                            |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ------------------------------------------ |
| L16.1  | Confirm the crm tree is quiet and read its lint gate command                                                                                                                                           | 6   | note                                       |
| L16.2  | Bump the cqrs-lint pin in crm's flake input to v4.23.0                                                                                                                                                 | 8   | flake evaluates                            |
| L16.3  | Run the linter with crm's config; list the new findings                                                                                                                                                | 8   | list                                       |
| L16.4  | E024 residuals: convert the cheap ones to journal-fold guards (`dealAddContact`); ignore the rest with a four-class reason                                                                             | 12  | findings classified                        |
| L16.5  | E025 residuals: narrow commands or four-class ignores for the three `UpdateCmd` fills                                                                                                                  | 12  | findings classified                        |
| L16.6  | E026 residuals: move the deal origin leg into an application process; delete the orphaned `httpapi/import.go` helpers                                                                                  | 12  | tests green                                |
| L16.7  | Remove the stale idempotency waiver text (the guard is durable since `774aa2c9`); the B032 disable stays until L21                                                                                     | 8   | config edited                              |
| L16.8  | Tests for the touched crm code; crm's lint gate                                                                                                                                                        | 10  | "No findings. Clean."                      |
| L16.9  | One commit in crm, own paths only                                                                                                                                                                      | 4   | `git show --stat` lists the intended files |
| L17.1  | Fixtures: `select ... from meta_stream_log`; `delete from meta_counter ...`; a non-SQL string that mentions a table (negative); an engine file (negative); a test file (negative)                      | 10  | fixtures                                   |
| L17.2  | Detector `architecture/e027.go`                                                                                                                                                                        | 12  | behavior tests green                       |
| L17.3  | Catalog row and register entry                                                                                                                                                                         | 4   | green                                      |
| L17.4  | Behavior suite and mutant                                                                                                                                                                              | 8   | mutant fails                               |
| L17.5  | Self-lint: hits outside the engine modules, fixed or ignored                                                                                                                                           | 8   | clean                                      |
| L17.6  | RULES.md, count pins, api golden                                                                                                                                                                       | 4   | green                                      |
| L17.7  | CHANGELOG row                                                                                                                                                                                          | 4   | symbols gate green                         |
| L18.1  | Fixtures: package A with `(w http.ResponseWriter, r *http.Request)` importing package B that has handlers (positive); B holds views only (negative); `func(r *http.Request) error` counts as a handler | 12  | fixtures                                   |
| L18.2  | Detector `architecture/e028.go`                                                                                                                                                                        | 12  | behavior tests green                       |
| L18.3  | Catalog row and register entry                                                                                                                                                                         | 4   | green                                      |
| L18.4  | Behavior suite and mutant                                                                                                                                                                              | 8   | mutant fails                               |
| L18.5  | Self-lint triage of the example applications                                                                                                                                                           | 8   | clean                                      |
| L18.6  | RULES.md, count pins, api golden                                                                                                                                                                       | 4   | green                                      |
| L18.7  | CHANGELOG row                                                                                                                                                                                          | 2   | symbols gate green                         |
| L19.1  | Read `policy.Check`, `Violations` and the scorecard render                                                                                                                                             | 8   | note                                       |
| L19.2  | `ScorecardWaiver.Until` and `.Reviewed` with date validation; tests                                                                                                                                    | 12  | tests green                                |
| L19.3  | Policy violation `waiver_expired` for scorecard waivers through the same clock seam; tests                                                                                                             | 12  | tests green                                |
| L19.4  | Scorecard render shows both dates and an EXPIRED marker                                                                                                                                                | 10  | golden updated                             |
| L19.5  | Explain text and README policy section                                                                                                                                                                 | 10  | explain tests green                        |
| L19.6  | Fleet check: run `policy` on the 34 configs; list waivers without a date and expired ones                                                                                                              | 10  | list                                       |
| L19.7  | crm's snapshot and idempotency waivers get dates under D56                                                                                                                                             | 6   | config edited                              |
| L19.8  | Module suite, api golden, RULES.md if a policy row changed                                                                                                                                             | 6   | green                                      |
| L19.9  | CHANGELOG row                                                                                                                                                                                          | 6   | symbols gate green                         |
| L20.1  | Reproduce with a fixture workspace: root module plus nested bench module importing `metaengine/dgraphengine`; the scorecard credits Metaengine                                                         | 10  | failing test written                       |
| L20.2  | Read the per-module feature detection (`DetectFeaturesPerModule`) and the profile lookup per file                                                                                                      | 10  | note                                       |
| L20.3  | Scope evidence to packages of the analyzed module directory; nested modules feed only their own profiles                                                                                               | 12  | fixture test green                         |
| L20.4  | Tests: the nested module is not credited; a `go.work` library self-lint keeps its credit                                                                                                               | 12  | tests green                                |
| L20.5  | Run on crm: the Metaengine row names a real importer; record the scorecard delta                                                                                                                       | 8   | note                                       |
| L20.6  | Doctor and scorecard docs note                                                                                                                                                                         | 4   | green                                      |
| L20.7  | CHANGELOG row                                                                                                                                                                                          | 4   | symbols gate green                         |
| L21.1  | Design the config key `rules.dispatch-seam` (a package-qualified function name) and its semantics                                                                                                      | 10  | note                                       |
| L21.2  | B032 skips command literals that reach the declared seam; tests                                                                                                                                        | 12  | tests green                                |
| L21.3  | Config loader and validation (an unknown seam name is a config error); explain text                                                                                                                    | 12  | tests green                                |
| L21.4  | Doctor reports the count of dispatch sites that bypass the seam; test                                                                                                                                  | 10  | doctor test green                          |
| L21.5  | crm declares `app.System.Dispatch` and drops its B032 disable                                                                                                                                          | 6   | crm gate clean                             |
| L21.6  | Module suite, RULES.md, README                                                                                                                                                                         | 10  | green                                      |
| L21.7  | CHANGELOG row                                                                                                                                                                                          | 10  | symbols gate green                         |
| L22.1  | Fixtures: `s.Items = append(s.Items, x)` on a pointer-state fold (positive); a new slice (negative); `slices.Clone` (negative); a payload slice assigned without clone (positive)                      | 12  | fixtures                                   |
| L22.2  | Detector `correctness/c047.go`                                                                                                                                                                         | 12  | behavior tests green                       |
| L22.3  | Catalog row and register entry                                                                                                                                                                         | 6   | green                                      |
| L22.4  | Behavior suite and mutant                                                                                                                                                                              | 10  | mutant fails                               |
| L22.5  | Fleet precision read on the nine `OnRecord` repositories                                                                                                                                               | 12  | counts                                     |
| L22.6  | Keep, tighten or drop by precision; note in the execution log                                                                                                                                          | 10  | note                                       |
| L22.7  | Self-lint triage                                                                                                                                                                                       | 4   | clean                                      |
| L22.8  | RULES.md, count pins, api golden                                                                                                                                                                       | 4   | green                                      |
| L23.1  | Read the decider scanning; plan the `Parse<Field>` detection                                                                                                                                           | 8   | note                                       |
| L23.2  | D020 prototype in a scratch file                                                                                                                                                                       | 12  | prototype runs                             |
| L23.3  | D020 fixtures: the `DecideLogCall` and `ParseOutcome` shape; negatives where the domain validates                                                                                                      | 12  | fixtures                                   |
| L23.4  | D020 precision on five repositories                                                                                                                                                                    | 8   | counts                                     |
| L23.5  | D020 keep-or-drop note with the numbers                                                                                                                                                                | 6   | note                                       |
| L23.6  | D021: extend the docs scan to count claims ("N events", "N commands", "N projections")                                                                                                                 | 12  | prototype runs                             |
| L23.7  | D021 fixtures: a doc count that agrees and one that disagrees with the registry                                                                                                                        | 12  | fixtures                                   |
| L23.8  | D021 precision on five repositories                                                                                                                                                                    | 8   | counts                                     |
| L23.9  | D021 keep-or-drop note                                                                                                                                                                                 | 6   | note                                       |
| L23.10 | For each kept candidate: catalog row, register entry, behavior tests                                                                                                                                   | 12  | green                                      |
| L23.11 | For each dropped candidate: an `IMPROVEMENT_IDEAS.md` entry with the measured precision                                                                                                                | 4   | file updated                               |
| L24.1  | Module suite and gates                                                                                                                                                                                 | 6   | green                                      |
| L24.2  | Dry-run, then the tag run for v4.24.0                                                                                                                                                                  | 6   | tags exist                                 |
| L24.3  | Push; proxy check                                                                                                                                                                                      | 8   | proxy serves the version                   |
| L24.4  | CHANGELOG heading; `versions.json` and README                                                                                                                                                          | 6   | versions gate green                        |
| L24.5  | BuildFlow pin bump, one commit in BuildFlow's repository                                                                                                                                               | 8   | its gate green                             |
| L24.6  | Fleet pin bumps where D46 allows, or a recorded per-repository instruction                                                                                                                             | 12  | list                                       |
| L24.7  | Census trend row                                                                                                                                                                                       | 4   | row appended                               |
| L25.1  | `nix run .#verify` (exclusive; `scripts/verify-chain.sh` on a loaded host)                                                                                                                             | 12  | green                                      |
| L25.2  | Execution log and revision log in this file                                                                                                                                                            | 8   | §11 complete                               |
| L25.3  | TODO_LIST strikes; status row through `scripts/add-status-row.sh`                                                                                                                                      | 10  | row added                                  |
| L25.4  | `#check-coverage`, `#check-untested-exports`, `#check-package-surface` on the new files                                                                                                                | 10  | green or baselined with a reason           |
| L25.5  | Final commit and push, own paths only                                                                                                                                                                  | 6   | pushed                                     |
| L25.6  | Report                                                                                                                                                                                                 | 4   | report sent                                |

---

## 5. Execution graph (mermaid)

```mermaid
flowchart TD
    subgraph W0["W0 record"]
        L01["L01 harvest + owner decisions"]
    end
    subgraph W1["W1 the 1% lever: replay-idempotent folds"]
        L02["L02 C045 non-idempotent-fold"]
        L03["L03 fix the library-owned relative folds"]
    end
    subgraph W2["W2 the 4% lever: journal truth on the write path"]
        L04["L04 write-path resolver"]
        L05["L05 E024 write-guard-reads-projection"]
    end
    subgraph W3["W3 the 20% lever: rules, registry, noise gate, release"]
        L06["L06 E025"]
        L07["L07 E026"]
        L08["L08 P016 + F031 extension"]
        L09["L09 F034"]
        L10["L10 fold-arm registry"]
        L11["L11 E006 E018 C040 retarget"]
        L12["L12 C046"]
        L13["L13 fleet noise gate"]
        L14["L14 docs + inventory"]
        L15["L15 release v4.23.0"]
    end
    subgraph W4["W4 the other 20%: hardening"]
        L16["L16 crm on v4.23.0"]
        L17["L17 E027"]
        L18["L18 E028"]
        L19["L19 waiver expiry"]
        L20["L20 adoption evidence scope"]
        L21["L21 dispatch seam for B032"]
        L22["L22 C047"]
        L23["L23 spikes D020 D021"]
        L24["L24 release v4.24.0 + pin bumps"]
        L25["L25 closure"]
    end
    L00["L00 this plan"] --> L01
    L01 --> L02
    L02 --> L03
    L02 --> L13
    L04 --> L05
    L04 --> L06
    L04 --> L07
    L05 --> L13
    L06 --> L13
    L07 --> L13
    L08 --> L13
    L09 --> L13
    L10 --> L11
    L10 --> L22
    L11 --> L13
    L12 --> L13
    L13 --> L14
    L14 --> L15
    L15 --> L16
    L16 --> L24
    L17 --> L24
    L18 --> L24
    L19 --> L24
    L20 --> L24
    L21 --> L24
    L22 --> L24
    L23 --> L24
    L24 --> L25
```

L04 has no dependency and can run beside W1. L08, L09, L10, L12 and the W4
tasks L17 to L23 have no dependency on the releases and can start whenever a
session is free.

---

## 6. Owner decisions required

| #   | Question                                                                                                                                                                                                                           | Default the plan executes under                                                         | Blocks             |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- | ------------------ |
| D53 | Fate of `Delta` and `Append`: rule and docs only, or make those folds replay-idempotent in the adapter (a durable per-event dedup inside the projection write), or deprecate both at v5 in favor of keyed rows plus `GroupedCount` | Rule and docs now; no v4 behavior change; the v5 redesign is a ROADMAP row              | L03.9 wording only |
| D54 | Severity of the new semantic rules at release: `warning` with per-rule confidence, or `error`, or locked                                                                                                                           | `warning`; nothing new is locked, so the release is not gated on D45                    | L13.7, L15         |
| D55 | `SKILL.md:18` says `Delta` is deprecated and the source does not: correct the skill, or mark `Delta` deprecated in source with the A014 table row                                                                                  | Correct the skill after D53; add the marker and the row only if D53 chooses deprecation | L14.6              |
| D56 | Waiver dates: is `until` optional (the owner-waiver rule) or mandatory for every scorecard waiver                                                                                                                                  | Optional; an expired waiver is a policy violation                                       | L19.7              |
| D57 | Read ordering in the library: should `system.Find` refuse `Limit` without `OrderBy`, or apply declared sorts by default                                                                                                            | Lint only in v4; the library change is parked for v5                                    | none               |

---

## 7. Verification matrix and definition of done

**Per task type**

- **Rule tasks:** `source scripts/go-env.sh`, then
  `cd cmd/cqrs-lint/v4 && GOWORK=off go test ./... -count=1` green; the
  seven pins of AGENTS.md "Add a Lint Rule" in the same edit window
  (detector with behavior tests, `register.go`, catalog entry, RULES.md
  regenerated, the five count pins, api golden via
  `cd cmd/api-stability/v4 && GOWORK=off go run . --update`, the suite).
- **Self-lint:** `cd cmd/cqrs-lint/v4 && GOWORK=off go run . . --strict-load --fail-on-stale-suppressions`
  (the CI job's command) and a run over the whole repository; BuildFlow's
  `cqrs-lint: 0` budget stays green.
- **Library edits (L03):** the example's suite and `commandlifecycle`'s suite
  green; `system/v4` suite green (it consumes `projections.All()`); the
  recipe gate and doc-check green.
- **Docs:** `cmd/doc-check` exit 0; `nix run .#check-md-go` when a fence
  changed; `bash scripts/check-changelog-symbols.sh` for every CHANGELOG row.
- **crm (L16):** crm's own lint gate and the tests of the touched code; one
  commit, own paths only.

**The oracle: crm history.** The pre-fix commits are labeled positives. Check
each one out in a detached worktree under `~/.cache/` (never in crm's own
working tree, which a parallel session is editing), run the HEAD binary, and
remove the worktree with `git worktree remove`. Expected counts are targets;
L13 confirms or corrects them and records the result in §11.

| crm commit   | Rule       | Expected | Where                                                                                                                                        |
| ------------ | ---------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `0d6f647a^`  | C045       | 6        | one per Query declaration in `internal/app/projections.go`                                                                                   |
| `33cc5dba`   | E024       | 2 or 3   | `machineapi/deal_contacts.go:50`, `machineapi/companies.go:468`, `httpapi/contacts_handlers.go:188`                                          |
| `33cc5dba`   | E025       | 1        | `machineapi/companies.go:487`                                                                                                                |
| `774aa2c9~1` | E026       | 8        | `httpapi/import.go` (4 handlers), `httpapi/import_tasks.go`, `machineapi/twenty.go`, `machineapi/twenty_patch.go`, `machineapi/emailsync.go` |
| `774aa2c9~1` | C046       | 1        | `httpapi/server.go`                                                                                                                          |
| `14cff468^`  | F034       | 2        | `internal/app/projections.go:809`, `:855`                                                                                                    |
| `5fc84bf4`   | C045, C046 | 0, 0     | fixed                                                                                                                                        |
| `5fc84bf4`   | E025, E026 | 3, 2     | the sites named in §1.2                                                                                                                      |

**Wave stop-checkpoints.** A wave ends only when its gates are green, the
previous wave's suites still pass, and the BuildFlow `cqrs-lint: 0` budget is
green.

**Definition of done for the plan.** At crm HEAD the new rules report exactly
the residual sites of §1.2 and nothing else; at `0d6f647a^`, `33cc5dba`,
`774aa2c9~1` and `14cff468^` they report the oracle table; the fleet noise
table has no unexplained false positive; two tagged releases serve from the
module proxy.

---

## 8. Guardrails and anti-regression rules

1. **No rule ships with an unexplained false positive.** A rule above 20%
   false positives on the fleet run ships at `info` or is pulled (L13.7).
2. **A gate that was green and turns red means the task is reverted, never the
   gate.** Nothing is deleted. No behavior flips in v4.
3. **v4 contracts are frozen.** The library edits of L03 are an example, doc
   comments and inline ignores. `commandlifecycle/projections`, `system` and
   `metaengine` keep their public shapes; the lifecycle-log redesign is a v5
   row.
4. **crm is edited only in L16 and L21.5**, after its parallel wave lands, one
   commit, own paths only. The oracle checkouts are detached worktrees under
   `~/.cache/`.
5. **Rule IDs are claimed in order** (C045 to C047, E024 to E028, P016, F034,
   D020 and D021) and renumbered if a parallel session takes one.
6. **Never `go work sync`.** Every go command runs per module with
   `GOWORK=off` after `source scripts/go-env.sh`.
7. **Commits:** own paths only, authored at task boundaries (AGENTS.md ground
   rule 4); never `--no-verify`; never a force push; never stash, reset or
   restore a file this plan did not author.
8. **Do not grow this plan into a redesign.** A task that finds a library
   change it needs writes a ROADMAP row instead.
9. **Fixtures are hand-written minimal shapes.** crm source is not copied
   into this public repository; crm history is only the out-of-tree oracle.

---

## 9. Errata (claims corrected or bounded by this plan's research)

- **E-1.** An earlier chat analysis listed `E028 delivery-adapter-cross-import`
  as "still at crm HEAD". The `machineapi` to `httpapi` import is gone at
  `a5a6ea2a`; the rule stays in the plan for the class, not for that site.
- **E-2.** The same analysis named only `Delta` as the relative fold kind.
  `metaengine.Append` (log folds) is relative as well: a replayed event
  appends twice. `C045` covers both.
- **E-3.** The analysis missed the library's own relative folds:
  `commandlifecycle.RetryCount` (Delta), `FailureLog` and `RejectionLog`
  (Append), wired into every `system.WithCommandLifecycle` consumer by
  `projections.All()`. This widens the 1% lever from crm to the library.
- **E-4.** The analysis said crm's reset tool still deletes `meta_counter`
  rows directly. That statement was gone from the tree by the second read;
  `internal/journalcheckpoint/*.go` still reads `meta_stream_log` and
  `meta_map` directly, which is what `E027` targets.
- **E-5.** "At crm HEAD" claims are timestamped. crm moved from `a5a6ea2a` to
  `5fc84bf4` during the writing of this plan; the three residual counts of
  §1.2 were re-checked at `5fc84bf4` (14 read sites, 3 dispatches in
  `httpapi/import.go`, 1 in `httpapi/deals_handlers.go`, 0 Delta folds).
- **E-6.** The fine table has 208 rows; the pareto-planning skill's default
  ceiling is 150. Every row is at most 12 minutes and every row's minutes sum
  to its task's `Est`; the excess is the shared pin skeleton of eleven rule
  landings.
- **E-7.** The first run of the write-side inspection failed on the provider's
  usage limit and was resumed. Four of its line references were re-verified by
  direct search (`httpapi/deals_handlers.go:667`,
  `httpapi/contacts_handlers.go:193`, `:732`,
  `httpapi/companies_family.go:28`); the others are the inspection's.
- **E-8.** The oracle counts of §7 are targets derived from the inspection,
  not measurements.
- **E-9.** The Pareto shares are judgments about value. By hours the 20% lever
  is 59% of the plan.
- **E-10.** AGENTS.md "Add a Lint Rule" cites pre-reorganization paths without
  `/v4`. Not fixed in this session (a plan-only commission); the TODO_LIST row
  "v4-move invocation sweep" owns the class and L14.9 executes its AGENTS.md
  part.
- **E-11.** `SKILL.md:18` against `metaengine/v4/types.go:50` (Delta
  deprecated or not) is unresolved here; D55 decides.

---

## 10. Carried forward, overlaps, out of scope

**Overlaps with open TODO_LIST rows (checked at Step 0)**

- L10 and L11 execute the "E006 declarative projections" item of **M17** and
  the `C040` half of **M16**; strike those items when L11 is done.
- L19 adds two config keys; add them to the key list of **M20** (strict config
  and JSON Schema).
- L15 and L24 release only unlocked rules. **M21** (the release of the lock
  wave) stays gated on D45 and is not this plan's.
- If **"Release the linter + bump fleet pins"** (the F030 rename and the V007
  sqlstore row) is still open at L15, fold its leftovers into that release.
- L24.6 edits fleet repositories and waits on **D46** like M70 to M75.

**Out of scope, each with its home**

- The v5 redesign of lifecycle logs and counters (keyed rows): ROADMAP row
  from L03.9, decided by D53.
- A library-side ordering default for `system.Find`: D57, v5.
- The crm remediation itself: the crm plan of 2026-12-20, in execution by a
  parallel session.
- `MergeContact` provenance keys and retry safety (crm T12): no rule; crm now
  stamps `MergeSource` and skips copied entries.

---

## 11. Execution log

| Task | State                                                | Receipt                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| ---- | ---------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| L00  | done                                                 | this file; gates and commit recorded in the revision line below                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| L02  | done 2026-12-21                                      | `C045` detector with 10 tests, catalog row, register entry; pins 220 to 221 in six places (`meta_test.go`, linter README twice, root README, `FEATURES.md`, `docs/DOMAIN_LANGUAGE.md`); RULES.md and the taskmanager golden regenerated                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| L03  | partial                                              | taskmanager converted (replay test added); commandlifecycle replay caveats and three ignores; open: getting-started example, benchkit and enginetest ignores, recipe caveats                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| L04  | done 2026-12-22                                      | `lintutil.AnalyzeWritePaths` in 14 files (8 source, 6 test), 14 tests green, vet clean; the agent was cut off by the provider limit before reporting, so the manager ran its verification commands                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| L03  | done 2026-12-22                                      | getting-started example converted (one row per event, `GroupedSum`, replay test); benchkit and enginetest carry inline ignores with reasons; root README, `core.md` and three recipe callouts teach the idempotent shape                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| L05  | done 2026-12-22                                      | `E024` with 10 tests; on crm `a7d4bf85` 67 findings before and 21 after the resolver matched accessors by package, receiver and name; the remaining false positive (a type conversion inside a parser) is the open resolver item                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| L06  | done 2026-12-22                                      | `E025` with 6 tests; crm `a7d4bf85`: 108 before the precision fix and 9 after, all one-field or guard overlaps; refinement queued (skip reads E024 already reports; one copied field is reference resolution, not a snapshot)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| L08  | done 2026-12-22                                      | `P016 limit-without-order` with 11 tests (sort after truncation included); F031 extended to `system.Find` (13 tests)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| L07  | done 2026-12-23                                      | `E026` with 11 tests; fleet read: crm 5, browser-history 4, storbi 3; the read also showed query dispatches and sibling branches counted as a process, so a precision item is in flight (path count, query dispatcher exclusion)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| L09  | done 2026-12-25                                      | `F034 declared-sort-never-applied` with 8 tests; pins 226 to 227; the consumer reads found three option shapes the scanner did not see (a local slice spread, an `append` call, a helper parameter), each fixed with tests: crm 2 and storbi 1 to 0                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| L10  | done 2026-12-23                                      | `Registry.MetaengineProjections`, `QueryDeclInfo.FoldArms` and `EventTypes`, post-pass `ResolveMetaengineFoldArms`; 224 analyzer tests                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| L11  | done 2026-12-25                                      | one finding per ghost arm: E018 owns arms, struct samples live in `QueryDeclInfo.SampleTypes` (a handler for E006 and C038, unknown to E018 and C040); C038 reads the arms; `AutoCRUDByConvention` samples, `system.SchemaEvent` declarations, unnamed-result declarations and emit helpers written as methods resolve; workspace E018 from 3 to 0                                                                                                                                                                                                                                                                                                                                                               |
| L12  | done 2026-12-23                                      | `C046` with 18 tests; a set the module only reads is a lookup table, not a guard (heals the one fleet false positive)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
| L13  | done 2026-12-25                                      | five fleet reads over 33 repositories; every false-positive class fixed with a test that failed first (E026: query dispatches, sibling branches, a receiver chain counted three times); no new rule above 20 percent; evidence `docs/evidence/cqrs-lint-semantic-rules-noise-2026-12-25.md`; the owner triage of crm's E024 x20 and E026 x5 is L16                                                                                                                                                                                                                                                                                                                                                               |
| L14  | done 2026-12-25                                      | RULES.md, the linter README rows, three FEATURES rows, five core.md conventions, eight faq.md entries, IMPROVEMENT_IDEAS 136, 145 and 208 closed, CHANGELOG (149 citations, symbol gate green), AGENTS.md "Add a Lint Rule"; doc-check and the recipe gate green                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| L15  | done 2026-12-25                                      | `cmd/cqrs-lint/v4.23.0` tagged (two tags on one commit), master and tags pushed, the proxy serves the version on the first attempt, a clean-directory install runs; module suite green; package-surface re-pinned for the wave; versions manifest and the lint-config census trend row written                                                                                                                                                                                                                                                                                                                                                                                                                   |
| L01  | done 2026-12-23                                      | TODO_LIST harvest section (rows sl1 to sl8), the C040 half of M16 and E006 of M17 struck with receipts, decision rows D53 to D57 on the owner sheet                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| L07  | done 2026-12-26 (E026 precision)                     | return-aware path count: a branch that returns ends its path, a guard helper used as a branch condition is counted on the branch it picks; 29 E026 tests, five overlay mutants killed; crm E026 5 to 3 (two early-return false positives gone), the taskmanager golden loses `handleTaskSubresource`                                                                                                                                                                                                                                                                                                                                                                                                             |
| L16  | done 2026-12-27                                      | crm on v4.23.0 and the head build: E024 x20 classified (journal-fold 6, domain-decide 8, claim 5, other 1); five handlers guard on the journal with tests (`dealAddContact`, `evidencePair`, `relationCreate`, `companyUpdateMachine`, `twentyCompanyUpdate`); 14 classed inline ignores (5 claim, 8 domain-decide, 1 other); the E018 ignore line extended; the stale form_key waiver text replaced; E026: the dead HTTP import helpers deleted, `RecordEmailVerification` extracted, `CreateContact` owns the LinkedIn, GitHub and note legs; dead `linkGitHubOnCreate` removed; four documents and crm's CHANGELOG made true; crm's gate shows only the parallel session's four findings in its new asof code |
| L17  | done 2026-12-26                                      | `E027 engine-internal-table-sql`: 12 tests, six overlay mutants killed, a leading SQL verb counts only with its SQL continuation (a flag description on crm was the first false positive); zero self-lint hits; known limit: the loader skips packages without a go-cqrs-lite import; pins 227 to 228                                                                                                                                                                                                                                                                                                                                                                                                            |
| L18  | done 2026-12-26                                      | `E028 delivery-adapter-cross-import`: 17 tests, four overlay mutants killed; three true positives in this repository (the doc server imports the event catalog exporter, which also holds a static server) suppressed as frozen v4 surface; crm clean; pins 228 to 229                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| L19  | done 2026-12-27                                      | `scorecard.waivers[].reviewed` and `until` (optional): from the day after `until` a waiver is expired, `cqrs-lint policy` reports `waiver_expired` and exits 1, the row counts again and the scorecard lists it in an EXPIRED section; the scorecard command renders before it fails; codes `waiver_date_invalid` and `waiver_until_without_reviewed`; clock seam `...At(..., now time.Time)`; 39 tests, one overlay mutant killed; fleet check: 63 waivers in 37 configs, none dated, none expired; ADR-0170 amendment; D56 open, so crm's waivers got no date                                                                                                                                                  |
| L20  | done 2026-12-27                                      | scorecard evidence scoped to the analyzed module plus the members of a `go.work` at its root (`analyzer.ResolveEvidenceScope`); a nested non-member module scores alone; this repository's scorecard is unchanged row for row (36 of 37 used); crm's Metaengine row now names `metaengine/projectionadapter/v4` instead of a nested benchmark module's `dgraphengine` import; new code `cqrs_lint.scorecard_command_evidence_scope`                                                                                                                                                                                                                                                                              |
| L22  | dropped 2026-12-27                                   | `C047 fold-aliasing` built and measured (15 tests, mutant killed), then removed: 14 findings on 17 repositories, 0 true (7 fresh decodes inside the fold, 7 aliases never written in place, the in-place growth shape fired nowhere); rule count stays 229; salvage design and numbers in `cmd/cqrs-lint/v4/IMPROVEMENT_IDEAS.md` item 212                                                                                                                                                                                                                                                                                                                                                                       |
| L23  | in progress 2026-12-27 (D021 dropped, D020 measured) | D021 `stale-doc-counts`: a scanner over 8 repositories found 795 count claims, 56 comparable, 14 stale; with exemptions 61 candidates of which 12 stale: about one false flag per true one, so no rule (design and numbers in `cmd/cqrs-lint/v4/IMPROVEMENT_IDEAS.md` item 218); this repository's gate `check-canonical-facts.sh` now reads the two claim forms that hid 6 of its 8 stale counts, and the 8 are corrected                                                                                                                                                                                                                                                                                       |

| Revision | Date                 | Change                                                                                                                                                                                                                                                                                                                            |
| -------- | -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| v1       | 2026-12-21 01:45 CET | 26 medium tasks, 208 micro tasks, 1,850 minutes; founded on the crm review and plan, two linter runs and the library facts of §1.3                                                                                                                                                                                                |
| v2       | 2026-12-22 11:30 CET | execution started (owner order of 2026-12-21): L02 and L04 done, L03 partial; three more library-owned relative folds found (getting-started example, benchkit, enginetest); `register.go` split into `register_filters.go` to stay under the file cap; the z.ai subagent limit interrupted three items, resumed after each reset |
