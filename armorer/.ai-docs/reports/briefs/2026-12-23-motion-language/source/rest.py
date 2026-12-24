# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Says how much of each window still changes from a given time after its page has loaded.

python3 -I rest.py <folder of the frames> <output.json> [first ms, 5000 when left out]
"""

import json
import pathlib
import sys

import numpy
from PIL import Image

LAST_MS = 13500
STEP_OF_COLOUR = 8


def read(path):
    return numpy.asarray(Image.open(path).convert("RGB"), dtype=numpy.int16)


def measure(folder, first_ms):
    frames = [
        read(path)
        for path in sorted(folder.glob("*.png"))
        if first_ms <= int(path.stem) <= LAST_MS
    ]
    spread = numpy.maximum.reduce(frames) - numpy.minimum.reduce(frames)
    changed = (spread > STEP_OF_COLOUR).any(axis=2)
    return {
        "frames": len(frames),
        "changing, % of the window": round(100 * float(changed.mean()), 2),
    }


folder, output = map(pathlib.Path, sys.argv[1:3])
first_ms = int(sys.argv[3]) if len(sys.argv) > 3 else 5000
pages = {
    page.name: {
        mode.name: measure(mode, first_ms) for mode in sorted(page.iterdir())
    }
    for page in sorted(folder.iterdir())
}
output.write_text(json.dumps(pages, indent=2) + "\n")
