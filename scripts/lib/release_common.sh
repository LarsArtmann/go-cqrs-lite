#!/usr/bin/env bash
# release_common.sh — functions shared by the release scripts.
#
# Sourced, never executed. tag-release.sh and batch-release.sh both source
# this file so the issue-#20 guard and the smoke-probe helpers have ONE
# implementation: the second copy of path_matches_major was a two-copy
# lockstep risk (a fix in one copy silently missing the other).
# check-versions-manifest.sh and check-tag-lag.sh source it for the same
# reason: newer_than decides "which semver tag is the newest" once.

# The version and tag shapes every release guard accepts: vX, vX.Y or
# vX.Y.Z with an optional prerelease suffix; a tag carries it behind an
# optional "<path>/" prefix (both forms of a /vN directory match).
# shellcheck disable=SC2034 # read by the scripts that source this file
SEMVER_VERSION_RE='^v[0-9]+(\.[0-9]+)*(-.*)?$'
# shellcheck disable=SC2034 # read by the scripts that source this file
SEMVER_TAG_RE='^([A-Za-z0-9._/-]+/)?v[0-9]+(\.[0-9]+)*(-.*)?$'

# path_matches_major <module-path> <version>: v0/v1 tags require a module
# path WITHOUT a /vN suffix (as the path's last segment); v2+ tags require
# the path to END in the matching /vN. Mid-path /vN does NOT count: the
# 2026-11-10 /v4 move put /v4 mid-path for nested modules
# (event/v4/eventtest), and the old '*/v[0-9]*' glob matched it, making
# path_major garbage ("4/eventtest") and refusing every tag shape for the
# module. Mismatched tags are INVISIBLE to the module proxy (the issue-#20
# class), so both release scripts route every guard here.
path_matches_major() {
	local module_path="$1"
	local version="$2"
	local tag_major="${version#v}"
	tag_major="${tag_major%%.*}"

	local path_major=""
	if [[ "$module_path" =~ /v([0-9]+)$ ]]; then
		path_major="${BASH_REMATCH[1]}"
	fi

	case "$tag_major" in
	0 | 1)
		[ -z "$path_major" ]
		;;
	*)
		[ "$path_major" = "$tag_major" ]
		;;
	esac
}

# compat_twin_tag <module-dir> <version>: prints the second tag a module
# directory that ends in /vN needs, or nothing. The proxy resolves
# <module-path>/@v/<version> from the tag "<dir>/<version>" OR from the tag
# "<dir without /N>/<version>"; in practice only the second form is served
# for this repo's nested modules (search/v4.0.0 was; search/v4/v4.0.0 was
# not, 2026-12-06), while the first form is the release scripts' name and
# what versions.json cites. Both release scripts create both tags so a
# release is never cut that `go get` cannot resolve.
compat_twin_tag() {
	local dir="$1"
	local version="$2"
	if [[ "$dir" =~ /v[0-9]+$ ]]; then
		printf '%s/%s\n' "${dir%/v[0-9]*}" "$version"
	fi
}

# newer_than <candidate-version> <incumbent-version>: rc 0 iff candidate
# wins — the semver-aware latest pick. Plain sort -V ranks v2.0.0-rc1 ABOVE
# v2.0.0 (it treats the suffix as "later"), violating semver — compare base
# versions first, then prefer the release (no prerelease suffix) on a base
# tie. Lived in check-versions-manifest.sh until check-tag-lag.sh needed the
# same answer (2026-12-28); its self-test still pins the ordering.
newer_than() {
	local cand="$1" incumbent="$2" cand_base inc_base max_base
	cand_base="${cand%%-*}"
	inc_base="${incumbent%%-*}"
	if [ "$cand_base" != "$inc_base" ]; then
		max_base="$(printf '%s\n%s\n' "$cand_base" "$inc_base" | sort -V | tail -1)"
		[ "$cand_base" = "$max_base" ]
		return
	fi
	case "$cand" in
	*-*) case "$incumbent" in
		*-*) [ "$(printf '%s\n%s\n' "$cand" "$incumbent" | sort -V | tail -1)" = "$cand" ] ;; # both prereleases: -V orders rc1 < rc2
		*) return 1 ;;                                                                        # candidate is the prerelease, incumbent the release
		esac ;;
	*) case "$incumbent" in
		*-*) return 0 ;;                                                                    # candidate is the release, incumbent the prerelease
		*) [ "$(printf '%s\n%s\n' "$cand" "$incumbent" | sort -V | tail -1)" = "$cand" ] ;; # both releases
		esac ;;
	esac
}

# is_untagged <module-dir>: exits 0 iff the module is on the untag policy
# list (ADR-0152: zero-fleet-consumer trains, internal tools, examples, and
# drivers-before-first-consumer no longer cut releases). Both release scripts
# route the guard here so the policy has ONE implementation. Fixture tests
# point the lookup at their own list via UNTAGGED_TRAINS_FILE.
is_untagged() {
	local module_dir="$1"
	local list_file="${UNTAGGED_TRAINS_FILE:-}"
	if [ -z "$list_file" ]; then
		list_file="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/untagged-trains.txt"
	fi
	[ -f "$list_file" ] || return 1
	awk -v m="$module_dir" '!/^#/ && NF && $1 == m { found = 1; exit } END { exit !found }' "$list_file"
}

# untag_guard_fail <module>: prints the policy error (what/why/fix) and is
# followed by `exit 1` at the call site. Kept beside is_untagged so message
# and check cannot drift apart.
untag_guard_fail() {
	local module_dir="$1"
	echo "ERROR: ${module_dir} is on the untag policy list (scripts/untagged-trains.txt)."
	echo "Untagged trains no longer cut releases (ADR-0152): zero fleet consumers,"
	echo "internal tooling, examples, or a driver awaiting its first consumer. Existing"
	echo "tags stay proxy-served; the manifest keeps recording them. If this train has"
	echo "WON a consumer, remove it from scripts/untagged-trains.txt in the commit that"
	echo "adds the consumer, then re-run."
}

# module_has_root_main <module-dir>: exits 0 iff the module's root package
# is `main`. The install+run smoke probe only applies to CLI modules; a
# library module takes the "probe skipped" path in the caller.
module_has_root_main() {
	grep -qs '^package main$' "$1"/*.go
}

# smoke_probe_args <module-dir> [probes-file]: prints the explicit probe
# invocation declared for the module in scripts/smoke-probes.txt (one
# "<module-path> <args...>" line per module, # comments allowed), or prints
# nothing when the module has no entry — the caller then falls back to the
# bare --help default. An explicit probe replaces the default entirely.
smoke_probe_args() {
	local module_dir="$1"
	local probes_file="${2:-}"
	if [ -z "$probes_file" ]; then
		probes_file="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/smoke-probes.txt"
	fi
	[ -f "$probes_file" ] || return 0
	awk -v m="$module_dir" '!/^#/ && $1 == m { $1 = ""; sub(/^ /, ""); print; exit }' "$probes_file"
}
