# Second self-review: nothing moved in 29 hours, the 20:35 report was left unfinished and committed by you

**Report time:** 2026-11-30 01:33 CET (from `date`) · **HEAD:** `4b01f3e7a` on `master`, equal to `origin/master`
**Predecessor:** [Session self-review and status of 2026-11-28 20:35](2026-11-28_20-35_session-self-review-plan-execution-5-of-54-presets-v2-near-miss-caught.md). This report does not repeat it. It records what changed since, what the last turn left broken, and the same three questions.

## Scope line

### Verified here (fresh commands, this turn)

- `date`: 2026-11-30 01:33:24 CET. `git rev-parse --short HEAD`: `4b01f3e7a`, equal to `origin/master`.
- `git diff --stat 8cda1b1f3 HEAD` over my artifacts (plan, `presets.go`, ADR-0170, `core.md`, TODO_LIST, ROADMAP): empty. Nothing of mine was changed by anyone since my last push.
- Plan checked by `rg`: 18 fine steps still over 12 minutes. TODO_LIST and ROADMAP: zero references to the plan or ADR-0170. `ls docs/adr`: only 0170 exists.
- `git log` on the 20:35 report: committed in `4b01f3e7a` "manual commit", 2026-11-29 22:42.
- `gh run view 46327401853`: failing job on HEAD is "Aggregate gate status". `gh run list --limit 30`: no run visible for `3b356fa2c` or `8cda1b1f3`.
- `git status` for the 20:35 report and the README: clean.

### NOT verified here

- Which underlying job makes the aggregate gate fail. I read the job name only.
- The CI result of my presets commit. Its run is not in the last 30.
- Everything listed as not verified in the predecessor report: the per-module lint walk under presets v2, the fleet, the count of about 40 entries, the full suite after the rebase.

## What happened in the last turn

The previous turn ended without an answer to you. I had written the 20:35 report, inserted its README row and run the landing checks. My last edit, a paragraph recording those checks, was rejected by the edit tool because the file had changed since I read it. The turn stopped there. You received no closing message, no path, no questions.

You committed the report yourself 26 hours later. It still ends with "This report is not committed", which has been false since `4b01f3e7a`.

## a) FULLY DONE

Unchanged from the predecessor: the census, your two batches of rulings recorded, the policy in the skill, ADR-0170, the plan, presets v2, the commit protocol. Commits `8b127086a`, `31ca523c8`, `dace010cb`, `3b356fa2c`, `8cda1b1f3`.

Added since: nothing of mine. The 20:35 report is in git and indexed, through your commit.

## b) PARTIALLY DONE

| # | What works                                        | What is open                                                                                                                                 | Effort |
| - | ------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 1 | The 20:35 report exists in git with its index row | Its last line is false and the landing-check paragraph is missing                                                                            | S      |
| 2 | M12 presets v2 is on master                       | Same gaps as before: `init` output not reviewed, no preset-identity test, `IMPROVEMENT_IDEAS.md:591` contradicts the code, CI result unknown | S      |
| 3 | Key facts and recommendation D4                   | The three candidate designs and ADR-0172 are unwritten                                                                                       | M      |
| 4 | The plan names every task                         | 18 oversized steps, M04 at 20 minutes, tables that disagree, ADR numbers 0171 and 0172 unreserved                                            | S      |

## c) NOT STARTED

Unchanged: 49 of 54 tasks. M02 harvest (zero rows in TODO_LIST and ROADMAP, re-checked), M10 and M11 (the 1%), M13 to M21, and all of W2 to W6.

## d) TOTALLY FUCKED UP!

| #  | What is wrong                                                                                                                                                                                                                                                 | Severity       | Root cause                                                     | State                 |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- | -------------------------------------------------------------- | --------------------- |
| D1 | The last turn ended with no reply to you. A rejected edit stopped the turn                                                                                                                                                                                    | High for trust | I had no closing step after a failed edit                      | Closed by this report |
| D2 | The 20:35 report says it is not committed. It is                                                                                                                                                                                                              | Low            | The paragraph that would have fixed it is the edit that failed | Open, one line        |
| D3 | 29 hours passed and nothing in the plan moved. Harvest, lock, validator, the 18 oversized steps: all as on 2026-11-28                                                                                                                                         | High           | No session picked the plan up, including this one              | Open                  |
| D4 | Every defect of the predecessor report stands: the false "12 minutes or less" in `8b127086a`, four wrong wave totals in chat, M12 before M10, "otel probably" written as a firm default, decisions beyond your words on the `library` and `local-cli` presets | Medium         | Listed there, not corrected since                              | Open                  |
| D5 | The first report still says a key investigation is running                                                                                                                                                                                                    | Medium         | Same                                                           | Open                  |
| D6 | CI on master is red at HEAD ("Aggregate gate status"). I do not know which job fails or whether any of it traces to my pushes                                                                                                                                 | Unknown        | Not investigated; outside this report's scope                  | Open                  |

### Self-review questions

| Question                                                                                                      | Answer since the predecessor                                                                  |
| ------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| What did you forget?                                                                                          | To finish the turn: close with the path, the checks and the questions even when an edit fails |
| What could you have done better?                                                                              | Re-read the file and retry the edit, then send the closing message                            |
| What could you still improve?                                                                                 | A closing step that does not depend on the last tool call succeeding                          |
| Did you lie?                                                                                                  | Not deliberately. One stale sentence is in git: "not committed"                               |
| Everything else (stupid pattern, ghost systems, scope creep, removals, split brains, tests, inherited claims) | Unchanged from the predecessor's section d2                                                   |

## e) WHAT WE SHOULD IMPROVE!

