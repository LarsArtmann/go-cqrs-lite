# ADR-0170: Owner policy: the best architecture is the default, and a fallback needs an accepted reason

- Status: Accepted (2026-11-28)
- Date: 2026-11-28

## Context

On 2026-11-28 a census of all 32 fleet `.cqrs-lint.json` files (29 repositories; 57 consumer repositories carry a direct require) found 190 rule-disable entries. About 40 entries and 12 waivers rest on five reason classes that the owner rejected when he read them:

1. "localhost", "local-only": not an argument against signing or encryption.
2. "single-user", "single-operator", "single-process": not an argument either.
3. "protected by full-disk encryption": no deployment has it. On the development host `lsblk` lists 15 devices, none of type `crypto_LUKS`, and the root filesystem is plain btrfs.
4. "every event is schema v1, upcasters come with the first change": the kind of setup an agent overwrites and then forgets that upcasters exist.
5. "dispatch is synchronous, nothing is redelivered": in the owner's words, it "sounds stupid".

Earlier agent sessions wrote these refusals into configs and labelled them adjudications. Three things let that happen:

- **The linter encodes the same doctrine.** In `cmd/cqrs-lint/v4/pkg/analyzer/presets.go` the preset `local-cli` suppresses encryption, signing and tracing rules for "single-user CLIs", `library` pins `tracing: off` and disables F002, F006, S002 and S003, and `library-framework` adds every F rule. `cqrs-lint init` generates configs from these presets. No validator reads the reason of a disable or a waiver.
- **The composition root makes the right thing expensive.** `system.New` dispatches synchronously and in process (`system/v4/register.go`). The durable pieces exist and are not composed: `queue/v4`, `commandlifecycle/v4`, `metaengine.DedupStore`, `middleware.CommandIdempotency`. There is no option for OTel, Prometheus, signing, encryption or catalog. An empty schema declaration set opts out silently (`system/v4/schema_declarations.go`).
- **A fallback is invisible.** Nothing records that a deployment runs on less than the library's best.

## Decision

**1. Principle.** The default is the best architecture the library offers. A deployment falls back to less only with a very good reason that the owner has accepted. The fallback is explicit and recorded. It is never the silent result of a skipped wiring step.

**2. Defaults expected everywhere.**

| Default                                                  | Today                                 | Target                                                      |
| -------------------------------------------------------- | ------------------------------------- | ----------------------------------------------------------- |
| Durable, at-least-once command dispatch with idempotency | The pieces exist and are not composed | The default in `system`                                     |
| Event signing                                            | `signing/`                            | On for every journal                                        |
| Encryption at rest                                       | `encryption/`                         | On for every journal; keys per ADR-0172                     |
| OTel tracing and Prometheus metrics                      | `otel/`, `prometheus/`                | Instrumented in every process (PROVISIONAL, decision 6)     |
| Catalog docs                                             | `catalog/`, `systemcatalog/`          | Generated for every domain; replaces hand-written contracts |
| Schema declarations for every event type                 | `DomainConfig.Schema`                 | Declared from day one                                       |
| cqrs-lint                                                | `.cqrs-lint.json`                     | None of these rules disabled with a refused reason          |

**3. The five reasons above are refused.** They are not accepted in a disable reason, a waiver reason, a document or a commit message.

**4. Scope: everywhere means everywhere.** Libraries, wrappers, adapters and fixtures are included, and so are the presets `local-cli`, `library` and `library-framework`.

**5. How a fallback is expressed.**

- In `system`: as a named WARN+OVERRIDE diagnostic that the operator must list in `DeploymentConfig.AcknowledgeWarnings`. That is the existing scream-store mechanism (`system/v4/scream_store.go`). Until the diagnostics for these defaults exist, the fallback is a row in the repository's own docs that names the owner's acceptance.
- In cqrs-lint: the rules behind these defaults are locked. A project config disables a locked rule only with an owner waiver, and every disable carries a machine-readable reason (`rules.disable-reasons` or a `scorecard.waivers` entry) that a validator checks against the refused reasons.

**6. Where the defaults land.** The v4 train is not flipped. Each default ships in `system/v4` behind an option so the fleet can adopt now, and `system/v5` turns the options on. The design is ADR-0171; keys are ADR-0172.

**6. Provisional: OTel.** The owner's words were "otel probably too". Prometheus metrics and catalog are ruled; OTel is written as a default on that "probably" and marked provisional until he confirms it (deployed services only, or libraries as well). The row deletes nothing and disables nothing: the cqrs-lint rule F003 keeps its catalog severity, and no `system` option is deferred on its account. Added 2026-12-01.

