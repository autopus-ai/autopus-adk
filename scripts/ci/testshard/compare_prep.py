#!/usr/bin/env python3
"""Compare the integration lane's repeated listing with a single built binary.

Run from the repository root. Both arms must enumerate the same tests, select
the same shard and execute the selected checks with the actual go test runner.
The reported wall time covers this experiment, not a whole GitHub workflow.
"""

import argparse
import json
from pathlib import Path
import statistics
import subprocess
import tempfile
import time


def execute(args, **kwargs):
    return subprocess.run(
        args, text=True, capture_output=True, timeout=900, check=True, **kwargs
    ).stdout


def selected_names(lines):
    return sorted(name for name in lines.splitlines()
                  if name.startswith(("Test", "Example", "Fuzz")))


def sample(mode, args, scratch, planner):
    package = "./internal/cli"
    base = ["go", "test", "-count=1", "-tags", "integration"]
    start = time.monotonic()
    if mode == "binary":
        binary = scratch / "cli.test"
        execute(base + ["-c", "-o", str(binary), package])

        def listing(pattern):
            return execute([str(binary), "-test.list", pattern], cwd=package)
    else:
        def listing(pattern):
            return execute(base + ["-list", pattern, package])

    universe = listing(".")
    names = scratch / "selected.txt"
    expression = execute(
        [str(planner), "plan", "-lane", "integration", "-total", str(args.total),
         "-index", str(args.index), "-names", str(names)],
        input=universe,
    ).strip()
    selected = selected_names(listing(expression))
    if not selected or selected != names.read_text().splitlines():
        raise RuntimeError("listed test names differ from the planned shard")
    prep = time.monotonic() - start
    # A smoke run deliberately limits execution, never the two listings.
    target = args.smoke if args.smoke else expression
    events = execute(base + ["-timeout=10m", "-json", "-run", target, package])
    wall = time.monotonic() - start
    # execute(check=True) already rejects a failed test binary. Compare
    # passing versus skipped checks across the two successful executions.
    outcomes = {}
    for line in events.splitlines():
        event = json.loads(line)
        test = event.get("Test", "")
        if test and "/" not in test and event["Action"] in ("pass", "skip"):
            outcomes[test] = event["Action"]
    if "pass" not in outcomes.values():
        raise RuntimeError("no passing checks")
    if not args.smoke and sorted(outcomes) != selected:
        raise RuntimeError("actual tests differ from the planned shard")
    return (selected_names(universe), selected, outcomes), (prep, wall)


def main():
    cmd = argparse.ArgumentParser(description=__doc__)
    cmd.add_argument("--total", type=int, default=5)
    cmd.add_argument("--index", type=int, default=0)
    cmd.add_argument("--runs", type=int, default=3)
    cmd.add_argument("--smoke", metavar="REGEX",
                     help="run these named checks instead of the full shard")
    args = cmd.parse_args()
    if args.runs < 1:
        cmd.error("runs must be positive")
    results = {"go": [], "binary": []}
    reference = None
    with tempfile.TemporaryDirectory() as tmp:
        scratch = Path(tmp).resolve()
        planner = scratch / "testshard"
        execute(["go", "build", "-o", str(planner), "./scripts/ci/testshard"])
        for iteration in range(args.runs):
            for arm in (list(results) if iteration % 2 == 0 else reversed(results)):
                observed, seconds = sample(arm, args, scratch, planner)
                if reference is None:
                    reference = observed
                if reference != observed:
                    raise RuntimeError("inventory, assignment or test outcome changed")
                results[arm].append(seconds)
    universe, selected, outcomes = reference
    print(json.dumps({
        "listed": len(universe), "assigned": len(selected),
        "scope": args.smoke or "whole shard", "outcomes": outcomes,
        "runs": args.runs,
        "median_seconds": {
            key: {"prep": statistics.median(row[0] for row in rows),
                  "prep_and_tests": statistics.median(row[1] for row in rows)}
            for key, rows in results.items()
        },
    }, sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except subprocess.CalledProcessError as error:
        raise SystemExit(f"{error.cmd[0]} exited {error.returncode}: "
                         f"{error.stderr[-1000:]} {error.stdout[-1000:]}")
