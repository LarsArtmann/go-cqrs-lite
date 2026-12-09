# Status 2026-12-09 00:33 — catalog diagnosis answered (flows, data mesh), read-only; one of three audits lost to providers

> **Scope.** Written from this session's own run (2026-12-08 evening to 2026-12-09 00:33 CET; the start was not timestamped, the earliest durable anchor is 21:31). **Verified by command in this session:** the size and surface counts of `catalog/v4` (`wc -l` loop over production files, `grep -cE` for exported declarations and option functions, zero `TODO`/`FIXME`, zero doc `Deprecated:` markers); the function list of `catalog/v4/validate.go` (13 functions, none for flows, ADRs, teams or users); no flow, ADR or channel handling in `catalog/v4/d2/`; the `Registry` maps at `catalog/v4/registry.go:18-36`; the files named in the appendix, read in full or in part; the `rg` fleet scans (appendix); the hub's per-collection directory counts (appendix); no bus subscription wired in `system/v4`; `docs-gates run .` before this session wrote anything (freshness FAIL inherited, 7 PASS, 2 SKIP) and after the harvest (all PASS, 2 SKIP); `scripts/check-readme-links.sh` and `scripts/check-canonical-facts.sh`, both rc=0; the crush log's last 100 lines (provider errors with timestamps). **NOT verified:** every EventCatalog v5 statement (doc sweep only); the adoption sweep's per-repo hand/derive split (wrong for four `crm-stage-*` directories, see d3); the model audit's statements beyond the four I spot-checked; the "correlation is never read back" claim beyond a grep (b2); the hub counts are top-level directories at one moment and the hub build time was not recorded; no `go`, `nix` or gate command other than `docs-gates run .` was run; `eventcatalog/errorflow.go`, `architecture/edges.go`, `d2/connections.go` and `compat/` were not opened. **Pinned:** `HEAD=99c2275ef`, level with `origin/master`, working tree clean before this report; the daemon then committed this session's own files as `e683785a1` (00:53, the report), `be22e91df` and `4d45353f6` (01:07, index row, harvest, `.gitignore`), and takes the last edit of this report the same way.

## The task

The owner asked three "why" questions about `catalog/`: why the module disappoints next to eventcatalog.dev, why data meshes stay hard to build and visualize, and why Flows are hard to define and to generate code from. The follow-up asked for this report. **State: answered in chat with evidence; no code, ADR, evidence file or research doc written; the only writes of this session are this report, its index row, the harvest of section (f) and one `.gitignore` line.**

## What happened, in order

| Time (CET) | Event |
| ---------- | ----- |
| before 21:31 (start not recorded) | Read `catalog/v4` (model, registry, coeffects, validation list, README, AGENTS.md), `systemcatalog/v4`, the registration and coeffect-gate code of `system/v4`, the APIs of `deriver`, `scenario` and `systemscenario`, six ADRs and the mesh conformance mapping. Dispatched three z.ai audits and one EventCatalog doc sweep. |
| about 21:31 | Fleet adoption count written to `/tmp/cat_adoption.txt`: 37 repo directories, 13 with `systemcatalog`. The adoption sweep and the doc sweep had delivered. The turn ended on a status line only. |
| 21:31 to 23:30 (not in the log) | A second turn ended on a status line only. The owner wrote "resume Subagents"; the failure reports of the two z.ai audits (5-hour limit, reset 2026-12-09 06:26:16) arrived with it. Three `agent_send` moves failed on my own arguments; `hyper` refused for missing credits. |
| 23:30:29 | `hyper`: payment required (crush log). |
| 23:31 to 23:33 | `synthetic`: seven 429s, "exceeded your subscription rate limits" (crush log). |
| 23:34:39 | `huggingface`: payment required; both audits moved to `llama-chat` (crush log). |
| 23:36:45 | `llama-chat` refused the flows audit: 220,769 tokens against a 131,072 window (crush log). |
| 23:40 | A third turn ended on a status line only, with the model audit pending. |
| 23:40 to 23:54 | `llama-chat` ran the model audit and delivered. |
| 23:57 to 23:59 | Four model-audit claims spot-checked in source; the flows audit finished by hand; the answer delivered. |
| 00:32 to 00:33 | The owner asked for this report. `date` printed `2026-12-09 00:33 CET`. |
| 00:33 to 01:10 | Report written. First pre-flight of the harvest lines unsafe (30 historical items would have flipped); reworded; second pre-flight SAFE (batch stamp 00:03:24Z); 30 lines landed verbatim; live-index row inserted. |
| 01:07 | The daemon committed the report, the index row, the harvest and the `.gitignore` line (`e683785a1`, `be22e91df`, `4d45353f6`). |
| 01:10 to 01:25 | Final gates: `docs-gates run .` PASS, `check-readme-links.sh` and `check-canonical-facts.sh` rc=0. |

