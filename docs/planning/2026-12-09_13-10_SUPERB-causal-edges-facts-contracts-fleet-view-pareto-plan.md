# SUPERB — Causal Edges: Facts, Contracts, Fleet View (2026-12-09 13:10 CET)

> **STATUS: EXECUTING (2026-12-09 21:20).** Planned at `HEAD=20f664e21`. Landed in
> one session: M02, M03, M04, M05, M07, M08, M09 (flow validation and the D2 note;
> the result type `R` is open), M10, M11 (`m11.1` to `m11.3`), M16 and M17 (library
> halves; the hub receipts are written in the hub TODO_LIST, uncommitted there),
> M18 (routing note), `m01.2`. Not started: M06 (blocked on the next tag wave,
> the example builds standalone against published pins), M12, M13, M14, M21,
> M22 to M27. The gated tasks still wait on D49. Deviations from the plan are in
> §10.
> **Commission:** owner "PLAN" after the three-repo answer of 2026-12-09 (how
> `eventcatalog-hub` and `graph-features-language` play a role).
> **Sources:** `docs/status/2026-12-09_00-33_catalog-diagnosis-flows-data-mesh-answered-read-only-one-audit-lost-to-providers.md`
> (the diagnosis), TODO_LIST "Harvest — 2026-12-09 catalog read-only session"
> (catdiag01 to catdiag15), ROADMAP raw ideas catdiag16 to catdiag24 and Open
> Questions 26 to 28, GFL
> `docs/research/2026-11-13_20-43_gfl2-causal-contract-language.html` and
> `docs/research/2026-11-22_worth-verdict-evidence-pack.md`, hub `ROADMAP.md`,
> `TODO_LIST.md`, `AGENTS.md`.
> **Owner queue:** TODO_LIST owner decision sheet **D49** (added with this plan).
> **Method:** pareto-planning skill, Step 0 done (every premise below was re-read
> in source on 2026-12-09; corrections in §6).

---

## 0. The one-line thesis

Causal edges are facts the composition root already wires. Record them where it
wires them, export them once, and three things unblock at once: GFL 2.0 can check
authored flows against code instead of against themselves, the hub can show what
causes what, and a mesh stops being empty where it can be derived.

---

## 1. Context

### 1.1 The outcome

The original ask had three pains: `catalog/` is hard to trust, a data mesh is
hard to build and see, flows are hard to define and to generate from. The plan
is done when:

1. A command registered on a `system.New` app can declare the events it emits,
   and that declaration is visible in the derived catalog and in every export.
2. A scenario that emits an undeclared event fails, and a declaration naming an
   unknown event fails at boot.
3. The EventCatalog export carries `triggers`, and the hub build renders them.
4. GFL 2.0 reads edges from the systemcatalog universe, so its flow checks have a
   code-side referent.
5. The mesh numbers are printed on every hub build, and the human decisions
   (domain names, owners) have one named owner each.

### 1.2 Three layers, one job each

| Repo                                                | Job                                  | Derives                                                      | Needs a human for                  |
| --------------------------------------------------- | ------------------------------------ | ------------------------------------------------------------ | ---------------------------------- |
| go-cqrs-lite (`system`, `systemcatalog`, `catalog`) | facts, per service                   | messages, schemas, folds today; causal edges after this plan | nothing                            |
| graph-features-language (GFL)                       | contracts: flows, conditions, actors | a flow compiles to the `systemscenario` test that proves it  | which paths matter                 |
| eventcatalog-hub                                    | fleet view                           | union, strict gates, wiring census, edge index               | domain names (owner-signed rubric) |

### 1.3 What this plan is and is not

**Is:** the library-side slice that records emits edges end to end, the checks
that keep them honest, the two hub asks this repo owes, and the routing that
stops three repos from building the same thing twice.

**Is not:**

