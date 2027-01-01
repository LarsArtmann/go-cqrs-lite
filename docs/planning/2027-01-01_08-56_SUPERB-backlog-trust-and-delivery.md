# SUPERB backlog trust and delivery plan

**Snapshot:** 2027-01-01 CET, HEAD `d6a94d9771a10c4863cb10733f6ea56c79dcddbd`; `TODO_LIST.md` SHA-256 `645e43af17b052db77e8cb0a0afc7f4ce54576ca58aa27a8c38479b81e172c16`. This is a plan, not a completion receipt. Estimates are planning units, not promises. Percentages below are priority labels, not measured impact.

## Evidence and boundaries

- Backlog inventory: 562 unchecked and 9 checked checkbox rows, plus owner decision tables, as counted in the snapshot. Unchecked is not proof that a task remains valid. Existing rows include duplicates, completed subparts, parked work, external-repo work and owner gates; verify each before implementation.
- GitHub query: 24 open issues and five open dependency PRs. Issue and PR state can change independently of this snapshot. No PR is authorized for blind merging.
- Nightly Gates run `53086331708` at this HEAD failed module-sum tidiness: its log reports 92 of 106 modules untidy. The earlier 2026-12-28 status identifies a recurring concurrent BuildFlow writer, not a proven current process. Verify process state before repair.
- Prior plans: `2026-12-21_01-45_SUPERB-cqrs-lint-learns-cqrs-es-semantics-replay-idempotent-folds-journal-truth-guards-process-boundary-read-ordering-pareto-plan.md` and `2026-12-09_13-10_SUPERB-causal-edges-facts-contracts-fleet-view-pareto-plan.md`. The latest tag-lag status is `docs/status/2026-12-28_23-46_tag-lag-check-for-210-shipped-51-trains-behind-master-go-sum-writer-is-buildflow-fix-tree-untidy-again.md`. Old assertions require rechecking; no historical gate failure is assumed current without a fresh receipt.
- The user explicitly requested Markdown and Mermaid; this takes precedence over the planning skill's default HTML output. The v5 cut checklist and owner decisions remain authoritative. Do not delete external APIs, release, merge PRs, or change foreign repositories merely because they appear below.

## Priorities and execution graph

**1% / highest leverage:** establish whether the current red module-sums gate is reproducible and whether an active writer makes repair unsafe; preserve unrelated changes. **4%:** remove the verified cause, prove the repair, then examine remaining current CI failures. **20%:** tackle verified data-integrity defects and the release/test chain. Remaining work includes all lower-priority, gated, upstream and long-term items, without treating them as implicitly authorized.

```mermaid
flowchart TD
  A[Snapshot backlog and current CI] --> B[Identify active writers and reproduce gate]
  B --> C{Safe and reproducible?}
  C -->|yes| D[Repair root cause and verify]
  C -->|no| E[Record blocker and obtain required decision]
  D --> F[Verify remaining current CI failures]
  F --> G[Correctness repros and targeted fixes]
  G --> H[Consumer tests and release readiness]
  H --> I[Feature and v5 waves after explicit gates]
  A --> J[Classify every backlog row and external item]
  J --> G
  J --> K[Park owner and upstream decisions with triggers]
```

## Medium work packages, ranked

Each is a repeatable **30–100 minute batch**, not an assertion that the entire program fits in one batch. Large groups repeat until every mapped item has an explicit disposition. Priority is customer risk first, then impact and effort; no stale estimate is treated as fact.

