# Contributing to go-cqrs-lite

> **Thank you for contributing!** This guide covers everything you need to know.

## Quick Start

```bash
# 1. Clone the repository
git clone https://github.com/LarsArtmann/go-cqrs-lite.git
cd go-cqrs-lite

# 2. Enter the Nix dev shell
nix develop

# 3. Verify everything works
nix run .#test
nix run .#lint

# 4. Install the pre-commit hook (also auto-bootstrapped by `nix develop`)
nix run .#install-hooks   # or: ./scripts/install-hooks.sh
```

## Development Setup

### Prerequisites

| Tool | Version | Purpose           |
| ---- | ------- | ----------------- |
| Go   | 1.27+   | Language runtime  |
| Nix  | latest  | Build environment |

> **Build tag:** none. Go 1.27 graduated `encoding/json/v2`, so the former
> `-tags "goexperiment.jsonv2"` / `GOEXPERIMENT=jsonv2` requirements are gone
> (removed from scripts and CI on 2026-09-19). Plain `go build`/`go test` is
> the contract.

### Using Nix (Recommended)

```bash
# Enter dev shell with all tools
nix develop

# Build all modules
nix run .#build

# Run all tests
nix run .#test

# Run linter
nix run .#lint

# Run all benchmarks
nix run .#bench

# Format code
nix fmt
```

### Without Nix

```bash
# Run tests (per module)
cd event && go test ./... -count=1

# Run linter
golangci-lint run

# Format code
gofumpt -w .
```

### CGo / DuckDB

The project is pure-Go by default (`CGO_ENABLED=0` works for everything except
the DuckDB modules). The only module that **requires** CGo is `stack/duckdb`
(and its CGo-gated wiring in `stack/bench` and `cmd/cqrs-bench`). DuckDB
statically links a C++ engine (~30-50MB binary), so it is isolated in its own
module — consumers who never import it never need CGo (ADR-0071).

To build/test DuckDB locally you need a C compiler (`gcc`, included in the Nix
devShell via `pkgs.gcc`):

```bash
# Inside nix develop (gcc is already on PATH)
CGO_ENABLED=1 go build ./stack/duckdb/...
cd stack/duckdb && GOWORK=off CGO_ENABLED=1 go test ./...

# The cqrs-bench DuckDB factory is CGo-gated; without CGo a stub is compiled:
CGO_ENABLED=0 go build ./cmd/cqrs-bench/...   # uses the no-cgo stub (duckdb backend errors at runtime)
CGO_ENABLED=1 go build ./cmd/cqrs-bench/...   # full DuckDB backend available
```

CI runs a dedicated `cgo` job (`CGO_ENABLED=1`) so DuckDB regressions are caught
even though the default build is pure-Go.

## Project Structure

Multi-module Go workspace with 106 modules (verify: `find . -name go.mod -not -path './vendor/*' -not -path './build/*' | wc -l`):

```
event/         # Event system (Event, EventSink, EventSource, Bus)
command/       # Command dispatcher
query/         # Query dispatcher
decider/       # Pure-function event sourcing
id/            # Branded IDs
dispatcher/    # Generic dispatcher
schema/        # Schema evolution (upcasters)
snapshot/      # Snapshot support
memory/        # In-memory implementations (testing)
catalog/       # Schema registry + exporters
middleware/    # Middleware suite (logging, tracing, metrics)
signing/       # Event signing (HMAC, Ed25519)
projection/    # Projection runner (replay + live)
storage/       # SQL event store (PostgreSQL, SQLite, Turso)
otel/          # OpenTelemetry helpers
prometheus/    # OTel→Prometheus metrics bridge
listing/       # Stream listing
watermill/     # Watermill protocol adapter
pebble/        # PebbleDB event store
codec/         # Payload encoding (JSON, Raw)
turso/         # Turso database connector
cmd/cqrs-gen/  # Code generator
cmd/api-stability/  # API surface checker
```

## Testing

### Running Tests

```bash
# All modules
nix run .#test

# Single module
cd event && go test ./... -count=1

# With race detector
go test -race ./... -count=1

# With coverage
go test ./... -count=1 -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Integration Tests (Database)

Three approaches, all Docker-free, powered by Nix:

```bash
# 1. Ephemeral PostgreSQL — fastest (no VM, no Docker)
nix run .#integration-pg                          # all PG integration tests
nix run .#integration-pg -- -run TestPostgresEventStore_CRUD

