# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

READER = "reader" in sys.argv
RATIO = 1 if READER else 2
BASELINE = 2.25
failed = 0
paths = sorted(Path(sys.argv[1]).glob("*.json"))
if not paths:
    sys.exit("no measure to judge")
for path in paths:
    got = json.loads(path.read_text())
    bad = [
        f"group {g['name']}: {g['inner']} inside, {g['outer']} to {g['near']}"
        for g in got["groups"]
        if g["inner"] > 0.5
        and g["outer"] is not None
        and g["outer"] < RATIO * (g["inner"] - BASELINE)
    ]
    if got["depth"] > 3:
        bad.append(f"levels: {got['depth']}")
    if READER:
        got["declared"] = []
    for key in ("declared", "targets", "shadows", "round", "cut"):
        bad += [f"{key}: {x}" for x in got[key]]
    if got["wide"] > 0:
        bad.append(f"wider than the window by {got['wide']}")
    if got["seam"] > 1:
        bad.append(f"{got['seam']} ends of the names")
    failed += bool(bad)
    print(
        f"{'FAIL' if bad else 'ok  '} {path.stem}: lines {got['linesView']} in a view, {len(got['linesPage'])} on the page"
    )
    for line in bad:
        print("       " + line)
print(f"{failed} failed")
sys.exit(bool(failed))
