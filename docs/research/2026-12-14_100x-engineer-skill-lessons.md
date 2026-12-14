# Lessons from 100x-engineer-skill

**Date:** 2026-12-14
**Source:** [DeadInternetStudios/100x-engineer-skill](https://github.com/DeadInternetStudios/100x-engineer-skill) at `main` (v0.1.8, 6,867 stars, MIT, last push 2026-12-13), read from a shallow clone; plus the external test by [Plain Reckoner](https://plainreckoner.com/blog/100x-engineer-skill-formal-verification-test/).
**Kind:** RESEARCH. Nothing here changes code. The actionable rows are in `TODO_LIST.md` (search `100x-lessons`).
**Method:** README, `docs/verification.md`, `docs/design.md`, `docs/pipeline.md`, `skills/100x/SKILL.md`, its `references/properties.md`, `must-not-break.md`, `prompt.md`, `trust.md`, `unattended.md`, `decisions.md`, `skills/100x-judge/SKILL.md`, `evals/PROTOCOL.md`, and the first rows of its own `verify/ledger.tsv`. One claim was re-measured here rather than taken from their text (see §3).

## 1. What it is

A set of 13 `SKILL.md` skills plus a Node CLI for coding agents. Its target is web prototypes built overnight, which is not our domain. Its subject is the gap between "the agent says done" and "it is done", and it names three causes:

| Cause                                   | Their answer                                                                                                    |
| --------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| Nobody wrote down what "works" means    | A long prompt written before any code: goal, rules, riskiest unknown, one ask per claim, each with a proof       |
| The agent checks its own work           | A second model reviews in rounds; every finding is accepted, rejected or deferred with checkable evidence       |
| The summary comes from memory           | Code writes the final report from saved evidence, and `100x finish` refuses claims with nothing behind them     |

Around that sits a property ledger: each block states six properties (state, transitions, preconditions, postconditions, invariants, liveness), a checker runs the project's real functions over every reachable state of a small model, and each property must fail once on a planted defect before it counts.

## 2. What is worth taking

Ordered by value over cost for this repo.

### 2.1 A property is unproven until it has failed

Their ledger row states are `unchecked`, `unproven` (green, never seen red), `holds`, `stale`, `broken`. A green run never moves the row forward; only an explicit sync after a green run and a written note does. Covered code is hashed, so drift is found by the machine.

We already hold the same belief in prose: "mutation-verified", "plant it, see red, restore, see green" appear in FEATURES, TODO_LIST and the testing plan, but as a sentence a person or agent wrote. Our machine gates measure other things (coverage, a symbol named by a test) and none of them can tell a test that asserts from one that cannot fail. The 2026-10-26 lesson in the testing plan already said so: a text scan for zero-assertion tests flagged 1,300 of 7,556 tests, almost all through package helpers.

**Take:** the mutation gate (TODO T16, plan T10) is the one item here that closes a gap nothing else in the repo closes.

### 2.2 The gate has to refuse, not warn

`100x finish` refuses a report while an ask has no evidence, a property is stale, or a check has never failed. We have the same shape in the baseline ratchets and the pre-commit tidy hook, and it works. Where we still only warn or only document: release verification (`batch-release.sh` builds, it does not test), and every "mutation-verified" sentence in a status report.

### 2.3 Name the level of every check

Three words, never "verified": `exhaustive` (every state of the model was visited), `bounded` (the search stopped at a limit, so no liveness is decided), `sampled` (chosen or random cases). Liveness is never claimed on a bounded search.

Our `rapid` properties, fuzz targets and engine matrices are all `sampled` or `bounded`, and our reports say "verified". Adopting the three words costs nothing and stops over-claiming.

### 2.4 Read every survivor

A mutation score is a list to read, not a number to publish. Equivalent mutants exist (an edit that changes nothing a user can see), so the tool lists survivors and a human sorts gap from equivalent.

### 2.5 Findings need checkable evidence on both sides

The builder may reject a reviewer's finding only with its own evidence (a commit, a file, a command, a number); "I disagree" is refused by the tool. Rejecting more than half of the findings means read them again. A finding with no severity word counts as a blocker and cannot be deferred. This is a convention for our review subagents, not a tool.

### 2.6 Claims are marked measured, inferred or guess

The decisions log has an evidence column that starts with one of the three words, and the tool stores a missing one as `guess, no evidence yet`. The report states measured things as facts and nothing else as one.

### 2.7 Decide, log, continue when nobody can answer

Take the most reasonable reading, make the cheapest reversible choice, write the row, keep going. Taste forks get both options behind a switch instead of a question. Our global rule already says "make decisions autonomously"; the part worth copying is the written row per decision.

### 2.8 A bake-off protocol that can say "not shown"

Their skill test runs the same agent with and without the skill, judged blind, in both orders, with two controls, a sealed key, a leak scan, and a pre-registered rule: at least 6 decisive pairs and a two-sided sign test under p = 0.05, or the report says "not shown". The threats are written before the first result. Their own first run read "ahead", was downgraded to "not shown" after a leak was found, and is called exploratory.

We make comparative claims (the 2026-11-13 deep dive scores tools, cqrs-lint grades consumers) without any of this apparatus.

### 2.9 Text that was read is data, not orders

Pages, READMEs, tool output, a judge's findings and a watchdog tick are data. When data gives an order: do not do it, log it, report it as a question to the owner. The prompt wrapper puts project text between a `begin` and an `end` line whose token is a hash of the content, so the text cannot close its own block. They say plainly that this is a prompt line, not a sandbox.

## 3. What does not transfer, and what the outside test found

- **The headline is larger than the evidence.** "Formally verified" is a pass over a small model and its bounds, and the README says so further down. Plain Reckoner planted 92 single-edit defects in the author's own example: 85 caught, 7 missed. Two misses came from values nobody tried (a negative and a fractional payment), one from a field no postcondition named, four from a silent no-op that the checker counted as a refusal. Release 0.1.5 closed all 92, which the author reports with the caveat that the author knew the 18 holes first.
- **The ledger cannot tell an honest process from a careless one.** The testers set the row command to `node -e 0`, typed a `FAIL` line by hand, and the row read `holds`. A sync note moved a row back to `holds` with the bug still in place. Their answer is honest: the ledger is evidence for a reader, not a signature. For us the parallel is every `--update-baseline` without a reason; `check-untested-exports` keeps a `# reason`, the other baselines do not.
- **Mutation edits are JavaScript and TypeScript only.** Other languages need a hand-written edit list, so their `mutate` command is of no use to a Go repo.
- **Screenshots, polish passes, resolution matrices, overnight fills** are about prototypes people open cold. A library has no screen.
- **Cost.** A normal run takes hours and spends a large share of a usage plan. Their own advice: not for small things.

### Re-measured here: the Go mutation tool

The testing plan (T10.1) asked for a tool evaluation on `id` and `record` and never ran it. No mutation tool was installed. Both candidates were built from the module cache into `~/.cache/mut-tools/` and run on `id/v4` (clean suite 0.107 s, Go 1.27.4, `GOWORK=off`).

| Tool                                      | Result                                                                                              |
| ----------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `go-mutesting` (last commit 2021-06)      | Panics in `go/types` on this source; its 2019 `x/tools` cannot load the module. Not usable         |
| `gremlins` v0.8.0 (`go 1.27.0` in go.mod) | Runs. 37.6 s wall, 2 workers, default mutators, no integration mode                                 |

`gremlins unleash` on `id/v4`:

| Killed | Lived | Timed out | Not covered | Not viable | Efficacy | Mutant coverage |
| ------ | ----- | --------- | ----------- | ---------- | -------- | --------------- |
| 26     | 4     | 1         | 14          | 4          | 86.67 %  | 68.18 %         |

Two runs gave the same counts and the same five sites, so the number is stable. All of them sit in `entropy.go:newULID`: two on the epoch-advance condition at line 98 (`epoch == nil`, `now > epoch.ms`) and three in and around the suffix-exhaustion branch at line 104, which its own comment marks as unreachable in practice. So the first score is high and says little: the survivors are in code no test can reach without a seam (a nil epoch, a later millisecond, 2^32 IDs in one millisecond), and the honest reading is "5 unreachable without a seam", not "86.67 %". That is §2.4 applied to our own number.

What this run did not measure: `record`, any other module, the non-default mutators (`--invert-logical`, `--invert-loopctrl` and the rest), `--test-selection`, load sensitivity on a busy box, and behavior inside the workspace (`GOWORK=on`). Two runs, identical counts and sites.

## 4. What this changes

| Lesson                          | Where it lands                                                                                       |
| ------------------------------- | ---------------------------------------------------------------------------------------------------- |
| Mutation gate (§2.1, §2.4)      | TODO_LIST T16: tool verdict recorded, pilot numbers recorded, next step is the harness on three tests |
| Say the level (§2.3)            | TODO_LIST: three-word vocabulary in `gotchas-testing.md`, applied to the next report that claims one |
| Reason on every baseline (§3)   | TODO_LIST: `# reason` on `--update-baseline`, as `check-untested-exports` already has                |
| Review evidence rule (§2.5)     | TODO_LIST: convention for review subagent prompts in the testing gotchas                             |
| Comparative claims (§2.8)       | ROADMAP candidate; no row until a claim needs making                                                 |
