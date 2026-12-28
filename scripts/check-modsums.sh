#!/usr/bin/env bash
# check-modsums.sh — per-module `go mod tidy -diff` gate, with a repair mode.
#
# Kills the missing-go.sum-hash class at the root: a go.mod edited without a
# matching go.sum update builds fine under a warm module cache but fails in
# any cold-cache consumer or CI leg. `go mod tidy -diff` asserts go.mod and
# go.sum are exactly what the module graph requires WITHOUT writing anything,
# so the gate cannot paper over drift the way a writing tidy would.
#
# --fix is the documented cure for the workspace-mode go.sum wave
# (docs/agents/gotchas-module-management.md): a GOWORK-active build or test
# adds unneeded `X/go.mod h1:` lines to every member module's go.sum. It runs
# `GOWORK=off go mod tidy` in each untidy module with the go on PATH (the
# flake app pins the dev-shell toolchain) and commits nothing.
#
# Run: nix run .#check-modsums                 # gate: exit 1 on an untidy module
#      nix run .#check-modsums -- --fix        # repair: tidy each untidy module in place
#      bash scripts/check-modsums.sh --self-test
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Test seam (the CALIB_GATE_LOADAVG_FILE pattern): where to look for modules.
REPO_ROOT="${CHECK_MODSUMS_ROOT:-$(cd "$SCRIPT_DIR/.." && pwd)}"
FIX=0
UNCLEAN=0
FIXED=0
CHECKED=0
SELF_TEST_TMP=""

usage() {
	cat <<'EOF'
usage: scripts/check-modsums.sh [--fix]
       scripts/check-modsums.sh --self-test

  (no flag)   gate: exit 1 when any module's go.mod/go.sum is not what `go mod tidy` would write
  --fix       repair: run `GOWORK=off go mod tidy` in every untidy module, then report
  --self-test hermetic fixture suite
EOF
}

# tidy_diff <module-dir>: what `go mod tidy` would change; exit 1 when untidy.
tidy_diff() {
	(cd "$1" && GOWORK=off go mod tidy -diff 2>&1)
}

# tidy_write <module-dir>: `go mod tidy` in place.
tidy_write() {
	(cd "$1" && GOWORK=off go mod tidy 2>&1)
}

# scan: one pass over every module below the current directory.
scan() {
	local gomod moddir out
	while IFS= read -r gomod; do
		moddir="$(dirname "$gomod")"
		CHECKED=$((CHECKED + 1))
		if out="$(tidy_diff "$moddir")"; then
			continue
		fi
		if [ "$FIX" = 0 ]; then
			UNCLEAN=$((UNCLEAN + 1))
			echo "❌ $moddir: go.mod/go.sum not tidy (cold-cache builds will fail)"
			printf '%s\n' "$out" | head -20 || true
			echo ""
		elif out="$(tidy_write "$moddir")"; then
			FIXED=$((FIXED + 1))
			echo "🔧 $moddir: tidied"
		else
			UNCLEAN=$((UNCLEAN + 1))
			echo "❌ $moddir: go mod tidy failed"
			printf '%s\n' "$out" | head -20 || true
			echo ""
		fi
	done < <(find . -name go.mod -not -path './vendor/*' -not -path './build/*' | sort)
}

# gate: scan, print the verdict, return the exit code.
gate() {
	scan
	if [ "$UNCLEAN" -ne 0 ]; then
		if [ "$FIX" = 1 ]; then
			echo "❌ check-modsums: $UNCLEAN of $CHECKED modules still not tidy after go mod tidy ($FIXED repaired); read the errors above"
		else
			echo "❌ check-modsums: $CHECKED modules checked, $UNCLEAN not tidy — repair: nix run .#check-modsums -- --fix"
		fi
		return 1
	fi
	if [ "$FIX" = 1 ] && [ "$FIXED" -gt 0 ]; then
		echo "🔧 check-modsums: tidied $FIXED of $CHECKED modules (go.mod/go.sum rewritten in place, nothing committed)"
	else
		echo "✅ check-modsums: $CHECKED modules tidy (go.mod/go.sum complete for cold cache)"
	fi
}