| #         | Pattern                                                     | Fix                                                                                 |
| --------- | ----------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| E1        | A failed tool call ends the turn silently                   | After a rejected edit: re-read, retry once, then close with whatever is true        |
| E2        | A committed report carries a state sentence that goes stale | State the commit status with its timestamp and HEAD, never as a bare present tense  |
| E3        | The plan has no owner of the next step                      | Item 1 of section f is the harvest, so the next session finds the work in TODO_LIST |
| E4 to E12 | The predecessor's nine improvements stand unchanged         | Predecessor section e                                                               |

## f) Up to 50 things to get done next

Ordered. Items 1 to 13 are new or carried from the predecessor's review; 14 onward are the open plan tasks.

| #  | Item                                                                                                   | Imp | Effort |
| -- | ------------------------------------------------------------------------------------------------------ | --- | ------ |
| 1  | Harvest the plan and both reports into TODO_LIST and ROADMAP (M02)                                     | 5   | M      |
| 2  | Annotate the 20:35 report: committed in `4b01f3e7a`; add the missing landing-check paragraph           | 2   | S      |
| 3  | Annotate the 14:12 report: the key investigation is not running                                        | 3   | S      |
| 4  | Plan errata: the false "12 minutes or less" claim, M12 before M10, ADR 0171 and 0172 unreserved        | 3   | S      |
| 5  | Split the 18 oversized fine steps; move M04 into section 7                                             | 3   | S      |
| 6  | Resolve the OTel ruling; mark ADR-0170 and `core.md` 3.0 provisional until then                        | 4   | S      |
| 7  | Record your verdict on the `library` command-flow and snapshot pins and the `local-cli` severity floor | 4   | S      |
| 8  | Find out which job fails on master and whether presets v2 is involved                                  | 4   | S      |
| 9  | Write the three key-management candidates and the D3 decision (ADR-0172)                               | 4   | M      |
| 10 | Reserve ADR-0171 and ADR-0172, or renumber at creation                                                 | 2   | S      |
| 11 | Preset-identity test, `init` output review, `IMPROVEMENT_IDEAS.md:591`                                 | 2   | S      |
| 12 | Record the `core.bare` sync hazard and the hook re-staging hazard in the tooling gotchas               | 4   | S      |
| 13 | Check `browser-history.db` in the SystemNix working copy                                               | 2   | S      |
| 14 | M10 locked rule set                                                                                    | 5   | M      |
| 15 | M11 reason validator                                                                                   | 5   | M      |
| 16 | M13 new rules                                                                                          | 4   | L      |
| 17 | M14 detector truth pack 1                                                                              | 4   | L      |
| 18 | M15 pack 2                                                                                             | 4   | L      |
| 19 | M16 pack 3                                                                                             | 3   | L      |
| 20 | M17 pack 4                                                                                             | 3   | L      |
| 21 | M18 stable anchors                                                                                     | 3   | L      |
| 22 | M19 `exclude` parity                                                                                   | 2   | S      |
| 23 | M20 config schema                                                                                      | 3   | M      |
| 24 | M21 release, only after M10 and M11                                                                    | 4   | M      |
| 25 | M30 ADR-0171                                                                                           | 5   | M      |
| 26 | M31 fallback control                                                                                   | 5   | M      |
| 27 | M32 schema declarations loud                                                                           | 5   | S      |
| 28 | M33 lifecycle wiring                                                                                   | 4   | M      |
| 29 | M34 dedup auto-sweep                                                                                   | 4   | S      |
| 30 | M35 idempotency by default                                                                             | 5   | M      |
| 31 | M36 durable dispatch spike                                                                             | 4   | M      |
| 32 | M37 durable dispatch core                                                                              | 5   | L      |
| 33 | M38 dispatch facade                                                                                    | 5   | L      |
| 34 | M39 observability option                                                                               | 4   | L      |
| 35 | M40 signing option                                                                                     | 5   | M      |
| 36 | M41 encryption option                                                                                  | 5   | M      |
| 37 | M42 catalog by default                                                                                 | 4   | L      |
| 38 | M43 docs and gates for W2                                                                              | 3   | M      |
| 39 | M50 to M56: keys                                                                                       | 5   | 7 h    |
| 40 | M60 to M62: `system/v5`                                                                                | 4   | 4.1 h  |
| 41 | M70 pilot on webphone                                                                                  | 5   | L      |
| 42 | M71 system-first repos                                                                                 | 4   | L      |
| 43 | M72 libraries and adapters                                                                             | 3   | L      |
| 44 | M73 and M74 hand-wired v4 repos                                                                        | 4   | L      |
| 45 | M75 the 29 config-less repos                                                                           | 3   | L      |
| 46 | M76 service template                                                                                   | 4   | S      |
| 47 | M77 cqrs-gen re-spike                                                                                  | 3   | M      |
| 48 | M78 stale-disable sweep                                                                                | 2   | M      |
| 49 | M80 census script with self-test                                                                       | 3   | M      |
| 50 | M81 to M83: trend line, guards, final verify                                                           | 3   | 5 h    |

## g) Questions

The same three as in the predecessor. None is answered yet.

1. **OTel.** You wrote "otel probably too". I wrote OTel and Prometheus as required everywhere into an Accepted ADR and the skill, libraries included. Is OTel required everywhere, or only in deployed services?
2. **The lock's first release.** About 21 repositories disable a rule I propose to lock. At the next cqrs-lint pin bump their gates turn red until they adopt or you waive. Error at once, or one release at warning first?
3. **Editing other repositories.** The plan changes about fifty other repos of yours. One commit per repo as the plan reaches it, or a per-repo instruction each time?

This report is uncommitted at 01:33 CET on 2026-11-30, HEAD `4b01f3e7a`.
