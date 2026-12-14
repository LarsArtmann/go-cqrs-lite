#!/usr/bin/env bash
# verify-docs.sh — CI assertions for documentation consistency
# Runs as part of CI to catch documentation drift before it reaches master.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
errors=0

# ── P6-29: Build must compile ──────────────────────────────────────────────
echo "=== Build check ==="
if ! nix run .#build 2>/dev/null; then
	echo "FAIL: nix run .#build failed"
	errors=$((errors + 1))
fi

# ── P6-30: Exactly one [Unreleased] in CHANGELOG.md ─────────────────────────
echo "=== CHANGELOG [Unreleased] count ==="
unreleased_count=$(grep -cE '^## \[Unreleased\]' CHANGELOG.md)
if [ "$unreleased_count" -ne 1 ]; then
	echo "FAIL: Found $unreleased_count '## [Unreleased]' sections (expected 1)"
	errors=$((errors + 1))
else
	echo "OK: exactly 1 [Unreleased] section"
fi

# ── Cordis follow-up: [Unreleased] must be the FIRST section after the header
# block ─────────────────────────────────────────────────────────────────────
# A daemon-absorbed orphan (the [Unreleased] heading re-inserted mid-file while
# a cut was in flight) still passes the exactly-one count; position pins it.
echo "=== CHANGELOG [Unreleased] position ==="
# Single-process awk instead of `grep | head -1`: under `set -o pipefail`, a
# grep|head pipe races SIGPIPE once the file outgrows the pipe buffer (observed
# 2026-10-01 on CHANGELOG.md) and aborts the whole gate with exit 141.
first_section=$(awk '/^## /{print; exit}' CHANGELOG.md)
if [ "$first_section" != "## [Unreleased]" ]; then
	echo "FAIL: first '## ' section is '${first_section}' — [Unreleased] must sit directly under the '# Changelog' header block"
	errors=$((errors + 1))
else
	echo "OK: [Unreleased] is the first section"
fi

# ── P6-31: Module count in docs matches actual ─────────────────────────────
echo "=== Module count check ==="
actual_count=$(find . -name go.mod -not -path './vendor/*' -not -path './build/*' | wc -l | tr -d ' ')
echo "actual module count: $actual_count"
# Stale literals alone (28|48|49|52) cannot catch a NEW wrong number — the
# 2026-11-08 audit found this gate echoed the actual count without using it.
# Any total go.mod-file claim in living docs must equal the repo-derived truth
# (check-canonical-facts.sh covers its own citation set; this covers the
# plain-prose phrasing in the core doc set).
count_claims=$(grep -rnoE '[0-9]+[[:space:]]*(`go\.mod`|go\.mod)[[:space:]]+files' \
	--include='*.md' \
	README.md AGENTS.md FEATURES.md CONTRIBUTING.md docs/README.md \
	docs/v4-WISHLIST.md ROADMAP.md TODO_LIST.md 2>/dev/null |
	grep -v 'archive/' || true)
