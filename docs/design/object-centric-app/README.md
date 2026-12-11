# Object-centric lineage app (design prototype)

An interactive, object-centric view of **which commands and events affect which queries**, grouped by business domain. It is the design pass for the catalog-level half of [the dashboard spike](../dashboard-web-ui.md), which grew out of a plain [D2 sketch](sketch/lineage.d2) that could show only message-to-message edges.

**Open it:** [`index.html`](index.html) in a browser. It is one self-contained file with sample data embedded, needs no server and no network except web fonts.

## What it shows

The vocabulary is the library's, not a new one: **object** (a read model, the result type of its queries), **query**, **command**, **event**, **domain**.

| View         | Route                    | Answers                                                                                              |
| ------------ | ------------------------ | ---------------------------------------------------------------------------------------------------- |
| Overview     | `#/`                     | The whole system in one map, banded by domain: commands emit events, events feed objects             |
| Domain       | `#/domain/<id>`          | How one business domain is changed and read, including what arrives from other domains and reactions |
| Object       | `#/object/<id>`          | Where an object's data comes from, its lifecycle, its queries, fields and relations                  |
| Query        | `#/query/<id>`           | Every command path that can change the answer                                                        |
| Command      | `#/command/<id>`         | What a command changes downstream, and which queries reflect it                                      |
| Event        | `#/event/<id>`           | Its neighbourhood: who emits it, what it feeds, what it triggers                                     |
| Worth a look | `#/signals`              | Findings derived from the catalog: domain crossings, events feeding nothing, orphaned queries        |
| Lists        | `#/queries` and siblings | Filterable tables; every fact in a graph is also in a table                                          |

Hover or focus a node to trace its lineage; darker connectors cross a domain, dashed blue ones are reactions.

## It is a pure function of the standard catalog

No new catalog fields. The embedded `sample-catalog.json` is exactly what a service serves at `/docs/catalog.json`.

| Lineage fact      | Read from                       |
| ----------------- | ------------------------------- |
| command emits     | `Message.Triggers` of a command |
| event triggers    | `Message.Triggers` of an event  |
| event feeds       | `DataProduct.Inputs`            |
| object serves     | `DataProduct.Outputs`           |
| domain grouping   | `Domain.DataProducts`           |
| fields, relations | `Entity.Properties`             |
| access pattern    | query label `access`            |

Derived, with a fixed rule: an event's **home domain** is the most common domain among the objects that fold it (ties go to the earlier declared domain). An event that feeds nothing falls back to the domain that lists it in `Domain.Sends`, then to a sibling event of the same command, then to _Ungrouped_. A command's home is the home of the first event it emits. An object without a declared domain is _Ungrouped_.

**Sample data is hand-authored** ("Workbase": 5 domains, 33 commands, 33 events, 24 queries, 11 objects), but built with the real `catalog` builder API and validated with `catalog.Validate`, so the shape is real.

## Rebuild

```bash
node build.mjs    # src/* + sample-catalog.json -> index.html
node check.mjs    # invariants: edges resolve, links resolve, every route has one h1
```

Node 22 or newer, no dependencies. `build.mjs` also prerenders the overview into the file so it is readable without JavaScript.

To regenerate the sample catalog from the repository root (it imports the `catalog` module):

```bash
source scripts/go-env.sh && go run docs/design/object-centric-app/tools/lineage-sample.go.txt /tmp/sample-catalog.json
```

The generator is stored with a `.txt` suffix on purpose: a loose `main.go` under `docs/` would join the root Go module.

## Source layout

| File             | Role                                                                                                                        |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------- |
| `src/core.js`    | Index, findings, layered graph layout, SVG renderer, page templates. Pure string functions, runs in Node and in the browser |
| `src/app.js`     | Hash routing, search, hover tracing, table filters, theme                                                                   |
| `src/styles.css` | Tokens (light and dark) and layout                                                                                          |
| `src/page.html`  | Shell with slots for the build                                                                                              |

## Design decisions

- **Skin:** the default `diagram-design` palette (paper, ink, one rust accent), Instrument Serif for titles, Geist and Geist Mono for names and wire ids. Flat: no shadows, no pills, domain color only as a 3px rule and a dot.
- **Grouping is by read model first, domain second.** The object is the unit a developer recognizes; the domain is where an operator looks for it.
- **Graphs are redundant.** Every fact is in a table next to the graph, the graph is `role="group"` with a text alternative, and tracing writes into an `aria-live` caption.
- **Hash routing** so the file works from `file://`; each drill-down pushes a history entry and the Back button returns.
- **Wire ids as primary labels** because the catalog derives display names mechanically (`Tasks Open` for `tasks.open`).

## Open questions carried over

These need an owner decision before any of this becomes library code; they are tracked in `TODO_LIST.md` (rows `ce17`, `ce19`, decision `D49`).

1. Record `Projects` edges (event to read model) where `buildProjections` already computes them, and expose them from `System`.
2. Carry lineage as one `catalog.DataProduct` per read model, so `/docs/catalog.json` already contains everything this app reads.
3. Whether a real service wants this as a shipped docserver page, and at which scale the single overview map stops being readable.

## Sketch

`sketch/lineage.d2` is the static first attempt: a flat `command -> event -> object` edge list. Render it with `d2 sketch/lineage.d2 sketch.png`. It was regenerated from the sample catalog after the original scratch file was lost. It carries no queries, no domain grouping beyond the ids and no crossing emphasis, and D2 stacks it into a very tall column instead of a readable map, which is what pushed the work toward a purpose-built layout.

## Modern Web Guidance

- `stack-drill-down`: hash routes with a history entry per drill-down; one `h1` per view, focused after the change.
- `same-document-transitions`: `document.startViewTransition` on navigation, skipped under `prefers-reduced-motion`.
- `html`: landmark roles, `aria-current="page"` on the active nav link, `aria-live` for captions and filter counts, skip control.
- `accessibility`: visible focus rings on nodes and links, keyboard activation for graph nodes, 4.5:1 text contrast in both themes.