**7. Decisions left open, with the recommendation this library executes under.**

| #  | Decision                              | Recommendation                                                                       | Revisit when                               |
| -- | ------------------------------------- | ------------------------------------------------------------------------------------ | ------------------------------------------ |
| D1 | Does a locked rule fail gates at once | Yes, at error severity, one linter release after the lock ships                      | The owner wants a grace period             |
| D2 | Durable dispatch facade               | `Dispatch` enqueues and waits for completion; `DispatchAsync` returns the command ID | The pilot shows waiting callers are rare   |
| D3 | Encryption layer                      | Payload AEAD now; engine-level encryption for read models is decided after a spike   | The spike                                  |
| D4 | Key location                          | A provisioned secret file; a key beside the data is an acknowledged fallback         | A deployment cannot provision files        |
| D5 | Presets for non-consumers             | Keep fact pins only, such as `server: false` and `command-flow: read-only`           | Findings appear that no wiring can satisfy |

## Consequences

- cqrs-lint gets a locked rule set, a reason validator and presets without policy disables. Repositories that disable F003, F004, F005, F007, F032, S002, S003, S006, D013 or E021 with a refused reason fail their gate at the next pin bump until they adopt or the owner waives.
- `system` gains options for dispatch, lifecycle, idempotency, observability, signing, encryption and catalog, and a fallback diagnostic for each.
- The library's docs name the refused reasons, so a session about to write one meets the ruling first.
- Nothing in the v4 train changes behavior, and nothing is deleted.

## Evidence

- Census and the rulings verbatim: [status report of 2026-11-28](../status/2026-11-28_14-12_fleet-cqrs-lint-config-census-29-repos-190-disables-owner-rulings.md).
- Mechanical census, 2026-12-02 (`scripts/census-lint-configs.sh`, fleet set fixed in its header: every `<FLEET_ROOT>/*/.cqrs-lint.json`, depth 1, hidden directories and the library's own checkouts excluded, worktrees flagged not deduplicated): 33 configs, 205 rule-disable entries, 76 owner-policy violations across 26 of the 33 (50 locked-rule disables, 26 refused-class reasons; 23 of those 26 sit in `scorecard.waivers[].reason`, 3 in `rules.disable-reasons`), and no config anywhere records a `policy.owner-waivers` entry. Artifact: [`lint-config-census-2026-12-02_05-40.json`](../evidence/lint-config-census-2026-12-02_05-40.json); trend: [`lint-config-census-trend.txt`](../evidence/lint-config-census-trend.txt). The hand-read 2026-11-28 numbers above (32 files, 190 entries) are the earlier snapshot of the same set and stand as written.
- Every task, in two granularities: [execution plan](../planning/2026-11-28_19-00_SUPERB-default-best-architecture-lint-policy-lock-system-defaults-keys-fleet-pareto-plan.md).
- Where agents read it first: `.agents/skills/go-cqrs-lite/references/core.md`, section 3.0.
- Code facts: `system/v4/register.go` (synchronous dispatch), `system/v4/schema_declarations.go` (silent opt-out), `system/v4/scream_store.go` (fallback tiers), `cmd/cqrs-lint/v4/pkg/analyzer/presets.go` (presets).

## Amendment 2026-12-27: scorecard waivers get a term

A `scorecard.waivers[]` entry may carry `reviewed` (the date the owner last confirmed it) and
`until` (its last day), both `YYYY-MM-DD` and optional; `until` requires `reviewed`. From the day
after `until` the waiver is expired: the row returns to its real state, the scorecard lists it in
an `EXPIRED` section, and `cqrs-lint policy` reports `waiver_expired` (exit 1) until the waiver is
renewed with a new `reviewed` date or removed. Nothing is locked by this amendment and no existing
config changes meaning: on 2026-12-27 the fleet's 63 waivers (37 configs at depth 1: crm 8,
crush-daily 11, webphone 12, plus four crm snapshots) carried no date and none was expired.
Whether every waiver must carry a term is decision D56 on `TODO_LIST.md`, still open.

Code: `cmd/cqrs-lint/v4/pkg/analyzer/project_config_waiver_expiry.go`,
`cmd/cqrs-lint/v4/scorecard_waiver_expiry.go`, `cmd/cqrs-lint/v4/policy_check.go`.