## Findings (the three answers, with what was read)

**Question 1, why `catalog/` disappoints.** It renders a document that somebody still has to write.

- Of 22,784 production lines, 15,989 are output surfaces: architecture HTML 5,474, EventCatalog 3,787, docserver 2,904, compat 1,602, AsyncAPI 833, OpenAPI 756, D2 633. The root package that holds the model is 3,689 lines (302 exported declarations, 35 option functions).
- It is not neglected: zero `TODO`/`FIXME` and zero doc `Deprecated:` markers in production code, with BDD suites and render gates.
- The model mirrors EventCatalog's file format: "The vocabulary tracks the EventCatalog ADR schema exactly; the exporter rejects anything outside it" (`catalog/v4/types_adr.go:4-5`).
- There is no graph. The `Registry` is 13 unrelated maps (`catalog/v4/registry.go:18-36`); the same edge is stored in up to six places (`Service.Commands/Events/Queries` at `catalog/v4/types.go:171-173`, `Message.Producers/Consumers` at `:148-149`, `Domain.Services/Sends/Receives` at `:193-195`, `Service.WritesTo/ReadsFrom/Flows` at `:174-177`). `Catalog.Validate` has no flow function, the D2 exporter ignores flows, the HTML reference renders a flow as an ordered list (`catalog/v4/architecture/section_flow.go:103`).
- Derivation covers the inventory only: `systemcatalog` lists every declared event as `Sends` under one service (`systemcatalog/v4/enrich.go:108`); flows, owners and domains are curated by hand (`systemcatalog/v4/doc.go:17-20`).
- Fleet: 37 repo directories import `catalog` or `systemcatalog` in production code; 13 touch `systemcatalog`; 5 get their catalog from code (`journal`, `quotaboard`, `tracking-papers`, `lead-engine`, `summit-planner`).

**Question 2, why data meshes stay hard.** Everything derivable gets filled in; everything that needs a human decision stays empty.

| hub, counted 2026-12-08 | services | events | commands | queries | channels | containers | domains | flows | data products | teams | users |
| ----------------------- | -------- | ------ | -------- | ------- | -------- | ---------- | ------- | ----- | ------------- | ----- | ----- |
| count                   | 102      | 97     | 66       | 16      | 3        | 4          | 5       | 8     | 2             | 0     | 0     |

- The hub's own open row: "Batch domain pass #2 needs owner domain names first" (`eventcatalog-hub/TODO_LIST.md:648`).
- The conformance mapping graded "data as a product" First-class because the type exists (`docs/architecture-understanding/2026-09-24_data-mesh-conformance-mapping.md:27`); of the 37 importers only `invoices` declares a data product and only `ERP-Command-Event-Query-Flow-Graph` a team.
- Event types are de facto data products (schema version, upcasting contract) and read models are the serving layer; they lack domain and owner, which are entered in a separate curation step.

**Question 3, why Flows are hard to define and to generate from.** A flow in every catalog tool is a picture of one path, and the facts that make the flow sit in closures the catalog cannot see.

- `FlowStep` is a diagram node: "Exactly one of Service, Message, Channel, Actor ..." plus `NextStep` IDs (`catalog/v4/types_resources.go:131-150`). Flows are declared by hand in 9 of the 37 importing directories.
- Three of five edge kinds are missing at registration time:

