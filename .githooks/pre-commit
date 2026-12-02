#!/usr/bin/env bash
set -euo pipefail

# Pre-commit checks for go-cqrs-lite, THE canonical hook chain.
#
# Reconciliation (2026-09-18, TODO "pre-commit hook hardening"): this script is
# the single source of truth. It is installed to `$(git config core.hooksPath
# || echo .git/hooks)/pre-commit` by `nix run .#install-hooks` (hooksPath is
# .githooks on machines that ran `nix develop`). The old BuildFlow-heredoc
# installer wrote .git/hooks/pre-commit directly, which core.hooksPath made
# silently dead, BuildFlow is now CHAINED below instead of owning the file,
# so `buildflow precommit install` can no longer wipe the repo gates.
#
# Install/update with: nix run .#install-hooks

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

# Mandatory disk-backed cache env chain (docs/agents/gowork-modes.md), go
# builds inside the hook otherwise land on default caches that ENOSPC-rot.
# Forced overrides via scripts/go-env.sh (T05): the ambient session env can
# carry GOTOOLCHAIN=local (nixpkgs Go wrapper) and caches on a full
# /mnt/buildcache — the old `${VAR:-default}` form let those poison the
# hook's build leg (the 2026-09-22 --no-verify class).
source "$ROOT/scripts/go-env.sh"

# Advisory verify-window lock (W3 Q5): serialize the hook chain against
# verify/release windows. Waits up to 60s (daemons release quickly) instead
# of failing the commit; VERIFY_LOCK=0 opts out.
source "$ROOT/scripts/lib/verify-lock.sh"
if ! verify_lock_acquire 60; then
	echo "WARNING: verify window active; proceeding without the advisory lock (VERIFY_LOCK=0 silences)"
fi

staged() {
	git diff --cached --name-only --diff-filter=ACMR | grep -E "$1" || true
}

mapfile -t STAGED_LIST < <(git diff --cached --name-only --diff-filter=ACMR || true)
STAGED_ALL="$(printf '%s\n' "${STAGED_LIST[@]}")"
STAGED_NON_DOC=$(echo "$STAGED_ALL" | grep -vE '\.(md|html|d2|svg|txt|yaml|yml)$' || true)

# ── Formatter: staged-scoped, self-fixing ───────────────────────────────────
# Formats ONLY the staged files, then re-stages the results: honest commits in
# multi-writer trees no longer fail on other sessions' in-flight files (the
# old whole-tree `git diff --quiet` gate forced --no-verify in exactly that
# scenario). No staged files (empty commit) skips the pass.
if [ "${#STAGED_LIST[@]}" -gt 0 ]; then
	echo "==> nix fmt (staged files only: ${#STAGED_LIST[@]} file(s))"
	if ! nix fmt -- "${STAGED_LIST[@]}" >/dev/null; then
		echo "ERROR: nix fmt failed on staged files. Fix formatter errors and retry."
		exit 1
	fi

	REFORMATTED=$(git diff --name-only -- "${STAGED_LIST[@]}" || true)
	if [ -n "$REFORMATTED" ]; then
		echo "    formatter re-wrote: $(echo "$REFORMATTED" | tr '\n' ' ')"

		mapfile -t REF_LIST <<<"$REFORMATTED"
		git add -- "${REF_LIST[@]}"
	fi
fi

if [ -z "$STAGED_NON_DOC" ]; then
	echo "==> Doc-only commit: skipping code gates (BuildFlow, build, api-surface)"
	echo "✅ Pre-commit checks passed"
	exit 0
fi

# ── BuildFlow quality signal (chained, report-only) ─────────────────────────
# Runs the fleet-standard detect→repair→verify loop in pre-commit mode when
# the binary is available (nix develop). REPORT-ONLY by decision (2026-09-18):
# its findings are tree-wide, not staged-scoped, and this repo carries
# AGENTS.md-documented known false positives (gomod-check mixed-requires,
# nix-checker flake-input oscillation, structure findings on pre-existing
# artifacts), so blocking here forces --no-verify, the exact failure mode
# this hardening batch removes. The repo gates below are the blocking layer;
# CI plus `buildflow --fix` own the authoritative fleet pass.
if command -v buildflow >/dev/null 2>&1; then
	echo "==> BuildFlow pre-commit checks (max-time: 300s; report-only)"
	buildflow --build-mode pre-commit --staged-only --max-time 300s ||
		echo "WARNING: BuildFlow reported findings (see above). Address with 'buildflow --fix' when they are yours."
fi

echo "==> Building all modules (catches broken-code commits, incl. auto-commit daemon)"
# Compile-check the whole workspace before allowing a commit. This is the gate
# that prevents the auto-commit daemon (or a human) from shipping code that does
# not build, the recurring "stale GREEN" / broken-daemon-commit class of failure.
if ! go build -tags "goexperiment.jsonv2" ./...; then
	echo "ERROR: go build failed. Fix compile errors before committing."
	exit 1
fi

echo "==> Checking for fmt.Printf in production code"
# Allow fmt.Printf in tests, examples, generated/testdata files, and cmd tooling.
if grep -R 'fmt\.Printf' --include='*.go' . |
	grep -v '_test.go' |
	grep -v '/example/' |
	grep -v '/demo/' |
	grep -v '/testdata/' |
	grep -v '/cmd/' |
	grep -v 'doc.go'; then
	echo "ERROR: fmt.Printf found in production code (allowed in tests/examples/cmd/doc comments)"
	exit 1
fi

