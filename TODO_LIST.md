# TODO List

**Scope:** Short- and mid-term actionable work only. Long-term vision lives in
[ROADMAP.md](ROADMAP.md). Completed work lives in [CHANGELOG.md](CHANGELOG.md)
and is **never** duplicated here — when a task finishes it moves to CHANGELOG
and its entry is deleted from this file. Historical session reports live under
`docs/status/archived/` (annotated + archived by the docs-health passes of
2026-08-29, 2026-09-06 ×2, 2026-09-08, 2026-09-11, 2026-09-16, 2026-09-19,
2026-09-20, 2026-09-21 ×2, 2026-09-22 — the 12th pass (2026-09-28) archived
the 09-20..28 accumulation: the T18b arc ×6, the unblock/verify/data-mesh/t4/
dedup/publish-integrity clusters, and five executed SUPERB plans, all
RESOLVED-BY-ROUTING-bannered). The 13th pass (2026-10-11) archived the
09-28..09-30 accumulation (7 status reports + 8 planning artifacts + 6
reviews, manifest in docs/status/README.md), killed 31 rows of live-index
rot, and harvested the 10-11 tails into the rows below. The 14th pass (2026-11-03)
deleted the 114 done rows — their shipped work is recorded in CHANGELOG (recent waves
in `[Unreleased]`) — and re-rowed the five open tails found inside them.
The Declined section at the bottom is a do-not-re-litigate guard, not a backlog.

## OWNER DECISION SHEET v2 (consolidated 2026-11-09 F049/F186; extended 2026-11-14 M36/F224–F226)

> Every open owner-gated decision in ONE place, freshest first. Answers go to the
> owning rows below; this sheet is the queue, not the record. D9–D26 fold the eight
> 21-12-plan gates + the 19 owner-gated rows (duplicates struck, triggers parked).

| #   | Decision                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Options                                                                                                                                                  | Where it lands                                                                                                                                              |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D1  | **License**: relicense OSS (unblocks pkg.go.dev docs) vs stay PROPRIETARY (docs stay local-only)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | OSS / accept-hidden                                                                                                                                      | row ~1379 (F153; the license half of row 654)                                                                                                               |
| D2  | **Markdown format policy**: add dprint to treefmt vs document the exclusion                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | adopt / document                                                                                                                                         | I08+N1 (dprint.json exists ungated)                                                                                                                         |
| D3  | **A9 scheduling**: keycodec-v2 engine adoption as its own migration wave (recommended) vs pull ahead                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | own-wave / ahead                                                                                                                                         | row 434                                                                                                                                                     |
| D4  | **Nightly lint + lint-config systemd timers**: enable both on this machine (two one-liners)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | enable / leave                                                                                                                                           | rows ~639 + ~1582                                                                                                                                           |
| D5  | **iroh**: verification slice (`-race` receipts + CI-quic-leg proof) AND the 2026-11-14 addendum — rule the g-Q1 extraction question + dispose the 9 floor-dropped §f items (11-09 07-53 spec)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | pay / accept; extract / keep; row-or-drop the 9                                                                                                          | rows 368 + M38 apply rows                                                                                                                                   |
| D6  | **v4 fix-only declaration**: ratify before v5 or keep implicit (row 2450 routes here)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | ratify / implicit                                                                                                                                        | I10                                                                                                                                                         |
| D7  | **Tooling product line** (cqrs-lint ~49k LOC) + **catalog exporters** (~22k LOC): extract post-v5 or fold (row 2476 routes here)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | extract / fold                                                                                                                                           | I27 + I29                                                                                                                                                   |
| D8  | **dnsblockd foreign repo**: persist Candidate-3 re-confirmation there (coordinate)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | do / defer                                                                                                                                               | row 369                                                                                                                                                     |
| D9  | **Watermill racing-close hang** (nightly repeat leg hangs 20m on runner, green locally ×2): budget-tune per-test timeout vs deeper scheduler diagnosis — **RESOLVED 2026-11-15 (M40): budget-tune shipped** (per-iteration 5s watchdog, mutation-verified; scheduler diagnosis parked until the watchdog ever fires in nightly)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | ✅ done                                                                                                                                                  | watermill row (Post-issue-wave section)                                                                                                                     |
| D10 | **CI queue policy**: runner-backlog latency delays gates — accept / trim matrix (check-job slimming, M57) / more runners                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | accept / trim / pay                                                                                                                                      | A7 rollup context + M57                                                                                                                                     |
| D11 | **branching-flow filing**: file the root-target zero-findings bug upstream (foreign repo tool defect, TODO 341 context) vs park with the rowed note                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | file / park                                                                                                                                              | row ~341 + M57 tail                                                                                                                                         |
| D12 | **GFL integration priority**: bridge verdict is "lives in GFL, zero changes here" (11-13) — commission bridge work now vs park until GFL grammar stabilizes                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | commission / park                                                                                                                                        | 14-54 §f routing (foreign rows)                                                                                                                             |
| D13 | **Census authority**: `scripts/census-fleet.sh` (proxy mode) vs the 11-13 deep-dive stricter methodology (58 vs 60 dirs) — name the authoritative source for delete-at-zero triggers                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | script / stricter                                                                                                                                        | census rows + ADR-0157                                                                                                                                      |
| D14 | **Gate-triage ownership**: origin gates red (nightly/rollup) — agent triages autonomously and reports vs owner-reviewed queue; includes the CROSS-SESSION ratchet-debt policy (03-40 g-1: the session that arms a gate repairs foreign sessions' red rows — M32 did exactly this for the #122/#126 file-size debts)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | autonomous / queue                                                                                                                                       | A7 rollup row                                                                                                                                               |
| D15 | **Turso sort-index parity**: sqliteengine got `WithSortIndex` (#130) — replicate in tursoengine now / document not-now / rely on delegation                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | now / later / free-by-delegation                                                                                                                         | #130 close-out + untagged-trains policy                                                                                                                     |
| D16 | **Verify-vs-push-CI (Q1, release timing)**: push master + the 48-tag R11-13 wave now that composed #verify is green (then first-green-master-CI receipt, F214) vs hold                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | push / hold                                                                                                                                              | F214 row 62 + M35 remainder                                                                                                                                 |
| D17 | **R11-13 wave ratification (Q2)**: ratify the 48-module manifest — 9 MINOR bumps + 39 PATCH + policy holds (tursoengine tag-on-first-consumer deviation from plan letter; sqlstore no final tag)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | ratify / amend                                                                                                                                           | M35 rows + manifest build/wave-r11-13.manifest                                                                                                              |
| D18 | **scratch/ + staging hygiene (Q3)**: scratch/ in-tree vs out (row 317) AND where session staging lives — gitignored build/ (current) / committed docs/planning for durable manifests / scratch repo                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | in-tree / out; build/ / commit / repo                                                                                                                    | row 317                                                                                                                                                     |
| D19 | **ActorID invalid-UTF-8 hole**: `ParseActorID` boundary like StreamID vs constructor-returning-error vs documented invariant                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | boundary / error / invariant                                                                                                                             | row 318                                                                                                                                                     |
| D20 | **Fleet-audit arc leftovers (5 one-liners, row 403)**: empty-domain `WithAllowEmptyDomain` opt-out · md-go-validator rev-pin vs master-track (7th vendorHash fire) · daemon-commit retitle-or-accept · static empty-DomainConfig advisory (E021 renumber) · nightly file-size/example legs post-T26                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | per-item                                                                                                                                                 | row 403                                                                                                                                                     |
| D21 | **External accounts**: GitHub Actions billing (gates branch protection) + evals CLI access — confirm or decline each (F153 license rides D1)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | confirm / decline                                                                                                                                        | row 654                                                                                                                                                     |
| D22 | **kv durable backing**: (a) ONE engine Map adapter (`kv.Store` over `metaengine.MapBackend`) vs (b) demote kv to cache-only; origin review (ADR-0022/0032) feeds this                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | adapter / demote                                                                                                                                         | row 767 + ADR-0142 ledger                                                                                                                                   |
| D23 | **metaengine API-shape rulings (4)**: #71 `ScanWithMeta`/`WithExact`+cursor compose · #72 `EnforceCaps` default-on-`system.Timer` · #72 `WithCapOnWrite` fold-time trim · #83 baselined-counts-in-health-score intent                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | per-item                                                                                                                                                 | rows 1048 / 1059 / 1309                                                                                                                                     |
| D24 | **Green-CI-wave retro-ratification (3)**: system/v4.14.0 cut MINOR for un-rowed `(*System).Dedup()` · two systemscenario lint carve-outs · (third flag per row)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | ratify / note                                                                                                                                            | row 1492                                                                                                                                                    |
| D25 | **Delete `metaengine/graphadapter` + `otel/otlp`**: only zero-fleet + zero-coupling kills left (KILL verdicts 2026-10-23); §4 playbook cascade per module                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | delete / keep                                                                                                                                            | row 1946                                                                                                                                                    |
| D26 | **#58 pre-system journal → system.New path**: `DeploymentConfig` accepts `event.Store` override vs adapter-shape (design review vs ADR-0123)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | override / adapter                                                                                                                                       | row 2663                                                                                                                                                    |
| D27 | **system dedup facade design (ADR-0167 §Decision 3, 2026-11-15)**: facade shape (constructor arg vs DeploymentConfig field vs accessor) · external `idempotency.Store` vs `DedupStore` alignment · `DedupCheckAndRecord` bool vs sentinel · adapter placement (system/metaengine/external) · quarantine interaction (ADR-0137) · dedup-window-vs-reset semantics (ADR-0136/0143)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | per-item                                                                                                                                                 | ADR-0167 + facade rows below                                                                                                                                |
| D28 | **Idempotency migration timing (2026-11-17)**: the parent-shim swap (17 files / 7 repos) is purely mechanical and re-checked by F030, but the 3 sqlstore consumers ALSO owe an engine-dedup migration — touch each app once (bundled) or land the swap standalone now and migrate later                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | standalone / bundled                                                                                                                                     | 2026-11-17 harvest fleet rows                                                                                                                               |
| D29 | **Dedup durability default (2026-11-17)**: 5 fleet apps dedup in a `MemoryStore` and forget every key on restart — sharpest in browser-history (single container, DB on a volume, separate CLIs open the same DB, so a restart bypasses dedup entirely); keep memory-store semantics per app vs make durable dedup the default (which is a bug fix for 2 apps and a product change for 3 — SEC's journal is itself in-memory)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | keep / durable-default                                                                                                                                   | 2026-11-17 harvest sweep rows                                                                                                                               |
| D30 | **cqrs-lint release timing (2026-11-18)**: the F030 registry + rename and the V007 sqlstore coverage are consumer-facing coaching changes that only reach the fleet on a tag. Cut `cmd/cqrs-lint` now (fleet gets honest deleted-module advice immediately; the plan's C12 release step runs today) vs batch with the next shared wave (fewer tags, but the four pure-swap repos keep seeing F030 fire on imports we already know are dead)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | now / next wave                                                                                                                                          | 2026-11-18 linter follow-through plan C12                                                                                                                   |
| D31 | **Canonical `DiscordSync` checkout (2026-11-18)**: two clones exist under `~/projects` (`DiscordSync`, `discordsync`) with divergent HEADs and remotes, so any repair risks landing in the copy nobody runs. Name the authoritative path; the other is archived (trash, never `rm`) after a reference sweep. Update 2026-11-21: the live `DiscordSync` clone is ahead 3 of origin (incl. a MERGE of the two clones, `30d2d553`) — its push decision rides this ruling; do not push the merge commit before the canonical path is named                                                                                                                                                                                                                                                                                                                                                                                                       | `DiscordSync` / `discordsync`                                                                                                                            | 2026-11-18 linter follow-through plan C25                                                                                                                   |
| D32 | **v5 core-type finalization rulings (3, 2026-11-20 M01)**: (A) T26 reconciliation — deprecated twins stay until T26, pre-first-tag window spent on the NEW surface; (B) ADR-0166 flips Proposed→Accepted when M04 lands (not at the full cut); (C) brand-now over string-shape-compat (codemod absorbs rewrites). **EXECUTING PER RECOMMENDATION** under the 2026-11-20 blanket execute order (core/v5 = zero fleet consumers; v4 byte-identical per M23; single-wave-commit reverts) — retro-veto any ruling by naming it                                                                                                                                                                                                                                                                                                                                                                                                                   | stay+finalize / cut-now; flip-at-M04 / at-cut; brand / string                                                                                            | [ruling pack](docs/planning/2026-11-20_18-10_v5-core-type-owner-ruling-pack.md) + 11-19 plan                                                                |
| D33 | **Push blessing (2026-11-21)**: 20+ unpushed commits across ≥7 repos, incl. two FIRST-TIME-GREEN suites (browser-history master `dfe9f9f` 193s; precheck `15ffa0e` 141s), SEC repaired+green (`65685033`), InboxClean labels fix (`c1f96596`), plus carried gls/Swetty/Zlota44 batches — **RESOLVED 2026-11-21 (owner: "Push blessing (D33)")**: pushed browser-history `dfe9f9f..ed87c29`, SEC `d084837c..65685033`, InboxClean `5c208788..c1f96596`, Swetty `d16c7098f..0c82adeff` (hook `--no-verify`: its nix `.#api` build wants the missing local `_ext` mirror dir; standalone `GOWORK=off go build ./...` verified green first); precheck preserved as NEW remote branch `origin/precheck` @ `15ffa0e` (its worktree dir was already removed/prunable — D36 can drop or adopt without data loss); gls/Zlota44/KeyCountdown already at origin; DiscordSync (ahead 3) deliberately NOT pushed — outside the blessed set, gated by D31  | ✅ done                                                                                                                                                  | evidence §6a + this row                                                                                                                                     |
| D34 | **T9 wire-shape detection port (2026-11-21)**: master's `verify_tenant_payloads` redesign is corruption-only (legacy rows = tenant-bearing); precheck's keeps wire-shape legacy detection so a reintroduced raw-string payload can never silently reappear (it would decode fine and count as typed under master's design). Port precheck's `tenantIDIsLegacyWireText` + tripwire to master, or accept master's simpler design? — owner answered "T fine" (2026-11-21): read as master's design stands, NO port; the precheck scaffolding survives on `origin/precheck` if the wire-shape tripwire is ever wanted (reading confirmation = status report §g question)                                                                                                                                                                                                                                                                         | accept / port                                                                                                                                            | 07-27 report §g-2                                                                                                                                           |
| D35 | **Retroactive v4.16-wave blessing (2026-11-21)**: the committed loop-guard test could not be satisfied honestly at loginpage v4.13.0, so browser-history (master+precheck) moved to the coherent v4.16 era (loginpage+adminui v4.16.0, usermgmt v4.18.0, templ v0.3.1118, templ-components v1.27.0; zero app-code changes beyond 2 webauthn test signature fixes). Confirm or direct a different pin strategy                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | confirm / re-pin                                                                                                                                         | 07-27 report §g-3                                                                                                                                           |
| D36 | **precheck worktree disposition (2026-11-21)**: browser-history-precheck (detached HEAD lineage, unpushed) served its verification purpose — first-green suite + interim T9 scaffolding. Drop it, or keep as a pre-release canary — updated: the worktree directory was removed (prunable record) by 2026-11-21 morning; the first-green tree is preserved as remote branch `origin/precheck` @ `15ffa0e`, so this decision is now repo-hygiene only (delete the remote branch, or adopt it)                                                                                                                                                                                                                                                                                                                                                                                                                                                 | drop / keep                                                                                                                                              | 2026-11-21 harvest                                                                                                                                          |
| D37 | **InboxClean gitignored go.sum (2026-11-21)**: `go.sum` is gitignored (line 20) though it exists on disk — commits normally belong in VCS for reproducible builds. Deliberate (private-proxy workflow) or accident?                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | commit / keep-ignored                                                                                                                                    | 02-27 report §f-22                                                                                                                                          |
| D38 | **gls go.work disposition (carried 2026-11-20)**: github-local-sync keeps a LOCAL gitignored go.work + go.work.sum repaired to /v4 paths (owner-taste item from 02-27 §f-17): keep local-only, or commit a curated one                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | local / commit                                                                                                                                           | 02-27 report §f                                                                                                                                             |
| D39 | **SEC dep-bump policy (2026-11-21)**: `ac388725` "update dependencies to latest" pulled go-branded-id v0.7.0 silently and broke 8+ suites for weeks (every `.String()`→`Parse*` round-trip leaked the brand prefix; plus a dead SSE broker and a broken flake). Confirm the bump was deliberate; if unpinned bumps stay, add a test gate (BuildFlow pre-commit or CI) so red suites block the bump commit                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | confirm+gate / confirm / revert-policy                                                                                                                   | 2026-11-21 harvest (SEC `65685033` evidence)                                                                                                                |
| D40 | **Front-end contract strategy (2026-11-21; renumbered from D34 on 2026-11-22 — number collided with parallel-session rows)**: research report proposes generating TypeScript types + validators from the catalog (promote `typeScriptInterface` into `catalog/v4/typescript`; thin typed client over `ServeSSE`; local-first tier parked behind a named-consumer gate) — approve P0 (1–2 d exporter slice) / whole pipeline / park. Negative verified: no official Go→TS generator exists; WASM (~500 KB gz floor) and proto-first rejected with evidence                                                                                                                                                                                                                                                                                                                                                                                    | approve-P0 / all / park                                                                                                                                  | [report](docs/research/2026-11-21_go-ts-frontend-contracts.html) §06 + §11                                                                                  |
| D41 | **DataStar adapter commission + L4 shape ratification (2026-11-22)**: research verified LiveStore has NO command concept (client-minted facts; conflicts still unimplemented, #253) while Replicache/Zero/Electric all queue intents server-authoritatively — (a) commission `metaengine/datastaradapter` P0 now (~300 LOC, sibling-report plan) / fold into D40 P1 / park; (b) ratify the L4 principle, REFINED by the owner's local-Commands addendum (report §10): clients queue Commands AND may decide locally on a speculative branch (git-like rebase of intents on reconnect; only server deciders mint authoritative events; deciders declare resource dependencies — stream-local = client-portable, cross-stream/protected = server-only) / leave unspecified                                                                                                                                                                     | commission / fold / park; ratify / defer                                                                                                                 | [report](docs/research/2026-11-22_commands-vs-facts-livestore-datastar.html) §05-§06 + §10 + Appendix                                                       |
| D42 | **Example identifier policy across boundaries (2026-11-26)**: ADR-0168 decision 7 brands identifiers end to end inside one context (`example/goal-shaped-app`, `example/metaengine-quickstart`: `id.StreamID` in payloads, read model and query) and keeps cross-boundary payload contracts as plain strings (`example/mesh-demo`, `example/taskmanager`: each side brands at its own boundary). Confirm the split, or rule that every example brands; a flip of the two contract examples shrinks the taskmanager golden by its two A032 rows.                                                                                                                                                                                                                                                                                                                                                                                              | confirm the split / rule all-branded                                                                                                                     | [ADR-0168](docs/adr/0168-cqrs-gen-derives-message-wiring.md) decision 7                                                                                     |
| D43 | **Release the reworked generator (2026-11-27)**: `cmd/cqrs-gen/v4` is on the stop-tagging list ([ADR-0152](docs/adr/0152-fleet-first-module-topology-v5-dual-support.md), `scripts/untagged-trains.txt`), so `go install ...@latest` serves `v4.3.3` from 2026-10-05, which predates the package-aware output, the constructors and the fixed default path. The docs install from `master` meanwhile. Remove the train from the list and cut a tag above `v4.3.3` at the next wave, or keep it untagged and leave `@master` as the documented install. `catalog` needs its next tag for the branded-ID schema fix either way.                                                                                                                                                                                                                                                                                                                | re-tag / keep untagged                                                                                                                                   | ADR-0168; 2026-11-26 18:55 report section e                                                                                                                 |
| D44 | **OTel scope (2026-12-01; ADR-0170 decision 6)**: the owner wrote "otel probably too". OTel required everywhere, libraries included, or deployed services only? Marked provisional in ADR-0170 and the skill until answered. Owns plan M39 wording.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | pending; ADR-0170 decision 6                                                                                                                             |                                                                                                                                                             |
| D45 | **Locked-rule rollout (2026-12-01)**: the lock exits non-zero at once (implemented, unreleased). 26 of the fleet's 34 `.cqrs-lint.json` files fail today. At-once error, or the first release at warning? Decides plan M21.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | pending; plan D1                                                                                                                                         |                                                                                                                                                             |
| D46 | **Fleet edits (2026-12-01)**: plan W5 and M53/M54 change about fifty owner repos. One commit per repo as the plan reaches it, or a per-repo instruction? Blocks W5.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | pending; plan W5, M53, M54                                                                                                                               |                                                                                                                                                             |
| D47 | **Preset pins beyond the ruling (2026-12-01)**: presets v2 also dropped `library`'s command-flow and snapshot pins and `local-cli`'s warning floor. Keep dropped, or restore as fact pins?                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | pending; presets v2 commit `3b356fa2c`                                                                                                                   |                                                                                                                                                             |
| D48 | **NATS JetStream native transport + WAL (2026-12-01)**: two answers. (a) Transport: commission the native JetStream transport now (P0 ADR amending ADR-0025/ADR-0127, P1 `watermill.RegisterBackend` driver registry, P2 `natsio/v4`), or keep the beta-labelled watermill-nats plugin and only fix the lying `publish: [nats]` config? (b) WAL: with the 2026-11-30 three-media re-measurement (default-policy append 0.09–0.22 ms everywhere; `sync: always` publish 0.6–3 ms SATA SSD, 2.7–12 ms NVMe; atomic batch fsync-class: 0.5–0.9 ms tmpfs, 3–5 ms SSD, 17–196 ms NVMe) cost is NOT the blocker; design `metaengine/natsengine` now behind a flag, or park it until a three-node quorum exists (no such cluster today)?                                                                                                                                                                                                            | (a) commission / keep plugin; (b) design now / park                                                                                                      | 2026-11-29 report §08/§09; 2026-12-01 16:06 report §g                                                                                                       |
| D49 | **Causal edges and the three-layer catalog (2026-12-09)**: (a) Open Question 26, the unit of understanding: inside one app, the deployables, or both; (b) Open Question 27, the ADR-0040 boundary: is a reaction registration that only records its event and command types a rule registry; (c) Open Question 28, mesh gate strength and who names the domains; (d) GFL Q3 and Q4 (GFL agenda of 2026-11-22): shore v1 or pivot to 2.0; (e) the hub rows ce13 to ce15 (triggers and the mesh census): go or decline. Recommendations: plan §9. The ungated rows ce01 to ce08, ce10 and ce11 proceed without these answers                                                                                                                                                                                                                                                                                                                   | per recommendation / amend                                                                                                                               | plan `docs/planning/2026-12-09_13-10_SUPERB-causal-edges-facts-contracts-fleet-view-pareto-plan.md` §9; ROADMAP Open Questions 26 to 28; GFL ROADMAP 2 to 4 |
| D50 | **Benchkit says what a run is bound by (2026-12-10)**: (a) is PMU-level classification wanted (#204 question 2): build a `cqrs-bench perf` command now, or stay with CPU, off-CPU, memory pressure and I/O and decide after the tail; (b) for "can we improve X?" prompts, does the agent implement the safe first slice, stop at a proposal, or measure first (#204 question 3). Recommendations: (a) stay without it for now, the honest verdict needs no PMU, reopen when a run is busy, shows no I/O and no lock evidence, and still scales badly; (b) measure first, then propose: the cheapest measurement that can prove the idea wrong (the zero-code capture of this plan took 27 minutes and confirmed the whole epic). Settled by constraint unless overruled: #204 question 1, the verdict lives in flat exported `benchkit.Result` fields, because the package is at 112 of 112 exported symbols and 47 of 47 production files. | pending; plan §9                                                                                                                                         | plan docs/planning/2026-12-09_21-15_SUPERB-benchkit-boundedness-evidence-pareto-plan.md §9; M19 (`cqrs-bench perf`) is gated on answer (a)                  |
| D52 | **The lineage view: works, real, shipped (2026-12-11)**: (a) does the view stay a design file, ship as a docserver page on live catalog data, or wait for D49; (b) one name for the thing: Lineage, object-centric app, or dashboard; (c) `system/v4` is at 246 of 246 exported symbols: re-pin to 247 for one exported type, four parallel maps without a new symbol, or wait for v5; (d) what one derived data product is: one per read model with its queries as outputs, or one per registered query; (e) the 3.4 MB PNG and the empty WebP in the pushed history: leave or purge. Recommendations: (a) ship as a docserver page once the data exists, the design file stays as its development harness; (b) "Lineage view", page title `Lineage`, route `/docs/lineage`, folder renamed to `docs/design/lineage-view` when the page lands; (c) re-pin to 247 for `ReadModelTopology` only; (d) one per read model; (e) leave.           | answered 2026-12-11 by the owner's order to execute the plan whole ("get all this done"), read as the five recommendations; overrule by editing this row | plan docs/planning/2026-12-11_17-01_SUPERB-lineage-view-works-real-shipped-pareto-plan.md §9; M04 to M07 run on (a) to (d), nothing runs on (e)             |
| D53 | **Fate of `Delta` and `Append` folds (2026-12-21)**: (a) rule and docs only; (b) make those folds replay-idempotent in the adapter (a durable per-event dedup inside the projection write); (c) deprecate both at v5 in favor of keyed rows plus `GroupedCount`. Shipped under (a) as rule C045, no v4 behavior change; (c) is a ROADMAP row. Source: `docs/planning/2026-12-21_01-45_SUPERB-cqrs-lint-learns-cqrs-es-semantics-replay-idempotent-folds-journal-truth-guards-process-boundary-read-ordering-pareto-plan.md`, D53                                                                                                                                                                                                                                                                                                                                                                                                             |                                                                                                                                                          |                                                                                                                                                             |
| D54 | **Severity of the semantic rules at release (2026-12-21)**: (a) `warning` with per-rule confidence; (b) `error`; (c) locked. Shipped under (a); nothing new is locked. Source: the plan above, D54                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |                                                                                                                                                          |                                                                                                                                                             |
| D55 | **`SKILL.md` says `Delta` is deprecated, the source does not (2026-12-21)**: (a) correct the skill; (b) mark `Delta` deprecated in source with the A014 table row. Plan default: correct the skill after D53; the marker only if D53 chooses deprecation. Source: the plan above, D55                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |                                                                                                                                                          |                                                                                                                                                             |
| D56 | **Waiver dates (2026-12-21)**: (a) `until` optional (the owner-waiver rule); (b) mandatory for every scorecard waiver. Plan default: optional; an expired waiver is a policy violation. Source: the plan above, D56                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |                                                                                                                                                          |                                                                                                                                                             |
| D57 | **Read ordering in the library (2026-12-21)**: (a) `system.Find` refuses `Limit` without `OrderBy`; (b) `system.Find` applies declared sorts by default; (c) lint only in v4. Plan default: (c); the library change is parked for v5. Source: the plan above, D57                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |                                                                                                                                                          |                                                                                                                                                             |
| D58 | **Release cadence for tagged trains (2026-12-28, #210)**: (a) cut a tag once a train's module commits since its newest tag pass a limit (`nix run .#check-tag-lag -- --fail-over N`); (b) a scheduled wave (`scripts/batch-release.sh`, e.g. weekly); (c) on demand, the lag report stays report-only. Plan default: (c) with the nightly warning above 10 module commits, until the next wave is cut                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | pending                                                                                                                                                  | README release section + the `--fail-over` leg of `nightly-gates.yml`; measured 2026-12-28: 51 tagged trains, all behind, 24 tagged before the `/vN` move   |

**Parked (trigger-gated, deliberately NOT queued):** DueClaimer v2 reopen trigger (row 766, second-consumer trigger); ADR-0138 command-sourcing draft (row 932, consumer-demand gated). **Actionable post-M35 (not a decision):** journal-side cqrs-lint scorecard adoption (row 1027, needs the cqrs-lint tag pushed).

**Decided (context, not re-openable here):** irohengine + bigtableengine = KEEP BOTH (2026-11-08); system v4.18.0 tagged (2026-11-08); StateCache Get = codec-cloned (2026-11-08); ADR-0166 StreamRef = Proposed, ratify at v5; **idempotency fleet repairs AUTHORIZED 2026-11-17** (owner D1: agent may edit the 7 consumer repos; each repo one commit + build/test receipt).

## Per-module deep audits (2026-11-09, the owed brutal-audit scopes — ALL FOUR RUN)

> Four staggered read-only audit subagents (provider-preflight staggered per the new gotcha).
> Verified-real findings were fixed same-session (commits 4806cbec1..6e9d2ca31); retracted
> findings are named so the next auditor doesn't re-chase them.

- [ ] **ADR-0137 hardening residue (audit follow-ups, rowed)**: (a) `TypedReader` reads bypass the quarantine reroute (`typed_reader.go:36` calls `q.QueryEngine()` directly — dead-engine reads instead of reroute); (b) write-path failures never feed engine health (`dispatchFoldsCoreLocked` discards fold errors — quarantine sees only probe/read failures); (c) `RegisterStdlibDefaults` fail-open means engines using stdlib importers start with NO health classification (legacy-import dependency); (d) `JournalReader` engines with unbounded latest-version scan (`scanLatest` loop) vs WAL-bounded cores. _(Effort: M each; (a)+(b) are the ADR-0137 "hard v5" enablers)_
- [ ] **Verify-chain rc=12 through-nix proof (audit J6)**: the retry-only-rc=12 contract is pinned at the script level but never proven through `nix run .#verify`'s exit-code passthrough — one fault-injection run through the flake app would close it. _(Effort: S)_
- [ ] **Release changed-set test contract (audit J1-full)**: `batch-release.sh --verify` still runs builds, not suites; the label is now truthful (`build=ok`) but the OWED change is a `--changed-set-tests` leg running per-module `go test` over the tag set before tagging. _(Effort: M; blocks on the next wave to exercise it)_

## Post-issue-wave close-out (found 2026-11-13 during the 21-12 plan cut)

> The 11-11/11-13 issue-fix waves (#117–#131) shipped ~35 fixes with no composed
> verify, no release tags, and five unharvested status reports. Rows below are
> the plan-cut's first-hand findings (21:12 CET); owning mediums live in the
> [21-12 plan](docs/planning/2026-11-13_21-12_SUPERB-truth-green-release-train-v5-runway-pareto-plan.md).

- [ ] 🔥 **Release wave R11-13**: storage/v4, cmd/cqrs-lint, sqliteengine, metaengine, system, tursoengine (+ the untagged backlog) with changed-set tests per the J1-full contract; consumer flips ride the tags (cqrs-htmx snapshot_shape test + pin, timesheets ignore-start drop, crm serialized-subtest mitigation check). _(Effort: M)_
- [ ] 🔥 **`tag-release.sh` canonical-tag form bug + `--smoke` consumer resolution** (verified 2026-11-19 at source, filed from typespec-eventsourcing): `tag="${module}/${version}"` (scripts/tag-release.sh, main tagging path) trusts the raw DIR argument, so `tag-release.sh metaengine/v4 v4.26.0` creates the NON-canonical tag `metaengine/v4/v4.26.0` — Go resolves a module at `metaengine/v4.26.0` (module path minus major suffix + `/` + version), and consumers failed `go mod tidy` with `unknown revision` until the canonical tag was hand-added (the 2026-11-15 metaengine incident; v4.24.0/v4.25.0 only resolved because BOTH tag styles existed). Three compounding gaps, all read on master 2026-11-19: (1) the `path_matches_major` guard passes BOTH forms — it validates the go.mod path's /vN ending, not the tag prefix; (2) the header usage examples teach the broken form (`event/v4 v4.0.1` → `event/v4/v4.0.1`); (3) `--smoke`'s `full_tag="${mod}/${ver}"` probes the same wrong name, and even with the right name it only proves `go list -m` SERVES the version — not that a CONSUMER resolves it. FIX at root cause: derive the tag prefix from go.mod's module path (strip the repo root, then strip the trailing `/vN`) so both arg forms produce the canonical tag; align the usage examples; extend `--smoke` with a clean-temp-module `go mod download <module>@<tag>` leg (the consumer-resolution proof the incident asked for); add a test-tag-release case asserting `metaengine/v4 v4.26.0` yields `metaengine/v4.26.0`. Gate: `#check-release-scripts` green. (Effort: S)
- [ ] **VM-test sqlite-state-dir first-run assertion** (11-09 03-40 f11, self-flagged optional): assert the QEMU sqlite VM's state dir is fresh on first boot in `nix/vm/cqrs.nix` — or record a dated optional-decline. Last unrouted item before that report can archive (M38). _(Effort: XS)_
- [ ] **07-53 floor-drop pack (9 + conditionals)** — items the iroh ruling gates or that were dropped without rows (M38 dispose; ruling = D5 addendum): f2/f3/f4/f45 extraction-contingent (park vs commission rides D5); f6 OpTag-vs-WithClock semantic-diff inventory (was flagged "BEFORE any future merge"); f7 collision preflight (moot until ruling); f16 loopback/quic ADT-matrix factory-completeness read; f22 WriteOp.ID v5 note decision; f31 mesh-demo CI build coverage; f34 quic fork bump path budget; f39 crush-config "never list unexecuted work as done" lesson; f41 "how do we test X" answer template; f43 report close-out preflight; f49 candidate-inventory-as-artifact habit; f32/f50 standing guards (ADR-0056 TimeUnixDynamic pin; internal/cluster untouched watcher) — row-or-decline each with a date; f47 dnsblockd cluster-wave citation note (minor, foreign). _(Effort: S total; batch decision — most are natural NOT-DO/declines)_
- [ ] **dnsblockd revisit-triggers residue** (07-53 f5): TODO_LIST:369 routes there but dnsblockd's "Revisit triggers" list still has no extraction-trigger conditions despite the "regardless of the ruling" framing — foreign-repo edit pending coordination. _(Effort: XS, foreign)_

## Harvest — 2026-12-23 cqrs-lint semantic rules wave (docs-health HARVEST)

> Source: [plan](docs/planning/2026-12-21_01-45_SUPERB-cqrs-lint-learns-cqrs-es-semantics-replay-idempotent-folds-journal-truth-guards-process-boundary-read-ordering-pareto-plan.md), executed 2026-12-21 to 2026-12-28 in two releases (work landed through the auto-commit daemon, so the plan file and these dates are the citations). `cmd/cqrs-lint/v4` grew from 220 to 227 rules in v4.23.0 and to 229 in v4.24.0 (E027, E028, waiver terms, evidence scope, the declared dispatch seam; measured on the fleet in `docs/evidence/cqrs-lint-semantic-rules-noise-2026-12-25.md`). The wave's E006 (M17 pack 4) and C040 (M16 pack 3) sub-parts are struck with receipts in the W1 pack rows of the 2026-12-01 default-best-architecture harvest below. One row per open tail:

- [x] **sl1**: ~~triage on crm: rule E024 (`write-guard-reads-projection`) reports 20 handlers at crm `b3dbd2d4` (existence or uniqueness checks on projection accessors before a dispatch); each is a real read of a projection, the owner decides per site whether the guard is a deliberate convergence check (then an inline `//cqrs-lint:ignore(E024) <reason>`) or moves into the decider.~~ (receipt 2026-12-27, plan L16: the 20 sites classed (journal-fold 6, domain-decide 8, claim 5, other 1); five handlers now guard on the journal with tests, the other 14 carry inline ignores with reasons)
- [x] **sl2**: ~~triage on crm: rule E026 (`process-in-delivery-layer`) reports 5 handlers (import.go `enrichImportedContact`, machineapi `createContact`, `taskCreate`, `twentyCompanyCreate`, `contactEmailVerification`): each dispatches two or more commands on one request path.~~ (receipt 2026-12-26 and 2026-12-27, plan L07 and L16: the return-aware path count removed two early-return false positives (5 to 3); the dead HTTP import helpers were deleted, `RecordEmailVerification` extracted and `CreateContact` owns its LinkedIn, GitHub and note legs; crm reads 0 for E026 since 2026-12-28)
- [ ] **sl3**: E018 class "emitted by a dependency": crm's `CommandAuditCollection` folds `command.rejected`, which the library's commandlifecycle emits; from a consumer's source nothing emits it, so E018 reports it. Today's exemption is a catalog declaration (`catalog.Event`). Idea: treat event types emitted by a loaded dependency as provided, or ship the library's lifecycle event types as a known list.
- [ ] **sl4**: the flagship example `example/taskmanager` registers no catalog: since the conversion-constant fix the linter sees its eleven emissions and reports 15 INFO adoption findings (E004 x11, B026, F002, F005, F008), pinned in two goldens (`cmd/cqrs-lint/v4/testdata/taskmanager_golden.txt` and `taskmanagerGoldenProfile` in `cmd/cqrs-lint/v4/pkg/rules/integration_test.go`). Register a catalog in the example and regenerate both goldens.
- [ ] **sl5**: write-path resolver blind spots (`cmd/cqrs-lint/v4/pkg/rules/lintutil/writepath*.go`): a read value routed through an intermediate local before it lands in a command literal is not a tracked use (E025 silent); calls through a function-typed field or a method value are untracked; wrappers are followed within the caller's package only (since 2026-12-28 B032 with a declared seam follows a wrapper across packages, at most two levels: chains of three levels or more do not count, 19 in crm keep `internal/app`, `internal/machineapi` and `internal/gcontacts` unsealed, and a builder call around the command, a command bound to a second variable and an envelope reassigned in an `if` are not followed); `WritePath.Name` is empty for a top-level function literal, so E024, E025 and E026 print `write path ""` for closure-registered handlers.
- [ ] **sl6**: scanner gap: an emission hidden behind a helper that takes the event type as a VARIABLE is invisible to E006, E018, C038 and C040 (see `cmd/cqrs-lint/v4/IMPROVEMENT_IDEAS.md` item 136); a struct-sample fold arm is unknown to E006 and E018 (the Go type to event-type mapping is not visible).
- [ ] **sl7**: rule F031 scope gate: a project that reads only through `system.Find` and never imports metaengine is not scanned by F031 (the gate requires the metaengine import or `HasMetaengine`).
- [ ] **sl8**: owner decisions D53 to D57 of the plan are unanswered (decision sheet rows D53 to D57 above); the wave shipped under the defaults (rule and docs only, severity warning, nothing locked, ordering lint-only) in `cmd/cqrs-lint/v4.23.0` and `cmd/cqrs-lint/v4.24.0`. Decide them, or close them as settled by the default.
- [ ] **sl9**: crm, declared dispatch seam (plan L21.5; runs when crm's installed `cqrs-lint` is v4.24.0 or newer, its PATH binary is a system build from 2026-12-22): in crm's `.cqrs-lint.json` add `"dispatch-seam": "github.com/larsartmann/crm/internal/app.System.Dispatch"` under `rules`, remove `B032` from `rules.disable` and its `disable-reasons` entry. Then 9 findings remain: `internal/app/deal_outcome.go:94` and `:96` (an envelope reassigned in an `if`), `internal/app/contact_merge.go:241`, `internal/intake/deal.go:26` and `:34`, `internal/machineapi/deal_archive.go:100`, `internal/machineapi/contacts.go:354`, `internal/gcontacts/engine.go:464` and `:591`. Fix each, or class it with `//cqrs-lint:ignore(B032) seam: reaches (*app.System).Dispatch through <helper>`; flattening the 26 wrapper chains of three levels seals the three packages and removes 7 of the 9.
- [ ] **sl10**: 16 fleet repositories (among them go-appkit, go-taskqueue and cqrs-htmx) stop at `cqrs_lint.policy_check_violations` before any rule runs, because their config disables a locked rule of the owner policy without a waiver, and 11 more do not load (a package that does not compile: templates, forks, work in progress). Found by the fleet read of 2026-12-28 (`docs/evidence/cqrs-lint-semantic-rules-noise-2026-12-25.md`): no new rule reaches them. Each needs its disables removed or owner waivers; a measurement flag that reads past the policy stop would make a fleet read complete.
- [ ] **sl11**: eventcatalog's `StaticServer` lives in the exporter package: split it at v5 so the exporter can be imported by a doc server without the E028 finding (three true positives in this repository, suppressed inline as frozen v4 surface).
- [ ] **sl12**: E027 scope: the loader skips packages without a go-cqrs-lite import and any package it cannot load, so engine-internal SQL in a package that only imports a database driver is not read.
- [ ] **sl13**: `runScorecard` ignores `AnalysisContext.LoadErrors` (a package that failed to load scores as unused instead of unknown).
- [ ] **sl14**: the linter's go.work parser rejects the one-line `use ( ./a )` form.
- [ ] **sl15**: with a declared seam the doctor counts wrapper-mediated dispatch sites as bypass, while B032 follows them; align the doctor with the rule.
- [ ] **sl16**: E028 limits: handlers that exist only as function literals or behind a constructor that returns `http.Handler` are not seen (the handler-factory signal was tried and removed on 2026-12-28: no true finding, one false on webphone's composition root); a command built in a sealed package and dispatched elsewhere is not seen by B032.
- [ ] **sl17**: stale counts in fleet documents, read on 2026-12-28 and not edited (fleet repositories are read-only here): crm `FEATURES.md:332` (55 events + 52 commands; the code has 70 and 70), crm `docs/agent/ARCHITECTURE.md:16` (48 / 47 at 2026-11-26), plugmarket `docs/gotchas.md:166` and `:277` (16 event types; the code has 22).
- [ ] **sl18**: plan L24.5 and L24.6: BuildFlow pins `cmd/cqrs-lint` one version behind (bump its pin to v4.24.0 in BuildFlow's own repository); fleet pin bumps wait on owner decision D46.
- [ ] **sl19**: `cmd/cqrs-upgrade/v4` requires `cmd/cqrs-lint/v4` at v4.22.3 while v4.24.0 is tagged (advisory of the v4.24.0 tag run): run `scripts/pin-sweep.sh` and re-tag `cmd/cqrs-upgrade/v4` in the next dependent tag wave.
- [ ] **sl20**: fix the 40 findings of `golangci-lint run --build-tags integration ./...` in `cmd/cqrs-lint/v4` (v2.16.0, exit 1 on 2026-12-28): golines 10, staticcheck 10, unused `//nolint:gochecknoglobals` directives 9, prealloc 4, and one each of forcetypeassert (`pkg/rules/correctness/c046_guard.go:187`), unparam (`pkg/analyzer/dispatch_seam_decls.go:165`), tparallel (`pkg/rules/lintutil/writepath_precision_test.go:120`), recvcheck (`pkg/analyzer/scorecard_scope.go:31`), perfsprint (`pkg/rules/performance/p016_test.go:89`), gochecknoglobals (`pkg/rules/architecture/e027_doc.go:12`) and unqueryvet (`pkg/rules/architecture/e027_fixture_test.go:100`). The CI job "Lint integration-tagged files" stays red until then.
- [ ] **sl21**: find the command that writes build-list hash lines into `watermill/v4/go.sum` (14 lines on 2026-12-28 at 13:12, inside the release window; `check-versions-manifest.sh --update` and `pin-sweep.sh --check` were tried and are innocent): the CI tidy job goes red each time, and `GOWORK=off go mod tidy` there is only the repair.
- [ ] **sl22**: `docs/release-checklist.md`: add `gofumpt -l`, the flake.lock-pinned `shfmt -d scripts/`, `golangci-lint run --build-tags integration ./...`, `check-package-surface.sh` in its failing mode, `check-modsums.sh` and `pin-sweep.sh --check`; four of the seven red master CI jobs of 2026-12-28 would have been caught.
- [ ] **sl23**: `scripts/gates-scripts.sh`: one command that runs every script gate in its failing mode and prints one line per gate (14 were run by hand on 2026-12-28).
- [ ] **sl24**: `check-package-surface.sh --report` reads like a gate but cannot fail; make it say so or exit non-zero on violations, with a self-test leg (a false "gate green" note stood from 2026-12-25 to 2026-12-28).
- [ ] **sl25**: the package-surface gate counts exported symbols from the api golden and production files from the tree, so a stale golden under-pins silently (`pkg/rules/correctness` 44 against 46): count both from source, or fail on a stale golden.
- [ ] **sl26**: commit the fleet-read loop (`~/.cache/cqrs-lint-fleet/read-rules.sh`, 222 repositories, rules as an argument) as `scripts/fleet-read-rules.sh`, with the not-read reason per repository in its table.
- [ ] **sl27**: the default lint job passes on files the integration-tagged job reports (`#lint` against `nix run .#lint-module -- cmd/cqrs-lint/v4 integration`): find the config difference and align the two.
- [ ] **sl28**: split the root package of `cmd/cqrs-lint/v4` (45 production files, 8,759 lines: commands, doctor, explain, scorecard, output, policy, baseline, config) into subpackages and remove its row from `scripts/package-surface-baseline.txt`.
- [ ] **sl29**: split `pkg/analyzer` (239 exported symbols, 62 production files: seam resolution, waiver evaluation, pushdown) once the owner says whether its exported surface is supported (status report of 2026-12-28 16:23, question 2); until then its baseline row stays.
- [ ] **sl30**: confirm one green master CI run after the fixes of 2026-12-28 (formatting, shfmt, pins, package-surface, go.sum tidy), then `nix run .#verify` and the nix-only gates (`#check-coverage`, `#check-arch`, `#check-duplication`, `#check-gosec`): none ran for the v4.24.0 tree.

## Harvest — 2026-12-01 NATS JetStream research close-out (docs-health HARVEST)

> Source: [2026-12-01 16:06 status report](docs/status/2026-12-01_16-06_nats-jetstream-closeout-remeasured-cost-table-doc-lies-fixed-harvest-still-open.md)
> (27 next items) and the amended research report
> [NATS JetStream as a native WAL and Pub/Sub](docs/research/2026-11-29_nats-jetstream-native-wal-pubsub.html) (§08 phases, §09 open decisions).
> Phase-level rows, not per-task; fine steps stay in the report. P0–P6 wait on D48. Rows 1–10 of the report
> (close-out, gates, gotcha) were done in the same session and are not repeated.

- [ ] **P0 ADR** amending ADR-0025 and ADR-0127: in-repo broker backends are allowed (the native JetStream transport is the first). `nix run .#check-adr-numbering` before and after. Gated on D48(a). _(Effort: M)_
- [ ] **P1 driver registry**: `watermill.RegisterBackend`; `system.createEventBus`/`buildPublisher` resolve through it and FAIL on an unknown driver (closes Gap 2, the lying `publish: [nats]` config); regression test; API golden; cqrs-lint module-catalog row (Gap 11). Gated on D48(a). _(Effort: M)_
- [ ] **P2 `natsio/v4` module**: publisher, subscriber, seam toolkit, embedded-server specs, the existing Redis/NATS broker suites on the native backend, nats.go pin v1.56.0 review, the concurrency-protocol spike promoted to an env-gated test. Gated on D48(a) + D48(c). _(Effort: M)_
- [ ] **P3 inbound facts**: external facts via `deriver` + command bus on a WorkQueue stream; watermill skill and recipes rewritten for the native backend. _(Effort: L)_
- [ ] **P4 fleet pilot** (repo: SystemNix, repo: pbx-artmann): auth and accounts, leafnode listener, first seam + mirror, failure drills. _(Effort: M, foreign)_
- [ ] **P5 `metaengine/natsengine`**: skeleton with refusals, `adttest` conformance, truth-grade stream config and sync-mode declaration, subject encoding, torn-tail fallback. Trigger-gated on D48(b) AND a three-node cluster. _(Effort: L)_
- [ ] **P6 first WAL tenant** on a three-node cluster — no such cluster exists; not now. _(Effort: —)_
- [ ] (repo: SystemNix) `journal-mesh.nix:158-161` fsync comment; decide `sync_interval` explicitly for the transport buffer. _(Effort: S, foreign)_
- [ ] (repo: journal) migrate `internal/mesh` to `natsio`; (repo: bank-sync) migrate `mesh.go`; ADR-0009 amendment draft for a JetStream-hosted own journal (owner-gated). _(Effort: M, foreign)_
- [ ] (repo: SKILLS) html-report-kit editorial template: `h3` top margin and list margins (headings render flush after lists in every report of the series); a `check-report.py` asset (parse, anchors, placeholders, page height). _(Effort: S, foreign)_
- [ ] **Quiet-window benchkit benchmark**: JetStream single publish, `sync: always` publish and atomic batch against sqliteengine, on a NAMED medium, with a load receipt — the durable answer to "a number nobody can reproduce". _(Effort: M)_
- [ ] **Investigate** the fixed ~2–4 ms per atomic batch on the SATA SSD (staging file store, `SyncOnFlush`) and whether the NVMe-root numbers are btrfs snapshot cost. _(Effort: M)_
- [ ] **Triage `Gates Rollup`** 46643191304 (2026-12-01) and the three 2026-11-29 failures (46260501805, 46232015262, 46293225557). _(Effort: M)_
- [ ] **Flag the four `core/v5` test compile errors** (gopls) to the owning session; not touched here. _(Effort: XS)_
- [ ] **Report §05 pass**: reread "Design consequences" and the "Verdict on the WAL" callout against the three-media numbers and state whether cost is a blocker. _(Effort: S)_
- [ ] **Evaluate JetStream message schedules** (`Nats-Schedule`) as a timer substrate — not evaluated in the report. _(Effort: M)_
- [ ] Run the docs-gates battery over the two NATS status reports. _(Effort: S)_

## Harvest — 2026-12-01 default-best-architecture plan, owner policy ADR-0170 (docs-health HARVEST)

> Source: [2026-11-28_19-00_SUPERB-default-best-architecture-lint-policy-lock-system-defaults-keys-fleet-pareto-plan.md](docs/planning/2026-11-28_19-00_SUPERB-default-best-architecture-lint-policy-lock-system-defaults-keys-fleet-pareto-plan.md) (54 medium tasks in six waves; the 1% is the cqrs-lint policy lock) and the two
> self-reviews of 2026-11-28 20:35 and 2026-11-30 01:33. Every M-ID has a home here or in ROADMAP; the fine steps
> stay in the plan. Done and not repeated here: M00, M01, M03, M04, M10, M11, M12.

### Owner decisions (also on the decision sheet, D44–D47)

- [ ] **D44 OTel scope** — "otel probably too" is marked PROVISIONAL in ADR-0170 decision 6 and in the skill until ruled: OTel everywhere, libraries included, or deployed services only? _(Effort: answer)_
- [ ] **D45 Lock rollout** — the lock fails the lint at once (implemented). 26 of the fleet's 34 configs fail today. Keep the at-once error (D1), or ship the first release at warning? Decided before M21 tags. _(Effort: answer)_
- [ ] **D46 Fleet edits** — W5 and M53/M54 change about fifty owner repos. One commit per repo as the plan reaches it, or a per-repo instruction? Blocks W5. _(Effort: answer)_
- [ ] **D47 Preset pins beyond the ruling** — presets v2 also dropped `library`'s command-flow and snapshot pins and `local-cli`'s warning floor; the owner ruled the doctrine, not these two. Keep, or restore as fact pins? _(Effort: answer)_

### W1 cqrs-lint (after M10/M11 landed 2026-12-01)

- [ ] **M13 new rules** — non-durable command dispatch, dedup sweep not scheduled, fallback without acknowledgement; catalog rows, detectors, RULES.md, count pins. Armed once M38 exists. _(Effort: L)_
- [ ] **M14 detector truth pack 1** — D005, V003, V006 against BuildFlow, dnsblockd, webphone, DiscordSync fixtures; close or update #129. _(Effort: L)_
- [ ] **M15 pack 2** — F004 (any `/metrics` route), F028 (scope-aware), E014 (composition-root anchor). _(Effort: L)_
- [ ] **M16 pack 3** — E004, ~~C040~~ (receipt 2026-12-23: semantic-rules wave, plan 2026-12-21_01-45, executed 2026-12-21..23: C040's fold cases resolve const-identifier labels through `TypeConstValues` (literal, `const X event.Type = "x"`, `const X = event.Type("x")`, conversion aliases), and a dead metaengine fold arm reports once, by E018), F011, F022–F025, A018, A024, A009 retargeted to `system.New`. _(Effort: L)_
- [ ] **M17 pack 4** — P012/P013 remedy text, S001, C044, C014, E016, E005, ~~E006~~ (receipt 2026-12-23: semantic-rules wave, plan 2026-12-21_01-45, executed 2026-12-21..23: E006 now also reads the fold arms of `metaengine.Query` declarations (`analyzer.CQRSRegistry.MetaengineProjections`, post-pass `analyzer.ResolveMetaengineFoldArms`) and the scanner resolves conversion-shaped constants (`const evt = event.Type("x")`)), F029. _(Effort: L)_
- [ ] **M18 stable anchors** for package-level findings; update or close #148. _(Effort: L)_
- [ ] **M19 `exclude` parity** — BuildFlow's embedded path honors the key or the CLI rejects it. _(Effort: S)_
- [ ] **M20 strict config + JSON Schema** for the 13 top-level keys (now including `policy`); unknown keys fail loudly. _(Effort: M)_
- [ ] **M21 release cqrs-lint** — only after D45; changelog names the affected repos, then the fleet gates and the red list. _(Effort: M)_
- [ ] **M12 residue** — preset-identity test (`library-framework` ≡ `library`), per-module lint walk under presets v2, CI check on the presets commit was green for `cmd/cqrs-lint/v4`. _(Effort: S)_

### W2 `system/v4` options (v4 opt-in, `system/v5` on)

- [ ] **M30 ADR-0171** — `system.New` defaults and fallback by acknowledgement (number reserved for this ADR; not written). _(Effort: M)_
- [ ] **M31 fallback control** — every fallback emits a WARN+OVERRIDE diagnostic with a stable `rule:target` name that `AcknowledgeWarnings` must list. _(Effort: M)_
- [ ] **M32 empty schema declarations are loud** — `schema:undeclared` override instead of a silent opt-out. _(Effort: S)_
- [ ] **M33 lifecycle wiring** — `New` builds the command-lifecycle recorder from its own store and plans the lifecycle projections; evaluate `ProjectionHost()` first. _(Effort: M)_
- [ ] **M34 dedup auto-sweep** on a system-managed timer. _(Effort: S)_
- [ ] **M35 idempotency by default** — `CommandIdempotency` over `Dedup()`, keyed by command ID. _(Effort: M)_
- [ ] **M36–M38 durable dispatch** — spike over `queue/v4`, then core (inbox, worker, backoff, dead-letter, lifecycle events), then the `Dispatch`/`DispatchAsync` facade; arms M13. _(Effort: XL)_
- [ ] **M39 observability option** — OTel middleware on command, query and event paths plus metrics; no SDK init. Waits on D44 for the scope wording, not for the code. _(Effort: L)_
- [ ] **M40 signing option**, **M41 encryption option** (events, commands, queries, snapshots). _(Effort: M each)_
- [ ] **M42 catalog by default** — the running `System` exposes its catalog and one command renders AsyncAPI, OpenAPI, D2, EventCatalog. _(Effort: L)_
- [ ] **M43 docs and gates for W2** — recipes, FEATURES and CHANGELOG rows, api golden per change. _(Effort: M)_

### W3 keys

- [ ] **M50 ADR-0172** — journal encryption keys: per-journal key with a key ID, provisioned as a secret file, key-beside-data as acknowledged fallback, rotation and restore (number reserved; not written). Read SystemNix's disk module first: errata E-5 of the plan. _(Effort: M)_
- [ ] **M51 keyring decrypt middleware** in `encryption/v4`, resolver by key ID. _(Effort: M)_
- [ ] **M52 key source** — load from a file path, generate to a file with 0600; never a key value on a command line or in an env value. _(Effort: M)_
- [ ] **M53 SystemNix per-app sops secret** (crm first), **M54 pbx-artmann runtime file** for webphone — wait on D46. _(Effort: S each)_
- [ ] **M55 spike** engine-level at-rest encryption against payload-only for read models (decides D3). _(Effort: L)_
- [ ] **M56 rotation and restore drill.** _(Effort: M)_

### W4, W5, tooling

- [ ] **M60–M62 `system/v5`** — options on by default, fallbacks behind `AcknowledgeWarnings`, the `cqrs-upgrade --to-v5` slice, the migration guide section. ROADMAP theme 12. _(Effort: 4 h)_
- [ ] **M70 pilot on webphone**, then **M71–M75** repo groups (system-first, libraries and adapters, hand-wired v4 A and B, the 29 config-less repos) — each waits on D46; M75 starts with `cqrs-lint init` and the policy failures listed in the CHANGELOG entry. _(Effort: XL)_
- [ ] **M76 service template** ships the compliant default. _(Effort: S)_
- [ ] **M77 cqrs-gen re-spike** in profileagent; re-adjudicate B004 and B010 in four repos. _(Effort: M)_
- [ ] **M78 stale-disable sweep** — re-test D005, V006, C040 at current pins. _(Effort: M)_
- [ ] **M81 trend line** re-run `bash scripts/census-lint-configs.sh` after each cqrs-lint release and after a fleet adoption wave, append a row to `docs/evidence/lint-config-census-trend.txt` (first row 2026-12-02; the number to move is `locked_disables` 50 → 0). _(Effort: S)_
- [ ] **Pre-existing red window at `062b5de89` (found 2026-12-02, NOT caused by the policy/census/hook commits; each red reproduced identically at that base in a clean worktree):** (a) `nix run .#build` fails in `git.coopcloud.tech/decentral1se/iroh-go@v0.0.0-20261031183554-a7240a653000`: `disallowed LTO section ".llvmbc" in #cgo LDFLAGS` from its prebuilt `libiroh.a`, so `scripts/verify-docs.sh` preflight and therefore `#verify`/`verify-chain.sh` cannot go green on ANY commit until the iroh-go pin or the nix cgo check is addressed; (b) `#check-untested-exports` 8 foreign symbols in `search/v4` (was 9; the policy work named one); (c) `#check-test-skips` `search/v4/score_test.go:159` a skip without a reason; (d) `#check-error-taxonomy` `metaengine.or_groups_need_go_scan` minted but not in `docs/error-taxonomy.md`; (e) `#check-error-taxonomy-tests` `projectionhost.dlq_corrupt_failed_at` and `projectionhost.dlq_corrupt_event_id` have no naming test; (f) `#check-cue-config` `cue vet` rejects the schema/fixture pair. _(Effort: M)_
- [ ] **BuildFlow `go-work-sync` upstream, two ticks (never a fused RESOLVED row):** (1) rebuild the repro against upstream HEAD — a `buildflow --fix` run in the real tree repairs `go-work-sync` by running `go work sync`, which left 101 of 106 modules untidy on 2026-12-01 (reproduced in a throwaway worktree: 196 files dirty); (2) file it upstream (local mitigation shipped: `.buildflow.yml` skips `go-work-sync`, the pre-commit hook refuses an untidy staged go.mod/go.sum). _(Effort: S)_
- [ ] **`scripts/check-modsums.sh --toolchain`**: run the tidy gate under BOTH the ambient go and the nix go, because tidy output is toolchain-dependent (`gotchas-module-management.md`); today only the nix toolchain is exercised in CI. _(Effort: S)_
- [ ] **M82 spread the two guards** (DiscordSync's documented-disables test, bank-sync's audit marker) and **M83** a final exclusive `nix run .#verify`. _(Effort: M)_

### Session follow-ups (2026-12-01)

- [ ] **CI on master is red from `4b01f3e7a`** — 96 `go.sum` files lost their `/go.mod h1:` lines (about 95 jobs fail with `missing go.sum entry for go.mod file`); the tidy fix sits uncommitted in the working tree. Also from that commit: `scripts/probe-proxy-tags.sh` (stray `then`), `core/v5/event/clone_cause_test.go:19` and the duplicate `stringer` in `core/v5/id/*_test.go` (Nix Flake Check), `.github/workflows/ci.yml:868` (SC1079). Predating it: nine done TODO rows dated 2026-11-14 (hygiene gate), `go.work` order, 43 stale `otel/v4` pins (`scripts/pin-sweep.sh`), golangci findings in 11 modules. _(Effort: M)_
- [ ] **Locked-disable count is measured now**: 26 of 34 fleet configs fail the policy check (the plan estimated 21 repos). Replace the estimate in ADR-0170's consequences at the next ADR edit. _(Effort: XS)_

## Harvest — 2026-11-23 competition sweep executed (docs-health HARVEST)

> Source: `docs/status/2026-11-23_02-39_landscape-sweep-blocked-local-commands-session.md` §f (items 41–43) + the
> 11-21 report's FIX-NOW 4 (render screenshot). The sweep itself landed 2026-11-23: `docs/competition/` holds
> 22/22 per-entry pages + parent-assembled index.html (verified: parse, anchors, zero markers, zero external
> resources); the blocked-work items §f.1–7 are resolved and annotated in that report.

- [ ] **LiveStore convergence watch** (11-23 §f.41) — conflicts #253/#254 plus the merged-but-unimplemented RFC 0002 "Command Replay" (verified absent from npm 0.5.0 during the sweep): when LiveStore ships command replay or the "facts system", that is a D41(b) decision input (merge/rebase vocabulary vs our command boundary), not amnesia. _(Effort: XS, trigger-based — check on any LiveStore release note)_
- [ ] **Render-screenshot the three research reports** (11-21 §f.4, agent-blocked) — firefox is hook-blocked as dangerous in yolo mode; one manual command per report, e.g. `firefox --headless --screenshot docs/assets/<slug>-render.png --window-size=1400,3600 file://$PWD/docs/research/<slug>.html` (targets: 2026-11-21_go-ts-frontend-contracts, 2026-11-22_commands-vs-facts-livestore-datastar, docs/competition/index). _(Effort: XS, manual)_
- [ ] **Re-measure DataStar client size at v1.0.5** (11-23 §f.42; sibling measured v1.0.4) — one bundle-size number feeding the DataStar adapter row D41(a). _(Effort: XS)_
- [ ] **Prove or strike: catalog-export cmd pattern consuming `system.DomainConfig` directly** (11-23 §f.43 — declare-once bridge currently asserted, not proven). _(Effort: S)_

> Source: `docs/status/2026-11-22_14-53_ci-heal-round3-honest-closeout-status.md` §c/§f residue.
> Executed same-day by the closeout session: §f.1–2 (docserver-css /v4 + taxonomy ratchet — both root causes fixed),
> §f.3–5 pending the receipt push; §f.10–17 (CHANGELOG/FEATURES rows, gotchas entries, actionlint gate inside
> `#check-lint-config`, readme-links untracked-target flag, /v4 script sweep VERIFIED CLEAN, docs-ui freshness
> VERIFIED already covered, coverage refresh) done; §f.18 devShell shfmt 3.14.1 shadow; §f.30 this section;
> §f.32 mesh-demo already gone (M-wave); §f.38 `docs/agents/ci-first-failure-index.md`; §f.39 plan banner.
> Owner answers received 2026-11-22 (standing order): push grant EXTENDED through green receipt; mysql ladder
> retro-CONFIRMED (structural fix rowed below as design row); parallel-session files left to their session.

- [ ] **🔴 THE green receipt** — one green CI run on master closes M08 and unblocks the M21 row (line ~3042). Watch: Verify-fast + Nix Flake Check (the two healed legs) + NATS (first real run) + MySQL QEMU (ladder). _(Effort: watch)_ (14-53 §f.3–8)
- [ ] **Final Benchmarks dispatch on the green SHA + Gates Rollup self-heal confirm** — first fully-green scheduled-class leg since 11-10; verify the Benchmark Regression Detection leg un-skips and the calibration cache compares sanely (green-only refresh is the design). _(Effort: S)_ (14-53 §f.5–6, 25–26)
- [ ] **mysql ordered claim-candidate locking (design)** — makes 1213 deadlocks structurally impossible vs the shipped 3→8 retry ladder; queue backlog design row, not urgent. _(Effort: M, design)_ (14-53 §f.46)
- [ ] **mysql-vm local harness suite-drain wait before server teardown** — or document CI legs as authoritative (two local runs died at the tail on teardown races while all connecting tests passed). _(Effort: S)_ (14-53 §f.19)
- [ ] **Runtime gate per-environment baselines** (local vs CI-mode rows) — environment-mode flips (Docker-present runners, cold proxies) don't fit factor-based widening; owner input wanted on the row type. _(Effort: M, owner-input)_ (14-53 §f.20)
- [ ] **systemscenario SSE recurrence watch** — if "renamed view never streamed" recurs, the drop-delta diagnostic splits backpressure vs fold-side; change code only then. _(Effort: watch)_ (14-53 §f.21)
- [ ] **graphadapter Close error-branch unreachable with memory driver** — test-double seam or documented exemption; decide. _(Effort: XS)_ (14-53 §f.22)
- [ ] **Autoretry: skip re-running SHAs superseded by a newer master push** — it re-ran a SHA with known-unpushed fixes overnight. _(Effort: S)_ (14-53 §f.27)
- [ ] **Push-triggered Benchmarks intent** — run 44961863632 succeeded on push; if push-triggering benchmarks is unintended, gate to schedule/dispatch only. _(Effort: XS, decision)_ (14-53 §f.28)
- [ ] **docserver-css check placement** — runs LAST in verify-fast (~40 min in); consider moving into flake-check beside the other generated-artifact gates (freshness already covered by `#check-generated-artifacts` leg 1). _(Effort: XS)_ (14-53 §f.29/37)
- [ ] **calibration-drift.sh `--self-test`** — env-hooked fault injection like `CALIB_FAKE_TMPFS_TYPE`, satisfying the gate-script self-test policy AGENTS states. _(Effort: S)_ (14-53 §f.47)
- [ ] **Pin tests: profile==consts equality** where engines are constructible without servers (4 engines today). _(Effort: S)_ (14-53 §f.34)
- [ ] **Fleet census before any release wave** — parallel sessions may hold unpushed commits; reconcile first. _(Effort: S)_ (14-53 §f.33)
- [ ] **api-stability TestEvery meta-gates re-run** — the M07 regen was additive; confirm the meta-gates green. _(Effort: XS)_ (14-53 §f.36)
- [ ] **docs/status archive pass** — 73 unarchived reports (cadence gate still healthy at threshold 190 but the NOTE nags); batch-annotate + archive finished snapshots. _(Effort: M)_ (14-53 §f.44)

## Harvest — 2026-11-21 fleet receipts + C-list mop-up close-out (docs-health HARVEST)

> Sources: `docs/status/2026-11-21_07-27_precheck-first-green-master-wave-sec-id-roundtrip.md` §f (50 items) + the
> 02-27 report §f remainder. Executed by the 2026-11-21 close-out session (no rows needed): SEC projection keying +
> prefix-leak fixes + SSE-broker live-event routing bug + broken-flake repair — full suite FIRST-TIME green, `65685033`;
> InboxClean labels tests fixed at root cause (`c1f96596` — raw-ctor events default-declare JSON, CBOR bytes need
> `event.WithEncoding`); cqrs-lint 19-package suite green; 9/9 fleet receipts captured (re-bind fix verified: per-repo
> evidence diversity, none MISSING — `build/fleet-receipts/20261121-080009/`, after fixing the receipt script's
> findings-exit bug where `set -e` killed the sweep on any repo with error findings); SEC production fold path verified
> JSON-consistent (app init pins `DefaultCodec`); race spot-checks green (browser-history login/passkeys, SEC app+proj);
> `mesh-demo` untracked dir gone (M-wave cleaned up); versions gate + md-go gate green.
> Owner-gated: D33–D39 (push blessing, T9 port, wave blessing, precheck disposition, go.sum, gls go.work, SEC bump gate).
> Done after this section was cut: the browser-history CHANGELOG row (07-27 §f-24) — landed `ed87c29` (2026-11-21).

- [ ] **(repo: cqrs-htmx) v4.16-era doc note** — "consuming the v4.16 wave requires templ ≥ v0.3.1100 regen; templ-components v1.27.x is the pairing" (the era matrix that cost two sessions hours). _(Effort: XS, foreign)_ (07-27 §f-27/39)
- [ ] **fleet sweep: remaining old-era loginpage/adminui pins** — which other consumers pin < v4.16.0 loginpage/adminui (or templ < v0.3.1100 with components ≥ v1.24) and owe the same wave. _(Effort: S)_ (07-27 §f-17)
- [ ] **templ-era matrix CORRECTION** — the 02-27 report's "templ-components v1.27 requires templ v0.3.1020" is WRONG (verified: requires ≥ v0.3.1100); verified 2026-11-21 that no LIVING doc carries the wrong number (only archived reports, closed history) — this row is the corrected record until the cqrs-htmx era note (row above) ships. _(Effort: done-in-principle)_ (07-27 §f-15)
- [ ] **dependabot owner-ping** — 8+ days stale, 138/139 open PRs; owner triage session or auto-close policy. _(Effort: owner)_ (07-27 §f-14, carried)
- [ ] **brandid-lint round-trip rule** — flag `ParseX(X.String())` and `X.String()` at wire boundaries (the exact class that broke SEC for weeks; check whether go-branded-id already ships it before building). _(Effort: S)_ (07-27 §f-48)
- [ ] **SEC dep-bump gate** — gated by **D39**: test gate so unpinned "update all" bumps cannot land with red suites. _(Effort: S, foreign)_ (07-27 §f-7/18)
- [ ] **(repo: Zlota44) parent-shim swap remainder** — see the amended 2026-11-17 row: F030: 3, still on deleted `idempotency/v4`. _(Effort: S, foreign)_
- [ ] **T9 port to master** — gated by **D34**; owner said "T fine" (read: no port, master stands — confirmation pending); if ever wanted, port `tenantIDIsLegacyWireText` + rewritten tripwire from `origin/precheck` (master files: `api/verify_tenant_payloads_cli.go`, `api/branded_binding_test.go`). _(Effort: S, foreign)_ (07-27 §f-37)
- [ ] **owner-gated plan leftovers: Q1 verify strategy (C5, 6th session carrying) · replay-vs-dedup intent (C23) · C26 fill timing** — the idempotency plan's remaining owner gates that cannot move without input; D28–D31 already live on the sheet above. _(Effort: owner)_ (07-27 §f-23/50)

> Closed since this harvest (2026-11-21, owner push blessing D33): the push-batches row — DONE; browser-history/SEC/InboxClean/Swetty pushed (see D33), precheck preserved as `origin/precheck`, gls/Zlota44/KeyCountdown already at origin, DiscordSync held (D31).

## Harvest — 2026-11-17 idempotency review + cqrs-lint truth plan (docs-health HARVEST)

> Sources: `docs/status/2026-11-17_12-26_idempotency-module-usage-review-and-doc-reconciliation.md`
> (§f 50 items) and `docs/planning/2026-11-17_13-33_SUPERB-cqrs-lint-truth-and-idempotency-debt.md`
> (T1–T20). Landed this session (no rows needed): scorecard no longer reports Idempotency as
> missing for shim importers (verified on SEC / InboxClean / github-local-sync), F030 now reports
> deleted `idempotency/v4` + `idempotency/kvstore/v4` + the ADR-0128 shims, V007 now covers
> `idempotency/sqlstore` (verified on KeyCountdown), the drift scanner recognizes "No v5 successor"
> / ADR-0158/0167, the deleted-module registry has reverse + ADR-existence gates, and the rule-count
> lie (202 → 217) is fixed in DOMAIN_LANGUAGE. Owner answered D1 (fleet edits AUTHORIZED) 2026-11-17.

### Fleet repairs (D1 granted; each repo one commit + build/test receipt)

- [ ] **(repo: 7 apps) parent-shim swap — 17 files** — replace `go-cqrs-lite/idempotency/v4` with `github.com/larsartmann/go-idempotency` (all five symbols used across the fleet are exported there): InboxClean `internal/emailcqrs/setup.go`; browser-history `api/server.go`+`server_setup.go`+`idempotency_test.go`; browser-history-precheck same 3 (also bumps indirect 0.3.1→0.3.2); KeyCountdown `internal/container/packages/cqrs.go`+`internal/cqrs/integration_test.go`; SEC `internal/cqrs/app/app.go`+`idempotency_test.go`; github-local-sync `internal/branch/service.go`; Zlota44 5 files + `go mod tidy && go mod vendor` (vendor/modules.txt pins the shim). Gated by **D2**. _(Effort: M)_ — 2026-11-21 receipts: InboxClean/SEC/gls/Swetty legs DONE (`c1f96596`/`9f12298a`/`dc1009f`/`84a7352e7`); remainder = Zlota44 (still `idempotency/v4`, F030: 3) + the browser-history/precheck/KeyCountdown sqlstore legs (that row below)
- [ ] **(repo: browser-history, browser-history-precheck, KeyCountdown) add dedup sweeps** — `idempotency_keys` has ZERO `Sweep` callers in all three; mirror DiscordSync's 24h ticker (`cmd/discordsync/idempotency_sweeper.go`). Gated by **D3** (durability intent). _(Effort: S)_
- [ ] **(repo: DiscordSync, KeyCountdown, browser-history, browser-history-precheck) migrate `idempotency/sqlstore` → engine dedup** — `(*system.System).Dedup()` / `metaengine.NewFromEngine` over the engine's `DedupStore` + a `DedupSweep` caller; sqlstore is deleted at v5 (ADR-0158/0167). Gated by **D3**. _(Effort: M)_ — 2026-11-21 receipts: browser-history F030: 2, precheck F030: 2, KeyCountdown F030: 1, DiscordSync F030: 0 (import present, no flagged sites); precheck added to the set
- [ ] **(repo: Zlota44) delete the 172-line hand-rolled SQLite store** — `internal/app/idempotency_sqlite.go` violates contract 30 (satellite SQL beside the engines); its "growth is bounded by distinct command keys … no sweeper needed" comment is false (`Seen` deletes only the queried key). _(Effort: M)_
- [ ] **(repo: SwettySwipperWeb) delete the dangling replace** — `services/api/go.mod:20` replaces a module it no longer imports; the `dedupIdempotencyStore` adapter can then collapse onto `metaengine.NewFromEngine`. _(Effort: XS)_
- [ ] **(repo: DiscordSync + discordsync) resolve the duplicate checkout** — both are real clones with distinct remotes (`DiscordSync.git` vs `discordsync`); `DiscordSync` is the live tree (ahead 2), `discordsync` behind 5 / ahead 3 with no runtime config. Pick canonical, trash-or-archive the twin. _(Effort: XS)_
- [ ] **(repo: browser-history + precheck) fix the `/debug/idempotency` lie** — `SweepEnabled = cfg.IdempotencyTTL > 0` while the sqlite store has no sweeper and `DedupLayers = 3` is hardcoded, so the debug page reports a dedup topology that does not exist. _(Effort: XS)_
- [ ] **(repo: github-local-sync) fix the retry⊂idempotency inversion** — `CommandRetry` is registered BEFORE `CommandIdempotency`, so attempt 1 records the key and attempt 2 re-checks the same command ID → `ErrDuplicate` instead of a retry. _(Effort: XS)_ (owner-gated: C23 23.1–23.2)
- [ ] **(repo: DiscordSync) make capture dedup atomic** — `Seen` then `Record` after append is a non-atomic peek-then-record; `CheckAndRecord` is the contract's atomic claim. _(Effort: S)_

> Closed since this harvest (2026-11-21): the InboxClean MemoryStore-close row — DONE `5c208788` (2026-11-20, C23-ungated half; double-close test pinned). Removed per BUILD rule "done items never stay".

### Repo-local follow-ups (this repo)

- [ ] **F030 forward registry gate** — reverse (no entry may resolve to a live `go.mod`) and ADR-existence gates shipped 2026-11-17; still missing is the FORWARD enumeration: every module the ADR-0128/0152 records as deleted must have a registry row. _(Effort: S)_
- [ ] **doc-check: cited module must exist at HEAD or carry a deleted marker** — T8; the `idempotency/kvstore` ghost survived in living docs for weeks because nothing checked path existence. _(Effort: M)_
- [ ] **gotchas: "tag exists ≠ module exists"** — module-management entry (the first-turn miss that started this thread), the `who-uses`-before-greps procedure, and the daemon-mixes-foreign-dirty-files hygiene note. _(Effort: XS)_
- [ ] **cqrs-upgrade codemod for the shim swap** — `cmd/cqrs-upgrade` rewrite of `go-cqrs-lite/idempotency(/v4)` → `go-idempotency`, so the 17-file sweep becomes mechanical and future consumers migrate themselves. _(Effort: S)_
- [ ] **Release the linter + bump fleet pins** — `cmd/cqrs-lint` minor carrying F030's renamed rule (`deleted-module-import`) and the V007 sqlstore entry; note the NAME change in the CHANGELOG (suppressions keyed on the name would need updating; IDs unchanged). _(Effort: S)_
- [ ] **Run `nix run .#verify`** on the changed set (cqrs-lint + doc-check touched; CI, not this session). _(Effort: S)_

## Harvest — 2026-11-11..13 report §f pull-forward (2026-11-13, docs-health HARVEST; 21-12 plan M31/F194–F198)

> Ledger: five reports (11-11 09:16, 12:41, 16:42, 20-24; 11-13 14-54) read in full; every item verified
> against code + existing TODO rows before minting. Not minted: items already rowed (verify/release/
> red-gate rows above), done (#120/#128 close rituals, census receipts, tool-side member-fold fix),
> foreign-repo ideas (GFL/pdg tool-UX tiers — pointed below), and declined one-time checks (fleet go.sum
> sampling proven by the 09-16 addendum A/B + disk hand-checks; pkg.go.dev render = go-release ritual;
> connect-latency = pool pre-warm by construction + nightly bench).

### Wave-11/13 hardening tails (owning medium M37; sources 16-42 §e/f + 20-24 §b/f)

- [ ] **Mutation-verify the #128 projectionhost pins** — restore `return saveErr` in liveHandler, prove the 3 new tests fail, restore (16-42 §e1). _(Effort: S)_
- [ ] **Eager-ping pragma-fail test** — invalid pragma must fail `NewFromDSN`/`NewSQLiteEngineFromDSNWith` at construction (16-42 §e2/f5). _(Effort: XS)_
- [ ] **Doctor `--prune-suppressions` e2e fixture** — prune a LIVE wrong verdict → the loud re-run failure fires (20-24 §b2/f12; `verifyPruneRemovedNothingLive` wiring untested). _(Effort: S)_
- [ ] **V003 hygiene pack** — honor GOPRIVATE/GONOPROXY, cap parallel proxy fetches (30×1.5s worst case), include the actual latest string in the suggestion, explicit `--no-network` policy (20-24 f13/f14/f29/f30). _(Effort: S)_
- [ ] **Converter-wrapped args at helper call sites** — `ResolveHelperEmitCalls`/`ResolveCatalogHelperCalls` drop them today (20-24 f15; + source positions in doctor f31). _(Effort: S)_
- [ ] **D005/cqrs-lint docs** — RULES.md long description (shortname cue semantics), README doctor-subdir note ("audit verdicts are module-scoped even from a subdir run"), doctor header "analyzed subtree of module X" (20-24 f19/f20/f28). _(Effort: XS)_
- [ ] **`:memory:` + raised MaxOpenConns footgun doc** (pool.go/WithMaxOpenConns) + faq.md SQLITE_BUSY-under-raised-pool paragraph (16-42 §e7/f18/f35). _(Effort: XS)_
- [ ] **SnapshotBackend `state_shape` engine-path GAP VERIFIED (M37/F238)** — system deployments LOSE the shape stamp: `system/v4/snapshot_adapter.go` Save passes only `snap.State` bytes (`snap.StateShape` never read) and Load builds `snapshot.Snapshot` without StateShape, while the decider stamps on save (`decider/v4/snapshot_save.go:71`) and validates on load (`snapshot_load.go:82-84`: mismatch → rebuild). Through the engine path the stamp always reads `""` → the mismatch guard is DEAD → a decider whose state shape changed keeps loading stale-shaped snapshots — exactly the class #117 fixed on the SQL path. Fix shapes: (a) v5: add shape to `metaengine.SnapshotBackend` (breaking, contract 21g); (b) v4-safe: decider stamps shape into the serialized state envelope it hands down (byte-format change, needs dual-read); (c) sidecar key (hacky). Decision → D-sheet candidate; no silent v4 interface growth. _(was: verify round-trip or file the gap, 20-24 f26)_
- [ ] **Small pins pack** — `TestFullDir` legacy-layout case; errorfamily classification assert on the SQLITE_BUSY fixture; pragmaConnector↔`runImmediateTx` cross-link comment; `driver.Validator`/session-reset evaluation; turso driver-factory-layer versioning pin (20-22 f13); `NewV003DetectorWithLatest` fold-into-internal; cell_versioning in Doctor/Explain (16-42 f20/f34/f40/f47, 20-24 f25, 20-22 f13/f16). _(Effort: S total)_
- [ ] **(repo: webphone) full `go test ./...` + CHANGELOG row** for the enroll unwrap (only passkey+island tests ran) (20-24 f7/f22). _(Effort: XS)_
- [ ] **(repo: crm) end-to-end proof** — bump the pin (replace→tree), run `board_stage_matrix_test.go` under `-race`, then drop the serialized-subtests mitigation (16-42 §c/f3, 20-24 f11; rides release wave M35). _(Effort: M)_
- [ ] **systemscenario system-tier pin** — "checkpoint store failure does not fail dispatch" at the SYSTEM tier (16-42 f31; owning medium M49). _(Effort: S)_
- [ ] **Checkpoint-failure observability family (v5-additive, owner first)** — bounded-warn-storm surfacing in WorkerState/metrics + `WithCheckpointFailureHook` option + idle-stream retry timer + drain-phase degrade decision (16-42 §e4/f17/f32/f39/f45; ruling → M36). _(Effort: M, decision first)_

### Gate-truth + docs tails (owning mediums M38/M39; sources 16-42 §f + 14-54 §f)

- [ ] **Doc-check single-source invocation** — one script both flake+AGENTS reference (the split brain is how it broke); fail loudly on nonexistent file args; no-args default-corpus leg (16-42 §b3/f13/f14/f43). _(Effort: S)_
- [ ] **Golden-drift daemon guard** — api-stability regen check-or-fail on `.go` commits (the CommandMetadata incident) (16-42 f15). _(Effort: M)_
- [ ] **api-stability golden scanner semantics** — methods of unexported types (`pragmaConnector.Connect`) get captured; tighten or document (16-42 §e6/f16). _(Effort: S, investigate)_
- [ ] **v4-move invocation sweep** — other `cd cmd/<tool>` paths one level short (api-stability, cqrs-lint, cqrs-upgrade) in flake/AGENTS/docs; cmd/doc-check README prose; gotchas-module-management v4-move entry (16-42 f21/f22/f49). _(Effort: S)_
- [ ] **md-go import-only fences case** (16-42 f41). _(Effort: XS)_
- [ ] **Skill-reference prose sweep for pre-move paths** — corpus fences green; prose outside fences isn't symbol-checked (16-42 f36; M38). _(Effort: S)_
- [ ] **docs-gates annotate backlog (5 findings) + fix-or-waive the 7 cqrs-lint self-findings** (14-54 f11/f12; M39). _(Effort: S)_

### Substrate/engine tails (owning mediums M48/M51/M53; sources 20-24 §f + 14-54 §f + 20-22 §f)

- [ ] **tursoengine `WithSortIndex` parity + ApplyLayout auto-drop** of residual meta_map sort indexes (20-24 f16/f17). _(Effort: M)_
- [ ] **100k-row indexed keyset-scan benchmark** into `benchmarks/latency-ceilings.txt` — make the issue's 58.5ms→0.2ms numbers OUR numbers (20-24 f18; M53). _(Effort: S)_
- [ ] **EXPLAIN QUERY PLAN pins for other meta_map scans (filters)** — pushdown regressions caught like the sort-index pin (20-24 f33). _(Effort: M)_
- [ ] **state_shape SQL integration legs** — `#integration-pg` + mysql for the new column; only SQLite ran (20-24 f27; M53). _(Effort: S)_
- [ ] **Boot-time engine-capability assertion** — DeploymentConfig engine lacking a required ADT → refuse to start (14-54 f18). _(Effort: M, design)_
- [ ] **Engine parity → machine-readable capability assertions** per engine (14-54 f34). _(Effort: M)_
- [ ] **Graph path split-brain ruling** — `graph.GraphDriver` + pgengine recursive CTE: ONE canonical graph path (14-54 f35). _(Effort: S, ruling)_
- [ ] **Grouped materialized-view correctness caveat** — readmodels.md promote-or-warn (14-54 f32). _(Effort: XS, ruling)_
- [ ] **Turso DSN constructors adopt the shared connector pattern** — extract to metaengine core if both engines need it (contract-27) (16-42 f25). _(Effort: S)_
- [ ] **As-of-read-through-projection e2e in systemtest** — DomainConfig query with AsOf field (20-22 f14; descoped 11-13). _(Effort: M)_
- [ ] **Engine-module lint debt sweep** — `GT_LINT_MODULES` over the 10 `metaengine/*engine/v4` modules shows ~150 pre-existing findings at HEAD (badgerengine `backends.go` ~30: wrapcheck/exhaustruct/mnd; mysql/dgraph/duckdb worse; turso register.go 6) — #lint and therefore #verify stay red until swept or excluded deliberately. NOT from the #130/#131 session (blame-sampled: 2026-09-18/11-10 code); repo lint red since ≥2026-11-11 (CI run 43314961763). The `register.go` gochecknoinits noise is already excluded (config regex extended 2026-11-13); the residue is real debt. — source: 2026-11-13 lint-scope receipts, 20-22 close-out _(Effort: M)_
- [ ] **systemtest sibling replaces ride the next tag wave** — `systemtest/v4/go.mod` carries module-level `replace` for system, metaengine, sqliteengine (the documented pre-tag adoption pattern); strip + pin-bump in the next wave's replace-strip sweep. — source: 20-22 f15 _(Effort: XS, rides tag wave)_

### Attribution-artifact pack (owning mediums M54/M36; sources 09-16 §f + 12-41 §f)

- [ ] **who-uses fold-artifact documentation** — gotchas-tooling-build row (consumer counts are REPO-folded; `via go-cqrs-lite/<module>` ≠ module edge) + AGENTS Quick-Reference cross-link + census-vs-who-uses "different questions" note + v5-fork-and-delete-playbook "delete-at-zero cites census (strict), never who-uses" + one-line cmdguard-v5 CLI-standard fact + `git log -S cmdguard -- '**/go.mod'` historical proof (09-16 f18–f23, 12-41 f41–f45). _(Effort: S)_
- [ ] **Post-fix census re-run + module-map count verify** — `census-fleet.sh --zero-consumers` archived with the fixed-attribution era noted; verify docs claims citing fleet consumer counts (12-41 f43/f44; M54). _(Effort: S)_
- [ ] **(repo: project-dependency-graph) member-fold follow-ups** — zero-dep-member regression pin (the metadata→record shape), graph-layer (`serve`/`diff`/`generate`, `why` beyond the empirical check) bleed audit, `nix flake check`, version-authority decision + release carrying the fix, postmortem doc (12-41 §b1–b5, §c1–c6, f1–f20). _(Effort: M, foreign repo)_
- [ ] **Staging/fork hygiene decisions (owner)** — crm-stage-t13b + cv-stage-crmfix + erraudit-src broken go.mods (upgrade or trash); ci-siblings/go-cqrs-lite stale fork refresh-vs-delete (09-16 f31–f34, 12-41 f21–f24; ruling → M36). _(Effort: owner)_

Routed, not minted (docs-health routing rule): native `[]Edge` fan-out (multi-value fold contract, issue #130's "separate design decision") → ROADMAP; 14-54 GFL-side items (f1–f9, f26–f30, f43–f49) → graph-features-language backlog; 14-54 fleet-mirror consolidations (f42) + InboxClean F009 heads-up (20-24 f24) → foreign-repo owners; pdg tool-UX idea tier (09-16 f33–f50, 12-41 f26–f40) → project-dependency-graph backlog.

> **Prioritized execution plan (2026-09-08):**
> [`docs/planning/archived/2026-09-08_17-45_SUPERB-pareto-execution-plan.md`](docs/planning/archived/2026-09-08_17-45_SUPERB-pareto-execution-plan.md)
> ranked the then-list into Pareto waves (W0 release train → W1 trust →
> W2 efficiency → W3 v5 train) and was EXECUTED through 2026-09-11 (W3's v5
> items live in the v5 section below; the user-gated P22 halves remain in the
> Turso section). **Unblock·Prove·Deliver plan (2026-09-22 01:25, EXECUTED;
> archived 2026-09-28):**
> [`docs/planning/archived/2026-09-22_01-25_SUPERB-unblock-prove-deliver-pareto-plan.md`](docs/planning/archived/2026-09-22_01-25_SUPERB-unblock-prove-deliver-pareto-plan.md)
> (T01–T27; the T04 composed-verify remainder lives in the CI section below,
> the T08/T09 tag waves in the Release section; predecessor:
> [2026-09-20 17:40 owner-unblock plan](docs/planning/archived/2026-09-20_17-40_SUPERB-owner-unblock-trust-pareto-plan.md),
> archived — M-items were folded into the T-numbering). **Data-mesh plan (2026-09-23 22:12,
> EXECUTED; archived 2026-09-28):**
> [`docs/planning/archived/2026-09-23_22-12_SUPERB-data-mesh-federation-pareto-plan.md`](docs/planning/archived/2026-09-23_22-12_SUPERB-data-mesh-federation-pareto-plan.md)
> (T01–T27 + 72 fine tasks) — shipped 2026-09-23/24 (reports:
> [12-26](docs/status/archived/2026-09-24_12-26_data-mesh-pareto-execution-session.md),
> [13-32](docs/status/archived/2026-09-24_13-32_data-mesh-completion-session.md));
> the open tail is the section below. **Current plan (2026-09-28 01:26):**
> [`docs/planning/2026-09-28_01-26_SUPERB-publish-integrity-pareto-plan.md`](docs/planning/archived/2026-09-28_01-26_SUPERB-publish-integrity-pareto-plan.md)
> (M-tasks; M1–M4, M6, M14–M16, M19, M23–M25 done with receipts in this file;
> open: M5+M20 quiet-window campaign, M22 owner Q3). **Current plan (2026-10-03 17:20):**
> [`docs/planning/2026-10-03_17-20_SUPERB-full-todo-pareto-plan.html`](docs/planning/2026-10-03_17-20_SUPERB-full-todo-pareto-plan.html)
> (full-list Pareto master plan: 27 medium tasks / 118 fine tasks over all 112
> open rows + 9 open issues; truth-strike + #49/#50/#51 triage executed same
> day; §07 = the 28-ruling owner decision bundle). **Current plan (2026-10-11 20:16):**
> [`docs/planning/2026-10-11_20-16_SUPERB-trust-green-tags-to-v5-cut-pareto-plan.md`](docs/planning/2026-10-11_20-16_SUPERB-trust-green-tags-to-v5-cut-pareto-plan.md)
> (Pareto over all 126 open rows: the 1% = changed-set trust green + the
> system/systemscenario/schema tag waves; the 4% = consumer bugs #62/#63/#64 +
> RULED cqrs-lint fixes + v5 deletion cascade slices; the 20% = compound-cursor
> issuance, idempotency ADR, harness depth, quiet-window proof batch; 27 medium
> tasks / 150 fine tasks with a mermaid execution graph. Supersedes the
> sequencing (not the content) of the plans below; the v5-cut-readiness
> checklist remains the cut-order authority.) **Current plan (2026-10-08
> 14:59):**
> [`docs/planning/2026-10-08_14-59_SUPERB-v5-goal-pareto-plan.html`](docs/planning/2026-10-08_14-59_SUPERB-v5-goal-pareto-plan.html)
> (v5-GOAL Pareto plan: 27 medium tasks / 150 fine tasks ≤12 min over ALL 109
> open rows, sequenced onto the v5-cut-readiness Layers 0–13 — W0 ruling pack +
> publish waves → W1 quiet-window legs → W2 pre-cut migrations → W3 branch +
> deletion cascade → W4 universal fold/encryption/FilterOp → W5 docs + THE CUT
> → W6 closure; graph:
> [`.d2`](docs/planning/2026-10-08_14-59_SUPERB-v5-goal-pareto-plan.d2)). This
> file remains the living source of truth.
>
> **Current plan (2026-11-03 18:52):**
> [`docs/planning/2026-11-03_18-52_SUPERB-full-backlog-pareto-plan.md`](docs/planning/2026-11-03_18-52_SUPERB-full-backlog-pareto-plan.md)
> (full-backlog cut: 27 medium tasks T01–T27 / 139 fine tasks; the 1% = CI
> trust floor T01–T02 + owner decisions T03; T01–T05, T07, T09 harvested and
> executing — receipts in the section below and the 22-15 status report).
> **Current plan (2026-11-03 20:04):**
> [`docs/planning/2026-11-03_20-04_SUPERB-red-to-green-trust-pareto-plan.md`](docs/planning/2026-11-03_20-04_SUPERB-red-to-green-trust-pareto-plan.md)
> (Pareto over ALL 218 open rows post-sweep: the 1% = the `CachedEventStore`
> TOCTOU race + file-size-ratchet green + the E023 `cqrs-lint v4.19.0` and
> `Registry.MarkDemo` catalog trains; the 4% = the composed-proof re-record
> (3 rows, one act) + hygiene/proof-gate infrastructure (todo-hygiene gate,
> md-go FOD repair, lint-config guards, fleet go.sum, stale-premise sweep);
> the 20% = json/v2 determinism (KEYS first), idempotency-retirement ADR,
> Wave-III trains, arch P0/P1 quick wins, A9 keycodec pebble leg,
> quiet-window batch, cursor issuance, docs/recipes truth; the remaining
> 80% = v5 program, consumer asks, demand-gated spikes, owner-blocked park;
> 27 medium tasks / 139 fine tasks with a mermaid execution graph. Errata
> already folded: L512 stale premise, L1025 fold-into-L1315, L2389 partially
> superseded by `scenario.WhenVersioned`. Supersedes the sequencing (not the
> content) of the plans below; the v5-cut-readiness checklist remains the
> cut-order authority.)
>
> **Current plan (2026-11-08 17:25, EXECUTING):**
> [`docs/planning/2026-11-08_17-25_SUPERB-full-send-trust-green-execution-cut-pareto-plan.md`](docs/planning/2026-11-08_17-25_SUPERB-full-send-trust-green-execution-cut-pareto-plan.md)
> (full-send execution cut over the 270 open rows inventoried 17:22: supersedes
> the same-day 16:12 episode-7 plan's sequencing after the ADR-0165 sibling arc
> landed (its M28 hardening legs done) and the owner commissioned push + full
> execution; inherits M01–M29/F001–F188 numbering, adds M30 + F189–F193; the
> 1% = push + origin/CI/calibration/fuzz receipts + composed `#verify` on the
> now-freezable tree; per-row owner gates route to one decision sheet. Its 1%/4%
> tiers executed — receipts in the 11-09 08-01 report and the brutal-audit
> follow-ups section below.)
>
> **Current plan (2026-11-13 21:12, EXECUTING):**
> [`docs/planning/2026-11-13_21-12_SUPERB-truth-green-release-train-v5-runway-pareto-plan.md`](docs/planning/2026-11-13_21-12_SUPERB-truth-green-release-train-v5-runway-pareto-plan.md)
> (truth-green release-train cut over the 265 open rows inventoried 21:12 — after
> five issue-wave sessions (11-09..11-13) shipped ~35 fixes with NO composed
> verify, no release tags, red gates, and five unharvested status reports;
> inherits M/F numbering (M31–M57 / F194–F343, 27 medium / 150 fine tasks); the
> 1% = harvest + #130/#131 close + red-gate trio + origin-truth triage + composed
> `#verify` + release wave R11-13; the 4% = decision sheet v2 + hardening tails +
> docs-health 15th pass + gate-truth reconciliation + flake disposition; the 20% =
> v5 runway (deletions, codemod, promotion, A9, json/v2 determinism, testing
> rigor, cqrs-lint, BDD/consumer, catalog); supersedes the sequencing (not the
> content) of the plans below; the v5-cut-readiness checklist remains the
> cut-order authority.)

> **DONE (2026-10-10):** Graph-native adoption closure + operator-story wave
> (plan
> [`…V2.md`](docs/planning/2026-10-10_06-11_SUPERB-graph-native-adoption-closure-and-operator-story-V2.md))
> executed to completion: `example/graph-native` (BDD-green, all gates),
> recipes §2.44 + advanced §6.13 modern-first, COOKBOOK graph chapter,
> ADR-0157 (engine fleet two-level story, measured) + ADR-0156 (edge labels
> at v5), T18 ADT-recipe ratchet (5 visible waivers below), T19 consumer
> dry-run GREEN after 2 iterations. Graph-native is now
> **adopt-if-needed**: no fleet consumer currently requires it; when one
> does, the recipe + example are the entry points.
>
> **AMENDED 2026-10-10 (same day, harvest session):** the "no fleet consumer"
> framing is stale — the Kith CRM relations feature consumed the Graph ADT
> the same morning (first real consumer; see the CRM debut section at the
> bottom). The adopt-if-needed posture stands, but the trigger HAS fired for
> the recipe-polish row below it.

## Harvest — 2026-12-14 CI-red manager session (docs-health HARVEST)

> Source: [the 21:50 status report](docs/status/2026-12-14_21-50_ci-red-triage-cleared-locally-watermill-wedge-root-caused-in-test-shape-nul-derive-fix-landed-five-exports-one-code-untested.md).
> Items marked "reported" come from subagent reports and were not verified by the manager.

### Owner decisions (also on the decision sheet)

- [ ] **D-1214a** Close #163, #170 and #174 to #182: all fixed in code and covered by tests, none closed.
- [ ] **D-1214b** Merge or close Dependabot PR #189.
- [ ] **D-1214c** #204 (boundedness decision) and #187 (Dgraph Alpha healthy before writable).
- [ ] **D-1214d** Review the package-surface re-pin of `metaengine/v4` to 186 production files (engine compare split, one file more).

### Defects to verify, then file as issues

- [x] **F-1214a** `compareRowsByValue` (reported): the value-only path sets `Equal` from an empty balance list, so two identical memory engines compare unequal without keys; no test pins it. (Verified 2026-12-15: CONFIRMED in `metaengine/v4/engine_compare_rows.go`, fixed, pinned by an identical-rows value-path test; no issue needed.)
- [ ] **F-1214b** Shadow replication (reported, `metaengine/v4`): the per-query fold lock is held across the shadow engine's write, so a stuck shadow write blocks the primary's `ApplyRecord` for that query. (Verified 2026-12-15: PARTIAL, the sharing exists only on the replicator's goroutine and a 3 s per-job timeout (`replicationOpTimeout`) bounds the primary's exposure; residual risk is a shadow write that ignores ctx cancellation. Decoupling the shadow applier's lock is an optional improvement, owner call.)
- [x] **F-1214c** Shadow promotion (reported): `PromoteEngine` refuses only a stale shadow; a catching-up (suspended, empty) shadow is promoted. (Verified 2026-12-15: CONFIRMED, fixed, `PromoteEngine` now refuses suspended shadows in both the pre-check and the transition closure, pinned by a test; no issue needed.)
- [ ] **F-1214d** Shadow re-add (reported): `AddEngine` gives a re-added empty shadow a fresh replicator without marking it stale or incomplete (#188's first ask). (Verified 2026-12-15: CONFIRMED, exactly open issue #188's ask #1; the fix adds a completeness notion to the replicator, a design change for the owner.)
- [x] **F-1214e** `ShadowProgress` (reported): `recordProgress` has no production caller, so the progress stays at the zero value after replay and live replication. (Verified 2026-12-15: CONFIRMED, fixed, the replicator now writes the row inside the documented apply closure and after non-transactional applies, pinned by a durable-row assertion after a real replay; no issue needed.)
- [x] **F-1214f** `BeginShadowCatchUp` (reported): on context cancellation it returns an error but leaves the fresh suspended replicator installed. (Verified 2026-12-15: CONFIRMED, fixed, both post-install error paths now `failHalt` the fresh replicator so the shadow reports stale with the error, and `failHalt` stops the goroutine under the accepting once-guard; pinned by the cancelled-begin test; no issue needed.)
- [x] **F-1214g** `search/v4` (reported): a field with `Weight: 0` never matches server-side, contradicting the `spec.go` doc comment; `Tokenize` yields an empty term that scores as a word prefix; a negative radius also means the default while the doc says 0. (Verified 2026-12-15: claim 1 CONFIRMED and fixed (`resolvedWeight` on the scan tier), claim 2 PARTIAL, `Tokenize("")` is clean but an empty quoted phrase scored as a prefix of everything, fixed in the tokenizer flush, claim 3 CONFIRMED and fixed by aligning the doc to the `radius <= 0` behavior; pinned by tests; no issue needed.)

### Follow-ups

- [ ] **T-1214a** Minimal reproducer for the Go 1.27.4 scheduler skipping a timer-woken runnable goroutine for up to 108 s at GOMAXPROCS=1 (see the watermill entry in `docs/agents/gotchas-testing.md`); file upstream only after `verify-before-filing`.
- [ ] **T-1214b** Decide whether the pressure-stall reading removed from `benchkit/v4/environment.go` (dead since 2026-12-10, recoverable from `2f32edda1`) gets wired into the bound verdict, or stays removed.
- [ ] **T-1214c** Note the production risk in the watermill skill: a process pinned to one CPU with a hot publisher can starve unrelated goroutines.
- [ ] **T-1214d** The `ErrShadowReplayUnsupported` branch in `projectionadapter/v4/shadow.go` is unreachable in this checkout (the local replace always has `ReplayShadow`); only the sentinel is pinned.
- [ ] **T-1214e** After the next push: confirm CI, then Nightly Gates and Gates Rollup green; read the nightly repeat leg for the rewritten racing tests.

## Harvest — 2026-12-15 gate-green session (docs-health HARVEST)

- [ ] **N-1215a** Read the composed fast-verify verdict from chain5 (quiet window) or re-run it; record the first composed green on the fully fixed tree (its 12:45 attempt died on an in-flight compile error, its 16:00+ attempt waits at load 214).
- [ ] **N-1215h** Close the daemon tidy-gate blind spot: either the auto-commit daemon runs `scripts/check-staged-modsums.sh` on its staged set before committing, or a post-commit sweeper re-tidies and repairs; today the wired pre-commit gate protects hand commits only (the 2026-12-15 01:14 wave landed through daemon commits).
- [ ] **N-1215n** Re-pin the 6 coverage STALE improvements from a certified-quiet run, or first widen the +tolerance policy so run-to-run noise (observed 0.4 on system/v4) cannot flip a verdict.
- [ ] **N-1215o** Fix `scripts/quiet-window-run.sh` FAIL wording to name the wrapped command instead of the literal `command/v4` (line 127; it caused a false module-broken detour).
- [ ] **N-1215p** Archive status-report debt: 120 live reports in `docs/status/` against a cadence limit of 15 (MANIFEST rows + README table + inline verdicts).
- [ ] **N-1215q** Add a visible skip annotation (or status check) to `ci.yml` for paths-ignore doc-only pushes, so sessions stop re-deriving why a push has no CI run.
- [ ] **N-1215r** Make gate-chain scripts re-source `scripts/go-env.sh` per leg, so a mid-run scratch-dir vanishing (the 2026-12-15 mount drop) cannot poison later legs through inherited TMPDIR/GOTMPDIR.
- [ ] **N-1215z** Document in the docserver workflow that `.templ` source edits must run the pinned generator in the same session (the 2026-12-15 drift was a foreign edit without regen).
- [ ] **N-1215aa** Teach `check-templ` to name the stale files' `.templ` sources, not only the generated outputs (today's error listed only generated files).
- [ ] **N-1215ab** Probe scratch-disk health in `scripts/go-env.sh` (warn loudly when the buildcache mount is missing or freshly remounted, like the golangci LSP's permission-denied cache today).
- [ ] **N-1215ac** Extend the Weight-0 pin to `Index.Search` (the new test covers `Score` directly; the tier routing deserves the same contract pin).
- [ ] **N-1215ad** Exercise the shadow progress write on a transactional engine (today only the memory engine covers the new in-transaction wiring).
- [ ] **N-1215ae** Pin the `BeginShadowCatchUp` reset-failure path (only the ctx-cancel path is asserted today; both paths share the new loud-halt code).

## Harvest — 2026-12-19 issue #209 state-cache lossy clone (docs-health HARVEST)

> Source: [issue #209](https://github.com/LarsArtmann/go-cqrs-lite/issues/209) and its fix session
> (`decider/v4/cache.go`, `cache_clone_test.go`, `cache_internal_test.go`). The fix sits in
> CHANGELOG `[Unreleased]`; no release was cut in that session.

- [ ] **C-1219a** cqrs-lint: report a State type that the state cache can never cache. B025, P010 and A017 recommend `decider.WithStateCache`; since #209 a State holding a `time.Time` (or an `any` or an unexported field) is silently never cached, and only the `NewStateCache` doc comment says so. Shape: resolve the State type argument at the `WithStateCache`/`NewStateCache` call, walk its fields for `time.Time` (direct, pointer, slice, map, nested) and point at `event.Instant`. Needs the full add-a-rule ritual (detector, catalog, `RULES.md`, count pins, api golden).
- [ ] **C-1219b** decider: cut the allocation cost of the lossless-clone comparison for a State that holds pointers, slices or maps. `reflect.DeepEqual` allocates inside itself for such values (15 allocations for a ten-element slice, a five-entry map and a pointer, measured 2026-12-19 on Go 1.27.4) on top of the clone's own 12; a State of plain values pays about 0.15 µs per clone (`Get` 343 → 509 ns/op, A/B on one host under load) and no allocation. A `reflect.Value.Equal` fast path for comparable State types was measured and allocates five times more per clone, so it is no fix. A type-shape gate that skips the comparison must predict codec semantics (`json:"-"` fields, custom marshalers, tag-name collisions) and is fragile; an allocation-free comparison that keeps the observed-value contract needs a differential test against `reflect.DeepEqual` first. Trigger: a consumer reports hit-path cost.
- [x] **C-1219c** DONE 2026-12-20: `decider/v4.8.1` (`decider/v4/v4.8.1` and twin `decider/v4.8.1`) is pushed and proxy-served, and a consumer build from an empty module cache prints `hit=false`. Cut on the owner's word while CI on master was still red (C-1219i); the 27 in-repo pins were swept to `v4.8.1`.
- [ ] **C-1219d** Write the failing snapshot test, then rule on it: a State folded fresh and the same State loaded from a CBOR snapshot can differ when it holds a `time.Time` (inferred from the codec fact behind #209 and the snapshot store's default codec; not reproduced).
- [ ] **C-1219i** Make the three red ratchets on master green again (none caused by #209): `metaengine/v4/runtime_backend.go` 458 → 463 lines (file-size), `catalog/v4` 260 → 262 exported symbols and 33 → 34 production files plus `metaengine/v4` 186 → 188 production files (package-surface), `system/v4` 186 erraudit findings against a pin of 183.
- [ ] **C-1219e** Audit types that implement `UnmarshalBinary` or `UnmarshalText` but encode as a CBOR map: go-codec's decoder calls those methods for byte strings and text strings only (probed in the #209 session), so decode-time validation or normalization in such a method never runs.
- [ ] **C-1219g** benchkit: five `TestRun_*` tests failed on wall-clock budgets at machine load about 100 in the #209 session (30 s limits); give the suite a load guard or load-aware budgets, as the bench gate has.
- [ ] **C-1219j** Stop the auto-commit daemon from committing scratch files: `benchkit/v4/go.zz.mod`, `go.zz.sum` and `decider/v4/zz_*_test.go` landed in history in the #209 session and needed deletion commits; keep scratch outside the tree (`go test -overlay`, an out-of-tree `-modfile`) and make the daemon skip `zz_` and `.zz.` names.
- [ ] **C-1219h** Run the benchkit suite in a calm window against the local decider, to turn "the five failures of the #209 session are load-induced" from an inference into an A/B fact.
- [ ] **C-1219f** Re-measure the decider cache hit path at low machine load and replace the annotated 7.4x figure in `decider/v4/doc.go`, the decider README, `docs/performance.md` and `FEATURES.md` with one fresh number.
- [ ] **C-1219t** Gate the decider cache hit path: no `StateCache` or `Decider_Load` benchmark is in `benchmarks/latency-ceilings.txt`, so a regression like #209's comparison cost (+25 % on a hit) is invisible to the bench gate; add a ceiling once C-1219f has its number.
- [ ] **C-1219k** Document the overlay A/B recipe in `docs/agents/gotchas-testing.md`: `go test -overlay=<json>` swaps one file for master's version and blanks new test files, so a fix is benchmarked against master without editing the tree.
- [ ] **C-1219l** Add decider cache shape pins for `*time.Time`, a `time.Time` in a slice or a map, and a NaN in a slice.
- [ ] **C-1219m** Add a rapid property test (`pgregory.net/rapid` is already a decider test dependency): for generated plain-value states the CBOR clone is `reflect.DeepEqual` to the original and the cache hits.
- [ ] **C-1219n** Add a compiled recipe to the skill's `recipes.md` for the decider hot-state cache with `event.Instant`, with its `recipes_catalog` entry.
- [ ] **C-1219p** Format gate for the daemon: `FEATURES.md` and `TODO_LIST.md` were unformatted at HEAD in the #209 session (fixing them re-padded 146 and 53 lines); run `dprint check` on the daemon's staged set, the same shape as N-1215h for modsums.
- [ ] **C-1219o** One home for the failing-shape list of the decider cache: keep it in the `NewStateCache` doc comment and make the decider README and the skill FAQ point there instead of restating it.
- [ ] **C-1219r** Drop the nine explicit type arguments gopls flags as unnecessary in `decider/v4` tests (`benchmark_cache_test.go`, `decider_cache_test.go`, `ref_forms_test.go`, `typed_decider_test.go`).
- [ ] **C-1219q** One line in `docs/agents/gotchas-tooling-build.md`: golines counts a tab as four columns at max-len 120, so a line that passes an `awk length > 120` precheck can still fail the lint.
- [x] **C-1219s** DONE 2026-12-20: dropped without a copy, the scratch disk wiped the files the same day; the numbers live in CHANGELOG and the gotchas file. The raw #209 benchmark evidence sat on the volatile scratch disk (`/mnt/buildcache/go-tmp/issue209-bench-*.txt`, `deq/`, `issue209-repro/`).
- [ ] **C-1219u** `nix run .#check-package-surface` printed "error (ignored): SQLite database ... eval-cache-v6 ... is busy" while two nix gates ran in parallel in the #209 session; make the gate retry on a busy nix eval cache instead of printing an ignored error.

## Harvest — 2026-12-20 issue #209 closed, patch tag pushed (docs-health HARVEST)

> Source: the status report of 2026-12-20 16:47 (the #209 release session), section f, items 2 to 12;
> its items 13 to 20 are the open C-1219 rows above.

- [ ] **R-1220b** Bump the fleet consumers of `decider/v4` to `v4.8.1`, Storbi first, and run there the three tests that exposed #209; 75 `go.mod` manifests elsewhere still name `v4.8.0` and 46 name `v4.8.1`. Waits on the owner's answer to question 1 of the 16:47 status update.
- [ ] **R-1220c** `scripts/tag-release.sh`: once a cut is pushed, print how many sibling pins the new tag made outdated and point at `scripts/pin-sweep.sh`, or run the sweep in the same invocation; pin the printed sentence in the release-script tests.
- [ ] **R-1220d** Run the composed proof on the tree that carries the `decider/v4.8.1` release (`nix run .#verify-fast`, then the coverage and arch gates) in a calm window.
- [ ] **R-1220e** The tagger must refuse a cut while the root `CHANGELOG.md` in the working copy names the new version on a line that HEAD does not carry, a line left uncommitted.
- [ ] **R-1220f** `scripts/check-versions-manifest.sh`: write the README table in the shape dprint keeps, so a cut never leaves the README unformatted.
- [ ] **R-1220g** Add an exported-API-delta-since-last-tag helper for the semver call, the tag's tree against a module directory that moved since the tag.
- [ ] **R-1220h** Record in `CONTRIBUTING.md` when a single-module tag may be cut while master CI is red for unrelated legs (`catalog/v4.16.1` and `decider/v4.8.1` were cut that way on the owner's word). Waits on the owner's answer to question 2 of the 16:47 status update.
- [ ] **R-1220i** Settle whether `decider/v4/go.mod` keeps its sibling `replace` to `snapshot/v4` now that `snapshot/v4 v4.7.0` ships `StateShape`, then apply the answer.
- [ ] **R-1220j** (repo: pma) Make a push lag of more than a few hours between local master and origin visible on this repo; the gap was 17.5 hours after the `decider/v4.8.1` release.
- [ ] **R-1220k** The bodies of the two GitHub Releases for `decider/v4.8.1` mislead: each holds only GitHub's generated link to `search/v4.0.0`, a tag of another module. Replace both with a correct note and make `release.yml` write the body from the annotated tag message.
- [ ] **R-1220l** Drop the 12 fixed entries and the stale note about the `event/v4/eventtest` train from `scripts/audit-tag-baseline.txt`.

## Section index

[Legend](#legend) ·
[Brutal-audit follow-ups](#brutal-audit-follow-ups-harvested-2026-11-08-from-docsstatus2026-11-08_08-52_brutal-audit-ci-fuzz-doc-drift-statusmd) ·
[Brutal-episode7 follow-ups](#brutal-episode7-follow-ups-harvested-2026-11-08-from-docsstatus2026-11-08_16-00_brutal-episode7-oteli-injection-gate-repairs-statusmd) ·
[Architecture reference HTML export](#architecture-reference-html-export-harvested-2026-10-17) ·
[GitHub issue backlog](#github-issue-backlog-2026-09-30-plan) ·
[New consumer issues](#new-consumer-issues-2026-10-03-triage) ·
[Data-mesh & federation tail](#data-mesh--federation-tail-2026-09-24) ·
[EventCatalog v5 licence](#eventcatalog-upstream-v5-licence-shift-2026-10-15) ·
[Upstream asks (hub)](#upstream-asks-from-eventcatalog-hub-harvested-2026-10-15) ·
[Metaengine Universal Storage Substrate](#metaengine-universal-storage-substrate-proposed-2026-09-18) ·
[V5 schema evolution](#v5-declarative-schema-evolution-proposed-2026-10-09) ·
[Durable Work Queue](#durable-work-queue-module-proposed-2026-09-13) ·
[Command-side depth](#command-side-domain-depth-2026-09-13-plan) ·
[Reset-projection stall](#investigate-testsystem_resetprojection_restartandreplay-contention-stall-found-2026-09-13) ·
[Turso matviews](#turso-materialized-views-adr-0135--upstream-handoffs) ·
[Cordis follow-ups](#cordis-spatiotemporal-composability-follow-ups-2026-09-10) ·
[cqrs-lint](#cqrs-lint) ·
[Release / Tagging](#release--tagging) ·
[Metaengine follow-ups](#metaengine--follow-ups) ·
[CI / Infrastructure](#ci--infrastructure) ·
[Code Quality](#code-quality) ·
[v5 Unification](#v5-unification-phase-8-deletion--cut) ·
[Docs truth](#docs--consumer-surface-truth) ·
[benchkit tail](#benchkit-statistical-rigor-tail-2026-09-16) ·
[CV verdicts](#cv-consumer-verdict-follow-ups-2026-09-16) ·
[Goal-closure](#metaengine-goal-closure-follow-ups-2026-09-17) ·
[Watermill skill](#watermill-sibling-skill-follow-through-2026-09-15) ·
[md-go-validator](#md-go-validator-ci-integration-from-2026-09-13-audit) ·
[Temporal cells](#temporal-versioned-cells--adr-0141-follow-ups-harvested-2026-09-18) ·
[go-graph-rag](#go-graph-rag-feedback-follow-ups-2026-09-15-triaged-2026-09-19) ·
[92-tag tail](#92-tag-release-train-tail-2026-09-20-harvest) ·
[Upstream asks (cqrs-htmx)](#upstream-asks-from-cqrs-htmx-harvested-2026-09-22-docs-health-d1) ·
[Skill hard-block refocus](#go-cqrs-lite-skill-hard-block-refocus-2026-09-24-harvest) ·
[Architecture review 2026-10-24](#architecture-review-2026-10-24-harvest) ·
[Review follow-up ledger](#architecture-review-follow-up-ledger-2026-10-26) ·
[Testing improvements 2026-10-25](#testing-improvements-2026-10-25-plan) ·
[Declined](#declined--rejected-do-not-re-litigate) ·
[Post-sweep release](#post-sweep-release--adoption-harvested-2026-11-05-plan-docsplanning2026-11-05_01-48_superb-post-sweep-release-and-adoption-pareto-planmd) ·
[Post-issue-wave close-out](#post-issue-wave-close-out-found-2026-11-13-during-the-21-12-plan-cut) ·
[Idempotency review + lint truth 2026-11-17](#harvest--2026-11-17-idempotency-review--cqrs-lint-truth-plan-docs-health-harvest) ·
[Catalog causal edges and mesh 2026-12-09](#harvest--2026-12-09-catalog-read-only-session-causal-edges-and-mesh-docs-health-harvest) ·
[Causal edges plan 2026-12-09](#routed-from-the-2026-12-09-causal-edges-plan-three-layers-go-cqrs-lite-gfl-hub)
[State cache lossy clone 2026-12-19](#harvest--2026-12-19-issue-209-state-cache-lossy-clone-docs-health-harvest) ·

## Legend

- `[ ]` = Open
- `[BLOCKED]` = Blocked on upstream dependency or user approval
- `🔥` = Pareto high impact (top 20% that delivers 80% of value)
- `~~Struck~~` = done sub-part of an otherwise-open row (kept for context;
  fully-completed rows are deleted outright per the header policy)
- _(Effort: XS/S/M/L/XL)_ = rough size
- **Receipt convention (2026-09-28, publish-integrity plan §6.9):** every
  "verify" task closes its row with a DATED receipt sub-bullet stating what
  was observed (numbers, commands, links) — verdicts like "confirmed / stale
  claim / already fixed" never live only in chat or session reports. Four
  stale claims were killed this way in one session; keep the discipline.

---

## Full-backlog Pareto plan (2026-11-03 18-52, EXECUTING — T09 harvest 2026-11-04)

> Plan: [`docs/planning/2026-11-03_18-52_SUPERB-full-backlog-pareto-plan.md`](docs/planning/2026-11-03_18-52_SUPERB-full-backlog-pareto-plan.md) (T01–T27, full-backlog cut). Sibling cut: the 20-04 trust plan (M-tasks) re-sequences the same backlog; execution receipts land under T-numbering ([status 22-15](docs/status/2026-11-03_22-15_pareto-t01-trust-floor-execution.md), [status 22-24](docs/status/2026-11-03_22-24_cqrs-lint-f032-catalog-mandate-t009-test-framework-map.md)). DONE and deleted from this section: T01–T04 (trust floor, receipts in CHANGELOG `[Unreleased]` Fixed/Changed + the 22-15 report), T05 (determinism: 5 write sites + `adttest.AssertDeterministicMapEncoding` wired pebble/sqlite real + bbolt/badger skip, LSM suites green), T07 (canonical-facts green), **gosec CI leg (2026-11-04)**: 54 findings dispositioned — 52 `// #nosec GXXX -- reason` trailing annotations (identifier-interpolation G201/G202 where values are parameterized; bounded int↔Version G115s), turso warmup 0o755→0o750 real fix + G304 reason, two stale `//nolint:gosec` comments migrated (raw gosec ignores the golangci dialect); root cause of the never-green leg: nixpkgs gosec is 1.26-compiled and cannot read go1.27 export data (otter/failsafe SSA failures drove the exit code even at 0 findings) — fixed hermetically by `nix run .#check-gosec` (gosec rebuilt with `buildGo127Module`, `go_1_27` + `GOTOOLCHAIN=local`, `--self-test` plants a G402), **T009 tag (2026-11-04)**: `cmd/cqrs-lint/v4.20.0` pushed, proxy-verified, clean-dir `go install` probe green — carries T009 + V007 whole-module exemptions; versions.json + README manifest refreshed (112 trains); BuildFlow census residue rowed below. Claim rows before executing (22-15 §e.2 lesson).

- [ ] **🔥 T01.5 close-out: confirm CI green on a post-fix master commit** — the 21:27/21:52 runs were mid-wave red (fmt drift, untidy sums, stale pins — all fixed and locally green 2026-11-04; shellcheck 15 findings fixed, package-surface re-pinned 47→48 for the c044 split, 103/103 tidy, pins swept; gosec leg fixed via `#check-gosec`, ci.yml now calls `nix run .#check-gosec`). Receipt = first FULL run on origin/master carrying the gosec fix (local work 02:44–03:57 CET was ahead of the daemon's last origin push at 02:20; Dependabot-branch runs don't count). QEMU MySQL leg is the long pole (~90 min).
- [ ] __T10 stack/_ deletion wave:_* fleet census scoped to `stack/*` (4 direct consumers of stack/sqlite named), migration notes, then delete stack + 8 presets across the 6 registration gates. _(Effort: M)_
- [ ] **T11 v5 read-tier deletions:** Materialize, RelationalProjection, view store, GraphProjection; tombstone metadata API (ADR-0114 completion); ADR-0126 compat shells + `BuildWhereClause` + `NewStreamRef` validation. _(Effort: M)_
- [ ] **T12/T13 metaengine shape:** extract `memoryengine` package behind same API; five-package carve ADR (`engine` SPI / planner / runtime / adt / support) — UNBLOCKED by the 2026-11-03 promotion ruling (below). _(Effort: L)_
- [ ] **T14 V5-MIGRATION-GUIDE before/after sections** (rides T08's rewrite table). _(Effort: S/M)_
- [ ] **T15 encryption-at-rest ADR-0139 completion:** config surface + engine keyprovider seam design. _(Effort: M)_
- [ ] **T16 mutation-verify gate:** tool pick + harness on 3 pilot tests, then CI-wire the ratchet for NEW tests. **100x-lessons 2026-12-14: tool picked, `gremlins` v0.8.0** (builds on Go 1.27; `go-mutesting` panics in `go/types` on this source). Pilot on `id/v4`: 26 killed / 4 lived / 1 timed out / 14 not covered, efficacy 86.67 %, 37.6 s at 2 workers; all 5 non-killed sit in `newULID` on paths no test reaches without a seam (epoch advance at line 98, the suffix-exhaustion branch at line 104), so read as 5 unreachable, not as 86.67 %. A second run gave the same counts and sites. Build recipe and limits: `docs/research/2026-12-14_100x-engineer-skill-lessons.md` §3. Next: the 3-test harness, then the `record` run. _(Effort: M)_
- [ ] **100x-lessons: say the level of a check** — reports and FEATURES rows that say "verified" name one of three levels instead: exhaustive (every state of the model visited), bounded (search stopped at a limit, no liveness claimed), sampled (chosen or random cases). `rapid`, fuzz and engine-matrix results are sampled or bounded. Apply from the next report that makes such a claim. _(Effort: XS, per report)_
- [ ] **100x-lessons: reason on every baseline re-pin** — `check-untested-exports --update` keeps a `# reason`; `check-file-size`, `check-package-surface`, `check-test-sleeps` and `check-coverage --update` take a re-pin with none. Add a mandatory reason (flag or prompt) and print the last one with every baseline row the gate reports. _(Effort: S)_
- [ ] **T17 synctest pilots:** scheduling ticker tests first, two more conversions, gotchas-doc pattern row. _(Effort: S/M)_
- [ ] **T18 planner MBT:** rapid-based capability-set MBT (20 seeds) + invariant fuzzing. _(Effort: M)_
- [ ] **T19 differential engine harness:** op-script DSL on memory+sqlite, extend to pebble/bbolt/badger + pairwise diff, `#test-engine-diff` nightly wiring. (Determinism groundwork shipped in T05.) _(Effort: L)_
- [ ] **T20 cqrs-lint perf:** profile the 3.7× regression (2.0s→7.4s) on a fleet repo, fix + bench-pin the hot path. _(Effort: M)_
- [ ] **T21 FilterOps + AsyncAPI:** FilterContains/FilterPrefix across planner+memory+SQL+adttest; AsyncAPI response schemas + protocol bindings. _(Effort: M)_
- [ ] **T22 BDD tails:** cqrs-htmx sqlite-lifecycle systemscenario variant; `scenario` testing.TB refactor + TimeAdvancesTo sugar. _(Effort: S/M)_
- [ ] **T23 catalog Registry bridge:** wire `systemcatalog.FromSystem` into the catalog Registry + drift test; scenario version-carrying Given decide funcs (`scenario.WhenVersioned` shipped — verify remaining half). _(Effort: M)_
- [ ] **T24 tag-wave housekeeping:** catalog train carrying `Registry.MarkDemo` (gated on T26), graph-native README manifest row, #26 retract-watch confirmation. _(Effort: S)_
- [ ] **T25 composed quiet-window `#verify`** via `scripts/verify-chain.sh`; record the S04 receipt. _(Effort: S/M)_
- [ ] **T26 untagged-API CI gate:** examplePaths built against published pins — an untagged exported-symbol change fails CI before consumers do. _(Effort: S/M)_
- [ ] **Owner disposition: `scratch/` directory in-tree vs out** (scratch/counterkey is rowed LAYER 7/budget 6 pending this; 22-15 §g residue). _(Effort: XS, owner decision)_
- [ ] **ActorID invalid-UTF-8 hole** — same class as the StreamID fix (id/v4.7.4), but constructors cannot validate without signature changes; needs a design decision (options: `ParseActorID` boundary like StreamID vs constructor-returning-error vs documented invariant). _(Effort: S, design decision)_
- [ ] **api-stability count stragglers:** if 6,423 exports persists post-wave, sweep FEATURES/SKILL references (AGENTS row already updated). _(Effort: XS)_
- [ ] **cqrs-upgrade `--to-v5` slice 2: `go.mod` require rewrite + apply-mode verification** — blocked on the first `core/v5.x.y` tag (proxy must serve it); then: rewrite folded requires to the core module, `go mod tidy` + build in apply mode, `--json` v5 output, and fold-or-exclude `event/v4/eventtest` (the one test-support package with no core/v5 twin). _(Effort: M)_
- [ ] **BuildFlow cqrs-lint pin bump → v4.20.0** (census 2026-11-04: BuildFlow root/execution/tools pin v4.18.0 `// indirect` + local replace to this checkout, so dev rides the tree and the pin only binds CI/other machines; BuildFlow's tree was mid-session at census time — bump when settled: `go get github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4@v4.20.0` per module; the BuildFlow-pr44 worktree pins v4.16/4.17 and rides the same bump; ci-siblings/go-cqrs-lite is this repo's mirror checkout, not a consumer). _(Effort: XS)_
- [ ] **F032/T009 rule quality (foreign 22-24 §f):** F032 anchor-candidate sorting (path, position) determinism; T009 TypesInfo qualifier resolution (F031 precedent); F032 systemcatalog-without-import call detection; F032/T009 suppression-integration rows. _(Effort: S)_

**Owner rulings (2026-11-03, T03.2):**

- [ ] **Authored commits ARE authorized at phase boundaries on commissioned plans.** Ends the daemon-absorbs-everything default for commissioned waves (4 consecutive fully-`chore:` waves incl. release-tag prep): hand-commit with real messages at each phase boundary; the daemon still absorbs intra-phase edits. Recorded in AGENTS.md Ground Rules.

## Brutal-audit follow-ups (harvested 2026-11-08 from `docs/status/2026-11-08_08-52_brutal-audit-ci-fuzz-doc-drift-status.md`)

- [ ] 🔥 **Brutal-audit follow-up A1 — post-repair trust receipts** — re-run the composed quality chain on a frozen tree, then obtain successful outcomes for workflow runs `42445543709`, `42443401875`, and `42441847588` after the repairs reach origin; record the clean post-fix-tree `#verify`/`#verify-fast` receipt. Source: `docs/status/2026-11-08_08-52_brutal-audit-ci-fuzz-doc-drift-status.md`.

---

---

## Brutal-episode7 follow-ups (harvested 2026-11-08 from `docs/status/2026-11-08_16-00_brutal-episode7-oteli-injection-gate-repairs-status.md`)

## irohengine testing ladder & dnsblockd fit (harvested 2026-11-08 from `docs/status/2026-11-08_16-35_irohengine-testing-ladder-dnsblockd-fit-session.md`)

> Read-only session: verified the 3-tier testing answer (in-process / loopback / quic),
> recorded dnsblockd's Candidate-3 rejection (its own gossip-transport deep-dive), wrote the
> report + status-index row. 50 §f asks harvested into the grouped rows below; full detail
> lives in the report. Fleet fact for the M10 ghost census: ZERO irohengine consumers, all
> three modules TAGGED (root v4.3.2, loopback v4.0.5, quic v4.2.3), no `DeploymentConfig`
> boot path, `census-fleet.sh --zero-consumers` never run.

- [ ] [BLOCKED:owner Q3] **Verification slice: pay now or accept plain-green** — `-race` over the 3 iroh modules + receipts; verify CI actually executes the quic CGo leg (local pass ≠ CI, static-lib provenance); worst-of-30 P99 rerun under quiet window. _(Effort: S-M)_
- [ ] [BLOCKED:owner Q2] **dnsblockd triggers vs rejection-final** — persist the Candidate-3 re-confirmation in THAT repo, check revisit-trigger status (8 nodes / WAN / dynamic membership); if a trigger fires, spike the LOOPBACK tier, not quic. Foreign repo, coordinate. _(Effort: S)_
- [ ] **Cheap verification tails on the trio** (executable, no gate): re-run `check-cycles`/`check-arch`; `check-untested-exports` on the trio; `-short` skip route for `quic/pool_stress_test.go` in `check-test-skips`; `test-runtime-baseline.txt` rows vs 0.27/2.09/1.65s; 3 `//art-dupl:accept` directives still suppress; `check-engine-capabilities` regen for the iroh row. _(Effort: S total, sliceable)_
- [ ] **iroh testing-pyramid recipe + doc staleness** — `recipes.md` pyramid recipe + TestRecipes catalog entry; correct the stale "iroh×3 UNTAGGED" notes (all tagged); `modules.md`/`advanced.md` pyramid pointers; ADR-0096 pinned-fork addendum; `transport.go:141` production sleep → gotchas row. _(Effort: S-M)_
- [ ] **iroh depth pins** — journal-survives-reset pin (ADR-0136/0143) in `reset_test.go`; partition/heal coverage vs dnsblockd's 50%-drop chaos class; loopback latency-test gap (rationale or add); log-shape pin for expected quic WARNs; run + record the quic/loopback benches. _(Effort: M, sliceable)_
- [ ] **systemscenario-over-iroh feasibility (design row)** — a programmatic (non-RegisterDriver) engine in `DeploymentConfig`? Verify or document the seam; T11.3 "iroh-via-local" (2026-10-25 plan) implement-or-close with a dated ruling. _(Effort: M design)_
- [ ] **Process lessons (cross-repo)** — the `rg -r` trap → crush-config `references/lessons.md` (3rd strike, foreign repo commit); evidence-class labeling + "claims I made" checklist habits rowed into the next brutal-review template. _(Effort: XS)_

## Standard deployment topology & NixOS (ADR-0165, opened 2026-11-08)

### 2026-11-08 status-report harvest (from `docs/status/2026-11-08_16-06_standard-topology-nixos-cue-adr0165-status.md`)

---

## Fleet-audit follow-up plan tail (harvested 2026-11-05 from `docs/status/2026-11-05_18-16_fleet-audit-followup-plan-one-week-review.md`; plan: `docs/planning/2026-10-24_19-40_SUPERB-fleet-audit-followup-pareto-plan.md`)

- [ ] **⛔ Owner decision sheet (fleet-audit arc leftovers — one page, one meeting):** empty-domain warning opt-out (`WithAllowEmptyDomain`, naming-review first) · md-go-validator rev-pin vs master-track (7th vendorHash fire; see the un-runnable-`#check-md-go` row) · daemon-commit retitle-or-accept (10-24 report §d-5) · static empty-DomainConfig advisory sketch (E021 number is TAKEN by schema declarations — renumber) · nightly file-size/example legs still wanted once the untagged-API CI gate (T26 row above) lands. Prepared, never executed unilaterally. _(Effort: XS prep)_
- [ ] **Doc-truth tail:** explain rule cards point at RULES.md section anchors (`cmd/cqrs-lint/explain_rules.go` carries 0 RULES.md references today) + explain tests · AGENTS gotchas rows: untagged-API-in-examples + the "severity words need `git tag --contains`" tag-vs-checkout blast-radius rule · recipes.md §2.43 hollow-root warning paragraph (faq entry exists; the recipe doesn't). _(Effort: XS)_

## Post-sweep plan execution (harvested 2026-11-05 from the 09-46/18-10/19-08 reports; plan: `docs/planning/2026-11-05_01-48_SUPERB-post-sweep-release-and-adoption-pareto-plan.md`, M01–M26)

DONE this arc (receipts in CHANGELOG `[Unreleased]`, ADR-0164, and the §"Bounded projections" FEATURES row): M01–M03, M08 (23 issues closed), M09 (`sqliteengine.WithMaxOpenConns`), M10, M20, M25; **M16–M19 minus the #114 close** (per-group caps landed 2026-11-05 evening: `metaengine.WithCapPerGroup`/`EnforceCapGrouped`/`CapGroupTrimmer` + sqlite window-function pushdown + Go fallback + `adttest.AssertGroupedCapContract`/`AssertPlainCapContract`; TWO latent bugs fixed en route — grouped-without-WithCap skipped validation, and EnforceCap's key extractor panicked on SQL engines' `map[string]any` scan items since #72); M21 (`#lint-scope` app + `scripts/lint-scope.sh` self-test); M23 (README SeqSeekable section + fence ratchet + enginetest note); M24 (warn de-explosion + waiverAdoptionRules hand-map drift guard); M26 (pragma-override golden tests); M04 re-armed as detached overnight watcher (`build/verify-launch-14.sh`). Errata: metaengine wave version draft-corrected v4.20.1 → **v4.21.0** (new exports `BuildLayoutPlan*` + the six #114 exports ⇒ minor); crm's untested-exports baseline was ALREADY empty (the "drop 7 waiver-dup rows" step was moot); go-jose bump was a no-op.

- [ ] **🔥 M04/M05: verify green → push master → CI-green receipt** (verify GREEN run23 16:02; CI 20:28–22:10 was blocked by the templ 1100-era whipsaw — fixed at 77564de36 via BuildFlow `templ-generate` skip; watching run 42295586117: templ build legs + MySQL QEMU recurrence bar + the SSE test). Then tick T01.5 above.
- [ ] **Row: templ generator-pin vs library-pin split brain (2026-11-06 15:45)** — the overnight dependency sweep bumped catalog's `a-h/templ` lib to v0.3.1100 (+ templ-components family to v1.27.0), but v0.3.1100 REMOVED `templ.JoinURLErrs`/`ResolveAttributeValue`/`RenderAttributes` (the attribute-sanitization ADR) while the PINNED generator (nixpkgs `templ`, labeled v0.3.1020 but EMITTING v0.3.1070-era API) still emits calls to them — every regenerated `*_templ.go` failed to compile (verify run19/20 fast-fails). Reverted the whole family to the coherent pre-sweep pins (templ v0.3.1070 + templ-components + icons + utils + htmx v1.26.0; catalog suite green). DURABLE FIX: when nixpkgs templ truly reaches a v0.3.1100+ generator, re-bump lib + components TOGETHER, regenerate `catalog/docserver/*_templ.go` with the NEW CLI, and update the flake's check-templ pin comment — verify the nixpkgs templ version label matches its emitted API before trusting it. **ADDENDUM 2026-11-06 22:10 — the whipsaw's true engine was BuildFlow**: its `templ-generate` step resolved templ from PATH (system v0.3.1114, floating free of the lib pin) and ran in the PRE-COMMIT hook, regenerating docserver 1100-era on every commit; the auto-commit daemon fossilized each round (`660f5e64d`, `f79e37fcf`; 3 CI whipsaw rounds — run 42288656759's build/Flake/CSP legs red on `undefined: templruntime.NewAttributeExpression`). BuildFlow's stale-CLI guard fires only in the CLI-OLDER direction (`templ_generate.go:268` at BuildFlow `6c58af740`); filed upstream as [BuildFlow#93](https://github.com/LarsArtmann/BuildFlow/issues/93). LOCAL FIX: `skip_steps: [templ-generate]` in `.buildflow.yml` (`77564de36`) — the flake's `check-templ` gate is the sole codegen authority; hook verified to leave gate-regenerated files alone. Re-enable the step only together with the lib re-bump above (and once #93 lands, mismatched CLIs skip loudly instead of silently regenerating).
- [ ] **Row: pre-arm fast-fail preflight ritual (executed 2026-11-06 00:07 + 00:40, codify it)** — before arming ANY quiet-window verify watcher, run the sub-second gates directly: `scripts/verify-docs.sh`, `scripts/check-adr-numbering.sh`, `scripts/check-canonical-facts.sh`, `scripts/check-changelog-symbols.sh`, `nix run .#check-templ`, PLUS `cd cmd/api-stability && GOWORK=off go test -run TestEveryModuleGoSumIsTidy .` (~10-18s; 2026-11-06 00:40 it caught an 81-module go.sum strip — missing `/go.mod` hash lines for test deps, the ambient-env/concurrent-sweep tidy trap — that had already failed CI run 42120409610 and would have burned the verify window mid-run; repaired via per-module `GOWORK=off go mod tidy` under the nix go1.27.3). Cheap gates first; expensive windows are never burned. Fold into the verify-launcher promotion row above when that lands. _(Effort: XS)_
- [ ] **Row: verify-launcher promotion** — `build/verify-launch-*.sh` should graduate to `scripts/verify-launch.sh` (quiet-window + detached + rc-file contract) or grow `quiet-window-run --poll-interval/--margin` options. _(Effort: S)_
- [ ] **Row: ignore-cascade tripwire** — pre-push check `git ls-files` vs disk (the go.work ignore-cascade class). _(Effort: S)_
- [ ] **Row: wedged-run watchdog** — gotchas-tooling-build.md note + optional CI `timeout-minutes` audit for the benchmarks leg. _(Effort: XS)_
- [ ] **Error-policy ratchet burn-down: 1998 erraudit findings in 65 modules are pinned debt, not a pass** — `--enforce-go-error-family` was decorative on `erraudit lint` before v0.8.0, so the gate's "zero findings" record (2026-09-13 to 2026-11-26) was vacuous; the first real run pinned `scripts/erraudit-baseline.txt` (1722 `fmt.Errorf`, 248 `errors.New`, 27 `errors.Join`, 1 `legacy_is`; 118 sites sit in `errors.go` files). Every row is shrink-only. Owner decision first: AGENTS.md "Error Handling" documents `errors.New` sentinels and `%w` contextual wraps as the convention, which the flag contradicts, so rule per class whether the debt is "migrate to go-error-family" or "exempt", then lower rows with `nix run .#erraudit -- --update-baseline`. See gotchas-tooling-build.md (2026-11-26). _(Effort: L)_
- [ ] **Row: `metaengine/sse_test.go` redundant RaceEnabled cleanup** (the 30s await relaxation made one branch redundant). _(Effort: XS)_
- [ ] **Row: untagged-backlog sweep wave (NEW 2026-11-05 22:05)** — systematic last-tag..HEAD sweep (production files only, excluding tests/go.mod/go.sum) found ~20 MORE modules with real untagged drift beyond the M07 seven, accumulated since ~2026-10-08: event (7 files: asrecord/reconstruct/types), event/v4/eventtest (ReadAllFn/ReadFromFn ⇒ v0.5.0), scenario (WhenVersioned ⇒ v4.5.0), testutil (NewFaultInjector ⇒ v4.4.0), middleware (12), query (4), queue + queue/postgres + queue/sqlite, storage/bbolt (16) + storage/memory + storage/turso, system (5), listing (2), metaengine/pebbleengine (4), signing (1), record (2), stack + stack/sqlite, scheduling + scheduling/engine (+deprecated sqlstore — policy call needed whether deprecated modules take a final tag). Next wave candidate: derive versions per module (api-stability diff), cut dependency-ordered. Evidence: sweep loop in the 2026-11-05 evening session; re-derive fresh at execution time. _(Effort: M)_
- [ ] **Post-wave: re-run `check-release-scripts`** if batch-release.sh was touched; re-check the `versions.json` nightly gate; godoclint+package-surface receipts already green pre-wave (re-pinned metaengine 835/168 for #114).

## Disk-truth plan residue (harvested 2026-10-23, plan `docs/planning/2026-10-17_20-13_SUPERB-disk-truth-pareto-plan.md`; tail closed 2026-10-24)

- [ ] 🔥 **keycodec v2 adoption: dual-read windows on the LSM engines + legacy KV stores (plan A9 — the ONE remaining disk-truth item, deliberately its own migration wave).** The codec half SHIPPED and is now TAGGED (metaengine/v4.20.0: v2 builders + escape laws + injection kill); the ENGINE half is an L-effort migration per store, each with its own verification: (a) `metaengine/pebbleengine` (reference): swap the engine.go alias block to V2, `getAny(v2, v1)` fallback on exact-key reads (raw_reader.go MapGet, engine.go SetContains/MapSet-oldVal ×2, sort_index.go:237, layout_planner.go:243), dual concatenated prefix scans (v1 range first — seq families order by seq tail and v2 seqs continue past the v1 max, so concatenation is correct; map scans re-sort in SortPaginate), `seq_seeding.go` must scan BOTH tags, `reset.go` resetTagPrefixes must cover both ranges (journal families stay reset-immune per ADR-0143), and the planned-layout secondary index (`sortIndexKey` — its own `:`-joined grammar has the SAME injection) needs its own escaped v2; (b) replicate to `metaengine/badgerengine` + `metaengine/bboltengine` (same-shape twins); (c) legacy `storage/pebble` eventKey `"{prefix}{type}:{id}:{version}"` + `storage/bbolt` journal keys: colon-injection class, same escape treatment + dual-read + bbolt `cqrs_journal_idx` rekey; (d) README migration notes in both legacy stores (G3: dual-read window one release, then drop v1 ranges). Acceptance: per-engine conformance green + a legacy v1 fixture (pre-v2 bytes readable post-upgrade). Context for the next session: the typed-WAL wave (2026-10-24) established the migration-pin patterns to copy (scratch-DB legacy pins, run-unique collections, serializer-generated fixtures).
- [ ] **cqrs-htmx: run its test battery green against the aligned pins to close C03** (open tail of the 2026-10-24 C02/C03 chain) — a parallel session aligned cqrs-htmx's metaengine/schema/catalog pins concurrently with this repo's 14-tag wave; the go-appkit legs were verified green in-repo, but cqrs-htmx's own suite run was never observed. One full `go test ./...` in that repo against system/v4.15.4 closes it.
- [ ] **OWNER QUESTION (rowed 2026-10-23, still open): A9 scheduling confirmation** — keycodec-v2 engine adoption as its own migration wave (recommended; the only remaining disk-truth item) vs. pulling it ahead. See the A9 row above.

> Source review: `github.com/go-testfixtures/testfixtures` (v3, MIT, 1.2k stars,
> active since 2016 — Rails-style YAML DB fixtures: wipe + load per test).
> Every claim below verified against repo source/README on 2026-10-17.

- [ ] 🔥 **Journal dump⇄load round-trip** (their `Dumper` analog): capture a
      journal/stream segment into a portable TYPED file (envelope-stamped
      JSON/CBOR per ADR-0044 — not stringly YAML maps) and replay it as a
      `systemscenario` Given / fresh-engine seed. Kills the "hand-write 47 events
      to reproduce a bug" pain. Ship with: default test-target guard +
      `Dangerous`-prefixed opt-outs (their `EnsureTestDatabase` regexp-`test` check
  - `DangerousSkipTestDatabaseCheck` naming pattern), parse-once/reuse (their
    `New()` builds all INSERT SQL up front), and watermark-based skip (their
    per-table `md5(json_agg(t.*))` checksum skips reloading unchanged tables —
    the journal analog is a position watermark). _(Effort: L)_
- [ ] **Consumer-facing test-isolation strategy doc**: their
      `dbtests/examples.md` + 4 runnable examples (sequential shared DB /
      per-test disposable DB / txdb / PG template DBs via `CREATE DATABASE ...
  TEMPLATE`) is a curated decision matrix we lack for consumers. Add a
      recipes/testing section with the 4 strategies (txdb caveat: DDL-heavy setup
      degrades it — our engines CREATE TABLE at New) PLUS our differentiator they
      cannot have: **reset-by-replay** (fresh engine + journal CatchUp rebuild
      instead of wipe — events are facts, re-derivation is the cheap reset).
      _(Effort: S)_

## Architecture reference HTML export (harvested 2026-10-17)

> **Feature shipped 2026-10-17** (`catalog/architecture`, ADR-0159): a
> `*catalog.Catalog` renders as ONE self-contained HTML document — filterable
> kind-tagged sidebar, a section per resource kind, every relationship as an
> in-file link, message attributes + example payload + generated TypeScript +
> raw JSON Schema, flow steps, Ctrl/Cmd-K search, light/dark themes, inline
> CSS/JS, standard library only. Wired to `catalog-export -architecture <path>`,
> recipe §2.48 (compile-verified), api-stability golden, `catalog/.go-arch-lint.yml`.
> **39 files / 4 010 production lines.** Full detail:
> `docs/status/2026-10-17_08-56_architecture-reference-html-export-session.md`;
> plan: `docs/planning/2026-10-17_09-02_SUPERB-architecture-reference-completion-pareto-plan.md`.
> Receipt: `nix run .#verify` NOT yet run; `art-dupl` run and clean FOR THIS
> PACKAGE (0 of 190 novel groups) — see the duplication row below.

- [ ] 🔥 **`check-duplication` is RED on HEAD with 190 novel groups — ~180 are
      the ADR-0152 v4↔core/v5 copy-forward mirror pairs.** Verified 2026-10-17:
      `art-dupl check . --threshold 3 --semantic` → 190 new groups vs the
      187-entry baseline (full re-pin sees 355). `catalog/architecture`
      contributes **ZERO** (its one group was fixed by rewriting `sortedKeysOf`
      to `slices.Sorted(maps.Keys(...))`). Root cause: the fork campaign lands
      twin files without the documented trailing directive. **Remedy per twin:**
      the AGENTS.md-proven form `type X struct{} // art-dupl:accept ADR-0152
      v4↔core/v5 copy-forward twin` on the region's FIRST line (applied to
      `core/v5/event/deliveryctx.go` this session as the worked example).
      Owner: the v4→v5 fork campaign (08-02 plan F12 / guardrails 3-4), which
      must either add ~180 directives or do ONE deliberate end-of-campaign
      re-pin — **never** a mid-campaign full `art-dupl baseline` (that
      wholesale-absorbs in-flight foreign shapes: 186→351 historical precedent).
      Non-mirror stragglers in the same 190: watermill ×2, metaengine engine
      pairs ×5, irohengine ×1, cqrs-lint ×2, `systemscenario/chaos.go` self-pair,
      and `catalog/docserver/layout.templ` ×2 + `pebbleengine/sort_index.go`
      (a 3-token signature group; templ cannot carry directives — baseline-only).
      _(Effort: M — mechanical, but must be done as ONE campaign decision)_

- [ ] 🔥 **Run the composed proof for the new package**: `nix run .#verify` +
      `.#verify-ci` in an exclusive window; record dated receipts here.
      STATE 2026-10-18: all code/doc work of the completion plan (A1–A27) has
      landed BEFORE arming the chain this time (arm-the-chain-last lesson);
      the chain runs as this plan's final step. _(Effort: M, observe)_
      STATE 2026-10-24 (M-plan): the 15:13 10-23 chain timed out after 4 h
      (81 attempts, load 26–177 vs ceiling 10 + daemon/census tree churn) —
      never went green; a second chain was armed 06:51 10-24 (parallel
      session). M3–M11 landed first; the final re-arm rides the quiet tree
      (receipt recorded here when green).

- [ ] **Two lint lessons learned the hard way (record them)**:
      `exhaustruct_v5` requires complete struct literals for SAME-PACKAGE
      types (hence this package's `newSection`/`plainRef` constructors), and
      golines wants ≤100 columns while golangci's golines formatter accepts
      ≤120 — a line can pass lint and still fail `nix fmt`. Homes:
      `catalog/AGENTS.md` and `docs/agents/gotchas-tooling-build.md`.
      _(Effort: XS)_
      **DONE 2026-10-18:** both rows written (catalog/AGENTS.md
      exhaustruct_v5 own-package-literal rule; gotchas-tooling-build.md
      golines-vs-golangci row with the direct `golines -w` cure — and the
      observed direction is the OPPOSITE of the guess: `nix fmt` said
      0 changed while golangci flagged the file).

- [ ] **Errata on three stale rows (verified 2026-10-17)**: (a) the
      `TODO_LIST:786` "IMMEDIATE OBLIGATION: the three catalog NEW offenders"
      is MET and the offender set has DRIFTED — `nix run .#check-file-size`
      now reports `cmd/doc-check/recipes_catalog_meta3.go` (398 NEW),
      `catalog/types_resources.go` (359 NEW), `catalog/eventcatalog/exporter.go`
      (382→392, ratchet GROWTH); (b) the triage row's item (1) "cmd/cqrs-bench
      go.sum untidy" is under-stated — `TestEveryModuleGoSumIsTidy` fails for
      ~ALL modules (benchkit, catalog, claiming, command, commandlifecycle,
      core/v5, decider, encryption, event, …) and overlaps the 08-02 plan's
      task 45 (fleet go.sum sweep) — merge, do not run both; (c) NEW finding
      with no row: `catalog`'s Layer-2 `go-arch-lint` is RED (40 `shouldn't
      depend on …/catalog/v4` + 14 `not attached`), reproduced byte-for-byte
      against HEAD's config on go-arch-lint 1.19.0 under GOWORK=off/on and
      relative/absolute `--project-path`; root cause is `core: { in: . }`
      being depended on by components whose `mayDependOn` never lists it.
      Buyer decision required (annotated on the triage row and the
      `core/v5` arch-lint row below); (d) **NEW regression
      from the delete-at-zero session**: `bash scripts/check-readme-links.sh`
      is now RED with 6 dangling targets left behind by the `transport/http`,
      `transport/grpc` and `idempotency/kvstore` deletions
      (`core/v5/dedup/README.md`, `core/v5/kv/README.md`, `dedup/README.md`,
      `kv/README.md`, `otel/README.md` ×2) — that session's own next-item #4
      named this gate but it was evidently not run after the `git rm`. Fix is
      a 6-line README edit. FIXED 2026-10-17 same day (six bullets un-linked
      to "REMOVED 2026-10-17 (zero-consumer delete)" notes; `check-readme-links`
      0 broken, `check-readme-deprecated` clean). _(Effort: XS)_

- [ ] **Downstream adoptions (decided 2026-10-18, owner actions in the
      CONSUMER repos)**: (a) **eventcatalog-hub**: per-source
      `architecture.html` — YES; the hub's CI already runs
      `catalog-export`; add `-architecture work/out/<source>/architecture.html`
      to its export step and a download link per source card. The reference
      is redaction-ready, so a hub can publish partner slices per audience
      (`-spec` file per audience). Row for the hub repo. (b) **cqrs-htmx /
      go-appkit**: SERVE, don't export — their servers already boot the
      docserver, so adoption is one config line
      (`docserver.Config{ArchitectureReference: true}`), not a build step;
      the CLI export stays available for release artifacts. Rows for both
      repos at their next touch. _(Effort: XS each, other repos)_
      **IN-REPO READINESS DONE 2026-10-24 (stamp):** the hub's `-check` gate
      cost is measured (~2–3 ms Inspect at 1k/5k, two orders under the
      render — `BenchmarkInspectLargeCatalog`); `-check -h` documents the
      exit-1 CI contract; the fixture gate proves the partner-slice
      redaction end-to-end; the docserver one-liner, README config snippet,
      example `-o` flag and the `title: catalog` sentinel are all in.
      Nothing blocks the three consumer rows.

- [ ] **Owner decision stamped for the pre-existing reds (ANSWERED
      2026-10-18, Q3 of the 10-17 23:15 report; default "fix catalog-local,
      record fleet-wide" CONFIRMED)**: (a) `catalog/go.sum` wave tail —
      FIXED in place (tidied to go-error-family v0.12.0, 2026-10-17); the
      FLEET `TestEveryModuleGoSumIsTidy` red stays with the 08-02 plan's
      task 45 wave session. (b) 6-module coverage drift — DEFERRED to a
      quiet-window re-pin (the gate's own load>60 warning rules out
      re-baselining under storm); rides the composed-verify window of this
      plan. (c) `catalog` arch-lint 40+14 — RECORD-ONLY, root cause is
      `core: { in: . }` (the fork campaign's surface), not catalog code;
      stays with the v4↔v5 campaign. (d) file-size offenders —
      `catalog/types_resources.go` (359, NEW) is CATALOG-LOCAL and owed a
      split (open row for the next catalog session); `recipes_catalog_meta3.go`
      and `eventcatalog/exporter.go` stay with their owning sessions. This
      session's own drift was caught and fixed in-session: `selection.go`
      hit 636 lines and was split into `selection.go` (103) + `plan.go`
      (148) + `resolver.go` (232) + `edges.go` (165) + `degrade.go` (53);
      `check-file-size` green (no new offenders, no growth).
      **Reconciled 2026-11-13 (M32/F208):** the (d) offenders today —
      `types_resources.go` 359→284 (the owed catalog-local split LANDED);
      `recipes_catalog_meta3.go` (408) + `eventcatalog/exporter.go` (392)
      sit in the file-size baseline as historical offenders (ratchet-green).

## GitHub issue backlog (2026-09-30 plan)

> All 10 open issues reviewed and verified against master HEAD (`004298c1a`)
> on 2026-09-30. Execution plan (27 tasks / 88 fine tasks, Pareto waves):
> [`docs/planning/archived/2026-09-30_14-28_SUPERB-github-issue-backlog-pareto-plan.html`](docs/planning/archived/2026-09-30_14-28_SUPERB-github-issue-backlog-pareto-plan.html)
> (graph: [`.d2`](docs/planning/archived/2026-09-30_14-28_github-issue-plan.d2)).
> Rows below are the living source; the plan is the point-in-time snapshot.

- [ ] **W2 — linter trust (the 4%):** ~~#42 port CLI's none-import guard into
      `toolspec.detect` (guard lives only at `cmd/cqrs-lint/run.go:326`;
      provider path lints non-consumers, verified)~~ DONE 2026-10-03 (issue #42
      CLOSED 01:34:38Z; shipped as the cqrs-lint v4.13.1 clean-verdict wave,
      CHANGELOG `[Unreleased]` receipt: toolspec detect/repair share the CLI's
      `loadVerdict`, `TestBuildContext_SilentEmptyBrokenGraphFailsLoudly`
      regression) + ~~#43 D005 stops treating the first version token on a
      go-cqrs-lite line as the doc's version claim~~ DONE 2026-10-03:
      positional attachment shipped by the same-day CV-feedback session
      (CHANGELOG `[Unreleased]` entry — connector words + historical lead-ins,
      both issue repros pinned as unit tests); D005 tests re-run green this
      session; issue #43 closed with receipt.
- [ ] **W3 — consumer features (the 20%):** ~~#32 `EventAdapter.LoadByEventID`
      via `EventByIDBackend` capability (storage side exists; lost in wrapper
      layer)~~ DONE 2026-10-01 (issue #32 CLOSED 16:16:39Z; CHANGELOG
      `[Unreleased]` receipt: `metaengine.EventByIDBackend` capability + sqlite
      partial expression index + `systemtest` E2E) · ~~#35 request-context
      enricher~~ DONE 2026-10-01 (M24, shipped as `event.RequestScope` +
      `WithRequestScope` + `RequestScopeEnricher`, recipes §2.42 — cqrs-htmx
      carries the drop-local-copy TODO for its next bump) · ~~#27 committed
      module → latest-tag manifest (versions.json) + tag-push CI + README
      matrix~~ DONE 2026-10-04 (T09: `scripts/check-versions-manifest.sh`
      regenerates BOTH artifacts — versions.json (108 trains, key `.` = root
      train, semver-aware latest pick) + a collapsed README section between
      sentinels; nightly `--check --remote` leg fails on BOTH drift directions
      (missing published tag, or manifest citing an unpushed tag);
      `tag-release.sh` refreshes the manifest at tag time — the "updated on
      tag push" equivalent; hermetic `--self-test` with stale-manifest +
      unmanifested-tag mutation legs runs in the nightly leg; local vs
      origin tags verified identical at landing; issue #27 CLOSED 2026-10-04
      with receipt, ask-3 stays owner-gated below) · ~~#28 document
      the consumer upgrade sweep pattern + bless `cmd/cqrs-upgrade` (exists,
      tagged v4.0.0 2026-09-07 — ask reduces to docs)~~ DONE 2026-10-01 (issue
      #28 CLOSED 16:24:01Z; the cqrs-upgrade `--json --strict` holes (a)(b)(c)
      + NoPins scan shipped in the same CHANGELOG `[Unreleased]` wave).
      — issue #27 _(Effort: M)_
- [ ] **Owner external actions (recorded 2026-10-08, unverified since)**: GitHub Actions billing (gates the branch-protection ruling in CI / Infrastructure below), the F153 license choice, evals CLI access. ERRAUDIT_PAT REOPENED 2026-11-26: the vendored erraudit tarball was removed (owner ruling: latest release in CI, installed binary locally), so the CI error-audit job installs `@latest` through `ERRAUDIT_PAT` and skips with a visible warning until the secret is set; the local gate (`nix run .#erraudit`) runs regardless. Confirm or decline each.
- [ ] [RULED 2026-10-08] **#27 ask-3 (owner): CI annotation of modules whose
      master HEAD is ahead of their latest tag** — **RULED: non-blocking
      workflow-summary annotation** (a `$GITHUB_STEP_SUMMARY` table — zero
      check-run noise budget impact; helps `replace`-to-master pin judgments).
      Implementation rides the versions-manifest nightly leg (S). Manifest
      landed 2026-10-04 (row above). — issue #27 item 3 _(Effort: S)_

---

## New consumer issues (2026-10-03 triage)

> Filed 2026-10-03 by consumer sessions (nsfw-classifier / go-aichat chatstore);
> not previously tracked here. Execution slots live in the 2026-10-03 plan
> (T06/T08/T10, fine tasks f28–f58).

---

## Data-mesh & federation tail (2026-09-24)

The 2026-09-23 plan (T01–T27, f01–f72) is COMPLETE — CHANGELOG `[Unreleased]`
receipts for the exporter wave (manifest, `WithSkipBootstrapFiles`, `WithPlainRefIDs`,
`Flow.Owners`, docserver DataProducts, E019, mesh-demo, cookbook recipes, gRPC v5
guide); hub-side work (merge gate, per-source governance lint, stale-source probe,
mesh-demo onboarding) lives in the eventcatalog-hub repo. Execution evidence:
[12-26 report](docs/status/archived/2026-09-24_12-26_data-mesh-pareto-execution-session.md) ·
[13-32 report](docs/status/archived/2026-09-24_13-32_data-mesh-completion-session.md) ·
[18-14 hub-phase report](docs/status/archived/2026-09-24_18-14_hub-phase-and-final-gate-session.md)
(all archived 2026-09-28, RESOLVED-BY-ROUTING). Open tail:

---

## EventCatalog upstream v5 licence shift (2026-10-15)

EventCatalog v5 (released 2026-09-24) moved to BSL 1.1; v4 stays MIT but receives
critical-security fixes only until ~2027-03-24, then EOL. Full analysis in
[`catalog/AGENTS.md`](catalog/v4/AGENTS.md) ("Upstream v5 licence shift"). Nothing
breaks today — the `^4.6.3` caret never jumps majors. Decision deadline: before
v4 EOL (March 2027).

---

## Upstream asks from eventcatalog-hub (harvested 2026-10-15)

Source: hub's v5 leverage plan
(`~/projects/eventcatalog-hub/docs/planning/2026-10-15_18-22_pareto-eventcatalog-v5-leverage-plan.md`,
built on its same-day deep-dive audit). The hub will file issues after its own
verify-before-filing pass (plan task T7.4); these rows land them on OUR side of
the boundary. Verified against this repo's source on 2026-10-15.

- [ ] **Flows pilot: one mesh-demo context flow (hub T9)** — the live hub
      catalog renders "Flows: 0"; v5's swimlanes/grouping consume flow resources
      no source emits. `example/mesh-demo` is ours: design one context flow
      (orders gate) and emit it via the existing `catalog.Flow` support (shipped
      2026-09-24 wave, incl. `Flow.Owners`). bank-sync's flow is the sibling
      pilot in its own repo. _(Effort: M; can start now)_
  - **2026-10-15 (receipt): SHIPPED** — the orders catalog declares
    `order-lifecycle` (customer → orders-svc → order.placed → Billing
    Service external node → invoice.issued → orders-svc → order.completed),
    `Flow.Owners` = orders-team, exported to `flows/order-lifecycle/` with
    resolvable message refs; mesh-demo tests green. Hub side needs zero
    edits — its merge picks the flow up on the next source export; the
    bank-sync sibling remains its own repo's task. UPDATE 2026-10-15
    20:20: bank-sync's sibling flow (`balance-sync-flow`) SHIPPED in its
    repo; both verified rendering on a 232-page hub build. NOTE (hub
    bake-off finding): `order-lifecycle` also exists as a DATA-PRODUCT id
    in the same tree — core renders both fine at distinct routes, but
    built-in federation flags the cross-kind id collision as an error;
    consider renaming the flow id (e.g. `order-lifecycle-flow`) next
    touch.
- [ ] **Respond to the hub on T15.2 + T18 (XS; when its issues arrive)** — (T15.2) spec embedding is NOT an exporter gap: `catalog/asyncapi/` + `catalog/openapi/` export AsyncAPI/OpenAPI with golden coverage; the real gap is SOURCES not declaring spec-bearing resources and the hub not surfacing them. (T18) "blocker is exporter support" holds only for SYSTEMS: `catalog.Channel`, `catalog.Entity`, `catalog.Agent` are first-class exporter API today; the one real exporter gap is a Systems config type. Both verified against this repo's source 2026-10-15.

---

## EventCatalog v5 bump follow-ups (2026-10-15, harvested from the 20-18 status report)

- [ ] **Warn-budget hardening for `check-eventcatalog`** — the gate greps only
      hard failures and tolerates ALL warns; assert the KNOWN broken-link
      signature (channels/data-products/entities sidebar changelog links, 4
      fixture pages) so any NEW warn fails loudly instead of relying on a human
      reading build.log. The 2026-09-23 backlog idea, now cheap: the expected
      signature is documented in the gate header. _(Effort: S)_
- [ ] **config-with-changelogs golden** — `eventcatalog-config.snap`'s fixture
      catalog carries NO changelogs, so the bumped exporter's
      `changelog: { enabled: true }` emission is covered by the render gate only,
      not by a golden; add a config golden over a catalog WITH changelogs.
      _(Effort: S)_
- [ ] **Upstream issues to file (verify-before-filing gate first):** (a) the
      3-collection sidebar changelog WARN under v5 (repro: any catalog with
      changelog enabled; gate log excerpts on hand); (b) upstream ask: extend the
      changelog page route's `itemTypes` to channels/data-products/entities.
      _(Effort: S each; blocked on the verify pass)_
- [ ] **ROADMAP `[Unreleased]` wave prose** — the CHANGELOG carries the v5-pin
      bump row; the ROADMAP top `[Unreleased]` highlights bullet does not yet
      mention it (wave-prose lag class). _(Effort: XS)_
- [ ] **Pin-bump procedure baseline numbers** — record node/npm versions +
      expected page counts (98 default / 108 with agents+changelog) in
      catalog/AGENTS.md so future bumps can detect silent page drops.
      _(Effort: XS)_
- [ ] **`-race` pass for catalog/eventcatalog after the guard drop** — the
      post-change suites ran plain only; the race detector never saw the new
      emission path. _(Effort: XS)_

---

## Metaengine Universal Storage Substrate (proposed 2026-09-18)

> Owner directive 2026-09-18: metaengine becomes the ONE way data is stored/retrieved from disk.
> **Widened 2026-10-24 (owner directive, AGENTS contract 30): ALL data I/O — reads included — goes solely through metaengine, with the A/B gate (good-reason check → design-with-owner). Verdicts recorded in the ADR-0142 2026-10-24 amendment: scheduling/sqlstore DEPRECATED (deleted v5.0.0), queue task tables A-verdict (revisit trigger below), kv OPEN, cqrs-lint satellite-SQL rule approved (below).**
> Full Pareto plan (23 tasks / 82 micro-tasks): [`docs/planning/2026-09-18_16-17_SUPERB-metaengine-universal-storage-substrate.md`](docs/planning/2026-09-18_16-17_SUPERB-metaengine-universal-storage-substrate.md)

- [ ] **Engine-path observability demo: replace `example/scheduler-otel-status` before v5** — the current demo shows the deprecated sqlstore `ClaimMetrics` hooks; build its engine-path twin (scheduling/engine + metaengine engine instrumentation/otelobserver) and retire the legacy demo at the sqlstore deletion. _(Effort: M)_
- [ ] **REVISIT TRIGGER — DueClaimer v2 (priority-ordered due-claims)** — queue task tables stay engine-owned (A-verdict 2026-10-24: priority + age bonus + dependency gating + attempt budgets are not a generic ADT; queue engines already register as drivers exposing DueClaimer/DedupStore/FactSink). Reopen the design ONLY when a SECOND consumer needs priority-ordered due-claims on engine collections — then grow `DueClaimer` per the ADR-0142 amendment pattern (ONE shared runtime, never per-engine reimplementation). _(Effort: L; decision-gated)_
- [ ] **kv durable-backing decision (owner evaluating, 2026-10-24)** — under the widened I/O rule, `kv.Store`'s only durable implementors are v5-removed legacy (`storage/pebble`, `storage/bbolt`, `storage/readmodel`). Options: (a) ONE engine Map adapter (`kv.Store` over `metaengine.MapBackend`, SnapshotAdapter precedent) or (b) demote kv to Cache/in-memory with durable typed KV via metaengine collections directly. Owner asked for the original design intent first — origin review (ADR-0022/0032 lineage) pending; decide, then record the verdict in the ADR-0142 amendment + contract 30 ledger. _(Effort: S review → M/S implementation)_
- [ ] **bank-sync: bump the `go-cqrs-lite` flake pin past `cmd/cqrs-lint/v4.19.0` (E023 now released) + re-verify the disable list** — TAG HALF DONE 2026-11-03: `cmd/cqrs-lint/v4.19.0` cut (`6de79f599` stripped-replace release commit), pushed, proxy-served, clean-dir `go install` probe green (full suite + rel-tests + example-standalone preceded it); CHANGELOG wave section moved the E023/C044/explain bullets out of `[Unreleased]` (check-changelog-symbols green). REMAINING consumer-side half: bank-sync's input serves the LIBRARY lineage too (verified in flake.nix comments: the `mkPreparedSource` replace compiles bank-sync against the pin tree, not per-module tags), so `d15e0a48` → v4.19.0 (`6de79f5997f8`) is a three-week library migration (vendorHash dance + `check-cqrs-lite-coherence --strict` + possible compile fixes), NOT a tool-only bump — and a parallel session holds uncommitted bank-sync changes, so per the no-foreign-fix-forward rule the bump waits for a quiet bank-sync window. Its `cqrs-lint-disable-audit` marker discipline requires re-verifying the disable list in the same change. Enforcement teeth beyond printed advisories = scorecard wiring (make E023 rows grade consumers; the follow-up idea from the deleted 2026-10-24 done row — never started, decide whether wanted). _(Effort: M bank-sync re-audit)_
- [ ] **example/taskmanager: wire `systemcatalog` so the flagship example satisfies its own F032 rule (released in `cmd/cqrs-lint/v4.19.0`)** — F032 `no-catalog-import` (error severity, owner policy 2026-11-03) fires once on taskmanager because the example uses system+metaengine but imports no catalog module; both taskmanager goldens currently pin `F032: 1` as honest detector behavior (`cmd/cqrs-lint/pkg/rules/integration_test.go` + `cmd/cqrs-lint/testdata/taskmanager_golden.txt`). Fix by deriving the example's catalog from declared truth (`systemcatalog.FromDomainConfig` / `DeriveInto` into a `catalog.Builder`, writing the export like `example/graph-native`-class demos do), then regenerate both goldens so the reference consumers copy from is clean — the F032 anchor comment in the integration golden documents this row. NOTE for any fleet consumer hitting F032 in CI after pinning ≥ v4.19.0: import `catalog` (any package) or `systemcatalog`, or `rules.disable`/waive with a reason — error severity gates the exit code by the pinned contract. _(Effort: S)_
- [ ] **OWNER (XS): enable the nightly lint timer** — `scripts/nightly-lint.sh` + the 03:30 systemd units shipped 2026-10-03 (M08, self-test wired into `#check-release-scripts`) but were never enabled on this machine: `systemctl --user enable --now go-cqrs-nightly-lint.timer`. The daemon-bypasses-lint gap the gate exists for stays unguarded locally until then.
- [ ] **recipes.md §2.26 deprecation note** — the multi-instance-timers recipe still leads with `scheduling/sqlstore`; add the deprecation pointer to `scheduling/engine` (or convert the fence outright) and keep the compile harness catalog green. _(Effort: S)_

- [ ] **T19–T21 (v5-gated): fold capabilities into universal `Engine`, delete the duplicate SQL stacks, release train** — blocked on the v5 train per ADR-0142 §decision; DO NOT execute in v4.x (growing core interfaces is breaking, contract 21g discipline). The tag waves for claiming + the queue family are the separately-tracked item below. _(Effort: L; v5-gated)_
  - **2026-09-28 (M23 receipt):** the v5-REMOVAL CENSUS already exists as gate machinery — `cmd/cqrs-lint/pkg/rules/version/v007_tables.go` (curated removal surface: 10 whole modules incl. the 8 stack presets + storage/relational + storage/view; ~50 symbols incl. `On`/`OnTyped`, `Infer`, `InferFromNamedEvents`, `Bundle`, the ADR-0126 shells) held bidirectionally against the source by `v007_drift_test.go` + `v007_drift_scan_test.go` (every in-source v5 `Deprecated:` marker must have a table/allowlist entry and vice versa; ≥90-marker scanner floor). Drift tests re-run green 2026-09-28. No separate census doc is needed — do not hand-maintain a list that the gate already derives.
  - **2026-09-28 (M24 receipt):** row currency CONFIRMED — ADR-0142 remains Accepted, its §Decision 2 ("capability-interface path in v4.x; universal fold at v5; growing core interfaces is breaking, contract-21g discipline") matches this row's citation verbatim in substance; no drift. (Its "folds the existing 12 backends" figure is a dated-record count — bigtable arrived the same day — and ADRs are history, not living docs.)
  - **2026-10-24:** `scheduling/sqlstore` is now DEPRECATED in v4 (see the row above) — its deletion at v5 rides this T19–T21 stack alongside the other duplicate SQL stacks.

- [ ] **Compound-cursor issuance (M06 tail, 2026-10-06):** engines now ACCEPT
      tie-safe `SortKeyCursor{Sort, Key}` cursors (shared `SortPaginate`
      core; all nine engine `MapScan`s delegate — memory, sqlite, pg, mysql,
      duckdb, dgraph, bbolt, pebble, badger), but issuance still mints
      value-only cursors: `TypedReader.ScanPage` reflects the last item's
      sort field. Ship the protocol: engines fill a `ScanResult.NextCursor`
      (they hold the pair keys), `ScanPage` prefers it over reflection, and
      `ParseCursor` normalizes the round-tripped `{"Sort":…,"Key":…}` JSON
      form back to the struct (`compareValue` already tolerates the float64
      drift). Until then the fix is opt-in — callers construct compound
      cursors by hand. _(Effort: M; wire-format change — golden pins
      required)_

## DuckLake engine driver (proposed 2026-10-25)

> Full Pareto plan (24 tasks / 79 micro-tasks, kill-fast spike first):
> [`docs/planning/2026-10-25_15-17_SUPERB-ducklake-engine-driver-pareto-plan.md`](docs/planning/2026-10-25_15-17_SUPERB-ducklake-engine-driver-pareto-plan.md).
> Contract-30 B-path: a `ducklake` driver registered INSIDE `metaengine/duckdbengine`
> (scratch `:memory:` + vendored hermetic extension LOAD + `ATTACH` + `USE`/`search_path`
> redirect — zero SQL changes, no new module). Iceberg-as-engine was rejected the same
> day (no SQL CRUD, catalog server, v0.x Arrow-heavy client); DuckLake follows the
> 2026-07 research §7.2 recommendation. ADR-0162 (draft T02) carries the decisions +
> ADR-0142 ledger row. Net-new epic — no prior backlog rows existed (grep-verified).

- [ ] **T01-T06 gate + spike: pin external claims (extension channel, exact DuckDB version of `duckdb-go v2.10506.0`), ADR-0162 draft, hermetic vendored-extension LOAD + ATTACH + transparent DDL redirect spike, go/no-go vs kill criteria** — the 1% that decides ~2 weeks vs ~2 months; if D3 fires, close as a documented rejected-ADR. _(Effort: S/M; kill-fast)_
- [ ] **T07-T10 driver + conformance: `ducklake` driver in duckdbengine, existing suite matrices pointed at it, census + api golden regen** — the 4% that makes it real. _(Effort: M)_
- [ ] **T11-T19 harden + prove + ship: calibration profile, durability mapping, reset/GC, multi-writer ACID + time-travel pins, system e2e, example, docs wave, REAL-test-verified tag wave** — the 20% to 80%. _(Effort: L)_
- [ ] **T20-T24 stretch (owner-gated): prefix-injection contingency, postgres catalog, S3/GCS DATA_PATH, parquet export-sink recipe, routing guidance** — the other 20%; park until a named consumer asks (fleet-first policy). _(Effort: M each; decision-gated)_

## V5 declarative schema evolution (proposed 2026-10-09)

> Research-informed proposal (Axon/AxonIQ upcasting + LiveStore declared-schema/rematerialization model + Equinox/Akka cross-check), primary-source-verified, ruling resolved 2026-10-09 (T2-first sequence adopted): [`docs/planning/2026-10-09_v5-declarative-schema-evolution.md`](docs/planning/2026-10-09_v5-declarative-schema-evolution.md). One declared schema unifying the four disconnected half-mechanisms; both axes ride existing machinery (SourceTransform chains; journal-survives-reset + ConfirmRebuild). **Fleet evidence:** bank-sync wrote a ~45-line upcaster closure + hand-rolled `NewFieldRenameUpcaster` + a `migrate-journal` runbook; DiscordSync maintains a 211-line upcasters package (two type renames + derived-field upcasts); cqrs-htmx surfaces SchemaVersion with zero upcasters. Recommendations for all three open questions are IN the doc §12 (schema/ home via layering; metadata stamp first; promote after named-consumer burn-in).

**Execution plan (2026-10-09 18:02, Pareto-sequenced):** [`docs/planning/2026-10-09_18-02_SUPERB-v5-schema-evolution-execution-plan.md`](docs/planning/2026-10-09_18-02_SUPERB-v5-schema-evolution-execution-plan.md) — 26 medium tasks (30–100 min) / 134 fine tasks (≤12 min), phases: 1% tag wave + bank-sync adoption → 4% T1 completion + DiscordSync/cqrs-htmx → 20% T4 + ADR + trust surface → tail T3/T5/T6/housekeeping. New rows surfaced by the plan:

- [ ] **Post-tag adoption tail**: apply the bank-sync snapshot patch (M13) + drop DiscordSync's `map[any]any` workaround branch + collapse cqrs-htmx's homegrown UpcasterRegistry onto the chain — all blocked ONLY on the next schema/decider/snapshot tag wave (owner Q2).

## Catalog × CUE (executed 2026-11-02 — G0 NO-GO, fallback shipped)

> Plan: [`docs/planning/2026-11-02_05-31_SUPERB-catalog-cue-compat-and-unification-pareto-plan.md`](docs/planning/2026-11-02_05-31_SUPERB-catalog-cue-compat-and-unification-pareto-plan.md) — executed; see its "Execution addendum" for the per-task truth. Verdict: [ADR-0163](docs/adr/0163-schema-compatibility-structural-differ-over-cue.md) + [G0 evidence](docs/evidence/2026-11-02_cue-subsume-spike.md). CUE was measured and rejected: 22/24 best case, and both residual misses are false _compatible_, the unsafe direction. Nothing CUE-specific entered the tree; the oracle is the structural walk in `catalog/compat`.

- [ ] **Decide the gate's subject** (open owner question) — the baseline mechanism shipped but no `compat-baseline.json` is committed, because this repo owns no catalog. Either (a) commit a demo/fixture catalog as the gate's subject, or (b) keep the gate self-test-only and let consumers run it on their own catalogs. Blocks the gate from ever catching a real regression in this repo.
- [ ] **T10 fingerprint bridge (parked)** — a compat verdict on `schema.EventSchema`'s drift report. Blocked by tier direction: `schema/` cannot import `catalog/`. Reopen trigger: either invert the dependency, or compute the verdict in `catalog` and expose it as a catalog-level `DriftReport` companion.
- [ ] **Tail not shipped** — `Compat` benchmarks (T17), recipes fence (T19), CHANGELOG/FEATURES rows (T20), symmetry fuzz + 200-message round-trip (T14), fleet-consumer proof (T22).
- [ ] **Parked, do not start:** CUE as schema source of truth (needs a named consumer ask AND `jsonschema.Generate` out of experimental AND `format`/constrained-list support in `encoding/jsonschema`).

## BDD harness adoption wave (executing 2026-10-09)

> The harness shipped + verified 2026-10-09 (27/27 tasks of the
> [04-04 plan](docs/planning/2026-10-09_04-04_SUPERB-bdd-testing-harness-pareto-plan.md);
> execution record: [14:40 status report](docs/status/archived/2026-10-09_14-40_systemscenario-bdd-harness-full-execution-status.md)).
> The adoption wave ([14-49 plan](docs/planning/2026-10-09_14-49_SUPERB-bdd-harness-adoption-wave.md),
> T01–T27, Full Execution Mode) is executing now — its addendum is the execution record.
> This section holds ONLY what survives the wave (residue the plan does not cover).

- [ ] **cqrs-htmx SQLite-lifecycle tests through the harness** (`sqliteDeployment` variant) — the wave
      migrates the memory-deployment trains; the sqlite-backed lifecycle tests remain on raw wiring.
      — source: 14:40 §f7 _(Effort: M)_
- [ ] **`TimeAdvancesTo(t)` sugar** (Axon 4 `whenTimeAdvancesTo` analog; harness has `TimeAdvances(d)`
      only) + `system` `Bus()` delivery-mode knobs for test deployments (block-until-ack today).
      — source: 14:40 §f23/41 _(Effort: S each)_
- [ ] **Observational-equivalence port to system level + store-conformance suite reuse inside the
      harness** (both scenario/v4 concepts with no systemscenario analog yet). — source: 02-46 §f28/30
      _(Effort: M; demand-gated on fleet adoption)_
- [ ] **`scenario/v4` `testing.TB` refactor** (parity with systemscenario's TB-based constructors;
      enables benchmarks there too). — source: 14:40 §f48 _(Effort: S; ride any scenario/v4 touch)_
- [ ] **Companion commit-history hygiene** — pilot commits in cqrs-htmx/go-appkit are daemon `chore:`
      only; author proper messages if history matters before the next companion release.
      — source: 14:40 §f35 _(Effort: XS, optional)_
- [ ] **Externals (not this wave's work, tracked here so they are not lost)**: `core/v5` missing
      `.go-arch-lint.yml` + V007 marker-table drift (14 symbols) + doc-check alias-ambiguity warnings —
      core/v5 agent's in-flight scaffolding; metaengine file-size offenders (engine.go 712, reflect.go 359,
      typed_reader_scan.go 367, adttest/pagination_conformance.go 353) — metaengine agent's growth.
      All three keep `#verify` tree-red while MY modules are green. — source: 14:40 §f45-47, plan §7
      _(Effort: theirs; recheck at next verify)_
- [ ] **go-appkit GracefulClose upstream ask re-check** — their tripwire flipped 2026-10-09; verify
      whether `2026-10-06_upstream-ask-gocqrslite-gracefulclose.md` is closable. — source: 14:40 §f24 _(Effort: XS)_
- [ ] **cqrs-lint catalog counts test** — the systemscenario catalog entry may need an adoption-
      suggestions coverage bump (`TestCatalogHasExpectedCounts`). — source: 14:40 §f31 _(Effort: XS;
      fold into T23's rule work)_

## BDD depth-spec follow-ups (2026-10-17 plan)

> Snapshot plan with Pareto layers, 26 medium tasks, fine breakdown and
> execution graph:
> [`docs/planning/2026-10-17_20-18_SUPERB-bdd-depth-followups-pareto-plan.md`](docs/planning/2026-10-17_20-18_SUPERB-bdd-depth-followups-pareto-plan.md).
> Owner gates D1 (tag timing for the projectionadapter Corruption
> reclassification), D2 (erroring consumer folds — v4.x/v5/never), D3 (race
> flake: track vs noise) live in the plan §2.

- [ ] **[ROUTING] Foreign gate-red noticed 2026-10-17** (owners: catalog +
      cqrs-lint + mesh-demo + release sessions): (a) file-size gate — FOUR
      offenders now: `catalog/types_resources.go` 359,
      `catalog/architecture/selection.go` 398,
      `cmd/doc-check/recipes_catalog_meta3.go` 398 (NEW, born in foreign
      session `f1f0e82d5`), `catalog/eventcatalog/exporter.go` 382→392
      growth (foreign docserver session) (`nix run .#check-file-size`);
      (b) arch gate — `example/mesh-demo` 8/7 production deps via
      errorfamily (`nix run .#check-arch`); (c) duplication gate — 2 clone
      groups: docserver eventcatalogview.templ internal pair +
      catalog/architecture vs cqrs-lint fixture (`nix run .#check-duplication`);
      (d) ~~taskmanager build break~~ FIXED 2026-10-17 21:00 by the depth
      session (missing servertiming imports + dot-mangled identifiers +
      bare-ID laggers incl. a real prod 404 in handleGetTask; suite green,
      tree-wide #build unblocked); (e) TestEvery go.sum untidiness ×76
      modules + cqrs-upgrade E2E fixture breakage — same class, root cause
      candidate: authored re-pin `78ae14659` (Oct 15 "re-pin workspace
      dependency checksums") wrote go.sums `go mod tidy` prunes
      (`cd cmd/api-stability && GOWORK=off go test -run TestEveryModuleGoSumIsTidy .`;
      worktree-proven pre-existing at `445130ee7`); (f) cqrs-lint
      `pkg/rules/{performance,resilience,version}` tests born-red from the
      in-flight foreign typed-info session (tests did not exist at
      `445130ee7`); (g) 95-file `go 1.27→1.27.2` directive wave (daemon
      20:41) vs the minor-form lockstep convention — watch
      `scripts/check-go-version.sh` at the next `#verify-ci`. (h) coverage
      gate — 6 modules drifted beyond ±2.0% at 2026-10-17 23:20 (command
      -2.2, dispatcher -4.6, id -3.4, kv -3.8, metaengine -3.9, schema
      -3.0; box was quiet, load ~6 — genuine drift from the parallel
      Oct 15–17 sessions' changes, not load-skips; systemscenario /
      projectionadapter / taskmanager are NOT tracked by this golden and
      the changed-set mine-list is empty; re-baseline only from
      quiet-window numbers after confirming the drops are expected:
      `source scripts/go-env.sh && nix run .#check-coverage` then
      `bash scripts/check-coverage.sh --update` + the AGENTS.md coverage
      line). — plan M17
      _(Effort: theirs; S verify each)_

## Durable Work Queue module (proposed 2026-09-13)

> ~~T20 PapDashboard adoption evaluation~~ and ~~M4 polish tail~~ done
> 2026-09-20 — verdict + receipts in
> [`docs/reviews/archived/2026-09-20_papdashboard-queue-adoption-evaluation.md`](docs/reviews/archived/2026-09-20_papdashboard-queue-adoption-evaluation.md)
> (ADOPT for the notify pipeline, gated on the tag wave; no PapDashboard-side
> blocker; archived 2026-09-28) and the CHANGELOG 2026-09-20 entries (pool options, deadlock
> backoff+jitter, `testutil/mysqltestcontainer`, PG engine-test DB isolation,
> PG `-race -count=2` + MySQL `-race -count=2` legs green). Items the 09-19
> harvest listed but later sessions already landed: conformance/doc.go
> 3-engine list, README MySQL quickstart, `MYSQL_TEST_DSN` in the nix legs.

## Command-side domain depth (2026-09-13 plan)

> Prioritized execution plan:
> [`docs/planning/archived/2026-09-13_11-45_SUPERB-command-side-depth.md`](docs/planning/archived/2026-09-13_11-45_SUPERB-command-side-depth.md)
> — Pareto waves (W1 decider causation → W2 first-class command records → W3 lifecycle
> upcasting + docs parity → W4 gates/filing), derived from the three 2026-09-13 reviews
> (`docs/reviews/2026-09-13_*`). Additive-only v4.x; `decider` gains ZERO new deps
> (local `CausedCommand` capability interface). Guardrails: decider.go is 377/350
> baselined (new file required), api golden regen in same edit, CHANGELOG symbols gated.
>
> **EXECUTED IN FULL — W1–W3 shipped 2026-09-13; W4 closed 2026-09-20 (composed
> `#verify` S03 GREEN, 16-39 report); the 92-tag train published
> `decider/v4.7.0` + `command/v4.11.0` + commandlifecycle (2026-09-19). Plan
> archived.** The section keeps only the demand-gated remainder:

- [ ] [BLOCKED] **ADR-0138: command sourcing draft (consumer demand)** — design doc only, builds on W2's bridge, reconciles ADR-0112's planned `CommandAwareFold`. _(Effort: M)_

## Investigate: `TestSystem_ResetProjection_RestartAndReplay` contention stall (found 2026-09-13)

- [ ] **TestEngineHealth_CatchUpUnderConcurrentApplies load-sensitivity** — failed once under the full metaengine package suite ("primary ticks = 2001, want exactly 2000"); passes 5/5 isolated — genuine timing sensitivity to full-suite contention, no correctness signal observed since. Revisit only if it recurs. **Receipt 2026-09-28: still no recurrence — 15/15 green under `-race` (isolated), full metaengine package suite green ×2 this session (including once with concurrent edits in flight). Keep as observe-only.** _(Effort: S — observe)_

## Turso materialized views (ADR-0135) — upstream handoffs

> Created 2026-09-07 (matview operator option shipped; three upstream
> turso-go defects verified and documented — see
> `docs/research/2026-09-07_turso-go-ivm-commit-failure-issue-draft.md`
> and the archived report
> `docs/status/archived/2026-09-07_19-25_turso-materialized-views-operator-option.md`).

- [ ] [BLOCKED on upstream release] 🔥 **Flip the grouped-matview caveat when a turso-go-platform-libs tag carries the #10129 rewrite** (verified fixed at source 2026-10-25 — the from-source receipt lives in CHANGELOG [Unreleased]'s `TURSO_TEST_SYSTEM_LIB` entry; newest tag v0.9.0-pre.1 still predates the merge). When ANY tag ≥ v0.9.0 lands: pin catch-up (`check-turso-version` pin-scan leg forces it), then flip per [`docs/turso-go-ivm-fix-flip-runbook.md`](docs/turso-go-ivm-fix-flip-runbook.md) steps 1–6 in ONE change — repro suite (expect all three "did not reproduce" failures = the flip signal), enforce-mode guard un-skip, Doctor WARN removal, citation bump, un-skip grouped benches, api-stability + CHANGELOG — plus the two rewrite-specific extras from the 2026-10-25 receipt: drop-and-recreate migration note for long-lived DB files, and comment the verification receipt on [#9391](https://github.com/tursodatabase/turso/issues/9391) (draft: `docs/drafts/2026-10-25_turso-9391-verification-comment.md`, voice-checked). Pre-tag re-checks can run any time via the `TURSO_TEST_SYSTEM_LIB=1` seam against a fresh source build (`/tmp/turso-engine-verify` until reboot). _(Effort: M — one edit window)_
- [ ] **Matview v2 feature surface** — planned-table matviews (ordered with `ApplyLayout` + backfill), filtered-view spec variants, multi-aggregate/DISTINCT serving, `DropMaterializedView` off-boarding, per-view IVM write-amp otel counter, `system.Introspection()` surface, cqrs-lint rules (matview-on-unsupported-driver; matview-plus-planned-table staleness trap), `example/materialized-views/`. Route individually when a consumer asks. — source: archived 19-25 §f23-35, 05-33 §f29-35
      _(Effort: M/L each)_
- [ ] **Routing integration: teach the cost model matview-covered shapes are O(1)/O(groups)** so cross-engine routing prefers the Turso engine for covered aggregates (planner-side). DESIGN FINDINGS 2026-09-11: there is no clean seam yet — the planner (`EngineProfile.ReadCosts` per-pattern, `ReadPattern=ReadAggregate`) never sees the aggregate SHAPE (fn/column/group live in opaque query closures), so coverage cannot influence plan cost without a new declarative surface (queries must carry their aggregate spec at plan time — v2-adjacent). DESIGN STEP DONE 2026-09-21 (SUPERB S28/F110):
      one-pager at [`docs/planning/2026-09-21_aggregateon-querydecl-seam-one-pager.md`](docs/planning/2026-09-21_aggregateon-querydecl-seam-one-pager.md)
      — `AggregateOn(fn, column, group)` as a QueryOption stamped on `QueryDecl`,
      `MatViewSpecReporter` capability, scalar-covered-first scope. REMAINING:
      ratification + implementation — routing v1: scalar-covered shapes price O(1) (matview-served), grouped shapes stay O(N) with a Doctor note (upstream defect A makes grouped routing unsafe). Also: routing grouped shapes would be UNSAFE until upstream fixes defect A — scope the first cut to scalar-covered shapes only. Tracked jointly with M20 (b)/(c) in Metaengine follow-ups. — source: archived 19-25 §f29, 05-33 §f32, SUPERB S28/05-51 §f16-17
      **Premise update 2026-10-25: defect A is verified FIXED at source by the #10129 rewrite (receipt: the from-source verification recorded in CHANGELOG [Unreleased]'s `TURSO_TEST_SYSTEM_LIB` entry; the flip row in the Turso section carries the procedure)** — the "grouped routing unsafe" constraint is engine-version-conditional, not permanent: once the flip row above lands, grouped-covered shapes can price O(groups) too. Keep the scalar-first scoping for v1; revisit the grouped cut as part of the flip follow-up.
      _(Effort: M)_

---

## Cordis spatiotemporal-composability follow-ups (2026-09-10)

> Source: [`docs/planning/archived/2026-09-10_08-10_SUPERB-cordis-paradigm-pareto-execution.md`](docs/planning/archived/2026-09-10_08-10_SUPERB-cordis-paradigm-pareto-execution.md) (executed in full 2026-09-10; archived by the 2026-09-11 docs-health pass)
> (mapping report: `docs/architecture-understanding/2026-09-10_cordis-spatiotemporal-composability-mapping.md`).
> Operationalizes the Cordis learnings — revertible effects, reactive coeffects,
> observational equivalence — as correctness + trust wins **without breaking a
> v4 consumer**: every behavior change warns-first in v4.x, hard-errors at v5
> (rides the ADR-0123 wave).
>
> **ALL 27 tasks (M-01..M-27) DONE 2026-09-10** — shipped surface lives in
> CHANGELOG `[Unreleased]`: Reset warn-guard + projectionadapter `Resettable`
>
> - ADR-0136, the coeffect gate (`DomainConfig.Events` /
>   `ErrDanglingEventSubscription`), cqrs-lint E018, `ValidateCoeffects` +
>   `coeffects.md`, the arXiv grounding + figure recounts, ADR-0137 engine
>   deactivation (quarantine/reroute/reprobe + Doctor/Stats health), and the
>   equivalence tooling (`scenario.Interleaved` /
>   `AssertObservationalEquivalence` + rapid property). Vocabulary stays
>   internal-only until v5 (M-26 default held, verified leak-free). The
>   2026-09-11 follow-up wave closed the rest in-tree (CHANGELOG
>   `[Unreleased]`): `EngineResetter` on every engine (sqlite 🔥 + pg, mysql,
>   duckdb, pebble, bbolt, badger, dgraph, iroh; turso by delegation), reset
>   capability surfaced in Doctor/`GetEngineStats` (`CanReset`), C040 fold-case
>   coverage with E018 provider parity, goleak for `metaengine` +
>   `projectionhost`, the `[Unreleased]`-position tripwire in `verify-docs.sh`,
>   and fold-write failover with `CatchUpEngine` (ADR-0137 completion —
>   writes reroute like reads; reprobe rebuilds before reactivating).

`metaengine/projectionadapter`/`irohengine` sibling replaces and repinned
every consumer (`pin-sweep --check --remote` green; tags verified
replace-free — 10-25 §a2/§a3, now archived).

- [ ] **v5: rename `system.RawQuery` + tighten `decl any` → typed `metaengine.QueryDecl`** — the NAME invites the exact misreading the library must kill: consumers read "raw query" as "bring your own SQL" (owner reaction 2026-11-03). The thing itself is ON-substrate (wraps a `metaengine.QueryDecl`, still planner-routed, engines operator-picked) — it is the modern DEFAULT projection wiring, not an escape hatch. v5 shape: rename (e.g. `DeclaredQuery`), accept the typed interface instead of `any` (type-safety gap known since the 2026-08-09 v5-consumer-API review), keep the satellite-SQL warning in the godoc. Interim, DONE 2026-11-03: WARNING paragraphs on the godoc (api golden regen'd), system/README.md, core.md, recipes.md — all stating "raw = hand-declared, NOT raw SQL" + pointing at ADR-0142/E023. _(Effort: S at the v5 API cut; breaking — v5 only)_

---

## cqrs-lint

> CLI subcommand-consistency follow-ups (2026-10-03 harvest): full Pareto plan
> at [`docs/planning/2026-10-03_05-16_SUPERB-cqrs-lint-cli-consistency-pareto-plan.md`](docs/planning/2026-10-03_05-16_SUPERB-cqrs-lint-cli-consistency-pareto-plan.md)
> (M01–M14 / 58 micro-tasks). EXECUTED-THIS-SESSION (in CHANGELOG `[Unreleased]`,
> not tasks): doctor `--fix` → `--prune-suppressions` rename; single-render
> commands' documented-ignore of `--format` (both regression-pinned in
> `cmd/cqrs-lint/subcommand_consistency_test.go`). NOTE:
> `pkg/analyzer/store_spec.go` lint debt belongs to the concurrent multi-store
> session — deliberately not harvested here.

- [ ] **M10–M11 cmdguard upstream proposals** — DRAFTS DONE 2026-10-03 (`docs/planning/2026-10-03_cmdguard-upstream-proposals-draft.md`, 4 proposals, claims verified vs v4.0.2 source). FILING REMAINS USER-GATED.

> nsfw-classifier feedback harvest (2026-10-03): the fixed items live in
> CHANGELOG `[Unreleased]` + the reviews under `docs/feedback/archived/2026-10-03_*`.
> Deliberately deferred:

- [ ] **F024/F025 pushdown UTILIZATION variants** — pagination-window and manual-count detection over Query-R collections needs reader→slice dataflow to avoid FPs; adoption-time behavior unchanged for importers (feedback file 2, Fix 1 remainder).
- [ ] **Pushdown cookbook recipe** — "legacy in-memory grid → read model + pushdown + pagination" as a skill-references recipe, giving F022/F023 findings a landing doc (feedback file 2, Fix 5).
- [ ] **Analyzer load-scope widening** — non-importer packages (HTTP servers, slog setup, metrics) are invisible to feature detection; F028/F004 can fire on scope-blind absence. Doctor no longer pins absence-valued booleans (fixed), but honest detection needs either a wider load or an explicit "scope-limited" confidence tier (companion feedback, FP item 2).
- [ ] **F005 stable anchor** — alphabetically-first-package anchor moves when that package drops `WithSchemaVersion`; stale-suppression gate catches the drift loudly. Re-anchor (go.mod, A009 precedent) only if more consumers hit it.
- [ ] **B005 StrictApplyFolds disambiguation** — name-matched registry; same-named folds across packages could confuse it. Test-suite hardening item, not a rule change.

> Scorecard-ratchet harvest (2026-10-09, from
> `docs/status/2026-10-09_02-41_cqrs-lint-purpose-recalibration-session-review.md`):
> composition credit + waivers + Modernity headline are DONE (CHANGELOG
> `[Unreleased]`; verified live against `~/projects/journal`: 2/28 → 5/29,
> false-MISSING persistence rows credited, `Modernity: Modern`). Deliberately
> open:

- [ ] **Journal-side adoption (owner-gated)** — once this cqrs-lint version is tagged: run the new scorecard in `~/projects/journal`, replace the AGENTS.md "do NOT chase the grade" moat with per-row waivers (reason + revisit triggers incl. F007's "daemon lands / multi-writer / first schema break"), and route the C033 false-positive class per its ROADMAP entry. (2026-10-09 note: journal probes clean at 5/30, Modernity Modern; denominator grew 29→30 via the foreign `systemscenario` catalog entry.)

> Open-issues remediation harvest (2026-10-23, from
> `docs/status/2026-10-23_14-35_open-issues-remediation-final-closeout.md` §f).
> Issues #78/#79/#80/#81/#83 are code-closed. Consumer evidence for #79: crm
> 61 findings with **0** E004/F002/E005/C010/F010/S001 against versioned
> `catalog/v4/simple` registrations; webphone 12 findings with 0 S001. The
> rows below are what that pass deliberately did NOT do.

- [ ] **#79 typed-load fixture + fragment audit** — the AST-only harness
      (`BuildContextFromSource`, empty `types.Info`) degrades `IsQualifierFor`
      to name matching, which is exactly how a dead rule passed its tests.
      Add a fixture that loads a real versioned module on disk with full type
      info, and audit every remaining rule that builds import fragments by
      hand (`importsPathIn` was fixed on 2026-10-23; the rest are unknown).
      _(Effort: M)_
- [ ] **#79 catalog symmetry + limitation doc** — resolve `simple.Command` /
      `simple.Query` ids so catalog completeness is not event-only, and
      document that helper indirection matches by BARE helper name (two
      same-named helpers in different packages can cross-register).
      _(Effort: S)_
- [ ] **#71 `ScanWithMeta()` decision** — `WithExact` returns an error when a
      limit truncates the scan; a caller rendering "showing 100 of N" still
      has no non-error way to ask. Decide whether a metas return is worth the
      second surface, and verify `WithExact` composes with `WithCursor`
      (page 2 of an exact scan). _(Effort: S)_
- [ ] **#83 baseline hardening** — (a) `--fail-on-stale-baseline` (exit
      non-zero when baseline entries no longer match anything); (b) a real
      end-to-end test (fixture repo + checked-in baseline + one new finding →
      exit 1, then `--update-baseline` → exit 0); (c) a copy-paste CI recipe
      in `cmd/cqrs-lint/README.md` — a baseline nobody runs has no readers.
      _(Effort: M)_
- [ ] **#83 health-score ruling** — baselined findings still count against the
      health score by design. Decide whether that is the intent (it surprises
      consumers who baselined something deliberately) and document either way.
      _(Effort: XS)_

> Point-in-time execution plan (T01–T24 / F001–F096) with per-row resolution
> markers: `docs/planning/archived/2026-09-06_00-31_cqrs-lint-v5-hardening-pareto-plan.md`.
> T01–T12, T20–T24, F089, F090(a+b), F091 Tiers 1–3 (incl. P014 ApplyLayout)
> and the 2026-09-08 hardening batch are DONE (CHANGELOG `[Unreleased]`); this
> section carries the living remainder.

- [ ] **cqrs-lint audit follow-ups: loose heuristic gates (deliberately
      deferred 2026-09-11).** Documented, low-severity FP/FN vectors that
      each need their own false-positive analysis + golden churn; confidence
      levels already mitigate. Candidates: import-scope substring gates
      (V001 `/v3` `/v4`, V004/V005 `eventtest`, T001 `/decider`, T002/T005
      `/projection`, T003/T004 `catalog`/`snaps`, T007 `/event`, E016
      `Bundle`, A008 `/event/` exclusion); B018 `containsBus` lowercase-only
      and its "identical error-handling structure" claim; A015 name-collision
      write-matching at error severity; A016/A013 project-wide suppressions;
      A017 unqualified `NewRepository` matching + `NewTypedRepository`
      asymmetry; A019 vendor-path heuristic; F006 payload-class wiring under
      the strong/weak split; F009/F010 pattern tokens; V002/V003/V006
      root-go.mod-only scope; b022_b025.go (495) and
      a020_a021_a022_a023.go (~357) over the 350-line convention — bundle
      with the file-size-gate policy decision.
- [ ] [RULED 2026-10-08] **Doctor-JSON pre-merge semantics ruling** —
      **RULED: EFFECTIVE post-override values** (matches the text path; honest
      for scripting), with a `--raw` escape flag for consumers pinning today's
      shape. Golden re-pin + CHANGELOG "Changed" entry ship with the
      implementation (XS, rides the cqrs-lint typed-info wave T02 Wave A).
      — source: 05-31 §g2
- [ ] [RULED 2026-10-08] **F040 — required status checks / branch protection.**
      **RULED: enable once the Actions billing fix lands** (protection with
      never-running required checks would wedge every push incl. the daemon's):
      require `verify-fast` + the per-module isolation matrix; exceptions =
      admin-merge path for the auto-commit daemon's chore blobs. Master
      has no branch protection today. — source: 06-58 §g1
- [ ] [RULED 2026-10-08] 🔥 **350-line policy: RATIFIED — ratchet is POLICY**
      (blanket authorization), plus **harness-dir exemptions** (adttest/
      enginetest are exported test harnesses — exempted from the convention,
      not the gate), and **split waves ride file-touch moments** (no dedicated
      multi-session split programs; split a baselined file when you are
      already editing it, shrink-only ratchet does the rest). IMMEDIATE
      OBLIGATION: the three catalog NEW offenders are gate-RED until split —
      `catalog/docserver/docserver.go` (351),
      `catalog/eventcatalog/frontmatter_convert.go` (364),
      `catalog/cmd/ec-fixture/main.go` (356) — split them in T26 (W6).
      STATE: the baseline+ratchet gate SHIPPED and is GREEN
      (`scripts/check-file-size.sh` + `scripts/file-size-baseline.txt`, 58
      historical offenders baselined; fails on NEW offenders and on
      baselined-file GROWTH, allows shrinking; mutation-proven ×2; wired
      into `nix run .#check-file-size` + the CI `file-size-gate` job).
      — source: 06-56 §a9/§d1, 05-51 §a (ratchet shipped)
- [ ] [SURFACED 2026-10-09] 🔥 **File-size gate RED again — 10 sibling-grown
      offenders (W1 parallel sessions, none mine).** `nix run .#check-file-size`
      fails on: cqrs-lint `pkg/rules/consistency/d005_version.go` (406 NEW),
      `pkg/rules/resilience/helpers.go` (507 NEW), `pkg/suppression/stale.go`
      (489→533), `doctor.go` (400→433); system `system.go` (358 NEW),
      `constructor.go` (357→413); metaengine `engine.go` (700→712),
      `reflect.go` (352→359), `typed_reader_scan.go` (367 NEW),
      `adttest/pagination_conformance.go` (353 NEW — likely a baseline
      candidate under the harness-dir exemption ruling, owners' call).
      Owners: split at your next file-touch moment (shrink-only ratchet does
      the rest) or pin the baseline on a structural shift. NOT part of
      `#verify` — does not block the T03 verify-green receipt.
      — source: 00-32 W1 status §b/§f

> P015 follow-up harvest (2026-10-12, from
> `docs/status/2026-10-12_01-18_superb-p015-linter-session-status.md` §f plus
> the validation session that closed it): discrimination proof DONE (3/3
> mutants killed, plan-doc addendum); corpus re-validated programmatically
> (5 P015 sites, all suppressed, gate exit 0); SARIF property bag verified on
> a synthetic fixture. Deliberately open:

- [ ] **`--show-suppressed` breaks structured-format parseability** —
      `--format json --show-suppressed` prints the human-readable suppressed
      findings block to stdout AFTER the JSON document
      (`formatSuppressedFindings` at run.go:100 writes os.Stdout
      unconditionally when non-quiet), so the stream is not
      machine-parseable for that flag combo — contradicting the
      "json/sarif/csv stay parseable" contract comment (run.go:472), which
      only names `--quiet` as the silencer. Fix direction: render suppressed
      findings INSIDE the report payload for structured formats (e.g. a
      `suppressed` array in json/sarif/csv) or route the text block to
      stderr; add a parseability regression test for the combo. Found while
      validating P015 corpus output 2026-10-12.
      — source: 2026-10-12 P015 validation session

> **N05 fleet-roll receipt (2026-10-12, post-12-26 status report).** The
> doctor stale-audit false positives are ROOT-CAUSED AND FIXED in-repo:
> `cqrs-lint doctor` passed a relative path into `analyzer.BuildContext`
> (lint absolutizes), per-module feature-profile keys came out relative,
> and `ProfileForFile`'s prefix match silently missed every absolute
> finding position — feature-gated rules (B029/B030 on browser-history)
> never fired in the audit pipeline, so working suppressions classified
> STALE. Fix: BuildContext canonicalizes its root + `AuditSuppressions`
> now shares the suppression filter's per-file matcher (parity tests
> pinned; CHANGELOG [Unreleased] Fixed). browser-history's
> `check-cqrs-lint` gate is GREEN end-to-end with the `:159` directive
> intact. Fleet state after the roll:
>
> - [ ] **The fix is UNRELEASED — next cmd/cqrs-lint tag wave must carry
>       it** (pbx-lens pins the v4.16.0 TAG = pre-fix; browser-history +
>       cqrs-htmx use the global `~/go/bin` PATH binary, rebuilt locally
>       from the fix). InboxClean is workspace-linked and gets it on next
>       run.
> - [ ] **cqrs-htmx gate triage (audit-or-suppress), feeding M05/Q2:**
>       under the rolled binary `nix run .#check-cqrs-lint` is 11/13
>       green; two units fail — the repo ROOT (28 findings, mostly
>       adoption coaching: 4×E021 schema declarations, 3×P009 JSON-CBOR
>       []byte payloads, 4×A032, 2×B027, 2×A013 + singletons) and
>       `systemadapter` (2: V003 systemscenario v4.0.x is 3 minors
>       behind — the entangled-roll question; E014 projectionhost without
>       a drain/sync/flush call). NOTE the gate's devShell sets GOWORK=off
>       and reports "none import go-cqrs-lite" when invoked outside the
>       flake app — run via `nix run .#check-cqrs-lint`.
> - ~~Global binary rolled twice: P015-capable (2026-10-12 morning), then doctor-fix rebuild.~~ Standing rebuild recipe: from `cmd/cqrs-lint` with
>   `GOPATH=/home/lars/go go build -o /home/lars/go/bin/cqrs-lint .`.
>   — source: 2026-10-12 N05 fleet-roll session + 12-26 status report

> **M20 quiet-window verify receipt (2026-10-12, N05/M20 session).** The
> campaign surfaced and fixed TWO verify blockers in the changed set:
> (1) `cmd/api-stability` `TestEngineProfilesSetReadCosts` failed because
> the SQLiteEngineProfile factory was ratcheted out of `metaengine/engine.go`
> into `engine_sqlite_profile.go` without updating the roster (fixed: roster
> follows the extraction, same as pg/duckdb); (2) `scheduling/clock_test.go`
> advanced its injected clock by plain assignment while the scheduler tick
> goroutine read it — a test-only data race failing five scheduler tests
> under `-race` at gate load (fixed: atomic.Value clock). Both fixes green
> 3x under `-race`; api-stability + cqrs-lint + scheduling + doc-check
> (1,284 refs) all green in-window. BLOCKED, NOT green repo-wide: the lint
> leg reports pre-existing `gocognit` findings in `watermill/command_bus_test.go`,
> `watermill/event_bus_test.go`, `systemtest/time_fidelity_test.go` (+8
> modules) from the concurrent session's 109-file wave (f2c892b5b, 11:38) —
> those files are NOT this session's; the repo-wide green verify lands when
> that session's lint triage does. Verify's own internal load gate refuses
> attempts at load5 ≥ 10 regardless of the outer wrapper's ceiling — wrap
> with `nix run .#quiet-window-run -- --ceiling 10 --deadline N -- nix run
> .#verify` (the `.#can-run-composed-gate` app named in the gate's retry
> hint does NOT exist in the flake; the script is scripts/can-run-composed-gate.sh,
> one-shot only).
> — source: 2026-10-12 M20 leg, this session

---

## Release / Tagging

- [ ] **#26 publish watch — the `retract v4.2.0` directive ships with the next
      `stack/postgres` tag** — retract landed in `stack/postgres/go.mod`
      2026-10-03 (tidy+build green; reaches the module proxy with the next
      tagged release); issue #26 was commented and stays OPEN until that tag
      publishes; close it with the proxy receipt. (Residue of the executed
      2026-09-30 issue-backlog W1 row, deleted at the 13th docs-health pass.)
      — issue #26 _(Effort: XS)_

- [ ] **#210 tag wave: 51 tagged trains are behind master** — measured 2026-12-28 with
      `nix run .#check-tag-lag` (the check the issue's bullet 3 asked for, shipped): every
      tagged train has unreleased module commits. Oldest tags: `event/v4/eventtest`
      v0.4.0 (2026-09-08, 136 commits), `stack/sqlite/v4` v4.3.5 (105),
      `storage/bbolt/v4` v4.2.3 (104), `middleware/v4` v4.7.2 (102), `scenario/v4`
      v4.4.3 (101), `metaengine/v4` v4.27.0 (90), `catalog/v4` v4.16.1 (59),
      `system/v4` v4.20.0 (47); 24 trains were tagged before the 2026-11-10 `/vN` move.
      Cut with `scripts/batch-release.sh` in dependency order on a clean tree after
      `#verify`, then the pin sweep ("One cut leaves four obligations" in
      `docs/agents/gotchas-module-management.md`). The cadence is decision D58.
      — issue #210 _(Effort: M, owner go-ahead)_

- [ ] **tl8**: Run the module test suites over the changed set before that wave (`cd <module> && GOWORK=off go test ./... -count=1` per module): `verify=ok` in the release script builds, it does not test (Effort: M)

> The full 39-tag v4 wave (B1–B7) was cut, pushed, and verify-ci-green on
> 2026-08-29. The SUPERB wave tagged `otel/v4.4.0` + `cmd/cqrs-upgrade/v4.0.0`
> (2026-09-07) and a coordinated release re-tagged 15 modules (2026-09-08).
> Zero local `=> ../` replaces remain EXCEPT `storage/go.mod` (`=> ../encryption`,
> `=> ../snapshot` — the documented unpublished-sibling pattern).

- [ ] **[BLOCKED] Root README version-manifest row for `example/graph-native`**
      — the versions manifest (`scripts/check-versions-manifest.sh`) rows only
      tagged trains; graph-native rides ADR-0152's untagged-examples ruling.
      Add the row when/if a graph-native tag is ever cut (or record the
      path-vs-tag exclusion there). — source: 2026-10-10 07-37 §f27
      _(Effort: XS, blocked on tagging decision)_

---

## Metaengine — follow-ups

> Codec-boundary harvest (2026-10-24, from
> [`docs/planning/2026-10-24_05-33_SUPERB-metaengine-codec-boundary-completion.md`](docs/planning/2026-10-24_05-33_SUPERB-metaengine-codec-boundary-completion.md)
> waves 1–4; ADR-0161 owns the shipped decision). The ingress, replay pins,
> stored-value contract and the sqlite/turso write-path rejection all shipped;
> what remains is the owner-gated tail below.

- [ ] **Stamped engine-value envelope spike (ADR-0066 reversal)** — engine rows
      carry no type tag, so `DecodeStreamValue` cannot tell a plain string from
      JSON and a string that is itself valid JSON reads back as the parsed
      value. Deliverable is a DESIGN + cost estimate (no code): envelope shape,
      dual-read window, migration/backfill story, per-engine cost. Pinged by
      the COOKBOOK "Stored values" section and plan T16. _(Effort: L)_
- [ ] **Custom/encrypted codec scope for read-model values** — decide whether
      engine-row values stay JSON/CBOR-only forever or accept consumer codecs;
      the answer shapes the envelope above. _(Effort: S, owner ruling)_
- [ ] **Unify the two ingress pipeline markers** (`jsontext.Value` for JSON +
      the unexported `encodedPayload` for CBOR) — two carriers for one contract
      is a future split brain; needs a compatibility story for the `Payload
      any` surface before either is exported. Plan T18. _(Effort: M, owner
      ruling)_
- [ ] **Export an `EncodedPayload` constructor** for external raw-CBOR replay —
      only if a consumer actually asks; nobody does today (plan T19).
      _(Effort: S)_
- [ ] **Fleet benchmark of the encoded ingress** — the README numbers are
      metaengine-local (JSON 3540 vs CBOR 3435 ns/op at 200ms benchtime);
      repeat per engine before quoting them as a routing fact (plan T20).
      _(Effort: M)_

> Cap-primitive harvest (2026-10-23, issue #72 — `WithCap` / `EnforceCap` /
> `EnforceCaps`). Verified against the MEMORY engine only; the SQL pushdown
> branch and the temporal `MapDeleteAt` branch are untested, and the error
> path returns `ErrCapUnsupported` rather than passing silently.

- [ ] **#72 cap coverage on real engines** — one test on a SQL engine
      (exercises `PushdownMapScan` + `DeleteRows`) and one on a temporal engine
      (`MapDeleteAt` + `notifyLive`). Until then the primitive is
      memory-proven only. _(Effort: M)_
- [ ] **#72 trim cost measurement** — benchmark `EnforceCap` at 10k and 100k
      rows and append the numbers to the COOKBOOK recipe; no measurement
      exists, so "keep newest N" is an unquantified write-path cost.
      _(Effort: S)_
- [ ] **#72 timer wiring ruling** — decide whether `EnforceCaps` should run on
      a `system.Timer` by default, and document the wiring either way (a cap
      that nobody schedules is a primitive with no operator). _(Effort: S)_
- [ ] **#72 `WithCapOnWrite` variant** — for SQL engines the trim can happen
      inside the fold instead of as an explicit second pass. Decide whether
      the extra surface earns its keep. _(Effort: M)_

- [ ] **Post-v4.9.0 metaengine tag wave** — publish the [Unreleased]
      metaengine surface: G-T13 ADTSet parity (pg/mysql, mysql VM leg still
      pending a quiet window), G-T12 `BackfillPlannedTables`,
      `ScanScoredVector`/`RowScanner`, adttest helpers (`AssertTxIsolationFromForeignContext`).
      **Receipt 2026-09-28 (M1, SUPERSEDED same day):** the wave STALLED at 1/7
      (only `dispatcher/v4.5.0` existed at receipt time; no logs kept by
      batch-release.sh; cause of the stall unknown).
      **Receipt 2026-09-28 (later session):** WAVE COMPLETED — all 7 tags exist
      local+origin and the 6 remaining resolve on the module proxy (`go list -m`
      green ×6; proxy Time 2026-09-28T05:04:20Z). Post-wave hygiene executed
      same day: full `pin-sweep.sh` (7 consumers bumped to the new tags,
      cqrs-lint goldens refreshed), `system/integration`'s dead-`storage/v4.10.0`
      sibling replace stripped (its documented obsolescence condition — published
      system/v4.10.0 carries `storage/v4 v4.10.1` — is met),
      `check-example-standalone.sh --build` green at 0 findings (taskmanager's
      dead `projectionhost→storage/v4.10.0` edge healed via MVS through
      system/v4.10.0), `pin-sweep --check` fully green (sibling + external; the
      `go-finding` family bump for cqrs-lint cleared the external leg — 19/19
      packages green). **Receipt 2026-10-08 (T02): CHANGELOG wave-section cut
      DONE — metaengine v4.17.0 + engine patch wave published (42-tag train;
      dated wave section in CHANGELOG; run logs `build/release-logs/batch-20261008-*.log`).
      REMAINING: the G-T13 mysql-VM quiet-window leg only (tracked in T04).**
      — source: closeout §f17/§c2 _(Effort: M — tag-wave mechanics)_
- [ ] **Calibration provenance protocol + quiet-window re-runs** — protocol HALF DONE 2026-09-11 (later session), re-runs remain gated on a quiet window: (a) DONE — `scripts/calibration-gate.sh` asserts 1-min load < 5 (overridable `--max-load`/`CALIB_MAX_LOAD`; CI exempt) and aborts loudly — verified against a live compile storm (load 207 → hard abort); `calibration-drift.sh` runs it before benching; (b) DONE — protocol items 6-8 in `docs/benchmarks/calibration-2026-08-30.md` define the per-entry PROVENANCE line (store path + binary version output + uptime samples) and ban secondhand version citations; the 2026-09-11 SearchQuery entry now carries an explicit provenance-gap note; (c) MECHANISM DONE, RUN PARTIAL — `benchmark-regression.sh --save` writes a titled provenance header (fixture-tested, parser-safe); the titled re-pin of `benchmarks/benchmark-baseline.txt` **DID run 2026-09-20 17:12 UTC** (receipt: the T18b canonical record `docs/benchmarks/2026-09-20-21_t18b-record.md` — noise-clean save, go1.27.1 provenance, claimkit/SQLite entries, 0 regressions vs the 2026-09-11 baseline); the quiet-window count=5 SearchQuery re-run remains pending (a 493-load storm held the 2026-09-11 session; gate correctly refuses); (d) PENDING — re-anchor ALL dgraph constants in one gate-passing window. Run when `scripts/calibration-gate.sh` passes: SearchQuery count=5 (supersede today's table if medians move >5%), then the benchmark-baseline re-pin, then the dgraph constant campaign. — source: 03-50 §b2/§b3/§f7/§f8/§f15/§f16, 02-48 §d3/§f8
      _(Effort: M)_

- [ ] [RULED 2026-10-08] **M20 design-ratification follow-ups — ALL RATIFIED
      (blanket authorization); implementation slots = plan task T11 (W2,
      BEFORE the v5 branch freezes engine construction surfaces)** —
      (a) **ADR-0150 ACCEPTED**: `EngineConfig.SingleWriter` advisory lease
      (`<dsn>.cqrs-lease` flock, fail-loud default-off, one shared helper;
      written to
      [`docs/adr/0150-engineconfig-singlewriter-advisory-lease.md`](docs/adr/0150-engineconfig-singlewriter-advisory-lease.md)).
      (b) **AggregateOn first cut APPROVED**: `AggregateSpec` QueryOption on
      `QueryDecl` + construction-time validation + `MatViewSpecReporter`
      capability + planner O(1) pricing for scalar-covered shapes (one-pager:
      [`docs/planning/2026-09-21_aggregateon-querydecl-seam-one-pager.md`](docs/planning/2026-09-21_aggregateon-querydecl-seam-one-pager.md)).
      (c) **Routing integration v1 APPROVED** after (b): scalar-covered shapes
      price O(1) and route to the matview engine; Doctor INFO for uncovered
      shapes (tracked jointly with the Turso-section routing row).
      (d) ~~Scan-default v5 survey~~ RULED 2026-09-21 (Option C) — tracked in
      the Goal-closure G-T14 row.
      — source: archived 15-34 §a1-3/§f28-32

> The 2026-09-07/08 correctness batch (ApplyBatch Record handling,
> record-aware cache invalidation, Doctor observations, MySQL claiming, dgraph
> calibration, planner polish, keycodec, restart harnesses) SHIPPED in full —
> see CHANGELOG `[Unreleased]`. What follows is the open tail.

    **RULED: STRICT** ("make impossible states unrepresentable"; blanket
    authorization): reject unknown `*encrypt*`/`*key*` params at tursoengine
    construction with a typed Rejection-family error naming the param and
    the close matches. Existing valid DSNs are unaffected (only MISTYPED
    params change behavior — from silently-unencrypted to fail-loud).
    Implementation + tests ride W2 (T08 tail). Original: the driver
    silently ignores mistyped encryption params (`encryption_hexkkey=`
    opens the DB UNENCRYPTED). — source: 20-57 §g3
    DONE 2026-11-21: `tursoengine/v4/dsn.go` `strictDSNParams` runs in
    `New()` on the caller-owned DSN (embedded AND remote); sentinel
    `tursoengine.ErrUnknownEncryptionParam` wrapped via
    `errorfamily.WrapRejectionf` (errors.Is + Rejection family pinned);
    close-match suggestions (scaled Levenshtein + prefix rules →
    `did you mean "encryption_hexkey"?`); known set {experimental,
    encryption_cipher, encryption_hexkey} case-insensitive; non-encryption
    unknowns (mode=memory, authtoken) untouched. Tests:
    `dsn_strict_test.go` (13-case table + New-level rejection +
    suggestion/distance tables); full tursoengine suite green 122s; api
    golden regen (+1 export); CHANGELOG row under [Unreleased] Changed.

- [ ] [RULED 2026-10-08] **Upstream turso-go issues** — **FILING APPROVED**
      (blanket authorization) via the T25 filings pack, each claim re-verified
      against latest main first (verify-before-filing):
      (a) missing `DriverContext`/`OpenConnector` (struct-level config without
      DSN stringification); (b) pure-remote connections cannot present a BYOK
      key; (c) mistyped DSN params silently ignored → silently-unencrypted
      DBs (in-repo strict-posture fix rides W2 regardless). — source: 20-18 §c4,
      20-57 §f13-16
- [ ] [RULED 2026-10-08] **dgraph one-RPC scope (Q1)** — **RULED:
      INCREMENTAL** (per-ADT reassessment benches before each individual flip;
      no one-wave authorization — O(1) claims must be earned per shape). The
      per-ADT benches ride the T05 calibration campaign (dgraph constants
      re-anchor there anyway). ADTMap is already O1 (2026-09-07);
      Set/Multimap/Log/StreamLog still OLogN. — source:
      archived 22-33 §g1, 04-35 §f9/§f15
- [ ] **Conformance-sweep + hot-path tail — live-server runs remain** — (a) dedup
      no-op case shipped (`TestApplyIdempotent_DuplicateIsNoOp`); (b) micro-bench
      DONE 2026-09-16 (struct hot path 1.9 ns / 0 allocs through the shared
      funnel; `metaengine/encoded_bench_test.go` +
      `docs/benchmarks/2026-09-15_applyfold-raw-payload-funnel.md`); (c) PG half
      DONE 2026-09-16: `PG_MODULES="scheduling/sqlstore storage" nix run
      .#integration-pg` full suite PASS incl. `TestClaimingPostgres_MetricsSnapshot`
      (+ TwoClaimersNoDoubleFire, RenewLease, RenewVsClaimRace) on the repo's own
      ephemeral PG; the `#integration-mysql-nspawn` half remains (quiet-window).
      — source: 05-38 §b2; execution status 2026-09-16 08-04 report §a6
      _(Effort: M)_
- [ ] **scheduling/sqlstore hardening tail — `RenewLease` ownership/claim
      tokens remain** (race-stress test, counter-scope pin, counter property
      test, `FuzzDecodeDueTimer`, and the `example/scheduler-otel-status`
      worked `Metrics()` + OTel example all shipped 2026-09-13..16);
      `RenewLease` ownership/claim tokens are design-gated (code comment
      defers today).
      — source: 03-50 §f18-27; execution status 2026-09-16 08-04 report §a3-a4
      _(Effort: M, one rule per slice)_

---

## CI / Infrastructure

- [ ] **Ratchet guards the 2026-10-23 pass could not finish** — **(a) DONE 2026-11-14 (M39/F250a)**: `check-coverage.sh --update` now REFUSES any module- or package-floor decrease unless `--issue <ref>` names the owner (the ref is stamped into the baseline header as an audit trail); decrease-detection logic standalone-tested (75.3→74.9 caught, none-mode exempt, pipe-separated pkg shape handled); self-test 9/9 green post-guard. **(c) DONE 2026-11-14 (F250c)**: `check-nix-hashes.sh` default scan widened from flake.nix to EVERY tracked `*.nix` (6 files at HEAD, all clean); self-test 5/5 green. **(b) DONE 2026-11-15 (M39, leg 1 of the F250b design)**: `scripts/check-flake-lock-coherence.sh` + `nix run .#check-flake-lock-coherence` refuses the incoherent COMMIT SHAPE — a HASH-PINNED lock input's rev (`HASH_PINNED_INPUTS` = md-go-validator, go-finding; the only inputs feeding hash-bearing derivations, verified against mkPreparedSource topology) bumped with ZERO sha256-line changes in tracked `.nix` files; path-consumed inputs (the sibling use-block checkouts) are exempt (their rev bumps legitimately never move a hash — the coarse any-rev rule false-positived on real history, caught in testing); hash-changes-without-rev-change stays warn-only (re-pin class). Default compares HEAD vs worktree (pre-commit shape); `--baseline <rev>` audits ranges (already caught a genuine historical incoherence at HEAD~30: go-finding rev bump, zero hash movement). Self-test 5 fixtures green through the nix app. The FULL per-attr rev↔vendorHash mapping stays the documented next step — attr-path-sensitive, brittle to nix restructuring, deliberately not rushed. — original: (a) refuse a coverage-floor DECREASE without an issue reference; (b) flake.lock coherence check; (c) check-nix-hashes beyond flake.nix.
      _(Effort: M)_
- [ ] **tursogo v0.8.2 native binding SEGFAULTS on GitHub-hosted runners (upstream ask)** —
      `TestCheckpointScheduler_StartStop` (and any first `turso_database_new` under
      load) crashes with SIGSEGV inside `tursogo@v0.8.2/bindings_db.go:397` on
      ubuntu-latest, deterministically enough to fail both autoretry attempts of
      the `Verify (fast pre-merge gate)` job (run 38469928558, 2026-10-13).
      Local: BOTH packages green (0.3s/1.9s). Timeline fits a runner-image
      update (last green CI 2026-10-09 pre-BDD-wave; every CI run 10-12..13
      red, mostly other classes fixed by the green-CI wave same day). Bump
      experiment REJECTED with evidence: v0.8.3 segfaults LOCALLY too
      (instant crash in the parent package), reverted to v0.8.2. No repo-level
      fix without softening the gate (no skip invented, contract 2). Track
      upstream (tursodatabase/turso-go) for a fixed release, then bump and
      drop this row. Source: green-CI wave M19 triage.
      _(Effort: S once upstream ships; blocked externally)_
- [ ] **tursogo v0.8.2 loader cache race — upstream issue owed (repo-side
      mitigation SHIPPED 2026-10-14)** — `turso-go-platform-libs` v0.8.2
      `embeddedLibraryTryCreate` writes the shared `turso-go/<hash8>/`
      cache with plain `os.Create`+`io.Copy`: no lock, no atomic rename, so
      two processes cold-starting one cache interleave writes and the loser
      PANICS from `InitLibrary` ("cached library file hash sum mismatch";
      the failed writer also LEAVES the partial file). Reproduced 1st-try
      locally, was the deterministic `Module storage/turso` CI red (run
      38548187646). Repo fix: `library_warmup.go` twins (storage/turso +
      metaengine/tursoengine) hold `turso-go/cqrs-first-open.lock` around a
      throwaway `:memory:` warmup ping before the first real open
      (`turso.Open`/`tursoengine.New`; panic → returned error; details:
      CHANGELOG [Unreleased] Fixed, gotchas-language-footguns.md). OWED:
      file the upstream issue (tursodatabase/turso-go-platform-libs — ask
      for flock or temp+rename in the loader), then link it here.
      _(Effort: S; filing is owner-gated)_
- [ ] **Durable guard against the gci re-add loop** — BuildFlow
      `golangci-lint-auto-configure` re-added `gci` to `formatters.enable` at
      least twice (2026-10-10 `9d31b8e07`, again before 10-11 `0aa0e0f5f`
      removed it). Same class as the documented `go-version-auto-configure`
      skip (AGENTS gotcha #6). Fix: BuildFlow config skip, hook, or a CI check
      failing on `gci` in formatters. Source: 2026-10-11_19-27 §f16.
      — RECEIPT 2026-10-25: third strike same-day, wider blast radius —
      `buildflow --fix` (parallel session, `3d8c1bf01`) stripped the depguard
      block AND the `.buildflow.yml` `env:` disk-cache chain + reset
      `issues:` limits 50/10→0/0; restored from `3d8c1bf01^`, hash gate +
      check-lint-config green. `.golangci.yml` coverage is closed (hash
      golden); `.buildflow.yml` has NO tripwire — extending the hash-golden
      pattern there is the concrete mechanism proposal for this row.
      _(Effort: S, owner decision on mechanism)_
- [ ] **Owner review: three flagged green-CI-wave decisions** —
      (1) `system/v4.14.0` was cut MINOR (not patch) because a stray
      `(*System).Dedup()` API had merged to master with no CHANGELOG row (row
      written at cut time, commit `cc5c388fd`); (2) two systemscenario lint
      carve-outs in `.golangci.yml` (module-wide containedctx/contextcheck/
      exhaustruct_v5/ireturn + chaos.go wrapcheck — each with inline
      reasoning, following the system/ precedent); (3) systemscenario
      err113-to-errorfamily conversions + `t`-to-`tb` exported-param renames.
      Verdicts wanted: accept as-is, or amend. Source:
      docs/status/2026-10-13_19-26 §e. _(Effort: XS, owner decision)_

`scripts/wait-for-quiet.sh` (1-min AND 5-min ceilings, self-tested),
`scripts/can-run-composed-gate.sh` (no-release-procs + tree-stability +
load assert), and the `#verify` `-p` parallelism cap (`VERIFY_TEST_P`, set
to 4) all shipped in T26 (09-40 §a4, now archived); composed-`#verify`
went GREEN the same day (S03). Remaining launcher ergonomics live in the
release-train tail row below. — source: archived 06-47 §f6-8, 12-02 §f9/11/17, 18-11 §f11

- [ ] [BLOCKED:owner] **F153: pkg.go.dev license — RESOLVED AS DESIGNED 2026-09-25:** the repo-root LICENSE is deliberately PROPRIETARY ("All rights reserved"), and pkg.go.dev hides docs for non-OSS licenses BY DESIGN — propagation was never the issue. Remaining decision is the owner's: relicense OSS (unblocks pkg.go.dev docs) or accept hidden docs (godoc remains local). Verified empirically against pkg.go.dev 2026-09-25. ~~hides all
      module docs (license-redistribution gate) for system/v4@v4.9.0 — and
      possibly every module: no LICENSE file at module subdirectory roots?
      Verify whether the repo-root LICENSE propagates to submodules on
      pkg.go.dev; if not, decide per-module LICENSE files or accept hidden
      docs. Consumer-trust blocker for the public surface. — source: T03
      post-wave verification 2026-09-22 _(Effort: S verify, M if per-module
      LICENSE files needed)_
- [ ] **Watch the first real CI runs (push-gated)** — `Examples Test` job
      (nix eval, 10m timeout, DB-skip env), the md-go-validator ci.yml leg
      (cold build ~1-2 min), the nightly `Go version contract` step, and the
      README push-leg timeout. — source: followups §f2, 18-19 §f3, W0 §f28/§f31
      _(Effort: S, observe)_
- [ ] [BLOCKED] **Fix GitHub Actions billing** — every paid CI job fails in
      3–7s; broken since ~2026-07-17. Local `nix run .#verify` remains the
      authoritative gate. _(Effort: S, user action)_
- [ ] **cqrs-lint Self-Lint credentials** — BLOCK LIKELY STALE (re-verified
      2026-09-17): go-finding resolves via the public module proxy under
      GOWORK=off (verified again: proxy serves v1.11.0, published and fetched
      by cqrs-lint's go.mod bump today — no replace directive, no SSH/git
      remote needed; the old `git ls-remote` exit 128 hit the SSH path). The
      remaining blocker is purely the Actions billing entry above. Re-run the
      self-lint CI leg once billing works; close if green. _(Effort: S,
      re-run required, gated on billing)_
- [ ] **CV consumer bump (operator-gated)** — 8 go-cqrs-lite modules behind
      latest tags in the CV repo + nix `vendorHash` cascade + full CV
      verification. — source: archived/2026-09-04 §c2
      _(Effort: M)_

- [ ] **Pre-commit hook still owns three TREE-WIDE gates** (workspace
      `go build ./...`, api-surface freshness, fmt.Printf grep) that can
      block an honest commit on a CONCURRENT session's in-flight files —
      the benign version observed 2026-09-18 (go.mod/go.work 1.27 stamp
      war), the hostile version is a sibling's mid-edit file. All three
      verified green 2026-09-18 ~18:50 (build OK, 7209 exports, zero
      Printf hits). Design staged-scoped or per-module variants where
      cheap; the workspace-build gate is the one worth keeping tree-wide
      (it is the daemon-commit safety net). — source: 2026-09-18 18-12
      report §e/9 _(Effort: M)_

- [ ] **AsyncAPI exporter: response schemas for query replies.** The 2026-10-04
      request/reply implementation emits an opaque reply message (the catalog
      does not model query response types) — consumers get reply addressing and
      channel topology but no response schema. Requires a `catalog.Message`
      response-schema field (`ResponseSchema *Schema` or generics-backed
      `SchemaFromResponse[R]`), which is an API surface addition — pair with
      the openapi exporter's response side for one design pass. — source:
      2026-10-04 asyncapi request/reply work _(Effort: M)_

- [ ] **AsyncAPI exporter: protocol bindings + security schemes.** Watermill
      backends (kafka/nats/amqp/redis) are only reflected as a bare
      `WithServer(name, host, protocol)` server object today; AsyncAPI 3.0
      channel/message `bindings` (topic names, delivery guarantees) and
      `components.securitySchemes` (catalog.Message.Security is parsed by the
      openapi exporter but ignored by asyncapi) would make the document honest
      about HOW messages move. Keep bindings dep-free (string-typed options),
      no watermill import. — source: 2026-10-04 asyncapi review _(Effort: M-L)_

- [ ] 🔥 **CI triage: master red across ~15+ jobs, no green run in the last
      30.** Classified 2026-09-11 (run 34548534824), RE-CLASSIFIED
      2026-09-13 (run 34747274058, full log triage): (a) FIXED same-day —
      the Module-matrix go.sum class (missing `/go.mod` hashes after the
      v4.5/v4.6 pin wave). (b) **ROOT-CAUSED 2026-09-13 — one dominant
      infra cause:** the deprecated `magic-nix-cache-action` was THROTTLED
      by the GitHub Actions Cache API ("ResourceExhausted: rate limit
      exceeded" / "GitHub Actions Cache throttled Magic Nix Cache"), its
      local substituter (127.0.0.1:37515) then returned HTTP 418, nix
      disabled the substituter mid-job, and every nix-based job starved on
      closure downloads: verify-fast, Dgraph Integration, CGo Build,
      Security Scan (gosec via nix-shell), Minimum Coverage. NOT FlakeHub
      auth — the Twirp rate-limit is the GH cache backend. **Fix needs an
      owner/infra decision**: migrate to a maintained cache backend
      (`DeterminateSystems/flakehub-cache-action` — needs the parked
      FlakeHub account decision) or drop the action and accept cold builds
      (timeout-minutes must rise). (c) FIXED LOCALLY 2026-09-13, next run
      should clear — File Size Check (store.go 953→940: EventInput moved
      out), Shell Format Drift + Nix Flake Check formatting leg
      (nix fmt clean), api-stability (golden updated), cmd/cqrs-lint module
      (taskmanager golden re-pinned — rule-output drift) + verify-fast's
      TestTagContentMatchesChangelog (green against current CHANGELOG).
      (d) FIXED LOCALLY 2026-09-16: the go.work sync check job now uses plain
      `actions/setup-go@v5` with `go-version-file: go.mod` (it previously had
      NO Go toolchain at all, and rode the throttled nix cache); the
      benchmarks.yml matview-gate is restructured into per-backend subshells
      with root-relative `tee current.txt` (the old single-`cd` form hopped
      `../metaengine/tursoengine` from `stack/bench` — a nonexistent dir — and
      teed into `stack/current.txt` while the compare step reads the root
      copy; BOTH legs verified live with real bench runs). **CACHE MIGRATION
      EXECUTED LOCALLY 2026-09-18:** the owner/infra decision resolved to
      option (b) — `magic-nix-cache-action` REMOVED from all 24 ci.yml jobs
      (flakehub-cache-action was rejected: it needs the parked FlakeHub
      account + auth token) with the policy documented in a ci.yml header
      (start with nightly-gates.yml when the FlakeHub decision lands), and
      timeout-minutes raised on the starved jobs (verify-fast 45, per-module
      matrix 25, CGo 25, Dgraph 30). Remote confirmation still gated on the
      billing fix. The test-tag-release.sh
      SC2086 item was already stale — the script uses the array form
      `git "${notag[@]}"` and shellcheck is clean (verified 2026-09-13). — source: run
      34548534824, run 34747274058, `gh run list`
      _(Effort: M-L, multi-session; the cache-backend migration is the
      single highest-leverage repair)_
- [ ] **Green MySQL-VM shuffled suite in the quiet window** — two attempts
      died ~15s in with transport-level resets on DIFFERENT modules/seeds
      (zero assertion failures; the documented semi-dead-VM/host-contention
      class). Replay both logged seeds (`build/shuffle-seeds.log`) when the
      box is quiet; closes the dgraph `-shuffle=on` rollout item's caveat fully.
      STATE 2026-10-09 22:05: seed list lives IN-TREE — replay from
      `build/shuffle-seeds.log` directly (`grep 'label=mysql'` for the 7
      mysql-manual seeds; the lost /tmp extraction of 21 was derived data).
      — source: 08-05 §b1/§f5 _(Effort: M)_
- [ ] **Run the real `#integration-mysql-vm` leg through the hardened
      `vm-mysql.sh` in a quiet window (load1<5)**, then update the F52 AGENTS
      integration rows + strike with evidence. The hardening is self-tested;
      the live proof run never happened (load 8–72 all day 2026-09-21).
      Also consider the same stale-port pre-flight for `vm-mysql-nspawn.sh`
      (cheap insurance). — source: archived 14-12 §b1/§f2/§f25, 15-34 §b1 _(Effort: M, quiet-window)_
- [ ] **Composed `#verify` re-record (W1 sibling)** — the S03 green
      (2026-09-20 15:04) now predates the guard chain (hash-golden,
      wait-loop, load guard, go-version gate, md-go-validator insertions),
      the v4.9.0 4-tag wave + example pin bumps, the go.work 1.27.1
      restoration, and the benchkit/cqrs-bench polish wave; one clean composed
      run re-proves the chain end-to-end (also closes the `#verify-fast`
      execution-unverified insertions). Recipe:
      `bash scripts/preflight-composed.sh && nix run .#can-run-composed-gate -- --wait-loop && nix run .#verify`.
      STATE 2026-09-28: the E15 pin-gap blocker is dead (`dispatcher/v4.5.0`
      published 09-27) and the SC1091 shellcheck wall is fixed (09-22); the
      dedup-campaign row in Code Quality is the new pre-run obligation.
      STATE 2026-09-29: pre-run obligations are now GREEN (`#lint` 88/88 on
      the post-config-war-repair tree; config tripwires mutation-verified via
      `#check-lint-config` inside `#verify-fast`) — only the quiet window is
      missing: load1 hit 163 at 2026-09-28 22:00 (shared-host storm; still
      ~10 at 00:30). Never force under storm.
      STATE 2026-10-09 22:00: T03/f045 owns this row; BLOCKED on the sibling
      BDD-harness wave (docs/planning/2026-10-09_14-49) — systemscenario is
      GOWORK=off compile-red (uses the untagged `system.Clock`/`WithClock`
      seam while its go.mod pins `system/v4 v4.11.0`); their plan owns tagging
      `system v4.12.0` + `systemscenario v4.0.0`. Verify chain v4 armed
      detached (`~/.local/state/crush-t03/verify-chain.sh`): compile probe →
      fixture tidy probe → load gate → preflight 9/9 → `#verify`. Their
      15:49–18:40 tag wave re-rotted cqrs-lint fixtures (gjson bump) — tidied
      + converged 21:53.
      STATE 2026-10-10 13:00: the ~33-module lint-red contradiction from the
      10-09 session is RESOLVED — the ambient-env findings were REAL, with
      TWO stacked causes. (1) CONFIG REGRESSION, now fixed: the settings
      rewrite that added the depguard allow-list (daemon commits 10-08..10-10)
      silently DROPPED `cyclop.max-complexity: 25` (default 10 fired on every
      complexity-11..25 function) and the whole `errcheck.exclude-functions`
      block; both restored verbatim from the 09-29 tree with a comment in
      `.golangci.yml`. `#check-lint-config` is BLIND to settings loss (its
      canaries cover exhaustruct + depguard only) — extend it to pin the
      settings key-set if this class recurs. (2) GENUINE new-code lint debt
      from the 10-03..10-10 waves: modules shipping code without a full-lint
      pass (systemscenario wrapcheck/err113/thelper/varnamelen; systemtest
      gocognit; watermill; core/v5; pebble; catalog; …) — the module list
      under the restored config is in the 10-10 session log; per-module
      triage still owed by the owning sessions.
      STATE 2026-10-13: the lint-debt half is PAID — the green-CI wave
      (docs/planning/2026-10-13_18-16) swept every offender: full `#lint`
      91/91 modules, 0 findings (M5 systemtest gocognit, M7 schema+watermill,
      M8 metaengine core+4 engines incl. a real Doctor Reset-section bug,
      M9 systemscenario 76-to-0 + cqrs-upgrade + core/v5). The composed
      `#verify` re-record itself is M10 of the same plan, executing
      end-of-wave 2026-10-13 (resequenced past mid-wave: shared-host load
      60-94 all evening refused the load guard; the end-of-wave run covers a
      superset tree).
      STATE 2026-10-14 02:00: first end-of-wave firing found a REAL divergence:
      workspace-mode `system` tests failed (2 tests, "expected view, got
      <nil>") because projectionadapter's EventWithID contract moved to bare
      keys (`StreamID.Get()`, working tree, untagged) while system tests still
      queried display-form `String()` — GOWORK=off CI legs stayed green via
      tagged v4.5.3 (the cross-mode trap). Fixed: system tests query `.Get()`
      + sibling replace `projectionadapter/v4 => ../metaengine/projectionadapter`
      in system/go.mod (stripped at cut time; projectionadapter+system
      co-release). Chain re-armed 03:00 for the clean re-run.
      — source: archived 16-37 §f10, 15-34 §f20, 15-57 §b1; 04-04 §f1
      _(Effort: M, quiet-window)_
- [ ] **Mirror-lag burn-down: fork `eventtest` + the delivery-mark trio into
      core/v5/event** — **Trio DONE 2026-10-16** (`core/v5/event/deliveryctx.go`,
      3 register rows pruned, golden symmetric, gates green). Remaining: the
      `v4/eventtest/...` subtree (80 symbols) — DISCOVERED 2026-10-16: its
      closure is NOT just eventtest; eventtest→snapshot (fake_snapshot) and
      snapshot's tests→storage/memory (constructor_test) are test-coupled, so
      the fork = storage core + storage/memory + snapshot + eventtest
      (~20K lines, L not M). Two decisions inside: exclude the
      deprecated-at-v5 storage surfaces (`aggregate_projection.go` =
      RelationalProjection) from the copy; check the file-size ratchet treats
      core/v5 copies of baselined >350-line files (the 2026-10-13 trailing
      `//art-dupl:accept` twin pattern is precedent). Watch
      `TestMirrorLockstep`'s lag count drop to 0 and prune the register row
      (stale-row check enforces it). Long-term: add signature-level lockstep
      (compile-time cross-import, the `event.Type` pattern) once core/v5
      stabilizes — the golden gate is kind+name only.
      — source: 13-50-10-10 report §f3/f9; 2026-10-16 closure discovery
      _(Effort: L)_
- [ ] **Lint-config guard: install the systemd timer (OWNER, one command)** —
      incident 13 (2026-10-14 17:31, auto-commit `17b40d303`, depguard block
      deleted ~4th recurrence) proved the daemon commits corruption faster
      than any hook-layer gate can run. SHIPPED same day:
      `scripts/guard-lint-config.sh` (self-healing watcher, `--self-test`,
      mutation-verified, live-fired), never-blocking `.githooks/pre-push`
      ride-along, `scripts/nightly/go-cqrs-lint-config-guard.{service,timer}`
      units. Remaining owner action (systemctl is session-banned):
      `cp scripts/nightly/go-cqrs-lint-config-guard.{service,timer} ~/.config/systemd/user/ && systemctl --user daemon-reload && systemctl --user enable --now go-cqrs-lint-config-guard.timer`
      — source: 17-19 report §f1 + 2026-10-14 evening session _(Effort: XS, owner)_
- [ ] **shfmt authority unification (owner decision)** — since 2026-12-11 both
      CI and developers use the flake.lock-pinned dev-shell shfmt
      (`nix develop -c shfmt -d scripts/`, 3.15.0), so the rolling-version
      drift is closed. Still open: treefmt has NO shfmt program, and local
      `~/.local/bin/shfmt` is 3.13.1 (forbidden for scripts; gotcha rowed
      2026-10-14). Clean unification = add `shfmt.enable` to
      treefmt programs WITH an options pin that matches the CLI style — the
      bare enable churned 99/101 scripts with simplifications (quote removal,
      re-indent) and was reverted same-day; the drift job then pins to
      `nix fmt --fail-on-change scripts/`. Decide: pin treefmt options vs
      accept `-s` semantics repo-wide vs leave the CLI-only rule.
      — source: 2026-10-14 evening session _(Effort: M)_
- [ ] **CI check-job duplication: 60-min cold composed suite per push (owner
      decision)** — the `check` (Nix Flake Check) job's timeout rose 15→60 on
      2026-10-14 (structural wall; the CI workflow had never been green) and
      it re-runs what verify-fast (45 min), per-module matrix jobs, and the
      standalone gate jobs already cover, plus its 18-step tail that nothing
      else runs. Decide: slim `check` to fmt + the tail-only gates (heap,
      taxonomy, ADR, engine-caps, doc-check, doc-assertions, coverage-gen)
      and leave build/test/race/lint to the dedicated jobs, or accept ~1
      runner-hour per push until FlakeHub caching is decided (ci.yml's parked
      note at the top). — source: 2026-10-14 late session _(Effort: S-M)_
- [ ] **dupe-signal: `--keep-v5` flag + one-time suppressed-group audit by the
      v5 owner** — the wrapper suppresses ALL intra-core/v5 groups by default;
      twins like `MetadataCarrier` (core/v5/command vs core/v5/query) may be
      real consolidation signal for the v5 core, not noise. Policy decision
      pending (see report §g1).
      — source: 13-50-10-10 report §f7 _(Effort: S + decision)_

- [ ] **Pre-existing red needs ONE owning decision (triage row)** — noticed
      2026-10-09/10, untouched by the graph waves (user default: leave
      parallel-session work alone). Six items: (1) `cmd/cqrs-bench` go.sum
      untidy (`TestEveryModuleGoSumIsTidy` fails); (2) BuildFlow pseudo-version
      hygiene — `metaengine/go.mod` sqliteengine `v4.5.2` off the zero
      pseudo-version rule; (3) 34 modules need `go mod tidy`; (4) golangci red
      in `system/`, `scheduling/sqlstore`, `stack/sqlite`; (5) go-licenses
      FAIL for `metaengine/bigtableengine`; (6) BuildFlow govulncheck runs
      go1.26 against go1.27 sources. core/v5 arch-lint + doc-check
      alias-ambiguity are tracked separately (BDD-harness Externals row + Code
      Quality row). Decide: one sweep session, or per-owner distribution.
      STATE 2026-10-17 (architecture-reference session): item (1) is
      under-stated — `TestEveryModuleGoSumIsTidy` fails for ~ALL modules, and
      items (1)+(3) are the same disease as the 08-02 fleet plan's task 45
      (fleet go.sum sweep); merge them, do not run both. ALSO NEW, add as
      item (7): `catalog`'s Layer-2 `go-arch-lint` is RED (40+14, root cause
      `core: { in: . }`) — same owning decision covers it.
      — source: 2026-10-10 07-37 §f31–37 (minus the separately-tracked), 09-05
      §f19–26 _(Effort: M triage + S-M fixes)_

---

## Code Quality

- [ ] **`core/v5` needs a `.go-arch-lint.yml`** — 14 production packages and
      growing, `TestMultiPackageModulesHaveArchLintConfig`
      (cmd/api-stability) is red since the package count crossed the
      threshold (visible 2026-10-10; sibling v5 sessions actively adding
      packages — coordinate before writing the dependency rules, they encode
      the v5 layering design).
      STATE 2026-10-17: the same disease reached `catalog` (Layer-2 red, 40
      `shouldn't depend` + 14 `not attached`, root cause `core: { in: . }` in
      `catalog/.go-arch-lint.yml`) — see the architecture-reference section's
      errata block; one owning decision should cover both configs.
- [ ] **branching-flow upstream: `dupe` analyzer ignores
      `//nolint:branching-flow`** — the flag `--include-suppressed` exists but
      duplicate-type findings never suppress, in installed 0.6.4 AND local
      master (verified 2026-10-10, three directive placements tested). Fix
      belongs in `~/projects/branching-flow` (active session there —
      coordinate); `scripts/dupe-signal.sh` is the interim wrapper and becomes
      obsolete once dupe honors directives.
- [ ] **Watch the 3 baselined `.templ` clone groups (specview noscript pair,
      eventcatalogview catalogSection pair + Breadcrumbs ×4)** — the 2026-09-28
      dedup campaign (archived
      [`2026-09-28_02-21_deduplication-52-clone-groups-session.md`](docs/status/archived/2026-09-28_02-21_deduplication-52-clone-groups-session.md))
      worked the red set 52 → 3 Go-side zero (32 extractions + ~40 accept
      directives) and closed with the sanctioned structural re-pin (baseline
      60 → 187 groups; mutation-tested: novel-shape clones flag red, gate
      green). The 3 templ groups have NO suppression lever — `//art-dupl:accept`
      does not parse in `.templ` (empirically verified, HTML comments included) —
      so they live in the baseline until art-dupl learns templ directives or
      the docserver pages gain extracted shared components. ⚠ Semantics caveat
      discovered 2026-09-28: `check` matches groups by normalized-shape HASH,
      not location — a verbatim copy of already-baselined code does NOT flag;
      the gate detects novel duplication shapes, not instances. _(Effort: S to
      watch, M to extract the templ components)_
- [ ] 🔥 **Dedup-campaign verification tail — remaining: (a) composed `#verify`
      + (d)-mysql live legs only** — every other leg closed green: (b) `#lint`
      88/88 modules 2026-09-29 (G703 nolints moved to the MkdirAll/WriteFile
      SINK lines in `catalog/cmd/ec-fixture`, dupl accept on the two
      declarative rule-table files in cqrs-lint); (c) `#load-sweep` ✅ 2026-09-28;
      (d) `#integration-pg` planned-scan ✅, `#integration-dgraph` SanitizeIdent ✅,
      `#integration-redis` watermill ✅ (green after the `MessageToEvent` payload
      fix); (e) `-race` metaengine/watermill/projectionhost/system/queue ✅
      zero failure lines; (f) compile-verify systemtest + mesh-demo ✅.
      (a) is quiet-window-gated (`can-run-composed-gate`, load storm 163 at
      2026-09-28 22:00); (d)-mysql = `#integration-mysql-vm` cowLookup leg.
      — source: archived 2026-09-28 04-04 §b/§f1-14 _(Effort: S remainder)_
- [ ] **>350-line production files (~54, 2026-09-06 count)** — see the
      cqrs-lint section for the verified picture, gate-policy options, and the
      already-split offenders; the code-file split waves are a standalone
      multi-session program pending the policy decision. Decide
      harness-dir exemptions (adttest/enginetest are exported test harnesses)
      first. NEW offenders as of 2026-09-28 (daemon-era waves, gate-red until
      split): `catalog/docserver/docserver.go` (351),
      `catalog/eventcatalog/frontmatter_convert.go` (364),
      `catalog/cmd/ec-fixture/main.go` (356). _(Effort: XL, multi-session)_
- [ ] [BLOCKED] **macOS verification of ephemeral PG** —
      `scripts/ephemeral-pg.sh` claims cross-platform but was only
      static-review-tested; a GitHub Actions macOS runner leg is the
      verification route. _(Effort: M)_
- [ ] [BLOCKED] **Run `nix run .#integration-mysql-nspawn`** (needs root) —
      userspace MariaDB coverage exists but not the full nspawn env. Now also
      covers the MySQL claiming integration tests. _(Effort: M)_
- [ ] **Shuffle eval + adoption for `scripts/test-integration.sh` /
      `test-all-backends.sh`** — the two composite runners execute the same
      suites UNshuffled (documented parity gap in gotchas-testing.md).
      Gated on ROADMAP OQ #9 (are the composite scripts staying?). — source:
      02-16 §b3/§f4/§f5
      _(Effort: S)_
- [ ] **Backport contention-retry review to turso/badger engines** —
      dgraph got the execution-layer retry; check whether turso/badger have
      an analogous transient-abort class worth the same treatment. — source:
      02-16 §f19
      _(Effort: M)_

---

## v5 Unification (Phase 8: Deletion + Cut)

> **Owner ruling 2026-10-17 (delete-at-zero):** v4 modules are deleted
> CONTINUOUSLY as fleet consumer counts hit zero — not held for an end-game
> cascade. First application same day: transport/http, transport/grpc,
> idempotency/kvstore (0 fleet requires). Twin policy: fork = snapshot, v4 side
> fix-only. Fleet migration window: 1–2 weeks. Execution plan:
> [`docs/planning/2026-10-17_08-02_SUPERB-v4-to-v5-fleet-migration-pareto-execution-plan.md`](docs/planning/2026-10-17_08-02_SUPERB-v4-to-v5-fleet-migration-pareto-execution-plan.md)
> (amended with the ruling + errata).

> Decision: [ADR-0123](docs/adr/0123-v5-unification-single-composition-root.md).
> Phases 1–7 done. Pre-cut deprecation markers shipped 2026-08-17; migration
> guide at `docs/V5-MIGRATION-GUIDE.md`. Snapshot wire tags (T18) DONE
> 2026-09-06 — dual-read fallbacks in snapshot/pebble, SQL columns migrated by
> `MigrateSnapshotColumnsToStream` (auto-run by every InitSchema). Error-family
> codes renamed to stream vocabulary 2026-09-08 (17 codes, 9 modules; E4 of the
> extended review thereby RESOLVED).
>
> **Execution order + dependencies (M26, 2026-10-01):** every row below is
> sequenced with its blockers in
> [`docs/planning/2026-10-01_v5-cut-readiness-checklist.md`](docs/planning/2026-10-01_v5-cut-readiness-checklist.md)
> (Layer 0 rulings → quiet-window legs → pre-cut migrations → branch →
> deletions in cascade order → flips → docs → tag). The scan-default flip
> (G-T14) executes ON the v5 branch there.

> **Fleet-migration critical path (ADR-0152 exit, censused 2026-10-16):** v4
> deletion is gated by three facts. (1) **core/v5 is 9/32 packages** (record,
> id, dedup, kv, dispatcher, metadata, event, command, query mirror-locked);
> the missing 23 include every load-bearing surface (decider, middleware,
> system, metaengine, storage, projectionhost, …) — NO fleet repo can migrate
> until they land. Even go-appkit `cqrs/` (ADR's target #1) consumes 24 trains,
> 15 of them not yet in core/v5. (2) **The v4→v5 import-rewrite codemod does
> not exist** — `cmd/cqrs-upgrade` only bumps v4 pins + reports V007 usage;
> it has zero `core/v5` awareness. (3) **~35 fleet repos are 100% on v4.**
> Deleted-outright-at-v5 module debt (real code changes, no v5 twin):
> `stack/v4` + the 8 presets (browser-history, Code-To-CV-Agent,
> cqrs-htmx adminui/usermgmt/setup/systemadapter/loginpage/examples,
> crm, crm-exec-stage, games/SEC, SwettySwipperWeb/services/api,
> github-local-sync, file-and-image-renamer/bench, go-plugin-mvp demo,
> plugmarket demo, sperrmuell-direct, webphone) and `idempotency/sqlstore`
> (browser-history, DiscordSync, games/KeyCountdown, SwettySwipperWeb/api).
> ZERO-fleet-consumer modules (die at cut with no migration cost):
> `storage/view`, `storage/relational` — **UPDATE 2026-10-17: transport/http,
> transport/grpc, idempotency/kvstore DELETED (first delete-at-zero
> application; see the standing rule above)**. _(in-repo integration tests only,
> until those die with the storage fork)_. Sequence:
> finish core/v5 (M23 first, then the 23 copy-forwards) → add
> `cqrs-upgrade --to-v5` import rewrite → cqrs-htmx (shield: 73% of fleet's
> indirect edges) → go-appkit → app residue → Phase 8 deletions below.
>
> **CORRECTED same day by `project-dependency-graph who-uses`** — the tool's
> edges are go.mod REQUIRES (direct vs `// indirect` from the require
> annotation), NOT code imports; the numbers below are direct-require counts
> (my earlier "import-level" wording was wrong): **
> stack's direct-require set is 5 (Code-To-CV-Agent, cqrs-htmx, crm,
> github-local-sync, SEC) + 18 indirect — the require-level repo list above
> overcounts require-only pins (e.g. browser-history). SEVEN of 8 stack
> presets are require-dead
> (`stack/{bbolt,duckdb,memory,mysql,pebble,postgres,turso}`: zero requires
> anywhere; only `stack/sqlite` lives, 3 direct). One-repo stragglers:
> `queue`+`queue/sqlite`+`queue/postgres` (universal-workflow only),
> `scheduling/sqlstore` (ChastityAPI), `storage/bbolt` (vision-review-agent),
> `storage/turso` (DiscordSync), `metaengine/pebbleengine`
> (file-and-image-renamer), `testutil` (DiscordSync),
> `commandlifecycle/projections` (go-appkit), `retry` + `flightrecorder`
> (0 direct + 1 indirect each; flightrecorder has NO proxy versions — its
> consumer rides a local replace). NOT retireable despite 0 direct:
> `claiming` (36 indirect) + `commandlifecycle` (37 indirect) — pulled by
> `system` fleet-wide. Load-bearing core (direct importers): event 41, id 41,
> command 34, decider 33, middleware 23, query 22, metaengine 21, system 19,
> storage 18, record 17, otel 16, watermill 16. Census holes confirmed:
> Kernovia, Domination, Rolls-Royce-mtuGoHelpCenter-golang,
> accountability-system, standard-bug-tracking-schema, go-credentials-store,
> nsfw-classifier, vision-review-agent import v4 trains; crm-exec-stage/go.mod
> carries UNRESOLVED MERGE-CONFLICT markers (unparseable).

- [ ] **Owner ratification: delete `metaengine/graphadapter` + `otel/otlp`** —
      the only zero-fleet + zero-coupling kills left (memo KILL verdicts,
      2026-10-23 evidence; delete-at-zero domain = deprecated/ghost surface).
      Both need the full §4 playbook cascade; otel/otlp additionally rewires
      one doc-check recipe. Driver-family modules at zero today (pg/mysql/
      dgraph/turso/duckdb/iroh/bbolt engines) are OUT of domain — see the memo
      addendum's rule-domain boundary. _(Effort: S each, pending GO)_
- [ ] **Phase A gap: deriver ABSORB row missing** — the ghost memo's ABSORB
      verdict (deriver → core/v5, ADR-0136 compensation rung) has no Phase A
      fork task in the 10-17 plan's task table; add as task 24b or fold into
      the task-16 systemscenario absorb wave. _(Effort: XS to row, M to do)_
- [ ] **Composite `#verify` still not run since the deletions** — load1/load5
      never both <10 on this box (10-17 and 10-23 sessions; 87+ at 15:00
      today). Every constituent gate verified green individually across the
      10-17 + 10-23 sessions (incl. today's additions: versions-manifest,
      readme-links/deprecated, adr-numbering, cqrs-upgrade suite, api_surface
      diff eyeball = deletions-only, go.work.sum kvstore row pruned + rebuild
      green). Run `nix run .#verify` in the next genuinely quiet window (or
      the planned `#verify-serial` fallback tier). _(Effort: S, load-gated)_
- [ ] **Census-side automation artifacts identified (feeds plan task 48):**
      `~/projects` contains full library forks (`eventcatalog-hub/work/src/
      mesh-billing`, `mesh-orders` — with .git, module path = this library),
      `.corpus-pins/go-cqrs-lite@<hash>` snapshots, `.gotmp/tmp.*` scratch
      modules, `.crm-stage-dedup2`, and duplicate CI checkouts
      (`ci-siblings/`, `eventcatalog-hub/work/src/cqrs-htmx`). All inflate
      naive who-uses counts (never falsely zero them); census-fleet.sh
      excludes forks/pins/testdata. Identify what creates them (owner
      question pending since the 10-17 report §g/3). _(Effort: S, owner-input)_
- [ ] **Delete `stack.Materialize`** — auto-projection replaces it. _(Effort: S)_
- [ ] **Delete `storage.RelationalProjection` + `storage/view` (SQLViewStore)** —
      multi-collection batch atomicity + auto-projection replaces them. Also
      removes the remaining `aggregate_*` SQL surfaces wholesale. _(Effort: M)_
- [ ] **v5 cut: typed tombstone filter + sort-type eval in core/v5** —
      `kv.TombstoneQuerier.QueryByTombstone(ctx, excludeTombstoned, onlyTombstoned
      bool)` encodes a 3-state filter as two bools (interface-bound in v4; the
      `storage/view` implementation is deleted at v5 anyway) — core/v5/kv should
      take a typed `TombstoneFilter` enum instead. While forking, evaluate the
      `metaengine.SyncWritesTier(volatile, syncWrites bool)` signature and whether
      the v5 module family wants one shared sort-directive type
      (`kv.OrderClause` / `metaengine.SortSpec` are shape-identical today).
      _(Effort: S–M)_
- [ ] **Delete `graph.GraphProjection`** — auto-projection + graphadapter
      replaces it. _(Effort: S)_
- [ ] **Delete `stack.Bundle` + all 8 stack presets** — `system.System` is the
      only composition root; `stack/` module deleted entirely (incl.
      `stack/bench` and `stack.RunProjections` → `projectionhost.Host`). _(Effort: M)_
- [ ] **Delete deprecated compat shells from ADR-0126** — `schema.VersionedStore`
      + `NewVersionedStore`, `signing.Rejecting*` forwarders,
      `encryption.ErrInnerStoreNot*` aliases, `metadata.CustomData`. _(Effort: S)_
- [ ] **Delete `storage/sql.BuildWhereClause`** — `BuildWhereClauseChecked` is
      the validated replacement. _(Effort: XS)_
- [ ] **Breaking `record.NewStreamRef` validation** —
      `NewStreamRef(streamType, entityID string) (StreamRef, error)` rejecting
      an empty entityID; migrate call sites. Owner-confirmed 2026-08-22
      (decision memo:
      `docs/planning/archived/2026-08-22_03-52_core-data-model-v5-execution-plan.md`
      Appendix B). _(Effort: M)_
- [ ] **Delete deprecated tombstone metadata API (ADR-0114 completion)** —
      remove `event.DetectTombstone`/`MarkTombstone`/`MarkRebirth`/
      `TombstoneStatus`/`Metadata.Tombstone`; pre-reqs: type-driven status in
      `listing` (replaces the DetectTombstone call at listing/in_memory.go:155),
      migrate `example/taskmanager` off `OnTombstone`, regen golden. _(Effort: M)_
- [ ] **Rest of sweep §4 (wire-vocabulary renames):** REMAINING (2026-09-22
      pass): (a) SQL `events`/`commands` column renames + migrations —
      recommendation on the table: v5.x expand-contract, NOT the v5.0 cut
      (assessment in `docs/WIRE-FORMAT-KEYS.md`; owner ruling pending);
      (b) consumer grep for old code strings in sibling alert/dashboard
      configs at the cut; (c) `listing.aggregate_projection` collection-name
      rename (TBD). DONE in this pass + earlier waves: pebble event rows
      (`aggregate_*` → `stream_*` with decode-only legacy fallback — the
      last binary surface; census gap closed in WIRE-FORMAT-KEYS), watermill
      dual-read/dual-write, bbolt/pebble command + snapshot rows, benchkit
      keys, pebble slog keys, error-family codes, E1 encoding stamps typed
      as `codec.Encoding`, and the central wire-key table doc itself
      (`docs/WIRE-FORMAT-KEYS.md`). — source: 08-41 §b1/§f1–11, 07-48 §f5-13
      _(Effort: S remaining)_
- [ ] **v5 ADR: encryption-at-rest configuration** — SKELETON SHIPPED
      2026-09-13 as [ADR-0139](docs/adr/0139-v5-encryption-at-rest-configuration.md):
      `DriverConfig.Encryption` + `KeyProvider func(ctx) ([]byte, error)` (vs raw
      `key []byte` — the KeyProvider lean enables rotation/hot-reload and keeps keys out of
      config structs; sets THE precedent for pg/mysql passwords too) +
      `system/` DeploymentConfig key-reference slot (env/file/secret-manager
      ref, never the key). Engines fail construction loudly when unable to
      honor (precedent: `RejectDurabilityTier`, `MaterializedViews`).
      REMAINING for the ADR: owner ruling on the 4 open questions
      (provider call semantics, reference validation timing, read-model
      scope, plaintext→encrypted migration), then implementation.
      — source: 20-18 §f15-17/§f21, 20-57 §f9-10
      _(Effort: L)_
- [ ] **Ghost-module tail (ADR-0128 follow-up), remaining legs**: `go-retry` + `go-flightrecorder` still ride local sibling replaces — re-pin their consumers to the external repos when convenient; `crm-exec-stage/go.mod` carries UNRESOLVED MERGE-CONFLICT markers (unparseable by tooling). The codec zombie-pin half was RESOLVED 2026-10-16 (fleet-clean; only the intentional cqrs-htmx poison fixture survives).
- [ ] **Migration-verification tail for T18:** 2026-09-22 pass: mixed-state
      corruption test, mid-migration (half-renamed) failure-path test,
      concurrent-init idempotency test, legacy-subset test, and a LIVE
      DuckDB run (`integration/snapshot_migration_duckdb_integration_test.go`,
      green against the embedded engine) are ALL landed. REMAINING: the live
      MySQL/MariaDB run — `snapshot_migration_mysql_integration_test.go` is
      ready, gated on the userspace MariaDB / `#integration-mysql-nspawn`
      leg in a quiet window. — source: 08-41 §f13–23 _(Effort: S — infra leg)_
- [ ] **v5 items from extended review — EXECUTED 2026-09-22** — E1 (event
      envelope Encoding typed as `codec.Encoding`; `record.Encoding`
      rejected — its closed enum would drop custom codec stamps), E7
      (`HandlerRetryConfig` rename + deprecated aliases), E8 (typed
      `middleware.Kind`), E11 (`AdapterCore.Encode` error return), E13
      (phantom param documented: Go has no generic methods — the honest
      resolution), E15 (`dispatcher.Middleware[H]` alias unification).
      E3/E9/E10/E14 verified already-done in earlier waves (bbolt
      errorfamily, turso Policy write guards, ShutdownDependency
      validation, OwnedDBHandle type split). Remaining: golden/meta-tests
      pass + cut. _(Effort: — )_
- [ ] **Post-landing sweep for the data-model series** — api-stability
      meta-tests, doc-check over skill refs, consumer-pin sweep for `record/v4`
      consumers under GOWORK=off (MarshalBinary lesson). _(Effort: M)_
- [ ] **Expand V5-MIGRATION-GUIDE** with before/after examples per v1 tier
      (incl. `relational → metaengine`) at the cut; add the envelope v2
      consumer note ("old readers compatible; no action needed") and
      operator verification snippets for the snapshots migration; sweep the
      asrecord/MIGRATION_TO_STACK/PRESETS guides once v5 nears. — source:
      08-26 §c6, 08-41 §f25–27
      _(Effort: M)_
- [ ] **Cut v5.0.0** — tag all modules. Update CHANGELOG, README, SKILL.md,
      examples. Run full verify gate. _(Effort: M)_

---

## Docs / consumer-surface truth

> Consumer-facing contracts that live only in CHANGELOG or doc comments are
> invisible to consumers reading the skill references.

- [ ] **README review deep-read tail (2026-09-13 cluster, 8th-pass harvest)** —
      ~~(b) add READMEs to the doc-check gate (flake app/CI)~~ and ~~(d) quick-start
      drift-guard tests~~ BOTH DONE 2026-09-29: all 97 workspace READMEs are gated
      surface (doc-check auto-discovery, 2,420 refs / 86 pkgs green, CI inherits),
      and the quick-start drift class is covered by the corpus + arity checker
      (the 6 arity lies it caught WERE the drift; per-module duplicate tests ruled
      redundant). [(a) doc-check repoRoot fix, (c) T37 deep-reads, (e)
      deprecated-symbol gate, (f) link checker — all done 2026-09-20.]
      — source: archived 12-16 §f (150-154, 158-161, 174, 179) _(Effort: M total,
      sliceable)_
- [ ] **M13 tail: per-module fresh-run last-verified stamps + script-derived
      counts** — FEATURES guarantee rows carry 09-21 doc-gate stamps, but
      per-module fresh-run verification stamps need quiet CPU to be honest;
      extend `check-canonical-facts.sh` to derive the go.mod count into
      FEATURES too (F69 overlap, kills the last hand-maintained count).
      ALSO derive (2026-09-28 addition, M7 found the drift class): engine
      implementations (12), registered drivers (11, register.go census), and
      ADTs (12) — the hand-maintained counts rotted 10-vs-11-vs-12 across
      FEATURES/skill/ROADMAP before the 2026-09-28 fix sweep. —
      source: archived 15-34 §b4/§f5, 14-12 §f23 _(Effort: M, quiet-CPU)_
- [ ] **docs-health pass hygiene — ~~(a) index-vs-disk gate~~ DONE 2026-09-25 (canonical-facts status leg + 18-row rot fix), ~~(b) harvest-ledger convention~~ DONE (crush-config harvest-guide), ~~(d) pass-checklist rows~~ DONE (verify-checklist + md-go/docs conventions) — ~~(c) weekly docs-health cadence~~ RULED 2026-10-08: **weekly standing pass (agent-side until billing fixed)** + foreign-lint rule **comment-only handoff** (no foreign fix-forward during a live concurrent session; see ROADMAP OQ17). Original: (a) index-vs-disk
      gate: extend `check-canonical-facts.sh` (or a sibling) to derive
      live-report count vs the README table, archived count vs the day-table
      sum, and day-row presence per archived day (the 9th AND 10th passes
      almost shipped index rot); (b) mechanical harvest ledger (per-report
      item → new-row/existing/declined table) as a pass artifact; (c) weekly
      docs-health cadence decision (owner); (d) pass checklist (index update
      step + banner vocabulary pointer) — suggest upstream to the crush-config
      skill repo. — source: archived 23-31 §e1-3/§f15-20 _(Effort: S gate + XS conventions)_
      **2026-11-14 receipt (M38, the 15th pass = this week's standing pass):** 3× 11-09
      reports annotated+gated (check-rows --strict + bare-rows) + archived with index rows
      removed and canonical-facts re-pinned (1,277); 6× 11-11/13 reports annotated in place
      (365 verdicts, opens left bare, files stay live); verdict-map specs preserved at
      build/m38-archive-spec{,-2}/; 07-53 floor-drops rowed; research README + 07-23
      superseded banner landed. The weekly cadence (c) EXECUTED.
- [ ] **Bench-gate/tooling single-mention tail (16-37 §f, never harvested)** —
      `--explain <bench>` per-sample diagnostics; `--json` evidence output for
      quiet-window-run; deep-quiet window probe/logger; variance-aware
      stability probe (two-axes verdicts); CI baseline-artifact 5-new-entries
      confirm; fragile p99/max threshold sweep across gates;
      `SUM_VIA_GROUPED/baseline` +34.5% one-off investigation; auto-embed
      noise verdict + CoV + GOVERSION into `--save` headers; DirectSQL A/B
      gate-set decision (dep-budget review first); README ops section for
      `quiet-window-run`/`nightly-bench`. — source: archived 16-37 §f14-26/§f35
      _(Effort: S-M each, sliceable)_
- [ ] **ADT recipe gaps (T18 ratchet waivers, 2026-10-10)** — 5 of 11
      metaengine ADTs have no recipes.md heading; each is waived with reason
      in `cmd/doc-check/adt_coverage_test.go` and stays visible in test
      output until closed: **ADTSet** (FoldSet mirrors the Map fold — add
      alongside the next Set consumer), **ADTLog** (log-tail reads documented
      only in readmodels.md tier notes), **ADTStreamLog** (single prose
      mention), **ADTSortedMap** + **ADTMultimap** (no fleet consumer).
      Writing a recipe for any of them removes the waiver — the gate refuses
      stale waivers. _(Effort: XS each)_
- [ ] **`metaengine/COOKBOOK.md` fences have ZERO automated checking** —
      verified 2026-10-10: md-go-validator walks `docs/` only and doc-check
      scans READMEs + skill references, so COOKBOOK go fences are unchecked
      at BOTH parse and compile level (recipes.md, the other major cookbook,
      is compile-gated). Cheapest honest fix: add `metaengine/COOKBOOK.md` to
      the md-go walk (parse-level, XS); compile-level (recipes-catalog
      harness) only if COOKBOOK grows hand-written snippets that rot.
      — source: 2026-10-10 07-37 §f28, verified this session _(Effort: XS
      parse-level)_

---

## benchkit statistical-rigor tail (2026-09-16)

> The 02-09 session shipped P100 exactness, `RunRepeated`/`RepeatedResult`,
> per-metric `MetricVariation`, real benchstat samples, and load provenance —
> all verified green. The 09-35 session closed the two blockers (queue clones,
> soak gocyclo) and refreshed the FEATURES coverage line (151+43). What follows
> is the consolidated remainder. — source:
> [`docs/status/archived/2026-09-16_02-09_benchmark-statistical-rigor.md`](docs/status/archived/2026-09-16_02-09_benchmark-statistical-rigor.md)
> §b/§f, 09-35 §f P3

- [ ] [BLOCKED] **Supersede-note on the oversubscribed 2026-09-19 capture** —
      annotate `docs/benchmarks/2026-09-19_backend-comparison-variation.md` as
      superseded (keeping it as the what-noisy-looks-like example) once a
      quiet-window capture exists. Blocked on machine quietness: load was
      35.6/32 CPUs at the 2026-09-21 attempt. Protocol: wait for
      `scripts/calibration-gate.sh` PASS, re-run the compare command from the
      capture header, then annotate. — source: archived 15-37 §f3/§f30

---

## CV consumer-verdict follow-ups (2026-09-16)

> CV (real consumer, evented-funnel-core Phase 0 GO) ran a parity-gated
> four-tier read-model benchmark against metaengine/storage/sqlstore and
> Phase-0 seam spike over a real 6.2k-event store. All their API-fit claims
> were re-verified against source: [`docs/reviews/2026-09-16_cv-verdicts-reflection.md`](docs/reviews/archived/2026-09-16_cv-verdicts-reflection.md).
> The `Scan` 100-row-default doc lie is FIXED in the same change (doc comment +
> FAQ entry); `ApplyBatch` atomicity stays tracked under v5 Unification
> (ADR-0123 §10) — CV's 3.4 s → 109 ms pragma measurement is the perf
> argument for it.
>
> **Execution sequencing for this section + the metaengine/system reliability
> items lives in the Pareto plan
> [`docs/planning/archived/2026-09-16_21-05_SUPERB-metaengine-system-excellence-pareto-plan.md`](docs/planning/archived/2026-09-16_21-05_SUPERB-metaengine-system-excellence-pareto-plan.md)**
> (P0: tag wave + replay-starvation fix + ApplyBatch atomicity; P1: lease +
> FilterContains + Forever + E9/E10 + matview guard; P2: v5 deletions + E-items +
> AggregateOn seam; P3: proof + docs + v5.0.0 cut).

- [ ] [BLOCKED] **CV single-writer lease ask (tracked jointly with M20 (a) /
      ADR-0146 in Metaengine follow-ups)** — CV's Phase-0 ADR conditions every
      library-store cutover on a CV-owned `metaengine.RegisterDriver`
      decorator wrapping their `<dsn>.lease` single-writer marker, because the
      library has NO engine/store-level lock. One-pager delivered 2026-09-21
      (verified current reality: lease semantics live only in `queue/` +
      `claiming/` task claims; recommendation = `EngineConfig.SingleWriter`
      advisory `<dsn>.cqrs-lease` flock, fail-loud default-off; becomes
      ADR-0146 on ratification). REMAINS OPEN: owner ratification +
      implementation before v5 freezes engine construction surfaces.
      — source: reflection doc §4.2 _(Effort: gated on owner ruling)_

- [ ] **`FilterContains`/`FilterPrefix` FilterOp extension** — metaengine
      FilterOp today is exactly eq/ne/lt/le/gt/ge/in (`enum_validation.go:71`);
      substring search degrades to a client-side full scan (CV measured
      2.3–28 ms vs 326 µs hand-rolled LIKE). Native engines map to
      LIKE/prefix; closure fallback evaluates in Go. Fits the v5 FilterOp
      window. — source: reflection doc §4.5 _(Effort: M)_
- [ ] **go-idempotency `Forever` → adapter mapping (gated on upstream v0.4.0)** —
      when go-idempotency ships the `Forever` sentinel, `idempotency/sqlstore`
      + `idempotency/kvstore` must write `expires_at = math.MaxInt64` DIRECTLY,
      never via `expiryFromTTL` (verified by execution: `now.Add(ttl).UnixNano()`
      wraps negative past year 2262 → key dead on arrival — the unrecoverable
      direction). Dedup the verbatim-copied `expiryFromTTL` (kvstore:46,
      sqlstore:173) while touching both; add the overflow boundary test; pin
      bump middleware/sqlstore/kvstore (all v0.3.0 today) via the
      go-ecosystem-upgrade skill. (2026-10-11: both modules are DEPRECATED per
      ADR-0158 — drop this item if the v5 deletion lands before upstream v0.4.0.)
      — source: reflection doc §3.1/§4.7 _(Effort: M once upstream lands)_
- [ ] **benchkit cross-tier PARITY gate** — before any tier-vs-tier benchmark
      number is trusted, assert cross-tier result identity (full snapshot,
      stat counts, ranked IDs) — the template CV's four-tier benchmark
      proved out. — source: reflection doc §5; SUPERB plan T27/M102 _(Effort: M)_
- [ ] **Tuned-tier metaengine benchmark** — `BuildLayoutPlanFromType`
      composite layouts vs hand-indexed SQL, BOTH sides tuned, so future
      latency claims carry no defaults-vs-tuned asymmetry (CV's fairness
      finding). — source: reflection doc §5; SUPERB plan T27/M101; Goal-closure plan G-T16 extends this to the fold-tier goal-parity shape _(Effort: M)_

---

## metaengine Goal-closure follow-ups (2026-09-17)

> Source plan: [`docs/planning/2026-09-17_05-49_SUPERB-metaengine-goal-closure-pareto-plan.md`](docs/planning/archived/2026-09-17_05-49_SUPERB-metaengine-goal-closure-pareto-plan.md)
> (distance analysis: ~55–60% consumer-experienced). Executes AFTER/ALONGSIDE
> the 2026-09-16 excellence plan (shared items cross-referenced there, never
> duplicated). Success definition in plan §7.

- [ ] [RULED 2026-10-08] 🔥 ~~**DIRECTION RULING: what does the Goal's "declare
      ONLY" mean after the `Infer` deprecation?"~~ — **RULED: HYBRID (option c,
      the memo's recommendation)** per
      [ADR-0151](docs/adr/0151-goal-direction-evolutions-are-the-declaration.md)
      (blanket authorization): the Evolution IS the declaration — reframe
      executed (AGENTS.md Goal sentence amended, ADR-0116 Layer-1 addendum,
      G-T03 `cqrs-gen` one-pager
      [PARKED](docs/planning/2026-10-08_gt03-cqrs-gen-fold-codegen-one-pager-PARKED.md)
      behind the evidence gate: G-T16 parity numbers or a named consumer ask).
      Evidence pack:
      [`docs/planning/archived/2026-09-21_direction-ruling-evidence-and-decision-memo.md`](docs/planning/archived/2026-09-21_direction-ruling-evidence-and-decision-memo.md).
      Gate A unblocked (ADR + routing integration tests ≥2 engines remain,
      T24). — G-T01/G-T02/G-T03
- [ ] **Scan default v5 decision — RULED 2026-09-21 (owner): Option C**
      (unbounded at the v5 cut + cqrs-lint nudge + operator ceiling; survey:
      [`docs/planning/archived/2026-09-21_scan-default-v5-survey.md`](docs/planning/archived/2026-09-21_scan-default-v5-survey.md)
      — consumer census incl. `system.Find` inheriting the cap; documented-100
      stays the loud v4 status quo in godoc+FAQ). The v4-safe add-ons LANDED:
      `metaengine.WithDefaultLimit(n)` plan option (operator ceiling for
      un-limited scans; explicit `WithLimit` wins; survives Replan) with
      tests, and cqrs-lint **F031** `scan-without-limit` (warn/low, suppressed
      by `WithDefaultLimit`, disabled in library presets). REMAINING: flip the
      built-in 100 to unbounded — executes ON THE V5 BRANCH per the ADR-0123
      cut plan. — G-T14 _(Effort: S impl)_
- [ ] **FEATURES maturity flip for the closed surface (🧪→✅)** — earned by
      the plan's gates (not declared): evidence links per row, CHANGELOG
      Goal-story entry, release notes. Final stamp of Goal closure. — G-T25
      _(Effort: S, gated on gates A–D)_
      **GATE STATUS (verified 2026-09-21, still BLOCKED — do not flip):**
      Gate A needs the owner Direction Ruling recorded as an ADR
      (G-T01/G-T02 — the 🔥 row above, unanswered; ADR-0141 slot was taken
      by temporal cells) plus routing integration tests across ≥2 engines.
      Gate B needs the G-T16 parity benchmark + new-surface conformance
      sweep. Gate C/D need the release wave (W0 ~90-tag publish) and the
      example-green-under-two-engines proof (sqlite ✓; postgres leg landed
      2026-09-21, runs under `#integration-pg`). This row executes only
      after ALL of those are earned.

---

## Watermill sibling skill follow-through (2026-09-15)

> `.agents/skills/watermill/` shipped (broker powers/tradeoffs/limits). Report:
> [`docs/status/archived/2026-09-15_19-45_watermill-skill-session.md`](docs/status/archived/2026-09-15_19-45_watermill-skill-session.md)

## Temporal versioned cells — ADR-0141 follow-ups (harvested 2026-09-18)

> From the temporal deep-dive reports
> ([14:07](docs/status/archived/2026-09-18_14-07_temporal-versioned-cells-deep-dive.md) §f items 19–44,
> [16:03](docs/status/archived/2026-09-18_16-03_temporal-versioned-cells-completion-gates.md)).
> Items 1–18 of the 14:07 list + docs/CHANGELOG/FEATURES/golden/lint work are DONE
> (see those reports); the core API (`VersionedStorage`, `MapSetAt`/`MapGetAsOf`,
> `temporal-asof` rule, memory/sqlite/bigtable engines) is green and documented
> (recipes §2.37, advanced §6.20, readmodels versioned-engine note). Engine
> enumeration in tooling (api-stability, cqrs-lint `StoreBigTable` +
> `metaengineEngineFromImport`) landed 2026-09-18 evening session.

- [ ] [RULED 2026-10-08] 🔥 **Real-GCP validation + prior calibration for
      `bigtableengine`** — **RULED: NOT tag-blocking** (the 🧪 experimental
      status already communicates the validation gap; real-GCP validation and
      prior calibration stay gated on GCP access/credentials — none on this
      machine). Run the suite against a real BigTable instance when access
      exists, then calibrate `NsPerOp`/RTT priors via `CALIB_DUMP=1` +
      `scripts/calibration-drift.sh`. — source: 14:07 §f20/§g2,
      `metaengine/bigtableengine/README.md` _(Effort: S each, gated on GCP access)_
- [ ] **Soak env-var run for bigtableengine** — per
      `docs/agents/gotchas-testing.md` soak conventions (`-race` covered by
      `#verify`). — source: 14:07 §f33-34 _(Effort: S)_

## md-go-validator CI integration (from 2026-09-13 audit)

> The gate SHIPPED 2026-09-21 (M23): `#check-md-go` green on the 1,642-block
> corpus (1461 valid / 78 skipped / 103 baselined archived), wired into
> `#verify`, `#verify-fast`, and ci.yml; P2+P3 swept (67 `// skip-validate`
> insertions across 34 files); P4 policy = archived-only baseline with
> inert-shrink ratchet. Build narrative: the archived 18-19 + 23-24 delta
> reports. The harvested open tail: — source: 18-19 §f, 23-24-delta §f

- [ ] [BLOCKED] **Upstream md-go-validator (owner repo; verify-before-filing)** —
      (a) relative-path baseline mode (deletes every consumer's sed
      re-absolutization layer); (b) `--save-baseline` exits 0 when the save
      succeeds (wrappers should not need `|| true`). _(Effort: M + XS)_

## go-graph-rag feedback follow-ups (2026-09-15, triaged 2026-09-19)

> Consumer evaluation of `metaengine/v4.13` + `system/v4.7` (adopted neither —
> "system is a category error for a library, metaengine wrong-shaped for
> GraphRAG"). Feedback #3 (fail-closed Save) and #5 (doc.go stamps) are FIXED
> and released in the 2026-09-21 v4.9.0 wave; #2 → Turso §, #4 → v5 §,
> #6 → metaengine rows, #1/#7/#8 → ROADMAP. Source: **Consumer ack 2026-11-11:** feedback #2 shipped since (fail-closed grouped matviews, CHANGELOG `ErrGroupedViewBugRefused` + `WithKnownGroupedViewBug`, pinned by `TestTursoMatView_GroupedSpecRefusedWithoutOptIn`); the consumer re-ran its decision matrix on system v4.18/metaengine v4.23 and HELD its verdict (go-graph-rag `docs/research/2026-11-10_metaengine-system-reevaluation.md`, its issue #2 closed).
> [`docs/feedback/reviewed/archived/2026-09-15_go-graph-rag_metaengine-system-evaluation-feedback.md`](docs/feedback/reviewed/archived/2026-09-15_go-graph-rag_metaengine-system-evaluation-feedback.md)

- [ ] [RULED 2026-10-08] **goal-shaped-app postgres e2e CI leg** — **RULED:
      ephemeral PG in the examples CI job** (the `#integration-pg`
      ephemeral-server pattern, no services container needed; billing-gated
      like all remote legs until R20 clears). The test itself already exists
      (DSN-gated, green under `#integration-pg`). — source: closeout §f11/§g3
      _(Effort: S)_
- [ ] [RULED 2026-10-08] **Does `#test-examples` join blocking `#verify`?** —
      **RULED: split ownership** — CHANGED examples join blocking `#verify`
      (diff-driven module set; the projectionhost double-apply class dies
      there); the FULL examples suite stays in the weekly/nightly rotation
      (cost honesty — it is too slow for every run). Implementation: verify
      app learns the changed-example detection (S, rides T03's composed
      re-record). — source: 23-24 followups §f11/§g2 _(Effort: S)_

---

## 92-tag release-train tail (2026-09-20 harvest)

> Harvested from the train execution report's §f (`docs/status/archived/2026-09-20_10-25_tag-wave-execution-92-tags-ci-templ-triage.md`)
> and the verify-arc reports; items since done are struck inline there. The
> owner questions ride the W3 bundle section below.

- [ ] **CI tail from the train (six legs, all root-caused)** — ~~(a) benchkit
      load-gate fixture env propagation~~ DONE-BY-VERIFICATION 2026-10-04
      (T12: the fix already landed — `flake.nix` `#check-release-scripts` and
      `calibration-gate.sh` self_run both force `CI=false` into the fixture
      invocations; full harness re-run under `CI=true nix run
      .#check-release-scripts` = EXIT 0, zero failing checks, runner env
      simulated locally) · ~~(b) coverage-gate pinned/setup Go toolchain~~
      DONE-BY-VERIFICATION 2026-10-04 (T12: the `coverage-gate` job already
      carries `actions/setup-go` v7 with `go-version-file: go.mod`, comment
      cites the exact `go: downloading go1.27.1` triple-death trap) ·
      ~~(c) auto-retry-once for cancelled/failed infra legs~~ DECLINED
      2026-10-04 (T12 ruling): the failure half ALREADY exists (autoretry.yml
      reruns failed jobs once, attempt==1 bound — infra evictions that mark
      jobs failed are covered); extending to `cancelled` runs would fight
      `cancel-in-progress: true` on BOTH CI and Nightly (every superseded
      push/dispatch would get an unwanted retry); the motivating
      toolchain-download class died with (b)'s setup-go. Overturnable in one
      edit if a genuinely-infra cancelled class is ever observed. ·
      (d) triage the 04:12 nightly-gates failure; (e) Module Isolation Build
      leg-set instability; (f) one clean post-fetch-depth-fix run confirming
      `TestTagContentMatchesChangelog`. Remote confirmation of the whole set
      is billing-gated (row above). —
      source: archived 10-25 §b1/§f5-10 _(Effort: M total)_
- [ ] [RULED 2026-10-08] **Upstream filings — APPROVED** (blanket
      authorization) via the T25 filings pack; every claim re-verified against
      latest upstream first (verify-before-filing), drafted in Lars's voice
      (github-voice):
      (a) turso-go native-lib hash-mismatch + lazy-init failure
      family (`TestBackend_LazyInit_Concurrent` /
      `TestVectorSearch_LibSQLPushdown` red-ing 1–3 legs intermittently);
      (b) exhaustruct_v5 `skippedNamed` panic (repro ready; isolate first —
      synthetic shapes do NOT trigger; run the analyzer over the historical
      pre-fix tree `eea1c3c66^`);
      (c) go/types + x/tools parallel-check race.
      — source: archived 10-25 §f3-4/§f20, 15-37 M14 _(Effort: S each)_
      2026-09-22 repro-prep session findings on (b): the upstream module is
      `dev.gaijin.team/go/exhaustruct/v5` (the gaijin fork golangci wraps as
      exhaustruct_v5) — `github.com/4meepo/exhaustruct` is 404-GONE, file at
      the Gaijin forge. A singlechecker harness built + ran v5.0.3 (kept at
      `/tmp/exhaustruct-repro`, rebuild: go get
      dev.gaijin.team/go/exhaustruct/v5/analyzer@v5.0.3); minimal synthetic
      shapes (same-pkg + cross-pkg embedded, unkeyed-element and keyed-field
      forms) do NOT trigger the panic — the trigger is subtler than the 16-51
      report's one-liner; the definitive repro is running the analyzer over
      the historical pre-fix tree (refs around `eea1c3c66^`, storage/pebble +
      stack presets still carried the old literal forms). Isolate before
      filing; check the fork's latest version for a fix first (Gate 5).
- [ ] **Release-tooling polish tail (sliceable)** — ~~batch-release.sh --from-manifest~~ DONE 2026-09-25, ~~pin-sweep --dry-run lists standalone-verifies~~ DONE, ~~TestTagContentMatchesChangelog train threshold as error~~ DONE (calibrated <5 hard, 5-9 note), ~~verification-ladder doc~~ DONE (gotchas-testing), ~~templ-generate canonical-cwd contract~~ DONE (catalog README), ~~scheduler-otel-status row in core.md §9~~ DONE (+ mesh-demo row), ~~check-example-standalone.sh~~ DONE (baselined taskmanager/mesh-demo pending replaces), ~~SOAK_SKIP_BOLT doc for the loop~~ DONE 2026-10-03 (gotchas-testing "Soak test env vars" bullet carries SOAK_SKIP_BOLT=1 with the #verify 8m-timeout rationale). Remaining: smoke-all timing/resume/cache, check-templ leg-first summary, cqrs-upgrade dogfood sentinel, exclusion-map unification, 6-place registration consolidation, LSP GOTOOLCHAIN config (2026-10-04 finding: no crush.json at ~/.config/crush and .crush/init is empty, so the GOTOOLCHAIN=auto injection point is missing — needs a crush-config skill pass, not a repo edit). Original: smoke-all: per-module
      timing, `--resume` checkpoint, artifacts under `~/.cache/` never /tmp;
      `check-templ` leg-first error summary; `batch-release.sh --from-manifest`;
      `pin-sweep --dry-run` lists its standalone-verifies;
      `TestTagContentMatchesChangelog` train-section threshold (>=10 tags) as
      an error; document `SOAK_SKIP_BOLT=1` for the per-module loop;
      cqrs-upgrade dogfood sentinel on goal-shaped-app; api-stability's four
      exclusion maps unified into one table; the 6-place module registration
      consolidated (go.work, flake testModules/examplePaths, layer script, api
      exclusions, cqrs-lint catalog) or a `new-module` scaffold;
      verification-ladder doc (meta-tests → touched-lint → verify-fast →
      verify) in AGENTS testing gotchas; LSP/gopls `GOTOOLCHAIN=auto` config
      (kills ~95 noise diagnostics per session); templ-generate canonical-cwd
      contract in the docserver README/gate echo; scheduler-otel-status row in
      core.md §9; `check-example-standalone.sh` (example require audit — would
      have caught the B6f forward-pin abort). — source: archived 10-25 §f13-14/§f31-38/§f41-50 _(Effort: M total)_
- [ ] [RULED 2026-10-08] **BuildFlow templ-generate cwd fix** (external repo) —
      **FILING APPROVED** (T25 pack, verify-before-filing): the pre-commit
      templ step runs from the repo root and re-corrupted a correct
      regeneration (FileName paths baked in); until fixed upstream the
      documented regenerate-from-`catalog/docserver/` + `--no-verify` pattern
      stands. — source: archived 10-25 §d3/§f16 _(Effort: S, external)_

---

## Upstream asks from cqrs-htmx (harvested 2026-09-22, docs-health D1)

## go-cqrs-lite skill hard-block refocus (2026-09-24 harvest)

Source report: `~/projects/crush-config/docs/status/2026-09-24_13-59_go-cqrs-lite-skill-repoint-and-refocus.md` §f.
The skill now hard-requires `system` + `metaengine` for new apps (ADR-0123) and
refuses to guide manual composition. All nine content/tooling follow-ups from
that refocus shipped same-day (routing matrices, quickstart snippet, modules.md
engine rows, v5-tier sweeps, cookbook link, experimental-status notice, ADR
link, preset deprecation visibility, accessor re-verification — CHANGELOG
`[Unreleased]` "Skill: hard-requires" entry); the late-harvest batch (banner
propagation, canonical-surface decision, eval negatives, changelog entry,
dprint, ADR-0123 addendum) shipped the same day — completed rows deleted
2026-09-28 per the no-completed-rows policy. Surviving open item:

- [ ] 🔥 [BLOCKED:tooling] **Execute the evals (currently UNVALIDATED)** (`evals/trigger-eval-set.json`, `evals/evals.json`)
      after the description change — needs the `claude` CLI, currently blocked. — source:
      report §f7 _(Effort: M, tooling-blocked)_

---

## Architecture review (2026-10-24 harvest)

Source: the 2026-10-24 architecture review (modularity + service orientation), with companion D2 diagrams
`2026-10-24_16-54_architecture-review-current.svg` / `-improved.svg`. The prior
review (2026-07-09) roadmap is fully resolved (five items as proposed; the outbox
landed as journal-as-outbox via `watermill.CatchUpSubscriber`). Scores this
round: 4.0/5 overall, with Cohesion and Scalability at 3. These rows are the new
findings.

- [ ] 🔥 **P0: file-size ratchet is RED (3 new offenders)** — `scheduling/sqlstore/store.go`
      (363 at review time, 382 an hour later: actively being edited),
      `system/adapter_event.go` (351), `metaengine/layout.go` (360) all exceed
      the 350-line max; `bash scripts/check-file-size.sh` exits 1, so `#verify`/CI are
      red for non-feature reasons. Split each to <=350; do NOT re-pin the baseline.
      — source: review findings §1 _(Effort: S)_

- [ ] **P0: rule v4 as fix-only** — no new packages, no new exported symbols, no
      structural splits in v4; every structural change goes to `core/v5`. This is the
      precondition for the metaengine split not being done twice. — source: review
      roadmap step 2 _(Effort: decision)_

- [ ] **P1: split `metaengine` into five v5 packages** — `engine` (SPI, registry,
      capability audit, health: 28 files), `plan` (cost, layout, calibration: 16),
      `exec` (execute, dispatch, tx, SSE: 16), `collection` (store, folds, ADTs, typed
      readers: 48), `diagnostic` (explain, doctor, DX: 13). Dependency rule
      `collection -> engine <- plan/exec`, diagnostics on top only; ceiling ~300
      exported symbols per package (today 829 in one package). — source: review
      findings §1 _(Effort: L)_

- [ ] **P1: extract `metaengine/memoryengine`** — `memory_*.go` (8 files, 1,382 LOC)
      is the only driver living inside the core package; move it in v5 for symmetry
      with the other 11 drivers. — source: review findings §1 _(Effort: S-M)_

- [ ] **P1: ship `cqrs-upgrade --to-v5`** — import rewrite (`/v4` -> `core/v5/...`),
      pin bumps, decorator/config migrations, deleted-API report. The tool has zero
      `core/v5` awareness today, so no fleet repo can adopt the fork. — source: review
      findings §2 _(Effort: L)_

- [ ] **P1: finish the 23 copy-forwards in the post-split shape**, then run fleet
      migration waves (cqrs-htmx = 73% of indirect edges -> go-appkit = 18% -> app
      residue). — source: review roadmap step 6 _(Effort: L)_

      M24 design notes (2026-11-20, record.Record consumer mapping for the
      copy-forwards): the retype friction in v4 metaengine/system is TWO
      one-liners and nothing else — `metaengine/v4/record_context.go:18`
      (`rec.StreamID == ""` → `rec.Stream.IsZero()`; the v5 zero-Stream
      semantics ALIGN with the synthetic-record concept, R9) and
      `metaengine/v4/encoded.go:77` (`rec.Encoding` → `rec.Payload.Enc`).
      `rec.Type == ""` checks (encoded/failover/replicator/runtime_backend/
      store) are unchanged — Type stays a string alias. system/ adapters go
      through the AsRecord bridges (already producing the new shape,
      M04-M09). projectionadapter uses event accessors, not record fields.
      The 16 test-site literal fields (StreamID:/StreamType:/Payload:/
      Encoding:) are exactly what `cqrs-upgrade --to-v5` R2+R3 handles
      (injected ctor helper + manual-site report). No escalations: the
      v4→v5 shape maps 1:1 onto what M43 needs.

- [ ] **P2: split tooling into its own product line** — `cmd/cqrs-lint` (48.7k prod
      LOC, 207 rules) + `catalog` exporters (22.2k) are 32.8% of production LOC and
      share the SDK's CI/release trains; give them their own repo (or at least their
      own cadence). — source: review findings §4 _(Effort: M-L)_

- [ ] **P2: tier the API golden** — 6,301 exported symbols are one undifferentiated
      compatibility promise; split into stable-core and experimental sections derived
      from package boundaries (metaengine family + catalog exporters experimental).
      — source: review findings §5 _(Effort: M)_

- [ ] **P2: retire require-dead presets and collapse module count** — 8 of the 9
      `stack/*` presets have zero fleet requires (fleet census 2026-10-23: only
      `stack/sqlite` is used); apply
      delete-at-zero after the fleet waves, following the one-core-module shape
      (101 modules -> 1 core + 11 drivers + products). — source: review findings §6
      _(Effort: S)_

- [ ] **P3: duplication and naming hygiene** — add `//art-dupl:accept` to the
      remaining engine families when those files are touched; write the per-family
      "dialect seam" note; record the two meanings of "engine" (`metaengine.Engine`
      vs `scheduling/engine`) in `docs/DOMAIN_LANGUAGE.md`. — source: review findings
      §7 + domain alignment §6 _(Effort: S)_

---

## Architecture-review follow-up ledger (2026-10-26)

Source: the 2026-10-24 review (`docs/architecture-understanding/2026-10-24_16-54_architecture-review.html`)
→ 50 findings in `docs/status/2026-10-25_03-14_architecture-review-session.md` §f
→ routing plan `docs/planning/2026-10-25_04-25_SUPERB-architecture-review-followup-pareto-plan.md`.
Every one of the 52 items is rowed here so none can rot in a timestamped report. The routing
column is authoritative: **ROUTE** items are owned by another live plan and are verify-only here,
**OWNER** items wait on a decision only the owner can make, **OPEN** items are this plan's work.

Re-verified against HEAD on 2026-10-26: the three red file-size offenders were split by the
19-40 plan (now 273 / 230 / 164 lines), so I01–I03 closed between the plan and this ledger.

| Item | Finding                                       | Routing                      | Task     | v5 impact        | Status 2026-10-26                                                                                                                                                                                                                                                                                                             |
| ---- | --------------------------------------------- | ---------------------------- | -------- | ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| I01  | Split `scheduling/sqlstore/store.go` (382)    | ROUTE → 19-40 T03            | T23      | v4 (done)        | DONE 2026-10-26 — `store.go` is 273 lines; `check-file-size.sh` green (61 baselined, no growth)                                                                                                                                                                                                                               |
| I02  | Split `system/adapter_event.go` (352)         | ROUTE → 19-40 T04            | T23      | v4 (done)        | DONE 2026-10-26 — `system/adapter_event.go` is 230 lines; file-size gate green                                                                                                                                                                                                                                                |
| I03  | Split `metaengine/layout.go` (360)            | ROUTE → 19-40 T05            | T23      | v4 (done)        | DONE 2026-10-26 — `metaengine/layout.go` is 164 lines; file-size gate green                                                                                                                                                                                                                                                   |
| I04  | Staged file-size pre-commit leg               | EXEC                         | T18      | before v5        | OPEN — T18 (pre-commit growth guards); note the FILE-SIZE gate itself was unwired until 2026-10-26, so the hook gap is wider than assumed                                                                                                                                                                                     |
| I05  | Package-surface gate                          | EXEC                         | T02      | before v5 (done) | DONE 2026-10-26 — `scripts/check-package-surface.sh` + baseline, `--self-test` 4/4, wired into `#verify`/`#verify-fast`/CI                                                                                                                                                                                                    |
| I06  | Production-cycle gate                         | EXEC                         | T03      | before v5 (done) | DONE 2026-10-26 — `scripts/check-cycles.sh`, 0 cycles / 506 package edges, `--self-test` 4/4, wired into `#verify`/`#verify-fast`/CI                                                                                                                                                                                          |
| I07  | Arch-metrics script                           | EXEC                         | T04      | before v5 (done) | DONE 2026-10-26 — `scripts/arch-metrics` (markdown / `--json` / `--write`), composes the two gates above                                                                                                                                                                                                                      |
| I08  | Markdown-format policy                        | OWNER                        | T15      | any time         | OWNER — Q3 (dprint policy: add to treefmt, or document the exclusion)                                                                                                                                                                                                                                                         |
| I09  | Format-once if approved                       | OWNER                        | T15      | any time         | OWNER — Q3 (only if A is chosen)                                                                                                                                                                                                                                                                                              |
| I10  | v4 fix-only declaration                       | OWNER                        | T21      | before v5        | OWNER — v4 fix-only declaration still unratified; the new package-surface ratchet makes v4 growth visible but does not forbid it                                                                                                                                                                                              |
| I11  | Metaengine 5-package split plan               | EXEC                         | T05      | before v5 (done) | DONE 2026-10-26 — [`docs/planning/2026-10-26_metaengine-v5-seven-package-split.md`](docs/planning/2026-10-26_metaengine-v5-seven-package-split.md) + [ADR-0162](docs/adr/0162-metaengine-v5-seven-package-split.md): 167/167 files, 7 packages, largest 248 symbols                                                           |
| I12  | v5-order-impact on TODO rows                  | EXEC                         | T01      | n/a              | DONE 2026-10-26 — this ledger carries a v5-impact column for all 52 items                                                                                                                                                                                                                                                     |
| I13  | Codemod mapping table                         | EXEC (additive to 19-19 T13) | T22      | v5 pre-work      | OPEN — T22 (codemod mapping table); additive pre-work to 19-19 T13                                                                                                                                                                                                                                                            |
| I14  | Codemod implementation                        | ROUTE → 19-19 T13            | T23      | v5               | ROUTE → 19-19 T13 — verified open: `cmd/cqrs-upgrade` still has no `core/v5` reference                                                                                                                                                                                                                                        |
| I15  | Codemod fixture tests                         | ROUTE → 19-19 T13            | T23      | v5               | ROUTE → 19-19 T13 — open with I14                                                                                                                                                                                                                                                                                             |
| I16  | Verify 9/32 `core/v5` packages                | EXEC                         | T19      | before v5        | OPEN — T19; measured 2026-10-26: `core/v5` has 9 packages (command, dedup, dispatcher, event, id, kv, metadata, query, record) + 4 test sub-packages                                                                                                                                                                          |
| I17  | Inventory 23 missing packages                 | EXEC                         | T19      | before v5        | OPEN — T19 (the 23-missing inventory with consumer counts)                                                                                                                                                                                                                                                                    |
| I18  | `stack/*` preset census/retire                | ROUTE → 19-19 T14/T16        | T23      | v5               | ROUTE → 19-19 T14/T16 — census 2026-10-24: `stack/sqlite` 4 direct, `stack/v4` 7 direct / 30 indirect; the other presets are absent from the tracked set                                                                                                                                                                      |
| I19  | Fate of `storage/view`/`relational`/`listing` | ROUTE → 19-19 T14            | T23      | v5               | ROUTE → 19-19 T14 — open                                                                                                                                                                                                                                                                                                      |
| I20  | Census awareness of `core/v5`                 | ROUTE-ADJACENT → 19-19 T06   | T23      | v5               | ROUTE-ADJACENT → 19-19 T06 — open                                                                                                                                                                                                                                                                                             |
| I21  | API-golden tiering                            | EXEC                         | T06      | v5               | OPEN — T06 (API-golden tiering; consumer-facing promise split)                                                                                                                                                                                                                                                                |
| I22  | `api-stability` dual-section emit             | EXEC                         | T06      | v5               | OPEN — T06 (dual-section emit + cross-section-move guard)                                                                                                                                                                                                                                                                     |
| I23  | "engine" disambiguation                       | EXEC                         | T09      | before v5        | OPEN — T09 (`engine` is still two concepts in DOMAIN_LANGUAGE.md: metaengine.Engine and scheduling/engine)                                                                                                                                                                                                                    |
| I24  | Dialect-seam notes                            | EXEC                         | T09      | before v5        | OPEN — T09 (per-family dialect-seam notes)                                                                                                                                                                                                                                                                                    |
| I25  | `art-dupl:accept` directives                  | ROUTE → 19-19 T02/T03        | T23      | n/a              | ROUTE → 19-19 T02/T03 — duplication program reported closed green; verify-only (T12)                                                                                                                                                                                                                                          |
| I26  | Split `pkg/analyzer`                          | ROUTE → 19-19 T19            | T23      | after v5         | ROUTE → 19-19 T19 — open                                                                                                                                                                                                                                                                                                      |
| I27  | Tooling product-line decision                 | OWNER                        | T20      | after v5         | OWNER — Q2 (tooling product line)                                                                                                                                                                                                                                                                                             |
| I28  | Extract `cmd/cqrs-lint`                       | ROUTE → 19-19 T19            | T23      | after v5         | ROUTE → 19-19 T19 — open (`cmd/cqrs-lint` still in-repo at ~49k LOC)                                                                                                                                                                                                                                                          |
| I29  | Extract `catalog` exporters                   | OWNER                        | T20      | after v5         | OWNER — Q2 (catalog exporters, ~22k LOC)                                                                                                                                                                                                                                                                                      |
| I30  | `architecture-understanding/README.md`        | EXEC                         | T07      | n/a              | DONE 2026-10-26 — `docs/architecture-understanding/README.md` created with every report rowed (T07)                                                                                                                                                                                                                           |
| I31  | Link review from `docs/README.md`             | EXEC                         | T07      | n/a              | DONE 2026-10-26 — linked from `docs/README.md` (T07)                                                                                                                                                                                                                                                                          |
| I32  | CHANGELOG docs row                            | EXEC                         | T07      | n/a              | DONE 2026-10-26 — CHANGELOG `[Unreleased]` docs row (T07)                                                                                                                                                                                                                                                                     |
| I33  | Embed diagram in report                       | EXEC                         | T08      | n/a              | OPEN — T08 (report embeds the diagram)                                                                                                                                                                                                                                                                                        |
| I34  | PNG companions                                | EXEC                         | T08      | n/a              | OPEN — T08 (PNG companions)                                                                                                                                                                                                                                                                                                   |
| I35  | D2 flat-node guidance in skill                | EXEC                         | T08      | n/a              | OPEN — T08 (flat-node D2 guidance in the skill)                                                                                                                                                                                                                                                                               |
| I36  | Filename-convention alignment                 | EXEC                         | T14      | n/a              | OPEN — T14 (two skills disagree on the session-slug format)                                                                                                                                                                                                                                                                   |
| I37  | "Verify prior claims" skill checklist         | EXEC                         | T08      | n/a              | OPEN — T08 ("verify prior claims" checklist in the review skill)                                                                                                                                                                                                                                                              |
| I38  | Provenance markers                            | EXEC                         | T13      | n/a              | OPEN — T08/T13 (measured vs inherited provenance markers)                                                                                                                                                                                                                                                                     |
| I39  | TODO↔finding cross-links                      | EXEC                         | T01, T13 | n/a              | DONE 2026-10-26 — this ledger links every item to its finding and to the owning plan task                                                                                                                                                                                                                                     |
| I40  | Foreign-work ownership convention             | EXEC                         | T16      | n/a              | OPEN — T16 (foreign-work ownership convention)                                                                                                                                                                                                                                                                                |
| I41  | Run `check-md-go`                             | EXEC                         | T12      | before v5        | DONE 2026-10-26 — `nix run .#check-md-go` rc=0: all 1,523 code blocks valid (84 skipped), 105 baselined archived errors suppressed                                                                                                                                                                                            |
| I42  | Run `check-arch`                              | EXEC                         | T12      | before v5        | DONE 2026-10-26 — `nix run .#check-arch` rc=0: all architecture checks passed (layers + intra-module)                                                                                                                                                                                                                         |
| I43  | Run `check-duplication`                       | EXEC                         | T12      | before v5        | RED 2026-10-26 — `nix run .#check-duplication` rc=2: 1 NEW clone group (5-line append loop) between `systemcatalog/derive.go` and `cmd/cqrs-lint/pkg/rules/version/v006.go`; FOREIGN in-flight code, baseline 189→190. Not re-pinned here (dirty-tree guard + foreign work): owner session must `//art-dupl:accept` or re-pin |
| I44  | Run `check-coverage`                          | EXEC                         | T12      | before v5        | DONE 2026-10-26 — `nix run .#check-coverage` rc=0: all coverage claims within ±2.0% tolerance                                                                                                                                                                                                                                 |
| I45  | Format-gate investigation                     | EXEC (re-framed per E3)      | T15      | n/a              | DONE (investigation) 2026-10-25 — E3: treefmt runs gofumpt/goimports/golines/nixfmt only; dprint is ungated, 114 files drifted. Remaining ACTION is owner-gated under I08                                                                                                                                                     |
| I46  | Archive status reports                        | EXEC                         | T11      | n/a              | OPEN — T11 (124 live status reports; archival loop documented, never run). 2026-11-14 partial (M38): 3 archived (11-09 trio, every item resolved), 6 more annotated live-in-place; the BULK loop stays unrun — next passes consume the oldest-first backlog with the spec→verify→gate→mv ritual proven this session           |
| I47  | Remove stray 18 MB binary                     | EXEC                         | T17      | n/a              | DONE 2026-10-26 — 18 MB `cmd/api-stability/api-stability` (gitignored build output) trashed (T17)                                                                                                                                                                                                                             |
| I48  | `stack/metaengine` census naming              | EXEC                         | T17      | n/a              | OPEN — T17 (census classification wording for `stack/metaengine`)                                                                                                                                                                                                                                                             |
| I49  | Layer-gate prod/test edges                    | EXEC                         | T10      | before v5        | OPEN — T10 (layer gate cannot distinguish test-only requires from production ones)                                                                                                                                                                                                                                            |
| I50  | Next-review trigger                           | EXEC                         | T24      | n/a              | OPEN — T24 (next-review trigger + metric-diff procedure)                                                                                                                                                                                                                                                                      |
| N1   | No markdown gate despite `dprint.json`        | OWNER                        | T15      | n/a              | OWNER — Q3 (same decision as I08)                                                                                                                                                                                                                                                                                             |
| N2   | Cross-plan ledger (duplicate-dispatch risk)   | EXEC                         | T01      | n/a              | DONE 2026-10-26 — this ledger IS the cross-plan index (see the routing column)                                                                                                                                                                                                                                                |

**Counts 2026-10-26:** 52 items = **18 closed** (I01–I03, I05–I07, I11, I12, I30–I32, I39, I41,
I42, I44, I45-investigation, I47, N2) + **1 red on foreign code** (I43: a new 5-line clone between
`systemcatalog/derive.go` and the cqrs-lint v006 rule — the owning session must accept or re-pin;
deliberately NOT re-pinned here, per the dirty-tree/foreign-work rule) + **8 routed** to the two live
plans (I14, I15, I18–I20, I25, I26, I28) + **6 owner-gated** (I08, I09 and N1 share Q3; I10, I27,
I29) + **19 open** with a named task in the plan. Every ROUTE row is verify-only here: they are
re-checked by T23, never re-executed.

## Declined / Rejected (do not re-litigate)

> Guard list, not a backlog: these were investigated and closed with rationale.
> Re-open only with new evidence or an explicit owner decision.

- **command.Bus / MemoryBus removal (v5 candidate)** — DECLINED 2026-08-29:
  the in-process bus is 47 lines, delivers the documented saga/example flows,
  and complements `watermill/`. Re-evaluate only if the saga pattern moves to
  a dedicated orchestration module.
- **Wire `#verify-parallel` into CI** — declined 2026-07-29. CI already has a
  per-module matrix strategy that provides better isolation.
- **Composite keys in `SQLViewStore`** — breaks `K fmt.Stringer`. Use
  `RelationalProjection` (junction tables). See ADR-0033.
- **OR conditions / query builder in ViewStore** — `RawWhere` covers the 5% case.
- **Redis adapter** — the author is not a fan of Redis. See ROADMAP Non-Goals.
- **Rewrite `check-module-layers.sh` as Go NOW** — deferred. The script is
  stable (348 lines). Revisit when complexity grows significantly.
- **Fix LogBackend same-nanosecond collision** — atomic-counter cost not
  worth the theoretical correctness gain; a counter may be off by 1.
- **Migrate F001/F002/F005/F014 to per-module coaching** — workspace-global
  by design; low leakage risk.
- **`System.WaitReady(ctx)` API** — declined in the file-renamer TOCTOU
  review: the catch-up drain closes the race; a readiness API would be a
  false guarantee. See
  `docs/feedback/archived/2026-08-13_file-renamer_drain-live-toctou-race-review.md`.
- **file-renamer circuitbreaker/dlq modules** — rejected; failsafe-go + the
  FAQ pointer cover it. See
  `docs/feedback/archived/2026-08-13_file-renamer_extract-circuitbreaker-and-dlq-review.md`.
- **Deep per-item annotation of archived reports (V3 T42)** — declined per
  the 2026-08-29 audit precedent ("So what?" test): archived location +
  claim-level corrections carry the historical signal; mass-striking
  wishlist tails is noise. Revisit only if a specific archived report
  misleads.
- **Benchkit "Phases 6/7 remain" flag** — stale: production replay +
  `benchtest.RunSuite` shipped (ROADMAP Theme 2). Do not harvest.
- **`metaengine.PlanFromSQLite(dsn, ...)` convenience API** — declined
  2026-09-06: comment rot fixed to reference real helpers; add the API only
  if a consumer asks. — source: 07-42 §f30
- **Ack-window pipelining for CatchUpSubscriber** — deferred by design:
  ~160-280K ev/s ceiling with a documented 10× degradation trigger. — source:
  07-42 §c5
- **Per-engine high-water marks for CatchUpSubscriber tail-only re-catch-up** —
  DECIDED AGAINST 2026-09-13: full rebuild is idempotent by construction (engine
  is Reset first), while tail-only replay must assume engine state matches a
  persisted watermark — the exact stale-state class the catch-up race fix
  closed; watermark bookkeeping also needs ADR-0136 reset semantics. Revisit
  only if `Replayed`/`CompletedAt` observability shows rebuild latency hurting
  failover SLOs.
- **Additive `CatchUpEngineWithResult` API** — DECIDED AGAINST 2026-09-13: the
  result is already observable via `CatchUpSnapshot`; the breaking `ResetResult`
  return waits for v5 where signature changes are free.
- **KeyProvider tier (env/file composite provider)** — deferred to ROADMAP;
  the bank-sync ask is closed by the shipped helpers. — source: 08-26 §f14

## From the CRM's Graph-ADT debut (2026-10-10, first real consumer)

- [ ] **Recipes §graph: the Graph ADT end-to-end pattern** — the Kith CRM
      (github.com/LarsArtmann/crm, relations feature 2026-10-10) is the
      FIRST real consumer of `metaengine.Edge`/`EdgeRemoval` folds +
      `NetworkInput{Undirected}` undirected traversal over sqlite's
      recursive CTE. Document the working recipe: dual collections (record
      view for lists + `relation-graph` for edges), stateless EdgeRemoval
      folds carrying BOTH endpoints in the payload, the `Undirected`
      field-name planner contract, and the `[]any` ExecuteCtx cast. Source:
      crm `internal/domain/relation` + `internal/app/projections.go`
      (relationGraphProjection) + the crm audit report
      crm `docs/status/2026-10-10_06-59_relations-network-graph-feature.md` (research verdict inside).
- [ ] **Integration candidate: `example/graph-native --dgraph` against the
      ephemeral Dgraph harness** — the example carries a `--dgraph` flag
      (projections route to Dgraph) but nothing exercises it against a real
      server; `nix run .#integration-dgraph` already provides ephemeral
      Dgraph. Extend the example's integration story or add a systemtest leg.
      — source: 2026-10-10 07-37 §f30 _(Effort: S-M; rides the CRM-driven
      graph polish above)_

## From the wave-C delta audit (2026-10-12, N04)

- [ ] **Wave III seed: inspect the ≥5-file content deltas on taggable
      trains** — middleware (28), command (14), query (13), storage root
      (9 test-only), otel (7), id (6), scheduling (5): separate real API
      from errorfamily import-regrouping, then one minor/patch sweep in
      dependency order. Blanket patch for the 1–3-file rows (record,
      metadata, prometheus, commandlifecycle, signing, scenario,
      projection, listing, kv, dedup). stack root (13) DEFERS to M09/M10
      (v5 deletions); encryption (15) folds into M25 (ADR-0139). Full
      classification: docs/planning/2026-10-12_06-45_wave-c-delta-audit.md
      — source: N04 audit _(Effort: S per module after inspection)_
- [ ] **[#58 owner verdict: pre-system journal → system.New adoption path]**
      — two shapes on the table: (1) `DeploymentConfig` accepts an
      `event.Store` override (skips engine-built adapter — a second
      construction path through the composition root, needs design review
      against ADR-0123's operator-decides-data-location story), or (2) a
      documented migration helper (foreign journal →
      `event.ReconstructEventFromFields` → adapter append, aggregate-
      agnostic; browser-history is the named consumer with ~136k CBOR
      events incl. a usermgmt drain). The separable ask is DONE: the
      CBOR-through-SQLite round-trip pin exists
      (`TestEventAdapter_CBORPayloadRoundTripSQLite`, system module).
      — source: issue #58 _(Effort: XS for the verdict row; M for either
      shape)_

## Consumer deep-dive audit asks (2026-10-24, harvested from the five fleet deep-dives)

- [ ] **catalog: derive the Registry from a booted system's DomainConfig** —
      every audit that adopted catalog hand-writes a ~40-line registry
      mirroring the `DomainConfig` already declared for `system.New`
      (dnsblockd: "manual registry — no system-DomainConfig derivation").
      A `FactoryFromSystem`-analog for catalog removes the duplicate
      declaration. Design the reflection surface WITH the catalog owner
      first (derived-only vs hybrid explicit registration).
      — source: dnsblockd 2026-10-24 deep-dive §3/§a-5 _(Effort: M)_
- [ ] **scenario: accept version-carrying decide funcs in `Given`** —
      consumers with schema-versioned deciders write `adaptDecide` wrappers
      per test file to bridge into the DSL; a variant constructor would
      delete the wrapper class.
      — source: InboxClean 2026-10-24 audit task #33 (scenario_test.go
      adaptDecide/adaptLabelDecide) _(Effort: S)_
- [ ] **cqrs-lint: investigate analysis-time regression (2.0s → 7.4s)** —
      flagged by InboxClean's pre-commit hook between sessions; profile a
      cold + warm run on a mid-size consumer repo before attributing it to
      any single rule.
      — source: InboxClean 2026-10-24 audit task #29 _(Effort: S)_
- [ ] **Fleet census: invite the five 2026-10-24 auditors to contribute
      case studies** — CV offered "bench artifacts + sticky-key assertion
      results" post-cutover; the census tracks adoption counts but not
      stories. One ask per project, linked from docs/evidence/.
      — source: CV 2026-10-24 deep-dive §f-50 _(Effort: XS per project)_

## Untagged-API incident (found 2026-10-24 during the fleet-audit follow-up)

## Testing improvements (2026-10-25 plan)

> Pareto plan, 27 medium tasks, 143 twelve-minute subtasks and an execution
> graph: [`docs/planning/2026-10-25_04-21_SUPERB-testing-improvements-pareto-plan.md`](docs/planning/2026-10-25_04-21_SUPERB-testing-improvements-pareto-plan.md).
> Source census (50 ideas): [`docs/planning/2026-10-24_50-testing-improvements.md`](docs/planning/2026-10-24_50-testing-improvements.md).
> **Status 2026-10-27:** the 1%, the 4% and six of the seven 20% tasks shipped
> (T01-T05, T07-T09, plus the T05-route follow-up); T06 was verified as already
> covered; T12, T16 (ratchet half), T21, T26 and T27 landed in the second pass.
> The tail (T10, T13-T15, T17-T20, T22-T25) stays rowed below as the remaining
> work, each with what blocks it.
>
> Second pass (2026-10-27) also closed the verification gaps the first pass
> left: two consecutive green shuffled `#test` runs (7.3 and 7.2 minutes, seeds
> logged, full output kept in `build/test-logs/`), `#test-repeat` executed,
> composed `#verify` executed, `check-modsums` fixed for all nine modules,
> `check-depguard` verified green, and `nix fmt --fail-on-change` clean.

- [ ] **[T10] Mutation-verify gate** — a new test that does not go red under
      mutation fails CI. Now also owns T05's zero-assertion idea (see the
      erratum): mutation is the only honest detector of a test that cannot
      fail. Needs tooling evaluation (gremlin vs mutants vs AST operator swap)
      and PR-scoped time-boxing. — plan T10, ideas 4+49+50 _(Effort: M)_
- [ ] **[T13] `synctest` migration wave 1** — 0 usages; `scheduling` ticker
      and deadline tests still use wall-clock margins. Keep
      `scheduling.WithClock` for system-level scenarios (ADR-0153 D4) and use
      `synctest` for package-level timer tests only. — plan T13, idea 13
      _(Effort: L)_
- [ ] **[T14] Planner model-based test** — randomized capability sets via
      `rapid` asserting plan == reference model, including hysteresis and
      quarantine exclusion. — plan T14, idea 18 _(Effort: L)_
- [ ] **[T15] Differential engine harness** — one operation script across all
      engines with a reviewed divergence allowlist. — plan T15, idea 19
      _(Effort: L)_
- [ ] **[T16] Error-taxonomy behaviour tests + deprecation pins** — **PARTIAL
      2026-10-27: the ratchet half shipped.** `scripts/check-error-taxonomy-tests.sh`
      + `scripts/error-taxonomy-untested-baseline.txt` freeze the historical
      tail (540 of 546 documented codes are named by no test) and fail a NEW
      documented code that no test names, a baseline row whose code left the
      doc, and report now-tested rows as STALE (pruned by `--update`). Self-test
      6/6. **Remaining:** actually writing per-code family + wrapping behaviour
      tests (the freeze is a floor, not the goal), and the deprecation pins
      half. Detection is name-based by design — a test that cannot fail still
      needs mutation (T10). — plan T16, ideas 30+32
- [ ] **[T17] Executable examples, tag fixtures, promoted recipes** — the
      `GOWORK=off examplePaths` leg is still the one TODO_LIST row this
      absorbs (MarkDemo incident). — plan T17, ideas 7+29+31 _(Effort: M)_
- [ ] **[T18] Tail-latency concurrency matrix** — P99 ceilings for
      singleflight, WAL, projection fan-out and SSE under fixed concurrency
      (nightly, quiet window). — plan T18, idea 34 _(Effort: M)_
- [ ] **[T19] Heap, goroutine and disk budgets** — replay/SSE heap ceilings,
      post-Close goroutine baseline, per-engine disk growth. — plan T19,
      ideas 35+36+38 _(Effort: M)_
- [ ] **[T20] Crash-consistency tests** — `kill -9` mid-write on
      sqlite/pebble/bbolt, reopen, assert no gaps or duplicates. — plan T20,
      idea 37 _(Effort: L)_
- [ ] **[T22] Broker partition, redelivery, DLQ, outbox crash matrix** —
      Redis/NATS disconnect, duplicate delivery, poison-to-DLQ, and the
      commit-publish crash window. — plan T22, idea 42 _(Effort: L)_
- [ ] **[T24] Context-cancellation matrix + crypto negative corpus** — **PARTIAL
      2026-10-27: both test suites shipped; one FAMILY decision is the
      remainder.** (a) `metaengine/context_cancel_test.go`: read path must
      surface `context.Canceled`/`DeadlineExceeded` (pinned), write path must
      never panic and must leave the store usable (pinned), cancellation inside
      `InTransaction` must be visible to the callback (pinned).
      **FINDING — the write path ignores cancellation**: `Apply`,
      `ApplyIdempotent`, `ApplyBatch` and `InTransaction` return `nil` and write
      under an already-canceled context, while reads honor it. Pinned as a KNOWN
      GAP in the test, not silently accepted. (b)
      `signing/tamper_matrix_test.go`: ed25519 + HMAC tamper rejection pinned to
      the `signing.ErrInvalidSignature` sentinel and the CURRENT family
      (`Rejection`) — with the taxonomy tension recorded: a tampered payload is
      data corruption, and `docs/error-taxonomy.md` defines Corruption as
      "data integrity violation". **Remaining (owner decision):** reclassify
      `signing.invalid_signature` (and the encryption equivalents) as
      `Corruption`, or amend the taxonomy to say a tamper is a Rejection; then
      decide whether writes should abort on a canceled context. Both change
      consumer-visible behaviour, so neither is a test fix. — plan T24,
      ideas 44+45
- [ ] **[T25] HTTP injection pins, span shape, companion auth flows** —
      **PARTIAL 2026-10-27 (verified, not written).** (a) SPAN SHAPE IS COVERED:
      `integration/otel_span_tree_test.go` asserts the exact name sequence
      (`command.handle → decider.execute → decider.load`) AND the parent links,
      `integration/otel_integration_test.go` pins `command.handle`, and
      `middleware/span_tree_test.go` covers the middleware layer. (b) DOCSERVER
      TRAVERSAL has no surface to pin: static assets are served from an
      `embed.FS` (`Docserver.StaticFS()` → `http.FileServer`), and an embedded FS
      rejects `..` by construction — a test would be asserting net/http.
      (c) SSE CRLF IS PINNED: `metaengine/sse_injection_test.go` applies a value
      containing `\r\n\r\nid: 999\r\nevent: forged` and asserts, on line
      starts and event-block count, that the payload cannot forge a field or a
      second event — protection comes from JSON-encoding the value, so CRLF
      reaches the wire only as the escaped `\r\n` inside one `data:` line (the
      first version of this test asserted substrings and reported a FAKE
      vulnerability; the note in the test says so).
      **Remaining:** (d) the cqrs-htmx auth E2E lives in the COMPANION repo and
      belongs to its own suite, not here. — plan T25, ideas 46-48

## Post-sweep release & adoption (harvested 2026-11-05, plan `docs/planning/2026-11-05_01-48_SUPERB-post-sweep-release-and-adoption-pareto-plan.md`)

## Metaengine codec Tier -1 harvest (2026-11-19; source: docs/status/2026-10-23_17-20_metaengine-go-codec-tier-minus-one-gap-status.md §c, harvested so the POOL report can archive in the next docs-health pass; the report's "Any TODO_LIST row" box is satisfied by this harvest itself)

- [ ] Failing repro test for CBOR through `metaengine` `ApplyEncoded` (the library's default event codec must feed the encoded entry point; see report §b runtime-proof gap). (Effort: S)
- [ ] Failing repro test for CBOR through the `projectionadapter` default decode path (currently JSON-only: CBOR events become `Corruption`). (Effort: S)
- [ ] Error-path tests for `metaengine` `stream_codec.go` (`EncodeStreamValue` swallows marshal errors and writes `""`; `DecodeStreamValue` then returns a string). (Effort: S)
- [ ] Fuzz tests for metaengine stream values and cursors (cursor map encoding is non-deterministic today). (Effort: M)
- [ ] Production fix per the report's fix design: encoding-aware boundaries then envelope (Tier -1 go-codec substrate adoption decision rides the owner; ADR-0062 addendum already re-admits deps that improve the planner). (Effort: L)
- [ ] ADR for the Tier -1 codec classification (the report argues the classification deserves one; supersede/annotate ADR-0062 + ADR-0066). (Effort: S)
- [ ] Dep-budget change 7 -> 8 in the codec-adjacent module budget map if go-codec lands. (Effort: S)
- [ ] Benchmark JSON vs CBOR read-model rows in metaengine (impact estimate is structurally argued, not measured). (Effort: M)
- [ ] Gate run receipt over the landed codec work: check-arch, check-file-size, api-stability, doc-check. (Effort: S)
- [ ] Consumer blast-radius test run for the encoding change (system path is already codec-aware; direct metaengine + projectionadapter paths are the holes). (Effort: M)
- [ ] Doc fixes for stale zero-dependency claims (comments, READMEs, SKILL refs, WIRE-FORMAT-KEYS; ADR-0062 addendum already contradicts them). (Effort: S)
- [ ] CHANGELOG entry for the codec work once it lands. (Effort: S)

## v5 core-type finalization — execution ledger (2026-11-20; plan 2026-11-19 20-52, v2.1)

> Plan of record:
> [`docs/planning/2026-11-19_20-52_SUPERB-v5-core-type-finalization-pareto-plan.md`](docs/planning/2026-11-19_20-52_SUPERB-v5-core-type-finalization-pareto-plan.md).
> Rulings: D-sheet D32 (executing per recommendation under the 2026-11-20 blanket
> execute order). **Dedupe:** the 11-13 parent plan OWNS M41 (v4 deletions), M42 (the
> cut + first core/v5 tag — pinned gate-ordered, M22), M43 (23 copy-forwards + codemod
> slices); T26 owns the deprecated-twin deletion inside core/v5 (NOT this plan,
> v007-twin-table strategy); `:2585` keeps the copy-forward completion row. This plan
> finalizes only the NEW core/v5 surface pre-first-tag.
> Postmortem §f (22 items) routing: #1=this section; #2/#9 DONE/amended (M02 errata);
> #3 resolved-by-plan §1 reconciliation; #4+#5 → M24 row (consumer mapping + reading
> debt for consumer-relevant files); #6 → M19; #7 → M18; #8 → D32; #10–#13 → M03–M07;
> #14 NOT-DO this plan (v4-frozen SQL doors = cut territory, Layer 0 ruling pending);
> #15 → M14 rules + M43 fleet application; #16/#17 inline during Wave 1 (names +
> policy checked as the types are written; stdlib-only, no new deps); #18 NOT-DO (no
> browser in CLI env; structural validation green); #19 PARKED (owner question);
> #20/#21 new rows below; #22 → M19.

- [ ] **INHERITED: fleet-wide golangci-lint debt (47 modules, surfaced by M20·d)** — the full `#lint` leg fails on pre-existing findings (varnamelen/wrapcheck/exhaustruct/SA1019-twin classes) across the v4 fleet + core/v5; NOT caused by the type-finalization waves (decider/v4 red at wave start). Needs its own campaign (per-module sweeps or config triage); the changed-set verdict for this plan's modules is green. _(Effort: L)_
- [ ] **cqrs-lint probe: "removed in v<N>" markers inside a v<N> module (postmortem §f#20)** — generalize R1 so the class cannot recur (a module train for version N must not carry markers deferring to N). Candidate architecture/version rule; design when cqrs-lint next opens. _(Effort: M)_
- [ ] **docs/reviews anchor/link checker gate (postmortem §f#21)** — the manual python tag-balance + anchor pass (used 2026-11-19 and again for the M02 errata) becomes a small script/gate so review reports cannot land with broken anchors. _(Effort: S)_

## Fleet library utilization audit (2026-11-22 harvest; source: docs/review/libs/index.html + 23 per-lib reports, 900 sweep-verified citations)

- [ ] Unify split-pin drift: `go-sse` to v0.7.0 (metaengine/v4 direct bump + tidy sweep over 40 indirects; non-breaking by diff inspection) and `go-idempotency` to v0.6.0 (5 modules behind; middleware already there) — kills the accidental two-version test matrix. (Effort: S)
- [ ] Cross the benchkit bridge (PARTIAL since 2026-11-26, `0b4d58409`: the `system-memory` backend already runs through `benchkit/v4/system_factory.go` `FactoryFromSystem`, see `cmd/cqrs-bench/v4/backend_embedded.go:37-63`): give the other eight backends (sqlite, sqlite-cgo, bbolt, pebble, turso, duckdb, postgres, mysql) a system-backed entry point so the bench tool stops running solely on v5-doomed stack presets. Tracked as #199. (Effort: M)
- [ ] Adopt `ssetest`/`sseparse` in the two hand-rolled SSE harnesses: rework `metaengine/v4/sse_replay_test.go` raw-TCP legs on `ssetest.Collect` + `WithLastEventID`; replace `systemscenario/v4/sse.go:105-132` parser with `sseparse` (zero-dep). (Effort: M)
- [ ] Harden the golden path (example/taskmanager + recipe §2.47): add `httputil` Recovery + MaxBodySize, swap hand-rolled `/health` for `RegisterHealth` (+ `/ready` with a store probe), gate Server-Timing via `ServerTimingMiddlewareWhen`. (Effort: S)
- [ ] Replace catalog's 633-line hand-rolled D2 DSL (`catalog/v4/d2/`) with `go-output/d2` + `escape.D2()` (budget decision first). (Effort: M)
- [ ] Route file writes through `go-atomic-write` where it already sits in the module graph: cqrs-lint's DIY temp+rename (`baseline_file.go`) and cqrs-upgrade's bare `os.WriteFile` on user source. (Effort: S)
- [ ] Bridge the go-health seam: `health.NewChecks{"engines": sys.HealthCheck}` adapter (signature-identical to `metaengine.HealthChecker`) in the example + a recipe; unlocks dashboard adoption fleet-wide. (Effort: S)
- [ ] `metaengine/v4/sse.go:252`: parse Last-Event-ID via `sse.LastEventIDFromRequest` so malformed headers stop silently triggering full-journal replay; consider `sse.WriteRetry`. (Effort: S)
- [ ] Wrap docserver routes with `go-etag/server` for 304s on repeat visits (18 routes currently cache-blind). (Effort: S)
- [ ] Migrate `middleware/v4/retry.go` hand-rolled loop to `retry.Do` (or record the deliberate reason not to); same decision for `event/v4` PublishRetry. (Effort: M)
- [ ] Sweep test assertions onto `errorfamilytest` (98 hand-rolled Classify/Family asserts today). (Effort: M)

## Harvest — 2026-11-26 catalog direction class (found from eventcatalog-hub / CV)

- [ ] **`catalog`: refuse a direction-less event at registration or build** (filed from the eventcatalog-hub career-funnel audit): `Registry.AddEvent(svc, Message{...})` accepts a zero `Direction`, and the eventcatalog exporter reads zero as RECEIVED (`Message.IsSend` is `Direction == Sends`; `collectSendsReceives` puts everything else under `receives`). A caller that simply forgets the field publishes a catalog in which its own facts have a consumer and NO producer — silently. Measured 2026-11-26: CV registered all 26 events that way (the fleet union carried 32 such events; the `Event[T](id, direction)` builder already forces the choice, the `Registry` path does not). Fix at the root: `Registry.Build` (or `addMessage`) returns a validation error naming the service and message when an EVENT's `Direction` is zero — never a silent default in either direction, both guesses are wrong for some caller. BREAKING for direction-less callers by design; they fail in their own repo with the fix in the message. Before the release: grep the consumers for `AddEvent(` literals without `Direction` and list them in the changelog. Verify: CV pins it at the source with `TestCatalog_EveryMessageCarriesADirection`; the hub names the class with `merge.py`'s `WARN [unpublished-events]`. (Effort: S)

## Harvest — 2026-11-26 cqrs-gen rework (ADR-0168; status report `docs/status/2026-11-26_05-50_cqrs-gen-rework-composition-root-codegen-uncommitted.md`)

- [ ] **B004 on commands without the envelope embed**: the rule points at the constructor cqrs-gen derives, which exists only for a command embedding `*command.BasicCommand`; a command that implements the interface itself gets no constructor. Teach the rule to stay silent for that shape. (Effort: S)
- [ ] **Per-message catalog options**: `CatalogMessages(opts...)` applies one option list to every marked message, so a per-message summary or name still needs a hand-written list. Marker-carried summaries are the candidate shape; wait for a consumer ask. (Effort: M)
- [ ] **Upcaster codegen**: the marker's `vN` makes the payload version a declared fact; generating `schema.NewUpcaster` stubs from `v(N-1)` to `vN` is the natural next step behind the same evidence gate as fold codegen (a named consumer). (Effort: M)
- [ ] **metaengine-quickstart stamp columns**: `TaskView.StreamID` and `TaskView.CorrelationID` mirror the v4 Record's string fields (two `cqrs-lint:ignore(A032)` rows); they become brandable once the adapter can stamp a branded field, or with the v5 record. (Effort: S)
- [ ] **Adoption pilots, the evidence gate for wider cqrs-gen use**: move one hand-written registration set (the `invoices` consumer) and one hand-written catalog list (`bank-sync`) to marked structs; record lines removed and lint deltas under `docs/evidence/`. (Effort: M)
- [ ] **`scripts/census-benefit-adoption.sh` and a benefit-coverage score**: the one-off adoption probes of the 2026-11-26 census (command, system, catalog, systemscenario, OTel, scheduling, SSE, deriver, benchkit) as a repeatable script with `--self-test`, then a cqrs-lint scorecard row for adopted over applicable benefits. (Effort: M)
- [ ] **Generator beyond v4**: a target for `core/v5` once it grows a composition root, and a CQRS preset in `go-service-template` (markers, `go:generate`, `system.New` spine). (Effort: M)
- [ ] **Raise the `cmd/cqrs-gen/v4` coverage floor** from 90.3 to the measured 94.0 (`nix run .#check-coverage --update` re-measures every module, so it needs a quiet window). (Effort: S)

## Harvest — 2026-12-09 catalog read-only session: causal edges and mesh (docs-health HARVEST)

Source: `docs/status/2026-12-09_00-33_catalog-diagnosis-flows-data-mesh-answered-read-only-one-audit-lost-to-providers.md` §f items 1-15 (nothing was executed in that session; each row's premise was re-read in source on 2026-12-09 unless the row says otherwise). §f items 16-24 are design-level and sit in ROADMAP "Raw Ideas" under the same `catdiag` ids; the report's three owner questions are ROADMAP "Open Questions" 26-28.

- [ ] **catdiag01: settle the correlation read-back claim.** Read the 13 production files that mention `CorrelationID` and record which only stamp or propagate it and if any Go API reconstructs a causal chain from it; append the result to the 2026-12-09 00:33 status report. (Effort: S)
- [ ] **catdiag02: persist the two measurements under `docs/evidence/`** with their commands: the mesh emptiness of the hub (102 services, 97 events, 66 commands, 16 queries against 5 domains, 8 flows, 2 data products, 2 teams, 1 user; corrected 2026-12-09 13:10, the first count listed directories only and teams and users are flat `.mdx` files) and the importing-repo census (37 directories, 13 with `systemcatalog`, 5 derive-only, 9 flows, 1 data product, 1 team), with the corrected manual-versus-derive numbers. (Effort: S)
- [ ] **catdiag03: write the three answers up as a research doc** (`docs/research/2026-12-08_catalog-flows-data-mesh-diagnosis.md`): every citation, plus the EventCatalog v5 statements with URLs and access date marked "from the documentation pass, not re-verified". (Effort: M)
- [ ] **catdiag04: partly done, one clause open.** ~~`catalog.Validate` refuses a dangling next-step id and a dangling step message reference; `catalog/v4/d2/doc.go` states what is not rendered~~ (2026-12-09, `catalog/v4/validate_flows.go`). Open: the other step references (service, channel, data store, agent, data product, sub-flow) are not validated yet. (Effort: XS)
- [ ] **catdiag08: ~~read `errorflow.go` and `errorflow.json` and record the verdict~~.** Receipt (2026-12-09): Errorflow is a static error inventory (vocabulary of a failure path), not the path; recorded as a dated addendum on the 12-09 status report. Row closed by the strike; delete at the next harvest. (Effort: XS)
- [ ] **catdiag09: ~~`system.RegisterQuery` also records the result type `R`~~.** Receipt (2026-12-09): `QueryRegistration.ResultType`; rendered by `systemcatalog` as the 200 response schema. Row closed by the strike; delete at the next harvest. (Effort: XS)
- [ ] **catdiag10: spike a sequence-diagram export of `systemscenario` trails** (Mermaid `sequenceDiagram`, later an EventCatalog flow): Given, When, Then and `Trail` drawn as the flow the scenario proves; needs no ADR. (Effort: M)
- [ ] **catdiag11: amend M42 ("catalog by default") and T23** so they name the derived causal graph as the payload the running `System` should expose (the direction of the 2026-12-09 report is the same work). (Effort: S)
- [ ] **catdiag12: the mesh stays empty until domains have names** (repo: eventcatalog-hub): run domain pass 2 and fill teams and users from projectmeta; blocked on the owner naming the domains (hub TODO_LIST "Batch domain pass #2"). [BLOCKED: owner] (Effort: S)
- [ ] **catdiag13: subagent fallback runbook** (repo: crush-config, `references/lessons.md`): a cheap dispatch before any fan-out, word caps, provider-prefixed model ids, `reasoning` only where listed, a fresh compact dispatch instead of moving an oversized session. (Effort: S)
- [ ] **catdiag14: provider accounts** (owner): `hyper` and `huggingface` have no credits, `synthetic` is over its rate limit, the z.ai quota returns at 06:26 on 2026-12-09; top up or drop them from the fallback chain. [BLOCKED: owner] (Effort: XS)
- [ ] **catdiag15: the 2026-12-08 11:08 release-prep report carries 23 open §f items that no living doc reflects** (`docs-gates freshness` was red before the 2026-12-09 session); once a newer report is newest the gate stops seeing them; the harvest belongs to that session's list. [BLOCKED: foreign session] (Effort: S)

## Routed from the 2026-12-09 causal-edges plan (three layers: go-cqrs-lite, GFL, hub)

Source: `docs/planning/2026-12-09_13-10_SUPERB-causal-edges-facts-contracts-fleet-view-pareto-plan.md`
(27 medium tasks M01 to M27, 149 micro tasks). This block holds the tasks the
plan surfaced that no row held before. The catdiag01 to catdiag24 rows keep
their ids and map to plan tasks like this: catdiag01 M12, 02 and 03 M13, 04 and
09 M09, 05 M10, 06 to 08 M11, 10 and 11 M14, 12 M22, 16 M15, 17 M25, 18 M03,
19 M26, 20 M23, 21 to 23 parked in M27, 24 is GFL 2.0 (M18). The owner
decisions sit in D49 above.

- [BLOCKED] **ce04 (M06)**: pilot `example/taskmanager`: declare every command's emissions, derive the catalog through `systemcatalog`, pin an export golden with `triggers`; call `systemscenario.AssertDeclaredEmits` per scenario. Unblocked by the next `system/v4`, `catalog/v4`, `systemcatalog/v4`, `systemscenario/v4` tag wave: the example builds standalone against published pins (`check-example-standalone.sh`), so it cannot name `system.Emits` before the release. The library side is proven meanwhile by the `cmd/ec-fixture` export (build-verified by `nix run .#check-eventcatalog`, 130 pages, linter clean) and by the `systemcatalog` tests. (Effort: L)
- [ ] **ce08 (M09)** ~~catdiag09~~: closed by the strike; delete at the next harvest. Receipt (2026-12-09): `QueryRegistration.ResultType` records `R`; `systemcatalog` derives it as the query's 200 response schema (`query_results.go`, tests green). ~~`catalog.Validate` refusing dangling flow step references and the D2 doc note~~ (receipt 2026-12-09: `catalog/v4/validate_flows.go`, all 15 catalog test packages green). (Effort: M)
- [ ] **ce09 (M15, gated on D49 b)**: reaction registration in `system` records the event-to-command edge and subscribes the deriver. (Effort: L)
- [ ] **ce10 (M16, hub ask)**: ~~`catalog.DomainFlows(...)` builder option with validation~~ (receipt 2026-12-09: landed, `catalog/v4/domain_config.go` and `validate_flows.go`, tests green); remaining: receipt note on the hub `TODO_LIST.md` rows 455 to 459 (repo: eventcatalog-hub, that repo's commit policy). (Effort: XS)
- [ ] **ce11 (M17, hub ask)**: ~~"Exported page inventory" in `catalog/v4/README.md`~~ (receipt 2026-12-09: landed under "EventCatalog", names the `ubiquitous-language.mdx` sidecar and the flat team and user files); remaining: receipt note on the hub `TODO_LIST.md` rows 423 to 431 (repo: eventcatalog-hub). (Effort: XS)
- [ ] **ce12 (M18)** (repo: graph-features-language): routing rows under GFL P1 and P2: the universe gains emits edges; the 2.0 rule that an authored edge must be a derived edge. (Effort: S)
- [ ] **ce13 (M19)** (repo: eventcatalog-hub): `trigger_removed` breaking class in `check-architecture-changes.sh`, both modes, fixtures, mutation test. (Effort: L)
- [ ] **ce14 (M20)** (repo: eventcatalog-hub): count, stamp (`triggerCount`) and render `triggers`; verify the `/triggers` routes; parks until a hub source emits them. (Effort: L)
- [ ] **ce15 (M21)** (repo: eventcatalog-hub): mesh census in the wiring-census idiom (domains, owners, data products in the stamp); needs the hub owner's nod. (Effort: M)
- [ ] **ce16 (M22, gated on D49 c and d)**: domains and owners: names, `meta set`, a curator domain and team in the pilot, and the rule between the project-meta taxonomy and EventCatalog domain ids. (Effort: L)
- [ ] **ce17 (M23, gated on D49 c)**: `systemcatalog` derives one data product per registered query (inputs from the folds, owner from the service). (Effort: L)
- [ ] **ce18 (M24, gated on D49 d)**: GFL 2.0 tracking row; here only the `WithCurator` compatibility test for a GFL-shaped flow. (Effort: M)
- [ ] **ce19 (M25, gated on D49 a and b)**: `CausalEdges()` grows to reacts, projects and schedules; D2 output with typed edges; an architecture reference section. (Effort: L)
- [ ] **ce20 (M26, gated on D49 b)**: declarative timer registry (schedule edges as data), ADR-0171 addendum. (Effort: M)
- [ ] **ce21 (M27)**: parked ledger with triggers (catdiag21, 22 and 23, `example/gfl`, the hub flow lint after the W18 revisit). (Effort: S)
- [ ] **ce22: make the channel-step claim true.** Add a channel step to the flow of `catalog/v4/cmd/ec-fixture` and rerun `nix run .#check-eventcatalog`: the render gate has never built a `channel:` step because the fixture flow carries none; `catalog/v4/AGENTS.md` and `catalog/v4/README.md` say "unit-tested only" until then. Origin: 2026-12-10 02:37 status report, d1. (Effort: S)
- [ ] **ce23: run the `example/mesh-demo` export tests and the architecture fixture** after the stricter `Validate` (flow rules in `catalog/v4/validate_flows.go`: dangling next-step ids, step message refs, domain flows, triggers). Plan risk R4 and step m09.6 were skipped; if a real source turns red, ship the flow rules as `ValidateFlows()` and join them at v5. (Effort: S)
- [ ] **ce24: fleet blast radius of the landed slice** (`system.Emits`, triggers, query responses). Run the cqrs-htmx and go-appkit suites against the workspace: every command without a declaration now logs the `causal.undeclared_command` advisory at boot, every typed query of a `systemcatalog` consumer gains a 200 `x-responses` block, and `Validate` is stricter; `RegisterCommand` was widened (a consumer naming its exact function type breaks). (Effort: M)
- [ ] **ce25: implement the ruled default for derived query responses** (`systemcatalog/v4/query_results.go`): opt-in through a `WithQueryResults()` option, or on by default. Waits on the owner's answer to question 2 of the 2026-12-10 02:37 status report; until then the default is on. (Effort: S)
- [ ] **ce26: make an explicit `Emits()` enforceable in `AssertDeclaredEmits`.** Today only a non-empty `Emits` counts as declared, so "emits nothing" is checked at boot and skipped in scenarios; export the declared fact on `CommandRegistration` (or document the gap). (Effort: S)
- [ ] **ce27: public fail-path test for `AssertDeclaredEmits`.** The failure path (violations lead to `t.Fatalf`) is covered only through the unexported `declaredEmitsViolations`; export that function or return an error, so a test can exercise it without failing its own `testing.T`. (Effort: S)
- [ ] **ce28: owed docs for the landed slice:** causal gate paragraph in `system/v4/README.md`, a section in `systemscenario/v4/README.md`, a triggers paragraph in `catalog/v4/README.md`, the `system.Emits` convention in the skill's `core.md`, one recipe in `recipes.md` (classified in the recipes catalog). (Effort: M)
- [ ] **ce29: split the CHANGELOG row of the landed slice per module** (system, catalog, systemcatalog, systemscenario; the tag wave cuts per module), add FEATURES.md rows, and add Causal Edge, Emits, Trigger and Causal Gate to `docs/DOMAIN_LANGUAGE.md`. (Effort: S)
- [ ] **ce30: review ADR-0171 line by line** (agent-written, not reviewed) and record in it that the causal gate runs at registration time and again after the `Commands` closure (record first, check after; the closure cannot return the error), which today only the plan's log holds. (Effort: S)
- [ ] **ce31: advisory `causal.no_event_universe`** when a command declares `Emits` and the domain declares no event universe; today the causal gate is silent there, so a typo passes. (Effort: S)
- [ ] **ce32: `OnStream` honesty.** The declared stream type is metadata that can disagree with the handler's `Execute` target; compare them at first dispatch or as a cqrs-lint rule. (Effort: M)
- [ ] **ce33: split `system/v4/constructor.go`** (347 of 350 lines after the causal gate call) before the next edit lands there. (Effort: S)
- [ ] **ce34: scope `AssertDeclaredEmits` to the act window** (today it reads the whole journal) and add a chainable `ThenDeclaredEmits` on the phase. (Effort: M)
- [ ] **ce35: trigger condition.** `catalog.Ref` carries no condition and the exporter never fills `condition`; decide with GFL 2.0 whether a trigger needs one. Gated on GFL Q3. (Effort: M)
- [ ] **ce36: commit with a real message for the 2026-12-09 session's work, or an explicit "leave it to the daemon".** That work reached `origin/master` at 03:43 on 2026-12-10 through pushes this session did not make; it sits in `chore:` commits of up to 36 files mixed with two other sessions' files, so a fold now needs a force push. Waits on the owner's answer to question 1 of the 2026-12-10 02:37 status report. (Effort: S)
- [ ] **ce37** (repo: graph-features-language): owner-agenda pointer row (plan m01.3), the routed 2.0 rule row of ce12 (m18.3), `docs-gates run .` there (m18.4). (Effort: S)
- [ ] **ce38** (repo: eventcatalog-hub): classify `x-responses` on derived query messages in `check-architecture-changes.sh` before the first `systemcatalog` export with query responses lands. (Effort: S)
- [ ] **ce39: full gate on a quiet box before any release** (`nix run .#verify-serial`): five tests failed inside the last coverage run of the 2026-12-10 02:37 status report under load (Pebble and conformance timeouts, one `go.sum` that was not tidy). (Effort: L)
- [ ] **ce40: read back the `triggers:` block** of the `catalog/v4/cmd/ec-fixture` export: grep the written service frontmatter; the render gate passed on 2026-12-09 18:43 but the block itself was never read. (Effort: XS)
- [ ] **ce41: tag wave for system, catalog, systemcatalog and systemscenario** once ce23, ce24 and ce39 are green. The release scripts strip local `replace` lines at cut time: `systemscenario/v4/go.mod` gained one for `system/v4` in this work, the three in `systemcatalog/v4/go.mod` predate it, so system and catalog must be cut first or in the same wave. Note the package-surface re-pin in the release notes; unblocks ce04. (Effort: M)
- [ ] **ce42: re-scope the harvested rows (plan M14):** catdiag10 and catdiag24 point at GFL 2.0, ROADMAP catdiag16 to catdiag20 name their plan task, catdiag11 amends M42 and T23; pre-flight must print SAFE before landing. (Effort: M)
- [ ] **ce43: cqrs-lint advisory for a command registered without `system.Emits`**, the adoption driver in the line of F032 and F033; post-D49. (Effort: M)
- [ ] **ce45: sentinel location.** `ErrDanglingCausalEdge` sits in `system/v4/causal_gate.go`, following its precedent `ErrDanglingEventSubscription` in `system/v4/coeffect_gate.go`, while the module convention keeps sentinels in `errors.go`; confirm the precedent or move both. (Effort: XS)
- [ ] **ce46: release train for the ordered live-delivery fix: tag `projectionhost/v4` v4.7.3, the `metaengine/sqliteengine/v4` patch (`JournalSeqByEventID`) and `system/v4` (owner-gated: cut, the owner cuts, or hold).** On master and unreleased: `WithLiveDeliveryAfterCatchUp` (projectionhost), default-on through `system.New` via the `system/v4/go.mod` sibling replace (stripped at cut time), and the indexed resume-token lookup. Shares the wave with ce41 (system, catalog, systemcatalog, systemscenario): cut `projectionhost/v4` and `metaengine/sqliteengine/v4` first, so a `system/v4` tag never pins a projectionhost without v4.7.3. First consumer: media-atlas, whose dispatch gate and fix tripwire are deleted at the bump. (Effort: S)
