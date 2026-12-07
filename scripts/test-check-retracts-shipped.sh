#!/usr/bin/env bash
# test-check-retracts-shipped.sh — clean-dir acceptance test for
# scripts/check-retracts-shipped.sh (throwaway fixture repo; no network).
#
# 1. A retract on master that NO tag carries → gate fails (inert retract).
# 2. Tagging a release whose go.mod carries the retract → gate passes.
# 3. A module with retracts and NO tags at all → gate fails.
# 4. A /vN module tagged ONLY in the twin form (lib/v2.0.0, no lib/v2/v2.0.0):
#    the newest twin tag IS read, so a shipped retract passes (2026-12-07:
#    command/v4, storage/v4 were reported "NO tags" with years of releases).
# 5. A twin-form newest tag that lacks the retract → gate fails naming it.
# 6. A module moved after its tag (go.mod at the pre-/vN path in the tagged
#    tree) → the go.mod is located by module path and the gate passes.
#
# Run: bash scripts/test-check-retracts-shipped.sh
set -euo pipefail

GATE="$(cd "$(dirname "$0")" && pwd)/check-retracts-shipped.sh"
FAILED=0

check() {
	local name="$1"
	shift
	if "$@"; then
		echo "  ✓ PASS: $name"
	else
		echo "  ✗ FAIL: $name"
		FAILED=1
	fi
}

# fixture_repo <path> writes a tiny module (path WITHOUT /vN — v0/v1 tags)
# whose v1.0.0 tag predates any retract.
fixture_repo() {
	local root="$1"
	mkdir -p "$root/lib"

	cat >"$root/go.mod" <<'EOF'
module github.com/example/fixture

go 1.26.0
EOF

	cat >"$root/lib/go.mod" <<'EOF'
module github.com/example/fixture/lib

go 1.26.0
EOF

	git -C "$root" init -q
	git -C "$root" config user.email t@example.com
	git -C "$root" config user.name t
	local notag=(-c tag.gpgSign=false -c tag.forceSignAnnotated=false)
	git -C "$root" add -A
	git -C "$root" commit -qm init
	git "${notag[@]}" -C "$root" tag lib/v1.0.0
}

# fixture_repo_v2 <path> writes a /v2 module at lib/v2 whose ONLY tag is the
# Go-resolvable twin form (lib/v2.0.0; there is no lib/v2/v2.0.0), cut before
# any retract. Mirrors command/v4 (command/v4.7.0 .. command/v4.14.2).
fixture_repo_v2() {
	local root="$1"
	mkdir -p "$root/lib/v2"

	cat >"$root/go.mod" <<'EOF'
module github.com/example/fixture

go 1.26.0
EOF

	cat >"$root/lib/v2/go.mod" <<'EOF'
module github.com/example/fixture/lib/v2

go 1.26.0
EOF

	git -C "$root" init -q
	git -C "$root" config user.email t@example.com
	git -C "$root" config user.name t
	local notag=(-c tag.gpgSign=false -c tag.forceSignAnnotated=false)
	git -C "$root" add -A
	git -C "$root" commit -qm init
	git "${notag[@]}" -C "$root" tag lib/v2.0.0
}

TMPROOT="$(mktemp -d)"
trap 'rm -rf "$TMPROOT"' EXIT

echo "━━━ Test 1: retract on master, no release ships it → FAIL ━━━"
fixture_repo "$TMPROOT/t1"
cat >>"$TMPROOT/t1/lib/go.mod" <<'EOF'
retract v1.0.0 // poisoned build
EOF
out="$(cd "$TMPROOT/t1" && bash "$GATE" 2>&1)" && rc=0 || rc=$?
check "gate exits nonzero on the unshipped retract" test "$rc" -ne 0
check "gate names the newest tag lacking the retract" bash -c "printf '%s' \"\$0\" | grep -q 'missing from lib/v1.0.0'" "$out"
check "gate points at the inert retract" bash -c "printf '%s' \"\$0\" | grep -q 'inert until a release ships them'" "$out"

echo "━━━ Test 2: a tagged release carrying the retract → PASS ━━━"
fixture_repo "$TMPROOT/t2"
cat >>"$TMPROOT/t2/lib/go.mod" <<'EOF'
retract v1.0.0 // poisoned build
EOF
git -C "$TMPROOT/t2" add -A
git -C "$TMPROOT/t2" -c user.email=t@example.com -c user.name=t commit -qm ship-retract
git -C "$TMPROOT/t2" -c tag.gpgSign=false -c tag.forceSignAnnotated=false tag lib/v1.0.1
if (cd "$TMPROOT/t2" && bash "$GATE" >/dev/null 2>&1); then
	echo "  ✓ PASS: gate passes once a release ships the retract"
