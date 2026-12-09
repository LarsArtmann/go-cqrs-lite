> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

`cqrs-bench` benchmarks only the v1 `stack.Bundle` presets, which are removed at v5. `benchkit.FactoryFromSystem` exists for `system.New` deployments and nothing in the CLI calls it, so every number the CLI produces describes a deprecated wiring.

## Problem

- `.agents/skills/go-cqrs-lite/SKILL.md:98-104`: the bare `Factory` shape binds the deprecated v1 `stack.Bundle` presets and is removed at v5; `FactoryFromSystem` runs the suite against a `system.New` deployment.
- `benchkit/v4/system_factory.go` holds `FactoryFromSystem`; AGENTS.md's 2026-11-22 library audit records it as "uncalled by cqrs-bench".
- Tracked as a TODO row: `TODO_LIST.md:2926` ("Cross the benchkit bridge"). No GitHub issue existed for it (searched `FactoryFromSystem` and `benchkit`, open and closed, 2026-12-09).

With this gap open, the boundedness signals of the tracking issue would cover the deprecated presets only.

## Design

- [ ] A mode in `cqrs-bench run` that builds each backend through `FactoryFromSystem`.
- [ ] Parity check on one backend (sqlite), run both ways: the phases both factories own report the same order of magnitude, and the skipped ones are listed.
- [ ] FEATURES row, CHANGELOG `[Unreleased]`, skill Benchmarking section.
- [ ] At the next TODO harvest: drop `TODO_LIST.md:2926` so this issue is the single home.

## To verify

- A sqlite run through the system factory completes and the result names the factory it used.

Part of #**EPIC**.

💘 Generated with Crush