# self_test: throwaway module trees, every leg pinned by exit code and output.
# No network (GOPROXY=off): the fixture resolves through a local replace only.
self_test() {
	local self tmp root broken sum_before fails=0 rc out
	self="$SCRIPT_DIR/$(basename "$0")"
	tmp="$(mktemp -d)"
	SELF_TEST_TMP="$tmp"
	trap 'rm -rf -- "${SELF_TEST_TMP:-}"' EXIT
	root="$tmp/repo"
	broken="$tmp/broken"
	mkdir -p "$root/a" "$root/b" "$root/vendor/v" "$root/build/skip" "$broken/c"
	printf 'module example.com/x/a\n\ngo 1.27\n\nrequire example.com/x/b v0.0.0\n\nreplace example.com/x/b => ../b\n' >"$root/a/go.mod"
	printf 'package a\n\nimport _ "example.com/x/b"\n' >"$root/a/a.go"
	printf 'example.com/x/b v0.0.0/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n' >"$root/a/go.sum"
	printf 'module example.com/x/b\n\ngo 1.27\n' >"$root/b/go.mod"
	printf 'package b\n' >"$root/b/b.go"
	printf 'module example.com/x/skipme\n\ngo 1.27\n' >"$root/vendor/v/go.mod"
	printf 'module example.com/x/skipme\n\ngo 1.27\n' >"$root/build/skip/go.mod"
	printf 'module example.com/x/c\n\ngo 1.27\n\nrequire example.com/x/missing v0.0.0\n' >"$broken/c/go.mod"
	printf 'package c\n\nimport _ "example.com/x/missing"\n' >"$broken/c/c.go"

	# run <root> <args...>: the script as a subprocess over a fixture root; sets rc and OUT.
	run() {
		local over="$1"
		shift
		rc=0
		OUT="$(CHECK_MODSUMS_ROOT="$over" GOFLAGS='' GOPROXY=off GOSUMDB=off GOWORK=off GOTOOLCHAIN=local GOMODCACHE="$tmp/cache" GOCACHE="$tmp/gocache" bash "$self" "$@" 2>&1)" || rc=$?
	}
	pass() { echo "  ✓ PASS: $1"; }
	fail() { # fail <label> <detail>
		echo "  ✗ FAIL: $1 ($2)"
		fails=$((fails + 1))
	}
	check() { # check <label> <want-rc>
		if [ "$rc" = "$2" ]; then pass "$1"; else fail "$1" "want rc=$2, got rc=$rc"; fi
	}
	has() { if printf '%s\n' "$OUT" | grep -qF -- "$2"; then pass "$1"; else fail "$1" "missing '$2'"; fi; }
	lacks() { if printf '%s\n' "$OUT" | grep -qF -- "$2"; then fail "$1" "unexpected '$2'"; else pass "$1"; fi; }

	run "$root"
	check "MUTATION: the gate fails on an unneeded go.sum line" 1
	has "the gate names the module" "./a: go.mod/go.sum not tidy"
	has "the gate shows the tidy diff" "-example.com/x/b v0.0.0/go.mod"
	lacks "a tidy module is not named" "./b:"
	lacks "vendor and build modules are skipped" "skipme"
	has "the gate names the one-command repair" "nix run .#check-modsums -- --fix"

	run "$root" --fix
	check "--fix repairs the module and exits 0" 0
	has "--fix names what it tidied" "🔧 ./a: tidied"
	has "--fix summarizes" "🔧 check-modsums: tidied 1 of 2 modules"
	if grep -qF 'AAAA' "$root/a/go.sum"; then fail "--fix removed the unneeded line" "still in go.sum"; else pass "--fix removed the unneeded line"; fi

	run "$root"
	check "MUTATION: the gate is green after the repair" 0
	has "the green line counts modules" "✅ check-modsums: 2 modules tidy"

	sum_before="$(cat "$root/a/go.sum")"
	run "$root" --fix
	check "--fix over a tidy tree exits 0" 0
	has "--fix over a tidy tree reports nothing to do" "✅ check-modsums: 2 modules tidy"
	if [ "$(cat "$root/a/go.sum")" = "$sum_before" ]; then pass "--fix over a tidy tree leaves go.sum byte-identical"; else fail "--fix over a tidy tree leaves go.sum byte-identical" "go.sum changed"; fi

	run "$broken"
	check "MUTATION: a module go mod tidy cannot resolve fails the gate" 1
	has "an unresolvable module is named" "./c: go.mod/go.sum not tidy"
	run "$broken" --fix
	check "MUTATION: --fix does not hide a module it cannot tidy" 1
	has "--fix reports the failed tidy" "./c: go mod tidy failed"
	has "--fix reports what is still untidy" "1 of 1 modules still not tidy"

	run "$root" --bogus
	check "usage: an unknown flag" 2
	run "$root" --help
	check "help exits 0" 0

	if [ "$fails" -eq 0 ]; then
		echo "check-modsums self-test passed."
		return 0
	fi
	echo "check-modsums self-test FAILED ($fails failing leg(s))."
	return 1
}

case "${1:-}" in
"") ;;
--fix) FIX=1 ;;
--self-test)
	self_test
	exit $?
	;;
-h | --help)
	usage
	exit 0
	;;
*)
	echo "::error::unknown argument '$1'" >&2
	usage >&2
	exit 2
	;;
esac

cd "$REPO_ROOT"
gate
