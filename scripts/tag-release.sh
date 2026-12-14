#!/usr/bin/env bash
# tag-release.sh — Create annotated git tags for per-module releases.
#
# Strips LOCAL replace directives from the module's go.mod, re-resolves
# requires via `go mod tidy`, and verifies no pseudo-versions remain — so
# consumers don't hit pseudo-version / local-path errors when downloading
# from the Go module proxy.
#
# Only the tagged module's go.mod is touched (single-module scoping).
# Sibling modules are irrelevant to the tag's consumers: Go fetches the tag,
# reads <module>/go.mod, and ignores every other go.mod in the tree. Touching
# all 58 go.mod files (the old behavior) was unnecessary and risky.
#
# A pre-push zip-content guard additionally rejects tags whose tree would
# render a malformed module zip (control-character paths, blobs over 4 MiB) —
# the metaengine/v4/tursoengine/v4.2.0 poisoned-tag class (2026-09-24) is
# detectable before the push makes it proxy-irreversible.
#
# A "local" replace is any directive whose target is a filesystem path —
# relative (../event/v4) or absolute (/home/lars/projects/go-finding). Both the
# go-cqrs-lite/* dev replaces AND sibling-repo replaces (go-finding, go-must)
# are dev-only and must be stripped, or a published go.mod points consumers at
# a path that does not exist on their machine.
#
# Usage:
#   ./scripts/tag-release.sh <module-path> <version> <description> [--dry-run]
#
# A module directory that ends in /vN gets TWO annotated tags on the same
# commit: "<dir>/<version>" (the release name, what versions.json cites) and
# "<dir without /N>/<version>" (the form `go get` resolves). Push both.
#
# Examples:
#   ./scripts/tag-release.sh event/v4 v4.0.1 "Fix event/v4 payload marshaling"
#   ./scripts/tag-release.sh cmd/cqrs-lint/v4 v0.1.0 "First release: 60 rules"
#   ./scripts/tag-release.sh retry v4.0.0 "First release: zero-dep retry"
#   ./scripts/tag-release.sh metaengine/v4 v4.0.0 "First release" --dry-run
#
# --dry-run: strip + tidy + verify, print what WOULD be tagged, then exit
# without creating any commit or tag. Use to preview a release safely. The
# working tree is restored to its original state on exit.
#
# --audit [--baseline <file>] [--write-baseline]: replay the path-vs-tag
# guard over EVERY tag of EVERY module. Plain --audit fails on ANY violation;
# with --baseline, violations listed in the file (one tag per line) are
# known-dead history and only NEW violations fail — that is the CI-safe form.
# --write-baseline (with --baseline) regenerates the file from the current
# violations; use it only after consciously deciding the whole current set
# is known-dead, never to silence a surprise.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# scripts/go-env.sh (T05): a release cut run under the ambient host env
# (GOTOOLCHAIN=local + /mnt/buildcache caches) false-fails its verify leg
# with "go.work requires go >= 1.27.1" — the watermill/v4.6.2 first-attempt
# failure class (2026-09-29). Self-source so the contract holds even when the
# operator forgets.
# shellcheck disable=SC1091
source "${SCRIPT_DIR}/go-env.sh"
# shellcheck disable=SC1091 # sourced release lib lives beside this script
source "${SCRIPT_DIR}/lib/release_common.sh"

cd "$(git rev-parse --show-toplevel)"

# Advisory verify-window lock (W3 Q5): release/tag windows serialize against
# verify sessions instead of interleaving tree/cache writes.
source "${SCRIPT_DIR}/lib/verify-lock.sh"
# --audit is a read-only replay: no lock (the batch audit execs this script,
# and flock is per open-file-description — a re-acquire would refuse itself).
if [ "${1:-}" != "--audit" ]; then
	verify_lock_acquire
fi

usage() {
	echo "Usage: $0 <module-path> <version> <description> [--dry-run]"
	echo "       $0 --smoke <module-path> <version>"
	echo "       $0 --audit [--baseline <file>] [--write-baseline]"
	echo "Examples:"
	echo "  $0 event/v4 v4.0.1 \"Fix event/v4 payload marshaling\""
	echo "  $0 cmd/cqrs-lint/v4 v0.1.0 \"First release\""
	echo "  $0 metaengine/v4 v4.0.0 \"First release\" --dry-run"
	echo "  $0 --smoke cmd/cqrs-lint/v4 v4.10.0   # AFTER pushing the tag"
	echo "  $0 --audit                         # all-modules path-vs-tag audit"
}