| edge | today |
| ---- | ----- |
| consumes: event to projection | have, `system/v4/coeffect_gate.go:98-117` |
| accepts: command or query type | have, `system/v4/registrations.go:16-26` |
| emits: command to events, target stream | missing; the stream type is computed inside the handler at call time (`system/v4/register.go:94-125`) |
| reacts: event to command | missing; `Deriver` is a function and ADR-0040 ruled "not a declarative rule registry"; `system/v4` wires no bus subscription |
| schedules: timer to command | missing; `Timers` is "Deliberately a FUNCTION" (`system/v4/config_types.go:27-33`) |

- BDD suites already are verified flows: `scenario.Given().When(cmd).Then("order.placed")` and every `systemscenario` (`ThenGolden`, `Trail`, `ThenCommands`) execute, so they cannot rot. They are never drawn.
- Direction proposed in chat, ranked: type the three missing edges in the composition root; derive one causal graph on `System` next to `Topology` and render it; put `Domain` and `Owner` on the event and read-model declaration itself.

## a) FULLY DONE

| # | Item | Evidence |
| - | ---- | -------- |
| 1 | Question 1 answered with citations (model mirrors a file format, no graph, inventory-only derivation, 37/13/5 adoption) | Findings above; `catalog/v4/types_adr.go:4-5`, `catalog/v4/registry.go:18-36`, `systemcatalog/v4/enrich.go:108` |
| 2 | Question 2 answered with a dated measurement of the hub | per-collection counts in the Findings table; command in the appendix |
| 3 | Question 3 answered with the five-edge table | `system/v4/register.go:94-125`, `system/v4/coeffect_gate.go:98-117`, `system/v4/config_types.go:27-33`, `docs/adr/0040-deriver-design.md` |
| 4 | Fleet adoption measured by my own `rg`, not taken from the sweep | 37 importing directories; 13 with `systemcatalog`; 5 derive-only (import lines read for each of the five) |
| 5 | Four model-audit claims spot-checked in source | `catalog/v4/d2/`: no flow/ADR/channel match; `catalog/v4/validate.go`: no flow/ADR/team function; `catalog/v4/architecture/section_flow.go:103`; `catalog/v4/registry.go:18-36` |
| 6 | Provider chain exhausted and documented | crush log: `hyper` 23:30:29, `synthetic` 23:31 to 23:33, `huggingface` 23:34:39, `llama-chat` 23:36:45 |
| 7 | `docs-gates run .` baseline taken before any write | freshness FAIL (inherited: 23 unharvested §f items in the 2026-12-08 11:08 report), routing, cadence, stub, citations, stamps, vocabulary, agents PASS, audit-all and annotate SKIP per `.docs-gates.json` |
| 8 | This report and its live-index row | `scripts/add-status-row.sh` printed `row inserted`; the row is line 12 of `docs/status/README.md` |
| 9 | Section (f) harvested: 15 rows appended to `TODO_LIST.md` (section "Harvest — 2026-12-09 catalog read-only session"), 9 raw ideas and open questions 26 to 28 added to `ROADMAP.md` | `docs-gates freshness . --pre-flight` SAFE on the second run; `--land-parity` OK, 30 recorded lines landed verbatim |
| 10 | The land-parity ledger the gate writes (`.docs-gates-preflight.json`) ignored | `.gitignore` gained the entry the gate asks for; `git status` no longer lists the file |
| 11 | Final gates on the landed state | `docs-gates run .` PASS (freshness, routing, cadence, stub, citations, stamps, vocabulary, agents; audit-all and annotate skipped by `.docs-gates.json`); `scripts/check-readme-links.sh` rc=0 (1082 targets, 0 broken); `scripts/check-canonical-facts.sh` rc=0 (status live index: missing 0, dangling 0) |

The freshness gate is green because this report is now the newest, not because the 2026-12-08 11:08 report was harvested; its 23 open §f items are unchanged (catdiag15).

## b) PARTIALLY DONE