bad_claims=$(printf '%s\n' "$count_claims" |
	awk -v actual="$actual_count" '
		match($0, /[0-9]+[ \t]*(`go\.mod`|go\.mod)[ \t]+files/) {
			claim = substr($0, RSTART, RLENGTH)
			num = claim
			sub(/[^0-9].*/, "", num)
			if (num + 0 != actual + 0) {
				print
			}
		}')
stale_refs=$(grep -rnE '\b(28|48|49|52)\s*(go\.mod|modules)' \
	--include='*.md' \
	README.md AGENTS.md FEATURES.md CONTRIBUTING.md docs/README.md \
	docs/v4-WISHLIST.md ROADMAP.md TODO_LIST.md 2>/dev/null |
	grep -v 'archive/' || true)
if [ -n "$bad_claims" ]; then
	echo "FAIL: total go.mod-count claims that do not match the actual count (${actual_count}):"
	echo "$bad_claims"
	errors=$((errors + 1))
elif [ -n "$stale_refs" ]; then
	echo "FAIL: Stale module count references found:"
	echo "$stale_refs"
	errors=$((errors + 1))
else
	echo "OK: all module-count claims match the actual count (${actual_count})"
fi

# ── P6-32: License in README matches LICENSE file ───────────────────────────
echo "=== License consistency check ==="
license_type=$(head -1 LICENSE | awk '{print $1}')
readme_license=$(grep -iE '^(## License|.+ (MIT|PROPRIETARY|Apache-2.0))' README.md |
	head -1 | grep -oiE '(MIT|PROPRIETARY|Apache-2.0)' | head -1 || true)
if [ -z "$readme_license" ]; then
	# Try the specific line format
	readme_license=$(grep -iE 'PROPRIETARY|MIT license' README.md | head -1 |
		grep -oiE '(MIT|PROPRIETARY|Apache-2.0)' | head -1 || true)
fi
if echo "$license_type" | grep -qi "PROPRIETARY" && echo "$readme_license" | grep -qi "PROPRIETARY"; then
	echo "OK: LICENSE file and README both say PROPRIETARY"
elif [ -z "$readme_license" ]; then
	echo "WARN: Could not determine license from README (manual check needed)"
else
	echo "FAIL: LICENSE file says '$license_type' but README says '$readme_license'"
	errors=$((errors + 1))
fi

# ── ADR index completeness ──────────────────────────────────────────────────
echo "=== ADR index completeness ==="
adr_files=$(find docs/adr -maxdepth 1 -name '0*.md' ! -name 'README.md' | wc -l)
adr_indexed=$(grep -cE '^\| \[0[0-9]+[a-z]?\]' docs/README.md || true)
if [ "$adr_files" -ne "$adr_indexed" ]; then
	echo "FAIL: $adr_files ADR files exist but only $adr_indexed are indexed in docs/README.md"
	errors=$((errors + 1))
else
	echo "OK: all $adr_files ADRs indexed in docs/README.md"
fi

# ── Error family count consistency ──────────────────────────────────────────
echo "=== Error family count consistency ==="
# go-error-family v0.10.0 has 6 families (Rejection, Conflict, Transient,
# Infrastructure, Orchestration, Corruption). Living docs must say "6-family",
# never "5-family". This check prevents split-brain after a family is added.
# Excludes: archive/ (historical), CHANGELOG (historical), docs/status/ (point-in-time),
# docs/feedback/ (historical consumer feedback), and ADR amendment notes.
stale_family=$(grep -rniE '\b5[- ]family\b|\bfive families\b|\b5 error families\b' \
	--include='*.md' . 2>/dev/null |
	grep -v '/archive/' |
	grep -v 'CHANGELOG' |
	grep -v 'docs/status/' |
	grep -v 'docs/feedback/' |
	grep -v 'docs/planning/' |
	grep -v 'Amendment.*Five Families' |
	grep -v '.git/' ||
	true)
if [ -n "$stale_family" ]; then
	echo "FAIL: Stale '5-family' references found (should be '6-family'):"
	echo "$stale_family"
	errors=$((errors + 1))
else
	echo "OK: no stale '5-family' references in living docs"
fi

# ── Skill module-existence gate (2026-11-08, brutal-audit A4) ───────────────
# Every go-cqrs-lite module path the skill docs claim as live must resolve to
# a module/package on disk unless the mentioning line marks it deleted. Closes
# the transport/http class (deleted 2026-10-17, documented as live ~3 weeks).
echo "=== Skill module-existence gate ==="
if ! bash scripts/check-skill-modules.sh; then
	echo "FAIL: skill docs claim module paths that resolve to nothing on disk"
	errors=$((errors + 1))
else
	echo "OK: all claimed module paths resolve"
fi

# ── TODO_LIST hygiene gate (2026-11-08, M22/F050) ───────────────────────────
# Done rows must be dated + fresh, no byte-identical duplicate list items
# (the 2026-11-03 sweep's debt classes as mechanical failures).
echo "=== TODO_LIST hygiene gate ==="
if ! bash scripts/check-todo-list-hygiene.sh; then
	echo "FAIL: TODO_LIST.md hygiene violations — date or delete the flagged rows"
	errors=$((errors + 1))
else
	echo "OK: TODO_LIST.md clean"
fi

# ── Echo-gate detector (2026-11-08, M22/F064-066) ──────────────────────────
# A check variable computed but only echoed is gate theater — it can never
# fail. The verify-docs module-count instance (fixed) is the reference catch;
# informational displays carry an `# echo-gate:accept` reason on the assignment.
echo "=== Echo-gate detector (scripts/) ==="
if ! bash scripts/check-echo-gates.sh; then
	echo "FAIL: scripts/ contains echo gates — branch on the flagged variables or annotate with '# echo-gate:accept <reason>'"
	errors=$((errors + 1))
else
	echo "OK: no echo gates in scripts/"
fi

# ── Summary ────────────────────────────────────────────────────────────────
echo ""
if [ "$errors" -eq 0 ]; then
	echo "✓ All documentation assertions passed"
else
	echo "✗ $errors documentation assertion(s) failed"
	exit 1
fi