# path_matches_major, module_has_root_main and smoke_probe_args live in
# scripts/lib/release_common.sh (one implementation shared with
# batch-release.sh — the issue-#20 guard must never fork again).

# --- Post-cut proxy smoke-check (--smoke): proves proxy.golang.org serves
# the freshly pushed tag AND that the tag actually builds. The proxy fetches
# a tag on first request after the push (can lag seconds to ~a minute); the
# retry loop keeps `go list -m module@tag` going until the version resolves,
# so dependent modules never tidy against a tag the proxy has not absorbed
# (the tag-interleaving mechanic, AGENTS §Module Management). For modules
# whose root package is `main`, the check continues with a clean-dir
# `go install <module>@<tag>` + run — `go list` proves the proxy SERVES the
# version, not that it COMPILES, and the install probe is what catches the
# poisoned cqrs-lint v4.8.0 class (issue #20).
proxy_smoke_check() {
	local mod="$1"
	local ver="$2"
	local full_tag="${mod}/${ver}"
	local twin
	twin="$(compat_twin_tag "$mod" "$ver")"

	local module_path
	module_path="$(grep '^module ' "${mod}/go.mod" | awk '{print $2}')"
	if [ -z "$module_path" ]; then
		echo "ERROR: cannot read module path from ${mod}/go.mod"
		exit 1
	fi

	if ! git ls-remote --exit-code origin "refs/tags/${full_tag}" >/dev/null 2>&1; then
		echo "ERROR: tag ${full_tag} is not pushed to origin — push first:"
		echo "  git push origin ${full_tag}"
		exit 1
	fi

	# A /vN directory is only served once BOTH tag forms are on origin.
	if [ -n "$twin" ] && ! git ls-remote --exit-code origin "refs/tags/${twin}" >/dev/null 2>&1; then
		echo "ERROR: twin tag ${twin} is not pushed to origin — push first:"
		echo "  git push origin ${twin}"
		exit 1
	fi

	echo "Waiting for proxy.golang.org to serve ${module_path}@${ver} ..."
	local attempt
	for attempt in $(seq 1 12); do
		if env GOFLAGS='' GOPRIVATE='' GONOSUMDB='*' GONOSUMCHECK='*' \
			go list -m "${module_path}@${ver}" >/dev/null 2>&1; then
			echo "✓ proxy serves ${module_path}@${ver} (attempt ${attempt})"
			return 0
		fi
		sleep 10
	done

	echo "ERROR: proxy.golang.org still does not serve ${module_path}@${ver}"
	echo "after 12 attempts (~2 min). Check https://proxy.golang.org/ and the"
	echo "tag's ancestry; do NOT build dependent tags until this resolves."
	exit 1
}

# tag_zip_content_check <tag>: reject a tag whose tree would produce a
# malformed proxy zip, BEFORE the push makes it irreversible. The observed
# class (metaengine/v4/tursoengine/v4.2.0: zip contained files with \x06 control
# characters — every consumer 'go get' failed with "malformed file path";
# only retraction fixes a served tag). Guard classes:
#   1. any path with bytes outside printable ASCII — control characters are
#      invisible in everyday git status output (git merely quotes the path)
#   2. any blob over 4 MiB — nothing legitimate in this repo comes close
#      (largest tracked asset: catalog/v4/docserver/static/scalar.js, 3.7 MiB);
#      bulk binary junk is exactly what poisoned the tag above. If a >4 MiB
#      asset is ever intentional, raise the threshold consciously — never
#      by deleting the guard.
tag_zip_content_check() {
	local tag="$1"
	local bad=0 entry path

	while IFS= read -r -d '' entry; do
		path="${entry#*$'\t'}"
		if printf '%s' "$path" | LC_ALL=C grep -q '[^ -~]'; then
			echo "ERROR: ${tag} tree contains a path with control/non-printable characters:"
			printf '  %q\n' "$path"
			bad=1
		fi
	done < <(git ls-tree -r -z "$tag")

	local oversized
	oversized="$(git ls-tree -r -l "$tag" | awk -F'\t' '{ split($1, m, " "); if (m[4] ~ /^[0-9]+$/ && m[4]+0 > 4*1024*1024) print m[4] " " $2 }')"
	if [ -n "$oversized" ]; then
		echo "ERROR: ${tag} tree contains blob(s) over 4 MiB (binary junk?):"
		printf '%s\n' "$oversized" | sed 's/^/  /'
		bad=1
	fi

	if [ "$bad" -ne 0 ]; then
		echo ""
		echo "A PUSHED tag with any of the above is unfixable without retraction"
		echo "(every 'go get' of it fails). Fix the tree, re-cut the tag."
		return 1
	fi
	echo "✓ zip-content guard: no control-char paths, no blobs over 4 MiB"
}

