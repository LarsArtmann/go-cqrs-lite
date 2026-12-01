# SUPERB — Default to the best architecture: policy lock in cqrs-lint, opt-in defaults in system.New, keys, fleet adoption (2026-11-28 19:00 CET)

> **Status: v2 (2026-12-01).** Executed: M00, M01, M03, M04, M10, M11, M12 (7 of 54). M02 is harvested: every open M-ID lives in TODO_LIST.md (section "Harvest — 2026-12-01 default-best-architecture plan") and ROADMAP.md; this file stays the task reference, not the backlog. Fine steps over the 12-minute cap are NOT split (errata E-9): they are estimates, and splitting them adds no information.
> Evidence base: [status report of 2026-11-28](../status/2026-11-28_14-12_fleet-cqrs-lint-config-census-29-repos-190-disables-owner-rulings.md) (fleet census, owner rulings verbatim, first addendum).
> Owner rulings (two batches, 2026-11-28): default to the best architecture and fall back only with very good reasons; durable, at-least-once dispatch with mandatory idempotency as the default; encrypt every journal once keys have a design that fits SystemNix and pbx-artmann; catalog, OTel, Prometheus, signing, schema declarations "everywhere = everywhere".

---

## 1. Context — what this plan is and is not

**The trigger.** A census of all 32 fleet `.cqrs-lint.json` files found 190 rule-disable entries in 29 repositories. About 40 of them, plus 12 waivers, rest on reason classes the owner rejected on sight: "localhost", "single-user", "single-process", "protected by full-disk encryption" (no deployment has it: `lsblk` shows no encrypted device on this host), "everything is schema v1", "dispatch is synchronous". The owner wants the opposite as the default everywhere.

**Three root causes, each verified at HEAD:**

1. **The tool encodes the refuted doctrine.** `cmd/cqrs-lint/v4/pkg/analyzer/presets.go`: `local-cli` ("single-user CLIs and local tools: no network server, so encryption/signing/racing/tracing rules are downgraded or suppressed"), `library` (pins `tracing: off`, disables F002, F006, S002, S003 and more; used by go-cqrs-lite itself and cqrs-htmx), `library-framework` (`library` plus every F rule; used by BuildFlow and go-taskqueue). `cqrs-lint init` generates configs from these. Nothing validates the reason text of a disable or a waiver.
2. **The library makes the right thing expensive.** `system.New` takes `DomainConfig`, `DeploymentConfig` and one option (`WithClock`, `constructor.go:26`, `clock.go:67-73`). Dispatch is synchronous and in-process (`register.go:94-128`). `commandlifecycle` is an opt-in helper whose documented path needs an `event.Store` before `New` (`lifecycle.go:40-77`); its projections are consumed at `plan_domain.go:28`, before the hooks at `constructor.go:311-323` run. Dedup sweeping is "the caller's obligation" (`dedup.go:8-31`). An empty schema declaration set "simply opts out of upcasting and typed decoding" (`schema_declarations.go:88-92`). There is no option for OTel, Prometheus, signing, encryption or catalog. The durable pieces exist and are not composed: `queue/v4` (`store.go:33`: Enqueue, ClaimDue, Complete, Heartbeat, MarkOrphaned, RescueDead, DismissDead), `commandlifecycle/v4`, `System.Dedup()`, `middleware.CommandIdempotency`, `middleware.CommandRetry`.
3. **The fallback is invisible.** A repo can be less than the default and nothing records it. The one existing mechanism is the scream store: SCREAM blocks startup, WARN+OVERRIDE needs an entry in `DeploymentConfig.AcknowledgeWarnings`, ADVISORY reports (`scream_store.go:12-26`).

**What this plan is:** the execution plan for the owner rulings. It composes existing pieces into defaults, makes the policy mechanical in the linter every fleet repo already runs, gives keys a path through the two existing secret mechanisms, and sweeps the fleet.

**What it is not:** a redesign. No v4 behavior is flipped: every new default ships in `system/v4` behind an option first; `system/v5` turns the options on (W4). No mass fleet edit without per-repo verification (W5 runs repo by repo).

**Key facts for W3 (targeted reads only, not a full audit):**

| System                                      | How secrets reach a service                                                                                                                                                                                                 | Rules that constrain the design                                                                                                                                                                                                                                                                                      |
| ------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| SystemNix (home server, NixOS)              | sops-nix with age; the service gets a file path (`config.sops.secrets.<name>.path`, for example `modules/nixos/services/google-sync.nix:292`; crm already has `sops.secrets.crm_api_token`, `crm.nix:188`)                  | `docs/agents/secrets.md`: no secret value on a command line; adding a new encrypted file needs only the public age key; modifying an existing one needs the private key (sudo, unavailable to agents); a JSON value cannot be written through the CLI (2026-11-28); `sops-key-audit.nix` fails eval on a missing key |
| pbx-artmann (private PBX, NixOS on Hetzner) | runtime files under `/var/lib/telephony-secrets/`, pushed by a user-run script outside the repo; consumed as `_secret = "${secretsDir}/..."` (`hosts/pbx/netbird.nix:45`, `pocket-id.nix:141`); readiness via `secretCheck` | `AGENTS.md`: never put secrets in the Nix store; no SSH from the assistant; `hosts/pbx/backup.nix:82` copies the secrets dir into backups; no LUKS found in `disko/` or `hosts/`; its own `go.mod` does not require go-cqrs-lite (the webphone app is the consumer repo)                                             |

**Adoption today** (28 consumer repos with configs, direct requires): `otel/v4` 9, `prometheus/v4` 4, `signing/v4` 2, `encryption/v4` 6, a catalog module 18, `schema/v4` 5, commandlifecycle 3 of 57, queue 2 of 57.

**Not verified for this plan:** the rule sources behind the fleet-reported detector defects (M14 to M17 start with that read); the depth of the SystemNix and pbx-artmann reads above; `System.ProjectionHost()` as a mounting point for lifecycle projections (M33 evaluates it).

**Open decisions, with the recommendation this plan executes under:**

| #  | Decision                               | Recommendation                                                                                                                                                                                                  | Revisit when                                           |
| -- | -------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------ |
| D1 | Does a locked rule fail gates at once? | Yes, at `error` severity, one linter release after the lock ships with a changelog entry naming the 21 affected repos                                                                                           | The owner wants a grace period                         |
| D2 | Durable dispatch facade                | `Dispatch` enqueues, then waits for completion; a crash after enqueue means redelivery after restart and the caller sees "outcome unknown, check the lifecycle". `DispatchAsync` returns the command ID at once | The pilot (M70) shows waiting callers are the minority |
| D3 | Encryption layer                       | Payload AEAD now (events, commands, queries, snapshots); decide engine-level encryption for read models after the M55 spike                                                                                     | M55                                                    |
| D4 | Key location                           | A provisioned secret file (sops-nix path, pbx runtime file, user file on laptops). Key-beside-data is a fallback that needs acknowledgement                                                                     | A deployment cannot provision files                    |
| D5 | Presets for non-consumers (BuildFlow)  | Keep only fact pins (`server: false`, `command-flow: read-only`); drop every policy disable                                                                                                                     | Findings appear that no wiring can satisfy             |

---

## 2. Pareto breakdown

The percentages are judgments about value, not measurements. "Value" is: the fleet runs the best architecture the library offers and stops drifting back.

### The 1% that delivers 51%

**Encode the owner policy in cqrs-lint (M10, M11, M12).** A locked rule set that a project config cannot disable without an owner waiver, a validator that rejects the five refuted reason classes and demands a machine-readable reason, and presets that stop pinning the refusals. It is the only change that reaches all 57 consumer repos at once, including the 29 without a config and every future session. Every adoption task below is undone within weeks without it: the sessions that wrote the 40 void disables run in those repos every day.

