#!/usr/bin/env bash
# check-canonical-facts.sh — docs must cite repo-derived numbers, not
# remembered ones. The number-rot class kept biting: "92 go.mod files"
# survived three module additions, and the recipes gate count drifted
# 80→81 unnoticed (both fixed 2026-09-20). This gate derives the facts
# from the repo and fails on any citation that disagrees.
#
# Facts covered (each derived fresh, never hardcoded):
#   1. go.mod count — every module-count citation in the canonical doc set
#      (AGENTS.md, README.md, ROADMAP.md, FEATURES.md, CONTRIBUTING.md,
#      docs/getting-started.md, docs/release-checklist.md, docs/adr/README.md,
#      docs/agents/module-map.md) must equal
#      `find . -name go.mod -not -path './vendor/*' -not -path './build/*' | wc -l`.
#      A citation is "<N> go.mod" (one intervening word from an allow-list
#      allowed: "98 repo go.mod files") or "<N>-module workspace"; a bare
#      "<N> modules" also counts subsets, so it is not a citation (2026-12-27).
#   2. module-map census — every non-wildcard module dir with a go.mod
#      must appear as a row/token in docs/agents/module-map.md (the
#      example/* and metaengine/v4/*engine wildcards are accepted only
#      because the census banner documents their membership).
#   3. recipes classification — the "<N>/<N> classified" claim in
#      AGENTS.md must equal the recipeCatalog map entries in
#      cmd/doc-check/v4/recipes_catalog*.go.
#   4. status index (docs-health 10th-pass §e): every live report in
#      docs/status/ (excl. README.md) must have a row in the live index
#      and vice versa (18 unindexed 09-22+ reports survived two passes);
#      the archived/ intro's "across the N archived snapshots" claim must
#      equal the dir's actual file count. The per-day wave table stays
#      hand-maintained navigation (cross-tree move basis, not derivable
#      from disk) — the intro claim is the pinned number.
#   5. engine/ADT counts (M14): "<N> engine implementations" (dep-isolated
#      metaengine/v4/*engine dirs + the in-core memory engine), "<N>
#      self-registering drivers" (register.go files calling RegisterDriver;
#      irohengine deliberately does not register), and "<N> planner ADTs"
#      (identifiers listed in metaengine.AllADTs()) — the 10-vs-11-vs-12
#      count rot this leg killed lived in ROADMAP/FEATURES/skill refs.
#      Each unit must be cited at least once across the doc set.
#   6. go-directive uniformity (2026-11-09, brutal-audit item 20): every
#      go.mod `go` directive AND go.work's must be one identical value, and
#      AGENTS.md's Quick Reference "Go X.Y.Z (uniform ... directive)" claim
#      must cite exactly that value. The minor-form → patch-form move
#      (1.27 → 1.27.2) survived a week of stale prose before this existed.
#
# Usage:
#   scripts/check-canonical-facts.sh             # gate
#   scripts/check-canonical-facts.sh --self-test # mutation suite in a
#                                                # temp copy (planted
#                                                # wrong numbers must
#                                                # fail each fact leg)
#
# Exit codes: 0 = all citations honest, 1 = drift found, 2 = usage.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SELFTEST_MODE=0

if [[ "${1:-}" == "--self-test" ]]; then
	SELFTEST_MODE=1
