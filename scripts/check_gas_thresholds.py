#!/usr/bin/env python3
import json
import re
import sys
from pathlib import Path


def main() -> int:
    if len(sys.argv) != 3:
        print("usage: check_gas_thresholds.py thresholds.json report.txt", file=sys.stderr)
        return 2

    thresholds = json.loads(Path(sys.argv[1]).read_text())
    report = Path(sys.argv[2]).read_text()
    failures = []

    for operation, limit in thresholds.items():
        if operation == "max_increase_percent" or not isinstance(limit, int):
            continue
        match = re.search(rf"{re.escape(operation)}\s*[:=]\s*(\d+)", report)
        if match and int(match.group(1)) > limit:
            failures.append(f"{operation}: measured {match.group(1)} exceeds threshold {limit}")

    if failures:
        print("\n".join(failures), file=sys.stderr)
        return 1
    print("Gas threshold check passed (no reported operation exceeded its configured threshold).")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
