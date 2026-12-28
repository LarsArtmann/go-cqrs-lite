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
	# its pre-/v4 path, moved at t3: both paths count, the move does not, nor
	# its sibling kappa/sib or the nested kappa/v4/extra), "." (root).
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
	printf 'module example.com/x\n\ngo 1.27\n' >"$repo/go.mod"
	printf '# fixture\n' >"$repo/README.md"
	printf '# fixture untag list\neps/v4\n' >"$tmp/untagged.txt"
	comm "$old" t1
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
	comm "$old2" t2
	tagpair beta/v4 v4.0.0
	git -C "$repo" tag -a gamma/v1.2.3 -m gamma/v1.2.3
	git -C "$repo" tag -a gamma/v3.0.0 -m gamma/v3.0.0
	git -C "$repo" tag -a zeta/v4.1.0 -m zeta/v4.1.0
	printf '# fixture 2\n' >"$repo/README.md"
	comm "$new" t3
	printf 'package alpha // 3\n' >"$repo/alpha/v4/alpha.go"
	printf 'package sub // 2\n' >"$repo/beta/v4/sub/sub.go"
	comm "$new" t4
	git -C "$repo" tag -a zeta/v4.2.0-rc1 -m zeta/v4.2.0-rc1
	printf 'package zeta // 2\n' >"$repo/zeta/v4/zeta.go"
	comm "$new" t5

	run --tsv
	check "report exits 0" 0
	has "tsv header" "# train${TAB}newest_tag${TAB}tagged_at${TAB}age_days${TAB}module_commits${TAB}repo_commits${TAB}tag_on_master${TAB}status"
	expect "newest tag by version; on a base tie the release beats its release candidate" alpha/v4 alpha/v4/v4.10.0 2 4 yes stale
	expect "nested module changes are not the parent train's" beta/v4 beta/v4/v4.0.0 0 3 yes current
	expect "a wrong-major tag is ignored on a suffix-less path" gamma gamma/v1.2.3 0 3 yes current
	expect "twin tag form only; a release candidate of a higher version is the newest tag" zeta/v4 zeta/v4.2.0-rc1 1 1 yes stale
	expect "a tag off master is marked, not failed" eta/v4 eta/v4/v4.0.0 0 4 no current
	expect "the root train counts root files only" . v1.0.0 1 4 yes stale
	age="$(printf '%s\n' "$OUT" | awk -F'\t' '$1 == "alpha/v4" { print $4 }')"
	if [ "${age:-}" -ge 360 ] 2>/dev/null; then pass "age is days since the tagged commit (got $age)"; else fail "age is days since the tagged commit" "got '$age'"; fi

	run
	check "table report exits 0" 0
	has "tagged train count" "6 tagged trains: 3 with unreleased changes, 3 current."
	has "never-tagged trains are listed" "Never tagged (no lag to measure): beta/v4/sub, delta/v4."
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
	git -C "$repo" tag -a v1.0.1 -m v1.0.1
	run --tsv --fail-over 0
	check "green once every moved train is tagged" 0
	expect "the healed train reads its new tag" alpha/v4 alpha/v4/v4.12.0 0 0 yes current
	expect "the release beats the release candidate on a base tie" zeta/v4 zeta/v4/v4.2.0 0 0 yes current
	run --fail-over 0
	has "no train left with unreleased changes" "6 tagged trains: 0 with unreleased changes, 6 current."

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

# train_row <module-dir> <tag> → the TSV row, train-last for the sort:
# module_commits, repo_commits, age_days, on_master, tag, tagged_at, dir, status.
train_row() {
	local dir="$1" tag="$2" commit sub on_master
	commit="$(git rev-parse -q --verify "refs/tags/$tag^{commit}" 2>/dev/null)" ||
		die 2 "tag $tag does not resolve to a commit (shallow clone? run: git fetch --tags --unshallow)"
	local -a pathspecs=("$dir") nested=()
	while IFS= read -r sub; do
		nested+=(":(exclude)$sub")
	done < <(find "$dir" -mindepth 2 -name go.mod -not -path '*/vendor/*' | sed -e 's|/go\.mod$||' -e 's|^\./||')
	pathspecs+=("${nested[@]+"${nested[@]}"}")
	local module_commits repo_commits age_days status
	module_commits="$(git rev-list --count "$commit..HEAD" -- "${pathspecs[@]}")"
	repo_commits="$(git rev-list --count "$commit..HEAD")"
	age_days="$((($(date +%s) - $(git log -1 --format=%ct "$commit")) / 86400))"
	if git merge-base --is-ancestor "$commit" HEAD; then on_master=yes; else on_master=no; fi
	if [ "$module_commits" -gt 0 ]; then status=stale; else status=current; fi
	printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' \
		"$module_commits" "$repo_commits" "$age_days" "$on_master" "$tag" \
		"$(git log -1 --format=%cI "$commit")" "$dir" "$status"
}

json_array() { # json_array <items...>
	local out="" item
	for item in "$@"; do
		out="${out:+$out, }\"$item\""
	done
	printf '[%s]' "$out"
}

declare -a ROWS=() NEVER=() POLICY=() MODULES=()
while IFS= read -r gomod; do
	MODULES+=("$gomod")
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
	ROWS+=("$(train_row "$dir" "$tag")")
done

# Stale trains first, most unreleased commits first, then by name.
declare -a SORTED=()
if [ "${#ROWS[@]}" -gt 0 ]; then
	while IFS= read -r line; do SORTED+=("$line"); done < <(printf '%s\n' "${ROWS[@]}" | LC_ALL=C sort -t "$TAB" -k1,1nr -k7,7)
fi

stale=0
declare -a TRIPPED=()
for line in "${SORTED[@]+"${SORTED[@]}"}"; do
	IFS="$TAB" read -r module_commits _ age_days _ tag _ dir _ <<<"$line"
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
	printf '# train\tnewest_tag\ttagged_at\tage_days\tmodule_commits\trepo_commits\ttag_on_master\tstatus\n'
	for line in "${SORTED[@]+"${SORTED[@]}"}"; do
		printf '%s\n' "$line" | awk -F'\t' '{ print $7 "\t" $5 "\t" $6 "\t" $3 "\t" $1 "\t" $2 "\t" $4 "\t" $8 }'
	done
	;;
json)
	{
		printf '{\n  "head": "%s",\n  "head_committed_at": "%s",\n' "$head_short" "$head_at"
		printf '  "fail_over": %s,\n  "older_than": %s,\n' "${FAIL_OVER:-null}" "${OLDER_THAN:-null}"
		printf '  "trains": ['
		first=1
		for line in "${SORTED[@]+"${SORTED[@]}"}"; do
			IFS="$TAB" read -r module_commits repo_commits age_days on_master tag tagged_at dir status <<<"$line"
			if [ "$first" = 1 ]; then first=0; else printf ','; fi
			if [ "$on_master" = yes ]; then on_master=true; else on_master=false; fi
			printf '\n    {"train": "%s", "newest_tag": "%s", "tagged_at": "%s", "age_days": %s, "module_commits": %s, "repo_commits": %s, "tag_on_master": %s, "status": "%s"}' \
				"$dir" "$tag" "$tagged_at" "$age_days" "$module_commits" "$repo_commits" "$on_master" "$status"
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
	if [ "${#SORTED[@]}" -gt 0 ]; then
		printf '%s\n' "${SORTED[@]}" | awk -F'\t' '
			{
				n++
				train[n] = $7; tag[n] = $5; when[n] = substr($6, 1, 10); age[n] = $3
				mod[n] = $1; rep[n] = $2; on[n] = $4; st[n] = $8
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