# smoke_install_and_run installs module@ver from the PROXY into a clean
## GOBIN and runs it with its probe invocation. The install is a hard gate: a
## tag that fails standalone compilation ships broken to every consumer (the
## poisoned cqrs-lint v4.8.0 shipped `const version = 4.8.0`, unquoted —
## invisible to the tagger's pre-bump build, caught only by exactly this
## probe). The probe invocation comes from scripts/smoke-probes.txt when the
## module has an entry there (then it must exit 0 — that is the entry's
## whole point), and falls back to bare --help otherwise, where a nonzero
## exit stays a WARNING: probe exit semantics are tool-specific (subcommand
## CLIs may reject the bare flag).
smoke_install_and_run() {
	local mod="$1"
	local ver="$2"

	if ! module_has_root_main "$mod"; then
		echo "ℹ ${mod} has no root main package; install+run probe skipped"
		return 0
	fi

	local module_path
	module_path="$(awk '/^module /{print $2; exit}' "${mod}/go.mod")"

	local bin_name="${module_path%/v[0-9]*}"
	bin_name="${bin_name##*/}"
	local tmpbin
	tmpbin="$(mktemp -d)"

	echo "Clean-dir install probe: go install ${module_path}@${ver} ..."
	if ! env GOFLAGS='' GOPRIVATE='' GOBIN="$tmpbin" go install "${module_path}@${ver}"; then
		echo "ERROR: clean-dir install of ${module_path}@${ver} failed — the tag"
		echo "does not compile standalone. Do NOT advertise this release; fix and"
		echo "re-tag (this is the poisoned v4.8.0 failure class)."
		rm -rf "$tmpbin"
		return 1
	fi

	local rc=0
	local probe_args
	probe_args="$(smoke_probe_args "$mod")"

	if [ -n "$probe_args" ]; then
		# shellcheck disable=SC2086 # the probe line is an intentional word list
		"$tmpbin/${bin_name}" $probe_args >/dev/null 2>&1 || rc=$?
		if [ "$rc" -eq 0 ]; then
			echo "✓ installed ${bin_name} runs (probe '${probe_args}' exited 0)"
		else
			echo "ERROR: explicit probe '${probe_args}' exited ${rc}. A"
			echo "smoke-probes.txt entry must exit 0 — it exists to assert this"
			echo "tool's real invocation. Do NOT advertise this release."
			rm -rf "$tmpbin"
			return 1
		fi
	else
		"$tmpbin/${bin_name}" --help >/dev/null 2>&1 || rc=$?
		if [ "$rc" -eq 0 ]; then
			echo "✓ installed ${bin_name} runs (--help exited 0)"
		else
			echo "WARNING: installed ${bin_name} --help exited ${rc}. Install succeeded;"
			echo "eyeball a manual run before advertising the release."
		fi
	fi

	rm -rf "$tmpbin"
	return 0
}

