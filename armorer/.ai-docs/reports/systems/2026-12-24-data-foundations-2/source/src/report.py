# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What the checks found: every fault, every page that did not run, and every seed that was missed."""

import json
import sys
from collections import Counter
from pathlib import Path

folder = Path(sys.argv[1])
seeds = "seeds" in folder.name
jobs = [
    j
    for f in sorted(folder.glob("list-*.json"))
    for j in json.loads(f.read_text())
]
wrong = 0
lifted, near, claims = Counter(), {}, {}
for job in jobs:
    file = folder / "found" / f"{job['name']}.json"
    try:
        found = json.loads(file.read_text())
    except (OSError, ValueError) as fault:
        print("NOT RUN", job["name"], fault)
        wrong += 1
        continue
    rules = Counter(f["rule"] for f in found["out"])
    if seeds:
        wrong += not rules
        print(
            f"{'found ' if rules else 'MISSED'} {job['name']}: {', '.join(rules) or '-'}"
        )
        continue
    wrong += len(found["out"])
    lifted[job["name"]] = sum(f["kind"] == "lifted" for f in found["facts"])
    near[job["name"]] = [
        round(f["off"]) for f in found["facts"] if f["kind"] == "near nodes"
    ]
    for fault in found["out"]:
        print(
            f"{job['name']}: {fault['rule']}: {fault['where']}: {fault['what']}"
        )
print(
    f"{len(jobs)} {'seeds' if seeds else 'views'}, {wrong} {'missed' if seeds else 'faults'}"
)
if not seeds:
    print(
        "wide values that head their group:",
        {k: v for k, v in lifted.items() if v},
    )
    print("two nodes within 900 px:", {k: v for k, v in near.items() if v})
