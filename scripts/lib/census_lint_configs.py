"""Fleet .cqrs-lint.json census for the owner policy (ADR-0170).

The mechanical re-run of the 2026-11-28 hand-read report, fed by
``cqrs-lint policy --format json``. Importable: ``census()`` is pure over a
fleet root and a policy-runner callable, so the self-test injects a stub.

FLEET SET (fixed here because three earlier counts disagreed: 32, 34, 69):
every ``<fleet_root>/*/.cqrs-lint.json``, depth exactly 1, hidden directories
excluded, no recursion. Worktrees are NOT deduplicated: a linked worktree of
the same repo counts once per directory and is flagged ``worktree_of`` with
its siblings, so counts can be inflated but never falsely zeroed (the
census-fleet.sh rule).
"""

from __future__ import annotations

import datetime
import glob
import json
import os
import re
import subprocess
from collections.abc import Callable
from typing import Any

PREFIX = "github.com/larsartmann/go-cqrs-lite/"
REQUIRE_RE = re.compile(
    r"^\s*(?:require\s+)?(" + re.escape(PREFIX) + r"\S+)\s+(\S+)(\s+//\s*indirect)?\s*$"
)
# The rejected-premise grep: the five refused reason classes in the configs'
# own words. The linter's classification (policy.Violation.Class) is the
# authority; this grep is the cross-check that shows where the two disagree.
PREMISE_RE = re.compile(
    r"localhost|local-only|single-user|single-operator|single-process|full.?disk|schema ?v1|synchronous",
    re.IGNORECASE,
)
PolicyRunner = Callable[[str], dict[str, Any]]


def strip_jsonc(text: str) -> str:
    """Remove // and /* */ comments outside strings (the configs are JSONC)."""
    out: list[str] = []
    i, n, in_str = 0, len(text), False
    while i < n:
        ch = text[i]
        if in_str:
            out.append(ch)
            if ch == "\\" and i + 1 < n:
                out.append(text[i + 1])
                i += 1
            elif ch == '"':
                in_str = False
        elif ch == '"':
            in_str = True
            out.append(ch)
        elif text.startswith("//", i):
            while i < n and text[i] != "\n":
                i += 1
            continue
        elif text.startswith("/*", i):
            end = text.find("*/", i + 2)
            i = n if end < 0 else end + 2
            continue
        else:
            out.append(ch)
        i += 1
    return "".join(out)


def direct_requires(repo_dir: str) -> list[str]:
    """Direct library requires in any go.mod at depth <= 3 (vendor, testdata out)."""
    patterns = [
        os.path.join(repo_dir, "go.mod"),
        os.path.join(repo_dir, "*", "go.mod"),
        os.path.join(repo_dir, "*", "*", "go.mod"),
    ]
    mods: set[str] = set()
    for pattern in patterns:
        for go_mod in glob.glob(pattern):
            if "/vendor/" in go_mod or "/testdata/" in go_mod:
                continue
            try:
                with open(go_mod, encoding="utf-8", errors="replace") as fh:
                    for line in fh:
                        if "=>" in line:
                            continue
                        match = REQUIRE_RE.match(line.rstrip("\n"))
                        if match and not match.group(3):
                            mods.add(match.group(1)[len(PREFIX) :])
            except OSError:
                pass
    return sorted(mods)


def git_common_dir(repo_dir: str) -> str | None:
    """The git dir a checkout shares with its worktrees, or None outside git."""
    try:
        result = subprocess.run(
            ["git", "-C", repo_dir, "rev-parse", "--git-common-dir"],
            capture_output=True,
            text=True,
            timeout=10,
            check=False,
        )
    except (OSError, subprocess.TimeoutExpired):
        return None
    if result.returncode != 0:
        return None
    common = result.stdout.strip()
    if not os.path.isabs(common):
        common = os.path.join(repo_dir, common)

    return os.path.normpath(common)