- a flow language in go-cqrs-lite. GFL 2.0 owns flows; this repo supplies edges.
- a bridge to GFL. The 2026-11-13 verdict stands ("go-cqrs-lite never learns
  GFL exists", GFL plan `2026-11-13_15-54_SUPERB-gfl-go-cqrs-lite-integration.md:12`).
  The edges are this library's own inventory with GFL as one consumer.
- GFL 2.0 itself (GFL's backlog, gated on the owner's Q3 verdict) or hub
  redesign (hub tasks are small, in the hub's own idiom, marked `repo:`).
- a conversion of `example/mesh-demo` to `systemcatalog` (see R6).

### 1.4 Verified current state (read in source 2026-12-09)

| Premise                                                                                                                                                                                                        | Evidence                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `RegisterCommand` records only the payload type; the stream type is chosen per call                                                                                                                            | `system/v4/register.go:101`, `:113-125`; `system/v4/system.go:45`                                                             |
| `RegisterQuery` records only `Q`                                                                                                                                                                               | `system/v4/register.go:136`                                                                                                   |
| `system/v4` production code never references `deriver`; reactions live on `sys.Bus()` in consumers                                                                                                             | grep over `system/v4/*.go` (non-test): zero hits                                                                              |
| `systemcatalog` derives one service plus its messages, then runs the curator hook; every event is `Sends`                                                                                                      | `systemcatalog/v4/derive.go:89-134` (hook `:129-131`), `enrich.go:108`                                                        |
| `catalog.Message` carries producers and consumers only                                                                                                                                                         | `catalog/v4/types.go:132-153`                                                                                                 |
| The EventCatalog exporter writes `pointer{ID, Version}` for sends and receives; nothing in `catalog/v4` emits `triggers`                                                                                       | `catalog/v4/eventcatalog/frontmatter_types.go:7-10`, `frontmatter_render.go:173-200`                                          |
| EventCatalog core 5.14.1 accepts `receives[].triggers[] {id, version?, condition?}` and a `channel` flow step kind                                                                                             | hub `node_modules/@eventcatalog/core/eventcatalog/src/content.config.ts:73-93`, `utils/collections/flow-step-schema.ts:19-32` |
| This repo's exporter pins core `^5.9.1`; the hub pins `^5.14.1`                                                                                                                                                | `catalog/v4/eventcatalog/exporter.go:21`; hub `AGENTS.md:225`                                                                 |
| Hub merged tree: 102 services, 97 events, 66 commands, 16 queries; 5 domains, 8 flows, 2 data products, 2 teams, 1 user, 3 channels, 9 ADRs; 4 service edges, 175 dead-end messages; 0 sources emit `triggers` | local merged tree and `work/build-stamp.json` (built 2026-11-26)                                                              |
| Hub never hand-authors; flow steps are narration, kept out of the edge index; domain taxonomy is deferred until more than 20 projects carry a domain, while 4 of 12 catalog sources do                         | hub `AGENTS.md:24-42`; `ROADMAP.md:107-122`; `ROADMAP.md:435-449`; `TODO_LIST.md:666-674`                                     |
| GFL 2.0 authors produces and triggers edges because it treats them as underivable; the universe it imports today is names only                                                                                 | GFL research §04, §07, §08; `pkg/export/events.go:39`; GFL `TODO_LIST.md:392-403` (P1, P2 wait on Q3)                         |
| GFL's own evidence: zero real gate fires, one production bug masked by fixture wiring, authoring cost 64 percent of hand-written on a best-case feature                                                        | GFL evidence pack `:24-63`, `:107-138`                                                                                        |
| No in-repo example uses `systemcatalog` (only cqrs-lint rules reference it); no in-repo example uses `deriver`                                                                                                 | `rg -l 'go-cqrs-lite/systemcatalog'` and `rg 'deriver\.' example/`                                                            |
| `example/taskmanager` is the in-repo `system.New` app: typed commands, one decider, one query, scenarios via `Adopt`                                                                                           | `example/taskmanager/handlers.go:115-172`, `setup.go:78`, `setup.go:132-146`, `systemscenario_test.go:17-32`                  |
| `example/mesh-demo` hand-builds both catalogs; its `system.New` domain has folds only                                                                                                                          | `example/mesh-demo/catalog.go` (353 lines), `gate.go:75-83`                                                                   |
| Events emitted through the decider repository carry `Causation{CommandType, CommandID}`; zero-ID commands stamp nothing                                                                                        | `decider/v4/execute_command.go:85`, `:102-105`                                                                                |
| `systemscenario` has one internal journal trail and no public step list; `scenario.go` is 348 lines                                                                                                            | `systemscenario/v4/equivalence.go:17-24`                                                                                      |
| Next free ADR number is 0171                                                                                                                                                                                   | `ls docs/adr` (latest 0170)                                                                                                   |
| Two hub asks are not tracked here: a `DomainFlows` builder option and an exported-page inventory                                                                                                               | hub `TODO_LIST.md:455-459`, `:423-431`; grep here: zero rows                                                                  |

### 1.5 Hard rules the three repos impose

- Additive only in the v4 train: new options, fields and functions; no behavior
  change for callers that declare nothing.
- New code in new files (`scenario.go` 348 lines, `catalog/v4/eventcatalog/exporter.go` 392).
- `catalog` pin moves only in a coordinated cross-repo change with the hub.
- Hub: no hand-authored content, no adapter for GFL's MDX (GFL bridge freeze, GFL `ROADMAP.md:146-155`).
- ADR-0147: cross-source checks live in the hub, not here.
- New exported symbols need a test that names them (`#check-untested-exports`).
- API surface change means api golden regen in the same edit.

---

## 2. Pareto breakdown

### The 1% that delivers 51%: the emits slice

One edge kind, recorded where the command is registered, exported once, proven
on a real app. Emits edges are most of the causal edges of a typical service
(every command emits one to three events), and they are the keystone: GFL's
rule V5, the hub's causality pages and catdiag24 all wait on them. Five tasks,
about 7 hours, no owner gate.

- `system.RegisterCommand` takes declarations: `system.Emits(...)`, `system.OnStream(...)`.
- `System.CausalEdges()` returns the sorted inventory.
- `catalog.Message.Triggers []Ref` is the render-model field.
- The EventCatalog exporter writes `receives[].triggers[]`.
- `systemcatalog` passes the edges through with no new option.
- `example/taskmanager` declares its emissions; a golden pins the derived export.

### The 4% that delivers 64%: the checks and the honest backlog

Declarations can lie, so two checks make them worth something: boot refuses a
declaration that names an unknown event, and a scenario that emits an undeclared
event fails. Around them: the results type, flow validation, channel steps, the
hygiene rows, the correlation audit, the evidence files, and the re-scoping of
rows that GFL 2.0 already covers. Eight tasks, about 7 hours, no owner gate.

### The 20% that delivers 80%: reactions, GFL, hub, mesh

The reacts edge (gated on OQ27), the two hub asks, the GFL routing rows, and
the hub side (a `trigger_removed` gate class, rendering, a mesh census), then
domains, owners and derived data products (gated on OQ28) and the GFL 2.0
tracking row (gated on Q3). Ten tasks, about 9 hours here; GFL's own port is
about 2 days in its inventory.

### The other 20% (to 100%)

The full five-kind causal graph with D2 output, the declarative timer registry,
and a parked ledger for everything that has a trigger but no date.

---

## 3. Comprehensive plan: medium tasks (30 to 100 min each)

Impact: 5 stars is the keystone. Effort: S at most 30 min, M 30 to 60, L 60 to 100.
Sorted by tier, then impact. Gates name the owner question a task waits on.

| ID  | Task                                                                                                                                                    | Tier  | Min | Impact | Effort | Customer value                                                   | Gate                                |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | ----- | --- | ------ | ------ | ---------------------------------------------------------------- | ----------------------------------- |
| M03 | `system`: `RegisterCommand` accepts `Emits` and `OnStream`; `CommandRegistration` carries them; `System.CausalEdges()`                                  | 1%    | 100 | 5      | L      | every `system.New` app can state what its commands produce       | none                                |
| M04 | `catalog`: `Message.Triggers`, a `WithTriggers` option, validation, exporter `receives[].triggers[]`, goldens, render gate                              | 1%    | 100 | 5      | L      | every EventCatalog page shows what causes what                   | none                                |
| M06 | Pilot: `example/taskmanager` declares its emissions; derived export golden with triggers; README                                                        | 1%    | 90  | 5      | L      | first dogfood of `systemcatalog`, copy-paste shape for consumers | none                                |
| M05 | `systemcatalog`: derive `Triggers` onto command messages; refuse unknown endpoints; doc                                                                 | 1%    | 36  | 5      | M      | derive-only consumers get edges with zero code                   | M03, M04                            |
| M02 | ADR-0171 "causal edges are recorded where the composition root wires them"                                                                              | 1%    | 80  | 4      | L      | the model decision is written down once                          | none                                |
| M08 | `systemscenario`: a command that declares `Emits` is enforced against journal causation                                                                 | 4%    | 72  | 5      | L      | a declaration can no longer drift from behavior                  | M03                                 |
| M07 | Boot gate: declared edge naming an undeclared event is a hard error; command without a declaration is an advisory                                       | 4%    | 50  | 4      | M      | typos caught at composition, like the coeffect gate              | M03                                 |
| M14 | Re-scope the harvested rows: catdiag10 and catdiag24 point at GFL 2.0; catdiag16 to 20 point here; catdiag11; fix the catdiag02 numbers                 | 4%    | 66  | 4      | M      | the backlog stops proposing a second flow language               | none                                |
| M09 | catdiag09 result type `R` recorded and rendered; catdiag04 `catalog.Validate` refuses dangling flow references; `d2/doc.go` states what is not rendered | 4%    | 60  | 4      | M      | query results derivable; flows honest                            | none                                |
| M13 | catdiag02 and catdiag03: evidence files with re-measured numbers; research doc with the GFL and hub convergence                                         | 4%    | 48  | 3      | M      | the diagnosis is citable                                         | none                                |
| M10 | catdiag05: export `FlowStep.Channel`; correct `catalog/v4/AGENTS.md:110-111` and `:122-126`                                                             | 4%    | 45  | 3      | M      | channel steps stop vanishing                                     | none                                |
| M12 | catdiag01: read the 13 `CorrelationID` files; record stamp, propagate or read-back                                                                      | 4%    | 36  | 3      | M      | one open claim settled                                           | none                                |
| M11 | catdiag06, catdiag07, catdiag08: untrack the generated export tree, fix the `Timers` comment, read Errorflow                                            | 4%    | 34  | 2      | M      | hygiene                                                          | none                                |
| M15 | `system`: reaction registration records the event-to-command edge and subscribes the deriver (gated)                                                    | 20%   | 88  | 5      | L      | saga hops become facts                                           | OQ27                                |
| M19 | Hub: `trigger_removed` breaking class in `check-architecture-changes.sh`, both modes, fixtures                                                          | 20%   | 70  | 4      | L      | a deleted reaction is a CI-visible break                         | M06, a hub source carrying triggers |
| M20 | Hub: count, stamp and render `triggers`; verify the `/triggers` routes                                                                                  | 20%   | 66  | 4      | L      | fleet pages show causality                                       | M06, a hub source carrying triggers |
| M22 | Domains and owners: names, `meta set`, curator domain and team in the pilot, vocabulary rule                                                            | 20%   | 72  | 4      | L      | mesh pages fill where a human decides                            | OQ28, owner names                   |
| M23 | `systemcatalog`: derive one data product per query (inputs from folds, owner from the service)                                                          | 20%   | 72  | 4      | L      | data products derive instead of being hand-copied                | OQ28, M09                           |
| M18 | GFL routing rows under P1 and P2: the universe gains edges; new rule "authored edge must be derived"                                                    | 20%   | 30  | 4      | S      | GFL 2.0 checks against code                                      | none                                |
| M24 | GFL 2.0 tracking: Q3 verdict, P1, P2; here only the `WithCurator` compatibility test                                                                    | 20%   | 54  | 3      | M      | 33 GFL flows reach the hub through the normal export             | GFL Q3                              |
| M21 | Hub: mesh census in the wiring-census idiom (domains, owners, data products in the stamp)                                                               | 20%   | 36  | 3      | M      | emptiness becomes a printed number                               | hub owner nod                       |
| M16 | `catalog.DomainFlows(...)` option (hub ask); receipt to the hub row                                                                                     | 20%   | 40  | 3      | S      | a hub ask closes                                                 | none                                |
| M17 | "Exported page inventory" in `catalog/README.md` (hub ask); receipt to the hub row                                                                      | 20%   | 30  | 3      | S      | a hub ask closes                                                 | none                                |
| M01 | Register the ruling pack: D49, ROADMAP pointers under 26 to 28, GFL agenda pointer                                                                      | owner | 30  | 5      | S      | one place to decide                                              | none                                |
| M25 | `CausalEdges()` grows to reacts, projects, schedules; D2 output with typed edges; architecture reference section                                        | other | 65  | 3      | L      | the whole inside map                                             | OQ26, OQ27, M15                     |
| M26 | Declarative timer registry: schedule edges as data; ADR-0171 addendum                                                                                   | other | 58  | 3      | M      | the fifth edge kind                                              | OQ27                                |
| M27 | Parked ledger with triggers (catdiag12, 13, 14, 15, 21, 22, 23; `example/gfl`; hub flow lint)                                                           | other | 30  | 2      | S      | nothing is silently dropped                                      | none                                |

Totals: 27 tasks, 1,558 minutes (about 26 hours) of library-side work, each
task's minutes being the sum of its micro tasks. GFL's port and hub CI cycles
are not counted.

---

## 4. Fine breakdown: tasks of at most 12 minutes each (149 tasks)

`Dep` names the micro task or medium task a step waits on. Go steps run after
`source scripts/go-env.sh`.

### M01: ruling pack registration (5)

| ID    | Task                                                                                                                                                                          | Min | Dep          |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m01.1 | Re-check the last D row number, then add D49 to the TODO_LIST owner sheet: five decisions, options "per recommendation / amend", landing "plan §9, ROADMAP 26 to 28"          | 5   | —            |
| m01.2 | Add one dated line under each of ROADMAP Open Questions 26, 27 and 28: "Plan recommendation (2026-12-09): …"                                                                  | 8   | m01.1        |
| m01.3 | Add a pointer row to GFL's owner agenda (`docs/planning/2026-11-22_owner-decision-agenda.md`, Part 2): this plan supplies derived emits edges (repo: graph-features-language) | 8   | —            |
| m01.4 | Run `docs-gates run .` and `bash scripts/check-readme-links.sh`; confirm no gate turned red that was green before                                                             | 6   | m01.1, m01.2 |
| m01.5 | Owner answers; record each verdict with its date in ROADMAP 26 to 28 and GFL ROADMAP 2 to 4; mark D49 done (owner)                                                            | 3   | m01.1        |

### M02: ADR-0171 (8)

| ID    | Task                                                                                                                                | Min | Dep   |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m02.1 | Run `nix run .#check-adr-numbering`; confirm 0171 is free                                                                           | 5   | —     |
| m02.2 | Re-read ADR-0040 (`:23`, `:38-43`, `:66-73`), ADR-0147, ADR-0154; list the constraints the ADR must honor                           | 12  | —     |
| m02.3 | Write Context: the three-layer model and the §1.4 evidence lines                                                                    | 12  | m02.2 |
| m02.4 | Write Decision with the model table (fact, recorded by, read by, rendered as) and the v4.1 scope (emits only)                       | 12  | m02.3 |
| m02.5 | Write "what this is not": rule registry, inference, flow language; the OQ27 boundary for reactions                                  | 10  | m02.4 |
| m02.6 | Write Consequences: additive in v4, declared means enforced, undeclared means advisory; naming (`Emits`, `OnStream`, `CausalEdges`) | 10  | m02.5 |
| m02.7 | Add the ADR row to `docs/adr/README.md` (title equals H1); status Proposed until OQ26 and OQ27 are answered                         | 8   | m02.6 |
| m02.8 | Run `nix run .#check-adr-numbering` and `nix run .#check-md-go`                                                                     | 11  | m02.7 |

### M03: `system` records emits edges (9)

| ID    | Task                                                                                                                                                                                                     | Min | Dep   |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m03.1 | New file `system/v4/causal_edges.go`: `CausalEdge{Kind, From, To}`, kind constants (`CausalEmits` first), doc comments                                                                                   | 12  | M02   |
| m03.2 | New file `system/v4/register_options.go`: `RegisterCommandOption`, `Emits(types ...event.Type)`, `OnStream(streamType string)`, the option config struct                                                 | 12  | m03.1 |
| m03.3 | Add `opts ...RegisterCommandOption` to `RegisterCommand`; store emits and stream type per command under the lock                                                                                         | 10  | m03.2 |
| m03.4 | If api-stability reports the widened signature as breaking: add `RegisterCommandDecl` and keep `RegisterCommand` as the zero-option forwarder; otherwise skip                                            | 10  | m03.3 |
| m03.5 | Extend `CommandRegistration` with `StreamType` and `Emits` (new file `registrations_causal.go` if `registrations.go` would grow past 300 lines); sorted, defensive copy                                  | 10  | m03.3 |
| m03.6 | `System.CausalEdges()` in `causal_edges.go`: sorted by kind, from, to; deduplicated; returns a copy                                                                                                      | 10  | m03.5 |
| m03.7 | Tests: options recorded, duplicates removed, sort order, returned slice is a copy, zero-option command yields no edge                                                                                    | 12  | m03.6 |
| m03.8 | `cd system && GOWORK=off go test ./... -count=1 -race`                                                                                                                                                   | 12  | m03.7 |
| m03.9 | `cd cmd/api-stability/v4 && GOWORK=off go run . --update` then `go test -run TestEvery .`; `nix run .#check-untested-exports`, `#check-package-surface`; `GT_LINT_MODULES="system" nix run .#lint-scope` | 12  | m03.8 |

### M04: `catalog` model and exporter (9)

| ID    | Task                                                                                                                                                             | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m04.1 | `catalog/v4/types.go`: add `Triggers []Ref` to `Message`; new file `catalog/v4/triggers.go` with `WithTriggers(refs ...Ref) MessageOption`                       | 12  | —     |
| m04.2 | New file `catalog/v4/validate_causal.go`: a trigger that names no message of the catalog is a violation naming both ids; call it from `Validate()`               | 12  | m04.1 |
| m04.3 | Tests for the option and the violation; `cd catalog/v4 && GOWORK=off go test ./... -count=1 -run Trigger`                                                        | 12  | m04.2 |
| m04.4 | `frontmatter_types.go`: `pointer` gains `Triggers []triggerPointer` (`id`, `version`, optional `condition`)                                                      | 10  | m04.1 |
| m04.5 | `frontmatter_render.go` `collectSendsReceives`: fill `Triggers` from each received message's `Triggers` (commands, received events)                              | 12  | m04.4 |
| m04.6 | Exporter test asserting the `triggers:` block in service frontmatter; update goldens                                                                             | 12  | m04.5 |
| m04.7 | `cmd/ec-fixture`: one command with two triggers, so the render gate covers the field                                                                             | 10  | m04.6 |
| m04.8 | Run `nix run .#check-eventcatalog`; if the `^5.9.1` schema rejects `triggers`, record it and plan the coordinated pin move to the hub's line (R2)                | 12  | m04.7 |
| m04.9 | `DeriveProducersConsumers` keeps triggers on the copy (assert); api golden; `GT_LINT_MODULES="catalog" nix run .#lint-scope`; `nix run .#check-untested-exports` | 8   | m04.8 |

### M05: `systemcatalog` passes edges through (3)

| ID    | Task                                                                                                                                                                         | Min | Dep      |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------- |
| m05.1 | `enrich.go`: a command registration with `Emits` layers `catalog.WithTriggers(...)` onto its derived message                                                                 | 12  | M03, M04 |
| m05.2 | Tests: triggers present, absent when nothing is declared, and an unknown endpoint reported through `ErrCatalogValidation` naming service, command and event; doc.go sentence | 12  | m05.1    |
| m05.3 | `cd systemcatalog/v4 && GOWORK=off go test ./... -count=1`; api golden; lint-scope; `#check-untested-exports`                                                                | 12  | m05.2    |

### M06: pilot `example/taskmanager` (8)

| ID    | Task                                                                                                                                                                                    | Min | Dep        |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------- |
| m06.1 | Read `handlers.go:110-177` and the decide functions in `decider.go`; write the per-command list of emittable event types                                                                | 12  | —          |
| m06.2 | Add `system.Emits(...)` and `system.OnStream(...)` to every `RegisterCommand` call                                                                                                      | 12  | m06.1, M03 |
| m06.3 | Table test: boot `NewServer(DefaultConfig(), nil)`, assert `srv.Sys.CausalEdges()` equals the list from m06.1                                                                           | 12  | m06.2      |
| m06.4 | Extract a `Domain(...)` builder from `NewServer` (`setup.go:132`) so the catalog and `systemscenario.System` can boot the same domain                                                   | 12  | m06.3      |
| m06.5 | New test `catalog_derived_test.go`: `systemcatalog.FromDomainConfig` on that builder; assert one trigger set per declared command                                                       | 12  | m06.4, M05 |
| m06.6 | Export the EventCatalog tree in the test; assert `triggers:` blocks; write and pin a golden under `testdata/`                                                                           | 12  | m06.5, M04 |
| m06.7 | README section "The derived catalog and its causal edges" with the command to regenerate the golden                                                                                     | 8   | m06.6      |
| m06.8 | `cd example/taskmanager && GOWORK=off go test ./... -count=1`; `GT_LINT_MODULES="example/taskmanager" nix run .#lint-scope` (or the example lint path if examples are not lint modules) | 10  | m06.7      |

### M07: boot gate (5)

| ID    | Task                                                                                                                                                           | Min | Dep   |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m07.1 | New file `system/v4/causal_gate.go`: a declared emit naming a type outside `DomainConfig.Events` union `Schema` returns an error naming command, event and fix | 12  | M03   |
| m07.2 | Sentinel `ErrDanglingCausalEdge` in the errors file; honor `DisableCoeffectValidation`                                                                         | 8   | m07.1 |
| m07.3 | Advisory `causal.undeclared_command` in `ScreamReport` and slog for a registered command without a declaration                                                 | 10  | m07.1 |
| m07.4 | Tests: typo errors, undeclared command advises, the disable flag silences both                                                                                 | 12  | m07.3 |
| m07.5 | Module tests with `-race`; README paragraph; api golden; lint-scope                                                                                            | 8   | m07.4 |

### M08: `systemscenario` confirms declarations (7)

| ID    | Task                                                                                                                                                    | Min | Dep        |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------- |
| m08.1 | Read `decider/v4/execute_command.go:30-130` and the journal access in `systemscenario`; name the API that returns emitted events with `Causation`       | 12  | M03        |
| m08.2 | State the rule in the CHANGELOG row and the package doc: a command that declares `Emits` is enforced; every journal event caused by it must be declared | 8   | m08.1      |
| m08.3 | New file `systemscenario/v4/causal_check.go`: `AssertDeclaredEmits` on the phase reached through `Phase()`                                              | 12  | m08.2      |
| m08.4 | Failure text: command, undeclared event, the two fixes (declare it, stop emitting it)                                                                   | 8   | m08.3      |
| m08.5 | Tests on a fixture domain: declared and observed passes, undeclared observed fails, zero-ID command is skipped with a note                              | 12  | m08.4      |
| m08.6 | taskmanager `systemscenario_test.go`: call it once per scenario                                                                                         | 10  | m08.5, M06 |
| m08.7 | Module tests with `-race`; api golden; `#check-untested-exports`; lint-scope                                                                            | 10  | m08.6      |

### M09: result type and flow validation (6)

| ID    | Task                                                                                                                                                                                           | Min | Dep          |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m09.1 | `RegisterQuery` records `reflect.TypeFor[R]()`; `QueryRegistration.ResultType`; `QueryRegistrations()` returns it                                                                              | 12  | —            |
| m09.2 | Find where `catalog` renders a query result (`Operation`, `Responses`, the `x-` properties); pick the existing slot, add none                                                                  | 10  | —            |
| m09.3 | `systemcatalog`: derived query message carries the result schema in that slot; test                                                                                                            | 12  | m09.1, m09.2 |
| m09.4 | New file `catalog/v4/validate_flows.go`: `NextStep` and `NextSteps` ids that name no step of the same flow, and step refs that name no resource, are violations; wire into `Validate()`; tests | 12  | —            |
| m09.5 | `catalog/v4/d2/doc.go`: state that flows, ADRs and channels are not rendered                                                                                                                   | 6   | —            |
| m09.6 | Run the mesh-demo export tests and the fixture render (a `Validate` change can turn an existing catalog red); api golden; lint-scope                                                           | 8   | m09.3, m09.4 |

### M10: channel steps (5)

| ID    | Task                                                                                                                  | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m10.1 | Locate where the exporter skips a `FlowStep.Channel` (grep `Channel` under `catalog/v4/eventcatalog`)                 | 8   | —     |
| m10.2 | Emit `channel: {id, version}` for a channel step; unit test; golden                                                   | 12  | m10.1 |
| m10.3 | Correct `catalog/v4/AGENTS.md:110-111` and `:122-126` (the schema has the kind: core 5.14.1 `flow-step-schema.ts:25`) | 8   | m10.2 |
| m10.4 | Run `nix run .#check-eventcatalog` on the pinned core; record the result in the AGENTS note                           | 10  | m10.3 |
| m10.5 | Module tests; api golden if the surface moved; lint-scope                                                             | 7   | m10.4 |

### M11: hygiene (3)

| ID    | Task                                                                                                                                                                                            | Min | Dep |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | --- |
| m11.1 | Untrack `catalog/v4/work/out/catalog-export/` with `git rm -r --cached`, move the files to trash, add `catalog/v4/work/` to `.gitignore`                                                        | 12  | —   |
| m11.2 | Fix `system/v4/config_types.go:32`: drop the false pointer to `timers.go`, keep the true reason                                                                                                 | 10  | —   |
| m11.3 | Read `catalog/v4/eventcatalog/errorflow.go` and `example/mesh-demo/errorflow.json`; append one dated paragraph to the 12-09 report: is Errorflow the failure-path concept a derived flow reuses | 12  | —   |

### M12: correlation audit (4)

| ID    | Task                                                               | Min | Dep   |
| ----- | ------------------------------------------------------------------ | --- | ----- |
| m12.1 | List the 13 production files that mention `CorrelationID`          | 5   | —     |
| m12.2 | Read each; classify stamp, propagate, read back                    | 12  | m12.1 |
| m12.3 | Append the table to the 12-09 report (dated addendum)              | 12  | m12.2 |
| m12.4 | Adjust the catdiag21 ROADMAP row if a read-back API already exists | 7   | m12.3 |

### M13: evidence and research doc (4)

| ID    | Task                                                                                                                                                             | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m13.1 | Re-measure the hub tree (directories and flat `.mdx` files) and the import census; keep the commands                                                             | 12  | —     |
| m13.2 | Write `docs/evidence/2026-12-09_hub-mesh-emptiness.md` and `docs/evidence/2026-12-09_catalog-import-census.md`                                                   | 12  | m13.1 |
| m13.3 | Write `docs/research/2026-12-09_catalog-flows-data-mesh-diagnosis.md`: the three answers, the GFL convergence, the hub numbers, first-hand core 5.14.1 citations | 12  | m13.2 |
| m13.4 | Run `nix run .#check-md-go` over the new files; link the plan from the research doc                                                                              | 12  | m13.3 |

### M14: re-scope the harvested rows (6)

| ID    | Task                                                                                                                                         | Min | Dep            |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------- |
| m14.1 | `docs-gates freshness . --dump-items <12-09 report>`; build the reworded row lines in a scratch file; `--pre-flight` must print SAFE         | 12  | —              |
| m14.2 | catdiag10 row: GFL already exports scenarios as flows; the go-cqrs-lite share is a public step recorder feeding `catalog.Flow`               | 10  | m14.1          |
| m14.3 | catdiag24 ROADMAP row: GFL 2.0 rule V5 designs this; this repo supplies the derived edges                                                    | 8   | m14.1          |
| m14.4 | ROADMAP catdiag16 to catdiag20: add the plan task id each maps to                                                                            | 12  | m14.1          |
| m14.5 | catdiag11: amend M42 (`TODO_LIST.md:167`) and T23 (`:537`) to name the derived causal edges; correct the catdiag02 numbers (2 teams, 1 user) | 12  | m14.1          |
| m14.6 | Land the lines byte-exact; `--land-parity`; `docs-gates run .`                                                                               | 12  | m14.2 to m14.5 |

### M15: reactions (gated on OQ27) (8)

| ID    | Task                                                                                                                                           | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m15.1 | Write the OQ27 input: two API shapes next to the ADR-0040 text, with the recommendation                                                        | 12  | M01   |
| m15.2 | On GO: `system/v4/register_reaction.go`: `RegisterReaction(sys, eventType, deriver, opts...)` and `system.Producing(cmdTypes ...command.Type)` | 12  | OQ27  |
| m15.3 | Subscribe the deriver on `sys.Bus()` the way consumers do (sync, or async per ADR-0154); record the edge under the lock                        | 12  | m15.2 |
| m15.4 | `ReactionRegistration`, `System.ReactionRegistrations()`; `CausalEdges()` returns `CausalReacts` edges                                         | 10  | m15.3 |
| m15.5 | Tests: edge recorded, handler runs, async path still dispatches, an unregistered command type fails the boot gate                              | 12  | m15.4 |
| m15.6 | `systemcatalog`: a received event triggers the commands; test and golden                                                                       | 12  | m15.5 |
| m15.7 | Add one reaction to the `systemscenario` saga fixture domain and assert the edge (no in-repo example wires `deriver`)                          | 12  | m15.6 |
| m15.8 | Module tests with `-race`; api golden; lint-scope; CHANGELOG row; one recipe in the skill references                                           | 6   | m15.7 |

### M16: `DomainFlows` (5)

| ID    | Task                                                                                | Min | Dep   |
| ----- | ----------------------------------------------------------------------------------- | --- | ----- |
| m16.1 | `catalog/v4/domain_config.go`: `DomainFlows(ids ...FlowID) DomainOption`; unit test | 10  | —     |
| m16.2 | `Validate()`: a domain flow id that names no flow is a violation; test              | 10  | m16.1 |
| m16.3 | api golden; `#check-untested-exports`; lint-scope                                   | 8   | m16.2 |
| m16.4 | One line in the skill `references/modules.md` under domains; doc-check              | 6   | m16.3 |
| m16.5 | Receipt note on hub `TODO_LIST.md:455-459` (repo: eventcatalog-hub)                 | 6   | m16.3 |

### M17: exported page inventory (4)

| ID    | Task                                                                                                                                                                                               | Min | Dep   |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m17.1 | List every page kind and sidecar the exporter writes (grep the `writeMDXFile` call sites)                                                                                                          | 10  | —     |
| m17.2 | Write "Exported page inventory" in `catalog/README.md`: primary pages, secondary sidecars such as `domains/<id>/ubiquitous-language.mdx` with `dictionary:` frontmatter and no id, name or version | 12  | m17.1 |
| m17.3 | Run doc-check over the README if it carries code references                                                                                                                                        | 4   | m17.2 |
| m17.4 | Receipt note on hub `TODO_LIST.md:423-431` (repo: eventcatalog-hub)                                                                                                                                | 4   | m17.3 |

### M18: GFL routing rows (4)

| ID    | Task                                                                                                                           | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------ | --- | ----- |
| m18.1 | Re-read GFL `TODO_LIST.md:392-403` (P1, P2)                                                                                    | 6   | —     |
| m18.2 | Add a dated note under P1: the systemcatalog universe gains emits edges (ADR-0171), so V2, V3 and V5 gain a code-side referent | 8   | m18.1 |
| m18.3 | Add a routed row: 2.0 rule "an authored edge must be a derived edge"                                                           | 8   | m18.2 |
| m18.4 | Run `docs-gates run .` in GFL; leave the commit to that repo's daemon                                                          | 8   | m18.3 |

### M19: hub `trigger_removed` (6)

| ID    | Task                                                                                                    | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------- | --- | ----- |
| m19.1 | Read hub `scripts/check-architecture-changes.sh:100-131` and `self_test` (`:297`)                       | 12  | M06   |
| m19.2 | Decide how to diff nested `receives[].triggers` (awk in the gate, or a stdlib python3 helper beside it) | 10  | m19.1 |
| m19.3 | Implement `trigger_removed` in textual and structured modes; header comment                             | 12  | m19.2 |
| m19.4 | Fixtures: a base and head tree where one trigger vanished; both modes                                   | 12  | m19.3 |
| m19.5 | Mutation test: corrupt a fixture, self-test fails, restore, green; `./scripts/verify-gates.sh`          | 12  | m19.4 |
| m19.6 | CHANGELOG row; note which source repos run the gate                                                     | 12  | m19.5 |

### M20: hub renders triggers (6)

| ID    | Task                                                                                                                                                                   | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m20.1 | Confirm a hub source emits `triggers` in its export; otherwise park the task                                                                                           | 6   | M06   |
| m20.2 | `merge.py`: count triggers per source and for the union; union them per service                                                                                        | 12  | m20.1 |
| m20.3 | `scripts/write-stamp.py`: `triggerCount` with its self-test                                                                                                            | 12  | m20.2 |
| m20.4 | `scripts/check-dist-output.sh`: assert the published count equals the stamp                                                                                            | 12  | m20.3 |
| m20.5 | Rehearsal: `sudo bash scripts/ci-dispatch.sh` with `DISPATCH_INPUTS='{"publish":"false"}'`; check the `/triggers/...` route and the message panel on the local preview | 12  | m20.4 |
| m20.6 | CHANGELOG row; the landscape edge kind only if it answers a question the pages cannot                                                                                  | 12  | m20.5 |

### M21: hub mesh census (3)

| ID    | Task                                                                                                                     | Min | Dep           |
| ----- | ------------------------------------------------------------------------------------------------------------------------ | --- | ------------- |
| m21.1 | Stamp keys: `domainCount`, `servicesWithDomain`, `dataProductCount`, `servicesWithOwner`; self-tests in `write-stamp.py` | 12  | hub owner nod |
| m21.2 | One WARN line next to the wiring census when fewer than half the services carry a domain                                 | 12  | m21.1         |
| m21.3 | `./scripts/verify-gates.sh`; CHANGELOG row                                                                               | 12  | m21.2         |

### M22: domains and owners (gated on OQ28) (6)

| ID    | Task                                                                                                          | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m22.1 | Owner names the domains for the catalog sources with an empty one (owner)                                     | 12  | OQ28  |
| m22.2 | `meta set --domain/--subdomain` in this repo and in the sources the owner names (each repo's own push policy) | 12  | m22.1 |
| m22.3 | Pilot: the curator adds one domain, one team and one user; `WithServiceOwners` on the derived service         | 12  | M06   |
| m22.4 | Owner fixes the rule between the project-meta taxonomy and EventCatalog `domains/` ids                        | 12  | m22.1 |
| m22.5 | Hub domain pass 2 (catdiag12) once the names exist (repo: eventcatalog-hub)                                   | 12  | m22.2 |
| m22.6 | Record the rule in ADR-0171 and the hub `DOMAIN_LANGUAGE.md`                                                  | 12  | m22.4 |

### M23: derived data products (gated on OQ28) (6)

| ID    | Task                                                                                                                                                            | Min | Dep          |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m23.1 | Design row: one `catalog.DataProduct` per registered query; input ports are the fold event types; owner is the service owner; opt-in `WithDataProducts()` in v4 | 12  | OQ28, M09    |
| m23.2 | Accessor on `System` for the event types a query's evolution consumes (the `evolutionConsumedTypes` rule, exported)                                             | 12  | m23.1        |
| m23.3 | `systemcatalog/data_products.go`: build the resources; tests                                                                                                    | 12  | m23.2        |
| m23.4 | EventCatalog export of the data products with input and output pointers; golden                                                                                 | 12  | m23.3        |
| m23.5 | Advisory `mesh.unowned_event` at the strength OQ28 picks                                                                                                        | 12  | m23.3        |
| m23.6 | Docs, api golden, lint-scope, CHANGELOG                                                                                                                         | 12  | m23.4, m23.5 |

### M24: GFL 2.0 tracking (gated on Q3) (5)

| ID    | Task                                                                                                                               | Min | Dep        |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------- | --- | ---------- |
| m24.1 | Owner gives the Q3 and Q4 verdicts on the GFL agenda (owner; repo: graph-features-language)                                        | 12  | GFL Q3     |
| m24.2 | GFL P1 and P2 run under GFL's own rows (repo: graph-features-language)                                                             | 12  | m24.1      |
| m24.3 | Here: a compatibility test that a GFL-shaped flow (message-linked steps added through `WithCurator`) passes `Validate` and exports | 12  | m24.2, M09 |
| m24.4 | cqrs-htmx: the hub export includes the GFL flows (repo: cqrs-htmx)                                                                 | 12  | m24.3      |
| m24.5 | Hub: note under the W18 decision that cross-service flows are now edge-checked at the source (repo: eventcatalog-hub)              | 6   | m24.4      |

### M25: full causal graph (gated on OQ26 and OQ27) (6)

| ID    | Task                                                                                                                | Min | Dep       |
| ----- | ------------------------------------------------------------------------------------------------------------------- | --- | --------- |
| m25.1 | Add `CausalProjects` (event to query, from evolutions) to `CausalEdges()`                                           | 12  | M15, OQ26 |
| m25.2 | `systemcatalog`: projects edges ride the derived catalog without EventCatalog `triggers` (a query is not a trigger) | 12  | m25.1     |
| m25.3 | `catalog/d2`: typed, labeled causal edges                                                                           | 12  | m25.1     |
| m25.4 | Architecture reference: one "Causal graph" section                                                                  | 12  | m25.3     |
| m25.5 | Tests and goldens for both renderers                                                                                | 12  | m25.4     |
| m25.6 | Docs, api golden, lint-scope, CHANGELOG                                                                             | 5   | m25.5     |

### M26: timer registry (5)

| ID    | Task                                                                                                                                                  | Min | Dep   |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m26.1 | Design row: a `system.Schedule` registration inside the `Timers` closure that records timer name to command type; nothing is executed from the record | 12  | OQ27  |
| m26.2 | ADR-0171 addendum; fix the `Timers` field comment to point at it                                                                                      | 10  | m26.1 |
| m26.3 | Implement the record and the accessor; `CausalSchedules` edges                                                                                        | 12  | m26.2 |
| m26.4 | Render in D2 and the architecture reference only (EventCatalog has no timer node)                                                                     | 12  | m26.3 |
| m26.5 | Tests, docs, api golden, lint-scope                                                                                                                   | 12  | m26.4 |

### M27: parked ledger (3)

| ID    | Task                                                                                                                                                                                                                 | Min | Dep   |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m27.1 | Write the parked rows in TODO_LIST with their triggers: catdiag21 (runtime flow mining; after M08), catdiag22 (one adjacency list; after M25), catdiag23 (cqrs-gen carrier; after M15), `example/gfl` (after GFL P2) | 12  | —     |
| m27.2 | Cross-repo and blocked rows keep their owners: catdiag12 (hub, after M22), catdiag13 (crush-config), catdiag14 (owner), catdiag15 (foreign session), hub cross-service flow lint (after the W18 revisit)             | 12  | m27.1 |
| m27.3 | Run `docs-gates run .`; confirm the routing gate stays green                                                                                                                                                         | 6   | m27.2 |

---

## 5. Execution graph (mermaid)

```mermaid
flowchart TD
  subgraph OWN["Owner rulings: M01, D49"]
    O26["OQ26 unit of understanding"]
    O27["OQ27 ADR-0040 boundary"]
    O28["OQ28 mesh gate and domain names"]
    OQ3["GFL Q3 and Q4, repo graph-features-language"]
  end
  subgraph T1["1 percent to 51 percent: the emits slice"]
    M02["M02 ADR-0171"]
    M03["M03 system records Emits and OnStream"]
    M04["M04 catalog Message.Triggers and exporter"]
    M05["M05 systemcatalog passes edges"]
    M06["M06 pilot example/taskmanager"]
  end
  subgraph T4["4 percent to 64 percent: checks and honest backlog"]
    M07["M07 boot gate"]
    M08["M08 systemscenario confirms declarations"]
    M09["M09 result type and flow validation"]
    M10["M10 channel steps"]
    M11["M11 hygiene"]
    M12["M12 correlation audit"]
    M13["M13 evidence and research doc"]
    M14["M14 re-scope harvested rows"]
  end
  subgraph T20["20 percent to 80 percent: reactions, GFL, hub, mesh"]
    M15["M15 reactions, gated OQ27"]
    M16["M16 DomainFlows"]
    M17["M17 page inventory"]
    M18["M18 GFL routing rows"]
    M19["M19 hub trigger_removed"]
    M20["M20 hub renders triggers"]
    M21["M21 hub mesh census"]
    M22["M22 domains and owners, gated OQ28"]
    M23["M23 derived data products, gated OQ28"]
    M24["M24 GFL 2.0 tracking, gated Q3"]
  end
  subgraph TR["Other 20 percent to 100 percent"]
    M25["M25 full causal graph and D2"]
    M26["M26 timer registry"]
    M27["M27 parked ledger"]
  end
  M02 --> M03
  M03 --> M07
  M03 --> M08
  M04 --> M05
  M03 --> M05
  M05 --> M06
  M08 --> M06
  M06 --> M19
  M06 --> M20
  M09 --> M14
  M14 --> M27
  M16 --> M18
  M17 --> M18
  O27 --> M15
  M15 --> M25
  O26 --> M25
  M26 --> M25
  O27 --> M26
  O28 --> M22
  O28 --> M23
  M09 --> M23
  M22 --> M21
  OQ3 --> M18
  OQ3 --> M24
  M24 --> M27
```

Reading order for a cold session: the top chain (`M02` to `M06`) needs no owner
answer. Everything that leaves the two left columns waits on D49.

---

## 6. Errata (claims corrected by this plan's research)

| #   | Earlier claim                                          | Correction                                                                                                                                            | Evidence                                                                                      |
| --- | ------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| E1  | 12-09 answer: `systemscenario` has a `Trail` to draw   | The only trail is an internal journal trail; there is no public step list. catdiag10 needs a recorder first                                           | `systemscenario/v4/equivalence.go:17-24`                                                      |
| E2  | 12-09 answer: pilot `example/mesh-demo`                | Its catalogs are hand-built and its `system.New` domain has folds only. The pilot is `example/taskmanager`                                            | `example/mesh-demo/catalog.go`, `gate.go:75-83`                                               |
| E3  | The reacts edge has an in-repo pilot                   | No in-repo example uses `deriver`; taskmanager's reaction is a queue-backed projection. The saga fixture in `systemscenario` is the pilot             | `rg 'deriver\.' example/` (zero); `example/taskmanager/deriver.go:11-30`                      |
| E4  | `systemcatalog` is dogfooded here                      | No in-repo example derives its catalog through it (the "built, never crossed" pattern of the 2026-11-22 library audit). M06 is the first              | `rg -l 'go-cqrs-lite/systemcatalog'` (cqrs-lint rules only)                                   |
| E5  | catdiag05 needs a schema lookup first                  | Settled: `channel` is a step kind and `receives[].triggers` exists in core 5.14.1. Only the `^5.9.1` pin check remains                                | hub `node_modules/@eventcatalog/core`, `flow-step-schema.ts:19-32`, `content.config.ts:73-93` |
| E6  | 12-09 report: the hub has 0 teams and 0 users          | 2 teams and 1 user. The count listed directories only; teams and users are flat `.mdx` files                                                          | hub `teams/`, `users/`; report appendix line 182                                              |
| E7  | 12-09 proposals 2 and catdiag24 are new                | GFL 2.0 (2026-11-13) designed the contract layer and rule V5. They are re-routed, not rebuilt (M14)                                                   | GFL research §07, §08                                                                         |
| E8  | The hub needs a domain push from this repo             | The hub defers domain grouping on its own trigger and 4 of 12 sources carry a domain; the blocker is owner names (M22)                                | hub `ROADMAP.md:435-449`, `TODO_LIST.md:666-674`                                              |
| E9  | `docs-gates` is green                                  | `freshness` is red at planning time from a foreign report (2026-12-09 02-29, 26 unharvested items). Not this plan's work; the foreign session owns it | `docs-gates freshness .` on 2026-12-09                                                        |
| E10 | D12 "zero changes here" is contradicted by GFL's needs | It holds. The edges are this library's own inventory; GFL is one consumer                                                                             | TODO_LIST `:39`; GFL plan `:12`                                                               |
| E11 | All hub asks are tracked here                          | Two are not: `DomainFlows` and the page inventory (M16, M17)                                                                                          | hub `TODO_LIST.md:455-459`, `:423-431`                                                        |

The catdiag02 numbers were corrected in the TODO_LIST row and the report carries a
dated errata note (both in the commit that carries this plan).

---

## 7. Verification protocol (definition of done per task)

Every task that touches Go:

1. Tests for the new behavior run green with `-race` in its own module
   (`cd <module> && GOWORK=off go test ./... -count=1`).
2. The api golden is regenerated in the same edit
   (`cd cmd/api-stability/v4 && GOWORK=off go run . --update`), and
   `go test -run TestEvery .` passes. `system`, `systemcatalog` and `catalog`
   have no core/v5 mirror, so no lockstep row is owed.
3. `nix run .#check-untested-exports` and `nix run .#check-package-surface` stay
   green; `nix run .#check-file-size` stays green (new code in new files).
4. `GT_LINT_MODULES="<changed modules>" nix run .#lint-scope` is green.
5. A CHANGELOG `[Unreleased]` row cites the new `pkg.Symbol`
   (`bash scripts/check-changelog-symbols.sh`).
6. Skill references updated when a consumer-facing symbol lands, then
   `cd cmd/doc-check/v4 && GOWORK=off go run . ../../../SKILL.md ../../../.agents/skills/go-cqrs-lite/references/*.md ../../../AGENTS.md`.
7. Hand-commit at the phase boundary with a real message (owner ruling
   2026-11-03); intra-phase edits ride the daemon.

Tasks that touch docs: `docs-gates run .` shows no gate red that was green
before; `bash scripts/check-readme-links.sh` passes; `nix run .#check-md-go`
passes for any new doc.

Tasks marked `repo:` run that repo's own gates and follow that repo's commit
policy (hub: pushes are deliberate and sequenced behind `ci-log.sh --list`;
GFL: daemon commits).

Wave gate after M03 to M06: `nix run .#verify-serial` once, on a quiet machine.

---

## 8. Risks

| #  | Risk                                                                        | Handling                                                                                                                                        |
| -- | --------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| R1 | OQ27 is answered "no"                                                       | Reactions stay out (M15, M26); the emits slice and every hub and GFL gain survive; GFL authors reacts edges only, as today                      |
| R2 | The pinned core `^5.9.1` rejects `triggers`                                 | Move the pin in a coordinated change with the hub (already on `^5.14.1`), per the hub guardrail; m04.8 detects it                               |
| R3 | The hub owner declines triggers in the edge index                           | M20 stops after the render check; W18 stands                                                                                                    |
| R4 | `Validate()` refusing dangling flow refs turns an existing catalog red      | m09.6 runs the mesh-demo exports and the fixture first; if a real source breaks, ship it as `ValidateFlows()` and join it to `Validate()` at v5 |
| R5 | The widened `RegisterCommand` signature reads as breaking                   | m03.4 adds `RegisterCommandDecl` and keeps the old function as a forwarder                                                                      |
| R6 | Converting `example/mesh-demo` to `systemcatalog` would break the hub build | Not planned. Its 258-line merge test and two hub sources depend on the hand-built tree                                                          |
| R7 | A parallel session edits the same TODO_LIST rows                            | Re-View before each edit; D49 number re-checked at m01.1                                                                                        |
| R8 | The pre-push hook regenerates artifacts                                     | Read its output; commit only what the plan owns; never restore foreign changes                                                                  |
| R9 | The freshness gate stays red from the foreign report                        | Report it; do not harvest another session's items                                                                                               |

---

## 9. Owner ruling pack (D49)

Each row: the question, the options, the recommendation, what unlocks.

| # | Question                                 | Options                                           | Recommendation                                                                                                                                                                                                  | Unlocks        |
| - | ---------------------------------------- | ------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------- |
| 1 | OQ26: unit of understanding              | inside one app; the deployables; both             | Both, with fixed jobs: derive inside each app, read across apps in the hub. No choice is needed once edges exist                                                                                                | M25            |
| 2 | OQ27: ADR-0040 boundary                  | a typed reaction is a rule registry; it is not    | It is not, when nothing is executed from the record: the deriver stays a function on the bus and the record only names its event and command types. Name it so the truth shows (`RegisterReaction`, not `Rule`) | M15, M26, M25  |
| 3 | OQ28: mesh gate strength                 | hard boot error; advisory; hub only               | Advisory at boot and in the hub census, hard only where a declaration exists (declared means enforced). One decision per class, never a blanket error                                                           | M22, M23       |
| 4 | OQ28: who names domains                  | owner in one sitting; agent proposes, owner signs | Agent proposes from the rubric, owner signs; the rubric already requires owner sign-off for a new business domain (`project-meta/docs/TAGGING_RUBRIC.md:100`)                                                   | M22, catdiag12 |
| 5 | GFL Q3 and Q4 (GFL agenda of 2026-11-22) | shore v1; pivot to 2.0                            | Pivot, after M03 to M06 land: the 2.0 checks multiply once the universe carries edges; GFL's own evidence found no negative signal                                                                              | M18, M24       |

The ungated work (M02 to M14, M16, M17) proceeds under these recommendations
without waiting; nothing gated starts before the answer is recorded (m01.5).

---

## 10. Plan revision log

| Date             | Change                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| ---------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-09 13:10 | v1: planned after the three-repo answer; 27 medium tasks, 149 micro tasks; errata E1 to E11; D49 added                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| 2026-12-09 21:20 | v2: execution session. (1) The boot gate runs at REGISTRATION, not only in `planDomainProjections`: consumers register commands after `system.New`, so `RegisterCommand` records the declaration first and then checks it, and `New` re-checks after the `Commands` closure because that closure cannot return the error. (2) The gate is silent while no event universe is declared. (3) `Emits()` with no argument counts as declared (emits nothing). (4) R2 is closed: the pinned core `^5.9.1` builds `triggers` and the `channel` step (`nix run .#check-eventcatalog`, 130 pages, linter clean). (5) R5 is closed: the api golden shows 9 additions and no removal for the widened `RegisterCommand`, so no `RegisterCommandDecl`. (6) `catalog` `copyMessage` dropped `Triggers` on `Build`; fixed and pinned by a test. (7) `systemcatalog` keeps its pre-tag `replace` to `system/v4`; `systemscenario` gained the same replace for `CommandRegistration.Emits` (stripped at the tag wave). (8) The package-surface ratchet was re-pinned for `catalog/v4` (260 symbols, 33 files) and `system/v4` (246, 56): the new symbols belong to those packages. (9) M06 waits: `example/taskmanager` must build standalone. |