### The 4% that delivers 64%

**+ make every fallback visible (M31, M32) and write the policy where agents read it (M01, M03).** A fallback from a default becomes a named WARN+OVERRIDE entry the operator must acknowledge; an empty schema declaration set stops being silent; the non-negotiables stand in the skill references and in an ADR. After these, "less than the best" shows in the deployment config, the scream report and the skill.

### The 20% that delivers 80%

**+ the opt-in defaults in `system.New` and the key path (W2, W3).** Durable dispatch (M36 to M38), lifecycle (M33), idempotency (M35), observability (M39), signing (M40), encryption with keys (M41, M50 to M54), catalog (M42). One implementation; each app then adopts in lines instead of a session. Piloted on webphone (M70), rolled to the system-first repos first (M71).

### The other 20% (to 100%)

The detector truth packs (M14 to M20), the v5 cut and codemod (W4), the hand-wired v4 repos and the 29 config-less repos (M73 to M75), the cqrs-gen re-spike (M77), and the tooling that keeps it fixed (M80 to M82). Necessary for completeness, none of it changes the direction.

---

## 3. Comprehensive plan — medium tasks (30–100 min each)

Sorted by wave, then importance, then effort. `Imp` = impact 1 to 5. `Est` = minutes. `Dep` = dependencies. `Done when` names the verification; §7 has the protocol per task type.

