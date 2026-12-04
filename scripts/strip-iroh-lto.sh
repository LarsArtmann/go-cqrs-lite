#!/usr/bin/env bash
# strip-iroh-lto.sh - sanitize the prebuilt iroh QUIC static lib in the Go
# module cache so CGo builds can link it under Go 1.27.4.
#
# Why: git.coopcloud.tech/decentral1se/iroh-go ships libiroh.a with Rust LTO
# marker sections (.llvmbc/.llvmcmd). Go 1.27.4 rejects them at link time with
# "disallowed LTO section" (golang/go#83126; the check is relaxed again in
# go1.27.5) and no env flag bypasses it. Every build that links the quic
# module must therefore strip the cached copy after `go mod download`, before
# the first build.
#
# Approach: GNU objcopy rewrites each archive member in place and refreshes
# the armap (verified byte-identical to an extract/objcopy/`ar rcs` rebuild),
# so no member surgery is needed. Module-cache copies are read-only (go sets
# 0555 dirs / 0444 files), hence chmod u+w on dir and file first.
#
# Idempotent: archives whose readelf scan finds no LTO sections are left
# untouched.
#
# Usage: strip-iroh-lto.sh [--self-test]
#   (default)    strip every cached libiroh.a (GOMODCACHE from `go env`)
#   --self-test  plant a fixture archive with fake .llvmbc/.llvmcmd sections
#                in a temp dir and assert the strip plus surviving armap
set -euo pipefail
export LC_ALL=C

cd "$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

MODE=gate

die() {
	echo "::error::strip-iroh-lto: $1" >&2
	exit 1
}

usage() {
	sed -n '2,/^$/p' "$0" | sed 's/^# \{0,1\}//'
}

while [ $# -gt 0 ]; do
	case "$1" in
	--self-test) MODE=selftest ;;
	--help | -h)
		usage
		exit 0
		;;
	*) die "unknown flag: $1 (try --help)" ;;
	esac
	shift
done

# has_lto_section LIB - true when readelf finds a .llvmbc/.llvmcmd section in
# any member. Anchored to the section-name column so LLVM-hash section names
# (.data.rel.ro.anon.<hash>.llvm.N, plain data) never false-positive. No
# `grep -q`: its early exit SIGPIPEs readelf and, under pipefail, races the
# exit status (the 2026-10-01 lesson in check-gates-rollup.sh).
has_lto_section() { # $1=archive
	readelf -S --wide "$1" 2>/dev/null |
		grep -E '^[[:space:]]*\[[[:space:][:digit:]]+\][[:space:]]+\.(llvmbc|llvmcmd)[[:space:]]' >/dev/null
}

# strip_archive LIB - make the read-only cache copy writable, strip both LTO
# marker sections in place, re-verify, die if anything survived.
strip_archive() { # $1=archive
	local lib="$1"
	chmod u+w "$(dirname "$lib")" "$lib"
	objcopy --remove-section=.llvmbc --remove-section=.llvmcmd "$lib"
	if has_lto_section "$lib"; then
		die "LTO sections still present after strip: $lib"
	fi
}