# --- One-shot all-modules path-vs-tag audit (--audit) ---
#
# The issue-#20 class, repo-wide: a tag whose module path (as declared in
# the go.mod AT that tag) does not match the tag's major version can never
# be served by the module proxy — `@latest` silently resolves to an older,
# pre-suffix version instead (cmd/cqrs-lint/v4 shipped v4.2.0-v4.7.0 this way).
# This replays the same guard the per-release flow enforces over EVERY tag
# of EVERY module, so a whole history of invisible tags surfaces at once.
audit_all_tags() {
	local baseline_file=""
	local write_baseline=0

	# Options after --audit (the caller peeled "--audit" off).
	while [ $# -gt 0 ]; do
		case "$1" in
		--baseline)
			baseline_file="${2:-}"
			if [ -z "$baseline_file" ]; then
				echo "ERROR: --baseline needs a file path"
				return 2
			fi
			shift
			;;
		--write-baseline)
			write_baseline=1
			;;
		*)
			echo "ERROR: unknown --audit option: $1"
			return 2
			;;
		esac
		shift
	done

	local violations=0
	local checked=0
	local skipped=0
	local gomod dir tag_glob tag version path_at_tag
	local violation_tags=()

	while IFS= read -r gomod; do
		dir="${gomod#./}"
		dir="${dir%/go.mod}"

		# The root module (go.mod at ./go.mod) has BARE tags ("v4.0.0"); every
		# nested module's tags carry the "<dir>/" prefix.
		if [ -z "$dir" ]; then
			tag_glob='v*'
		else
			tag_glob="${dir}/*"
		fi

		while IFS= read -r tag; do
			[ -z "$tag" ] && continue
			# The "<dir>/*" glob also matches DEEPER nested tags (storage/v4/*
			# matches storage/v4/memory/v4.5.0); a module owns only tags of the
			# exact form "<dir>/<version>" — deeper ones belong to nested
			# modules and are audited under their own go.mod.
			case "${tag#"$dir"/}" in
			*/*) continue ;;
			esac
			version="${tag##*/}"
			# `|| true` INSIDE the substitution: with pipefail, a missing
			# file makes git show exit 128 and would otherwise abort via
			# set -e; putting the guard before awk (a || true | awk) would
			# instead short-circuit awk on SUCCESS and leak the raw go.mod.
			path_at_tag="$(git show "${tag}:${gomod}" 2>/dev/null | awk '/^module /{print $2; exit}' || true)"
			if [ -z "$path_at_tag" ]; then
				echo "SKIP  ${tag} (no go.mod at ${gomod} in the tagged tree)"
				skipped=$((skipped + 1))
				continue
			fi

			checked=$((checked + 1))
			if path_matches_major "$path_at_tag" "$version"; then
				continue
			fi
			echo "FAIL  ${tag} → module path ${path_at_tag} cannot serve ${version}"
			violations=$((violations + 1))
			violation_tags+=("${tag}")
		done < <(git tag -l "$tag_glob")
	done < <(find . -name go.mod -not -path './vendor/*' -not -path './build/*' -not -path './.git/*')

	echo ""
	echo "Audit: ${checked} tag(s) checked, ${violations} violation(s), ${skipped} skipped."

	if [ "$write_baseline" -eq 1 ]; then
		{
			echo "# tag-release.sh --audit baseline: known dead-path violations."
			echo "# Regenerate ONLY after consciously judging the whole current set"
			echo "# known-dead: tag-release.sh --audit --baseline <this file> --write-baseline"
			printf '%s\n' "${violation_tags[@]}"
		} >"$baseline_file"
		echo "Wrote ${#violation_tags[@]} baseline entr(y/ies) to ${baseline_file}."
		return 0
	fi

	if [ -n "$baseline_file" ]; then
		if [ ! -f "$baseline_file" ]; then
			echo "ERROR: baseline file ${baseline_file} does not exist."
			return 2
		fi

		local new_violations=0
		local stale_entries=0
		local known_tag vt found
		for vt in "${violation_tags[@]}"; do
			if ! grep -qxF "$vt" "$baseline_file"; then
				echo "NEW VIOLATION: ${vt}"
				new_violations=$((new_violations + 1))
			fi
		done
		while IFS= read -r known_tag; do
			case "$known_tag" in
			\#* | "") continue ;;
			esac
			found=0
			for vt in "${violation_tags[@]}"; do
				if [ "$known_tag" = "$vt" ]; then
					found=1
					break
				fi
			done
			if [ "$found" -eq 0 ]; then
				echo "NOTE: baseline entry no longer violating — drop it: ${known_tag}"
				stale_entries=$((stale_entries + 1))
			fi
		done <"$baseline_file"
		echo ""
		echo "Baseline audit: ${violations} violation(s) total, ${new_violations} NEW, ${stale_entries} fixed."
		if [ "$new_violations" -gt 0 ]; then
			echo "NEW violations are not in ${baseline_file}; they gate CI. Fix the"
			echo "tag (deprecation stub, see cmd/cqrs-lint/v4/v0.2.1) or, only after an"
			echo "explicit ruling that the violation is known-dead, re-pin the baseline."
			return 1
		fi
		return 0
	fi

	if [ "$violations" -gt 0 ]; then
		echo "FAIL tags were never servable by the module proxy; @latest on the"
		echo "affected paths resolves to an older version instead. If the path is"
		echo "dead (superseded by a /vN path), ship a deprecation stub tag (see"
		echo "cmd/cqrs-lint/v4/v0.2.1 and cmd/cqrs-bench/v4/v0.1.1). For CI, gate on NEW"
		echo "violations only: --audit --baseline scripts/audit-tag-baseline.txt."
		return 1
	fi
	return 0
}