else
	echo "  ✗ FAIL: gate should pass when the newest tag carries the retract"
	FAILED=1
fi

echo "━━━ Test 3: retracts on a never-tagged module → FAIL ━━━"
fixture_repo "$TMPROOT/t3"
mkdir -p "$TMPROOT/t3/fresh"
cat >"$TMPROOT/t3/fresh/go.mod" <<'EOF'
module github.com/example/fixture/fresh

go 1.26.0

retract v0.9.0
EOF
git -C "$TMPROOT/t3" add -A
git -C "$TMPROOT/t3" commit -qm fresh
out="$(cd "$TMPROOT/t3" && bash "$GATE" 2>&1)" && rc=0 || rc=$?
check "gate exits nonzero for a tagless module" test "$rc" -ne 0
check "gate explains that nothing ships the retracts" bash -c "printf '%s' \"\$0\" | grep -q 'NO tags'" "$out"

echo "━━━ Test 4: twin-form-only tags (lib/v2.0.0, no lib/v2/v2.0.0) → shipped retract passes ━━━"
fixture_repo_v2 "$TMPROOT/t4"
cat >>"$TMPROOT/t4/lib/v2/go.mod" <<'EOF'
retract v2.0.0 // poisoned build
EOF
git -C "$TMPROOT/t4" add -A
git -C "$TMPROOT/t4" -c user.email=t@example.com -c user.name=t commit -qm ship-retract
git -C "$TMPROOT/t4" -c tag.gpgSign=false -c tag.forceSignAnnotated=false tag lib/v2.1.0
if (cd "$TMPROOT/t4" && bash "$GATE" >/dev/null 2>&1); then
	echo "  ✓ PASS: gate passes once a twin-form release ships the retract"
else
	echo "  ✗ FAIL: gate must read twin-form tags (it reported NO tags)"
	FAILED=1
fi

echo "━━━ Test 5: twin-form newest tag lacking the retract → FAIL naming that tag ━━━"
fixture_repo_v2 "$TMPROOT/t5"
cat >>"$TMPROOT/t5/lib/v2/go.mod" <<'EOF'
retract v2.0.0 // poisoned build
EOF
out="$(cd "$TMPROOT/t5" && bash "$GATE" 2>&1)" && rc=0 || rc=$?
check "gate exits nonzero on a retract no twin-form tag ships" test "$rc" -ne 0
check "gate names the twin-form newest tag" bash -c "printf '%s' \"\$0\" | grep -q 'missing from lib/v2.0.0'" "$out"
check "gate no longer says NO tags for a twin-form module" bash -c "! printf '%s' \"\$0\" | grep -q 'NO tags'" "$out"

echo "━━━ Test 6: module moved after its tag (dir-form tag lib/v2/v2.0.1, go.mod at lib/go.mod there) → PASS ━━━"
mkdir -p "$TMPROOT/t6/lib"
cat >"$TMPROOT/t6/go.mod" <<'EOF'
module github.com/example/fixture

go 1.26.0
EOF
cat >"$TMPROOT/t6/lib/go.mod" <<'EOF'
module github.com/example/fixture/lib/v2

go 1.26.0

retract v2.0.0 // poisoned build
EOF
git -C "$TMPROOT/t6" init -q
git -C "$TMPROOT/t6" config user.email t@example.com
git -C "$TMPROOT/t6" config user.name t
git -C "$TMPROOT/t6" add -A
git -C "$TMPROOT/t6" commit -qm old-layout
git -C "$TMPROOT/t6" -c tag.gpgSign=false -c tag.forceSignAnnotated=false tag lib/v2/v2.0.1
mkdir -p "$TMPROOT/t6/lib/v2"
git -C "$TMPROOT/t6" mv lib/go.mod lib/v2/go.mod
out="$(cd "$TMPROOT/t6" && bash "$GATE" 2>&1)" && rc=0 || rc=$?
if [ "$rc" -eq 0 ]; then
	echo "  ✓ PASS: go.mod located by module path in the tagged tree"
else
	echo "  ✗ FAIL: gate must read the pre-move go.mod; output: $out"
	FAILED=1
fi

if [ "$FAILED" -eq 0 ]; then
	echo ""
	echo "All check-retracts-shipped acceptance tests passed."
	exit 0
else
	echo ""
	echo "Some check-retracts-shipped acceptance tests FAILED."
	exit 1
fi
