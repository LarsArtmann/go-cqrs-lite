# ADR-0171: Causal edges are recorded where the composition root wires them

**Date:** 2026-12-09
**Status:** Proposed
**Related:** ADR-0040 (deriver design: functional, not a rule registry), ADR-0147
(cross-source checks live in the hub), [causal-edges pareto plan](../planning/2026-12-09_13-10_SUPERB-causal-edges-facts-contracts-fleet-view-pareto-plan.md)

## Context

go-cqrs-lite derives a service's catalog from its `system.New` composition root:
messages, schemas, folds. The causal edges that root wires are not recorded.
`RegisterCommand` stores only the payload type. The stream type is chosen per
call. The EventCatalog export writes no `triggers`.

Downstream this forces hand work. GFL 2.0 authors `produces` and `triggers`
edges by hand because it treats them as underivable. The eventcatalog hub can
show what a service sends and receives, but not what causes what.

Three layers exist with one job each (ADR-0147): go-cqrs-lite derives facts per
service, GFL owns flows, conditions and actors, and the hub owns the fleet view
and cross-source checks. The boundary holds: go-cqrs-lite never learns that GFL
exists. The edges are this library's own inventory, with GFL and the hub as
consumers of the export.

## Decision

**A causal edge is a record, not a rule.**

- `system.RegisterCommand` takes two declaration options: `system.Emits(types...)`
  and `system.OnStream(streamType)`. `Emits` names the events the command's
  handler emits. `OnStream` names the stream the command writes to.
- `System.CausalEdges()` returns the deduplicated, sorted inventory.
  `CommandRegistrations()` carries the same data per command, so callers who
  want the per-command view do not parse the aggregate one.
- Nothing is executed from a record. Routing, dispatch and handler behavior are
  unchanged. A declaration is data the boot sequence validates and the
  exporters read.
- `catalog.Message.Triggers` is the render-model field: a list of message refs,
  the events a received command causes. The EventCatalog exporter renders it as
  `receives[].triggers[]`, which EventCatalog core already accepts.

### Edge kinds

| Fact                                             | Recorded by                         | Read by                                                                    | Rendered as             |
| ------------------------------------------------ | ----------------------------------- | -------------------------------------------------------------------------- | ----------------------- |
| Emits (command causes event), kind `CausalEmits` | `system.Emits(...)` at registration | `CausalEdges()`, `CommandRegistrations()`, catalog export, scenario checks | `receives[].triggers[]` |
| Reacts (event causes command)                    | deferred                            | deferred                                                                   | deferred                |
| Projects (event updates a read model)            | deferred                            | deferred                                                                   | deferred                |
| Schedules (event starts a timer)                 | deferred                            | deferred                                                                   | deferred                |

Only the emits edge kind is in the v4 train. Reacts, projects and schedules
edges are deferred and need an addendum here. The reacts kind waits on owner
question OQ27 in ROADMAP.md: the open boundary is whether a typed reaction
would be a rule registry under ADR-0040. The stance proposed here, not decided,
is that it is not a registry when nothing is executed from the record.

### Enforcement split

Declared means enforced. A declaration naming an unknown event fails at boot. A
scenario that emits an undeclared event for a declared command fails.

Undeclared means advisory. A command without a declaration is reported, never
refused. This keeps the v4 change additive: callers that declare nothing see no
behavior change.

### What this is not

Not a flow language. Flows belong to GFL. Not an inference engine: the
inventory is exactly what was declared, no more. Not a rule registry in the
ADR-0040 sense: there is no `RegisterRule(name, when, then)` and nothing
executes from a record.

## Consequences

Positive:

- One derivation, three consumers: the catalog export, the scenario checks, and
  GFL and the hub through the export.
- Typos caught at boot: a declaration naming an event that does not exist fails
  before the app serves traffic.

Negative and limits:

- Declarations can lie. A handler can emit an event it did not declare, so the
  scenario check exists as the honesty backstop.
- Only one edge kind at first. The deferred kinds need an addendum and owner
  rulings.
- `OnStream` is metadata and can disagree with what a handler returns. The
  stream declaration is not checked against runtime writes in this train.

Neutral:

- API surface changes mean api golden regeneration in the same edit.
- The ADR status becomes Accepted when OQ26 and OQ27 in ROADMAP.md are
  answered.

Pilot: `example/taskmanager` declares its emissions and pins the derived
export, so the derivation is proven on a real app, not a fixture.