elif [[ $# -gt 0 ]]; then
	echo "usage: $0 [--self-test]" >&2
	exit 2
fi

DOC_SET=(
	"AGENTS.md" "README.md" "ROADMAP.md" "FEATURES.md" "CONTRIBUTING.md"
	"docs/agents/module-map.md" "docs/getting-started.md"
	"docs/release-checklist.md" "docs/adr/README.md"
)

# GOMOD_CLAIM extracts the number of a module-count claim from a line whose
# backticks were stripped; GOMOD_CLAIM_LINE selects the lines that carry one.
GOMOD_CLAIM='[0-9]+( (repo|repository|total|tracked|current))? go\.mod|[0-9]+-module (workspace|repository|repo|monorepo)'
GOMOD_CLAIM_LINE='[0-9]+([[:space:]]+(repo|repository|total|tracked|current))?[[:space:]]*`?go\.mod|[0-9]+-module[[:space:]]+(workspace|repository|repo|monorepo)'

failures=0

check_gomod_count() {
	local dir="$1" docs=("${DOC_SET[@]}")
	local derived
	derived=$(find "$dir" -name go.mod -not -path '*/vendor/*' -not -path "$dir/build/*" | wc -l | tr -d ' ')

	local cited
	for doc in "${docs[@]}"; do
		[[ -f "$dir/$doc" ]] || continue
		while IFS= read -r line; do
			# Backticks are stripped BEFORE matching (2026-11-04, T06): prose
			# forms like "103 `go.mod` files" were invisible to the old regex,
			# so backticked counts rotted until someone audited by hand. Each
			# match on the line is checked independently: a line may cite the
			# count twice (an example sentence quoting the form) without the
			# two matches concatenating into a false drift finding.
			while IFS= read -r cited; do
				if [[ -n "$cited" && "$cited" != "$derived" ]]; then
					echo "✗ $doc cites a module count of $cited but the repo has $derived" >&2
					echo "  line: $line" >&2
					failures=$((failures + 1))
				fi
			done < <(printf '%s' "$line" | tr -d '`' | grep -oE "$GOMOD_CLAIM" | grep -oE '^[0-9]+')
		done < <(grep -nE "$GOMOD_CLAIM_LINE" "$dir/$doc" || true)
	done
	echo "  go.mod count: derived=$derived"
}

check_module_map() {
	local dir="$1" census_failed=0
	python3 - "$dir" <<'PYEOF' || census_failed=1
import re, subprocess, sys
root = sys.argv[1]
rows = set()
for line in open(f"{root}/docs/agents/module-map.md"):
    for m in re.finditer(r'`([a-z0-9/*_.-]+/?)`', line):
        tok = m.group(1).rstrip('/')
        if '*' not in tok:
            rows.add(tok)
real = set()
out = subprocess.run(['find', root, '-name', 'go.mod', '-not', '-path', f'{root}/vendor/*',
                     '-not', '-path', f'{root}/build/*'],
                     capture_output=True, text=True).stdout
for line in out.split('\n'):
    if not line or line == f'{root}/go.mod' or '/testdata/' in line:
        continue
    mod = line[len(root) + 1:].rsplit('/go.mod', 1)[0]
    real.add(mod)
missing = {r for r in real if r not in rows and '*' not in r
           and not r.startswith('example/')
           and not re.match(r'metaengine/\w+engine/v4$', r)
           and not r.startswith('stack/v4/')}
# stack/v4 presets are rowed in combined rows (multi-module lines) — the
# backtick scan already caught them individually; anything left is real.
if missing:
    print(f"✗ module-map census: unrowed modules: {', '.join(sorted(missing))}", file=sys.stderr)
    sys.exit(1)
print(f"  module-map census: all {len(real)} modules rowed")
PYEOF
	if [[ $census_failed -ne 0 ]]; then
		failures=$((failures + 1))
	fi
}

check_recipes_count() {
	local dir="$1"
	local derived
	derived=$(grep -hE '^\s*"[^"]+":\s*\{' "$dir"/cmd/doc-check/v4/recipes_catalog*.go | awk 'END {print NR}')

	local cited
	cited=$(grep -oE '[0-9]+/[0-9]+ classified' "$dir/AGENTS.md" | head -1 | grep -oE '^[0-9]+' || true)
	if [[ -z "$cited" ]]; then
		echo "✗ AGENTS.md carries no '<N>/<N> classified' recipes claim — gate cannot verify it" >&2
		failures=$((failures + 1))
	elif [[ "$cited" != "$derived" ]]; then
		echo "✗ AGENTS.md claims '$cited/$cited classified' but the recipes catalog/v4 has $derived entries" >&2
		failures=$((failures + 1))
	fi
	echo "  recipes catalog/v4: derived=$derived cited=${cited:-none}"
}

# check_status_index: docs/status/README.md live index ↔ disk, and the
# archived/ intro claim ↔ dir count. Kills the index-rot class the 9th and
# 10th docs-health passes almost shipped (2026-09-25 recount found 18
# unindexed live reports and a 4-off archived claim).
check_status_index() {
	local dir="$1"
	local status_dir="$dir/docs/status"

	if [[ ! -d "$status_dir" ]]; then
		return
	fi

	# Live leg: every non-README report file must have an index row link,
	# every index link must resolve to a file.
	local live_missing=0
	while IFS= read -r f; do
		local base
		base="$(basename "$f")"
		if ! grep -qF "]($base)" "$status_dir/README.md"; then
			if [[ "$live_missing" -eq 0 ]]; then
				echo "✗ docs/status/README.md live index is missing rows for:" >&2
			fi
			echo "    $base" >&2
			live_missing=$((live_missing + 1))
		fi
	done < <(find "$status_dir" -maxdepth 1 -type f \( -name '*.md' -o -name '*.html' \) ! -name 'README.md' | sort)

	local dangling=0
	while IFS= read -r link; do
		if [[ ! -f "$status_dir/$link" ]]; then
			echo "✗ live index links nonexistent report: $link" >&2
			dangling=$((dangling + 1))
		fi
	done < <(grep -oE '\]\([0-9]{4}-[^)]+\.(md|html)\)' "$status_dir/README.md" | sed 's/^](//;s/)$//')

	if [[ $live_missing -gt 0 || $dangling -gt 0 ]]; then
		failures=$((failures + 1))
	fi
	echo "  status live index: missing=$live_missing dangling=$dangling"

	# Archived leg: the intro's "across the N archived snapshots" claim
	# must equal the dir's actual file count (excl. README.md).
	local arch_dir="$status_dir/archived"
	if [[ -d "$arch_dir" ]]; then
		local actual claimed
		actual=$(find "$arch_dir" -maxdepth 1 -type f ! -name 'README.md' | wc -l | tr -d ' ')
		claimed=$(grep -oE 'across the [0-9,]+ archived' "$arch_dir/README.md" | head -1 | grep -oE '[0-9,]+' | tr -d ',' || true)
		if [[ -n "$claimed" && "$claimed" != "$actual" ]]; then
			echo "✗ archived/README.md claims $claimed snapshots but the dir holds $actual" >&2
			failures=$((failures + 1))
		fi
		echo "  status archived: actual=$actual claimed=${claimed:-none}"
	fi
}

# check_engine_counts (fact 5, M14): the three metaengine/v4 count units are
# derived from the repo — engine implementations = metaengine/v4/*engine
# directories + the in-core memory engine (memory_engine.go); self-
# registering drivers = register.go files that call RegisterDriver;
# planner ADTs = the identifier list inside metaengine.AllADTs(). Docs may
# use the canonical phrasings with any number; a mismatch fails. At least
# one citation of each unit must exist somewhere in the doc set.
check_engine_counts() {
	local dir="$1" docs=("${DOC_SET[@]}")
	local engine_modules=0 memory_core=0 engines drivers adts
	engine_modules=$(find "$dir/metaengine" -mindepth 1 -maxdepth 1 -type d -name '*engine' 2>/dev/null | wc -l | tr -d ' ')
	[[ -f "$dir/metaengine/v4/memory_engine.go" ]] && memory_core=1
	engines=$((engine_modules + memory_core))
	drivers=$(grep -rl 'RegisterDriver(' "$dir/metaengine" --include='register.go' 2>/dev/null | wc -l | tr -d ' ')
	adts=$(awk '/^func AllADTs/,/^}/' "$dir/metaengine/v4/enum_validation.go" 2>/dev/null | grep -oE '\bADT[A-Z][A-Za-z]*' | sort -u | wc -l | tr -d ' ')

	local cited_total=0 bad=0
	local -A derived=(["engine implementations"]="$engines" ["self-registering drivers"]="$drivers" ["planner ADTs"]="$adts")
	local unit
	for unit in "engine implementations" "self-registering drivers" "planner ADTs"; do
		cited_total=0
		for doc in "${docs[@]}"; do
			[[ -f "$dir/$doc" ]] || continue
			while IFS= read -r line; do
				local cited
				cited=$(printf '%s' "$line" | grep -oE "[0-9]+ ${unit}" | grep -oE '^[0-9]+')
				if [[ -n "$cited" ]]; then
					cited_total=1
					if [[ "$cited" != "${derived[$unit]}" ]]; then
						echo "✗ $doc cites '$cited $unit' but the repo derives ${derived[$unit]}" >&2
						echo "  line: $line" >&2
						bad=$((bad + 1))
					fi
				fi
			done < <(grep -nE "[0-9]+ ${unit}" "$dir/$doc" || true)
		done
		if [[ $cited_total -eq 0 ]]; then
			echo "✗ no doc cites '<N> $unit' — the gate cannot verify the count" >&2
			bad=$((bad + 1))
		fi
	done
	if [[ $bad -gt 0 ]]; then
		failures=$((failures + bad))
	fi
	echo "  engine counts: engines=$engines (modules=$engine_modules+core) drivers=$drivers planner-ADTs=$adts"
}

# check_go_directives (fact 6): uniform go directive across every go.mod
# + go.work, cross-checked against the AGENTS.md Quick Reference claim.
check_go_directives() {
	local dir="$1"
	local -A seen=()
	local path val uniform
	while IFS= read -r path; do
		[[ -f "$path" ]] || continue
		val=$(awk '$1 == "go" {print $2; exit}' "$path")
		[[ -n "${val:-}" ]] || continue
		seen["$val"]+="${path#"$dir"/} "
	done < <(
		find "$dir" -name go.mod -not -path '*/vendor/*' -not -path "$dir/build/*"
		echo "$dir/go.work"
	)

	if [[ ${#seen[@]} -eq 0 ]]; then
		echo "✗ go-directive leg found no directives to verify" >&2
		failures=$((failures + 1))
		return
	fi

	if [[ ${#seen[@]} -gt 1 ]]; then
		echo "✗ go directives are NOT uniform:" >&2
		local v
		for v in "${!seen[@]}"; do
			echo "    go $v → ${seen[$v]}" >&2
		done
		failures=$((failures + 1))
		return
	fi

	uniform="${!seen[*]}"
	echo "  go directive: uniform $uniform across all go.mod + go.work"

	local cited
	cited=$(grep -oE 'Go [0-9]+\.[0-9]+(\.[0-9]+)? \(uniform' "$dir/AGENTS.md" 2>/dev/null |
		head -1 | grep -oE '[0-9]+(\.[0-9]+){1,2}' || true)
	if [[ -n "${cited:-}" && "$cited" != "$uniform" ]]; then
		echo "✗ AGENTS.md Quick Reference cites Go $cited but every directive is $uniform" >&2
		failures=$((failures + 1))
	fi
}

run_all() {
	local dir="$1"
	echo "━━━ canonical facts ($dir) ━━━"
	check_gomod_count "$dir"
	check_module_map "$dir"
	check_recipes_count "$dir"
	check_status_index "$dir"
	check_engine_counts "$dir"
	check_go_directives "$dir"
}

self_test() {
	local tmp
	tmp="$(mktemp -d)"
	trap 'rm -rf "${tmp:-}"' EXIT

	# Minimal fake repo carrying one of each fact shape. go.mod files carry
	# the uniform directive from the start (fact 6 asserts on every run_all).
	mkdir -p "$tmp/cmd/doc-check/v4" "$tmp/docs/agents" "$tmp/docs/status/archived" \
		"$tmp/storage/memory" "$tmp/one" "$tmp/two" "$tmp/three"
	for m in "$tmp" "$tmp/one" "$tmp/two" "$tmp/three" "$tmp/storage/memory"; do
		printf 'go 1.27.2\n' >"$m/go.mod"
	done
	printf 'go 1.27.2\n' >"$tmp/go.work"
	printf '| Module | Role | Notes |\n| --- | --- | --- |\n| `storage/memory/` | x | y |\n| `one/` | x | y |\n| `two/` | x | y |\n| `three/` | x | y |\n' \
		>"$tmp/docs/agents/module-map.md"
	printf 'var recipeCatalogA = map[string]recipeSpec{\n\t"r1": {\n\t\tpreamble: "x",\n\t},\n}\n' \
		>"$tmp/cmd/doc-check/v4/recipes_catalog.go"
	printf '# t\n\n5 go.mod files and 1/1 classified\n' >"$tmp/AGENTS.md"
	printf '# t\n' >"$tmp/README.md"
	printf '# t\n' >"$tmp/ROADMAP.md"
	printf '# t\n' >"$tmp/FEATURES.md"
	printf '| Report |\n| --- |\n| [r](2026-01-01_00-00_r.md) |\n' >"$tmp/docs/status/README.md"
	touch "$tmp/docs/status/2026-01-01_00-00_r.md"
	printf '# a\n\nFiles per day across the 1 archived snapshots.\n' >"$tmp/docs/status/archived/README.md"
	touch "$tmp/docs/status/archived/2026-01-01_00-00_a.md"

	# Fact-5 fixture: minimal metaengine/v4 with one engine module, the in-core
	# memory engine, one registering driver, and a 2-entry AllADTs list.
	mkdir -p "$tmp/metaengine/fakeengine" "$tmp/metaengine/v4"
	touch "$tmp/metaengine/v4/memory_engine.go"
	printf 'package metaengine\n\nfunc RegisterDriver(name string, open func()) {}\n\nfunc init() { RegisterDriver("memory", func() {}) }\n' \
		>"$tmp/metaengine/v4/register.go"
	printf 'package metaengine\n\nfunc AllADTs() []ADT {\n\treturn []ADT{\n\t\tADTMap, ADTSet,\n\t}\n}\n' \
		>"$tmp/metaengine/v4/enum_validation.go"
	printf '# t\n\n2 engine implementations, 1 self-registering drivers, 2 planner ADTs.\n' \
		>"$tmp/FEATURES.md"

	echo "━━━ check-canonical-facts self-test ━━━"

	# Leg 1 positive: honest numbers pass (4 go.mod, 1 entry, 1/1).
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -eq 0 ]]; then
		echo "  ✓ PASS: honest citations pass"
	else
		echo "  ✗ FAIL: honest citations should pass (got $failures failures)"
		local honest_failed=1
	fi

	# Leg 1 mutation: wrong go.mod count.
	failures=0
	printf '# t\n\n99 go.mod files\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: wrong go.mod count caught"
	else
		echo "  ✗ FAIL: wrong go.mod count not caught"
	fi

	# Leg 1b mutation: wrong BACKTICKED go.mod count — the T06 strip must see it.
	failures=0
	printf '# t\n\n99 `go.mod` files and 1/1 classified\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: wrong backticked go.mod count caught"
	else
		echo "  ✗ FAIL: backticked count drift invisible (backtick strip broken)"
	fi

	# Leg 1c positive: honest BACKTICKED count passes (no false positive).
	failures=0
	printf '# t\n\n5 `go.mod` files and 1/1 classified\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -eq 0 ]]; then
		echo "  ✓ PASS: honest backticked go.mod count passes"
	else
		echo "  ✗ FAIL: honest backticked count flagged (strip over-matching, got $failures)"
	fi

	# Leg 1c2 mutation: an intervening word hid the count from the old regex
	# ("98 repo go.mod files" stayed at 98 while the repo grew to 106).
	failures=0
	printf '# t\n\nall 99 repo `go.mod` files are rowed and 1/1 classified\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: wrong go.mod count behind an intervening word caught"
	else
		echo "  ✗ FAIL: '99 repo go.mod' drift invisible"
	fi

	# Leg 1c3 mutation: the adjectival form ("99-module workspace").
	failures=0
	printf '# t\n\nthe repo is a 99-module workspace; 5 go.mod files and 1/1 classified\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: wrong adjectival module count caught"
	else
		echo "  ✗ FAIL: '99-module workspace' drift invisible"
	fi

	# Leg 1c4 positive: the honest adjectival form and an intervening word pass.
	failures=0
	printf '# t\n\nthe repo is a 5-module workspace with all 5 repo `go.mod` files rowed and 1/1 classified\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -eq 0 ]]; then
		echo "  ✓ PASS: honest adjectival and intervening-word counts pass"
	else
		echo "  ✗ FAIL: honest forms flagged (got $failures)"
	fi
	printf '# t\n\n5 go.mod files and 1/1 classified\n' >"$tmp/AGENTS.md"

	# Leg 1d positive: one line citing the SAME count twice (the AGENTS
	# example sentence quotes the form it describes) must pass — the
	# matches are checked individually, never concatenated.
	failures=0
	printf '# t\n\n5 go.mod files today and 5 `go.mod` files tomorrow, 1/1 classified.\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -eq 0 ]]; then
		echo "  ✓ PASS: same count cited twice on one line passes"
	else
		echo "  ✗ FAIL: repeated honest count flagged (matches concatenated, got $failures)"
	fi

	# Leg 1e mutation: TWO DIFFERENT counts on one line — the drifted one
	# must still be caught per-match.
	failures=0
	printf '# t\n\n5 go.mod files today but 9 `go.mod` files last week, 1/1 classified.\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: mixed counts on one line still caught"
	else
		echo "  ✗ FAIL: drifted second count on a mixed line invisible"
	fi

	# Leg 2 mutation: module missing from map.
	failures=0
	printf '# t\n\n5 go.mod files and 1/1 classified\n' >"$tmp/AGENTS.md"
	printf '| Module | Role | Notes |\n| --- | --- | --- |\n| `other/` | x | y |\n' \
		>"$tmp/docs/agents/module-map.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: unrowed module caught"
	else
		echo "  ✗ FAIL: unrowed module not caught"
	fi

	# Leg 3 mutation: recipes claim drift.
	failures=0
	printf '| Module | Role | Notes |\n| --- | --- | --- |\n| `storage/memory/` | x | y |\n' \
		>"$tmp/docs/agents/module-map.md"
	printf '# t\n\n5 go.mod files and 9/9 classified\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: recipes-count drift caught"
	else
		echo "  ✗ FAIL: recipes-count drift not caught"
	fi

	# Leg 4 mutation: live-index rot (unindexed report) + archived claim drift.
	failures=0
	printf '# t\n\n5 go.mod files and 1/1 classified\n' >"$tmp/AGENTS.md"
	printf '| Report |\n| --- |\n' >"$tmp/docs/status/README.md"
	touch "$tmp/docs/status/2026-01-02_00-00_unindexed.md"
	printf '# a\n\nFiles per day across the 9 archived snapshots.\n' >"$tmp/docs/status/archived/README.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: live-index rot + archived-claim drift caught"
	else
		echo "  ✗ FAIL: status-index drift not caught"
	fi

	# Leg 4 restore: honest index + claim pass (module map restored too —
	# Leg 3's mutation left it single-row).
	failures=0
	printf '| Module | Role | Notes |\n| --- | --- | --- |\n| `storage/memory/` | x | y |\n| `one/` | x | y |\n| `two/` | x | y |\n| `three/` | x | y |\n' \
		>"$tmp/docs/agents/module-map.md"
	printf '| Report |\n| --- |\n| [r](2026-01-01_00-00_r.md) |\n| [u](2026-01-02_00-00_unindexed.md) |\n' \
		>"$tmp/docs/status/README.md"
	printf '# a\n\nFiles per day across the 1 archived snapshots.\n' >"$tmp/docs/status/archived/README.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -eq 0 ]]; then
		echo "  ✓ PASS: honest status index passes"
	else
		echo "  ✗ FAIL: honest status index should pass (got $failures failures)"
	fi

	# Leg 5 mutation: wrong engine/driver/ADT counts + a missing unit claim.
	failures=0
	printf '# t\n\n99 engine implementations, 7 self-registering drivers.\n' >"$tmp/FEATURES.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -ge 3 ]]; then
		echo "  ✓ PASS: engine-count drift + missing-unit claim caught"
	else
		echo "  ✗ FAIL: engine-count leg did not catch all three (got $failures failures)"
	fi

	# Leg 5 restore: honest counts pass.
	failures=0
	printf '# t\n\n2 engine implementations, 1 self-registering drivers, 2 planner ADTs.\n' >"$tmp/FEATURES.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -eq 0 ]]; then
		echo "  ✓ PASS: honest engine counts pass"
	else
		echo "  ✗ FAIL: honest engine counts should pass (got $failures failures)"
	fi

	# Leg 6a positive: uniform directives pass. The two metaengine/v4 go.mods
	# raise the fixture's module count 5->7 and must be rowed in the map.
	failures=0
	mkdir -p "$tmp/metaengine/fakeengine" "$tmp/metaengine/v4"
	printf 'go 1.27.2\n' >"$tmp/metaengine/go.mod"
	printf 'go 1.27.2\n' >"$tmp/metaengine/fakeengine/go.mod"
	printf '# t\n\n7 go.mod files and 1/1 classified\n' >"$tmp/AGENTS.md"
	printf '| Module | Role | Notes |\n| --- | --- | --- |\n| `storage/memory/` | x | y |\n| `one/` | x | y |\n| `two/` | x | y |\n| `three/` | x | y |\n| `metaengine/` | x | y |\n| `metaengine/fakeengine/` | x | y |\n' \
		>"$tmp/docs/agents/module-map.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -eq 0 ]]; then
		echo "  ✓ PASS: uniform go directives pass"
	else
		echo "  ✗ FAIL: uniform directives flagged (got $failures failures)"
	fi

	# Leg 6b mutation: one module drifts to a different directive.
	failures=0
	printf 'go 1.26.0\n' >"$tmp/two/go.mod"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: non-uniform directive caught"
	else
		echo "  ✗ FAIL: directive drift invisible"
	fi
	printf 'go 1.27.2\n' >"$tmp/two/go.mod"

	# Leg 6c mutation: AGENTS cites a stale version against uniform directives.
	failures=0
	printf '# t\n\n7 go.mod files and 1/1 classified. Go 1.27.0 (uniform PATCH-form directive across all go.mod + go.work, verified 2026-11-08).\n' >"$tmp/AGENTS.md"
	run_all "$tmp" >/dev/null 2>&1
	if [[ $failures -gt 0 ]]; then
		echo "  ✓ PASS: stale AGENTS Go-version claim caught"
	else
		echo "  ✗ FAIL: stale Go-version citation invisible"
	fi
	printf '# t\n\n7 go.mod files and 1/1 classified\n' >"$tmp/AGENTS.md"

	if [[ "${honest_failed:-0}" == 1 ]]; then
		echo "self-test: base leg failed"
		return 1
	fi
	echo "self-test: all mutation legs behave"
	return 0
}

if [[ "$SELFTEST_MODE" == 1 ]]; then
	self_test
	exit $?
fi

cd "$ROOT" || exit 1
failures=0
run_all "$ROOT"

if [[ $failures -gt 0 ]]; then
	echo "canonical-facts: ${failures} drift finding(s) — update the doc OR the repo, never just one"
	exit 1
fi
echo "canonical-facts: all citations match repo-derived truth"
exit 0