if [ "${1:-}" = "--smoke" ]; then
	if [ $# -ne 3 ]; then
		usage
		exit 1
	fi
	proxy_smoke_check "$2" "$3"
	smoke_install_and_run "$2" "$3"
	exit 0
fi

if [ "${1:-}" = "--audit" ]; then
	shift
	audit_all_tags "$@"
	exit $?
fi

# --- Parse args: peel off --dry-run / -h, keep positionals ---
dry_run=false
positionals=()
for arg in "$@"; do
	case "$arg" in
	--dry-run)
		dry_run=true
		;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		positionals+=("$arg")
		;;
	esac
done

if [ "${#positionals[@]}" -lt 3 ]; then
	usage
	exit 1
fi

module="${positionals[0]}"
version="${positionals[1]}"
description="${positionals[2]}"
tag="${module}/${version}"
gomod="${module}/go.mod"

# Verify module exists
if [ ! -f "$gomod" ]; then
	echo "ERROR: ${gomod} not found"
	exit 1
fi

# --- Untag policy guard (ADR-0152) ---
#
# Trains listed in scripts/untagged-trains.txt no longer cut releases:
# zero fleet consumers, internal tools, examples, or drivers awaiting their
# first consumer. The list is the single policy source; batch-release.sh
# routes the same guard through release_common.sh. Untagging never deletes
# existing tags — it only stops new ones.
if is_untagged "$module"; then
	untag_guard_fail "$module"
	exit 1
fi

# --- Verify the module path's major version matches the tag ---
#
# The proxy refuses any tag whose major version does not match the module
# path declared in the go.mod at that tag. A v4 tag over a suffix-less
# module path is INVISIBLE to the proxy: @latest silently resolves to the
# newest pre-suffix version instead (cmd/cqrs-lint/v4 shipped v4.2.0-v4.7.0
# this way; `go install ...@latest` served v0.2.0 for years). v0/v1 tags
# require the opposite: no /vN suffix at all. The decision logic lives in
# path_matches_major (shared with --audit); only the messaging is local.
module_path="$(awk '/^module /{print $2; exit}' "$gomod")"
if ! path_matches_major "$module_path" "$version"; then
	tag_major="${version#v}"
	tag_major="${tag_major%%.*}"
	echo "ERROR: tag ${tag} is inconsistent with the module path in ${gomod}:"
	echo "    module ${module_path}"
	case "$tag_major" in
	0 | 1)
		echo "v${tag_major} tags require a module path WITHOUT a /vN suffix."
		;;
	*)
		echo "v${tag_major} tags require the module path to end in /v${tag_major}."
		;;
	esac
	echo "The proxy cannot serve mismatched tags, so this release would be"
	echo "invisible to 'go install'/'go get' @latest resolution. Fix the"
	echo "module path (or pick the matching major version), then re-run."
	exit 1
fi

