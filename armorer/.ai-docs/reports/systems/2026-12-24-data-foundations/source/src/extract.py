# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import statistics
import sys
from pathlib import Path

ROOT = Path(sys.argv[1])
LAST = {
    name: [
        json.loads(line)
        for line in (ROOT / f"{name}.jsonl").read_text().splitlines()
    ]
    for name in ("audio", "boot", "disks", "memory", "network")
}


def shown(value, unit):
    if value and value < 1:
        return f"{value:.2g}"
    return f"{value:.0f}" if value >= 100 else f"{value:.3g}"


def result(file, part, measure, names=None, entry=-1):
    e = LAST[file][entry]
    r = e["results"][part][measure]
    samples = r["samples"]
    names = names or list(samples)
    return {
        "measure": measure,
        "unit": r["unit"],
        "better": r["better"],
        "groups": [
            {
                "name": n.strip("`"),
                "code": n.startswith("`"),
                "runs": samples.get(n, []),
            }
            for n in names
        ],
        "rule": {"percent": 10, "apart": True},
        "origin": {
            "file": f"{file}.jsonl",
            "date": e["date"],
            "commit": e["commit"],
            "part": part,
        },
    }


out = {
    "up": result("disks", "CPU without AES, NVMe", "Large file, read"),
    "down": result("disks", "Desktop, NVMe", "Programs, written"),
    "mixed": result("disks", "Desktop, NVMe", "Large file, written"),
    "short": result("disks", "SATA SSD", "4 KiB read, median wait"),
    "less": result("boot", "Boot", "Passphrase asked after, median"),
    "five": result(
        "network", "Cable", "Name looked up after 20 s of silence, median"
    ),
    "upload": result("network", "Cable", "Upload to a far server, median"),
    "ten": result(
        "network", "Cable", "Name looked up right after another, median"
    ),
    "three": result(
        "audio",
        "Sound",
        "Wait for the card after a silence, median",
        ["NixOS default", "`fast`", "`saving`"],
    ),
    "one": result(
        "memory",
        "With a swap disk, as with hibernation",
        "Data that shrinks to a third, 99 reads of 100 under",
    ),
    "still": result("disks", "Desktop, NVMe", "Space of the programs"),
}
measure = "Silence while moving to another access point, median"
trend = {
    "measure": measure,
    "unit": "ms",
    "better": "less",
    "dates": [],
    "series": {},
    "origin": {"file": "network.jsonl"},
}
for e in LAST["network"]:
    r = e["results"].get("Losing the network", {}).get(measure)
    if not r:
        continue
    trend["dates"].append(e["date"])
    for n, runs in r["samples"].items():
        trend["series"].setdefault(n.strip("`"), []).append(runs[0])
out["trend"] = trend
out["table"] = [
    result("disks", "Desktop, NVMe", m)
    for m in LAST["disks"][-1]["results"]["Desktop, NVMe"]
]
short = []
for part, measures in LAST["disks"][-1]["results"].items():
    for m, r in measures.items():
        a, b = r["samples"].values()
        apart = max(a) < min(b) or max(b) < min(a)
        change = (
            statistics.median(b) / statistics.median(a) - 1
            if statistics.median(a)
            else 0
        )
        if apart and abs(change) < 0.1:
            short.append((part, m, round(change * 100, 1)))
out["shorts"] = [result("disks", p, m) for p, m, _ in short]
Path(sys.argv[2]).write_text(
    json.dumps(out, indent=1, ensure_ascii=False) + "\n"
)
fast = sorted(trend["series"]["fast"])
print(len(fast), fast)
print(short)
print(
    {k: v[-3:] for k, v in trend["series"].items()},
    trend["dates"][0],
    trend["dates"][-1],
    len(set(trend["dates"])),
)
print(json.dumps(LAST["memory"][-1]["results"]["Without a swap disk"])[:700])