echo "==> Checking api_surface.txt is up to date"
if ! (cd cmd/api-stability/v4 && GOWORK=off go run -tags "goexperiment.jsonv2" .); then
	echo "ERROR: docs/api_surface.txt is stale. Run: cd cmd/api-stability/v4 && GOWORK=off go run -tags 'goexperiment.jsonv2' . --update"
	exit 1
fi

echo "==> Syntax gate: staged .go files must parse and be gofmt-clean"
bash scripts/check-staged-go.sh

# ── Lint-config self-heal: fires when the config itself is staged ───────────
# The auto-commit corruption class (gci re-added / depguard block deleted,
# seven incidents through 2026-09-18) is repaired IN this hook and the repair
# is re-staged, so a commit that carries the config always carries the
# known-good shape.
if [ -n "$(staged '^\.golangci\.yml$')" ]; then
	echo "==> Lint-config self-heal (commit touches .golangci.yml)"
	bash scripts/check-formatters.sh
	bash scripts/restore-depguard.sh

	REPAIRED=$(git diff --name-only -- .golangci.yml || true)
	if [ -n "$REPAIRED" ]; then
		echo "    self-heal repaired .golangci.yml, re-staging"
		git add .golangci.yml
	fi

	echo "==> Lint-config hash golden (corruption tripwire)"
	if ! bash scripts/check-golangci-hash.sh; then
		echo "       intentional change? re-pin and re-stage BOTH files, then retry:"
		echo "         scripts/check-golangci-hash.sh --update && git add .golangci.yml scripts/golangci-config-hash.golden.txt"
		exit 1
	fi
	if [ -n "$(staged '^scripts/golangci-config-hash\.golden\.txt$')" ]; then
		if ! bash scripts/check-golangci-hash.sh; then
			echo "ERROR: golden staged but does not match .golangci.yml. Re-pin: scripts/check-golangci-hash.sh --update"
			exit 1
		fi
	fi
fi

if [ -n "$(staged 'scripts/.*\.sh$')" ]; then
	echo "==> shellcheck on scripts/ (commit touches scripts/)"
	# nix-shell needs NIX_PATH (a channel); the flake registry resolves
	# nixpkgs# without one, so fall back to `nix shell` when the channel is
	# absent (2026-11-09: bare checkouts hit "file 'nixpkgs' was not found").
	if ! nix-shell -p shellcheck --run 'shellcheck scripts/*.sh scripts/lib/*.sh' 2>/dev/null; then
		if ! nix shell nixpkgs#shellcheck -c shellcheck scripts/*.sh scripts/lib/*.sh; then
			echo "ERROR: shellcheck findings in scripts (repo gate is zero findings)"
			exit 1
		fi
	fi
fi

if [ -n "$(staged 'go\.(mod|work|sum)$|flake\.nix$')" ]; then
	echo "==> Workspace sync check (go.work ↔ flake.nix)"
	if ! bash scripts/check-workspace-sync.sh; then
		echo "ERROR: go.work and flake.nix testModules are out of sync. Add the module to flake.nix testModules, or drop it from go.work with 'go work edit -dropuse ./<module>'."
		echo "       Never run 'go work sync' in the real tree: it rewrites every go.mod and go.sum and leaves the tidy gate red."
		exit 1
	fi
fi

if [ -n "$(staged 'go\.(mod|work|sum)$')" ]; then
	echo "==> Staged-module tidy check (go.mod/go.sum)"
	if ! bash scripts/check-staged-modsums.sh; then
		echo "ERROR: a staged go.mod/go.sum is not tidy. Repair as the lines above say, then re-stage."
		exit 1
	fi
fi

# The hook edits itself: refuse a commit whose hook source is staged without
# the installed copy re-synced (scripts/check-hook-sync.sh).
if [ -n "$(staged '^scripts/pre-commit\.sh$')" ]; then
	echo "==> Hook sync check (commit touches scripts/pre-commit.sh)"
	if ! bash scripts/check-hook-sync.sh; then
		echo "ERROR: edit scripts/pre-commit.sh, then run: bash scripts/install-hooks.sh"
		exit 1
	fi
fi

if [ -n "$(staged 'go\.mod$')" ]; then
	echo "==> Version drift check (commit touches go.mod)"
	if ! bash scripts/check-version-drift.sh; then
		echo "ERROR: module version pins drifted. Run: nix run .#pin-sweep"
		exit 1
	fi

	echo "==> Replace-directives check (commit touches go.mod)"
	if ! bash scripts/check-replace-directives.sh; then
		echo "ERROR: replace directives are not sibling-local. Run: nix run .#check-replace-directives"
		exit 1
	fi
fi

if [ -n "$(staged 'flake\.nix$|^scripts/check-module-layers\.sh$')" ] ||
	[ -n "$(git diff --cached --name-only --diff-filter=AD -- '*/go.mod' | head -1)" ]; then
	echo "==> Module-layers check (flake.nix / layer script / module set changed)"
	if ! bash scripts/check-module-layers.sh; then
		echo "ERROR: module layer classification drifted. See scripts/check-module-layers.sh"
		exit 1
	fi
fi

if [ -n "$(staged '^CHANGELOG\.md$')" ]; then
	echo "==> CHANGELOG symbol citations"
	if ! bash scripts/check-changelog-symbols.sh; then
		echo "ERROR: CHANGELOG [Unreleased] cites pkg.Symbol entries that do not exist"
		exit 1
	fi
fi

echo "✅ Pre-commit checks passed"