# Verify tag doesn't already exist
if git tag -l "$tag" | grep -q .; then
	echo "ERROR: tag ${tag} already exists"
	exit 1
fi

# Verify clean working tree (no uncommitted changes)
if ! git diff-index --quiet HEAD --; then
	echo "ERROR: working tree has uncommitted changes. Commit first."
	git status --short
	exit 1
fi

# --- Advisory pre-flight: stale sibling pins (pin-sweep --check) ---
#
# A full pin sweep (even with --no-build) MUTATES every stale go.mod in the
# repo — the wrong thing to run implicitly inside a single-module cut, which
# this script deliberately scopes to one go.mod. The non-mutating inverse
# runs instead: --check reports pins older than the latest local tag. It is
# advisory, never fatal here (unrelated stale pins must not block a cut);
# the standalone build gate below is the hard stop for the failure mode
# that actually breaks consumers of THIS tag.
echo "Pre-flight: checking for stale sibling pins (advisory)..."
if ! bash "$(dirname "$0")/pin-sweep.sh" --check; then
	echo "NOTE: stale pins are non-fatal for this cut; run scripts/pin-sweep.sh"
	echo "      before the next dependent tag wave that needs them."
fi

# --- Restore helpers ---
#
# Two disjoint exit shapes:
#   • before any temp commit is made  → HEAD still points at the original
#     (pre-strip) commit, so `git restore --staged --worktree` from HEAD
#     brings the entire working tree back to the untouched state.
#   • after the temp commit is made    → HEAD points at the strip commit.
#     `undo_temp_commit` first moves HEAD back to original_head with
#     `reset --soft` (non-destructive: leaves the working tree alone), THEN
#     restores all tracked files.
#
# `git restore` is used instead of the old `git checkout -- .`, which
# restored the working tree from the INDEX — and after a `reset --soft` the
# index still held the stripped go.mod, silently re-dirtying the tree. The
# old script's "originals restored" message did not match reality.
#
# We restore ALL tracked files (not just go.mod/go.sum) because the auto-
# commit daemon may have committed other files between the temp commit and
# the reset, leaving staged deletions or modifications in the index.
# Restoring only go.mod/go.sum left those behind.

# Save the exact original HEAD before any modifications. Using HEAD~1 to
# undo the temp commit is fragile: if the auto-commit daemon commits between
# the temp commit and the reset, HEAD~1 points at the daemon's commit, not
# the pre-strip commit.
original_head="$(git rev-parse HEAD)"

restore_working_tree() {
	git restore --staged --worktree . 2>/dev/null || true
}

undo_temp_commit() {
	# Move HEAD back to the pre-strip commit (original go.mod), then discard
	# all staged/working-tree changes in favour of that original.
	git reset --soft "$original_head" 2>/dev/null || true
	restore_working_tree
}

# --- Strip LOCAL replace directives (single module) ---
#
# A replace is local iff its target starts with '.' (relative path such as
# ../event/v4) or '/' (absolute path such as /home/lars/projects/go-finding).
# We extract the LHS import path and drop it with `go mod edit -dropreplace`.
#
# `|| true` after the grep is mandatory: grep exits 1 when the file has no
# replace directives at all, and under `set -euo pipefail` that would abort
# the whole release for a module that simply has nothing to strip.
echo "Stripping local replace directives from ${gomod}..."

