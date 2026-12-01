# Open-issue execution plan (2026-12-01)

Scope: the 24 open GitHub issues (#132 to #164) as of 2026-12-01. Every issue is split into
tasks of at most 12 minutes each, ordered by importance / impact / customer value, then effort.
Each wave ends with the per-module test suite of the touched modules; each phase boundary ends
with `nix run .#verify` and an authored commit (AGENTS.md rule 4).

Effort: S = one task, M = two to three tasks, L = four or more tasks.
Severity: DATA = silent wrong or lost data, HANG = projections silently stop, PERF = cost that
scales with the journal, TRAP = legal call produces a runtime fault, LINT = wrong tool output.

Precondition: CI run 46643191304 (Gates Rollup) is red on master. Inspect it first; the plan
assumes the tree is green before phase 1 starts.

## Phase 0: unblock

| #   | Task                                                                                                                | Issue |
| --- | ------------------------------------------------------------------------------------------------------------------- | ----- |
| 0.1 | `gh run view 46643191304 --log-failed`, classify the failing legs (pre-existing vs environment), fix or record them | CI    |

## Phase 1: silent data loss and silent stalls (DATA / HANG)

Order: 162, 164, 132, 133, 141, 142, 152, 160, 136.

| #    | Task                                                                                                                                                                | Issue | Effort |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- | ------ |
| 1.1  | Write failing bbolt test: journal written with bare keys, `Load` returns every event                                                                                | 162   | S      |
| 1.2  | Change `eventKey`, `streamPrefix`, `streamUpperBound` to format the bare ID (`ref.ID.Get()` / `ref.StreamKey()`)                                                    | 162   | S      |
| 1.3  | Add sticky legacy fallback in `Load`, `LoadFromVersion`, `ReadStreamFrom` (bare prefix first, then display prefix)                                                  | 162   | M      |
| 1.4  | Key-shape conformance test pinning `{type}:{bareID}:{version}`; run storage/bbolt + storage/conformance suites                                                      | 162   | S      |
| 1.5  | Write failing test: append, `Stop`, read must equal the journal head (200 trials)                                                                                   | 164   | S      |
| 1.6  | `Stop`: after the live handler drops out, run one catch-up pass to the journal head before `awaitWorkers`                                                           | 164   | M      |
| 1.7  | Register the projection host as a `RegisterDrainer` resource so `GracefulClose` awaits the drain                                                                    | 164   | S      |
| 1.8  | `System.Start`: run workers on a ctx owned by `Close` (`context.WithoutCancel`); the caller ctx bounds only the start sequence                                      | 132   | S      |
| 1.9  | WARN when a worker exits through `ctx.Done` while the system is not closed; document the lifetime contract on `Start`                                               | 132   | S      |
| 1.10 | `deriveKeys`: update/remove folds without a key source fail `Query` construction with a named error naming the fold                                                 | 133   | S      |
| 1.11 | Tests: update-only fold without insert fails at construction; insert-only and keyed cases unchanged                                                                 | 133   | S      |
| 1.12 | `RetryConfig`: apply the documented `IsRetryable` default when nil; test nil config on first error                                                                  | 141   | S      |
| 1.13 | `buildEvolutionFolds`: reject or merge birth sample + explicit fold on one event type; test the half-projected row                                                  | 142   | S      |
| 1.14 | ERROR log when the live-tail subscriber fails to start or its goroutine exits                                                                                       | 152   | S      |
| 1.15 | Retry subscriber start with backoff; expose "subscriber not running" in `HealthCheck`                                                                               | 152   | M      |
| 1.16 | `Recorder.emit`: optional `event.Publisher`, publish after the append; `system.New` passes the bus                                                                  | 160   | M      |
| 1.17 | `projectionhost.Start`: public readiness drain (`StartAndWait` / `Ready(ctx)`), worker start no longer fire-and-forget                                              | 136   | L      |
| 1.18 | Live-phase fold failure with a DLQ parks the event: log it and surface in `WorkerStatus`                                                                            | 136   | S      |
| 1.19 | Phase close: system, projectionhost, storage/bbolt, metaengine, middleware, commandlifecycle suites; api golden regen; CHANGELOG + FEATURES rows; `#verify`; commit | all   | M      |

## Phase 2: cost that scales with the journal (PERF)

| #   | Task                                                                                                                                                   | Issue | Effort |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------ | ----- | ------ |
| 2.1 | Add a partial index over un-backfilled rows in `ensureTypedStreamLog`; EXPLAIN shows the index; open time flat at 10k/100k/300k rows                   | 163   | S      |
| 2.2 | Define `JournalHeadReader` capability in metaengine; implement on sqlite, mysql, pg, duckdb (ORDER BY seq DESC LIMIT 1)                                | 156   | L      |
| 2.3 | Implement `JournalHead` on pebble, bbolt, badger (reverse seek), memory (last entry); `EngineResetter`-style conformance test per engine               | 156   | L      |
| 2.4 | `system.Find`: `Unlimited()` option mapping to `metaengine.WithLimit(0)`, `Exact()` forwarding `ErrScanTruncated`; replace the "All tasks" doc example | 135   | S      |
| 2.5 | Forward plan options through `system.New` so `metaengine.WithDefaultLimit` is reachable; tests for both tiers                                          | 135   | S      |
| 2.6 | Phase close: engine suites, `#check-engine-capabilities --update`, api golden, CHANGELOG, `#verify`; commit                                            | all   | M      |

## Phase 3: honest health and safe recovery (HANG / DATA)

| #   | Task                                                                                                                          | Issue | Effort |
| --- | ----------------------------------------------------------------------------------------------------------------------------- | ----- | ------ |
| 3.1 | `HealthCheck`: fail for a never-started system; include scheduler running state                                               | 139   | S      |
| 3.2 | `System.ProjectionBacklog(ctx) (head, processed, err)` built on `JournalHeadReader` + checkpoints                             | 151   | M      |
| 3.3 | Optional readiness variant `WithMaxBacklog(n)`; tolerate the three checkpoint row shapes                                      | 151   | M      |
| 3.4 | Delta counters: on replay-from-zero reset the Delta collection, or ship `ResetCheckpoint(name)` that clears Delta collections | 153   | M      |
| 3.5 | Document "checkpoint-only clears are unsafe with Delta projections"; test that a 2x replay yields 1x counts                   | 153   | S      |
| 3.6 | `systemscenario`: document the await contract on `TimeAdvances`/`Then`; add `AwaitSchedulerIdle()`                            | 134   | M      |
| 3.7 | Phase close: system, systemscenario, metaengine suites; api golden; CHANGELOG; `#verify`; commit                              | all   | M      |

## Phase 4: cqrs-lint correctness (LINT)

| #   | Task                                                                                                                                 | Issue | Effort |
| --- | ------------------------------------------------------------------------------------------------------------------------------------ | ----- | ------ |
| 4.1 | Scanner: record elements of a literal `[]event.Type` argument to `event.NewEvents`                                                   | 138   | S      |
| 4.2 | `isCommandType`: skip structs that appear only as embedded fields of other commands                                                  | 143   | S      |
| 4.3 | JSON summary: feed `total`, `bySeverity`, `filesAffected`, `filesScanned`, `suppressed` from the text-path counters                  | 145   | S      |
| 4.4 | F007 skips where A016 fires on the same dispatcher; adopt F007's suggestion text in A016                                             | 147   | S      |
| 4.5 | F005/F008/F002 anchor at the triggering call site instead of `firstFilePos`                                                          | 148   | M      |
| 4.6 | Emission scanner: one-level helper resolution (event-type parameter of a mint helper, resolved at its call sites)                    | 144   | L      |
| 4.7 | Rule A: `command.New`/`NewPersistedCommand` without tracing metadata options (B013 absence-scan shape)                               | 157   | M      |
| 4.8 | Rule B: `CommandStore()`/`QueryStore()` read with no writer in the scanned module                                                    | 157   | M      |
| 4.9 | Phase close: RULES.md regen, rule-count pins in README and `meta_test.go`, doctor golden, api golden, full `cqrs-lint` suite; commit | all   | M      |

## Phase 5: BuildFlow gate (LINT)

| #   | Task                                                                                                       | Issue | Effort |
| --- | ---------------------------------------------------------------------------------------------------------- | ----- | ------ |
| 5.1 | `.cqrs-lint.json` `suppressions.fail-on-stale` key; toolsdk `detect` emits one warning per stale directive | 149   | S      |
| 5.2 | Tests: enabled config yields findings at the directive line; CLI exit code unchanged; disabled by default  | 149   | S      |

## Summary by issue

| Rank | Issue                                                  | Severity | Phase | Tasks      | Effort |
| ---- | ------------------------------------------------------ | -------- | ----- | ---------- | ------ |
| 1    | 162 bbolt journal keys use the branded display form    | DATA     | 1     | 1.1 to 1.4 | M      |
| 2    | 164 Stop/GracefulClose leave the tail unfolded         | DATA     | 1     | 1.5 to 1.7 | M      |
| 3    | 132 Start(ctx) binds worker lifetime to the caller ctx | HANG     | 1     | 1.8, 1.9   | S      |
| 4    | 133 nil keyExtractor panics at first apply             | TRAP     | 1     | 1.10, 1.11 | S      |
| 5    | 141 nil IsRetryable panics                             | TRAP     | 1     | 1.12       | S      |
| 6    | 142 half-projected row on sample + fold                | DATA     | 1     | 1.13       | S      |
| 7    | 152 live-tail subscriber fails silently                | HANG     | 1     | 1.14, 1.15 | M      |
| 8    | 160 lifecycle events bypass the bus                    | DATA     | 1     | 1.16       | M      |
| 9    | 136 Start returns before workers go live               | HANG     | 1     | 1.17, 1.18 | L      |
| 10   | 163 sqlite open scans meta_stream_log                  | PERF     | 2     | 2.1        | S      |
| 11   | 156 no cheap journal-head capability                   | PERF     | 2     | 2.2, 2.3   | L      |
| 12   | 135 Find silently caps at 100                          | DATA     | 2     | 2.4, 2.5   | S      |
| 13   | 139 HealthCheck passes a never-started system          | HANG     | 3     | 3.1        | S      |
| 14   | 151 HealthCheck ignores checkpoint-vs-head backlog     | HANG     | 3     | 3.2, 3.3   | M      |
| 15   | 153 Delta counters multiply on checkpoint-only clear   | DATA     | 3     | 3.4, 3.5   | M      |
| 16   | 134 scenario Then does not await scheduler callbacks   | TRAP     | 3     | 3.6        | M      |
| 17   | 138 registry blind to event.NewEvents                  | LINT     | 4     | 4.1        | S      |
| 18   | 143 E005 flags embedded envelopes                      | LINT     | 4     | 4.2        | S      |
| 19   | 145 JSON summary is all zeros                          | LINT     | 4     | 4.3        | S      |
| 20   | 147 A016 + F007 double-report                          | LINT     | 4     | 4.4        | S      |
| 21   | 148 project-level findings anchor arbitrarily          | LINT     | 4     | 4.5        | M      |
| 22   | 144 helper-minted events invisible                     | LINT     | 4     | 4.6        | L      |
| 23   | 157 flag zero tracing + unwired audit stores           | LINT     | 4     | 4.7, 4.8   | M      |
| 24   | 149 stale-suppression gate is CLI-only                 | LINT     | 5     | 5.1, 5.2   | S      |

## Dependencies

- 3.2 and 3.3 need `JournalHeadReader` (phase 2).
- 1.17 is the public readiness drain that 1.7, 1.9 and 3.1 build on; keep it after 1.6.
- Phase 4 and 5 are independent of phases 1 to 3 and can run in parallel with them.
- Each phase closes on its own commit; the release wave for phases 1 to 3 is one batch
  (`batch-release.sh` after per-module `GOWORK=off go test -count=1 ./...` over the changed set).
