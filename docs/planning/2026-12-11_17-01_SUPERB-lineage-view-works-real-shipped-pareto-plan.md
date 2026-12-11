# SUPERB — The Lineage View Works, Is Real and Is Shipped (2026-12-11 17:01 CET)

> **STATUS: PLAN, not executed.** Nothing in §3 or §4 has been built.
> **Planned at** `HEAD=83f26f45b` (master). A concurrent session has the lean and
> keycodec plan in flight and reformatted the prototype's stylesheet
> (`047802190`, 15:42); neither is this plan's.
> **Commission:** owner order of 2026-12-11 (Pareto 1, 4, 20; medium tasks of 30
> to 100 minutes; micro tasks of at most 12 minutes; plan file with an
> execution graph; commit; push).
> **Sources:** the status report
> `docs/status/2026-12-11_05-05_object-centric-lineage-view-prototype-filed-static-render-verified-interactions-untested-original-sketch-lost.md`
> (the 42 tasks and the items of its sections b to e that this plan covers);
> `docs/design/object-centric-app/` (11 files); TODO_LIST rows D49, ce16, ce17
> and ce19; ADR-0171; three research reports written for this plan (docserver
> routes and tests, lineage state in `system` and `systemcatalog`, the Celonis
> reference); the code lines in §1.4.
> **Owner queue:** TODO_LIST owner decision sheet **D52**, added when M25 runs
> (D51 is taken by the lean plan of 2026-12-11 16:22). Rows D49 a to d stay
> where they are.
> **Method:** pareto-planning skill. Step 0 done 15:35 to 17:00: one commit
> touched the prototype since the status report (`047802190`, stylesheet only);
> the status report is still unharvested (`docs-gates freshness` reported 19
> open section f items); CHANGELOG `[Unreleased]` carries no lineage row.
> Corrections in §6.

---

## 0. The one-line thesis

The lineage view renders but cannot trace, and has never seen a real catalog.
Make the trace work and prove it in a browser, derive read-model lineage from
what the composition root already computes, and serve the page where the docs
already live: 19 percent of this plan's minutes buy four fifths of the result,
and nothing is claimed that was not run.

---

## 1. Context

### 1.1 The outcome

A service's documentation server shows one page, `Lineage`, that answers "which
commands and events change what this query returns?" for the service's own
catalog, grouped by business domain. Every handler on that page is proven in a
real browser by a check that lives in the repository. The lineage comes from
the running system's registrations, not from a hand-written sample.

### 1.2 What "the result" means here

Decision value, not feature count: an owner opens the page of a real service,
follows a query back to its commands, and trusts what the page says. 100
percent is every item of the status report done, or closed in §10 with the
reason written down.

### 1.3 What this plan is and is not

Is: truth first (the trace works, every page seen), then the data (read-model
lineage in derived catalogs), then the home (a docserver page), then the tail.

Is not: a new Go module, a browser-test dependency, a second copy of the view
code, a change to what a consumer gets without asking for it, a history
rewrite, a claim that rests on reading code instead of running it.

### 1.4 Verified current state (read and run 2026-12-11)

The prototype, `docs/design/object-centric-app/`:

