#!/usr/bin/env bash
# census-lint-configs.sh — fleet `.cqrs-lint.json` census for the owner policy
# (ADR-0170). The mechanical re-run of the 2026-11-28 hand-read report; the
# logic lives in scripts/lib/census_lint_configs.py, the violations come from
# `cqrs-lint policy --format json` (that command reads the target's config
# from --path, so the census works from any cwd).
#
# FLEET SET: every <FLEET_ROOT>/*/.cqrs-lint.json, depth exactly 1, hidden
# directories excluded, no recursion. Worktrees are NOT deduplicated; they are
# flagged `worktree_of`. See the Python module's docstring for the why.
#
# Modes:
#   default          scan -> docs/evidence/lint-config-census-<ts>.json + summary
#   --bin <path>     cqrs-lint binary (default: build ./cmd/cqrs-lint/v4)
#   --json <path>    write JSON to <path> instead of docs/evidence/
#   --latest         re-print the summary of the newest existing artifact
#   --self-test      fixture-fleet test: every fault class planted and asserted
#
# Usage:
#   scripts/census-lint-configs.sh
#   FLEET_ROOT=/somewhere/else scripts/census-lint-configs.sh
set -euo pipefail

REPO_ROOT=$(cd "$(dirname "$0")/.." && pwd)
FLEET_ROOT="${FLEET_ROOT:-$HOME/projects}"
EVIDENCE_DIR="$REPO_ROOT/docs/evidence"
LIB="$REPO_ROOT/scripts/lib/census_lint_configs.py"

MODE="scan"
JSON_OUT=""
BIN=""
while [ $# -gt 0 ]; do
	case "$1" in
	--bin)
		shift
		BIN="${1:?--bin needs a path}"
		;;
	--json)
		shift
		JSON_OUT="${1:?--json needs a path}"
		;;
	--latest) MODE="latest" ;;
	--self-test) MODE="selftest" ;;
	*)
		echo "unknown flag: $1 (see header for usage)" >&2
		exit 2
		;;
	esac
	shift
done

# resolve_bin: the given binary, or a fresh build of this repo's cqrs-lint.
resolve_bin() {
	if [ -n "$BIN" ]; then
		command -v "$BIN" >/dev/null 2>&1 || [ -x "$BIN" ] || {
			echo "cqrs-lint binary not found: $BIN" >&2
			exit 2
		}
		echo "$BIN"

		return
	fi
	local out
	out="$(mktemp -u "${TMPDIR:-/tmp}/cqrs-lint-census.XXXXXX")"
	(cd "$REPO_ROOT/cmd/cqrs-lint/v4" && GOWORK=off go build -o "$out" .) || {
		echo "could not build cqrs-lint (run inside the dev shell)" >&2
		exit 2
	}
	echo "$out"
}

case "$MODE" in
selftest)
	python3 "$LIB" --self-test
	;;
latest)
	newest="$(find "$EVIDENCE_DIR" -maxdepth 1 -name 'lint-config-census-*.json' -printf '%T@ %p\n' 2>/dev/null | sort -rn | head -1 | cut -d' ' -f2-)"
	[ -n "$newest" ] || {
		echo "no lint-config-census artifact in $EVIDENCE_DIR" >&2
		exit 1
	}
	python3 "$LIB" --summary "$newest"
	;;
scan)
	bin="$(resolve_bin)"
	out="${JSON_OUT:-$EVIDENCE_DIR/lint-config-census-$(date +%Y-%m-%d_%H-%M).json}"
	python3 "$LIB" --fleet-root "$FLEET_ROOT" --bin "$bin" --out "$out"
	;;
esac