| ID  | Task                                                                                                                                                                                                                                          | Imp | Est | Dep             | Done when                                                                |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | --- | --------------- | ------------------------------------------------------------------------ |
| M00 | Write this plan with both task tables and the execution graph                                                                                                                                                                                 | 5   | 60  | none            | file exists, `dprint check` green, §10 opened                            |
| M01 | Skill references: add "Non-negotiable defaults (owner policy 2026-11-28)" to `references/core.md` conventions and a pointer in `SKILL.md`; no Go fences                                                                                       | 5   | 30  | M00             | `cmd/doc-check` exit 0                                                   |
| M03 | ADR-0170 "Owner policy: best architecture by default, fallback by acknowledgement": both ruling batches verbatim, the five refuted reason classes, D1 to D5, pointers to ADR-0171 and ADR-0172                                                | 4   | 60  | M00             | `nix run .#check-adr-numbering` green, index row present                 |
| M02 | Harvest this plan into TODO_LIST.md and ROADMAP.md; dedupe against the 2026-11-17 and 2026-11-18 idempotency and linter plans and the D3 dedup-durability decision                                                                            | 4   | 60  | M00             | every M-ID has a home or an explicit "stays here"                        |
| M04 | Commit protocol for a shared dirty tree: own paths only, never a stash of another session's files, push from a temporary worktree on `origin/master` when local is behind                                                                     | 3   | 20  | M00             | written into §7 and used for every commit below                          |
| M10 | cqrs-lint locked rule set: F003, F004, F005, F007, F032, S002, S003, S006, D013, E021 cannot be disabled by a project config without an owner waiver; finding at `error`; unexported table, config key for waivers                            | 5   | 90  | M03             | unit tests for locked, waived and free rules; suite green                |
| M11 | cqrs-lint reason validator: banned-argument patterns on `disable-reasons` and `scorecard.waivers[].reason`; a locked disable without a machine-readable reason is a finding; tests with the real fleet sentences                              | 5   | 60  | M10             | the 40 void entries from the census all trip it in a fixture test        |
| M12 | Presets v2: `local-cli`, `library`, `library-framework`, `read-only` drop policy disables and the `tracing: off` pin, keep fact pins; `init` goldens, README, `preset_readme_test`, `preset_policy_test`                                      | 5   | 90  | M10             | suite green; `cqrs-lint init` output for each preset reviewed            |
| M13 | New rules: non-durable command dispatch (armed once M38 exists), dedup sweep not scheduled, fallback without acknowledgement                                                                                                                  | 4   | 100 | M31, M38        | catalog rows, detectors, tests, RULES.md, count pins                     |
| M14 | Detector truth pack 1: read D005, V003, V006 sources; fix what is still wrong with fixtures from BuildFlow, dnsblockd, webphone, DiscordSync; close or update #129                                                                            | 4   | 90  | M00             | fixtures fail before and pass after                                      |
| M15 | Detector truth pack 2: F004 (any `/metrics` route), F028 (scope-aware), E014 (composition-root anchor, known drain idioms)                                                                                                                    | 4   | 100 | M14             | fixtures from CV, index, go-appkit, webphone                             |
| M16 | Detector truth pack 3: E004 and C040 (builder unwrap, batch emissions), F011 (per handler, tests excluded), F022 to F025 (no engine-backed read model), A018 and A024 (`system.New`, adapters), A009 retargeted to `system.New`               | 3   | 100 | M14             | fixtures from bank-sync, Cyberdom, nsfw-classifier                       |
| M17 | Detector truth pack 4: P012 and P013 remedy text, S001 column-name constants, C044 `BrandNamer` resolution, C014 generated templ files, E016 health idioms, E005 generic registrations, E006 declarative projections, F029 aliased middleware | 3   | 90  | M14             | fixtures from DiscordSync, index, browser-history                        |
| M18 | Stable anchors for package-level findings so inline directives stop going stale (go-appkit went red twice on 2026-11-26); update or close #148                                                                                                | 3   | 100 | M14             | anchor survives a file rename in a test                                  |
| M19 | `exclude` parity: BuildFlow's embedded path honors the key or the CLI rejects it                                                                                                                                                              | 2   | 45  | M00             | both paths agree in a test                                               |
| M20 | Strict config validation and a published JSON Schema for the 12 top-level and 6 rule-level keys in use; unknown keys fail loudly                                                                                                              | 3   | 60  | M10             | the fleet's 32 configs load with zero surprises                          |
| M21 | Release cqrs-lint, bump pins, run the fleet gates and record the expected red list (21 repos by design)                                                                                                                                       | 4   | 60  | M10 to M20      | tag exists; red list in the execution log                                |
| M30 | ADR-0171 "system.New defaults: durable dispatch, observability, signing, encryption, catalog; fallback by acknowledgement"; v4 opt-in, v5 on                                                                                                  | 5   | 60  | M03             | ADR gate green                                                           |
| M31 | Fallback control: every fallback from a default emits a WARN+OVERRIDE diagnostic with a stable `rule:target` name that `AcknowledgeWarnings` must list; exposed in `ScreamReport()` and Doctor                                                | 5   | 60  | M30             | test: unacknowledged fallback is reported, acknowledged one is not       |
| M32 | Schema declarations loud: empty `DomainConfig.Schema` emits WARN+OVERRIDE `schema:undeclared`                                                                                                                                                 | 5   | 40  | M31             | system suite green; existing tests updated, not suppressed               |
| M33 | System-first command lifecycle: a `DomainConfig` setting makes `New` build the recorder from the system's own store and plan the lifecycle projections; evaluate `ProjectionHost()` as the alternative                                        | 4   | 60  | M30             | a system-first test records received, completed and dead-lettered events |
| M34 | Dedup auto-sweep on a system-managed timer; retention documented                                                                                                                                                                              | 4   | 45  | M30             | test: a swept collection stops growing                                   |
| M35 | Idempotency by default on the command path: `CommandIdempotency` over `Dedup()`, keyed by command ID; mandatory under durable dispatch                                                                                                        | 5   | 75  | M34             | test: a redelivered command applies once                                 |
| M36 | Durable dispatch spike: inbox over `queue/v4` in a scratch branch (dedup key = command ID, lease claim, execute, complete); measure; discard                                                                                                  | 4   | 60  | M30             | calibration note in §9                                                   |
| M37 | Durable dispatch core: inbox, worker, backoff, dead-letter, lifecycle events; option in `system/v4`                                                                                                                                           | 5   | 100 | M33, M35, M36   | tests: crash after enqueue redelivers; poison command dead-letters       |
| M38 | Facade: `Dispatch` waits for completion, `DispatchAsync` returns the ID; outcome-unknown error after redelivery; armed M13 rule                                                                                                               | 5   | 90  | M37             | tests for both facades; docs                                             |
| M39 | Observability option: OTel middleware on the command, query and event paths plus metrics; no SDK init (the process owner's job)                                                                                                               | 4   | 90  | M31             | span and metric assertions in tests                                      |
| M40 | Signing option: sign on write, verify on read, key from the key source of M52                                                                                                                                                                 | 5   | 60  | M52             | tampered event fails verification in a test                              |
| M41 | Encryption option: payload AEAD on write, keyring decrypt on read, for events, commands, queries and snapshots                                                                                                                                | 5   | 75  | M51, M52        | round trip and rotation tests                                            |
| M42 | Catalog by default: the running `System` exposes its catalog; a command renders AsyncAPI, OpenAPI, D2 and EventCatalog; quality bar = replaces index's hand-authored OpenAPI                                                                  | 4   | 90  | M30             | index's routes render from the generated output                          |
| M43 | Docs and gates for W2: recipes per option, FEATURES and CHANGELOG rows, api golden per change, `check-untested-exports`                                                                                                                       | 3   | 60  | M31 to M42      | `#verify-fast` green                                                     |
| M50 | ADR-0172 "Journal encryption keys": per-journal key with a key ID, provisioned as a secret file, key-beside-data as acknowledged fallback, rotation and restore                                                                               | 5   | 60  | M30             | ADR gate green                                                           |
| M51 | `encryption/v4`: keyring decrypt middleware for events (resolver by key ID) next to the single-key one                                                                                                                                        | 5   | 60  | M00             | rotation test: old events read after the active key rotates              |
| M52 | Key source: load a key from a file path, generate a new key to a file with 0600; never a key value on a command line or in an env value                                                                                                       | 5   | 60  | M50             | tests; SystemNix rule quoted in the doc comment                          |
| M53 | SystemNix: per-app sops secret plus `Environment` path wiring pattern; crm first                                                                                                                                                              | 4   | 45  | M52             | crm service reads its key path; `sops-key-audit` green                   |
| M54 | pbx-artmann: runtime file plus `_secret` wiring and `secretCheck` for webphone; the push-secrets entry is user-run                                                                                                                            | 4   | 45  | M52             | config renders in an eval test                                           |
| M55 | Spike: engine-level at-rest encryption (turso `WithEncryption`) against payload-only for read models; single-key rotation gap                                                                                                                 | 4   | 90  | M50             | note in ADR-0172 deciding D3                                             |
| M56 | Rotation and restore drill: rotate the active key, read old events, restore a backup without and with the key                                                                                                                                 | 4   | 60  | M51, M52        | drill recorded in the execution log                                      |
| M60 | Cut `system/v5`: options on by default, fallbacks behind `AcknowledgeWarnings`                                                                                                                                                                | 4   | 100 | M38 to M43      | v5 module builds and tests standalone                                    |
| M61 | `cqrs-upgrade --to-v5` slice for the system defaults                                                                                                                                                                                          | 3   | 100 | M60             | codemod test on a fixture app                                            |
| M62 | V5 migration guide section for the defaults                                                                                                                                                                                                   | 3   | 45  | M60             | guide updated, doc-check green                                           |
| M70 | Pilot on webphone: durable dispatch, OTel, metrics, signing, encryption with the pbx key path; void disables replaced                                                                                                                         | 5   | 100 | M38 to M41, M54 | webphone gates green with no void disables                               |
| M71 | System-first group: profileagent, media-atlas, nsfw-classifier, journal; about 100 min each                                                                                                                                                   | 4   | 100 | M70             | each repo's gates green, one commit per repo                             |
| M72 | Library and adapter group: cqrs-htmx, go-appkit, go-taskqueue, graph-features-language, BuildFlow                                                                                                                                             | 3   | 100 | M12, M21        | each repo's gates green under presets v2                                 |
| M73 | Hand-wired v4 group A: crm and its stage worktree, crush-daily, index, bank-sync; delete the LUKS premise, stamp versions, wire signing and encryption                                                                                        | 4   | 100 | M40, M41, M53   | each repo's gates green                                                  |
| M74 | Hand-wired v4 group B: CV, invoices, KeyHolderAI, Cyberdom, PapDashboard, ChastityAPI, Code-To-CV-Agent, dnsblockd, DiscordSync, quotaboard, browser-history                                                                                  | 3   | 100 | M73             | each repo's gates green                                                  |
| M75 | The 29 config-less consumer repos: `cqrs-lint init`, triage, fix or owner-waive                                                                                                                                                               | 3   | 100 | M12, M21        | every repo has a config or a recorded reason                             |
| M76 | `go-service-template`: ship the compliant default (config plus the options)                                                                                                                                                                   | 4   | 45  | M43             | a scaffolded service passes the lock                                     |
| M77 | cqrs-gen re-spike in profileagent against the 2026-11-26 rework; re-adjudicate B004 and B010 in webphone, crush-daily, index, CV                                                                                                              | 3   | 60  | M00             | spike result recorded per repo                                           |
| M78 | Stale-disable sweep: re-test D005, V006 and C040 at current pins in the repos still carrying them                                                                                                                                             | 2   | 60  | M21             | sweep table in the execution log                                         |
| M80 | `scripts/census-lint-configs.sh --self-test`: the report's parser, tally, adoption matrix and rejected-premise grep, writing to `docs/evidence/`                                                                                              | 3   | 75  | M11             | self-test injects faults and fails                                       |
| M81 | Trend line: re-run the census after each linter release; track the locked-rule disable count                                                                                                                                                  | 2   | 30  | M80             | first trend row recorded                                                 |
| M82 | Spread the two guards: DiscordSync's `TestCqrsLintDisabledRulesDocumented`, bank-sync's `cqrs-lint-disable-audit` marker                                                                                                                      | 2   | 60  | M71             | guards exist in the system-first repos                                   |
| M83 | Final `nix run .#verify` (exclusive) and receipts rowed into TODO_LIST                                                                                                                                                                        | 3   | 60  | M43, M60        | verify green                                                             |

---

## 4. Fine breakdown — tasks ≤ 12 min each

Sorted by wave and dependency order. `Est` = minutes. A step ends with a green check named in it, or the task stops.

### 4.1 W0 to W2

| ID    | Step                                                                                                                                          | Est | Dep           |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------- |
| M00·a | Gather the facts of §1 at HEAD (files, lines, commands)                                                                                       | 12  | none          |
| M00·b | Write §2 Pareto and D1 to D5                                                                                                                  | 12  | M00·a         |
| M00·c | Write the medium table in two passes (W0 to W1, then W2 to W6)                                                                                | 24  | M00·b         |
| M00·d | Write the fine table in two passes                                                                                                            | 24  | M00·c         |
| M00·e | Write the graph, errata, protocol, risks; open §10; `dprint fmt`                                                                              | 12  | M00·d         |
| M01·a | Read the conventions section headings of `references/core.md`                                                                                 | 6   | M00           |
| M01·b | Draft the policy section: principle, refuted reasons, table of defaults with today's status                                                   | 12  | M01·a         |
| M01·c | Write it without Go fences; cite only symbols that exist                                                                                      | 10  | M01·b         |
| M01·d | Add a one-line pointer in `SKILL.md` near the decision matrix                                                                                 | 6   | M01·c         |
| M01·e | Run `cmd/doc-check` over SKILL.md, the references and AGENTS.md                                                                               | 8   | M01·d         |
| M03·a | Read ADR-0168 and its index row for format                                                                                                    | 6   | M00           |
| M03·b | Draft: rulings verbatim, five refuted reason classes, scope                                                                                   | 12  | M03·a         |
| M03·c | Draft: D1 to D5 with recommendations, pointers to ADR-0171 and ADR-0172                                                                       | 12  | M03·b         |
| M03·d | Write the ADR file with the next free number                                                                                                  | 12  | M03·c         |
| M03·e | Add the index row; run `nix run .#check-adr-numbering`                                                                                        | 6   | M03·d         |
| M02·a | Load the HARVEST rules of the docs-health skill                                                                                               | 10  | M00           |
| M02·b | Search TODO_LIST and ROADMAP for rows that already cover M10, M11, M34, M35, M80                                                              | 12  | M02·a         |
| M02·c | Route every M-ID: TODO_LIST, ROADMAP, or "stays in this plan" with a reason                                                                   | 12  | M02·b         |
| M02·d | Write the rows                                                                                                                                | 12  | M02·c         |
| M02·e | Run the docs gates the repo uses for these two files                                                                                          | 8   | M02·d         |
| M04·a | Write the commit protocol into §7                                                                                                             | 10  | M00           |
| M04·b | Use it for the first commit of this plan                                                                                                      | 5   | M04·a         |
| M10·a | Read the scorecard-waiver validator (the hard-error pattern)                                                                                  | 10  | M03           |
| M10·b | Add the unexported locked-rule table with a comment per rule naming the ruling                                                                | 8   | M10·a         |
| M10·c | Add the config key for owner waivers; unknown waiver keys are errors                                                                          | 12  | M10·b         |
| M10·d | Emit the finding at `error` for a locked rule that is disabled and not waived                                                                 | 12  | M10·c         |
| M10·e | Tests: locked and unwaived fails; waived passes; a free rule is untouched                                                                     | 12  | M10·d         |
| M10·f | Run the cqrs-lint suite                                                                                                                       | 8   | M10·e         |
| M11·a | Collect the real sentences from the census (crm, journal, crush-daily, index, KeyHolderAI)                                                    | 10  | M10           |
| M11·b | Write the banned-pattern table: locality, single-user, full-disk encryption, "schema v1", "synchronous"                                       | 12  | M11·a         |
| M11·c | Validate `disable-reasons` and `scorecard.waivers[].reason`                                                                                   | 12  | M11·b         |
| M11·d | Require a machine-readable reason for every locked disable                                                                                    | 10  | M11·c         |
| M11·e | Fixture test: the 40 void entries from the census all trip the validator                                                                      | 12  | M11·d         |
| M12·a | List what each of the four presets disables today                                                                                             | 8   | M10           |
| M12·b | Decide keep or drop per rule and pin; record it in the preset comments                                                                        | 12  | M12·a         |
| M12·c | Edit `presets.go`                                                                                                                             | 12  | M12·b         |
| M12·d | Update `init` goldens and `preset_policy_test`                                                                                                | 12  | M12·c         |
| M12·e | Update the README preset text and `preset_readme_test`                                                                                        | 10  | M12·d         |
| M12·f | Run the suite; regenerate RULES.md if the preset section changed                                                                              | 10  | M12·e         |
| M13·a | Reserve rule IDs; write the catalog rows                                                                                                      | 12  | M31, M38      |
| M13·b | Detector: non-durable command dispatch                                                                                                        | 12  | M13·a         |
| M13·c | Detector: `Dedup()` used, no sweep scheduled                                                                                                  | 12  | M13·b         |
| M13·d | Detector: fallback without acknowledgement                                                                                                    | 12  | M13·c         |
| M13·e | Tests for the three detectors                                                                                                                 | 12  | M13·d         |
| M13·f | Count pins in README and `meta_test`; RULES.md; api golden                                                                                    | 10  | M13·e         |
| M14·a | Read the D005, V003 and V006 sources                                                                                                          | 12  | M00           |
| M14·b | Write failing fixtures from BuildFlow, dnsblockd, webphone, DiscordSync                                                                       | 12  | M14·a         |
| M14·c | Fix D005: attribute the token to the module path on the line                                                                                  | 12  | M14·b         |
| M14·d | Fix V003: latest from the proxy, or no claim                                                                                                  | 12  | M14·c         |
| M14·e | Fix V006: drop the lockstep premise                                                                                                           | 12  | M14·d         |
| M14·f | Suite green; close or update issue #129                                                                                                       | 8   | M14·e         |
| M15·a | F004: fixtures with a hand-rolled `/metrics` route; fix                                                                                       | 12  | M14           |
| M15·b | F028: fixtures with `SetDefault` outside the analyzed scope; fix                                                                              | 12  | M15·a         |
| M15·c | E014: design the composition-root anchor                                                                                                      | 12  | M15·b         |
| M15·d | E014: implement; add the known drain idioms                                                                                                   | 12  | M15·c         |
| M15·e | Fixtures from CV, index, go-appkit, webphone pass; suite green                                                                                | 10  | M15·d         |
| M16·a | E004 and C040: unwrap catalog builders and batch emissions; fixtures                                                                          | 12  | M14           |
| M16·b | F011: count per handler, exclude tests, silent without SQL                                                                                    | 12  | M16·a         |
| M16·c | F022 to F025: silent without an engine-backed read model                                                                                      | 12  | M16·b         |
| M16·d | A018 and A024: recognize `system.New`, adapters, own-store appends                                                                            | 12  | M16·c         |
| M16·e | A009: retarget to `system.New`                                                                                                                | 10  | M16·d         |
| M16·f | Fixtures from bank-sync, Cyberdom, nsfw-classifier pass; suite green                                                                          | 12  | M16·e         |
| M17·a | P012 and P013 remedy text; S001 column-name constants                                                                                         | 12  | M14           |
| M17·b | C044 `BrandNamer` resolution; C014 generated templ files                                                                                      | 12  | M17·a         |
| M17·c | E016 health idioms; E005 generic registrations                                                                                                | 12  | M17·b         |
| M17·d | E006 declarative projections; F029 aliased middleware                                                                                         | 12  | M17·c         |
| M17·e | Fixtures from DiscordSync, index, browser-history pass; suite green                                                                           | 12  | M17·d         |
| M18·a | Design: what a package-level finding anchors to                                                                                               | 12  | M14           |
| M18·b | Prototype on E014 or F032                                                                                                                     | 12  | M18·a         |
| M18·c | Implement                                                                                                                                     | 24  | M18·b         |
| M18·d | Test: the anchor survives a file rename                                                                                                       | 10  | M18·c         |
| M18·e | Update or close issue #148                                                                                                                    | 6   | M18·d         |
| M19·a | Locate how the CLI and the BuildFlow path read `exclude`                                                                                      | 10  | M00           |
| M19·b | Decide: honor in both, or reject in both                                                                                                      | 6   | M19·a         |
| M19·c | Implement                                                                                                                                     | 12  | M19·b         |
| M19·d | Test that both paths agree                                                                                                                    | 12  | M19·c         |
| M20·a | Generate the JSON Schema from the config structs                                                                                              | 12  | M10           |
| M20·b | Fail loudly on unknown keys                                                                                                                   | 12  | M20·a         |
| M20·c | Load the 32 fleet configs through the strict loader                                                                                           | 12  | M20·b         |
| M20·d | Resolve every surprise (for example the `health` key)                                                                                         | 10  | M20·c         |
| M20·e | Document the schema location                                                                                                                  | 6   | M20·d         |
| M21·a | Changelog entry naming the locked rules and the affected repos                                                                                | 10  | M10 to M20    |
| M21·b | Tag the release                                                                                                                               | 10  | M21·a         |
| M21·c | Bump the linter pin in the consumer repos                                                                                                     | 12  | M21·b         |
| M21·d | Run the fleet gates; collect the red list                                                                                                     | 24  | M21·c         |
| M21·e | Record the red list in §10                                                                                                                    | 8   | M21·d         |
| M30·a | Draft: what each default is and why v4 stays opt-in                                                                                           | 12  | M03           |
| M30·b | Draft: the option surface and the fallback names                                                                                              | 12  | M30·a         |
| M30·c | Draft: consequences for the 36 `system` consumers                                                                                             | 12  | M30·b         |
| M30·d | Write the ADR; index row                                                                                                                      | 12  | M30·c         |
| M30·e | Run the ADR gate                                                                                                                              | 6   | M30·d         |
| M31·a | Read the scream store rules and the ack matching                                                                                              | 10  | M30           |
| M31·b | Table of fallback names: `dispatch:sync`, `security:unsigned`, `security:plaintext`, `observability:off`, `schema:undeclared`, `catalog:none` | 12  | M31·a         |
| M31·c | Emit one diagnostic per fallback present                                                                                                      | 12  | M31·b         |
| M31·d | Match acknowledgements; unacknowledged stays WARN+OVERRIDE                                                                                    | 12  | M31·c         |
| M31·e | Tests; `ScreamReport()` shows the fallbacks                                                                                                   | 12  | M31·d         |
| M32·a | Add the `schema:undeclared` diagnostic for an empty declaration set                                                                           | 8   | M31           |
| M32·b | Update the system tests that asserted a clean report                                                                                          | 12  | M32·a         |
| M32·c | Document in the DomainConfig field comment                                                                                                    | 6   | M32·b         |
| M33·a | Evaluate `ProjectionHost()` as a mounting point for lifecycle projections                                                                     | 12  | M30           |
| M33·b | Add the `DomainConfig` setting; regenerate the api golden                                                                                     | 12  | M33·a         |
| M33·c | `New` builds the recorder from the system's store                                                                                             | 12  | M33·b         |
| M33·d | `New` plans the lifecycle projections                                                                                                         | 12  | M33·c         |
| M33·e | Test: received, completed and dead-lettered events are recorded                                                                               | 12  | M33·d         |
| M34·a | System-managed timer that calls the sweep                                                                                                     | 12  | M30           |
| M34·b | Log the swept count; size the interval from the write rate                                                                                    | 12  | M34·a         |
| M34·c | Test: the collection stops growing                                                                                                            | 12  | M34·b         |
| M34·d | Retention doc on `Dedup()`                                                                                                                    | 6   | M34·c         |
| M35·a | Wire `CommandIdempotency` over `Dedup()` on the command path                                                                                  | 12  | M34           |
| M35·b | Test: a redelivered command applies once                                                                                                      | 12  | M35·a         |
| M35·c | Turning it off needs an acknowledged fallback                                                                                                 | 8   | M35·b         |
| M35·d | Recipe                                                                                                                                        | 6   | M35·c         |
| M36·a | Scratch branch: inbox type over `queue/v4`                                                                                                    | 12  | M30           |
| M36·b | Scratch branch: lease claim and execute                                                                                                       | 12  | M36·a         |
| M36·c | Measure enqueue, claim and complete latency on the sqlite engine                                                                              | 12  | M36·b         |
| M36·d | Calibration note in §9                                                                                                                        | 8   | M36·c         |
| M36·e | Discard the branch                                                                                                                            | 4   | M36·d         |
| M37·a | Inbox: enqueue with the command ID as dedup key                                                                                               | 12  | M33, M35, M36 |
| M37·b | Worker loop: claim, dispatch to the registered handler, complete                                                                              | 12  | M37·a         |
| M37·c | Backoff and dead-letter after the attempt limit                                                                                               | 12  | M37·b         |
| M37·d | Lifecycle events on each transition                                                                                                           | 12  | M37·c         |
| M37·e | Option in `system/v4`; api golden                                                                                                             | 12  | M37·d         |
| M37·f | Test: a crash after enqueue redelivers                                                                                                        | 12  | M37·e         |
| M37·g | Test: a poison command dead-letters                                                                                                           | 12  | M37·f         |
| M38·a | `Dispatch`: enqueue, wait for completion                                                                                                      | 12  | M37           |
| M38·b | `DispatchAsync`: return the command ID                                                                                                        | 12  | M38·a         |
| M38·c | Outcome-unknown error when the wait ends without a verdict                                                                                    | 12  | M38·b         |
| M38·d | Tests for the synchronous facade                                                                                                              | 12  | M38·c         |
| M38·e | Tests for the asynchronous facade                                                                                                             | 12  | M38·d         |
| M38·f | Doc comments and recipe                                                                                                                       | 8   | M38·e         |
| M39·a | Middleware bundle: spans on command, query and event paths                                                                                    | 12  | M31           |
| M39·b | Metrics: duration and count per command and query type                                                                                        | 12  | M39·a         |
| M39·c | Option; api golden                                                                                                                            | 12  | M39·b         |
| M39·d | Span assertions                                                                                                                               | 12  | M39·c         |
| M39·e | Metric assertions                                                                                                                             | 12  | M39·d         |
| M39·f | Recipe                                                                                                                                        | 6   | M39·e         |
| M40·a | Sign transform on the write path, key from the key source                                                                                     | 12  | M52           |
| M40·b | Verify transform on the read path                                                                                                             | 12  | M40·a         |
| M40·c | Option; fallback name `security:unsigned`; api golden                                                                                         | 12  | M40·b         |
| M40·d | Test: a tampered event fails verification                                                                                                     | 12  | M40·c         |
| M40·e | Recipe                                                                                                                                        | 6   | M40·d         |
| M41·a | Event transforms: encrypt on write, keyring decrypt on read                                                                                   | 12  | M51, M52      |
| M41·b | Command and query payload transforms                                                                                                          | 12  | M41·a         |
| M41·c | Snapshot codec through the rotating codec                                                                                                     | 12  | M41·b         |
| M41·d | Option; fallback name `security:plaintext`; api golden                                                                                        | 12  | M41·c         |
| M41·e | Round-trip and rotation tests                                                                                                                 | 12  | M41·d         |
| M42·a | Accessor: the catalog of the running `System`                                                                                                 | 12  | M30           |
| M42·b | Command that renders AsyncAPI, OpenAPI, D2 and EventCatalog                                                                                   | 12  | M42·a         |
| M42·c | Compare with index's hand-authored OpenAPI route by route                                                                                     | 12  | M42·b         |
| M42·d | Close the gaps found                                                                                                                          | 24  | M42·c         |
| M42·e | Tests; recipe                                                                                                                                 | 10  | M42·d         |
| M43·a | One recipe per option                                                                                                                         | 24  | M31 to M42    |
| M43·b | FEATURES and CHANGELOG rows                                                                                                                   | 12  | M43·a         |
| M43·c | Regenerate the api golden                                                                                                                     | 10  | M43·b         |
| M43·d | `check-untested-exports`                                                                                                                      | 10  | M43·c         |
| M43·e | `nix run .#verify-fast`                                                                                                                       | 12  | M43·d         |

### 4.2 W3 to W6

| ID    | Step                                                                                           | Est | Dep             |
| ----- | ---------------------------------------------------------------------------------------------- | --- | --------------- |
| M50·a | Read the SystemNix secrets doc and the pbx-artmann secret and backup modules in full           | 12  | M30             |
| M50·b | Draft the key hierarchy: one key per journal, key ID in the envelope, active plus retired keys | 12  | M50·a           |
| M50·c | Draft provisioning per system: sops-nix path, pbx runtime file, user file on laptops           | 12  | M50·b           |
| M50·d | Draft rotation, restore and the acknowledged key-beside-data fallback                          | 12  | M50·c           |
| M50·e | Write ADR-0172; index row; ADR gate                                                            | 10  | M50·d           |
| M51·a | Read `DecryptMiddleware` and `KeyResolver`                                                     | 10  | M00             |
| M51·b | Keyring decrypt middleware: resolve the decrypter by the key ID of the envelope                | 12  | M51·a           |
| M51·c | Test: events written under an old key read after the active key rotates                        | 12  | M51·b           |
| M51·d | Test: an unknown key ID fails loudly                                                           | 8   | M51·c           |
| M51·e | Doc comment; package doc                                                                       | 6   | M51·d           |
| M52·a | Loader: read a key from a file path; require owner-only permissions                            | 12  | M50             |
| M52·b | Generator: write a new random key to a file with 0600                                          | 12  | M52·a           |
| M52·c | Tests for both                                                                                 | 12  | M52·b           |
| M52·d | Doc comment quoting the SystemNix rule: no key value on a command line                         | 6   | M52·c           |
| M52·e | Decide whether a small CLI is needed; default no                                               | 6   | M52·d           |
| M53·a | crm module: declare the sops secret                                                            | 12  | M52             |
| M53·b | crm module: pass the secret path to the service                                                | 10  | M53·a           |
| M53·c | Eval and `sops-key-audit` green                                                                | 10  | M53·b           |
| M53·d | Service doc row                                                                                | 6   | M53·c           |
| M53·e | Generate and encrypt the key file with the documented recipe (no value on a command line)      | 8   | M53·d           |
| M53·f | Deploy (user-run)                                                                              | 6   | M53·e           |
| M54·a | webphone service: `_secret` wiring for the key file                                            | 12  | M52             |
| M54·b | `secretCheck` readiness check                                                                  | 10  | M54·a           |
| M54·c | Eval test                                                                                      | 12  | M54·b           |
| M54·d | Push-secrets entry (user-run)                                                                  | 6   | M54·c           |
| M54·e | Backup note: the backup carries the secrets dir                                                | 6   | M54·d           |
| M55·a | Spike: turso engine with at-rest encryption                                                    | 12  | M50             |
| M55·b | Measure write throughput with and without encryption                                           | 12  | M55·a           |
| M55·c | Compare coverage: payload-only leaves read models in plaintext                                 | 12  | M55·b           |
| M55·d | Note the single-key rotation gap of the engine option                                          | 12  | M55·c           |
| M55·e | Record the D3 decision in ADR-0172                                                             | 8   | M55·d           |
| M56·a | Rotate the active key                                                                          | 12  | M51, M52        |
| M56·b | Read events written under the old key                                                          | 8   | M56·a           |
| M56·c | Restore a backup without the key: must fail                                                    | 12  | M56·b           |
| M56·d | Restore with the key                                                                           | 12  | M56·c           |
| M56·e | Record the drill in §10                                                                        | 6   | M56·d           |
| M60·a | Copy-forward `system/v4` to `system/v5` per ADR-0152                                           | 36  | M38 to M43      |
| M60·b | Turn the options on by default                                                                 | 12  | M60·a           |
| M60·c | Fallbacks behind `AcknowledgeWarnings`                                                         | 12  | M60·b           |
| M60·d | Standalone build and tests                                                                     | 24  | M60·c           |
| M60·e | Mirror lockstep allowlist rows for each intended divergence                                    | 10  | M60·d           |
| M61·a | Codemod rules for the default flip                                                             | 36  | M60             |
| M61·b | Fixture app                                                                                    | 12  | M61·a           |
| M61·c | Tests                                                                                          | 12  | M61·b           |
| M61·d | Version tables                                                                                 | 10  | M61·c           |
| M62·a | Draft the migration section                                                                    | 12  | M60             |
| M62·b | Write it                                                                                       | 12  | M62·a           |
| M62·c | `cmd/doc-check`                                                                                | 6   | M62·b           |
| M62·d | `nix run .#check-md-go`                                                                        | 6   | M62·c           |
| M70·a | Baseline: run webphone's gates and record the findings                                         | 12  | M38 to M41, M54 |
| M70·b | Durable dispatch                                                                               | 12  | M70·a           |
| M70·c | OTel and metrics                                                                               | 12  | M70·b           |
| M70·d | Signing, encryption, key path                                                                  | 12  | M70·c           |
| M70·e | Replace the void disables                                                                      | 12  | M70·d           |
| M70·f | Gates green                                                                                    | 12  | M70·e           |
| M70·g | Commit                                                                                         | 6   | M70·f           |
| M71·a | For each of profileagent, media-atlas, nsfw-classifier, journal: adopt the options             | 48  | M70             |
| M71·b | For each: fix what the lock reports                                                            | 48  | M71·a           |
| M71·c | For each: gates green, one commit                                                              | 24  | M71·b           |
| M72·a | cqrs-htmx under presets v2                                                                     | 12  | M12, M21        |
| M72·b | go-appkit wrapper                                                                              | 12  | M72·a           |
| M72·c | go-taskqueue, graph-features-language, BuildFlow                                               | 12  | M72·b           |
| M72·d | Gates green                                                                                    | 12  | M72·c           |
| M72·e | Commits                                                                                        | 6   | M72·d           |
| M73·a | crm and its stage worktree: delete the LUKS premise, wire signing and encryption               | 12  | M40, M41, M53   |
| M73·b | index: stamp schema versions                                                                   | 12  | M73·a           |
| M73·c | crush-daily and bank-sync                                                                      | 12  | M73·b           |
| M73·d | Gates green                                                                                    | 12  | M73·c           |
| M73·e | Commits                                                                                        | 6   | M73·d           |
| M74·a | Triage table for the eleven repos                                                              | 12  | M73             |
| M74·b | CV                                                                                             | 12  | M74·a           |
| M74·c | The other ten in three batches                                                                 | 36  | M74·b           |
| M74·d | Gates green                                                                                    | 12  | M74·c           |
| M74·e | Commits                                                                                        | 6   | M74·d           |
| M75·a | List the 29 repos with their direct requires                                                   | 6   | M12, M21        |
| M75·b | `cqrs-lint init` in each                                                                       | 12  | M75·a           |
| M75·c | Triage                                                                                         | 24  | M75·b           |
| M75·d | Fix or owner-waive                                                                             | 24  | M75·c           |
| M75·e | Commits                                                                                        | 6   | M75·d           |
| M76·a | Template config with presets v2                                                                | 12  | M43             |
| M76·b | Template options                                                                               | 12  | M76·a           |
| M76·c | Scaffold test: a new service passes the lock                                                   | 12  | M76·b           |
| M76·d | Commit                                                                                         | 6   | M76·c           |
| M77·a | profileagent: re-run the cqrs-gen spike against the 2026-11-26 rework                          | 12  | M00             |
| M77·b | Record the result                                                                              | 6   | M77·a           |
| M77·c | Re-adjudicate B004 and B010 in webphone, crush-daily, index, CV                                | 24  | M77·b           |
| M77·d | Commits                                                                                        | 6   | M77·c           |
| M78·a | List the repos still carrying D005, V006 or C040                                               | 6   | M21             |
| M78·b | Re-test each at its pin                                                                        | 24  | M78·a           |
| M78·c | Remove the stale disables                                                                      | 12  | M78·b           |
| M78·d | Commits                                                                                        | 6   | M78·c           |
| M80·a | Parser and tally                                                                               | 12  | M11             |
| M80·b | Adoption matrix                                                                                | 12  | M80·a           |
| M80·c | Rejected-premise grep                                                                          | 12  | M80·b           |
| M80·d | Self-test with injected faults                                                                 | 12  | M80·c           |
| M80·e | Evidence output under `docs/evidence/`                                                         | 8   | M80·d           |
| M81·a | Run the census after the next linter release                                                   | 6   | M80             |
| M81·b | Trend row                                                                                      | 6   | M81·a           |
| M82·a | Take DiscordSync's guard as the template                                                       | 12  | M71             |
| M82·b | Port it to the four system-first repos                                                         | 24  | M82·a           |
| M82·c | Port bank-sync's audit marker                                                                  | 12  | M82·b           |
| M83·a | Wait for a quiet window                                                                        | 6   | M43, M60        |
| M83·b | `nix run .#verify`                                                                             | 12  | M83·a           |
| M83·c | Receipts into TODO_LIST                                                                        | 12  | M83·b           |

---

## 5. Execution graph (mermaid)

```mermaid
graph TD
    subgraph W0["W0 record"]
        M00[M00 plan]
        M01[M01 skill policy]
        M03[M03 ADR-0170]
        M02[M02 harvest]
    end
    subgraph W1["W1 cqrs-lint: policy made mechanical"]
        M10[M10 locked rules]
        M11[M11 reason validator]
        M12[M12 presets v2]
        M13[M13 new rules]
        M14[M14 truth pack 1]
        M15[M15 truth pack 2]
        M16[M16 truth pack 3]
        M17[M17 truth pack 4]
        M18[M18 anchors]
        M19[M19 exclude parity]
        M20[M20 config schema]
        M21[M21 release and pin bump]
    end
    subgraph W2["W2 system v4 opt-in defaults"]
        M30[M30 ADR-0171]
        M31[M31 fallback control]
        M32[M32 schema loud]
        M33[M33 lifecycle wiring]
        M34[M34 dedup sweep]
        M35[M35 idempotency]
        M36[M36 spike]
        M37[M37 durable core]
        M38[M38 facade]
        M39[M39 observability]
        M40[M40 signing]
        M41[M41 encryption]
        M42[M42 catalog]
        M43[M43 docs and gates]
    end
    subgraph W3["W3 keys"]
        M50[M50 ADR-0172]
        M51[M51 keyring decrypt]
        M52[M52 key source]
        M53[M53 SystemNix]
        M54[M54 pbx-artmann]
        M55[M55 engine-level spike]
        M56[M56 rotation drill]
    end
    subgraph W4["W4 v5"]
        M60[M60 system v5]
        M61[M61 codemod]
        M62[M62 guide]
    end
    subgraph W5["W5 fleet"]
        M70[M70 webphone pilot]
        M71[M71 system-first repos]
        M72[M72 libraries]
        M73[M73 v4 group A]
        M74[M74 v4 group B]
        M75[M75 config-less repos]
        M76[M76 template]
        M77[M77 cqrs-gen]
        M78[M78 stale disables]
    end
    subgraph W6["W6 keep it fixed"]
        M80[M80 census script]
        M81[M81 trend]
        M82[M82 guards]
        M83[M83 verify]
    end
    M00 --> M01
    M00 --> M03
    M00 --> M02
    M03 --> M10
    M10 --> M11
    M10 --> M12
    M10 --> M13
    M11 --> M21
    M12 --> M21
    M13 --> M21
    M14 --> M15
    M15 --> M16
    M16 --> M17
    M14 --> M18
    M20 --> M21
    M03 --> M30
    M30 --> M31
    M31 --> M32
    M30 --> M33
    M30 --> M34
    M34 --> M35
    M30 --> M36
    M36 --> M37
    M33 --> M37
    M35 --> M37
    M37 --> M38
    M38 --> M13
    M31 --> M39
    M30 --> M50
    M50 --> M51
    M50 --> M52
    M51 --> M41
    M52 --> M40
    M52 --> M41
    M52 --> M53
    M52 --> M54
    M50 --> M55
    M52 --> M56
    M38 --> M43
    M41 --> M43
    M42 --> M43
    M38 --> M70
    M40 --> M70
    M41 --> M70
    M54 --> M70
    M70 --> M71
    M71 --> M73
    M73 --> M74
    M12 --> M72
    M21 --> M72
    M21 --> M75
    M43 --> M76
    M41 --> M73
    M53 --> M73
    M43 --> M60
    M60 --> M61
    M61 --> M62
    M11 --> M80
    M80 --> M81
    M71 --> M82
    M43 --> M83
    M60 --> M83
```

Reading order for a session that picks this up cold: M01 and M03 (record), then W1 top to bottom (the lock before the presets, the presets before the release), then W2 in table order, W3 in parallel with W2 from M50 onward, W4 after W2, W5 pilot first.

---

## 6. Errata (claims corrected or bounded by this plan's research)

- **E-1.** The status report says it found no system-first way to register the lifecycle projections. Bounded: `System.ProjectionHost()` exists and was not evaluated as a mounting point. M33·a evaluates it before anything is built.
- **E-2.** The status report says a key investigation was running. That subagent failed on the provider's usage limit. The key facts in §1 come from direct targeted reads: `SystemNix/docs/agents/secrets.md` (first 34 lines), grep hits in five service modules, grep hits in `pbx-artmann/AGENTS.md` and `hosts/pbx/`, the first 25 lines of its README. No file was read end to end. M50·a reads them in full.
- **E-3.** Local `master` is 2 commits behind `origin/master` ("record every query and read the log by user", "twin the query device key and the by-user journal reads"). Both touch `system`. W2 tasks start only after a sync, through the M04 protocol.
- **E-4.** "About 40 entries and 12 waivers across 21 repos" stays an estimate until M11·e pins the list in a fixture test.
- **E-5.** "No deployment has full-disk encryption" was verified on this host only (`lsblk`: 15 devices, none `crypto_LUKS`). A grep over pbx-artmann's `disko/` and `hosts/` found no LUKS. SystemNix's disk module was not read; M50·a reads it.
- **E-7.** The fine table's title says "tasks ≤ 12 min each"; 18 of its 260 steps are estimated at 24 to 48 minutes, M04 is a 20-minute medium task, and the fine sums per wave differ from the medium table (51.1 h against 63.9 h). Commit `8b127086a` repeats the false "12 minutes or less" claim. Correct wave totals in hours: W0 3.8, W1 16.4, W2 16.1, W3 7.0, W4 4.1, W5 12.8, W6 3.8.
- **E-8.** M12 (presets) ran before its dependency M10 (lock). No harm resulted: presets v2 disables no locked rule (verified by the analyzer test `TestCheckPolicy_EveryLockedRuleIsEnforced` reading the merged preset configs, and by the clean self-lint of `cmd/cqrs-lint/v4`). Order in the table stands for anyone replaying the plan.
- **E-9.** OTel is PROVISIONAL, not a ruled default: the owner wrote "otel probably too". ADR-0170 decision 6 and the skill carry the mark; TODO_LIST D44 holds the question.
- **E-10.** M10 as shipped differs from the task text in one point: the violation is a hard error at config load (`analyzer.ProjectConfig.CheckPolicy`), the same mechanism as the invalid-waiver error, not a finding emitted by a detector. The gate effect is the same (non-zero exit in the CLI, the scorecard and the embedded path); a config error belongs to the loader. Locked rules keep their catalog severity.
- **E-11.** "About 40 entries and 12 waivers across 21 repos" (E-4) is replaced by a measurement: on 2026-12-01 the policy check fails 26 of the fleet's 34 `.cqrs-lint.json` files (first violation per file: 19 locked disables, 7 refused reasons). The count includes three `crm-stage-*` worktrees.
- **E-6.** The status report's own count of its defects (14) predates this plan; nothing in this research added one.

---

## 7. Verification protocol (per-task DoD)

- **Code tasks:** the module suite is green (`source scripts/go-env.sh` first, then `cd <module> && GOWORK=off go test -count=1 ./...`).
- **Gate tasks:** the named gate command is green in the same edit window as the change (api golden rule, AGENTS.md ground rule 5).
- **cqrs-lint tasks:** `cd cmd/cqrs-lint/v4 && GOWORK=off go test ./... -count=1`; RULES.md regenerated when a rule or preset text changed; count pins updated.
- **Docs tasks:** `cmd/doc-check` exit 0 on the default scan set; `nix run .#check-md-go` when a fence changed; `dprint check` on every new markdown file.
- **Fleet tasks (W5):** the repo's own gate command is green in that repo; one commit per repo; no edit outside the task's list.
- **Wave stop-checkpoints:** a wave ends only when (1) its gate tasks are green, (2) the previous wave's suites still pass, (3) nothing in the v4 train changed behavior (this plan's `system/v4` additions are additive; the defaults flip in `system/v5`).
- **Anti-verschlimmbessern rule:** every task leaves its gate state no worse than it found it. A gate that was green and turns red means the task is reverted, never the gate. Nothing is deleted. No behavior flips in v4.