self_test() {
	local tmp failures=0
	for tool in as objcopy readelf ar nm; do
		command -v "$tool" >/dev/null 2>&1 ||
			die "self-test needs binutils ($tool not found)"
	done
	tmp="$(mktemp -d)"
	# shellcheck disable=SC2064  # expand now: local tmp is gone when EXIT fires
	trap "rm -rf '$tmp'" EXIT

	# Fixture: one object carrying fake .llvmbc/.llvmcmd sections, archived
	# with a real armap, so the post-strip assertions cover both properties
	# the linker needs (marker sections gone, symbol index intact).
	printf '%s\n' \
		'.section .llvmbc,"",@progbits' \
		'.byte 0x42' \
		'.section .llvmcmd,"",@progbits' \
		'.ascii "fake lto command line"' \
		'.text' \
		'.globl iroh_lto_fixture_sym' \
		'iroh_lto_fixture_sym:' \
		'.byte 0x01' |
		as -o "$tmp/obj.o"
	ar rcs "$tmp/libfixture.a" "$tmp/obj.o"

	if ! has_lto_section "$tmp/libfixture.a"; then
		echo "self-test FAIL: fixture must contain .llvmbc/.llvmcmd" >&2
		failures=$((failures + 1))
	fi

	strip_archive "$tmp/libfixture.a"
	if has_lto_section "$tmp/libfixture.a"; then
		echo "self-test FAIL: sections must be gone after the strip" >&2
		failures=$((failures + 1))
	fi
	if ! nm --print-armap "$tmp/libfixture.a" 2>/dev/null | grep -q iroh_lto_fixture_sym; then
		echo "self-test FAIL: armap must survive the strip (the linker needs the symbol index)" >&2
		failures=$((failures + 1))
	fi

	# Module-cache reality: go stores 0555 dirs and 0444 files, so exercise
	# the chmod path on a dirty copy that is read-only at BOTH levels.
	mkdir "$tmp/rodir"
	ar rcs "$tmp/rodir/libro.a" "$tmp/obj.o"
	chmod a-w "$tmp/rodir" "$tmp/rodir/libro.a"
	strip_archive "$tmp/rodir/libro.a"

	# Multi-member coverage: objcopy must rewrite EVERY member, and the
	# readelf scan must classify an output larger than the pipe buffer
	# (the shape that breaks premature-grep detection) correctly.
	local i
	for i in 1 2 3 4 5 6 7 8; do
		cp "$tmp/obj.o" "$tmp/obj$i.o"
	done
	ar rcs "$tmp/libmany.a" "$tmp/obj"?.o
	if ! has_lto_section "$tmp/libmany.a"; then
		echo "self-test FAIL: multi-member fixture must contain LTO sections" >&2
		failures=$((failures + 1))
	fi
	strip_archive "$tmp/libmany.a"
	if has_lto_section "$tmp/libmany.a"; then
		echo "self-test FAIL: every member must be stripped" >&2
		failures=$((failures + 1))
	fi

	# Idempotency: a clean archive must be reported clean and survive a
	# repeat pass unchanged (objcopy on absent sections must not corrupt).
	if has_lto_section "$tmp/libfixture.a"; then
		echo "self-test FAIL: a stripped archive must be reported clean" >&2
		failures=$((failures + 1))
	fi
	strip_archive "$tmp/libfixture.a"
	if ! ar t "$tmp/libfixture.a" | grep -q obj.o; then
		echo "self-test FAIL: members must survive repeat passes" >&2
		failures=$((failures + 1))
	fi

	if [ "$failures" -ne 0 ]; then
		echo "strip-iroh-lto self-test: FAIL ($failures assertion(s))" >&2
		exit 1
	fi
	echo "strip-iroh-lto self-test: OK (dirty stripped, armap intact, read-only cache copy handled, clean pass idempotent)"
}

if [ "$MODE" = "selftest" ]; then
	self_test
	exit 0
fi

for tool in go objcopy readelf; do
	command -v "$tool" >/dev/null 2>&1 || die "$tool not found on PATH"
done

modcache="$(go env GOMODCACHE)"
[ -n "$modcache" ] || die "go env GOMODCACHE returned empty"

shopt -s nullglob
libs=(
	"$modcache"/git.coopcloud.tech/decentral1se/iroh-go@*/libs/*/libiroh.a
)
shopt -u nullglob

if [ "${#libs[@]}" -eq 0 ]; then
	die "no cached libiroh.a under $modcache (run: cd metaengine/irohengine/quic/v4 && GOWORK=off go mod download git.coopcloud.tech/decentral1se/iroh-go)"
fi

stripped=0
clean=0
skipped=0
host_machine="$(uname -m)"
for lib in "${libs[@]}"; do
	if ! has_lto_section "$lib"; then
		clean=$((clean + 1))
		continue
	fi
	# objcopy only rewrites members of the host architecture; the modules
	# ship x86_64 AND aarch64 libs, and a native build only ever links the
	# host one. Skip foreign-arch archives instead of failing (objcopy
	# errors are atomic: the input archive is left untouched).
	machines="$(readelf -h "$lib" 2>/dev/null | sed -n 's/[[:space:]]*Machine:[[:space:]]*//p' | sort -u | paste -sd, -)"
	expected=""
	case "$host_machine" in
	x86_64) expected="Advanced Micro Devices X86-64" ;;
	aarch64) expected="AArch64" ;;
	esac
	if [ -z "$expected" ] || [ "$machines" != "$expected" ]; then
		chmod a-w "$(dirname "$lib")" "$lib" 2>/dev/null || true
		echo "skipped: $lib (members are $machines; native $host_machine builds never link them)"
		skipped=$((skipped + 1))
		continue
	fi
	strip_archive "$lib"
	# go expects its cache read-only; the script chmods back u+w whenever it
	# actually needs to rewrite, so restore the invariant after a strip.
	chmod a-w "$(dirname "$lib")" "$lib"
	stripped=$((stripped + 1))
	echo "stripped: $lib"
done

echo "strip-iroh-lto: $stripped archive(s) stripped, $clean already clean, $skipped skipped (foreign arch), libiroh.a is safe to link"
