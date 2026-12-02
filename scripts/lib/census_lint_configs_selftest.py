"""Self-test for scripts/lib/census_lint_configs.py.

Plants every fault class in a fixture fleet and asserts each census layer
catches it. Run through `scripts/census-lint-configs.sh --self-test`.
"""

from __future__ import annotations

import os
import sys
from typing import Any

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from census_lint_configs import census, make_policy_runner, render_summary


def _write(path: str, content: str) -> None:
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, mode="w", encoding="utf-8") as fh:
        fh.write(content)


def self_test() -> int:
    """Plant every fault class in a fixture fleet and assert each census layer
    catches it. Returns a process exit code; prints one line per failure."""
    root = os.path.join(
        os.environ.get("TMPDIR", "/tmp"), f"census-selftest-{os.getpid()}"
    )
    failed = 0

    def expect(label: str, got: object, want: object) -> None:
        nonlocal failed
        if got != want:
            print(f"self-test: {label}: got {got!r}, want {want!r}", file=sys.stderr)
            failed += 1

    try:
        # alpha: JSONC comments, a duplicate disable (entry counted twice), a
        # direct require, a localhost reason, one owner waiver, and two
        # violations from the stub linter (one refused, one locked).
        _write(
            os.path.join(root, "alpha", ".cqrs-lint.json"),
            '// fleet config\n{"preset":"production","rules":{"disable":["F005","S003","F005"],'
            '"disable-reasons":{"S003":"runs on localhost"}},'
            '"policy":{"owner-waivers":[{"rule":"S003","reason":"r"}]}}\n',
        )
        _write(
            os.path.join(root, "alpha", "go.mod"),
            "module a\n\ngo 1.27\n\nrequire github.com/larsartmann/go-cqrs-lite/event/v4 v4.1.0\n",
        )
        # beta: a clean config, an INDIRECT require only (not a direct consumer).
        _write(
            os.path.join(root, "beta", ".cqrs-lint.json"),
            '{"rules":{"disable":["A009"]}}\n',
        )
        _write(
            os.path.join(root, "beta", "go.mod"),
            "module b\n\ngo 1.27\n\nrequire github.com/larsartmann/go-cqrs-lite/event/v4 v4.1.0 // indirect\n",
        )
        # Out-of-set plants: hidden dir, depth-2 config, pin snapshot.
        _write(
            os.path.join(root, ".hidden", ".cqrs-lint.json"),
            '{"rules":{"disable":["F004"]}}\n',
        )
        _write(
            os.path.join(root, "alpha", "sub", ".cqrs-lint.json"),
            '{"rules":{"disable":["F004"]}}\n',
        )
        _write(
            os.path.join(root, "gamma", ".corpus-pins", ".cqrs-lint.json"),
            '{"rules":{"disable":["F004"]}}\n',
        )
        # The library's own checkout and worktrees are out of the set.
        _write(
            os.path.join(root, "go-cqrs-lite", ".cqrs-lint.json"),
            '{"rules":{"disable":["F004"]}}\n',
        )
        _write(
            os.path.join(root, "go-cqrs-lite-issues", ".cqrs-lint.json"),
            '{"rules":{"disable":["F004"]}}\n',
        )
        # gamma: an unparseable config (parse error must surface, not crash).
        _write(os.path.join(root, "gamma", ".cqrs-lint.json"), "{not json\n")

        stub_violations = {
            "alpha": [
                {
                    "kind": "refused-reason",
                    "rule": "S003",
                    "where": "disable-reasons for S003",
                    "reason": "runs on localhost",
                    "class": "locality",
                },
                {"kind": "locked-disable", "rule": "F005", "where": "rules.disable"},
            ],
            "gamma": {"error": "boom"},
        }

        def run_policy(repo_dir: str) -> dict[str, Any]:
            name = os.path.basename(repo_dir)
            found = stub_violations.get(name, [])
            return found if isinstance(found, dict) else {"violations": found}

        data = census(root, run_policy)

        expect(
            "fleet set: depth-1 visible configs only",
            sorted(r["repo"] for r in data["repos"]),
            ["alpha", "beta", "gamma"],
        )
        expect("hidden dir excluded", ".hidden" in data["violations_per_repo"], False)
        expect(
            "library self + worktrees excluded",
            [r for r in data["violations_per_repo"] if r.startswith("go-cqrs-lite")],
            [],
        )
        expect("JSONC comments stripped", data["parse_errors"], ["gamma"])
        expect("disable entries count duplicates", data["disable_entries"], 4)
        expect(
            "rule tally ranks by count",
            list(data["rule_tally"]),
            ["F005", "A009", "S003"],
        )
        expect("family tally", data["family_tally"], {"A": 1, "F": 2, "S": 1})
        expect("adoption: direct only", data["adoption"], {"event/v4": ["alpha"]})
        expect(
            "rejected-premise grep",
            [h["repo"] for h in data["premise_hits"]],
            ["alpha"],
        )
        expect(
            "linter refused-class collected",
            [v["class"] for v in data["refused_class_violations"]],
            ["locality"],
        )
        expect("owner waivers recorded", data["owner_waivers_recorded"], 1)
        expect("locked-disable tally", data["locked_disable_tally"], {"F005": 1})
        expect(
            "violations per repo",
            data["violations_per_repo"],
            {"alpha": 2, "beta": 0, "gamma": 0},
        )
        expect("policy errors surfaced", data["policy_errors"], ["gamma"])
        expect("repos with violations", data["repos_with_violations"], 1)

        # make_policy_runner: the real runner contract over a stub binary.
        stub_bin = os.path.join(root, "stub-lint")
        _write(
            stub_bin,
            '#!/usr/bin/env bash\n[ "$1" = policy ] && [ "$2" = --format ] && [ "$3" = json ] || exit 2\n'
            # gamma exits 3 while printing VALID JSON: only the exit-code
            # contract can tell it apart from a violating run.
            "case \"$5\" in */alpha) echo '[{\"kind\":\"locked-disable\"}]'; exit 1;; */beta) echo '[]'; exit 0;; *) echo '[]'; exit 3;; esac\n",
        )
        os.chmod(stub_bin, 448)  # 0o700
        runner = make_policy_runner(stub_bin)
        expect(
            "runner: violations on rc 1",
            runner(os.path.join(root, "alpha")),
            {"violations": [{"kind": "locked-disable"}]},
        )
        expect(
            "runner: clean on rc 0",
            runner(os.path.join(root, "beta")),
            {"violations": []},
        )
        expect(
            "runner: other rc is an error",
            "error" in runner(os.path.join(root, "gamma")),
            True,
        )

        # render_summary must name the counts and surface errors.
        text = render_summary(data)
        expect(
            "summary names totals",
            "configs: 3" in text and "across 1 repos" in text,
            True,
        )
        expect(
            "summary surfaces errors",
            "ERRORS: parse ['gamma'] policy ['gamma']" in text,
            True,
        )
    finally:
        import shutil

        shutil.rmtree(root, ignore_errors=True)

    if failed:
        print(
            f"✗ census-lint-configs self-test FAILED ({failed} assertion(s))",
            file=sys.stderr,
        )
        return 1
    print("✓ census-lint-configs self-test passed")

    return 0
