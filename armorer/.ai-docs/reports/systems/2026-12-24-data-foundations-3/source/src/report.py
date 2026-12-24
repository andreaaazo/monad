# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What the checks found: every fault, every page that did not run, and every seed that was missed."""

import json
import sys
from collections import Counter
from pathlib import Path

folder = Path(sys.argv[1])
EXPECT = folder / "expect.json"


def heard(tree, figures):
    """What a screen reader meets: each drawing by its name, then each thing and each value it holds."""
    faults, tables = [], []
    for node in tree:
        if node.get("role") == "table":
            tables.append((node.get("name", ""), []))
        elif tables and node.get("name"):
            tables[-1][1].append(" ".join(node["name"].split()))
    wanted = []
    for f in figures:
        if f["form"] == "trend":
            for row in f["rows"]:
                wanted.append((row["label"], [r[1] for r in row["runs"] if r]))
        elif f["form"] == "table":
            cells = [c for r in f["rows"] for c in r["cells"]]
            said = [r["measure"] for r in f["rows"]] + f["names"]
            wanted.append((f["label"], said + [c["value"] for c in cells]))
        else:
            said = [g["name"] for g in f["groups"] if g["name"]]
            for g in f["groups"]:
                middle = (
                    -1 if g["own"] or not g["level"] else len(g["runs"]) // 2
                )
                said += [v for i, (_, v) in enumerate(g["runs"]) if i != middle]
                said += [g["level"][1]] if g["level"] else []
            wanted.append((f["label"], said))
    told = iter(tables)
    tables = [
        next((one for one in told if one[0] == name), None)
        for name, _ in wanted
    ]
    if None in tables:
        missing = [
            n for (n, _), one in zip(wanted, tables, strict=True) if not one
        ]
        faults.append(
            {
                "rule": "a reader hears each drawing by its name",
                "what": f"{len(missing)} of {len(wanted)} missing",
                "where": "; ".join(missing)[:200],
            }
        )
        return faults
    for (name, said), (_, words) in zip(tables, wanted, strict=True):
        whole = " ".join(said).replace("\u00a0", " ")
        for word in words:
            if word.replace("\u00a0", " ") not in whole:
                faults.append(
                    {
                        "rule": "a reader hears each thing and each value",
                        "what": word,
                        "where": name,
                    }
                )
    return faults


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
        if job.get("ax"):
            wanted = json.loads(EXPECT.read_text())[job["figures"]]["figures"]
            found = {"facts": [], "out": heard(found, wanted)}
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
    for fact in found["facts"]:
        if fact["kind"] == "pieces":
            print(f"{job['name']}: {fact['what']}")
    for fault in found["out"]:
        print(
            f"{job['name']}: {fault['rule']}: {fault['where']}: {fault['what']}"
        )
print(
    f"{len(jobs)} {'seeds' if seeds else 'views'}, {wrong} {'missed' if seeds else 'faults'}"
)
if not seeds:
    read = Counter(j["page"] for j in jobs)
    print("read:", ", ".join(f"{p} {n}" for p, n in sorted(read.items())))
if not seeds and "canvas" not in folder.name:
    print(
        "wide values that head their group:",
        {k: v for k, v in lifted.items() if v},
    )
    print("two nodes within 900 px:", {k: v for k, v in near.items() if v})