while IFS= read -r line; do
	# Split on the first '=>'.
	lhs="${line%%=>*}"
	rhs="${line#*=>}"
	# Drop the `replace ` keyword (single-line form); block-form lines have none.
	lhs="${lhs#replace }"
	# Trim surrounding whitespace.
	lhs="$(printf '%s' "$lhs" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//')"
	rhs="$(printf '%s' "$rhs" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//')"
	# LHS may carry a version ("foo v1.0.0"); keep only the path component.
	lhs="${lhs%% *}"
	[ -z "$lhs" ] && continue
	# Only strip LOCAL targets. Versioned replaces (foo v1 => bar v2) and
	# module-path redirects (foo => other.tld/foo) are left untouched.
	case "$rhs" in
	.* | /*)
		(cd "$module" && go mod edit "-dropreplace=${lhs}")
		echo "  dropped replace ${lhs} => ${rhs}"
		;;
	esac
done < <(grep '=>' "$gomod" 2>/dev/null || true)

# --- Re-resolve requires ---
#
# With the local replaces gone, `go mod tidy` resolves each require to a real
# published tag instead of the pseudo-version the replace was masking.
# GOWORK=off is mandatory — the workspace's use directives would otherwise
# re-inject local paths and skip proxy resolution. `-e` + `|| true` so a
# module whose sibling dep is not yet tagged does not crash the script; the
# pseudo-version check below catches and reports that case explicitly.
echo "Re-resolving requires (go mod tidy with local replaces stripped)..."
(cd "$module" && GOWORK=off go mod tidy -e 2>/dev/null || true)

# --- Verify no pseudo-versions in the tagged module ---
#
# `grep -q` returns 1 on no-match, which is exactly the "clean" case here and
# is safe under errexit because it sits in an `if` condition (no pipeline,
# no pipefail surface). The old version piped `find -exec grep | wc -l` and
# relied on the command-substitution exemption from errexit — fragile and
# confusing. This form is obviously correct.
echo "Verifying no pseudo-versions remain in ${gomod}..."
if grep -q "00010101000000" "$gomod"; then
	echo "WARNING: ${gomod} still contains a pseudo-version require."
	echo "These break downstream consumers. Matching lines:"
	grep -n "00010101000000" "$gomod" || true
	echo ""
	echo "Aborting release. Every module ${module} depends on must have a"
	echo "published tag. Publish the missing sibling(s), then re-run."
	restore_working_tree
	exit 1
fi

# (The old cmd/cqrs-lint/v4 version-constant bump block is gone: resolvedVersion()
# now reports the toolchain-embedded version (debug.ReadBuildInfo), so a cut
# no longer needs to mutate any source file — and the sed that poisoned
# v4.8.0 with an unquoted const cannot happen again.)

# --- Verify the stripped module actually COMPILES standalone ---
#
# `go mod tidy` resolves the import graph but does not typecheck: a module
# whose code uses symbols from a NEWER sibling than its go.mod pins builds
# fine under workspace replaces and then breaks for every consumer of the
# tag (command/v4.7.0 shipped exactly this — metadata.Metadata existed only
# at metadata/v4.5.0). One GOWORK=off build against the stripped go.mod
# proves the tagged go.mod is self-sufficient.
echo "Verifying ${module} builds standalone with stripped go.mod..."
build_err="$(mktemp)"
build_out="$(mktemp -d)"
build_ok=1
# -o into a throwaway dir: `go build ./...` writes main-package binaries
# into the module directory, silently dirtying the tree after the tag.
# -o refuses to compile library-only modules ("no main packages to
# build"), so those fall back to the plain build, which typechecks and
# discards — writing nothing either way.
if (cd "$module" && GOWORK=off go build -o "$build_out/" ./... 2>"$build_err"); then
	:
elif grep -q "no main packages to build" "$build_err"; then
	if ! (cd "$module" && GOWORK=off go build ./... 2>"$build_err"); then
		build_ok=0
	fi
else
	build_ok=0
fi
if [ "$build_ok" -eq 0 ]; then
	echo "ERROR: ${module} does not compile against its published requires."
	echo "The go.mod pins a sibling older than the code needs. Bump the"
	echo "require to the published tag providing the missing symbols, then"
	echo "re-run. Build output:"
	cat "$build_err"
	rm -f "$build_err"
	rm -rf "$build_out"
	restore_working_tree
	exit 1
fi
rm -f "$build_err"
rm -rf "$build_out"

# --- Dry-run preview ---
if $dry_run; then
	echo ""
	echo "=== DRY RUN — no commit or tag will be created ==="
	echo "Would create annotated tag: ${tag}"
	dry_twin="$(compat_twin_tag "$module" "$version")"
	if [ -n "$dry_twin" ]; then
		echo "  twin tag:    ${dry_twin} (Go-resolvable form of the same release)"
	fi
	echo "  module:      ${module}"
	echo "  version:     ${version}"
	echo "  description: ${description}"
	echo ""
	echo "Stripped ${gomod} (diff against original):"
	git diff --no-color -- "$gomod" 2>/dev/null || true
	if [ -f "${module}/go.sum" ]; then
		git diff --no-color -- "${module}/go.sum" 2>/dev/null || true
	fi
	restore_working_tree
	echo ""
	echo "Dry run complete. Working tree restored; no commit or tag created."
	exit 0
fi

# --- Create temp commit + annotated tag ---
git add "$gomod"
if [ -f "${module}/go.sum" ]; then
	git add "${module}/go.sum"
fi

temp_msg="chore(release): strip replace directives for ${tag}"
git commit -m "$temp_msg" --no-verify 2>/dev/null || true
# A failed strip commit must never reach the tag: it would point at a go.mod
# still carrying local replace directives (the poisoned-tag class). `|| true`
# covers only the legitimate nothing-staged case, so a still-dirty index with
# an unmoved HEAD is fatal (HEAD is checked against original_head from :533).
if [ "$(git rev-parse HEAD)" = "$original_head" ] && ! git diff --cached --quiet; then
	echo "ERROR: the replace-strip commit failed while go.mod/go.sum changes"
	echo "remain staged — the tag would point at an UNSTRIPPED go.mod."
	restore_working_tree
	exit 1
fi

echo "Creating annotated tag: ${tag}"
git tag -a "$tag" -m "${tag}: ${description}"

# Verify the tag is annotated (an object, not a lightweight ref).
tag_type="$(git cat-file -t "$tag")"
if [ "$tag_type" != "tag" ]; then
	echo "ERROR: tag is ${tag_type}, not 'tag' (annotated). Cleaning up..."
	git tag -d "$tag"
	undo_temp_commit
	exit 1
fi

# Pre-push zip-content guard: the push is the point of no return for the
# module proxy. Same cleanup path as the annotation failure above.
if ! tag_zip_content_check "$tag"; then
	git tag -d "$tag" >/dev/null
	undo_temp_commit
	exit 1
fi

# A /vN directory needs a second, Go-resolvable tag on the same commit.
twin_tag="$(compat_twin_tag "$module" "$version")"
if [ -n "$twin_tag" ]; then
	if git tag -l "$twin_tag" | grep -q .; then
		echo "ERROR: twin tag ${twin_tag} already exists; removing ${tag} and undoing the strip commit."
		git tag -d "$tag" >/dev/null
		undo_temp_commit
		exit 1
	fi

	git tag -a "$twin_tag" -m "${twin_tag}: ${description}"
	twin_type="$(git cat-file -t "$twin_tag")"
	if [ "$twin_type" != "tag" ]; then
		echo "ERROR: twin tag ${twin_tag} is ${twin_type}, not 'tag' (annotated). Cleaning up..."
		git tag -d "$twin_tag" "$tag" >/dev/null
		undo_temp_commit
		exit 1
	fi

	echo "✓ Created ${twin_type}: ${twin_tag} (Go-resolvable twin of ${tag})"
fi

echo "✓ Created ${tag_type}: ${tag}"
echo "  Commit: $(git rev-list -1 --oneline "$tag")"
echo ""

# --- Undo the temp commit and restore the original go.mod/go.sum ---
undo_temp_commit

echo "Original ${gomod} restored (working tree clean)."

# Freshness contract (GitHub #27): every created tag lands with a refreshed
# versions.json + README matrix so consumers never need per-module ls-remote
# sweeps. Runs AFTER the tree restore; the new (still-local) tag is already
# visible to the manifest. Guarded: fixture repos (test-tag-release.sh) build
# no scripts/ dir. The nightly gates treat a manifest citing an unpushed tag
# as drift — push promptly, same spirit as check-retracts-shipped.sh.
if [ -f scripts/check-versions-manifest.sh ]; then
	bash scripts/check-versions-manifest.sh --update
fi

echo ""
echo "To push: git push origin ${tag}${twin_tag:+ ${twin_tag}}"
echo "After pushing, verify the proxy serves it:"
echo "  $0 --smoke ${module} ${version}"
echo "Note: the tag points to a temporary commit that strips local replace"
echo "      directives. The temporary commit was undone locally; the original"
echo "      go.mod is restored."