# 2. NixOS VM tests — hermetic CI verification
nix build .#checks.x86_64-linux.postgres-vm -L   # PG service health
nix build .#checks.x86_64-linux.mysql-vm -L      # MySQL service health

# 3. VM launcher scripts — interactive developer use
nix run .#integration-pg-vm                       # PG VM + Go tests on host
nix run .#integration-mysql-vm                    # MySQL VM + Go tests on host
```

See [ADR-0095](docs/adr/0095-nix-based-integration-testing.md) for the rationale.

### Coverage Requirements

| Module Type  | Minimum |
| ------------ | ------- |
| Core (event) | 85%     |
| Other        | 80%     |

## Code Standards

### Key Principles

1. **Library, not framework** — Consumers import what they need
2. **Interface-first** — All core types are interfaces
3. **Strong types** — No `any` except for dialect interop
4. **Composition over inheritance** — No deep hierarchies
5. **Errors as values** — No panics, explicit error returns
6. **Context-aware** — All handlers accept `context.Context`

### Style

- Functional programming: immutability, pure functions
- Early returns over nested conditionals
- Max 350 lines/file (production), 30 lines/function
- Descriptive names over comments

### Two-Layer Pattern (Primitive + Adapter)

When a feature spans a Tier-0 primitive and a higher-tier adapter, put the
generic, schema-free logic in the primitive and the integration glue in the
adapter. Example: `codec.TranscodeToJSON` (Tier-0, no event dependency) +
`transport/http.CBORToJSONTransform` (Tier-4, composes event + codec). This
keeps the primitive reusable and the adapter thin. See ADR-0052.

## Commit Messages

Format: `type(scope): description`

Examples:

- `perf(event): remove Payload() clone`
- `test(memory): add concurrent stress benchmarks`
- `docs: update benchmark results`

## Pull Request Process

1. Run `nix run .#test` and `nix run .#lint` locally
2. Ensure tests pass with `-race`
3. Run `nix run .#check-arch` to verify architecture rules (cross-module tier/budget + intra-module packages)
4. Update docs if behavior changes
5. Request review from maintainers

## Session & Branch Discipline

**Multiple concurrent sessions committing to `master` has caused issues**
(file corruption, unexpected diffs). Recommended practices:

1. Always `git status` before starting work
2. If you see changes you didn't author, investigate before touching them
3. Commit early and often to minimize conflicts
4. Use feature branches for long-running work: `git switch -c my-feature`
5. The canonical pre-commit hook is `scripts/pre-commit.sh` (single source of
   truth), installed to `core.hooksPath` (.githooks) by `nix run .#install-hooks`
   or automatically by `nix develop`. It runs: staged-scoped `nix fmt`
   (self-fixing), BuildFlow (report-only), a whole-workspace `go build`, the
   fmt.Printf-in-production grep, the api-surface freshness check, and a staged
   `.go` syntax gate; doc-only commits skip the code gates (`.md`, `.html`, `.d2`,
   `.svg`, `.txt`, `.yaml`).

## Security & Architecture Checks

### Module Layer Validation

The project enforces a **two-layer architecture model** via `scripts/check-arch.sh`:

| Layer   | Scope                                   | Tool                                            |
| ------- | --------------------------------------- | ----------------------------------------------- |
| Layer 1 | Cross-module dependency tiers + budgets | `check-module-layers.sh` (go.mod parsing)       |
| Layer 2 | Intra-module package dependencies       | `go-arch-lint` (per-module `.go-arch-lint.yml`) |

```bash
# Full two-layer check (recommended — used in verify gate + CI)
nix run .#check-arch

# Layer 1 only (fast subset — cross-module tiers + budgets)
nix run .#check-layers
```

`check-arch` is a strict superset of `check-layers` — it runs Layer 1
internally, then Layer 2 (go-arch-lint per-module). Seven modules have
intra-module configs (`.go-arch-lint.yml`): `event`, `command`, `kv`,
`middleware`, `storage`, `catalog`, and `cmd/cqrs-lint`.

This validates that modules only depend on their allowed tier. The dependency model
is the **Seven-Tier Model** ([ADR-0046](docs/adr/0046-seven-tier-model.md),
[full reference](docs/architecture-understanding/SEVEN-TIER-MODEL.md)):

