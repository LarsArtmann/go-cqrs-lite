#!/usr/bin/env bash
# check-tag-lag.sh — per-train "newest tag vs master" lag report and gate.
#
# GitHub #210: the decider/v4, event/v4 and system/v4 tags were 2 to 9 weeks
# behind master, so a consumer on tags ran other code than a consumer on a
# pinned master revision. Per-module trains drift invisibly (#25, #27). The
# versions manifest proves the manifest matches the tags and the tag audit
# proves the tags resolve; nothing said how far each tag is behind the code
# on master.
#
# For every module directory that holds a go.mod the script finds the NEWEST
# tag of that train — both forms a /vN directory carries (the release name
# "<dir>/vX.Y.Z" and the proxy-resolvable twin "<dir without /vN>/vX.Y.Z");
# a version whose major does not match the module path is ignored (the
# issue-#20 class) — and counts what master has since that tag:
#
#   module commits  commits touching the train's OWN directory since the
#                   tag, nested module directories excluded. This is the
#                   number that says "released code differs from master". A
#                   docs-only commit inside the directory counts too: the
#                   check reads paths, not Go packages.
#   repo commits    every commit since the tag. Context only: the
#                   auto-commit daemon moves it for every train alike
#                   (decider/v4 read 2281 of them on 2026-12-18 for 3
#                   module commits).
#
# Trains on scripts/untagged-trains.txt (ADR-0152) no longer cut releases:
# counted, skipped. A train that never tagged has no lag to measure: listed
# apart. A tag whose commit is not on master (a release script's temp
# commit, a moved branch) is marked and never fails the run.
#
# A train tagged BEFORE its directory moved (the 2026-11-10 /vN reorg:
# middleware/ became middleware/v4/) is counted at both paths: commits under
# the pre-move directory up to the move, then under today's directory. The
# move commit itself is not counted. Such a train is marked (a `*` in the
# table, moved_since_tag in --tsv and --json).
#
# Modes:
#   bash scripts/check-tag-lag.sh                 # report, exit 0
#   bash scripts/check-tag-lag.sh --tsv           # one machine-readable row per train
#   bash scripts/check-tag-lag.sh --json          # one JSON document
#   bash scripts/check-tag-lag.sh --fail-over N   # exit 1 when a train has MORE than N module commits since its tag
#   bash scripts/check-tag-lag.sh --older-than D  # exit 1 when a train's tag is older than D days AND it has unreleased module commits
#   bash scripts/check-tag-lag.sh --self-test     # hermetic fixture suite
#
# --fail-over and --older-than combine with OR: either tripped condition
# fails the run, and every tripped train is named. Needs the full history: a
# shallow clone exits 2 with the repair. Read-only, no network.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck disable=SC1091 # sourced lib lives beside this script
source "$SCRIPT_DIR/lib/release_common.sh"

FAIL_OVER=""
OLDER_THAN=""
FORMAT="table"
TAB="$(printf '\t')"
SELF_TEST_TMP=""

usage() {
	cat <<'EOF'
usage: scripts/check-tag-lag.sh [--tsv | --json] [--fail-over N] [--older-than D]
       scripts/check-tag-lag.sh --self-test

  (no gate flag)   report only, exit 0
  --fail-over N    exit 1 when a train has more than N module commits since its newest tag
  --older-than D   exit 1 when a train's newest tag is older than D days and it has unreleased module commits
  --tsv            one machine-readable row per train instead of the table
  --json           one JSON document instead of the table
  --self-test      hermetic fixture suite
EOF
}

die() { # die <exit-code> <message>
	echo "::error::check-tag-lag: $2" >&2
	exit "$1"
}

join_by() { # join_by <separator> <items...>
	local sep="$1" out="" item
	shift
	for item in "$@"; do
		out="${out:+$out$sep}$item"
	done
	printf '%s' "$out"
}

