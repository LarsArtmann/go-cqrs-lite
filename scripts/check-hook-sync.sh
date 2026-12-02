#!/usr/bin/env bash
# check-hook-sync.sh — the pre-commit hook has one source and one installed copy.
#
# scripts/pre-commit.sh is the source; nix run .#install-hooks copies it to
# .githooks/pre-commit (core.hooksPath). The two drifted in BOTH directions on
# 2026-12-01: the installed copy carried verify-lock and the lint-config hash
# gate while the source did not, and the source had a tidy guard the copy
# lacked. Nobody could tell which one ran. This gate refuses the drift.
#
# Run: bash scripts/check-hook-sync.sh [--self-test]
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="${HOOK_SYNC_ROOT:-$(cd "$SCRIPT_DIR/.." && pwd)}"
SOURCE="$ROOT/scripts/pre-commit.sh"
INSTALLED="$ROOT/.githooks/pre-commit"

# check <source> <installed>: 0 when byte-identical, 1 with a diff otherwise.
check() {
	local source="$1" installed="$2"
	if [ ! -f "$installed" ]; then
		echo "✗ check-hook-sync: $installed is missing. Install it: nix run .#install-hooks" >&2
		return 1
	fi
	if cmp -s "$source" "$installed"; then
		echo "✓ check-hook-sync: scripts/pre-commit.sh and .githooks/pre-commit are identical"
		return 0
	fi
	echo "✗ check-hook-sync: the hook source and the installed hook differ." >&2
	echo "  source:   $source" >&2
	echo "  installed: $installed" >&2
	echo "  Fix: bash scripts/install-hooks.sh   (copies source -> installed)" >&2
	diff -u "$installed" "$source" | head -40 >&2

	return 1
}

if [ "${1:-}" = "--self-test" ]; then
	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT
	mkdir -p "$tmp/scripts" "$tmp/.githooks"
	printf '#!/usr/bin/env bash\necho hook\n' >"$tmp/scripts/pre-commit.sh"

	failed=0
	# Fault 1: a drifted installed copy MUST fail.
	cp "$tmp/scripts/pre-commit.sh" "$tmp/.githooks/pre-commit"
	printf 'echo extra\n' >>"$tmp/.githooks/pre-commit"
	if HOOK_SYNC_ROOT="$tmp" check "$tmp/scripts/pre-commit.sh" "$tmp/.githooks/pre-commit" >/dev/null 2>&1; then
		echo "self-test: a drifted installed hook must fail" >&2
		failed=1
	fi
	# Fault 2: a MISSING installed copy MUST fail WITH THE INSTALL HINT (a bare
	# cmp failure would exit 1 too, but leave the operator without the fix).
	rc=0
	out="$(HOOK_SYNC_ROOT="$tmp" check "$tmp/scripts/pre-commit.sh" "$tmp/.githooks/absent" 2>&1)" || rc=$?
	# The DIFFERENT-files message names install-hooks too, so the wording
	# "is missing" is what tells the two faults apart; pin that.
	if [ "$rc" -eq 0 ] || ! grep -q "is missing" <<<"$out" || ! grep -q "install-hooks" <<<"$out"; then
		echo "self-test: a missing installed hook must say so and name the install command" >&2
		failed=1
	fi
	# Positive control: identical files pass.
	cp "$tmp/scripts/pre-commit.sh" "$tmp/.githooks/pre-commit"
	if ! HOOK_SYNC_ROOT="$tmp" check "$tmp/scripts/pre-commit.sh" "$tmp/.githooks/pre-commit" >/dev/null 2>&1; then
		echo "self-test: identical hook files must pass" >&2
		failed=1
	fi
	if [ "$failed" -ne 0 ]; then
		echo "✗ check-hook-sync self-test FAILED" >&2
		exit 1
	fi
	echo "✓ check-hook-sync self-test passed"
	exit 0
fi

check "$SOURCE" "$INSTALLED"