**Commit protocol for a shared dirty tree (M04):**

1. Commit own paths only: `git commit -m "..." -- <paths>`. Another session's staged files stay staged.
2. Never stash, reset or restore a file this plan did not author.
3. When local `master` is behind `origin/master` and the tree is dirty: fetch; `git worktree add --detach <tmp> origin/master`; re-apply the same files there (the README row through `scripts/add-status-row.sh`); run the touched module's tests there; commit; `git push origin HEAD:master`; remove the worktree. The local commit stays and is dropped as a duplicate at the next rebase.
4. Never `--no-verify`. Never force push.
5. Authored commits at task boundaries are authorized (AGENTS.md ground rule 4).
6. Verify a commit before it leaves the machine: `git show --stat HEAD` lists only the intended files and no deletion. Build it safely when the tree is shared: `git write-tree`, check `git diff-tree -r --name-status <parent> <tree>` (intended files only, zero deletions), `git commit-tree`, `git update-ref HEAD`. On 2026-11-28 a `git commit` through the pre-commit hook in a linked worktree, while another session ran a branch sync that sets `core.bare` on the shared config, produced a commit with 7,306 deletions from an index of 109 entries. It was caught by reading the commit output and discarded with `git reset --mixed` before any push.

---

## 8. Risks

| Risk                                                                                           | Mitigation                                                                                                                                    |
| ---------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| The lock turns 21 repos' gates red at once                                                     | Intended. The release note names them; W5 follows repo by repo; `--fail-on none` exists for a transition day; D1 can be softened by the owner |
| Presets v2 floods library repos with findings no wiring can satisfy                            | M12·b records a keep-or-drop decision per rule; D5 keeps fact pins; M72 runs right after the release                                          |
| Durable dispatch adds latency for request-driven callers                                       | M36 measures before M37; D2 keeps a facade that waits for completion                                                                          |
| A parallel session is editing this repo (dirty api golden, `otel` and `search` work in flight) | The M04 protocol; api golden regeneration only while `docs/api_surface.txt` is clean, otherwise the task waits                                |
| Local `master` behind origin                                                                   | M04 step 3                                                                                                                                    |
| Key handling breaks backups                                                                    | M56: restore without the key must fail, with the key must pass                                                                                |
| Agents cannot modify existing sops files (no sudo)                                             | One new secret file per app; encrypting needs only the public age key (M53·e)                                                                 |
| Payload-only encryption leaves read models in plaintext                                        | M55 decides D3 before the fleet sweep reaches the hand-wired repos                                                                            |
| Estimates are wrong, mostly for M37, M38 and M60                                               | M36 calibrates the dispatch core; the v5 tasks are re-estimated at the end of W2                                                              |
| The plan grows into a redesign                                                                 | §1: compose existing pieces; new surface only in `system/v5`; anything else becomes its own row                                               |