```
Tier 0 — Primitives:    id/, dispatcher/, codec/, kv/, dedup/, record/, metaengine/, flightrecorder/, retry/
Tier 1 — Core Domain:   event/, command/, query/, scheduling/, metadata/
Tier 2 — Utilities:     schema/, snapshot/, projection/, idempotency/, deriver/
Tier 3 — Aggregation:   decider/, graph/, scenario/, projectionhost/, listing/
Tier 4 — Infrastructure: storage/, storage/memory/, storage/pebble/, storage/bbolt/, signing/, encryption/,
                          otel/, middleware/, watermill/, transport/*, prometheus/, testutil/,
                          metaengine/* engines, scheduling/sqlstore/
Tier 5 — Composition:   stack/, stack/memory/, stack/sqlite/, stack/pebble/, stack/bbolt/,
                          stack/postgres/, stack/mysql/, stack/duckdb/, stack/turso/, system/
Tier 6 — Tooling:       catalog/, integration/, benchkit/, cmd/*, example/*, event/v4/eventtest/
```

Each tier may only import from its own tier or lower.

### Dependency Budgets

Each module has a maximum direct dependency limit enforced by `check-module-layers.sh`. Adding a new dependency to a module may require updating the budget in the script.

### Security Scanning

[gosec](https://github.com/securego/gosec) scans run in CI:

```bash
# Run locally via nix
nix develop -c gosec ./event/... ./command/... ./decider/...
```

CI uploads SARIF results to GitHub Security tab. Fix any findings before merging.

## Quality Gates & Nix Apps

The CI pipeline runs these gates. All are available locally via `nix run`:

```bash
# Full verification gate (build + vet + test + race + lint + api-stability + doc-check)
nix run .#verify

# Fast feedback (skips soak tests — use during development)
nix run .#verify-fast

# Parallel test execution (~4min → ~1-2min)
nix run .#verify-parallel

# Individual quality gates (all wired into CI)
nix run .#check-api-stability    # API surface golden check (no breaking changes)
nix run .#check-duplication      # clone detection (art-dupl, threshold 3, semantic)
nix run .#check-arch             # architecture rules: cross-module tiers + intra-module packages
nix run .#check-layers           # Layer 1 only (fast subset of check-arch)
nix run .#check-coverage         # coverage drift vs AGENTS.md claims

# Recovery
nix run .#sweep                  # auto-fix formatting + lint drift (run after daemon commits)
```

**Before pushing:** run `nix run .#verify` (or at minimum `nix run .#verify-fast`).

### Dependency bumps that regenerate generated assets

Bumping `templ-components` changes the generated docserver CSS — the next
`nix run .#verify` fails with `catalog/docserver/static/docs-ui.css is
stale`. The bump is not done until the asset is regenerated and committed
in the same change:

```bash
nix run .#build-docserver-css    # regenerate docs-ui.css from docs-ui.src.css
```

The same rule holds for any generated file verified against a source (go
goldens via `--update`, catalog exports, embeds): regenerate in the bump
commit, never as a follow-up — the gate red-window is otherwise indistinguishable
from a real regression.
**After the auto-commit daemon touches code:** run `nix run .#sweep` — the daemon
occasionally ships unformatted code or breaking dependency bumps (e.g. the
go-output v0.33.0 incident that broke cqrs-lint for 3+ sessions).
**When you add/remove an exported symbol:** run `cd cmd/api-stability && GOWORK=off
go run main.go -update` to regenerate the golden in the same change.

### Soak Test Environment Variables

The metaengine soak tests verify memory bounding for high-volume event streams.

| Variable          | Effect                                                                                                                                                                                                      |
| ----------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `SOAK_SKIP_10M=1` | Skips `TestSoak_MemoryBounded_10M` (~5s/25s-race). Use in CI or when the full verify gate is already running heavy parallel tests. The 50K-event `TestSoak_MemoryBounded` always runs as the smoke variant. |

The soak test uses a double `runtime.GC()` before measuring heap — this ensures
the Go scavenger returns freed spans to the OS, giving accurate retained-heap
readings instead of fragmentation noise.

## cqrs-lint — Domain-Aware Linter

The linter (`cmd/cqrs-lint`) enforces go-cqrs-lite best practices with 200+
rules across 10 categories. It auto-detects which modules a consumer uses and
adapts context-dependent rules accordingly.

```bash
# Self-lint (library mode — skips consumer-coaching rules)
nix run .#lint

# Consumer linting (run from a consumer project)
cqrs-lint ./...
cqrs-lint --scorecard ./...        # module-adoption scorecard
cqrs-lint --health-score ./...     # 0-100 health score with breakdown
cqrs-lint rules                    # list all rules
cqrs-lint explain                  # full config/preset/feature docs
cqrs-lint doctor                   # detected feature profile
cqrs-lint init                     # generate .cqrs-lint.json config
```

### Config File (`.cqrs-lint.json`)

JSONC format (comments allowed). Supports presets, rule disables, and
per-rule config overrides:

```jsonc
{
  // Preset: local-cli | production | library | library-framework | read-only | v5-ready
  "preset": "production",
  // Disable rules / per-rule config (under "rules", NOT top-level keys)
  "rules": {
    "disable": ["C008"],
    // C008 (float64-for-money) escapes — field names and whole structs:
    "c008-ignore-fields": ["CostEstimate", "PriceIndex"],
    "c008-ignore-structs": ["PricingMetrics"]
  }
}
```

### Probing the CLI safely (exit codes)

When scripting against the binary, capture the exit code BEFORE any pipe —
`$(cqrs-lint --format json | head -5)` makes `$?` carry head's status, not
the linter's:

```bash
# WRONG: rc is head's exit status
out=$(cqrs-lint --format json | head -5); rc=$?

# RIGHT: capture first, pipe after
out=$(cqrs-lint --format json); rc=$?
printf '%s\n' "$out" | head -5
```

Exit 0 = clean run; exit 1 = error-severity findings, invalid `--format`,
scorecard below `--scorecard-threshold`, stale suppressions with
`--fail-on-stale-suppressions`, or package-load errors. Binary-level pins:
`scripts/check-cqrs-lint-cli.sh`.

### Output Formats

- **Text** (default): colored, grouped by module or aggregate via `--group-by`
- **JSON**: `--format json` — machine-readable for CI integrations
- **SARIF**: `--format sarif` — GitHub Security tab integration
- **Markdown**: `--format markdown` — PR comments

### Grouping

`--group-by none|module|aggregate` controls how findings are organized.
Module groups by go.mod directory; aggregate groups by domain entity (derived
from event type prefixes + decider state types).

## Golden File Tests

Several modules use golden file tests to detect output format regressions:

```bash
# Run golden tests (verify output matches golden files)
go test ./catalog/asyncapi/... -count=1
go test ./signing/... -count=1

# Update golden files after intentional format changes
go test ./catalog/asyncapi/... -update -count=1
go test ./signing/... -update -count=1
```

## Architecture Decisions

See `docs/adr/` for recorded decisions.

## Working with AI Agents

This repo is co-developed with AI agents. Follow these rules to avoid chaos:

### Debug-print discipline

Never leave `fmt.Printf("DEBUG ...")` or `panic("DEBUG ...")` in production
code (non-test, non-cmd, non-example packages). These crash tests and pollute
output. If you need debug output, use `slog.Debug()` and remove it before
committing.

### Don't revert changes you didn't author

If you find unexpected uncommitted changes, **investigate before touching**.
Another agent or the user made those changes intentionally. Reverting them is
sabotage. The exception: obvious debug instrumentation that is actively
crashing the test suite (e.g., slice-out-of-range panics on empty payloads).

### Always format before lint directives

Run `nix fmt` BEFORE placing `//nolint` directives. The formatter (golines,
max-len: 120) reformats long lines and moves nolint comments to wrong
positions if placed first.

### Verify before declaring done

Never mark a task complete without reading the actual code path it covers.
Grep ALL documentation for related references after adding or removing public
API. Run `nix run .#test`, not just `go test` on changed modules.

## Release Process

### Per-module tagging

Each module is independently versioned via git tags. Module paths with `/v4`
suffix use semver (e.g., `event/v4.0.0`, `retry/v4.0.1`). Modules without a
version suffix (e.g., `cmd/cqrs-lint`) use `v0.x.y` pre-v1 tags.

#### Recommended: `scripts/tag-release.sh`

The release script strips local `replace` directives from the module's
`go.mod`, re-resolves requires via `go mod tidy`, verifies no pseudo-versions
remain, creates an annotated tag on the stripped go.mod, then restores the
original working tree. This ensures consumers downloading from the Go proxy
never hit "unknown revision" or filesystem-path errors from dev-only replaces.

```bash
# 1. Verify everything passes
nix run .#build && nix run .#test && nix run .#lint

# 2. Update CHANGELOG.md with a version section matching the tag version
#    (e.g., "## [4.3.2] - 2026-08-09")

# 3. Commit the CHANGELOG update

# 4. Tag the release (creates annotated tag, restores working tree after)
./scripts/tag-release.sh event v4.0.1 "Fix event payload marshaling"

# 5. Push tags (requires explicit approval)
git push origin "event/v4.0.1"

# 6. Verify Go proxy picks it up (after GitHub Actions CI passes)
GOPROXY=proxy.golang.org go list -m "github.com/larsartmann/go-cqrs-lite/event/v4@v4.0.1"
```

#### Changelog policy: root CHANGELOG only

The **root `CHANGELOG.md` is the single changelog** for every module. Per-module
`CHANGELOG.md` files are forbidden: they were tried once (catalog, benchkit,
cqrs-lint, turso/indexing) and drifted into orphans — nothing read them, and
their `[Unreleased]` sections kept describing work already shipped via module
tags (consolidated 2026-08-16). Enforcement that keeps the root honest:
`TestTagContentMatchesChangelog` (api-stability meta-test),
`scripts/check-changelog-symbols.sh` (every `pkg.Symbol` cited in the
`[Unreleased]` Added/Changed sections must exist in the api-stability golden
or repo source), and the exactly-one-`[Unreleased]` assertion in
`scripts/verify-docs.sh`.

Preview a release safely with `--dry-run` (strips + verifies + prints what
would be tagged, then restores the working tree without committing):

```bash
./scripts/tag-release.sh metaengine v4.0.0 "First release" --dry-run
```

#### Batch tagging: `scripts/batch-release.sh`

For multi-module waves, `scripts/batch-release.sh` applies the same guards
(path-vs-tag, standalone build, tree restore) to many modules in one pass:

```bash
./scripts/batch-release.sh --dry-run "event v4.0.3 Patch release" "command v4.0.1 Patch release"
./scripts/batch-release.sh "event v4.0.3 Patch release" "command v4.0.1 Patch release"
```

After pushing, smoke-check the whole wave in one command with
`--smoke-all <file>` (`<file>`: one `<module> <version>` pair per line;
stops at the first failure). SAME-BATCH LIMITATION: within one batch, a
module's `go mod tidy` resolves sibling requires to the sibling's latest
PUBLISHED tag — the sibling's tag from THIS batch does not exist yet. Cut
in dependency order across separate invocations (cut → push → next cut)
when a dependent must pin the new version; use one batch only when today's
pins are already correct.

The release tooling is smoke-tested against throwaway fixture repos by
`nix run .#check-release-scripts` (also a CI leg) — run it after touching
`scripts/tag-release.sh`, `scripts/batch-release.sh`, the retracts gate, or
any CI-gating script with a `--self-test` (`check-go-version.sh`,
`check-md-go.sh`, `calibration-gate.sh`, `check-golangci-hash.sh` — the
repo convention is that gates ship with mutation-tested self-tests).

#### Untag policy (ADR-0152): trains that no longer cut releases

**Decided 2026-10-08** ([ADR-0152](docs/adr/0152-fleet-first-module-topology-v5-dual-support.md)):
the only market is the first-party fleet, and per-train version independence
was never used. Trains with zero fleet consumers no longer tag. The
definitive list is **`scripts/untagged-trains.txt`** (one module dir per
line; the `.` row is the phantom repo-root train).

- **Untagging means STOP TAGGING.** Existing tags are never deleted and stay
  proxy-served; `versions.json` keeps recording the latest tag of an untagged
  train (it is tag truth). The README manifest marks those rows
  _(untagged per ADR-0152)_ so a frozen tag is not misread as a live train.
- **Both release scripts enforce it**: `tag-release.sh` and `batch-release.sh`
  refuse a listed train before touching anything (shared guard in
  `scripts/lib/release_common.sh`; `--dry-run` refuses too).
- **Who is on it**: the 49 zero-consumer trains of the 2026-10-08 audit, the
  root train, internal tools (`cmd/*` except `cmd/cqrs-lint`), examples, test
  suites, and the driver tier.
- **Driver tier rule — tag on first consumer**: engines, storage drivers,
  transports, and queue drivers stay untagged until a fleet app imports one.
  Capability is proven by the integration suites, not by a tag. When the
  first consumer lands, remove the train from the list **in the same commit**
  and tag from there.
- **Exception**: `cmd/cqrs-lint` keeps its release train (cross-repo
  consumers: buildflow, gomend).

#### Pre-tag checklist (multi-module wave)

Run through this before a tag wave — each item exists because a wave tripped
on it (2026-08-22: 8-tag wave, 66-module pin sweep):

1. `nix run .#verify` + `nix run .#vulncheck` green (vulncheck doubles as the
   per-module `GOWORK=off` build matrix — a pin missing a symbol fails here,
   like storage's `pgtestcontainer.AfterRun` gap did).
2. `go mod edit -require=...@<new-tag>` every dependent module's pin BEFORE
   cutting the next tag in the wave — `go mod tidy` resolves at package level
   and does NOT bump pins; missing symbols only surface at build time.
3. `GOPRIVATE=github.com/larsartmann/*` resolves siblings by direct VCS
   fetch: a tag must be PUSHED before any dependent module's tag-time tidy
   can see it — interleave cut → push → next cut.
4. Never reuse or reorder versions: `git tag -l '<module>/v4*' | sort -V |
   tail -1` and go strictly above it (semver AND ancestry must both increase).
5. After the wave: run the `GOWORK=off` build matrix over ALL swept modules;
   refresh the cqrs-lint taskmanager golden if the version set changed.
6. Drop local `replace` directives whose target now has a published tag:
   `grep -rn "=> \.\./\|=> /" --include=go.mod .`

#### GitHub Releases with CHANGELOG bodies

`release.yml` creates auto-generated (PR-based) notes. For changelog-accurate
bodies, use `scripts/create-github-releases.sh` after pushing tags — it
extracts the matching `## [version]` section from the root CHANGELOG and
creates (or updates) each GitHub Release:

```bash
git push origin "event/v4.0.1" "metaengine/v4.2.0"
./scripts/create-github-releases.sh event/v4.0.1 metaengine/v4.2.0
```

#### Retract-and-republish policy

A published Go module version is IMMUTABLE — the proxy caches it forever and
`go get` will keep resolving it. When a tag is broken (does not build,
wrong content, poisoned by a bad replace):

1. Fix forward: cut the NEXT semver above it with the fix. This is the
   default and usually the only step needed.
2. If the version is actively harmful (consumers may resolve it before
   noticing), ALSO retract it: add a `retract` block to the module's
   `go.mod` in the fix-forward version, then re-tag:

   ```go
   // skip-validate: go.mod directive, not Go source
   retract (
       // Broken standalone build — use v4.2.1.
       v4.2.0 // regression: undefined pgtestcontainer.AfterRun
   )
   ```

3. NEVER delete a tag and re-push the same version: proxies keep the old
   content, checksums diverge per client, and every cached copy becomes a
   different module than the one the tag now points at.
4. Record the retraction in the root CHANGELOG under the fix-forward
   version.
5. `nix run .#check-release-scripts` runs `check-retracts-shipped.sh`, which
   fails while a master `retract` is not yet carried by the module's newest
   tag — an unshipped retract is invisible to every consumer.

#### Manual tagging (fallback)

If `tag-release.sh` is unavailable, manual tags work but you must verify the
go.mod has no local replace directives at the tagged commit:

```bash
git tag -a "event/v4.0.1" -m "event/v4.0.1: Brief description of changes"
git cat-file -t "event/v4.0.1"  # should print "tag"
```

### CHANGELOG-to-tag constraint

The meta-test `TestTagContentMatchesChangelog` (in
`cmd/api-stability/main_test.go`) enforces that **every version section in
CHANGELOG.md has at least one corresponding module git tag**. If you add a
`## [4.3.2]` section to CHANGELOG.md but never tag any module at `v4.3.2`,
the test fails with:

> CHANGELOG has `## [4.3.2]` but zero git tags at that version — did you
> forget to tag the release?

This prevents advertising a release in the CHANGELOG without actually
publishing the code. Always tag at least one module at the version you
document in CHANGELOG.md.

### Pin-bump before tagging (multi-module waves)

`go mod tidy` does NOT bump `require` pins — it resolves at package level, so
a pin on an older tag that lacks new symbols only fails at BUILD time
(GOWORK=off standalone builds of dependent modules). Before cutting a tag in
a wave, pre-bump every dependent module's pin:

```bash
# 1. See who pins the module and at what version:
grep -rn 'github.com/larsartmann/go-cqrs-lite/<module>/v4 v' --include=go.mod . | grep -v replace

# 2. Pre-bump each dependent module's pin to the version you are about to cut:
cd <dependent-module> && go mod edit   -require=github.com/larsartmann/go-cqrs-lite/<module>/v4@v<X.Y.Z> && go mod tidy

# 3. Prove the standalone build BEFORE tagging (workspace greens hide pin gaps):
GOWORK=off go build ./... && GOWORK=off go test ./... -count=1
```

Interleave cut → push → next: with `GOPRIVATE=github.com/larsartmann/*`,
siblings resolve via DIRECT VCS fetch from origin, so a tag must be PUSHED
before any dependent module's tag-time tidy can see it. After a wave, run the
GOWORK=off build matrix over every swept module.

### GOPRIVATE / private-fetch verification

The devShell redirects `github.com/larsartmann/*` HTTPS to SSH via
`GIT_CONFIG_*` env. Outside the devShell, a VCS fetch fails with
`git ls-remote -q origin ... exit status 128` inside `~/go/pkg/mod/cache/vcs/`.
Verify the fetch path BEFORE tagging:

```bash
# Does a clean module cache resolve the module from the (pushed) tag?
GOWORK=off GOFLAGS=-mod=mod go mod download   github.com/larsartmann/go-cqrs-lite/<module>/v4@v<X.Y.Z> -x 2>&1 | tail -5

# Or clean-room go get into a throwaway module — the strongest check:
cd "$(mktemp -d)" && go mod init probe &&   go get github.com/larsartmann/go-cqrs-lite/<module>/v4@v<X.Y.Z>
```

### Critical rules

- **NEVER commit code that doesn't compile.** Run `go build ./...` before every commit.
- **NEVER push tags without running the full verification gate** (`nix run .#build && nix run .#test && nix run .#lint`).
- **ALWAYS use annotated tags** (`git tag -a`), never lightweight tags.
- **ALWAYS update CHANGELOG.md** with release notes before tagging — the version must match the tag.
- **ALWAYS update `docs/api_surface.txt`** when adding new exported symbols (`cd cmd/api-stability && GOWORK=off go run . -update`).
- **NEVER tag a module whose go.mod still has local replace directives** — use `tag-release.sh` which strips them automatically.

### Release CI

The `release.yml` workflow triggers on any tag matching `v*` or `*/v*`. It:

1. Auto-discovers all modules from `go.work`
2. Builds, tests (with `-race`), and runs `govulncheck` on each module independently (GOWORK=off)
3. Creates a GitHub Release with auto-generated notes

### GitHub Actions SHA Pinning Policy

Third-party GitHub Actions in `.github/workflows/` MUST be pinned to a
full 40-character commit SHA, not a tag or branch name:

```yaml
# GOOD — SHA-pinned (immutable, reproducible, auditable)
uses: actions/checkout@8e5e7e5cb8c3156cbe153f3146d5f156158096d5

# BAD — tag-pinned (mutable: a tag can be moved by the maintainer)
uses: actions/checkout@v4

# BAD — branch-pinned (tracks HEAD, non-reproducible)
uses: actions/checkout@main
```

**Why:** Supply-chain attacks on GitHub Actions (e.g., tj-actions/changed-files
in March 2025) demonstrate that tag-based pins are mutable and exploitable. A
compromised maintainer account can silently move a tag to a malicious commit.
SHA pins make the dependency immutable — the SHA can only change via a PR that
updates the hash, providing full audit trail.

**Exemption:** `actions/*` first-party actions from GitHub are exempt when
pinned to a major version tag (`@v4`), because GitHub's own release pipeline
governs those tags. All third-party actions (any non-`actions/` repo) MUST use
SHA pins.