# self_test: throwaway git repo, every leg pinned by exact exit codes and
# rows. Dates are fixed in the past, so "age" assertions hold forever.
self_test() {
	local self tmp repo br fails=0 rc out age
	tmp="$(mktemp -d)"
	SELF_TEST_TMP="$tmp"
	trap 'rm -rf -- "$SELF_TEST_TMP"' EXIT
	repo="$tmp/repo"
	git init -q "$repo"
	git -C "$repo" config user.email t@t
	git -C "$repo" config user.name t
	self="$SCRIPT_DIR/$(basename "$0")"
	br="$(git -C "$repo" symbolic-ref --short HEAD)"

	local old="2026-01-01T00:00:00Z" old2="2026-01-01T12:00:00Z" new="2026-01-02T00:00:00Z"
	comm() { # comm <date> <message>: one fixture commit
		git -C "$repo" add -A
		GIT_COMMITTER_DATE="$1" GIT_AUTHOR_DATE="$1" git -C "$repo" commit -q -m "$2"
	}
	tagpair() { # tagpair <dir> <version>: the release name plus the twin tag
		local dir="$1" ver="$2"
		git -C "$repo" tag -a "$dir/$ver" -m "$dir/$ver"
		if [[ "$dir" =~ /v[0-9]+$ ]]; then
			git -C "$repo" tag -a "${dir%/v[0-9]*}/$ver" -m "${dir%/v[0-9]*}/$ver"
		fi
	}
	mod() { # mod <dir> <module-path> <package>
		mkdir -p "$repo/$1"
		printf 'module %s\n\ngo 1.27\n' "$2" >"$repo/$1/go.mod"
		printf 'package %s\n' "$3" >"$repo/$1/$3.go"
	}
	run() { # run <args...>: the script inside the fixture; sets rc and OUT
		rc=0
		OUT="$(cd "$repo" && UNTAGGED_TRAINS_FILE="$tmp/untagged.txt" bash "$self" "$@" 2>&1)" || rc=$?
	}
	pass() { echo "  ✓ PASS: $1"; }
	fail() { # fail <label> <detail>
		echo "  ✗ FAIL: $1 ($2)"
		fails=$((fails + 1))
	}
	check() { # check <label> <want-rc>
		if [ "$rc" = "$2" ]; then pass "$1"; else fail "$1" "want rc=$2, got rc=$rc"; fi
	}
	row() { # row <train>: "tag module-commits repo-commits on-master moved status" of the TSV row
		printf '%s\n' "$OUT" | awk -F'\t' -v m="$1" '$1 == m { print $2, $5, $6, $7, $8, $9 }'
	}
	expect() { # expect <label> <train> <tag> <module-commits> <repo-commits> <on-master> <moved> <status>
		local got
		got="$(row "$2")"
		if [ "$got" = "$3 $4 $5 $6 $7 $8" ]; then pass "$1"; else fail "$1" "want '$3 $4 $5 $6 $7 $8', got '$got'"; fi
	}
	has() { if printf '%s\n' "$OUT" | grep -qF -- "$2"; then pass "$1"; else fail "$1" "missing '$2'"; fi; }
	lacks() { if printf '%s\n' "$OUT" | grep -qF -- "$2"; then fail "$1" "unexpected '$2'"; else pass "$1"; fi; }

	# Fixture trains: alpha (stale, prerelease tag must lose), beta (nested
	# module changes must not count), gamma (a wrong-major tag must be
	# ignored), delta (never tagged), eps (on the untag policy list), zeta
	# (twin tag form only), eta (tag on an unmerged branch), kappa (tagged at
	# its pre-/v4 path, moved at t3 with its nested trains: both paths count, the
	# move does not, nor the sibling kappa/sib or kappa/v4/extra. kappa's nested
	# mu sits at a pre-move path no rule derives (kappa/nested/mu), so only the
	# tree lookup finds it. "." (root).
	mod alpha/v4 example.com/x/alpha/v4 alpha
	mod beta/v4 example.com/x/beta/v4 beta
	mod beta/v4/sub example.com/x/beta/v4/sub sub
	mod gamma example.com/x/gamma gamma
	mod delta/v4 example.com/x/delta/v4 delta
	mod eps/v4 example.com/x/eps/v4 eps
	mod zeta/v4 example.com/x/zeta/v4 zeta
	mod eta/v4 example.com/x/eta/v4 eta
	mod kappa example.com/x/kappa/v4 kappa
	mod kappa/sib example.com/x/kappa/sib/v4 sib
	mod kappa/nested/mu example.com/x/kappa/v4/mu mu
	printf 'module example.com/x\n\ngo 1.27\n' >"$repo/go.mod"
	printf '# fixture\n' >"$repo/README.md"
	printf '# fixture untag list\neps/v4\n' >"$tmp/untagged.txt"
	comm "$old" t1
	git -C "$repo" tag -a kappa/v4.0.0 -m kappa/v4.0.0
	git -C "$repo" tag -a kappa/v4/mu/v0.1.0 -m kappa/v4/mu/v0.1.0
	tagpair alpha/v4 v4.9.0
	tagpair alpha/v4 v4.10.0-rc1
	tagpair alpha/v4 v4.10.0
	git -C "$repo" tag -a v1.0.0 -m v1.0.0
	git -C "$repo" switch -q -c side
	printf 'package eta // side\n' >"$repo/eta/v4/eta.go"
	comm "$old" s1
	tagpair eta/v4 v4.0.0
	git -C "$repo" switch -q "$br"
	printf 'package alpha // 2\n' >"$repo/alpha/v4/alpha.go"
	printf 'package kappa // 2\n' >"$repo/kappa/kappa.go"
	comm "$old2" t2
	tagpair beta/v4 v4.0.0
	git -C "$repo" tag -a gamma/v1.2.3 -m gamma/v1.2.3
	git -C "$repo" tag -a gamma/v3.0.0 -m gamma/v3.0.0
	git -C "$repo" tag -a zeta/v4.1.0 -m zeta/v4.1.0
	# The sibling and the nested module change while the train itself does not.
	printf 'package sib // 2\n' >"$repo/kappa/sib/sib.go"
	printf 'package mu // 2\n' >"$repo/kappa/nested/mu/mu.go"
	comm "$old2" t2b
	printf '# fixture 2\n' >"$repo/README.md"
	# The /vN reorg: kappa/ becomes kappa/v4/, the sibling moves below kappa/sib/v4/
	# and the nested module below kappa/v4/mu/.
	mkdir -p "$repo/kappa/v4" "$repo/kappa/sib/v4" "$repo/kappa/v4/mu"
	git -C "$repo" mv kappa/go.mod kappa/v4/go.mod
	git -C "$repo" mv kappa/kappa.go kappa/v4/kappa.go
	git -C "$repo" mv kappa/sib/go.mod kappa/sib/v4/go.mod
	git -C "$repo" mv kappa/sib/sib.go kappa/sib/v4/sib.go
	git -C "$repo" mv kappa/nested/mu/go.mod kappa/v4/mu/go.mod
	git -C "$repo" mv kappa/nested/mu/mu.go kappa/v4/mu/mu.go
	mod kappa/v4/extra example.com/x/kappa/v4/extra extra
	comm "$new" t3
	printf 'package alpha // 3\n' >"$repo/alpha/v4/alpha.go"
	printf 'package sub // 2\n' >"$repo/beta/v4/sub/sub.go"
	printf 'package kappa // 3\n' >"$repo/kappa/v4/kappa.go"
	printf 'package extra // 2\n' >"$repo/kappa/v4/extra/extra.go"
	printf 'package mu // 3\n' >"$repo/kappa/v4/mu/mu.go"
	comm "$new" t4
	git -C "$repo" tag -a zeta/v4.2.0-rc1 -m zeta/v4.2.0-rc1
	printf 'package zeta // 2\n' >"$repo/zeta/v4/zeta.go"
	printf '# notes under the pre-move directory\n' >"$repo/kappa/notes.md"
	comm "$new" t5

	run --tsv
	check "report exits 0" 0
	has "tsv header" "# train${TAB}newest_tag${TAB}tagged_at${TAB}age_days${TAB}module_commits${TAB}repo_commits${TAB}tag_on_master${TAB}moved_since_tag${TAB}status"
	expect "newest tag by version; on a base tie the release beats its release candidate" alpha/v4 alpha/v4/v4.10.0 2 5 yes no stale
	expect "nested module changes are not the parent train's" beta/v4 beta/v4/v4.0.0 0 4 yes no current
	expect "a wrong-major tag is ignored on a suffix-less path" gamma gamma/v1.2.3 0 4 yes no current
	expect "twin tag form only; a release candidate of a higher version is the newest tag" zeta/v4 zeta/v4.2.0-rc1 1 1 yes no stale
	expect "a tag off master is marked, not failed" eta/v4 eta/v4/v4.0.0 0 5 no no current
	expect "the root train counts root files only" . v1.0.0 1 5 yes no stale
	expect "a train tagged before its /vN move counts both paths: not the move, the sibling, the nested module or a later file under the old directory" kappa/v4 kappa/v4.0.0 2 5 yes yes stale
	expect "a nested train without a /vN directory name moved with its parent counts both paths too" kappa/v4/mu kappa/v4/mu/v0.1.0 2 5 yes yes stale
	age="$(printf '%s\n' "$OUT" | awk -F'\t' '$1 == "alpha/v4" { print $4 }')"
	if [ "${age:-}" -ge 360 ] 2>/dev/null; then pass "age is days since the tagged commit (got $age)"; else fail "age is days since the tagged commit" "got '$age'"; fi

	run
	check "table report exits 0" 0
	has "tagged train count" "8 tagged trains: 5 with unreleased changes, 3 current."
	has "table marks a train tagged before its move" "kappa/v4*"
	has "never-tagged trains are listed" "Never tagged (no lag to measure): beta/v4/sub, delta/v4, kappa/sib/v4, kappa/v4/extra."
	has "untag policy trains are counted and skipped" "1 on the untag policy list (ADR-0152), skipped."

	run --fail-over 0
	check "MUTATION: --fail-over 0 fails while trains have unreleased changes" 1
	has "the gate names a tripped train" "::error::tag lag: alpha/v4"
	run --fail-over 1
	check "MUTATION: one commit over the limit trips" 1
	run --fail-over 2
	check "gate holds at the limit" 0
	run --older-than 30
	check "MUTATION: an old tag with unreleased changes trips" 1
	has "the age gate names the stale train" "::error::tag lag: zeta/v4"
	lacks "an old tag without unreleased changes does not trip" "::error::tag lag: beta/v4"
	run --older-than 3650
	check "age gate holds under the limit" 0

	run --json
	check "json exits 0" 0
	has "json carries the counts" '"module_commits": 2'
	has "json marks a train tagged before its move" '"moved_since_tag": true'
	if command -v python3 >/dev/null 2>&1; then
		if printf '%s\n' "$OUT" | python3 -m json.tool >/dev/null 2>&1; then pass "json parses"; else fail "json parses" "python3 rejected the document"; fi
	fi

	run --fail-over x
	check "usage: a non-integer limit" 2
	run --tsv --json
	check "usage: two output formats" 2
	run --bogus
	check "usage: an unknown flag" 2

	git clone -q --depth 1 "file://$repo" "$tmp/shallow"
	rc=0
	OUT="$(cd "$tmp/shallow" && bash "$self" --tsv 2>&1)" || rc=$?
	check "MUTATION: a shallow clone is refused (its counts would be wrong)" 2
	has "the shallow message names the repair" "--unshallow"

	tagpair alpha/v4 v4.12.0
	tagpair zeta/v4 v4.2.0
	git -C "$repo" tag -a kappa/v4.0.1 -m kappa/v4.0.1
	git -C "$repo" tag -a kappa/v4/mu/v0.1.1 -m kappa/v4/mu/v0.1.1
	git -C "$repo" tag -a v1.0.1 -m v1.0.1
	run --tsv --fail-over 0
	check "green once every moved train is tagged" 0
	expect "the healed train reads its new tag" alpha/v4 alpha/v4/v4.12.0 0 0 yes no current
	expect "the release beats the release candidate on a base tie" zeta/v4 zeta/v4/v4.2.0 0 0 yes no current
	expect "a tag cut after the move reads today's path only" kappa/v4 kappa/v4.0.1 0 0 yes no current
	expect "the nested train reads today's path after its own cut" kappa/v4/mu kappa/v4/mu/v0.1.1 0 0 yes no current
	run --fail-over 0
	has "no train left with unreleased changes" "8 tagged trains: 0 with unreleased changes, 8 current."

	if [ "$fails" -eq 0 ]; then
		echo "check-tag-lag self-test passed."
		return 0
	fi
	echo "check-tag-lag self-test FAILED ($fails failing leg(s))."
	return 1
}

