# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import subprocess
import sys
from pathlib import Path

SCALE = 2
EMPTY = {"color": "rgb(243, 241, 244)", "x": 600, "y": 60}
CROPS = {
    "x2-prose": (1180, 30, 1300, 1180),
    "x2-product": (112, 440, 1312, 760),
}
for shot, (x, y, wide, tall) in CROPS.items():
    folder = next(
        d for d in map(Path, sys.argv[1:]) if (d / f"{shot}.png").exists()
    )
    subprocess.run(
        [
            "magick",
            folder / f"{shot}.png",
            "-crop",
            f"{wide}x{tall}+{x}+{y}",
            "+repage",
            folder / f"{shot}-cut.png",
        ],
        check=True,
    )
    read = json.loads((folder / f"{shot}.json").read_text())
    inside = [
        point
        for point in read["points"]
        if x < point["x"] * SCALE < x + wide
        and y < point["y"] * SCALE < y + tall
    ]
    read |= {"cut": [x, y], "points": inside or [EMPTY], "scale": SCALE}
    (folder / f"{shot}-cut.json").write_text(json.dumps(read))