| # | Item | What works now | What remains | Blocker | Effort |
| - | ---- | -------------- | ------------ | ------- | ------ |
| 1 | Three audits by subagent | The adoption sweep arrived on the first provider; the model audit arrived on the fifth | The flows audit never arrived; it was replaced by four first-hand reads that cover the edges, causality stamping and the ADR verdicts | none | S (catdiag01) |
| 2 | "Correlation is never read back" | Grep: stamping in `event/v4`, `command/v4`, `query/v4`, `metadata/v4`; propagation in `watermill/v4/protocol.go:27` and `otel/v4/propagation.go:11`; a raw SQL lookup is documented at `storage/v4/doc.go:29` | The other files of the list of 13 were not read one by one; the precise statement (no Go API reads a chain back) is a grep result | none | S (catdiag01) |
| 3 | Evidence persistence | Commands and counts are in this report's appendix | No file under `docs/evidence/`; the chat answer carried no commands | none | S (catdiag02) |
| 4 | Durable home for the three answers | This report holds every citation | No research doc; the owner-facing answer exists in chat only | none | M (catdiag03) |
| 5 | Channel steps in the EventCatalog exporter | Two facts collected: `catalog/v4/AGENTS.md:110-111` and `:122-126` say no channel step kind exists; the doc sweep says `channel` exists since EventCatalog 5.0.0 and the pinned core is `^5.9.1` | Not checked against the core 5.9.1 schema | none | S (catdiag05) |
| 6 | Adoption sweep's per-repo classification | 37 directories and 13 `systemcatalog` users verified | Its "the crm-stage clones do not import systemcatalog" is wrong for four of eight clones; the hand/derive split was not rebuilt | none | S (catdiag02) |

## c) NOT STARTED

- An ADR that amends ADR-0040 for type-parameterized reactions. Waiting on question 2.
- The spikes behind the proposal: `deriver.React[E, C]`, a derived causal graph on `System`, a sequence-diagram export of `systemscenario` trails, a declarative timer registry. Waiting on questions 1 and 2 (the diagram export needs no decision).
- The mesh half: `Domain` and `Owner` on event and read-model declarations, data products derived from stream types and read models, an unowned-event advisory. Waiting on question 3.
- `catalog.Validate` resolving flow references; the D2 exporter's silence on flows documented.
- Research doc and evidence files (catdiag02, catdiag03).
- Cleanup noticed in passing: the tracked generated tree `catalog/v4/work/out/catalog-export/` and the dangling comment at `system/v4/config_types.go:32`.
- No build, test, lint or render gate was run; correct for a read-only session, and it means every statement here rests on reading, not on execution.

## d) TOTALLY FUCKED UP

| # | What is broken | Severity | Root cause | Mitigation |
| - | -------------- | -------- | ---------- | ---------- |
| 1 | One of three audits never came back (flows); the model audit arrived at 23:54 on the fifth provider. Eight `agent_send` moves, three failed on my own arguments (`Qwen/Qwen3.8-27B` without the `hf:` prefix; `reasoning` on `gpt-oss-120b:groq`; a provider without a model), one was doomed by size (220,769 tokens into a 131,072 window). | High for this session: the answer waited on provider roulette; no data lost | Three agents at once into the known z.ai 5-hour limit; "complete report" prompts without a size cap; no size check before moving a session | The flows audit was done by hand |
| 2 | Three turn-endings carried only a status line; after the second the owner had to write "resume Subagents", and a third followed at 23:40 while the last audit was pending. | Medium | I treated waiting for reports as the only option while first-hand work was available | none needed afterwards; e1 |
| 3 | Two statements in the chat answer were stronger than the evidence. "5 derive it from code" was written one turn before I verified it. "Correlation IDs are stamped on write and never read back" is too strong: they are propagated and a raw SQL lookup is documented; what is missing is a Go API that reads a chain back. | Medium, a reader may cite it | A negative claim taken from a grep over two modules | Corrected here; catdiag01 closes it |
| 4 | The hub counts, the adoption counts and the size counts lived only in chat until this report. | Medium | No evidence file written at measurement time | Appendix carries the commands; catdiag02 |
| 5 | Two things I had read were left out of the answer: `cqrs-gen --handlers` (ADR-0168) as the natural carrier of a typed reaction, and the open M42 row, which overlaps the proposal. | Low | I wrote the answer from the proposal, not from my notes | catdiag11, catdiag23 |
| 6 | Inherited, noticed in passing, nothing changed: `docs-gates freshness` is red at `99c2275ef` before this session (23 unharvested §f items in the 2026-12-08 11:08 report); `catalog/v4/work/out/catalog-export/` is a generated export tree tracked since auto-commit `3fa90ce12` (2026-10-18, 11 files); `system/v4/config_types.go:32` points at a rationale in `timers.go` that is not there; `golangci_lint_ls` timed out on `system/v4` on every tool call of the session; `.gitignore` still names the pre-reorg binary paths `catalog/cmd/ec-fixture/ec-fixture` and `catalog/cmd/catalog-export/catalog-export`, so a binary built under `catalog/v4/cmd/` is not ignored (not checked by building; recorded here because the landed catdiag06 row predates the finding). | Low to medium | Foreign sessions and the auto-commit daemon | catdiag06, catdiag07, catdiag15 |
| 7 | The first harvest wording was unsafe: the pre-flight reported 30 historical report items that would have flipped to drift (`diagnosis`, `proposal`, `consumes`, `registrations`, `decides`, `catalog-export` and `types.go` pushed to generic). | Low, the gate caught it before anything landed | I wrote the rows for meaning and let near-generic words in | 30 lines reworded, second pre-flight SAFE |

