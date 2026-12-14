#!/usr/bin/env bash
# check-depguard.sh — Detects dependencies in go.mod files that are missing
# from the depguard allow list in .golangci.yml.
#
# Problem: dependencies are only added to .golangci.yml AFTER lint fails.
# This script catches the gap proactively, before the developer hits a
# confusing depguard error.
#
# Usage: bash scripts/check-depguard.sh
# Exit: 0 if all go.mod requires are in the depguard allow list, 1 otherwise.

set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

# ── Extract allowed prefixes from .golangci.yml depguard section ──────────
#
# The allow list looks like:
#   depguard:
#     rules:
#       Main:
#         allow:
#           - $gostd
#           - github.com/larsartmann/go-cqrs-lite
#           - ...
#
# We extract everything after "- " in the allow block, skipping $gostd
# (handled separately — stdlib packages have no domain prefix).

# If depguard is explicitly disabled in the config, there is no allow list to
# check. Report the situation and exit cleanly -- but LOUDLY, so the disabled
# gate is a visible decision, not silent rot. Re-enable depguard under
# linters.settings (with its allow list) to bring this gate back to life.
if grep -Eq '^[[:space:]]+disable:' .golangci.yml && grep -Eq '^[[:space:]]+- depguard[[:space:]]*$' .golangci.yml; then
	echo "NOTICE: depguard is disabled in .golangci.yml -- dependency-budget gate SKIPPED."
	echo "        This weakens per-module dependency enforcement (check-arch layers still apply)."
	echo "        Restore linters.settings.depguard and remove depguard from linters.disable to re-enable."
	exit 0
fi

# Self-heal the auto-commit corruption class (the block keeps getting deleted
# wholesale — six incidents through 2026-09-18) before extracting: a missing
# block is restored from the pinned golden, and golden freshness is enforced
# (partial shrinkage still fails here — that needs a human decision).
bash scripts/restore-depguard.sh

ALLOW_FILE=$(mktemp)
trap 'rm -f "$ALLOW_FILE"' EXIT

# Extract the depguard allow list. Indentation-tolerant awk (the 2026-08
# reformat moved items from 12 to 20+ spaces; hard-coded columns kept
# silently breaking). Understands both the v1 map form (rules.Main.allow)
# and the v2 list form (- name: ... / allow:). Skips $gostd (stdlib has no
# domain prefix), blank lines, and comments; stops at the dedent.
awk '
  {
    match($0, /[^ \t]/)
    ind = (RSTART == 0) ? 99999 : RSTART - 1
  }
  !in_depguard && /^[\t ]*depguard:/ { in_depguard = 1; next }
  in_depguard && !in_allow && /^[\t ]*allow:/ { in_allow = 1; allow_ind = ind; next }
  in_allow {
    if (ind == 99999) next
    if ($0 ~ /^[\t ]*#/) next
    if (ind <= allow_ind) exit
    line = $0
    sub(/^[\t ]*- /, "", line)
    if (line != "$gostd") print line
  }
' .golangci.yml >"$ALLOW_FILE"

if [ ! -s "$ALLOW_FILE" ]; then
	echo "ERROR: could not extract depguard allow list from .golangci.yml" >&2
	exit 1
fi

echo "Allowed prefixes ($(wc -l <"$ALLOW_FILE") entries):"
sed 's/^/  /' "$ALLOW_FILE"
echo ""

# ── Collect all direct (non-indirect) requires from every go.mod ──────────
#
# Direct requires look like:
#   github.com/foo/bar v1.2.3
# Indirect ones have " // indirect" suffix — we skip those.

REQUIRES_FILE=$(mktemp)
trap 'rm -f "$ALLOW_FILE" "$REQUIRES_FILE"' EXIT

find . -name go.mod -not -path './vendor/*' -not -path './build/*' -print0 |
	while IFS= read -r -d '' modfile; do
		# Extract require block entries (not indirect).
		awk '
      /^require \(/ { in_block = 1; next }
      in_block && /^\)/ { in_block = 0; next }
      in_block && !/\/\/ indirect/ && /^\t/ { print $1 }
      /^require / && !/\/\// && !/\(/ { print $2 }
    ' "$modfile"
	done | sort -u >"$REQUIRES_FILE"

# ── Check each require against the allow list ─────────────────────────────
#
# A require matches if it starts with any allowed prefix (prefix match,
# same as depguard's behavior). Stdlib packages (no dot in first path
# segment) are always allowed.

MISSING=0
while IFS= read -r dep; do
	[ -z "$dep" ] && continue

	# Skip stdlib (no dot in first segment = no domain).
	first_seg="${dep%%/*}"
	if [[ "$first_seg" != *.* ]]; then
		continue
	fi

	# Check against allow list.
	if ! grep -qF "$dep" "$ALLOW_FILE" 2>/dev/null; then
		# Try prefix match: does any allowed entry match as a prefix?
		matched=0
		while IFS= read -r prefix; do
			if [[ "$dep" == "$prefix"* ]]; then
				matched=1
				break
			fi
		done <"$ALLOW_FILE"

		if [ "$matched" -eq 0 ]; then
			echo "MISSING from depguard allow list: $dep"
			MISSING=$((MISSING + 1))
		fi
	fi
done <"$REQUIRES_FILE"

echo ""
if [ "$MISSING" -gt 0 ]; then
	echo "FAIL: $MISSING dependencies in go.mod files are not in the depguard allow list."
	echo "Fix: add them to .golangci.yml under depguard.rules.Main.allow"
	exit 1
fi

TOTAL_REQUIRES=$(wc -l <"$REQUIRES_FILE") # echo-gate:accept informational — count in the OK summary; coverage verdict branches elsewhere
echo "OK: all $TOTAL_REQUIRES unique direct dependencies are covered by the depguard allow list."