def read_repo(cfg_path: str, run_policy: PolicyRunner) -> dict[str, Any]:
    """One config file as a record: keys, pins, disables, requires, violations."""
    repo_dir = os.path.dirname(cfg_path)
    record: dict[str, Any] = {
        "repo": os.path.basename(repo_dir),
        "path": repo_dir,
        "config": cfg_path,
        "worktree_of": None,
    }
    with open(cfg_path, encoding="utf-8", errors="replace") as fh:
        raw = fh.read()
    try:
        parsed = json.loads(strip_jsonc(raw))
    except json.JSONDecodeError as err:
        record["parse_error"] = str(err)
        parsed = {}

    rules = parsed.get("rules", {})
    record["keys"] = sorted(parsed)
    record["preset"] = parsed.get("preset", "")
    record["features"] = parsed.get("features", {})
    record["disables"] = sorted(rules.get("disable", []))
    record["disable_reasons"] = rules.get("disable-reasons", {})
    record["scorecard_waivers"] = [
        waiver.get("key", "")
        for waiver in parsed.get("scorecard", {}).get("waivers", [])
    ]
    record["owner_waivers"] = [
        waiver.get("rule", "")
        for waiver in parsed.get("policy", {}).get("owner-waivers", [])
    ]
    record["direct_requires"] = direct_requires(repo_dir)
    record["policy"] = run_policy(repo_dir)

    return record


def census(fleet_root: str, run_policy: PolicyRunner) -> dict[str, Any]:
    """The whole census over one fleet root."""
    configs = sorted(glob.glob(os.path.join(fleet_root, "*", ".cqrs-lint.json")))
    # The library itself and its worktrees (go-cqrs-lite*) are not consumers
    # of their own policy; census-fleet.sh applies the same exclusion.
    configs = [
        path
        for path in configs
        if not os.path.basename(os.path.dirname(path)).startswith("go-cqrs-lite")
    ]
    repos = [read_repo(path, run_policy) for path in configs]

    by_common: dict[str, list[str]] = {}
    for record in repos:
        common = git_common_dir(record["path"])
        by_common.setdefault(common, []).append(record["repo"])  # type: ignore[arg-type]
    for record in repos:
        siblings = by_common.get(git_common_dir(record["path"]), [])
        if len(siblings) > 1:
            record["worktree_of"] = sorted(siblings)

    family_tally: dict[str, int] = {}
    rule_tally: dict[str, int] = {}
    for record in repos:
        for rule_id in record["disables"]:
            family_tally[rule_id[:1]] = family_tally.get(rule_id[:1], 0) + 1
            rule_tally[rule_id] = rule_tally.get(rule_id, 0) + 1

    premise_hits = [
        {"repo": record["repo"], "rule": rule_id, "reason": reason}
        for record in repos
        for rule_id, reason in record["disable_reasons"].items()
        if PREMISE_RE.search(reason or "")
    ]
    refused = [
        {
            "repo": record["repo"],
            "rule": violation.get("rule", ""),
            "class": violation["class"],
            "where": violation.get("where", ""),
            "reason": violation.get("reason", ""),
        }
        for record in repos
        for violation in record["policy"].get("violations", [])
        if violation.get("class")
    ]
    all_modules = sorted({mod for record in repos for mod in record["direct_requires"]})
    adoption = {
        mod: sorted(r["repo"] for r in repos if mod in r["direct_requires"])
        for mod in all_modules
    }
    violations_per_repo = {
        record["repo"]: len(record["policy"].get("violations", [])) for record in repos
    }
    locked_tally: dict[str, int] = {}
    for record in repos:
        for violation in record["policy"].get("violations", []):
            if violation.get("kind") == "locked-disable":
                rule_id = violation.get("rule", "")
                locked_tally[rule_id] = locked_tally.get(rule_id, 0) + 1

    return {
        "generated_at": datetime.datetime.now().strftime("%Y-%m-%dT%H:%M:%S"),
        "fleet_root": os.path.abspath(fleet_root),
        "fleet_set": "<fleet_root>/*/.cqrs-lint.json, depth 1, hidden excluded, worktrees not deduplicated",
        "config_count": len(configs),
        "repo_count": len({record["repo"] for record in repos}),
        "parse_errors": [r["repo"] for r in repos if "parse_error" in r],
        "policy_errors": [r["repo"] for r in repos if "error" in r["policy"]],
        "worktrees": {r["repo"]: r["worktree_of"] for r in repos if r["worktree_of"]},
        "disable_entries": sum(family_tally.values()),
        "family_tally": dict(sorted(family_tally.items())),
        "rule_tally": dict(sorted(rule_tally.items(), key=lambda kv: (-kv[1], kv[0]))),
        "adoption": adoption,
        "rejected_premise_hits": len(premise_hits),
        "premise_hits": premise_hits,
        "refused_class_violations": refused,
        "owner_waivers_recorded": sum(len(r["owner_waivers"]) for r in repos),
        "violations_per_repo": dict(sorted(violations_per_repo.items())),
        "repos_with_violations": sum(
            1 for count in violations_per_repo.values() if count > 0
        ),
        "total_violations": sum(violations_per_repo.values()),
        "locked_disable_tally": dict(
            sorted(locked_tally.items(), key=lambda kv: (-kv[1], kv[0]))
        ),
        "repos": repos,
    }