## e) WHAT WE SHOULD IMPROVE

| # | Improvement | Impact | Concrete fix |
| - | ----------- | ------ | ------------ |
| 1 | Do not end a turn on "waiting for subagents" while first-hand work remains. | The owner waits and has to intervene | When a report is pending, keep reading in the same turn; end the turn only when nothing is left that does not depend on it |
| 2 | Subagent fan-out needs a runbook. | Two audits lost, hours spent | One cheap pre-flight dispatch before a fan-out; a word cap on every report prompt; never more agents than the provider's concurrent quota; model ids with their provider prefix; `reasoning` only where the model lists levels; a session larger than the target context gets a fresh compact dispatch, never a move (catdiag13) |
| 3 | Read the load-bearing files first, fan out for breadth only. | The first-hand reads took about twenty tool calls and would have made two of three audits redundant | First-hand first; subagents for sweeps across many repos or docs |
| 4 | Persist a measurement when it is made. | Counts had no durable home | Write `docs/evidence/<date>_<topic>.md` with command and output at measurement time (catdiag02) |
| 5 | Verify negative claims repo-wide before stating them ("never", "nothing"). | One overclaim reached the owner | Grep the whole repo, state the scope that was grepped |
| 6 | Design: the catalog should project a derived graph. | 16k lines of renderers over a hand-written model | Section (f), items 16 to 24, after the three questions |
| 7 | Tooling noise: the lint LSP timed out all session. | Diagnostics unusable for `system/v4` | `lsp_restart` at the start of the next session |
| 8 | Mint the harvest keys first and keep near-generic words out of living-doc lines. | The first pre-flight was unsafe and cost one extra replay of 1,497 reports | Keep the `catdiagNN` ids; avoid words the corpus is one line from genericizing (`proposal`, `diagnosis`, `consumes`, `registrations`, `decides`) |

## f) Up to 50 things we should get done next

Impact-ranked. Effort: XS under 10 min, S under 30 min, M 30 min to 2 h, L over 2 h. Items 1 to 15 are bounded and go to `TODO_LIST.md`; items 16 to 24 are design-level and go to `ROADMAP.md` (Raw Ideas). The `catdiagNN` ids are the harvest keys.