while [ $# -gt 0 ]; do
	case "$1" in
	--fail-over | --older-than)
		if [ $# -lt 2 ] || ! [[ "$2" =~ ^[0-9]+$ ]]; then
			echo "::error::$1 needs a non-negative integer argument, got '${2:-}'" >&2
			usage >&2
			exit 2
		fi
		if [ "$1" = "--fail-over" ]; then FAIL_OVER="$2"; else OLDER_THAN="$2"; fi
		shift 2
		;;
	--tsv | --json)
		if [ "$FORMAT" != "table" ]; then
			echo "::error::--tsv and --json are alternatives, not a combination" >&2
			usage >&2
			exit 2
		fi
		FORMAT="${1#--}"
		shift
		;;
	--self-test)
		self_test
		exit $?
		;;
	--help | -h)
		usage
		exit 0
		;;
	*)
		echo "::error::unknown argument '$1'" >&2
		usage >&2
		exit 2
		;;
	esac
done

cd "$(git rev-parse --show-toplevel)"

if [ "$(git rev-parse --is-shallow-repository)" = "true" ]; then
	die 2 "shallow clone: commit counts since a tag need the full history. Run: git fetch --tags --unshallow"
fi

declare -a ALL_TAGS=()
while IFS= read -r tag; do
	ALL_TAGS+=("$tag")
