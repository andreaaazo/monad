# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

for path in sorted(Path(sys.argv[1]).glob("*.json")):
    data = json.loads(path.read_text())
    faults = []
    if data["outside"]:
        faults.append(f"outside a role: {data['outside']}")
    for name in ("overflow", "overlap", "long", "small"):
        if data[name]:
            faults.append(f"{name} {len(data[name])}: {data[name][:4]}")
    if data["page"]["scroll"] > data["page"]["client"]:
        faults.append(
            f"page {data['page']['scroll']} wide in {data['page']['client']}"
        )
    for claim in data["claims"]:
        if claim["claim"] > claim["proof"] + 0.01:
            faults.append(f"claim taller than its proof: {claim}")
        if (
            claim["beside"]
            and not path.stem.endswith(("-200", "-reader"))
            and (
                abs(claim["claim"] - claim["proof"]) > 1
                or abs(claim["base"]) > 1
            )
        ):
            faults.append(f"claim not as tall as its proof: {claim}")
        if not claim["fits"]:
            faults.append(f"claim does not fit: {claim}")
    if any(len(widths) > 1 for widths in data["digits"].values()):
        faults.append(f"digits: {data['digits']}")
    views = ", ".join(
        f"{c['value']} {c['size']:g} px, {c['lines']} lines, {c['claim']:g}/{c['proof']:g}, gap {c['gap']:g}"
        for c in data["claims"]
    )
    print(
        f"{path.stem}: {len(faults)} faults; roles {' '.join(sorted(data['used']))}; paragraph gap {data['gaps']}; last words {len(data['widow'])}"
    )
    if views:
        print(f"    {views}")
    for fault in faults:
        print(f"    FAULT {fault}")