| # | Task | Impact | Effort | Category |
| - | ---- | ------ | ------ | -------- |
| 1 | catdiag01: close the correlation claim. Read the 13 production files that mention `CorrelationID` (watermill protocol, otel propagation, commandlifecycle recorder, metaengine record_stamp and the rest) and record which only stamp or propagate and whether any Go API reconstructs a chain; append the result to this report. | High | S | Quality |
| 2 | catdiag02: persist the two measurements under `docs/evidence/` with their commands: the mesh emptiness of the hub (102 services, 97 events, 66 commands, 16 queries against 5 domains, 8 flows, 2 data products, 0 teams, 0 users) and the fleet catalog adoption counts (37 importing directories, 13 with `systemcatalog`, 5 derive-only, 9 flows, 1 data product, 1 team), with the corrected hand/derive split. | High | S | Documentation |
| 3 | catdiag03: write `docs/research/2026-12-08_catalog-flows-data-mesh-diagnosis.md` as the durable home of the three answers with every citation, and record the EventCatalog v5 statements there with their URLs and access date, marked "doc sweep, not re-verified". | High | M | Documentation |
| 4 | catdiag04: make the catalog honest about flows. `catalog.Validate` resolves every flow reference (each `NextStep`/`NextSteps` ID names a step of the same flow, each step ref names an existing resource), and `catalog/v4/d2/doc.go` states that flows, ADRs and channels are not rendered. | Medium | S | Quality |
| 5 | catdiag05: channel steps. Check the `@eventcatalog/core` 5.9.1 schema for a `channel` flow step kind; if present, export `FlowStep.Channel` instead of skipping it and correct `catalog/v4/AGENTS.md` lines 110-111 and 122-126; until then the exporter warns on every skipped channel step. | Medium | S | Feature |
| 6 | catdiag06: remove the tracked generated export tree `catalog/v4/work/out/catalog-export/` (11 files, auto-commit `3fa90ce12` of 2026-10-18) and ignore `catalog/v4/work/`. | Low | XS | Cleanup |
| 7 | catdiag07: fix the dangling comment at `system/v4/config_types.go:32` ("see timers.go for the ADR-0040 rationale": neither `timers.go` nor ADR-0040 carries that rationale). | Low | XS | Cleanup |
| 8 | catdiag08: read `catalog/v4/eventcatalog/errorflow.go` and `example/mesh-demo/errorflow.json` and record whether Errorflow is the failure-path flow concept a derived flow should reuse. | Medium | S | Documentation |
| 9 | catdiag09: `system.RegisterQuery` records the result type `R` next to the query type (today only `Q` is recorded, `system/v4/register.go:136`) so read-model outputs can be derived. | Low | S | Feature |
| 10 | catdiag10: spike a sequence-diagram export of `systemscenario` trails (Mermaid `sequenceDiagram`, later an EventCatalog flow): Given, When, Then and `Trail` rendered as the flow the test proves. Needs no ADR. | High | M | Feature |
| 11 | catdiag11: amend the M42 row ("catalog by default") and T23 in `TODO_LIST.md` so they name the derived causal graph as the payload the running `System` should expose; the proposal in this report is the same work. | Medium | S | Quality |
| 12 | catdiag12: the mesh stays empty until domains have names. Run domain pass 2 in the hub and fill teams and users from projectmeta (repo: eventcatalog-hub); blocked on the owner naming the domains. | High | S | Decision |
| 13 | catdiag13: add the subagent fallback runbook to the lessons file (repo: crush-config): pre-flight dispatch, word caps, provider-prefixed model ids, `reasoning` only where listed, fresh compact dispatch instead of moving an oversized session. | Medium | S | Quality |
| 14 | catdiag14: provider accounts (owner): `hyper` and `huggingface` have no credits, `synthetic` is over its rate limit, z.ai resets at 06:26; top up or drop them from the fallback chain. | Medium | XS | Decision |
| 15 | catdiag15: the 2026-12-08 11:08 release-prep report carries 23 open §f items that no living doc reflects (`docs-gates freshness` was red before this session); once this report is the newest, the gate stops seeing them. Harvest belongs to that session's list. | Medium | S | Documentation |
| 16 | catdiag16: typed reactions. `deriver.React[E, C](func(ctx, E) (C, error))` puts the event-to-command edge into the signature and keeps execution functional. Gated on question 2 (ADR-0040). | High | M | Feature |
| 17 | catdiag17: a derived causal graph on `System` (consumes, accepts, emits, reacts, schedules) from registrations, evolutions and typed reactions, rendered as EventCatalog flow, Mermaid and D2. Gated on questions 1 and 2. | High | L | Feature |
| 18 | catdiag18: `RegisterCommand` declares its stream type and emitted events at registration; scenarios verify the declaration, the coeffect-gate pattern. | Medium | M | Feature |
| 19 | catdiag19: a declarative timer registry (`Timers` is a function today) so schedule edges become data. | Medium | L | Feature |
| 20 | catdiag20: mesh from declarations: `Domain` and `Owner` on event and read-model declarations, `systemcatalog` derives domains and data products (stream types and read models), advisory `mesh.unowned_event`. Gated on question 3. | High | M | Feature |
| 21 | catdiag21: runtime flow mining: a journal read by correlation ID that lists the flows that actually happened, with frequency and error branches. | Medium | L | Feature |
| 22 | catdiag22: one adjacency list behind the `Registry` maps; every exporter renders that graph instead of re-deriving edges. | Medium | L | Quality |
| 23 | catdiag23: `cqrs-gen --handlers` and the `//cqrs:` marker as the carrier for typed reactions instead of a second API (ADR-0168 scope). | Medium | M | Feature |
| 24 | catdiag24: hand-authored flows shrink to a named entry point plus examples, validated against the graph and linked to the scenario that proves them. | Medium | M | Feature |

