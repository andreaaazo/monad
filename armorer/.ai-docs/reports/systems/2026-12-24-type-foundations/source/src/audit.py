# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from collections import Counter
from itertools import groupby
from pathlib import Path

LOUD = "--all" in sys.argv


def of_a_claim(claim):
    out = []
    if claim["claim"] > claim["proof"] + 0.05:
        out.append(
            f"taller than its proof, {claim['claim']:g} over {claim['proof']:g}"
        )
    if claim["rows"] > 1:
        out.append(f"broken on {claim['rows']} lines")
    if claim["lines"] < 2:
        out.append("a proof of one line")
    if claim["beside"] and claim["token"] > claim["least"] + 0.05:
        out.append(
            f"claim.{claim['step']} beside {claim['lines']} lines, drawn at {claim['size']:g}"
        )
    if (
        claim["beside"]
        and claim["size"] >= claim["token"] - 0.05
        and claim["lines"] <= claim["step"]
        and claim["proof"] - claim["claim"] > 0.025 * claim["proof"]
    ):
        out.append(
            f"not as tall as its proof, {claim['claim']:g} beside {claim['proof']:g}"
        )
    if claim["beside"] and abs(claim["base"]) > 1:
        out.append(f"off the last line of its proof by {claim['base']:g}")
    if claim.get("node") and claim["node"][1] and min(claim["node"]) < 8:
        out.append(f"node {claim['node']} px from its figure and its proof")
    if not claim["fits"]:
        out.append("outside the page")
    return [f"claim {claim['value']}: {each}" for each in out]


total = 0
said = Counter()
for path in sorted(Path(sys.argv[1]).glob("*.json")):
    data = json.loads(path.read_text())
    faults = list(data["roles"])
    for name in ("overflow", "overlap", "long", "small", "quotes"):
        if data[name]:
            faults.append(f"{name} {len(data[name])}: {data[name][:3]}")
    if data["page"]["scroll"] > data["page"]["client"]:
        faults.append(
            f"page {data['page']['scroll']} wide in {data['page']['client']}"
        )
    for claim in data["claims"]:
        faults += of_a_claim(claim)
    for _, pair in groupby(data["claims"], key=lambda c: c["pair"]):
        claims = list(pair)
        sizes = {c["value"]: c["size"] for c in claims}
        if claims[0]["pair"] >= 0 and len(set(sizes.values())) > 1:
            faults.append(f"two sizes in one pair: {sizes}")
    if any(len(widths) > 1 for widths in data["digits"].values()):
        faults.append(f"digits of more than one width: {data['digits']}")
    total += len(faults)
    if faults or LOUD:
        print(
            f"{path.stem}: {len(faults)} faults; roles {' '.join(sorted(data['used']))}; paragraph gap {data['gaps']}"
        )
        for claim in data["claims"]:
            print(
                f"    {claim['value']} {claim['size']:g} px, {claim['lines']} lines, {claim['claim']:g}/{claim['proof']:g}, gap {claim['gap']:g}, node {claim.get('node')}"
            )
    for fault, times in Counter(faults).items():
        print(f"    FAULT {fault}" + (f" (x{times})" if times > 1 else ""))
        said[fault.split(":")[0]] += times
count = len(list(Path(sys.argv[1]).glob("*.json")))
print(f"{count} renders, {total} faults")
sys.exit(total > 0)
