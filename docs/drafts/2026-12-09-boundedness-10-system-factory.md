> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Eight backends (`sqlite`, `sqlite-cgo`, `bbolt`, `pebble`, `turso`, `duckdb`, `postgres`, `mysql`) still benchmark only the v1 `stack.Bundle` presets, which are removed at v5. `system-memory` is the one entry point that runs through `benchkit.FactoryFromSystem`. This issue is the remainder of the bridge.

**Errata, 2026-12-09 21:00 CET.** The first version of this issue said `FactoryFromSystem` had no caller in the CLI. That was wrong: `system-memory` has called it since `0b4d58409` (2026-11-26). The claim was inherited from AGENTS.md's summary of the 2026-11-22 audit without a re-check; AGENTS.md and `TODO_LIST.md:2926` are corrected.

## Problem

- `cmd/cqrs-bench/v4/backend_embedded.go:37-63`: `openSystemMemory` boots a `system.New` deployment and wraps it with `benchkit.FactoryFromSystem`. Registered as `system-memory` (alias `sys-mem`) at `cmd/cqrs-bench/v4/backend.go:45`.
- `openMemory` stays on the preset on purpose, so historical numbers remain comparable (`cmd/cqrs-bench/v4/backend_embedded.go:21-24`).
- The eight backends named above are registered at `cmd/cqrs-bench/v4/backend.go:37-103` with no system-backed sibling.
- `.agents/skills/go-cqrs-lite/SKILL.md:98-104`: the bare `Factory` shape binds the deprecated v1 presets and is removed at v5.
- `TODO_LIST.md:2926` tracks the same bridge, re-framed to the remainder on 2026-12-09.

Until they cross, the boundedness signals of the tracking issue describe preset-backed runs for those eight engines.

## Design

- [ ] `system-sqlite`: the `openSystemMemory` shape with the sqlite engine in `system.DeploymentConfig`; one backend first.
- [ ] Parity: `sqlite` and `system-sqlite` run back to back; the phases both own report the same order of magnitude, and the phases the system skips are listed.
- [ ] The remaining seven engines, each behind its own `system-<engine>` name; `memory` and the other presets stay for comparability.
- [ ] FEATURES row, CHANGELOG `[Unreleased]`, skill Benchmarking section.
- [ ] At the next TODO harvest: close `TODO_LIST.md:2926` against this issue.

## To verify

- `cqrs-bench run --backend system-sqlite` completes and the result names the backend it used.

Part of #190.

💘 Generated with Crush