| Fact                                                                                                                                                        | Evidence                                                                                                         |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Hover and focus tracing throws on every node: `TypeError: Lineage.highlight is not a function`                                                              | run in headless Chrome 149 over the DevTools protocol, 07:23 to 08:10; `index.html:662` and `:673` at that build |
| Cause: the two helpers exist and are not returned                                                                                                           | `src/core.js:206` (`related`), `:213` (`highlight`), `:419` returns neither; used at `src/app.js:43,57,58,68`    |
| Node click navigation, route rendering, table filter (2 of 24), search (`passkey`, 4 results) and the theme toggle work                                     | same run; `#/query/task.get`, `#/command/task.assign`, `#/signals`, `#/domain/tasks`                             |
| The contents links on "Worth a look" open the not-found page (confirmed by a real click)                                                                    | `src/core.js:395` emits `#s-<id>`; `src/app.js:110` renders on every `hashchange`                                |
| Only the first service of a catalog is read                                                                                                                 | `src/core.js:9` `catalog.services[0]`                                                                            |
| A rebuild rewrites `index.html`: SVG ids come from `Math.random()`                                                                                          | `src/core.js:165`                                                                                                |
| `index.html` is stale against its sources today: it embeds the stylesheet as it was before the reformat                                                     | `rg -c ':root\{color-scheme:light' index.html` prints 1; `src/styles.css` at `HEAD` is 759 lines (`047802190`)   |
| The documented regenerate command fails (`go run` takes `.go` files)                                                                                        | `README.md:54`; run 05:15, output in the status report                                                           |
| Graph nodes are tab stops without a role (77 on the overview by the status report's count); focus tracing has no reset; every navigation scrolls to the top | `src/core.js:183`; `src/app.js:68`; `src/app.js:28`                                                              |
| The sample: 1 service, 5 domains, 11 entities, 11 data products, 33 commands, 33 events, 24 queries                                                         | `jq` over `sample-catalog.json`; the view adds an "ungrouped" group                                              |
| In the sample a data product is the object: `inputs` are event ids, `outputs` are query ids                                                                 | `sample-catalog.json` `.dataProducts[0]`: 4 inputs, 1 output                                                     |
| The build takes a catalog path as its first argument and writes one file                                                                                    | `build.mjs:8`, `:22`                                                                                             |

The library, which is where real lineage has to come from:

| Fact                                                                                                                                                  | Evidence                                                                                                                       |
| ----------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| `system.New` computes, per projection, which event types it consumes, and drops the map after the coeffect gate                                       | `system/v4/projection_builder.go:79-82` (`consumed map[event.Type][]string`), `:102-105`; `plan_domain.go:28-49`               |
| The map carries projection names only; the result type sits on an unexported field                                                                    | `projection_builder.go:36-40` `ProjectionSpec{name, resultType, build}`                                                        |
| `Lookup` and `QuerySet` carry a result type; `Count` carries `map[string]int64`                                                                       | `system/v4/query_constructors.go:74`, `:198`, `:305`                                                                           |
| An evolution is keyed by result type and carries its name, key field and fold samples                                                                 | `system/v4/evolutions.go:27-35`, `:90` `Evolve[R](name, ...)`                                                                  |
| Typed query registrations record their result type, which is the join key between a query and a read model                                            | `system/v4/register.go:161-168` (`RegisterQuery[Q, R]`); `registrations.go:30-34` `QueryRegistration.ResultType`               |
| Untyped registrations record no result type                                                                                                           | `example/taskmanager/setup.go:142` `RegisterQuery(sys, "api_list_tasks", ...)`                                                 |
| The examples join cleanly: a typed query over the same type the projection serves                                                                     | `example/standard-topology/app.go:53` with `domain.go:59`; `example/goal-shaped-app/cqrs_gen.go:126,149` with `app.go:103-104` |
| No accessor on `*System` exposes projections, read models or folds                                                                                    | all exported methods on `*System` listed; `registrations.go`, `introspection.go`, `introspection_extended.go`                  |
| `Snapshot` is in-memory, never fails, and returns engines, buses, dispatchers and the projection host only                                            | `system/v4/introspection.go:17-22`, `:85-136`                                                                                  |
| `CausalEdges()` has one kind, `emits`, and is not called by `systemcatalog`                                                                           | `system/v4/causal_edges.go:19`, `:23-44`; `systemcatalog/v4/causal.go:12-36` reads `CommandRegistration.Emits`                 |
| `systemcatalog` derives one service, its messages, query result schemas and data stores; domains, entities and data products come only from a curator | `systemcatalog/v4/derive.go:91-133`; `rg "DataProduct\|AddEntity\|AddDataProduct" systemcatalog/` has no match                 |
| Nothing outside tests and `cmd/cqrs-lint` calls `FromSystem` or `FromDomainConfig`                                                                    | `derive.go:32`, `:60`; callers searched repo-wide                                                                              |
| The catalog types the derivation needs exist and validate lightly                                                                                     | `catalog/v4/types_resources.go:23-48`, `:90-95`; `types_helpers.go:82-85` `Ref{ID, Version}`; `validate.go:286-323`            |
| Schema from a runtime type is one call                                                                                                                | `systemcatalog/v4/derive.go:175` `schemaForType`; `catalog/v4/schema.go:13` `SchemaFromReflect`                                |
| Only the design sample contains `dataProducts`; the two hand-built fixture catalogs have empty entities                                               | `example/mesh-demo/catalog.go:33,173`; `catalog/v4/cmd/ec-fixture/main.go:180,194,218`                                         |

The documentation server, which is where the page has to live:

| Fact                                                                                                  | Evidence                                                                                           |
| ----------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `/docs/catalog.json` serves the provider's whole catalog, ETagged                                     | `catalog/v4/docserver/docserver.go:313`; `serve.go:120-131`; `builders.go:80-83`                   |
| Scripts need a nonce; a same-origin external script and stylesheet need none                          | `csp.go:50-66`: `script-src 'self' 'nonce-...'`; `style-src 'self' 'unsafe-inline'`                |
| The CSP header exists only when `EnableCSP` is set                                                    | `docserver.go:76-80`                                                                               |
| Everything under `docserver/static/` is embedded and served at `<prefix>/static/`                     | `embed.go:7` `//go:embed static/*`; `docserver.go:336-339`                                         |
| The navigation has five links; one test pins their texts and byte goldens pin the pages               | `theme.go:104-112`; `pages.go:120-164`; `theming_test.go:195-206`; `theming_golden_test.go`        |
| The browser check launches Chromium with `--dump-dom` and visits five pages                           | `csp_browser_test.go:22`, `:47-83`, `:161-197`; `flake.nix:1640-1644`                              |
| Node is already a flake input for one check; built assets are committed with a source and a build app | `flake.nix:1624-1626` (`check-eventcatalog`); `static/BUNDLES.md`; `nix run .#build-docserver-css` |
| The docs theme is class-based (`.dark`); the prototype's is attribute-based (`data-theme`)            | `static/docs-ui.src.css:21`; `src/styles.css` `:root` and `[data-theme="dark"]`                    |
| No command writes a catalog to a JSON file                                                            | searched `cmd/`, `catalog/v4/docserver`, `cqrs-gen`                                                |

The host:

| Fact                                                                                     | Evidence                                                                                                           |
| ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `/tmp` is swept every four hours: entries untouched for more than four hours are removed | `systemctl cat tmp-cleanup.timer` (`OnUnitActiveSec=4h`); runs at 21:08, 01:13, 05:17, 09:19, 13:21 in the journal |
| The sweep removed the original sketch and this plan's probe scripts                      | sketch listed at 00:52, gone at 03:15 (01:13 run); probes written 07:30 to 08:10, gone by 15:35 (13:21 run)        |
| The machine is loaded: load average 119, 154, 198 at 16:13                               | `uptime`                                                                                                           |

The Celonis reference, fetched for this plan (archived snapshots; the live docs sit behind a login):

| Fact                                                                                                                  | Source                                                                   |
| --------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| Marketplace headline "Transform Your Operations with Celonis Object-centric Apps"; the page is a store listing        | marketplace.celonis.com, app type object-centric-apps                    |
| A View is composed from components: KPI card, KPI list, tables, charts, filters, button, attribute list, comments     | docs.celonis.com "available-studio-view-components", snapshot 2024-11-02 |
| "Records are derived from tables in a Data Model, but have an additional layer of abstraction."                       | docs.celonis.com "knowledge-model---records", snapshot 2025-01-21        |
| A Profile View "might look like a pop-up or slide-in window" and "always opens from the right"                        | docs.celonis.com "profile-view", snapshot 2023-11-29                     |
| Not confirmed by any fetched source: a records screen, an event timeline on the profile, "related records", a sidebar | the report's UNCONFIRMED list; M14 writes them down as unconfirmed       |

The constraints that shape every task:

| Constraint                               | Now                    | Limit                   | Consequence                                                                                |
| ---------------------------------------- | ---------------------- | ----------------------- | ------------------------------------------------------------------------------------------ |
| `system/v4` exported symbols             | 246                    | 246                     | one exported type at most, and only with a re-pinned baseline (D52 c)                      |
| `system/v4` production files             | 57                     | 56 (baselined)          | no new file in `system/v4`; the gate is red at `HEAD` for a growth that is not this plan's |
| `systemcatalog/v4` symbols and files     | 19 and 7               | 150 and 40              | room for one option and one file                                                           |
| `catalog/v4/docserver` symbols and files | 38 and 21              | 150 and 40              | room for the page, its handler and its test                                                |
| `catalog/v4/docserver/docserver.go`      | 340 lines              | 350                     | one route line there; the handler goes into its own file                                   |
| `metaengine/v4` symbols and files        | 876 and 182            | 861 and 181 (baselined) | red at `HEAD`, not this plan's; untouched                                                  |
| `scripts/package-surface-baseline.txt`   | `system/v4` 246 and 56 | shrink only             | a re-pin is one reviewed line in the same commit as the symbol                             |

Sources: `scripts/check-package-surface.sh` (verdict and `--tsv`, 16:20),
`scripts/package-surface-baseline.txt:10`, `wc -l`.

### 1.5 Hard rules the repo imposes

- An exported-symbol change regenerates the api golden in the same edit
  (`cd cmd/api-stability/v4 && GOWORK=off go run . --update`); fields of an
  exported struct are not symbols.
- A new exported symbol must be named by a test (`#check-untested-exports`) and
  cited in the CHANGELOG `[Unreleased]` section
  (`bash scripts/check-changelog-symbols.sh`).
- A baselined package may only shrink: growth fails `#check-package-surface`
  until the baseline is re-pinned with a written reason.
- Tests use fixtures, never `t.Skip`, never a sleep (`#check-test-skips`,
  `#check-test-sleeps`); the browser test follows the existing `CQRS_BROWSER`
  convention.
- Docserver scripts are external files or carry the per-request nonce; the
  five navigation links are pinned by a test and by byte goldens.
- `docs-gates freshness` refuses a harvest whose wording collides with older
  reports: land rows byte-exact, then run `--land-parity`.
- `cmd/doc-check` fails on any warning; a new fence in `references/recipes.md`
  needs a catalog entry and compiles (`TestRecipes`).
- Every gate green today stays green: file size, package surface, untested
  exports, coverage, duplication, test runtime, erraudit, md-go, doc-check.
- `/tmp` is not a workspace. Outputs go under `build/` (gitignored) or into the
  tree, and anything worth keeping is committed in the same step.

### 1.6 Design decisions (so nothing gets worse)

| #   | Decision                                                                                                                                                                 | Why                                                                                                                       |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------- |
| D1  | The read-model inventory is a field on the existing `Topology` (`ReadModels`), filled by the existing `Snapshot`: one new exported type, no new method                   | `system/v4` has no symbol room; the topology already claims "engines, projections, wiring"                                |
| D2  | Data products are opt-in: `systemcatalog.WithDataProducts()`                                                                                                             | nothing changes for a consumer who does not ask, under every answer to D49 c                                              |
| D3  | One data product per read model (the evolution's result type); its Lookup and QuerySet are access paths; a query is an output when its result type is `R`, `*R` or `[]R` | the viewer's object grain (11 data products carry 24 queries in the sample); the join uses a recorded type, never a guess |
| D4  | Three cases are listed, never guessed: an untyped query (no result type), a counter (no typed query over `map[string]int64`), a `RawQuery` passthrough (no result type)  | a wrong lineage line is worse than a visible gap                                                                          |
| D5  | Domains are not derived in this plan                                                                                                                                     | who names the domains is D49 c; the view's "ungrouped" group says so until then                                           |
| D6  | One source, two outputs: `build.mjs` emits the standalone `index.html` (sample embedded) and the docserver assets `lineage.js` and `lineage.css` (no data)               | no second copy of the view code to drift                                                                                  |
| D7  | The shipped page fetches `<prefix>/catalog.json`; no catalog is embedded in an asset                                                                                     | the page shows the service's catalog, not a build-time snapshot                                                           |
| D8  | The page loads one external same-origin script and one stylesheet; the CSP is not touched                                                                                | `script-src 'self'` already allows it; no nonce plumbing                                                                  |
| D9  | The `Lineage` link is on by default; `Config.NavLinks` removes it                                                                                                        | a page nobody can find is a design file; the removal is one line                                                          |
| D10 | Browser checks use a zero-dependency driver in the repository (Node and its built-in `WebSocket`); the Go test reuses `renderWithBrowser` and a `?selftest=1` mode       | no Playwright, no new module; the check runs where the gates already run                                                  |
| D11 | Real input events (`Input.dispatchMouseEvent`, `Input.dispatchKeyEvent`) in the driver; synthetic events only inside the page's self-test                                | a handler that only answers a synthetic event is not proven                                                               |
| D12 | The build is deterministic (a counter for SVG ids) and a freshness check proves committed outputs equal their sources                                                    | `index.html` is stale today; the gate makes that impossible to miss                                                       |
| D13 | Fixed counts are not pinned anywhere (`check.mjs` compares against the JSON)                                                                                             | after M06 the build reads real catalogs whose counts differ (E6)                                                          |
| D14 | The count probe, the label invariant and the screenshots are written under `build/`; nothing is generated inside the tracked tree except the committed outputs           | the auto-commit daemon commits within minutes                                                                             |
| D15 | Each finished task is hand-committed naming this plan's paths only                                                                                                       | the daemon otherwise absorbs half of a task into an anonymous commit                                                      |

---

## 2. Pareto breakdown

Percentages are shares of the plan's 1,554 minutes. "Result" is §1.2.

### The 1% that delivers 51%: the trace works

One task, 36 minutes (2.3 percent): return the two helpers the page already
calls, write a browser driver that stays in the repository, and prove hover,
focus and edge tracing with real input. Today the page answers its question
for nobody: every trace throws. After this task the original request ("which
commands and events affect which queries") is answered on the sample, and the
driver is the instrument for every later claim.

### The 4% that delivers 64%: every handler is proven

One task more, 36 minutes (72 in total, 4.6 percent): click, Enter, Back,
filter, search, theme, phone menu and skip control are driven with real input
and every failure becomes a row. "Rendered, not used" ends here.

### The 20% that delivers 80%: honest, real

M03 to M06, 300 minutes (19.3 percent). The build becomes reproducible and
stops dropping the second service of a catalog. The composition root exposes
the read-model lineage it already computes, `systemcatalog` turns it into one
data product per read model, and the view renders a catalog that came out of a
booted system instead of its own sample. The view is then true and real.

### The next 15%: shipped, gated, tested, seen

M07 to M11, 288 minutes (18.5 percent; 588 in total, 37.8 percent). The page
lives at `/docs/lineage` of every service's documentation server, a browser
test and an asset check keep it honest, the pure functions have unit tests,
every one of the 114 routes has been looked at, and the defects known from
reading are closed.

### The other part, to 100%

The tail: 780 minutes (50.2 percent) for the last 8 percent: inventory and
memory, accessibility, the sourced Celonis delta, findings, reaction outcomes,
mobile, fonts, the code split, scale, extras, exports, the skill recipe and
the final close-out. The owner pack is 30 minutes (1.9 percent). Two tasks wait
on D49 (156 minutes, 10.0 percent). Stop after the "next 15 percent" unless a
trigger in §10 fires or the owner picks a tail task.

---

## 3. Comprehensive plan: medium tasks (30 to 100 min each)

Impact: 5 stars is the keystone. Effort: S at most 30 min, M 31 to 60, L 61 to
100. Sorted by tier, then impact; tier order is 1%, 4%, 20%, next, tail, owner,
gated. A task's minutes are the sum of its micro tasks in §4.

| ID  | Task                                                                                                              | Tier  | Min | Impact | Effort | Customer value                                                                                     | Gate                                     |
| --- | ----------------------------------------------------------------------------------------------------------------- | ----- | --- | ------ | ------ | -------------------------------------------------------------------------------------------------- | ---------------------------------------- |
| M01 | Lineage tracing works and is proven in a real browser; the browser driver stays in the repository                 | 1%    | 36  | 5      | M      | the view answers its question again: hover, focus and edge trace the path and the caption names it | none                                     |
| M02 | Every other handler is driven with real input and fixed                                                           | 4%    | 36  | 5      | M      | click, Enter, Back, filter, search, theme, phone menu and skip are verified, not assumed           | M01                                      |
| M04 | `system`: the read-model inventory on `Topology` (`ReadModelTopology`)                                            | 20%   | 60  | 5      | M      | a booted system can say which events feed which read model and which queries read it               | D52 c per recommendation                 |
| M05 | `systemcatalog`: `WithDataProducts()` derives one data product and one entity per read model                      | 20%   | 72  | 5      | L      | derived catalogs carry lineage instead of a consumer hand-copying it                               | M04; D49 c per recommendation (opt-in)   |
| M03 | Honest build: deterministic ids, staleness check, every service, label invariant, repaired regenerate instruction | 20%   | 48  | 4      | M      | a rebuild changes nothing; a second service is no longer dropped silently                          | none                                     |
| M06 | Real proof: the derived catalog rendered, two example apps derived                                                | 20%   | 48  | 4      | M      | the view has seen something other than its own sample                                              | M03, M05                                 |
| M07 | Shipped home: `/docs/lineage` on live catalog data, external assets, navigation link                              | next  | 84  | 5      | L      | every service's docs server can show it; nothing to install                                        | M03, M05; D52 a and b per recommendation |
| M08 | Gates for the shipped page: self-test mode, browser test row, asset freshness, flake apps                         | next  | 60  | 4      | M      | a broken handler or a stale asset fails a gate instead of a reader                                 | M07                                      |
| M09 | Unit tests for the pure functions and the empty states (`node:test`)                                              | next  | 60  | 4      | M      | empty, two-service, dangling and cyclic catalogs are covered before a reader meets them            | M03                                      |
| M11 | Small fixes: contents links, focus reset, scroll on Back, dark hover, crossing cue, domain order                  | next  | 48  | 3      | M      | the defects known from reading are closed and photographed                                         | M02, M10                                 |
| M10 | Every page viewed once: one screenshot per route, opened one by one                                               | next  | 36  | 3      | M      | the pages nobody has looked at are looked at                                                       | M01                                      |
| M12 | Docs close-out of the first wave: FEATURES, CHANGELOG, AGENTS.md note, harvest, status annotations                | tail  | 60  | 4      | M      | the inventory stops lying; the next session starts from facts                                      | M07                                      |
| M13 | Accessibility pass on the graph and the controls                                                                  | tail  | 60  | 4      | M      | keyboard and screen-reader users get the same trace                                                | M11                                      |
| M14 | Celonis delta with sources; record-level note; sketch-loss annotation                                             | tail  | 36  | 3      | M      | "like a Celonis app" becomes a sourced list of what matches and what does not                      | none                                     |
| M15 | Findings: root-cause groups, ranking, five new finding types                                                      | tail  | 72  | 3      | L      | 21 rows become a few causes, and more questions for the owners                                     | M09                                      |
| M16 | Reaction outcomes on the graphs; second-order paths on the query page                                             | tail  | 84  | 3      | L      | a reaction is followed to the object it feeds                                                      | M09                                      |
| M17 | Mobile: fit-to-width graphs, five-column tables, the phone menu as a disclosure                                   | tail  | 60  | 3      | M      | readable at 390 px without sideways scrolling                                                      | M10                                      |
| M18 | Fonts: vendor locally or drop to the system stack, with one measurement                                           | tail  | 48  | 3      | M      | labels fit offline                                                                                 | M10                                      |
| M19 | Split `core.js` into modules; a scoped JavaScript formatter in the build                                          | tail  | 72  | 3      | L      | reviewable code, one way to format                                                                 | M11, M15, M16                            |
| M20 | Scale probe: 300 commands, 300 events, 60 objects; collapse per domain if needed                                  | tail  | 48  | 3      | M      | the overview survives a large service                                                              | M06                                      |
| M21 | Skill recipe and FAQ entry for deriving and serving lineage                                                       | tail  | 36  | 3      | M      | the next agent derives lineage instead of re-deriving the design                                   | M07                                      |
| M22 | Final close-out: the gate list, `verify-chain`, TODO rows, plan annotations, status report                        | tail  | 72  | 3      | L      | nothing lands red                                                                                  | everything before it                     |
| M23 | Extras: per-domain and per-object KPI strip; print stylesheet                                                     | tail  | 48  | 2      | M      | a domain page starts with its numbers; a view prints on one page                                   | M11                                      |
| M24 | Exports and fallbacks: SVG per graph, path table export, an index without JavaScript                              | tail  | 84  | 2      | L      | slides and reviews get the graph; a reader without JavaScript gets the pages                       | M10, M14                                 |
| M25 | Owner ruling pack D52 and the D49 rows this plan needs                                                            | owner | 30  | 5      | S      | five open decisions in one place                                                                   | none                                     |
| M26 | ce19: `CausalEdges()` grows to projects and reacts; ADR-0171 addendum; typed D2 edges                             | gated | 84  | 3      | L      | the inside map is complete                                                                         | D49 a and b                              |
| M27 | ce16: domains and owners in derived catalogs, and in the view's groups                                            | gated | 72  | 3      | L      | the groups come from the owner, not from "ungrouped"                                               | D49 c and d                              |

Totals: 27 tasks, 1,554 minutes (about 25.9 hours) of active work. Waiting
for a quiet machine or an owner answer is not counted.

---

## 4. Fine breakdown: tasks of at most 12 minutes each (132 tasks)

`Dep` names the micro task a step waits on; a medium task waits on the tasks
named in §3. Go steps run after `source scripts/go-env.sh`. Every task that
changes the view ends with `node build.mjs && node check.mjs` in the prototype
directory; that run is part of the step and not listed again.

### M01: lineage tracing works and is proven (4)

| ID    | Task                                                                                                                                                                                                                                                                                                                                 | Min | Dep          |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ------------ |
| m01.1 | `src/core.js:419`: add `related` and `highlight` to the returned object; rebuild; confirm the export line in `index.html` names both; commit                                                                                                                                                                                         | 6   | —            |
| m01.2 | Write `tools/browser.mjs`: launches the browser named by `CHROME` (or found on `PATH`) with `--remote-debugging-port=0`, reads `DevToolsActivePort`, connects over Node's built-in `WebSocket`, evaluates, sends real mouse and key input, collects exceptions; closes the browser and removes its profile directory in the same run | 12  | —            |
| m01.3 | Trace checks on `#/query/task.get`: mouse onto the focal node gives dimmed nodes (`.node.off` above zero) and a caption that starts with the node id; mouse out gives zero and the default caption; focus gives the same as hover; an edge hit area gives a caption of the form `<from> feeds <to>.`; zero exceptions                | 12  | m01.1, m01.2 |
| m01.4 | README: a "Verified interactions" table (date, browser version, one row per check, pass or fail); the driver and the table are committed together                                                                                                                                                                                    | 6   | m01.3        |

### M02: every other handler is driven (3)

| ID    | Task                                                                                                                                                                                                                                                                            | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m02.1 | Navigation: a sidebar link click changes the hash and the `h1`; a node click opens `#/command/task.assign`; Enter and Space on a focused node do the same; `history.back()` restores the previous `h1`                                                                          | 12  | m01.2 |
| m02.2 | Lists and search: typing `passkey` into a list filter gives a count of the form `2 of 24` and only matching rows; the search lists results; Enter opens the first; Escape hides the results and blurs the input                                                                 | 12  | m01.2 |
| m02.3 | Chrome: the theme toggle flips `data-theme` and `localStorage` keeps it across a reload; at 390 px (`Emulation.setDeviceMetricsOverride`) the menu button toggles `body.nav-open`; the skip control moves focus to `main`; every failure becomes a README row and a step of M11 | 12  | m02.1 |

### M03: honest build (5)

| ID    | Task                                                                                                                                                                                                                                        | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m03.1 | `src/core.js:165`: a per-graph counter replaces `Math.random()`; build twice and `cmp` proves `index.html` is byte-identical; commit the rebuilt file (it is stale today, see §1.4)                                                         | 6   | —     |
| m03.2 | Staleness check written into the README and run once: `node build.mjs && git diff --exit-code -- index.html`; `check.mjs` prints a reminder line                                                                                            | 6   | m03.1 |
| m03.3 | `src/core.js:9`: `buildIndex` folds every service of `catalog.services`; an id that two services share gets the service as a prefix; the header shows the number of services; more than one shows a visible note                            | 12  | —     |
| m03.4 | `check.mjs`: "no label exceeds its box" for every node and band label, using the width estimate the layout already has; one line per offender                                                                                               | 12  | m03.1 |
| m03.5 | `README.md:54`: repair the regenerate instruction (copy `tools/lineage-sample.go.txt` to a `.go` path under `build/lineage-gen/` and run it from there); run it; `diff` the output against `sample-catalog.json`; write down any difference | 12  | —     |

### M04: the read-model inventory in `system` (5)

| ID    | Task                                                                                                                                                                                                                                                                                                                                                                                                    | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m04.1 | Test first (`system/v4/readmodel_topology_test.go`): one evolution over `TaskView` with three events, a Lookup and a QuerySet over it, two typed queries (`TaskView` and `[]TaskView`), a `Count`, and an `Internal()` evolution without a projection; expect two entries: the view model (name, result type, three event types sorted, two query types) and the counter (`map[string]int64`, no query) | 12  | —     |
| m04.2 | `projection_builder.go:79`: `buildProjections` also returns the name, result type and fold event types of every `ProjectionSpec` and every `RawQuery`; `plan_domain.go:28-49` hands them to `New`                                                                                                                                                                                                       | 12  | m04.1 |
| m04.3 | `ReadModelTopology` (Name, ResultType, KeyField, EventTypes, Queries, Raw) and the field `Topology.ReadModels` with `json:"readModels,omitempty"`, both in an existing file; `System` keeps the unexported inventory built from the evolutions and the projections                                                                                                                                      | 12  | m04.2 |
| m04.4 | `introspection.go:85` `Snapshot`: fills `ReadModels`, joining `s.qryResultTypes` by result type (`R`, `*R`, `[]R`), queries sorted, a copy returned                                                                                                                                                                                                                                                     | 12  | m04.3 |
| m04.5 | `cd system/v4 && GOWORK=off go test ./... -count=1 -race`; api golden regenerated (exactly one new row); `scripts/package-surface-baseline.txt` `system/v4` 246 to 247 with the reason, in the same commit; CHANGELOG `[Unreleased]` row citing `system.ReadModelTopology`                                                                                                                              | 12  | m04.4 |

### M05: data products in `systemcatalog` (6)

| ID    | Task                                                                                                                                                                                                                                                                                                                       | Min | Dep   |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m05.1 | Test first (`systemcatalog/v4/lineage_test.go`): with the option, the domain of m04.1 gives one data product (id is the evolution name, name is the result type name, inputs are three event refs with schema versions, outputs are two query refs) and one entity; without the option the catalog is identical to today's | 12  | —     |
| m05.2 | `options.go`: `WithDataProducts()` sets a `dataProducts` flag; its doc comment names the grain and the three cases that are never guessed (D4)                                                                                                                                                                             | 12  | m05.1 |
| m05.3 | New `systemcatalog/v4/lineage.go`: `deriveDataProducts(b, sys, cfg)` reads `sys.Snapshot`, builds `catalog.DataProduct` values (inputs follow the schema-version rule of `causalTriggerRefs`) and `catalog.Entity` values (schema from `schemaForType`, identifier from the key field)                                     | 12  | m05.2 |
| m05.4 | `derive.go` `DeriveInto`: call it when the flag is set, then `catalog.ServiceEntities` for the service; `FromSystem` validates green; no read models means nothing added and no error                                                                                                                                      | 12  | m05.3 |
| m05.5 | Golden: the derived catalog as `systemcatalog/v4/testdata/lineage.golden.json`, compared by the test and regenerated with `UPDATE_GOLDEN=1`                                                                                                                                                                                | 12  | m05.4 |
| m05.6 | `cd systemcatalog/v4 && GOWORK=off go test ./... -count=1 -race`; api golden regenerated (one row); `GT_LINT_MODULES="systemcatalog/v4 system/v4" nix run .#lint-scope`; CHANGELOG row                                                                                                                                     | 12  | m05.5 |

### M06: real proof (4)

| ID    | Task                                                                                                                                                                                                                                  | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m06.1 | `node build.mjs systemcatalog/v4/testdata/lineage.golden.json`, output under `build/lineage-real/`; screenshots of the overview and the query page; open both                                                                         | 12  | m05.5 |
| m06.2 | Derive from `example/goal-shaped-app` and `example/standard-topology` for real: one test per module (test-only import of `systemcatalog`) asserts the data products; `GOWORK=off go mod tidy` and `go test ./... -count=1` per module | 12  | m05.6 |
| m06.3 | Write both catalogs under `build/lineage-real/`, build the view on each, screenshot; list what differs from the sample (no domains, no owners, no summaries, untyped queries)                                                         | 12  | m06.2 |
| m06.4 | Record the table (catalog, services, read models, matched queries, queries without a result type) in this plan's revision log; the gaps become rows for D49 c (domains) and for the examples (typed queries)                          | 12  | m06.3 |

### M07: shipped home (7)

| ID    | Task                                                                                                                                                                                                    | Min | Dep          |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m07.1 | `build.mjs` second output: `lineage.js` (no embedded data; reads `window.LINEAGE_CATALOG_URL`, default `catalog.json` next to the page) and `lineage.css`; the standalone `index.html` keeps the sample | 12  | —            |
| m07.2 | `catalog/v4/docserver/lineage.templ` and `lineage.go`: the page inside the docserver layout; one route line in the `RegisterRoutes` block (`docserver.go:297-339`; the file has ten lines of room)      | 12  | m07.1        |
| m07.3 | Copy both assets to `catalog/v4/docserver/static/` and add their row to `static/BUNDLES.md` (built from `docs/design/object-centric-app/src`, regenerate command); commit assets and sources together   | 12  | m07.1        |
| m07.4 | Theme: `lineage.css` follows the docserver's `.dark` class (tokens mapped once at the top); screenshots of `/docs/lineage` in light and dark, opened                                                    | 12  | m07.2, m07.3 |
| m07.5 | Navigation link in `theme.go:104-112` and index card in `pages.go:120-164`; the list in `theming_test.go:195-206` extended; goldens re-captured                                                         | 12  | m07.4        |
| m07.6 | Empty state: a catalog without data products shows "This catalog declares no read models" and the one-line fix (`systemcatalog.WithDataProducts()`), never an empty graph; test for it                  | 12  | m07.4        |
| m07.7 | `cd catalog/v4 && GOWORK=off go test ./docserver/ -count=1 -race`; `GT_LINT_MODULES="catalog/v4" nix run .#lint-scope`; CHANGELOG row that names the new default link                                   | 12  | m07.5, m07.6 |

### M08: gates for the shipped page (5)

| ID    | Task                                                                                                                                                                                                  | Min | Dep          |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m08.1 | Self-test mode (`?selftest=1`): the page runs the checks of M01 and M02 with synthetic events and writes `<output id="lineage-selftest" data-result="pass" or "fail">` with one line per check        | 12  | m07.7        |
| m08.2 | Go test `TestLineageBrowser_SelfTest` reusing `renderWithBrowser` (`csp_browser_test.go:161`); `/docs/lineage` added to the `pages` table (`:47-83`); `nix run .#check-csp`                           | 12  | m08.1        |
| m08.3 | `scripts/check-lineage-assets.sh`: build into a temporary directory and `cmp` both assets with the committed ones; `--self-test` (a planted byte turns it red, restore turns it green)                | 12  | m07.7        |
| m08.4 | Flake apps `check-lineage-assets` (`pkgs.nodejs`) and `check-lineage` (`pkgs.nodejs`, `pkgs.chromium`, runs `tools/browser.mjs`); one row in `scripts/check-generated-artifacts.sh` for the assets    | 12  | m08.3        |
| m08.5 | Docs: the docserver section and one paragraph in `references/readmodels.md` (how a consumer serves lineage, how the link is removed); both apps and `#check-csp` green; `cmd/doc-check` zero warnings | 12  | m08.2, m08.4 |

### M09: unit tests for the pure functions (5)

| ID    | Task                                                                                                                                                         | Min | Dep                 |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ------------------- |
| m09.1 | Test seam: `core.js` also exports its pure functions to Node when `module` exists (one guard at the tail); `tests/core.test.mjs` with `node:test` loads them | 12  | —                   |
| m09.2 | `buildIndex`: an empty catalog, one service, two services with a shared id, a dangling input reference, a hidden data product                                | 12  | m09.1               |
| m09.3 | `layout` and `signals`: a cycle (command, event, reaction, command), a 120-character label, zero findings, a catalog that triggers all nine finding types    | 12  | m09.1               |
| m09.4 | View templates: the findings page with no rows and with every group; the not-found page for each kind; each string contains its `h1` and no `undefined`      | 12  | m09.1               |
| m09.5 | `check.mjs` runs `node --test` and fails on any red test; no package manager involved; the README names the command                                          | 12  | m09.2, m09.3, m09.4 |

### M10: every page viewed once (3)

| ID    | Task                                                                                                                                                                  | Min | Dep   |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m10.1 | The driver writes one JPEG under 150 KB per route from the route list of `check.mjs` (114 routes) into `build/lineage-shots/1440/` and `build/lineage-shots/390/`     | 12  | m01.2 |
| m10.2 | Open every image in turn with one todo entry per route (query page, four lists, not-found, five domain pages, two cross-domain object pages first); note every defect | 12  | m10.1 |
| m10.3 | Fix the one-line defects on the spot; longer ones become steps of M11 or M17; re-shoot the fixed routes                                                               | 12  | m10.2 |

### M11: small fixes (4)

| ID    | Task                                                                                                                                                                                     | Min | Dep |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | --- |
| m11.1 | Contents links on "Worth a look" (`src/core.js:395`, `src/app.js:110`): a section link scrolls to its group and the route stays; Back leaves the page                                    | 12  | —   |
| m11.2 | `src/app.js:68`: `focusout` resets the trace when focus leaves the graph; `src/app.js:28`: the scroll position is kept on Back and Forward, and only a new navigation scrolls to the top | 12  | —   |
| m11.3 | Dark-mode hover colour on cards; a dashed stroke on domain-crossing edges besides "darker"; hover screenshots in both themes                                                             | 12  | —   |
| m11.4 | Domain order: the catalog's array order is kept (no sort); the sample is reordered so its main domain comes first; a note for derived catalogs without domains                           | 12  | —   |

### M12: docs close-out of the first wave (5)

| ID    | Task                                                                                                                                                                                                                                                                                     | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m12.1 | `FEATURES.md` row for the lineage view (what it is, what is verified, what is not)                                                                                                                                                                                                       | 12  | —     |
| m12.2 | `CHANGELOG.md` `[Unreleased]`: one row per module (`system`, `systemcatalog`, `catalog/v4` docserver), each citing its `pkg.Symbol`; `bash scripts/check-changelog-symbols.sh`                                                                                                           | 12  | —     |
| m12.3 | AGENTS.md note in the gotchas file, not inline: where the view lives, `/tmp` is swept every four hours, outputs under `build/`, `go run` needs a `.go` file, `check-file-size` covers Go files only, scoped formatters only, re-dispatch a failed agent, one todo entry per viewed route | 12  | —     |
| m12.4 | Harvest: `docs-gates freshness . --pre-flight`; the open items of the status report's section f move to `TODO_LIST.md` (one pointer row to this plan) and `ROADMAP.md` (the items §10 does not plan); `--land-parity`                                                                    | 12  | —     |
| m12.5 | Annotate the status report in place: d.1 and g.1 carry the sweep as cause; f.39 and f.41 are closed with a date; g.2 and g.3 point at §9 of this plan. Never run a formatter over `docs/status/README.md`                                                                                | 12  | m12.4 |

### M13: accessibility pass (5)

| ID    | Task                                                                                                                                                                                         | Min | Dep          |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m13.1 | Graph nodes: `role="link"` and an accessible name that says what the node is and that Enter opens it (today `tabindex="0"` without a role, `src/core.js:183`)                                | 12  | —            |
| m13.2 | A way past the tab stops: nodes enter the tab order only inside a focused graph, or the overview graph is collapsed for keyboard users by default; one is chosen and the reason written down | 12  | m13.1        |
| m13.3 | Theme button `aria-pressed`; phone menu `aria-expanded` and Escape; search as a combobox (`role="combobox"`, `aria-expanded`, `aria-activedescendant`)                                       | 12  | —            |
| m13.4 | Accessibility tree read in the browser (`Accessibility.getFullAXTree`): no unnamed interactive element; the caption region stays `aria-live="polite"`                                        | 12  | m13.1, m13.3 |
| m13.5 | The new checks join the self-test mode and the driver; the README table is updated                                                                                                           | 12  | m13.4        |

### M14: Celonis delta (3)

| ID    | Task                                                                                                                                                                                                                                                    | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m14.1 | `docs/design/object-centric-app/celonis-delta.md`: the sourced facts of §1.4 with URLs and snapshot dates; the unconfirmed items are listed as unconfirmed                                                                                              | 12  | —     |
| m14.2 | Screen-by-screen delta table (navigation, list, detail, KPIs, relationships, filters) and three ranked proposals (detail as a right-hand panel over the list; a KPI list on the object page; object-to-object relationships), each marked as a proposal | 12  | m14.1 |
| m14.3 | The record-level note (instances and timelines need runtime data and stay with the dashboard spike), linked from `docs/design/dashboard-web-ui.md`; `bash scripts/check-readme-links.sh`                                                                | 12  | m14.2 |

### M15: findings (6)

| ID    | Task                                                                                                                                                                                                                     | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ----- |
| m15.1 | Five new finding types, each with a test fixture: an input that references an unknown event, a query under two objects, a command that emits nothing, an event nobody emits, a domain that claims a missing data product | 12  | —     |
| m15.2 | Root-cause grouping: rows with one cause (an object without a domain) roll up under it; the six rows of `audit_trail` become one group                                                                                   | 12  | m15.1 |
| m15.3 | Ranking: by the number of queries a finding touches, then by kind; the overview cards follow that order                                                                                                                  | 12  | m15.2 |
| m15.4 | Each overview card links to its own group on the findings page (needs m11.1)                                                                                                                                             | 12  | m15.3 |
| m15.5 | View tests for the new groups; `check.mjs` counts agree with the unit tests                                                                                                                                              | 12  | m15.4 |
| m15.6 | Read the page as a first-time owner; cut every row that does not change a decision                                                                                                                                       | 12  | m15.5 |

### M16: reaction outcomes (7)

| ID    | Task                                                                                                                                                   | Min | Dep          |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ------------ |
| m16.1 | Index: for a triggered command, resolve the events it emits and the objects those feed; tests with the sample's `task.assigned` to `notification.send` | 12  | —            |
| m16.2 | Domain graph: a reactions column shows the outcome nodes (emitted event, fed object) in a lighter style                                                | 12  | m16.1        |
| m16.3 | Event graph: the outcome chain behind the triggering event                                                                                             | 12  | m16.1        |
| m16.4 | Query page: second-order paths in the path table, marked "via reaction"                                                                                | 12  | m16.1        |
| m16.5 | Caption and legend say "via reaction"; the crossing cue of m11.3 applies to reaction edges                                                             | 12  | m16.2, m16.3 |
| m16.6 | Screenshots of a domain page, an event page and a query page with a second-order path, light and dark; opened                                          | 12  | m16.4, m16.5 |
| m16.7 | Cut pass on the graphs: a node that repeated on two rows is drawn once                                                                                 | 12  | m16.6        |

### M17: mobile (5)

| ID    | Task                                                                                                                                                  | Min | Dep                 |
| ----- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------- |
| m17.1 | Fit-to-width: a graph scales to the viewport width with a minimum readable size and pans inside its wrapper; the overview (1,053 px wide) fits 390 px | 12  | —                   |
| m17.2 | Five-column tables at 390 px: the first column stays, the rest stack under it or scroll inside the table                                              | 12  | —                   |
| m17.3 | Phone menu: focus moves into the navigation when it opens, Escape closes it, the right role is set                                                    | 12  | —                   |
| m17.4 | Screenshots at 390 px of the overview, a list, an object page, the query page and the findings page; opened one by one                                | 12  | m17.1, m17.2, m17.3 |
| m17.5 | Driver checks at 390 px: no horizontal document scroll on those five routes                                                                           | 12  | m17.4               |

### M18: fonts (4)

| ID    | Task                                                                                                                                                             | Min | Dep   |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m18.1 | One measurement decides: label width estimates against the web fonts and against the system stack, on the ten longest labels                                     | 12  | —     |
| m18.2 | Either vendor the Geist, Instrument Serif and Geist Mono files beside the assets (licences in `BUNDLES.md`), or set the three font variables to the system stack | 12  | m18.1 |
| m18.3 | Re-measure the label widths with the network blocked; the label invariant stays green                                                                            | 12  | m18.2 |
| m18.4 | Screenshots offline, light and dark; the README states the decision and its date                                                                                 | 12  | m18.3 |

### M19: split `core.js` (6)

| ID    | Task                                                                                                                                                                                       | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ----- |
| m19.1 | `build.mjs` concatenates `src/index.js`, `src/layout.js`, `src/svg.js`, `src/views.js` and `src/trace.js` in a fixed order inside the same wrapper; `node --check` after every moved block | 12  | —     |
| m19.2 | Move `buildIndex` and its helpers to `index.js`; `check.mjs` and the unit tests stay green                                                                                                 | 12  | m19.1 |
| m19.3 | Move the layout and the SVG builders to `layout.js` and `svg.js`; no template literal longer than a screen                                                                                 | 12  | m19.2 |
| m19.4 | Move the views to `views.js`; `related`, `highlight` and the caption logic to `trace.js`, shared with `app.js`                                                                             | 12  | m19.3 |
| m19.5 | Formatter: a scoped dprint configuration for the prototype's `.js` and `.mjs` files only; the vendored bundles stay excluded; `nix fmt --fail-on-change` stays green on everything else    | 12  | m19.4 |
| m19.6 | A line budget for the view code (no line above 200 characters, no file above 350 lines), checked by `check.mjs`                                                                            | 12  | m19.5 |

### M20: scale probe (4)

| ID    | Task                                                                                                                                                                 | Min | Dep   |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m20.1 | A synthetic catalog with 300 commands, 300 events and 60 objects across 8 domains, written under `build/lineage-scale/` by a script argument of the sample generator | 12  | —     |
| m20.2 | Build and measure: overview height, DOM node count, time to first render (`performance.now()` mark and `Performance.getMetrics`)                                     | 12  | m20.1 |
| m20.3 | Only if the overview is unusable: a domain band opens on click, collapsed by default above a node count threshold, through the same layout code                      | 12  | m20.2 |
| m20.4 | The numbers and the threshold go into the README; the driver gains a scale check                                                                                     | 12  | m20.3 |

### M21: skill recipe (3)

| ID    | Task                                                                                                                                                                     | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ----- |
| m21.1 | `.agents/skills/go-cqrs-lite/references/readmodels.md`: "Show the lineage of your read models" (derive with `WithDataProducts`, serve on the docserver, read the page)   | 12  | —     |
| m21.2 | The same as a fence in `references/recipes.md`, with its entry in the recipes catalog; `cd cmd/doc-check/v4 && GOWORK=off go test -run TestRecipes .`                    | 12  | m21.1 |
| m21.3 | `references/faq.md`: "Which commands change what this query returns?"; doc-check with zero warnings over SKILL.md, the references and AGENTS.md; `nix run .#check-md-go` | 12  | m21.2 |

### M22: final close-out (6)

| ID    | Task                                                                                                                                                 | Min | Dep            |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------- |
| m22.1 | `nix run .#check-package-surface` (the numbers of §1.4 after the re-pins), `#check-file-size`, `#check-untested-exports`, `#check-coverage`          | 12  | all code tasks |
| m22.2 | `nix run .#check-duplication`, `#check-test-sleeps`, `#check-test-skips`, `#check-test-runtime`, `#erraudit`, `#check-gosec`                         | 12  | m22.1          |
| m22.3 | `nix run .#check-architecture-reference` and `#check-eventcatalog` green (derived catalogs are a new fixture class, the type surface did not change) | 12  | m22.2          |
| m22.4 | `bash scripts/verify-chain.sh` (load-aware `#verify-fast`; a run outside a quiet window is recorded as "shape only")                                 | 12  | m22.3          |
| m22.5 | `TODO_LIST.md`: ce17 ticked with a link to this plan; the rows this plan closed are dropped; D49 cites this plan's §9                                | 12  | m22.4          |
| m22.6 | This plan annotated per section (DONE, DIFFERENT, NOT SHIPPED); a status report with the verification table; `docs-gates freshness .`                | 12  | m22.5          |

### M23: extras (4)

| ID    | Task                                                                                                                                 | Min | Dep          |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------ | --- | ------------ |
| m23.1 | Per-domain KPI strip on domain pages (commands, events, objects, queries, crossings, findings); each tile links to the filtered list | 12  | —            |
| m23.2 | KPI tiles on the object page (feeding events, reading queries, commands behind it)                                                   | 12  | m23.1        |
| m23.3 | Print stylesheet: one page per view, graphs unscaled, navigation and controls hidden                                                 | 12  | —            |
| m23.4 | Screenshots of the strip and of print emulation (`Emulation.setEmulatedMedia`); self-test rows added                                 | 12  | m23.2, m23.3 |

### M24: exports and fallbacks (7)

| ID    | Task                                                                                                                         | Min | Dep          |
| ----- | ---------------------------------------------------------------------------------------------------------------------------- | --- | ------------ |
| m24.1 | SVG export: a control on each graph serializes it with its styles inlined; file name `<route>.svg`                           | 12  | —            |
| m24.2 | Path table export of a query page as Markdown and CSV (id, path, via reaction or not)                                        | 12  | —            |
| m24.3 | Both exports work on the shipped page (same origin, download attribute)                                                      | 12  | m24.1, m24.2 |
| m24.4 | Standalone file without JavaScript: a `<noscript>` block with the page index, rendered by the build                          | 12  | —            |
| m24.5 | Shipped page without JavaScript: the templ page renders the read models with their inputs and outputs server-side (no graph) | 12  | —            |
| m24.6 | Tests for the server-side fallback with and without data products                                                            | 12  | m24.5        |
| m24.7 | Read-through and cut: an export nobody asked for in the Celonis delta or the recipes is dropped                              | 12  | m24.3, m24.6 |

### M25: owner ruling pack (3)

| ID    | Task                                                                                                                                                                                        | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m25.1 | Re-View the decision sheet in `TODO_LIST.md` (parallel sessions edit it); add D52 with its five rows (§9), each with options, recommendation and what it unlocks; confirm D52 is still free | 10  | —     |
| m25.2 | The owner answers D52 a to e and D49 a to d; each verdict is written down with its date                                                                                                     | 10  | m25.1 |
| m25.3 | Route the verdicts: D49 a and b start M26; D49 c and d start M27; a "no" to D52 c stops M04 and M05 at their design rows; the D52 b verdict renames folder and titles in one commit         | 10  | m25.2 |

### M26: ce19, causal edges grow (7)

| ID    | Task                                                                                                                                                                                              | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----- |
| m26.1 | `system/v4/causal_edges.go`: `CausalProjects` (event to read model, from `Topology.ReadModels`) as a second kind; `CausalEdges()` returns both kinds, sorted                                      | 12  | —     |
| m26.2 | `causal_edges_test.go:254` ("emits is the one edge") becomes a two-kind vocabulary test; the returned slice stays a copy                                                                          | 12  | m26.1 |
| m26.3 | `CausalReacts` from declared reactions, named as the OQ27 ruling says; a negative test: an undeclared reaction contributes nothing                                                                | 12  | m26.2 |
| m26.4 | `systemcatalog`: typed triggers carry the kind; `catalog/v4/d2/connections.go` draws the kinds differently                                                                                        | 12  | m26.3 |
| m26.5 | ADR-0171 addendum: the two kinds, what stays deferred (schedules), and the status rule of `docs/adr/0171-causal-edges-recorded-at-the-composition-root.md:94-95`; `nix run .#check-adr-numbering` | 12  | m26.4 |
| m26.6 | An architecture reference section for the inside map (`catalog/v4/architecture`); `nix run .#check-architecture-reference`                                                                        | 12  | m26.5 |
| m26.7 | Api golden; `system/v4` re-pinned 247 to 250 with reasons in the same commit; CHANGELOG rows; both module suites with `-race`                                                                     | 12  | m26.6 |

### M27: ce16, domains and owners (6)

| ID    | Task                                                                                                                                                                                                   | Min | Dep   |
| ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ----- |
| m27.1 | `systemcatalog`: domains, their entities, data products and owners as the D49 c ruling names them (`WithDomains` or the curator recipe); a read model without a domain is advisory, never a boot error | 12  | —     |
| m27.2 | The rule between the project-meta taxonomy and EventCatalog domain ids, written as one table in the recipe                                                                                             | 12  | m27.1 |
| m27.3 | The view: groups come from `domains`; "ungrouped" names the models without a domain and links to the rule                                                                                              | 12  | m27.1 |
| m27.4 | Owners: "who to call" per domain from `Domain.Owners`; the path table export gets an owner column                                                                                                      | 12  | m27.3 |
| m27.5 | Pilot: the two example apps of M06 with a domain and an owner each; screenshots opened                                                                                                                 | 12  | m27.4 |
| m27.6 | Api golden, CHANGELOG rows, the recipe paragraph, the FEATURES row; `TODO_LIST.md` ce16 ticked                                                                                                         | 12  | m27.5 |

---

## 5. Execution graph (mermaid)

```mermaid
flowchart TD
  subgraph T1["1 percent to 51 percent: the trace works"]
    M01["M01 tracing works, driver in the repo"]
  end
  subgraph T2["4 percent to 64 percent: every handler proven"]
    M02["M02 all handlers driven"]
  end
  subgraph T3["20 percent to 80 percent: honest, real"]
    M03["M03 honest build"]
    M04["M04 system read-model inventory"]
    M05["M05 systemcatalog data products"]
    M06["M06 real proof"]
  end
  subgraph T4["Next 15 percent: shipped, gated, tested, seen"]
    M07["M07 docserver page"]
    M08["M08 gates for the page"]
    M09["M09 unit tests"]
    M10["M10 every page viewed"]
    M11["M11 small fixes"]
  end
  subgraph OWN["Owner ruling D52"]
    M25["M25 ruling pack"]
  end
  subgraph TAIL["Tail to 100 percent"]
    M12["M12 docs close-out"]
    M13["M13 accessibility"]
    M14["M14 Celonis delta"]
    M15["M15 findings"]
    M16["M16 reaction outcomes"]
    M17["M17 mobile"]
    M18["M18 fonts"]
    M19["M19 split core.js"]
    M20["M20 scale probe"]
    M21["M21 skill recipe"]
    M23["M23 KPI strip, print"]
    M24["M24 exports, fallbacks"]
    M22["M22 final close-out"]
  end
  subgraph GATED["Gated on D49"]
    M26["M26 ce19 causal edges"]
    M27["M27 ce16 domains, owners"]
  end
  M25 --> M04
  M25 --> M26
  M25 --> M27
  M01 --> M02
  M01 --> M10
  M02 --> M11
  M03 --> M06
  M03 --> M07
  M03 --> M09
  M04 --> M05
  M05 --> M06
  M05 --> M07
  M05 --> M26
  M06 --> M20
  M07 --> M08
  M07 --> M12
  M07 --> M21
  M08 --> M22
  M09 --> M15
  M09 --> M16
  M10 --> M11
  M10 --> M17
  M10 --> M18
  M10 --> M24
  M11 --> M13
  M11 --> M19
  M11 --> M23
  M12 --> M22
  M13 --> M22
  M14 --> M24
  M15 --> M19
  M16 --> M19
  M17 --> M22
  M18 --> M22
  M19 --> M22
  M20 --> M22
  M21 --> M22
  M23 --> M24
  M24 --> M22
  M26 --> M22
  M27 --> M22
```

Reading order for a cold session: M25 (ten minutes of recording), M01, M02,
M03, then M04 to M06, then M07 and M08. That chain needs no owner answer except
the two rows it recommends. M14 and M18 are independent of the chain and can
run in parallel with it. Everything in the tail waits on M22 before it is
called done.

---

## 6. Errata (claims corrected by this plan's research)

| #   | Earlier claim                                                                                    | Correction                                                                                                                                                                                                       | Evidence                                                                                      |
| --- | ------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| E1  | Status report d.1: the original sketch vanished, "Root cause: unknown"; g.1 asks who did it      | The host's `tmp-cleanup.timer` removed it: it removes `/tmp` entries untouched for more than four hours, every four hours. The 01:13 run lies between "present at 00:52" and "gone at 03:15"                     | `systemctl cat tmp-cleanup.timer` (`OnUnitActiveSec=4h`); `journalctl -u tmp-cleanup.service` |
| E2  | Status report b.1: handlers are "open", with "two bugs known from reading"                       | Hover and focus tracing throws on every node; the cause is one export line. Node click, routes, filter, search and theme toggle work                                                                             | run 2026-12-11 07:23 to 08:10; `src/core.js:419`, `src/app.js:43,57,58,68`                    |
| E3  | Status report d.4: the contents-link bug was "found by reading, not by clicking"                 | Confirmed by a real click: `#/signals` to `#s-between` to "No page called s-between"                                                                                                                             | same run                                                                                      |
| E4  | Status report c.6 and f.32: "record the `Projects` edges where `buildProjections` computes them" | `buildProjections` computes event type to projection name; the result type sits on an unexported field, and the map is dropped after the coeffect gate. The first library step is an inventory, not an edge list | `system/v4/projection_builder.go:36-40`, `:102-105`; `plan_domain.go:42-49`                   |
| E5  | TODO row ce17: "one data product per registered query"                                           | The viewer's object is one data product per read model, with its queries as outputs                                                                                                                              | `sample-catalog.json`: 11 data products, 24 queries; `.dataProducts[0].outputs`               |
| E6  | Status report f.11: add the fixed counts (33, 33, 24, 11, 5) to `check.mjs`                      | Not planned (D13): b.9 removed them on purpose, and after M06 the build reads real catalogs with other counts                                                                                                    | status report b.9 and f.11                                                                    |
| E7  | Status report c.6 and f.32: "expose read-model registrations"                                    | `system/v4` is at its cap (246 of 246 symbols). The inventory costs one exported type on `Topology` through the existing `Snapshot`; an accessor pair would cost two                                             | `scripts/package-surface-baseline.txt:10`; `system/v4/introspection.go:17-22`, `:85`          |
| E8  | Status report f.8: the Celonis lookup waits for a provider limit                                 | It ran on 2026-12-11 on another provider. The marketplace page is a store listing, the docs need a login or an archive; five points stay unconfirmed                                                             | §1.4, Celonis table                                                                           |
| E9  | Status report, progress table: "the comparison is from memory"                                   | Now sourced: Views are composed of components, Records are a modeled layer over data model tables, and a Profile View opens from the right as a drill-down from a table                                          | §1.4, Celonis table                                                                           |
| E10 | Status report a.1: nothing of the prototype was uncommitted at 05:30                             | True then. Since `047802190` (15:42) the stylesheet is reformatted and `index.html` is stale against it                                                                                                          | `rg -c ':root\{color-scheme:light' index.html` prints 1; `src/styles.css` 759 lines           |
| E11 | This session, 15:35: the probe scripts were assumed lost with a reboot                           | No reboot (`uptime`: 9 days); the 13:21 sweep removed them, as E1                                                                                                                                                | `uptime`; journal lines of E1                                                                 |

---

## 7. Verification protocol (definition of done per task)

Every task that touches the view:

1. `node build.mjs && node check.mjs` is green, and from M09 on so is
   `node --test`.
2. A second build leaves `index.html` byte-identical
   (`git diff --exit-code`), and from M08 on the committed assets too.
3. Every handler the task touched is driven by `tools/browser.mjs` with real
   input, with zero exceptions; the README table gets one row per check.
4. Every route the task changed is screenshotted under `build/lineage-shots/`
   and the image was opened.
5. Each code chunk ends with `node --check`; no template literal longer than a
   screen.

Every task that touches Go:

1. Tests for the new behavior run green with `-race` in their own module
   (`cd <module> && GOWORK=off go test ./... -count=1 -race`).
2. The api golden is regenerated in the same edit; the diff is exactly the
   rows the task names. Any other row means an unplanned symbol: stop.
3. `nix run .#check-package-surface` is green or re-pinned in the same commit
   with a reason; `nix run .#check-file-size` is green (no file past its line
   in §1.4); `nix run .#check-untested-exports` is green.
4. `GT_LINT_MODULES="<changed modules>" nix run .#lint-scope` is green.
5. A CHANGELOG `[Unreleased]` row cites each new `pkg.Symbol`
   (`bash scripts/check-changelog-symbols.sh`).
6. New tests use fixtures, never `t.Skip`, never a sleep.
7. No `go work sync`; a `go.mod` change is tidied per module with
   `GOWORK=off go mod tidy`.

Every task that touches docs: `dprint fmt <file>` for this plan's files only,
`nix run .#check-md-go`, `bash scripts/check-readme-links.sh`, and doc-check
with zero warnings when a skill reference changed.

The browser checks run through `tools/browser.mjs` with `CHROME` set, or
through the flake app; a run on the loaded machine is recorded with its load
average. Wave gate after M06 and after M08: `bash scripts/verify-chain.sh`
once each.

Commits: hand-commit at the end of each task with a real message (owner ruling
2026-11-03), naming this plan's paths only.

---

## 8. Risks

| #   | Risk                                                                                                 | Handling                                                                                                                                      |
| --- | ---------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| R1  | A step adds a second symbol to `system/v4` or a 58th production file                                 | The limits of §1.4 stand in every library step; m04.5 and m22.1 check them; the growth that is red today is not this plan's and is left alone |
| R2  | A concurrent session edits the prototype (the stylesheet was reformatted at 15:42) or `TODO_LIST.md` | Re-View each file before editing it; hand-commit each finished task; re-check the D52 number at m25.1                                         |
| R3  | The result-type join finds no queries for a real app (untyped registrations)                         | The derivation lists them as undeclared (D4); m06.4 records the count; the view never guesses                                                 |
| R4  | The daemon commits a half-finished output (assets copied before the page exists)                     | Each asset step ends with a green build and a commit inside the same micro task                                                               |
| R5  | The browser binary differs between host and flake, or is missing                                     | The driver takes `CHROME`; the flake app pins `pkgs.chromium`; the Go test follows `CQRS_BROWSER`; no skip anywhere                           |
| R6  | The new default navigation link surprises a consumer                                                 | Additive and documented; `NavLinks` removes it; the theming goldens are re-captured once                                                      |
| R7  | Host load (119 to 198 at 16:13) makes timings and gates noisy                                        | `#verify` only through `scripts/verify-chain.sh`; timings recorded as shape only                                                              |
| R8  | The four-hour `/tmp` sweep removes a work directory mid-task                                         | Everything durable lives under `build/` or in the tree; a browser profile directory lives inside one run                                      |
| R9  | Test-only imports of `systemcatalog` in two example modules break the tidy gate                      | `GOWORK=off go mod tidy` per module; the pre-commit tidy check runs; never `go work sync`                                                     |
| R10 | A JavaScript formatter reformats the vendored bundles                                                | Scoped configuration only (m19.5); `nix fmt --fail-on-change` must stay green on everything else                                              |
| R11 | The self-test mode is reached by a reader                                                            | It only reads, runs with the query flag, is listed in the README, and does not change the CSP                                                 |
| R12 | A large catalog makes the overview unusable                                                          | M20 measures before anything is built; the threshold is written down                                                                          |
| R13 | D49 c or d is answered "no domains derived"                                                          | M27 does not start; the view keeps its "ungrouped" group with the written reason                                                              |

---

## 9. Owner ruling pack (D52, and the D49 rows this plan needs)

Each row: the question, the options, the recommendation, what it unlocks.

| #     | Question                                                                                                             | Options                                                                                          | Recommendation                                                                                                                                                                                                     | Unlocks               |
| ----- | -------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------- |
| D52 a | Does the view stay a design file, ship as a docserver page, or wait for D49 and the lineage data model? (status g.2) | design file only; docserver page on live catalog data; wait for D49                              | Ship as a docserver page once the data exists (M04 to M07). The design file stays as its development harness. Record-level drill-down (instances, timelines) needs runtime data and stays with the dashboard spike | M07, M08              |
| D52 b | One name for the thing (status f.26)                                                                                 | Lineage; object-centric app; dashboard                                                           | "Lineage view": page title `Lineage`, route `/docs/lineage`. The folder is renamed to `docs/design/lineage-view` in one commit when M07 lands. "Object-centric" describes the shape only                           | the rename inside M07 |
| D52 c | `system/v4` is at 246 of 246 symbols. How does the inventory get out?                                                | re-pin to 247 for one exported type; four parallel fields on `Topology` (no symbol); wait for v5 | Re-pin to 247 for `ReadModelTopology` only. Parallel maps keyed by name would be the cheaper day and the worse year                                                                                                | M04, M05, M06         |
| D52 d | What is one derived data product?                                                                                    | one per read model, its queries as outputs; one per registered query (the ce17 wording)          | One per read model. Per query would draw 24 objects where the sample draws 11, and one object with several readers is what an owner recognises                                                                     | M05; refines D49 c    |
| D52 e | The 3.4 MB PNG and the empty WebP are in the pushed history (`69a36fa69`, `a76047975`) (status g.3)                  | leave; purge (history rewrite and a force push)                                                  | Leave                                                                                                                                                                                                              | nothing either way    |
| D49 a | Unit of understanding (OQ26)                                                                                         | inside one app; the deployables; both                                                            | Both, with fixed jobs, as the causal-edges plan recommends: derive inside each app, read across apps in the hub                                                                                                    | M26                   |
| D49 b | Is a typed reaction a rule registry? (OQ27)                                                                          | it is; it is not when nothing is executed from the record                                        | It is not; name the registration so the truth shows (`RegisterReaction`)                                                                                                                                           | M26                   |
| D49 c | Mesh gate strength and who names the domains (OQ28)                                                                  | a hard boot error; advisory; hub-side only                                                       | Advisory at boot and in the census, hard only where a declaration exists. M05 runs opt-in under every answer short of "no data products"                                                                           | M27; confirms M05     |
| D49 d | Shore v1 or pivot to 2.0 (GFL Q3 and Q4)                                                                             | shore; pivot                                                                                     | Not this plan's to recommend; M27 needs the answer only for where domains are named                                                                                                                                | M27                   |

Settled by constraint unless overruled: where the inventory lives (D1).

---

## 10. Not planned in this plan (and what reopens it)

| Dropped task                                            | Why                                                                                                                 | Reopens when                                                     |
| ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| Fixed counts in `check.mjs` (status f.11)               | E6 and D13                                                                                                          | Never; a number that must change with every sample edit is noise |
| Purging the 3.4 MB blob from history (status f.40)      | A history rewrite and a force push are the owner's call; D52 e defaults to leave                                    | D52 e is answered "purge"                                        |
| Searching further for the original sketch (status f.39) | Closed by E1: the sweep removed it; it is in no git object and in no trash folder                                   | The owner names a place it could be                              |
| Record-level views: instances and event timelines       | They need runtime data; the view reads a catalog. M14 writes the boundary down                                      | The dashboard spike asks for lineage links                       |
| A compiled home for the sample generator (status f.28)  | m03.5 makes the documented command work; a module for a hand-authored fixture costs the eight-step module procedure | The sample changes a second time                                 |
| Owners per domain before D49 c and d (status f.34)      | Who names the domains is D49 c; owners ride on it                                                                   | M27                                                              |
| CI jobs for the two new flake apps (status f.7)         | The apps and the pre-push sweep come first (M08)                                                                    | The apps have run green locally for a week                       |
| Hub rows ce13 to ce15 (D49 e)                           | They belong to the causal-edges plan, not to the view                                                               | That plan's owner ruling                                         |

---

## 11. Plan revision log

| Date             | Change                                                                                                                                                                                                                                                                                                                       |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2026-12-11 17:01 | v1: planned after the status report of 05:05, a browser run of the prototype, two repo surveys and one web lookup; 27 medium tasks, 132 micro tasks, 1,554 minutes; errata E1 to E11; D52 defined with five rows plus the four D49 rows this plan needs; eight items deliberately not planned                                |
| 2026-12-11 17:24 | v2: mechanical validation before execution. The tables agree (27 medium tasks, 132 micro tasks, 1,554 minutes, every micro task at most 12 minutes, every task's micro tasks sum to its minutes); the owner sheet is D52, because the lean plan of 16:22 claimed D51 while this plan was being written; nothing else changed |
