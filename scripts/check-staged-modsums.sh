#!/usr/bin/env bash
# check-staged-modsums.sh — pre-commit tidy gate for the modules a commit stages.
#
# Runs `GOWORK=off go mod tidy -diff` (what the CI tidy gate, check-modsums.sh,
# runs over all modules) in every module whose go.mod or go.sum is staged. One
# `go work sync` in the real tree leaves 101 of 106 modules untidy (measured
# 2026-12-01), and until now that only surfaced in CI; this gate names the
# polluted modules at commit time, with the repair. A staged go.work moves the
# whole workspace, so every module is checked then.
#
# Source scripts/go-env.sh first: the gate runs the go binary on PATH, and the
# toolchain decides what "tidy" means (gotchas-module-management.md).
#
# Run: bash scripts/check-staged-modsums.sh [--self-test]
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="${STAGED_MODSUMS_ROOT:-$(cd "$SCRIPT_DIR/.." && pwd)}"

fail() {
	echo "✗ check-staged-modsums FAILED: $*" >&2
	exit 1
}

if [[ "${1:-}" == "--self-test" ]]; then
	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT
	git -C "$tmp" init -q
	git -C "$tmp" config user.email selftest@example.com
	git -C "$tmp" config user.name selftest
	mkdir "$tmp/mod"
	cat >"$tmp/mod/go.mod" <<'EOF'
module example.com/mod

go 1.27
EOF
	cat >"$tmp/mod/main.go" <<'EOF'
package main

func main() {}
EOF
	(cd "$tmp/mod" && GOWORK=off go mod tidy)
	git -C "$tmp" add -A
	git -C "$tmp" commit -qm "fixture"

	# A commit that stages no dependency file is not slowed down or blocked.
	echo "# note" >"$tmp/README.md"
	git -C "$tmp" add README.md
	STAGED_MODSUMS_ROOT="$tmp" bash "$0" >/dev/null 2>&1 ||
		fail "self-test: a commit without dependency files failed the gate"

	# Expect failure: a stray module-graph hash line, the go-work-sync shape.
	echo 'example.com/stray v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=' >>"$tmp/mod/go.sum"
	git -C "$tmp" add mod/go.sum
	if STAGED_MODSUMS_ROOT="$tmp" bash "$0" >/dev/null 2>&1; then
		fail "self-test: the staged stray go.sum line did not trip the gate"
	fi

	# Green control: the module tidied again.
	(cd "$tmp/mod" && GOWORK=off go mod tidy)
	git -C "$tmp" add mod/go.sum
	STAGED_MODSUMS_ROOT="$tmp" bash "$0" >/dev/null 2>&1 ||
		fail "self-test: the tidied module still failed the gate"
	git -C "$tmp" commit -qm "tidy"

	# Expect failure again through the go.work route: a staged go.work checks
	# every module, so a stray line in an UNSTAGED module is caught too.
	echo 'example.com/stray v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=' >>"$tmp/mod/go.sum"
	printf 'go 1.27\n\nuse ./mod\n' >"$tmp/go.work"
	# -f: a global gitignore may ignore go.work; the fixture must stage it.
	git -C "$tmp" add -f go.work
	if STAGED_MODSUMS_ROOT="$tmp" bash "$0" >/dev/null 2>&1; then
		fail "self-test: a staged go.work did not widen the gate to every module"
	fi
	git -C "$tmp" commit -qm "go.work"

	# Expect failure for a MODIFIED dependency file too: the parent already
	# carries one stray line, the staged change adds a second.
	(cd "$tmp/mod" && GOWORK=off go mod tidy)
	echo 'example.com/stray v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=' >>"$tmp/mod/go.sum"
	git -C "$tmp" add mod/go.sum
	git -C "$tmp" commit -qm "stray line at HEAD"
	echo 'example.com/other v1.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=' >>"$tmp/mod/go.sum"
	git -C "$tmp" add mod/go.sum
	if STAGED_MODSUMS_ROOT="$tmp" bash "$0" >/dev/null 2>&1; then
		fail "self-test: a modified go.sum with a new stray line did not trip the gate"
	fi

	echo "✓ check-staged-modsums self-test green"
	exit 0
fi

# ── the modules to check ─────────────────────────────────────────────────────
staged="$(git -C "$ROOT" diff --cached --name-only --diff-filter=ACMR || true)"

modules="$(
	echo "$staged" |
		grep -E '(^|/)go\.(mod|sum)$' |
		sed -E 's#^#./#; s#/go\.(mod|sum)$##' |
		sort -u || true
)"

if echo "$staged" | grep -qxE 'go\.work(\.sum)?'; then
	modules="$(cd "$ROOT" && find . -name go.mod -not -path '*/vendor/*' -not -path './build/*' | sed -E 's#/go\.mod$##' | sort -u)"
fi

if [[ -z "$modules" ]]; then
	echo "✓ check-staged-modsums: no dependency files staged, nothing to check"
	exit 0
fi

# ── the gate ──────────────────────────────────────────────────────────────────
checked=0
failed=()
while IFS= read -r mod; do
	[[ -f "$ROOT/$mod/go.mod" ]] || continue
	checked=$((checked + 1))
	if ! out="$(cd "$ROOT/$mod" && GOWORK=off go mod tidy -diff 2>&1)"; then
		failed+=("${mod#./}")
		echo "❌ ${mod#./}: go.mod/go.sum not tidy (cold-cache builds will fail)"
		echo "$out" | head -10
		echo ""
	fi
done <<<"$modules"

if ((${#failed[@]} > 0)); then
	echo "✗ check-staged-modsums: ${#failed[@]} of $checked staged module(s) not tidy: ${failed[*]}" >&2
	echo "  Repair: GOWORK=off go mod tidy in each named module (in ALL modules after a" >&2
	echo "  \`go work sync\`, which rewrites every go.mod and go.sum), then run" >&2
	echo "  \`bash scripts/check-modsums.sh\` and re-stage." >&2
	exit 1
fi

echo "✓ check-staged-modsums: $checked staged module(s) tidy"