done < <(git tag --list | grep -E "$SEMVER_TAG_RE" || true)

# GO_MOD_FIRST_ADD[<path>/go.mod] = the oldest commit on master that added the
# file: where each train's directory began. One history walk for all trains.
declare -A GO_MOD_FIRST_ADD=()
while IFS= read -r line; do
	case "$line" in
	@*) add_commit="${line#@}" ;;
	go.mod) ;;
	*) [ -n "$line" ] && GO_MOD_FIRST_ADD["$line"]="$add_commit" ;;
	esac
done < <(git log --no-renames --diff-filter=A --format='@%H' --name-only -- '*/go.mod' go.mod)

# newest_tag <module-dir> <module-path>: prints the train's newest tag, or
# nothing when it never published a version the module path allows.
newest_tag() {
	local dir="$1" module_path="$2" tag ver prefix best=""
	local -a prefixes=()
	if [ "$dir" = "." ]; then
		prefixes=("")
	elif [[ "$dir" =~ /v[0-9]+$ ]]; then
		prefixes=("$dir/" "${dir%/v[0-9]*}/")
	else
		prefixes=("$dir/")
	fi
	for tag in "${ALL_TAGS[@]}"; do
		for prefix in "${prefixes[@]}"; do
			[[ "$tag" == "$prefix"* ]] || continue
			ver="${tag#"$prefix"}"
			[[ "$ver" =~ $SEMVER_VERSION_RE ]] || continue
			path_matches_major "$module_path" "$ver" || continue
			if [ -z "$best" ] || newer_than "$ver" "${best##*/}"; then
				best="$tag"
			fi
		done
	done
	printf '%s' "$best"
}

