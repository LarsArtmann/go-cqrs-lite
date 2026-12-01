# NATS JetStream research: close-out landed, decision renumbered D48, gates run

**Report time:** 2026-12-01 19:31 CET (from `date`) · **HEAD:** `f8708f2c5` on `master`
**Session:** continuation of the 11-29 and 12-01 16:06 sessions. You re-issued "break down, execute, verify until it works and did a great job". The seven open close-out items were executed one at a time and verified.

## Scope line

### Verified here (fresh commands, this session)

- `git status --short -- <my paths>` after the work: clean for every file this session touched; `git log -- docs/research/nats-jetstream-implementation-plan.html TODO_LIST.md docs/agents/gotchas-tooling-build.md` shows they landed in `f8708f2c5` (daemon/other-session commit whose message names "the NATS JetStream research close-out (decision D44 renamed D48 everywhere), a TMPDIR measurement gotcha"). Nothing was hand-committed by me.
- `grep -n "^| D44\|^| D43" TODO_LIST.md` BEFORE editing: D44 is taken by another session ("OTel scope, ADR-0170 decision 6"), D45–D47 taken too. The NATS decision therefore became **D48**. `grep -rn D44` over the NATS report, research README, FEATURES: 0 NATS-related leftovers after the rename (ROADMAP `:925` is the OTel session's reference, untouched).
- `cd cmd/doc-check/v4 && GOWORK=off go run . <watermill SKILL.md> <references/*.md> <AGENTS.md> <TODO_LIST.md> <docs/research/README.md>`: "All 10 references valid across 1 package(s)". Zero warnings.
- `bash scripts/check-readme-links.sh`: 1065 relative link targets across 115 files, 1 broken: `cmd/cqrs-lint/v4/README.md -> ../../docs/adr/0170-owner-policy-defaults-and-fallback.md`. Not mine (another session's `a6165f42c`; the ADR file is absent at `f8708f2c5`).
- `dprint check` rc 0 on: TODO_LIST.md, AGENTS.md, FEATURES.md, ROADMAP.md, CHANGELOG.md, docs/status/README.md, the two NATS status reports, docs/research/README.md, docs/design/distributed-projection-runner.md, watermill/v4/README.md, docs/agents/gotchas-tooling-build.md. NOT checked by dprint: the two watermill skill files (pre-unformatted at HEAD by other sessions; left alone).
- `grep -n -i weekly CHANGELOG.md | grep -i nats` BEFORE my edit: empty. The weekly canary had no CHANGELOG line; one was added (see a).
- `gh run list --branch master --limit 4`: CI 46713567396 on `f8708f2c5` in progress, Benchmarks on `f8708f2c5` failed (19 s), Gates Rollup 46711159792 failed (18:07Z, scheduled). Not triaged by me.
- Read another session's status report `docs/status/2026-12-01_19-21_ci-red-fix-dedup-…md` (it landed while I worked): it reports the four `core/v5` test errors FIXED (R4/R5) and eleven CI root causes repaired. I did not re-verify those claims.

### NOT verified (and why)

- **The plan banner's render.** The banner was spliced into `docs/research/nats-jetstream-implementation-plan.html` as inline-styled HTML after the hero. No headless-Chromium screenshot of that page was taken this session (it was for the main report earlier). Text and link target were checked by grep only.
- **`docs-gates` battery** (freshness / annotate / routing) over the three NATS status reports: not run (out of the step list; rowed).
- **`check-md-go`, `check-changelog-symbols.sh`, `check-adr-numbering`**: not run. My edits add no Go fences, no ADRs; the CHANGELOG line cites no `pkg.Symbol`.
- **The WAL verdict itself** against the three-media numbers (report §05 "Design consequences", "Verdict on the WAL" callout): not re-derived; rowed.
- **Whether D48(c) ("home for the spike") belongs on the sheet as a separate decision.** I folded it into the D48 row text implicitly (P2 row says "D48(a) + D48(c)") but the sheet row lists only (a) and (b). Inconsistent; see d.
- **No `#verify`, no tests.** Docs-only session; the tree is shared with another live session and CI is red for reasons it is fixing.

---

## 0. TL;DR

| Verdict                        | Count | One-liner                                                                                                       |
| ------------------------------ | ----- | --------------------------------------------------------------------------------------------------------------- |
| FULLY DONE                     | 11    | Every open close-out item of the 16:06 report is done and committed (by the daemon)                             |
| PARTIALLY DONE                 | 3     | Spike home undecided; §05 verdict reasoning not re-derived; watermill skill files unformatted                   |
| NOT STARTED                    | 3     | docs-gates battery; plan-banner render check; P0–P6 (owner-gated)                                               |
| FUCKED UP (this session's own) | 4     | D44 collision discovered late; sheet row missing (c); PIPESTATUS trap twice; a 60 KB unrelated dprint dump read |

**The single most important fact:** the decision you need to take is **D48**, not D44. D44 is now "OTel scope" from the default-best-architecture plan. Everything NATS-related (report, FEATURES, ROADMAP, research index, plan banner, both status reports, TODO harvest) says D48.

---

## a) FULLY DONE

| #  | What                                                                                                                                                                                                                                                                                                                                                  | Evidence                                                                         |
| -- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| 1  | Dated "partly superseded (2026-11-30)" banner on `docs/research/nats-jetstream-implementation-plan.html` after the hero, linking the 11-29 report; the report's Appendix B claim is now true                                                                                                                                                          | `grep -n "Partly superseded" …plan.html`; inline-styled `div` with `role="note"` |
| 2  | `docs/research/README.md`: first row in "Dated deep dives" for the 11-29 report; superseded note on the 2026-05-29 plan entry                                                                                                                                                                                                                         | `dprint check` rc 0                                                              |
| 3  | `TODO_LIST.md`: **D48** row on the owner decision sheet with the corrected three-media numbers; new section "Harvest — 2026-12-01 NATS JetStream research close-out" with 18 phase-level rows (P0–P6, foreign rows tagged `repo:`); stale "Scheduled NATS canary" row deleted (shipped `587939adb`, 2026-11-22, verified in `weekly-soaks.yml:50-55`) | `TODO_LIST.md:75`, `:104-128`; canary row gone from grep                         |
| 4  | AGENTS.md "Deep-Dive Reports" entry for the 11-29 report: verdict, three-media numbers, the 11-29 error stated, D48, refresh triggers (NATS 2.16, D48 answered, first `natsengine` tenant)                                                                                                                                                            | `AGENTS.md` Deep-Dive Reports, first bullet                                      |
| 5  | 11-29 21:53 status report corrected inline (ANNOTATE mode): top correction note, TL;DR "34 ms / 4–21 ms" struck with the re-measured values, "canary still open" struck with the ship fact, D44→D48 stated                                                                                                                                            | `docs/status/2026-11-29_21-53_*.md`                                              |
| 6  | 12-01 16:06 status report annotated (D44→D48; items 1–10 of section f marked done); all 13 in-file D44 mentions renamed                                                                                                                                                                                                                               | `grep -c D44` = 0 in that file                                                   |
| 7  | Gotcha appended to `docs/agents/gotchas-tooling-build.md`: "`go-env.sh` exports `TMPDIR` to the build-cache SSD…" with four rules (explicit TMPDIR + print store path; keep raw outputs and generate tables; measure `scrollHeight` before "full render inspected"; verify absence/open-state claims against the artifact)                            | last section of the file                                                         |
| 8  | CHANGELOG `[Unreleased]` line for the weekly NATS canary (it shipped 11-22 without one)                                                                                                                                                                                                                                                               | `CHANGELOG.md:144`, `dprint check` rc 0                                          |
| 9  | NATS decision references renamed D44→D48 in: report HTML (5), FEATURES (1), ROADMAP `:183`,`:462` (2), research README (1), plan banner (1), both status reports (13 + 1)                                                                                                                                                                             | counts printed by the rename script with per-line assertions                     |
| 10 | Gates: `cmd/doc-check` valid (10 references, 0 warnings); `check-readme-links.sh` 1 broken link, not mine; `dprint check` rc 0 on all touched markdown                                                                                                                                                                                                | scope line                                                                       |
| 11 | This report indexed in `docs/status/README.md`                                                                                                                                                                                                                                                                                                        | first row of the live index                                                      |

## b) PARTIALLY DONE

| # | What works now                                                           | What remains open                                                                                        | Blocker       | Effort |
| - | ------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------- | ------------- | ------ |
| 1 | Evidence embedded in the report's Appendix A; spike source embedded      | No runnable copy in the repo (the P2 row says "env-gated test in `natsio/v4`")                           | D48(c)        | S      |
| 2 | Report §05 cost table re-measured and correct                            | §05 "Design consequences" + "Verdict on the WAL" callout still argue from the old cost picture in places | None (rowed)  | S      |
| 3 | Watermill SKILL.md + backends.md content corrected (exactly-once claims) | Both files are dprint-unformatted at HEAD from other sessions; left alone to avoid touching their diff   | Other session | XS     |

## c) NOT STARTED

| # | Planned                                                                      | Why not started                             | Still wanted? |
| - | ---------------------------------------------------------------------------- | ------------------------------------------- | ------------- |
| 1 | P0 ADR (amend ADR-0025, ADR-0127), P1 driver registry, P2 `natsio/v4`, P3–P6 | Owner decision D48                          | Owner's call  |
| 2 | Headless render of the plan page with the new banner                         | Not in the step list; grep-level check only | Yes, XS       |
| 3 | `docs-gates` battery over the three NATS status reports                      | Not run                                     | Yes, S        |

## d) TOTALLY FUCKED UP! (this session's own)

| # | What                                                                                                                                                                         | Severity                                                                          | Root cause                                                                            | Mitigation                                                                                                 |
| - | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| 1 | Discovered the D44 collision only by reading the sheet right before editing; the 16:06 report, the amended research report, FEATURES and ROADMAP had carried "D44" for hours | Medium: a reader following "D44" in the report would have found the OTel decision | Took the number from my own earlier report instead of the sheet (the source of truth) | Renamed everywhere; both status reports annotated                                                          |
| 2 | The D48 sheet row lists (a) transport and (b) WAL only; the harvest's P2 row cites "D48(c)" (home for the spike), which the row does not define                              | Low: one undefined reference                                                      | Folded the third question into the row text in my head, not on paper                  | Row it: add "(c) home for the spike" to the D48 row, or point the P2 row at question 3 of the 16:06 report |
| 3 | `${PIPESTATUS[0]}` used twice in one turn after the tool had warned about it in the same output                                                                              | None: rc fields read empty, the real results were in the stdout lines             | Habit                                                                                 | Used `echo rc=$?` on the single command afterwards                                                         |
| 4 | Ran `dprint check docs/status/*.md` (glob) and read ~60 KB of another session's unformatted report diff                                                                      | Time only                                                                         | Wide glob instead of named files                                                      | Check named files                                                                                          |

## e) WHAT WE SHOULD IMPROVE!

| # | What is suboptimal                                                                                             | Impact                                                            | Suggested fix                                                                                                                                                                                |
| - | -------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1 | Decision numbers are minted inside research reports and status reports before the sheet has the row            | Collisions like D44/D48 are guaranteed with concurrent sessions   | Mint the sheet row FIRST (reserve the number in TODO_LIST), then cite it; a `check-decision-refs.sh` that fails when a `D\d+` cited in docs/status or docs/research is absent from the sheet |
| 2 | Three sessions in this repo today did close-out work in the same files (TODO_LIST, AGENTS, docs/status/README) | Every uncommitted edit lands under somebody else's commit message | One agent per repo, or a file partition (the 19:21 report says the same)                                                                                                                     |
| 3 | A shipped feature (weekly canary, 11-22) had no CHANGELOG line and an open TODO row for nine days              | Inventory drift                                                   | The "Close a Wave" inventory step was skipped by whoever shipped it; nothing to do now beyond the line I added                                                                               |
| 4 | The report's §05 verdict text and its cost table now disagree in emphasis                                      | D48 could be decided on the old framing                           | Re-derive the verdict paragraph against the three-media numbers (rowed)                                                                                                                      |
| 5 | The plan banner carries inline styles, while the main report forbids inline attributes (kit rule)              | Cosmetic inconsistency                                            | The plan page is a 2026-05 file outside the kit; acceptable, note it                                                                                                                         |

## f) Up to 50 things to get done next

Ordered: decisions first, then small verifications, then the phase plan.

| #  | Task                                                                                                                                                                  | Impact              | Effort | Category      |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------- | ------ | ------------- |
| 1  | Owner: answer D48(a) transport, D48(b) WAL scope, and the spike-home question                                                                                         | Critical            | S      | Documentation |
| 2  | Add "(c) home for the spike" to the D48 sheet row (or repoint the P2 row)                                                                                             | Medium              | XS     | Documentation |
| 3  | Headless render of `nats-jetstream-implementation-plan.html` with the banner; check it on 1440 px and 390 px                                                          | Low                 | XS     | Quality       |
| 4  | Re-derive report §05 "Design consequences" + "Verdict on the WAL" against the three-media numbers; state whether cost is a blocker                                    | High                | S      | Documentation |
| 5  | Run the docs-gates battery over the three NATS status reports                                                                                                         | Medium              | S      | Quality       |
| 6  | Decide whether to dprint-format the two watermill skill files (other sessions' diff) or leave them                                                                    | Low                 | XS     | Cleanup       |
| 7  | Fix the broken link in `cmd/cqrs-lint/v4/README.md` → ADR-0170 (other session's file; coordinate)                                                                     | Low                 | XS     | Foreign       |
| 8  | P0: ADR amending ADR-0025 and ADR-0127 (in-repo broker backends); `check-adr-numbering` before and after                                                              | Critical (post-D48) | M      | Documentation |
| 9  | P1: `watermill.RegisterBackend`; `system` resolves declared buses through it and fails on an unknown driver; Gap 2 regression test; API golden; cqrs-lint catalog row | High                | M      | Feature       |
| 10 | P2: `natsio/v4` module with the spike as an env-gated test                                                                                                            | High                | M      | Feature       |
| 11 | P3: inbound facts via `deriver` + command bus on a WorkQueue stream; skill + recipes rewritten                                                                        | Medium              | L      | Feature       |
| 12 | P4: fleet pilot (repo: SystemNix, repo: pbx-artmann)                                                                                                                  | High                | M      | Feature       |
| 13 | P5: `metaengine/natsengine` skeleton, trigger-gated                                                                                                                   | Medium              | L      | Feature       |
| 14 | Quiet-window benchkit benchmark: JetStream single/`sync: always`/atomic batch vs sqliteengine on a named medium                                                       | High                | M      | Quality       |
| 15 | Investigate the ~2–4 ms per atomic batch on the SATA SSD and the NVMe-root btrfs cost                                                                                 | Medium              | M      | Quality       |
| 16 | Evaluate JetStream message schedules (`Nats-Schedule`) as a timer substrate                                                                                           | Low                 | M      | Feature       |
| 17 | (repo: SKILLS) html-report-kit editorial template: `h3` top margin, list margins; `check-report.py` asset                                                             | Medium              | S      | Foreign       |
| 18 | (repo: SystemNix) `journal-mesh.nix:158-161` fsync comment; explicit `sync_interval`                                                                                  | Low                 | S      | Foreign       |
| 19 | (repo: journal, repo: bank-sync) migrate mesh code to `natsio`; ADR-0009 amendment draft                                                                              | High                | M      | Foreign       |
| 20 | Add a `check-decision-refs.sh` gate (every `D\d+` cited in docs/status and docs/research exists on the sheet)                                                         | Medium              | S      | Tooling       |
| 21 | Close the "flag core/v5 errors" harvest row if the 19:21 session's fix is confirmed on CI                                                                             | Low                 | XS     | Cleanup       |
| 22 | Re-check CI once 46713567396 finishes; the Benchmarks failure on `f8708f2c5` (19 s) looks like a config/step failure, not a benchmark                                 | Medium              | S      | Bug           |

## g) Questions

1. **D48(a), transport.** Commission the native JetStream transport now (P0 ADR + P1 driver registry + P2 `natsio/v4`), or keep the beta-labelled watermill-nats plugin and only make `publish: [nats]` fail loudly instead of silently becoming an in-process bus?
2. **D48(b), WAL.** With cost no longer the blocker it looked like on 11-29 (default-policy append 0.09–0.22 ms everywhere; a truth-grade append 0.6–12 ms median on this machine's disks): design `metaengine/natsengine` now behind a flag, or park it until a three-node quorum exists? This hinges on whether pbx-artmann is meant to become a quorum member, which no document in the three repos answers.
3. **Home for the spike.** Env-gated test inside the future `natsio/v4` module (adds `nats-server` as a test dependency), a `docs/research/spikes/` module (a new go.mod trips the 106-module count gate), or stay embedded in the report only?

---

_Written 2026-12-01 19:31 CET. Waiting for instructions._