Not rowed, process only: e1 (turn-ending habit), e3 (first-hand first), e5 (negative claims), e7 (`lsp_restart`).

## g) Questions I cannot figure out myself

1. **Is the unit you want to understand the inside of one `system.New` app, or the fleet of deployables?** I tried: the hub shows the fleet view is an inventory plus a near-empty mesh (5 domains, 8 flows for 102 services), and the code shows the inside view has no map at all (three of five edge kinds missing). My proposal assumes the inside map is the missing piece and the hub stays the fleet view. If you meant cross-service choreography (broker topics, journal-as-outbox replication), the first move is a different one. This decides items 16, 17 and 10.
2. **Does a type-parameterized reaction still count as "functional" under ADR-0040?** I tried: ADR-0040 rejects "a declarative rule registry" because a library has no engine to optimize rules; `deriver.React[E, C]` changes no execution model, it only puts the event and command types into the signature. Whether that is inside or outside the ruling is your call, and items 16, 17, 18 and 23 wait on it.
3. **How hard should the mesh gate be, and who names the domains?** I tried: ADR-0147 puts mesh-level enforcement in the hub; the coeffect gate offers both strengths (hard error for a dangling subscription, advisory for an unconsumed event); the hub has waited on "owner domain names" since 2026-11-18. Options: hard boot error for an event without domain and owner, advisory only, or hub-side only with you naming the domains in one sitting. Item 20 and catdiag12 wait on it.

## Appendix: commands behind the counts

```text
# module size (production files only; no _test.go, no _templ.go)
cd /home/lars/projects/go-cqrs-lite/catalog/v4 && for d in . asyncapi openapi d2 eventcatalog architecture docserver compat schema simple httptyped huma internal/cattest internal/caseutil cmd/*; do wc -l $(ls $d/*.go | grep -v _test.go | grep -v _templ.go) | tail -1; done

# fleet adoption (from /home/lars/projects; library trees excluded)
rg -l 'github\.com/larsartmann/go-cqrs-lite/(catalog/v4|systemcatalog)' --glob '*.go' --glob '!**/*_test.go' --glob '!**/vendor/**' --glob '!**/node_modules/**' --glob '!**/testdata/**' --glob '!go-cqrs-lite/**' --glob '!go-cqrs-lite-issues/**' . | awk -F/ '{print $2}' | sort -u
rg -l 'go-cqrs-lite/systemcatalog'            (same globs) | awk -F/ '{print $2}' | sort -u
rg -l 'AddDataProduct\(|catalog\.DataProduct\{' (same globs) | awk -F/ '{print $2}' | sort | uniq -c
rg -l 'AddFlow\(|catalog\.Flow\{'               (same globs) | awk -F/ '{print $2}' | sort | uniq -c
rg -l 'AddTeam\(|catalog\.Team\{'               (same globs) | awk -F/ '{print $2}' | sort | uniq -c

# hub (from /home/lars/projects/eventcatalog-hub)
for c in services events commands queries channels containers flows domains data-products teams users agents adrs; do echo "$c: $(find "$c" -maxdepth 1 -mindepth 1 -type d | wc -l)"; done

# registration-time edges (from the library root)
rg -n '\.(SubscribeAll|Subscribe)\(' system/v4 --glob '*.go' --glob '!**/*_test.go'
grep -nE '^func ' catalog/v4/validate.go
grep -n -i -E 'flow|adr|channel' catalog/v4/d2/*.go

# docs battery, baseline before this session wrote anything
docs-gates run .
```