# module_dirs_below <base-dir>: every module directory strictly below <base-dir>.
module_dirs_below() {
	local base="$1" m
	for m in "${MODULE_DIRS[@]}"; do
		[[ "$m" == "$base"/* ]] || continue
		printf '%s\n' "$m"
	done
}

# module_dirs_ever: every directory that ever held a go.mod on master, today's
# module directories included (the keys of GO_MOD_FIRST_ADD).
module_dirs_ever() {
	local p
	for p in "${!GO_MOD_FIRST_ADD[@]}"; do
		printf '%s\n' "${p%/go.mod}"
	done
}

# pre_move_dir <move-commit> <module-path>: the directory that held the go.mod
# declaring <module-path> right before <move-commit> (its first parent's
# tree); nothing when there is none.
pre_move_dir() {
	local escaped="${2//./\\.}" hits
	hits="$(git grep -l -E -e "^module[[:space:]]+${escaped}[[:space:]]*$" "$1^" -- '*/go.mod' 2>/dev/null)" || true
	[ -n "$hits" ] || return 0
	hits="${hits%%$'\n'*}"
	dirname "${hits#*:}"
}

# old_form <module-dir>: the directory's path before the /vN reorg (middleware/v4 →
# middleware, event/v4/eventtest → event/eventtest), or nothing for a path
# without a /vN segment.
old_form() {
	if [[ "$1" =~ ^(.+)/v[0-9]+(/.+)?$ ]]; then
		printf '%s\n' "${BASH_REMATCH[1]}${BASH_REMATCH[2]}"
	fi
}

# pre_move_plan <module-dir> <module-path> <tag>: for a train tagged before its
# directory moved, the move commit followed by the pathspecs of the train's
# PRE-MOVE directory: the directory itself minus every module directory below
# it in the tree just before the move, and below it today (a move can span
# commits).
pre_move_plan() {
	local dir="$1" module_path="$2" tag="$3" added old sub key
	key="$dir/go.mod"
	added="${GO_MOD_FIRST_ADD[$key]:-}"
	[ -n "$added" ] || die 1 "$dir: $tag predates $dir/go.mod and no commit on master adds it"
	old="$(pre_move_dir "$added" "$module_path")"
	[ -n "$old" ] || old="$(old_form "$dir")"
	printf '%s\n%s\n' "$added" "$old"
	while IFS= read -r sub; do
		[ "$sub" != "$old" ] || continue
		printf ':(exclude)%s\n' "$sub"
	done < <(git ls-tree -r --name-only "$added^" -- "$old" | sed -n -e 's|^\(.*\)/go\.mod$|\1|p')
	while IFS= read -r sub; do
		printf ':(exclude)%s\n' "$sub"
	done < <(module_dirs_below "$old")
}

# train_row <module-dir> <tag> <module-path> → the TSV row, train-last for the sort:
# module_commits, repo_commits, age_days, on_master, moved, tag, tagged_at, dir, status.
train_row() {
	local dir="$1" tag="$2" module_path="$3" commit sub on_master moved=no
	commit="$(git rev-parse -q --verify "refs/tags/$tag^{commit}" 2>/dev/null)" ||
		die 2 "tag $tag does not resolve to a commit (shallow clone? run: git fetch --tags --unshallow)"
	local -a pathspecs=("$dir")
	if [ "$dir" = "." ]; then
		# The root train owns no module file, at today's path or at any earlier one.
		while IFS= read -r sub; do
			pathspecs+=(":(exclude)$sub")
		done < <(module_dirs_ever)
	else
		while IFS= read -r sub; do
			pathspecs+=(":(exclude)$sub")
		done < <(module_dirs_below "$dir")
	fi
	local module_commits repo_commits age_days status
	if [ "$dir" != "." ] && ! git cat-file -e "$commit:$dir/go.mod" 2>/dev/null; then
		# Tagged before the directory's /vN move (any depth: a nested train such
		# as testutil/pgtestcontainer/v4 moved with its parent): count the
		# pre-move directory up to the move as well, and drop the move commit.
		local plan move_commit spec old_commits new_commits
		local -a ospecs=()
		plan="$(pre_move_plan "$dir" "$module_path" "$tag")"
		move_commit="${plan%%$'\n'*}"
		while IFS= read -r spec; do
			ospecs+=("$spec")
		done <<<"${plan#*$'\n'}"
		moved=yes
		old_commits="$(git rev-list "$move_commit" "^$commit" -- "${ospecs[@]}")"
		new_commits="$(git rev-list HEAD "^$commit" -- "${pathspecs[@]}")"
		module_commits="$(printf '%s\n%s\n' "$old_commits" "$new_commits" |
			LC_ALL=C sort -u | awk -v skip="$move_commit" 'NF && $0 != skip { n++ } END { print n + 0 }')"
	else
		module_commits="$(git rev-list --count "$commit..HEAD" -- "${pathspecs[@]}")"
	fi
	repo_commits="$(git rev-list --count "$commit..HEAD")"
	age_days="$((($(date +%s) - $(git log -1 --format=%ct "$commit")) / 86400))"
	if git merge-base --is-ancestor "$commit" HEAD; then on_master=yes; else on_master=no; fi
	if [ "$module_commits" -gt 0 ]; then status=stale; else status=current; fi
	printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' \
		"$module_commits" "$repo_commits" "$age_days" "$on_master" "$moved" "$tag" \
		"$(git log -1 --format=%cI "$commit")" "$dir" "$status"
}

json_array() { # json_array <items...>
	local out="" item
	for item in "$@"; do
		out="${out:+$out, }\"$item\""
	done
	printf '[%s]' "$out"
}

declare -a ROWS=() NEVER=() POLICY=() MODULES=() MODULE_DIRS=()
while IFS= read -r gomod; do
	MODULES+=("$gomod")
	MODULE_DIRS+=("$(dirname "${gomod#./}")")
done < <(find . -name go.mod -not -path './vendor/*' -not -path './build/*' | LC_ALL=C sort)

for gomod in "${MODULES[@]}"; do
	dir="$(dirname "$gomod")"
	dir="${dir#./}"
	[[ "$dir" =~ ^[A-Za-z0-9._/-]+$ ]] || die 1 "module directory '$dir' has unexpected characters"
	if is_untagged "$dir"; then
		POLICY+=("$dir")
		continue
	fi
	module_path="$(sed -n -E '/^[[:space:]]*module[[:space:]]/ { s/^[[:space:]]*module[[:space:]]+"?([^"[:space:]]+)"?[[:space:]]*$/\1/; p; q; }' "$gomod")"
	[ -n "$module_path" ] || die 1 "$gomod declares no module line"
	tag="$(newest_tag "$dir" "$module_path")"
	if [ -z "$tag" ]; then
		NEVER+=("$dir")
		continue
	fi
	ROWS+=("$(train_row "$dir" "$tag" "$module_path")")
done

# Stale trains first, most unreleased commits first, then by name.
declare -a SORTED=()
if [ "${#ROWS[@]}" -gt 0 ]; then
	while IFS= read -r line; do SORTED+=("$line"); done < <(printf '%s\n' "${ROWS[@]}" | LC_ALL=C sort -t "$TAB" -k1,1nr -k8,8)
fi

stale=0
MOVED_ANY=no
declare -a TRIPPED=()
for line in "${SORTED[@]+"${SORTED[@]}"}"; do
	IFS="$TAB" read -r module_commits _ age_days _ moved tag _ dir _ <<<"$line"
	if [ "$moved" = yes ]; then MOVED_ANY=yes; fi
	if [ "$module_commits" -gt 0 ]; then
		stale=$((stale + 1))
	fi
	reason=""
	if [ -n "$FAIL_OVER" ] && [ "$module_commits" -gt "$FAIL_OVER" ]; then
		reason="$module_commits module commits since $tag (limit $FAIL_OVER)"
	fi
	if [ -n "$OLDER_THAN" ] && [ "$module_commits" -gt 0 ] && [ "$age_days" -gt "$OLDER_THAN" ]; then
		reason="${reason:+$reason; }tag $age_days days old with unreleased changes (limit $OLDER_THAN days)"
	fi
	if [ -n "$reason" ]; then
		TRIPPED+=("$dir: $reason")
	fi
done

head_short="$(git rev-parse --short HEAD)"
head_at="$(git log -1 --format=%cI HEAD)"

case "$FORMAT" in
tsv)
	printf '# train\tnewest_tag\ttagged_at\tage_days\tmodule_commits\trepo_commits\ttag_on_master\tmoved_since_tag\tstatus\n'
	for line in "${SORTED[@]+"${SORTED[@]}"}"; do
		printf '%s\n' "$line" | awk -F'\t' '{ print $8 "\t" $6 "\t" $7 "\t" $3 "\t" $1 "\t" $2 "\t" $4 "\t" $5 "\t" $9 }'
	done
	;;
json)
	{
		printf '{\n  "head": "%s",\n  "head_committed_at": "%s",\n' "$head_short" "$head_at"
		printf '  "fail_over": %s,\n  "older_than": %s,\n' "${FAIL_OVER:-null}" "${OLDER_THAN:-null}"
		printf '  "trains": ['
		first=1
		for line in "${SORTED[@]+"${SORTED[@]}"}"; do
			IFS="$TAB" read -r module_commits repo_commits age_days on_master moved tag tagged_at dir status <<<"$line"
			if [ "$first" = 1 ]; then first=0; else printf ','; fi
			if [ "$on_master" = yes ]; then on_master=true; else on_master=false; fi
			if [ "$moved" = yes ]; then moved=true; else moved=false; fi
			printf '\n    {"train": "%s", "newest_tag": "%s", "tagged_at": "%s", "age_days": %s, "module_commits": %s, "repo_commits": %s, "tag_on_master": %s, "moved_since_tag": %s, "status": "%s"}' \
				"$dir" "$tag" "$tagged_at" "$age_days" "$module_commits" "$repo_commits" "$on_master" "$moved" "$status"
		done
		if [ "$first" = 0 ]; then printf '\n  '; fi
		printf '],\n'
		printf '  "never_tagged": %s,\n' "$(json_array "${NEVER[@]+"${NEVER[@]}"}")"
		printf '  "untagged_policy": %s,\n' "$(json_array "${POLICY[@]+"${POLICY[@]}"}")"
		printf '  "tripped": %s\n}\n' "$(json_array "${TRIPPED[@]+"${TRIPPED[@]}"}")"
	}
	;;
table)
	echo "Tag lag: newest tag per train vs master (HEAD $head_short, $head_at)"
	echo "commits = commits touching the train's own directory since its tag, nested modules excluded; repo = every commit since then."
	if [ "$MOVED_ANY" = yes ]; then
		echo "* tagged before the directory's /vN move: commits under the pre-move directory count too, the move commit does not."
	fi
	if [ "${#SORTED[@]}" -gt 0 ]; then
		printf '%s\n' "${SORTED[@]}" | awk -F'\t' '
			{
				n++
				train[n] = $8; tag[n] = $6; when[n] = substr($7, 1, 10); age[n] = $3
				mod[n] = $1; rep[n] = $2; on[n] = $4; st[n] = $9
				if ($5 == "yes") train[n] = train[n] "*"
				if (length(train[n]) > w1) w1 = length(train[n])
				if (length(tag[n]) > w2) w2 = length(tag[n])
			}
			END {
				if (length("TRAIN") > w1) w1 = length("TRAIN")
				if (length("NEWEST TAG") > w2) w2 = length("NEWEST TAG")
				printf "%-*s  %-*s  %s  %3s  %7s  %5s  %s  %s\n", w1, "TRAIN", w2, "NEWEST TAG", "TAGGED", "AGE", "COMMITS", "REPO", "ON MASTER", "STATUS"
				for (i = 1; i <= n; i++)
					printf "%-*s  %-*s  %s  %3s  %7s  %5s  %-8s  %s\n", w1, train[i], w2, tag[i], when[i], age[i], mod[i], rep[i], on[i], st[i]
			}'
	fi
	;;
esac

if [ "$FORMAT" = "table" ]; then
	printf '%d tagged trains: %d with unreleased changes, %d current.' "${#SORTED[@]}" "$stale" "$((${#SORTED[@]} - stale))"
	if [ "${#NEVER[@]}" -gt 0 ]; then
		printf ' Never tagged (no lag to measure): %s.' "$(join_by ', ' "${NEVER[@]}")"
	fi
	if [ "${#POLICY[@]}" -gt 0 ]; then
		printf ' %d on the untag policy list (ADR-0152), skipped.' "${#POLICY[@]}"
	fi
	printf '\n'
fi

if [ -n "$FAIL_OVER" ] || [ -n "$OLDER_THAN" ]; then
	if [ "${#TRIPPED[@]}" -gt 0 ]; then
		for item in "${TRIPPED[@]}"; do
			echo "::error::tag lag: $item"
		done
		echo "✗ check-tag-lag: ${#TRIPPED[@]} train(s) over the limit. Cut their release (scripts/tag-release.sh <dir> <version> \"<description>\", scripts/batch-release.sh for a wave) or raise the limit deliberately."
		exit 1
	fi
	echo "✅ check-tag-lag: no train over the limit (--fail-over ${FAIL_OVER:-unset}, --older-than ${OLDER_THAN:-unset})."
fi
