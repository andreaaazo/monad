# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The slide of the trend on other days than its own: python3 trials/ranges.py <new folder>

Each range takes its days, its ends and its words from the data, and no place is set by hand.
Then, in that folder: check.mjs views.
"""

import json
import shutil
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(HERE))

from results import trend

RANGES = (
    (9, 21, 3),
    (20, 36, 5),
    (35, 60, 5),
    (0, 60, 5),
    (0, 60, 10),
    (28, 44, 3),
)
LEFT = ("out", "__pycache__", "*.html", "artwork")

if __name__ == "__main__":
    for first, last, ends in RANGES:
        out = Path(sys.argv[1]) / f"days-{first}-{last}-{ends}"
        shutil.copytree(HERE, out, ignore=shutil.ignore_patterns(*LEFT))
        found = json.loads((out / "results.json").read_text())
        found["trend"] = trend(first, last, ends)
        (out / "results.json").write_text(json.dumps(found))
        pieces = json.loads((out / "pieces.json").read_text())
        (out / "pieces.json").write_text(
            json.dumps({"slide-trend": pieces["slide-trend"]})
        )
        (out / "out").mkdir()
        done = subprocess.run(
            [sys.executable, "build.py", "slide-trend"],
            cwd=out,
            capture_output=True,
            text=True,
        )
        low, high = found["trend"]["rule"]["interval"]
        print(
            f"days {first + 1} to {last}, {ends} at each end: interval {low:.1f} to {high:.1f}; {done.stdout.strip() or done.stderr.strip()[-200:] or 'built'}"
        )