---

## 9. Plan revision log

- **v1 (2026-11-28 19:00):** 54 medium tasks, 260 fine tasks, 6 waves. Founded from the fleet census and two batches of owner rulings.
- **v2 (2026-12-01):** M10 and M11 executed; M02 harvested into TODO_LIST and ROADMAP; errata E-7 to E-11; execution log repaired; OTel marked provisional; ADR numbers 0171 (system defaults) and 0172 (keys) reserved by the TODO_LIST rows M30 and M50, to be renumbered at creation if taken.
- **Open decisions the next session executes under:** D44 OTel scope, D45 lock rollout, D46 fleet edits, D47 preset pins (TODO_LIST decision sheet).

---

## 10. Execution log

| Task | State   | Receipt                                                                                                                                                                                                    |
| ---- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ---- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------          |
| M00  | done    | this file; `dprint check` green after formatting                                                                                                                                                           |
| M01  | done    | `core.md` §3.0 and the `SKILL.md` pointer; `cmd/doc-check` rc 0, 1421 references valid                                                                                                                     |
| M03  | done    | ADR-0170 written and indexed (ADR-0169 was taken by the search ADR on 2026-11-28, so this plan's ADR numbers moved by one: policy 0170, system defaults 0171, keys 0172); ADR gate green; pushed           |
| M04  | done    | protocol in §7; used for the first commit: own paths only, README staged as HEAD plus the own row while another session's row sat uncommitted in the working copy                                          |
| M12  | done    | `presets.go`, the README table, `init_test.go` and four analyzer tests pin the new contract; cqrs-lint suite green; self-lint green; api golden unchanged. Ran before M10 (errata E-8)                     |
| M10  | done    | 2026-12-01: `pkg/analyzer/policy.go`, `ProjectConfig.Policy`, `CheckPolicy`, `LoadProjectPolicy`; CLI `policy_check.go` gates `run` and `scorecard`; README + `explain` POLICY section; suite green (E-10) |
| M11  | done    | 2026-12-01: `pkg/analyzer/policy_reasons.go`, five classes, checked in all three reason fields; fleet sentences pinned in `policy_reasons_test.go`; 26 of 34 fleet configs fail (E-11)                     |
| M02  | done    | 2026-12-01: TODO_LIST section "Harvest — 2026-12-01 default-best-architecture plan" (every open M-ID), decision sheet D44–D47, ROADMAP theme 3 bullet and open question 25                                 |

| incident | closed | Gutted-tree commit in the linked worktree during M12 (7,306 deletions, never pushed): discarded with a mixed reset, the commit rebuilt from a verified tree. The other session's branch sync finished on its own; the main checkout is consistent |