def make_policy_runner(bin_path: str) -> PolicyRunner:
    """Run `cqrs-lint policy --format json --path DIR` and return its array."""

    def run(repo_dir: str) -> dict[str, Any]:
        try:
            result = subprocess.run(
                [bin_path, "policy", "--format", "json", "--path", repo_dir],
                capture_output=True,
                text=True,
                timeout=60,
                check=False,
            )
        except (OSError, subprocess.TimeoutExpired) as err:
            return {"error": str(err)}
        if result.returncode not in (0, 1):
            return {"error": result.stderr.strip()[:200]}
        try:
            return {"violations": json.loads(result.stdout)}
        except json.JSONDecodeError:
            return {"error": f"unparseable policy output: {result.stdout[:200]!r}"}

    return run


def render_summary(census_data: dict[str, Any]) -> str:
    """The human summary of one census artifact."""
    locked = sum(census_data["locked_disable_tally"].values())
    refused = len(census_data["refused_class_violations"])
    lines = [
        (
            f"configs: {census_data['config_count']}  repos: {census_data['repo_count']}"
            f"  disable entries: {census_data['disable_entries']}"
        ),
        (
            f"owner-policy violations: {census_data['total_violations']} across "
            f"{census_data['repos_with_violations']} repos; owner waivers recorded: "
            f"{census_data['owner_waivers_recorded']}"
        ),
        (
            f"locked-rule disables (linter): {locked}; "
            f"refused-class reasons (linter): {refused}; "
            f"rejected-premise grep hits: {census_data['rejected_premise_hits']}"
        ),
        "family tally: "
        + ", ".join(
            f"{key}={value}" for key, value in census_data["family_tally"].items()
        ),
    ]
    if census_data["parse_errors"] or census_data["policy_errors"]:
        lines.append(
            f"ERRORS: parse {census_data['parse_errors']} policy {census_data['policy_errors']}"
        )

    return "\n".join(lines)


def write_artifact(census_data: dict[str, Any], out_path: str) -> None:
    with open(out_path, "w", encoding="utf-8") as fh:
        json.dump(census_data, fh, indent=1, sort_keys=True)
        fh.write("\n")


def main(argv: list[str]) -> int:
    import argparse

    if argv[:1] == ["--self-test"]:
        from census_lint_configs_selftest import self_test

        return self_test()
    if argv[:1] == ["--summary"]:
        with open(argv[1], encoding="utf-8") as fh:
            print(f"artifact: {argv[1]}")
            print(render_summary(json.load(fh)))
        return 0

    parser = argparse.ArgumentParser(description="fleet .cqrs-lint.json census")
    parser.add_argument("--fleet-root", required=True)
    parser.add_argument("--bin", required=True, help="cqrs-lint binary")
    parser.add_argument("--out", required=True, help="output JSON path")
    args = parser.parse_args(argv)
    data = census(args.fleet_root, make_policy_runner(args.bin))
    write_artifact(data, args.out)
    print(f"artifact: {args.out}")
    print(render_summary(data))

    return 0


if __name__ == "__main__":
    import sys

    sys.exit(main(sys.argv[1:]))