## Harvest ledger (appended by the HARVEST of the same session)

| Source (report §item) | Disposition | Destination / reason |
| --- | --- | --- |
| §f 1 to 15 (catdiag01 to catdiag15) | new row | `TODO_LIST.md`, section "Harvest — 2026-12-09 catalog read-only session"; premise re-checked 2026-12-09 (paths and counts re-read in source while the rows were written); catdiag12 and catdiag14 blocked on the owner, catdiag15 on a foreign session |
| §f 16 to 24 (catdiag16 to catdiag24) | ROADMAP raw idea | `ROADMAP.md` "Raw Ideas (No Design Yet)", each gated on the open question it names; premise re-checked 2026-12-09 |
| §g 1 to 3 | open question | `ROADMAP.md` "Open Questions" 26 to 28 |
| §e 1, 3, 5, 7 | no row | process habits and one tooling action; they live in this report only |
| §f 6, addendum | noticed, not rowed | `.gitignore` still names the pre-reorg binary paths `catalog/cmd/ec-fixture/ec-fixture` and `catalog/cmd/catalog-export/catalog-export`; found after the safe pre-flight, recorded in d6 for the next editor of the catdiag06 row |

Pre-flight: first run UNSAFE (30 historical items would have flipped), second run SAFE; land-parity OK, 30 lines landed verbatim.

## Errata (appended 2026-12-09 13:10, found while planning `docs/planning/2026-12-09_13-10_SUPERB-causal-edges-facts-contracts-fleet-view-pareto-plan.md`)

- The hub count behind §f item 2 said 0 teams and 0 users. The command in the
  appendix lists directories only, and `teams/` and `users/` hold flat `.mdx`
  files. Measured again on the same local merged tree: 2 teams (`billing-team`,
  `orders-team`) and 1 user (`lars`). The tree also holds 3 channels and 9 ADRs,
  which the first count left out. The build stamp of that tree (2026-11-26)
  adds 4 service edges and 175 dead-end messages out of 179 edge messages. The
  catdiag02 row in TODO_LIST carries the corrected numbers.
- Three claims of the follow-up answer given in chat the same day were wrong
  and are corrected in the plan's errata table: `systemscenario` has no public
  step trail, `example/mesh-demo` is not a `systemcatalog` pilot (its catalogs
  are hand-built), and no in-repo example wires `deriver`.

## Addendum (appended 2026-12-09 21:10, catdiag08: what Errorflow is)

Errorflow (`catalog/v4/eventcatalog/errorflow.go`, `example/mesh-demo/errorflow.json`)
is a static ERROR INVENTORY of one module, not a path of execution: every named
error with its go-error-family code and family, declaration site, declared
parent, the sites that wrap it and check it, a referenced/unreferenced status
and the What/Why/Fix/WayOut template texts. It is produced by erraudit from
source, before anything runs. A derived FAILURE PATH is the opposite kind of
fact: which command ended in which rejection, observed in the journal
(`command.rejected`, see `commandlifecycle`). Verdict: Errorflow is the
VOCABULARY of a failure path (the codes and their user-facing texts), not the
path; a derived failure flow should reference Errorflow codes for names and
texts and take the sequence from the journal. Nothing is reused as-is, and no
flow should be generated from Errorflow alone. Evidence: read-only, both files
in full on 2026-12-09.