| Rank | Batch | Target | Verification / dependency |
|---|---|---|---|
| 1 | M01 | Current CI trust: reproduce module-sum gate and identify any writer | CI log, process evidence, clean baseline; no parallel full BuildFlow runs |
| 2 | M02 | Repair reproducible tidiness and writer cause | Isolated repair and full tidiness gate; protect concurrent changes |
| 3 | M03 | Triage remaining current CI, lint and build failures | Fresh run IDs and reproducible failing tests, not historical claims |
| 4 | M04 | Audit 562 unchecked rows for current status and duplicates in batches | Snapshot line, section, durable ID, source/code receipt and disposition per row |
| 5 | M05 | Reproduce and prioritize data-loss, replay, consistency and codec issues | Failing behavior tests before fixes; issues #184, #186, #187, #219 and codec harvest included |
| 6 | M06 | Fix confirmed correctness defects in bounded slices | Regression plus consumer/module tests; preserve public API |
| 7 | M07 | Triage customer requests #220–#222 and other open issues | Verify premise and consumer impact before design or implementation |
| 8 | M08 | Check release and tag lag, changed-module tests, API goldens | Respect D58, explicit tag authorization, and release ordering |
| 9 | M09 | Review five dependency PRs and their overlap | CI, compatibility, dependency policy and reproducible module tests; no automatic merge |
| 10 | M10 | Resolve feasible decision-sheet items or assemble owner decisions | Record exact decision, impact, owner and unblock trigger; do not invent answers |
| 11 | M11 | Stabilize CI infrastructure and recurring quality gates | Reproduce and mutation-test each gate before wiring |
| 12 | M12 | Review cqrs-lint semantic, policy and adoption backlog | Check shipped rules and false positives against current source and consumers |
| 13 | M13 | Review metaengine, engines, substrate and temporal tails | Honor engine capability and operator-deployment contracts |
| 14 | M14 | Review system, projections, lifecycle, BDD and cqrs-gen tails | Targeted integration and API compatibility checks |
| 15 | M15 | Review catalog, causal edges, mesh and federation work | Preserve D49 and foreign-repository boundaries |
| 16 | M16 | Review NATS, Watermill and distributed delivery work | Honor D48 and at-least-once contracts; test actual backends |
| 17 | M17 | Review benchmark, performance and boundedness issues #190–#204 | Baseline evidence, quiet-machine conditions and owner gates |
| 18 | M18 | Review v5 migration, removals and fleet adoption | v4 compatibility and cut-order checklist; no premature deletion |
| 19 | M19 | Review documentation, status harvest and examples | Verify claims against current code; maintain historical records non-destructively |
| 20 | M20 | Route foreign, upstream, blocked, parked and declined items | Named owner and trigger; declined work stays declined |
| 21 | M21 | Final per-batch verification, receipt and backlog reconciliation | Tests, consumer blast radius, remaining blockers, no false completion claims |

## Micro-task protocol (each at most 12 minutes)

These are repeatable micro-steps, not a claim that 562 rows have already been individually verified. Split or repeat a step if its timebox expires; never compress a large implementation into a fictional 12-minute task.

| Order | Micro-task | Done when |
|---|---|---|
| 1 | Capture HEAD, worktree status and current date | Snapshot recorded without changing files |
| 2 | Read latest CI failure and log | Exact job, failing step and revision recorded |
| 3 | Inspect active project writers | Process, working directory and uncertainty recorded |
| 4 | Reproduce one failure | Exact command and result captured |
| 5 | Check project gate instructions | Safe repair and verification commands identified |
| 6 | Classify a small batch of backlog rows | Each row mapped by snapshot line and section, plus ID where present |
| 7 | Check each row against source and changelog | Open, done, duplicate, blocked or unverified with evidence |
| 8 | Identify one customer-visible failure | Impact and concrete reproduction stated |
| 9 | Add one focused behavior test | Test demonstrates failure or documents inability to reproduce |
| 10 | Make one bounded correction | Existing changes and APIs preserved |
| 11 | Run relevant tests immediately | Exit status and failures recorded |
| 12 | Check direct consumers | Relevant module tests and integration scope recorded |
| 13 | Check applicable API and documentation gates | Generated artifacts updated only when justified |
| 14 | Review diff and worktree | Unrelated changes left untouched |
| 15 | Record result and route unresolved work | Evidence and owner/trigger attached; no claimed completion without proof |

**Completeness procedure:** M04 iterates all 562 unchecked snapshot rows using `TODO_LIST.md` at the recorded hash as the inventory; section plus row ID (or line and first phrase where no ID exists) identifies each item. Decision-sheet rows, all 24 issues, five PRs and ROADMAP ideas are inventoried separately, with duplicates linked rather than counted as separate deliverables. This snapshot does not contain the resulting per-row disposition or per-row micro-tasks: those remain work to do, and therefore this plan is not yet a complete detailed breakdown of every individual TODO.

## Stop conditions and verification

Do not operate on a moving worktree or run overlapping `#verify` and heavy integration suites. Run `source scripts/go-env.sh` before Go or BuildFlow, and use per-module `GOWORK=off`. No tag, release, external repo edit, destructive cleanup, or owner-gated design without the necessary authorization. Full verification and release receipts are outstanding until actually executed. Commit only session-authored changes, and push only what was reviewed; the auto-commit daemon may independently commit changes.
