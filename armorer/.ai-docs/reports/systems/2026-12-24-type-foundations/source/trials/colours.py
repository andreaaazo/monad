# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import re
import subprocess
import sys
from pathlib import Path

KEPT, SHEETS, *SHOTS = (Path(each) for each in sys.argv[1:])
TOKENS: dict = {}
for name, each in sorted(
    re.findall(
        r"--color-([\w-]+):\s*(#[0-9a-fA-F]{6})\b",
        Path("src/colour.css").read_text(),
    ),
    key=lambda pair: not pair[0].startswith(("surface", "action", "mark-node")),
):
    TOKENS.setdefault(each.lower(), name)


def points(shot: str) -> dict:
    return json.loads(
        next(
            d / f"{shot}.json" for d in SHOTS if (d / f"{shot}.json").exists()
        ).read_text()
    )


def pixels(path: Path, at: list) -> list[str]:
    wanted = "\n".join(f"%[hex:u.p{{{x},{y}}}]" for x, y in at)
    said = subprocess.run(
        ["magick", path, "-depth", "8", "-format", wanted, "info:"],
        capture_output=True,
        text=True,
        check=True,
    ).stdout.split()
    return [f"#{each[:6].lower()}" for each in said]


faults = read = 0
for path in sorted(KEPT.glob("*.png")):
    name = path.stem
    if name == "print":
        continue
    placed = SHEETS / f"{name}.json"
    parts = (
        [p for p in json.loads(placed.read_text()) if p["of"] != "page"]
        if placed.exists()
        else [{"of": name, "x": 0, "y": 0, "wide": None}]
    )
    at, want = [], []
    for part in parts:
        shot = points(part["of"])
        cut = shot.get("cut", [0, 0])
        ratio = (part["wide"] or shot["wide"]) / shot["wide"]
        if "scale" in shot:
            ratio = shot["scale"]
        for point in shot["points"]:
            at.append(
                (
                    round(part["x"] + point["x"] * ratio - cut[0]),
                    round(part["y"] + point["y"] * ratio - cut[1]),
                )
            )
            red, green, blue = re.findall(r"\d+", point["color"])[:3]
            want.append(f"#{int(red):02x}{int(green):02x}{int(blue):02x}")
    got = pixels(path, at)
    seen = {}
    for where, one, other in zip(at, want, got, strict=True):
        read += 1
        seen[one] = TOKENS.get(one, "NO TOKEN")
        if one != other or one not in TOKENS:
            faults += 1
            print(f"FAULT {name} at {where}: {other} for {one} {seen[one]}")
    print(name, ", ".join(f"{v} {k}" for k, v in sorted(seen.items())))
print(f"{read} pixels read, {faults} faults")
sys.exit(faults > 0)
