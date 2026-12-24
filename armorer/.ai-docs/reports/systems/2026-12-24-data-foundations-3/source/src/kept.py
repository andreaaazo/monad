# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Each mark in an ink of the system, three equal pixels or more, has it in the kept render too: python3 kept.py <from> <kept>"""

import sys
from pathlib import Path

from PIL import Image

from keep import codes_of, runs

INKS = {
    "the node": (177, 132, 255),
    "the runs in light": (74, 73, 84),
    "the runs in dark": (159, 157, 165),
    "the rules in light": (120, 131, 178),
    "the rules in dark": (154, 163, 197),
    "the page in light": (243, 241, 244),
    "the page in dark": (18, 19, 25),
}


def main(source, kept):
    wrong, files = 0, sorted(kept.glob("*.png"))
    for file in files:
        first = codes_of(Image.open(source / file.name))
        second = codes_of(Image.open(file))
        if first.shape != second.shape:
            wrong += 1
            print(f"{file.stem}: WRONG size")
            continue
        if file.name.startswith("forced"):
            print(f"{file.stem}: not read, its inks are those of the system")
            continue
        said, mark = [], runs(first, 3)
        for name, (r, g, b) in INKS.items():
            here = mark & (first == (r << 16 | g << 8 | b))
            lost = int((here & (first != second)).sum())
            if lost:
                wrong += 1
                said.append(f"WRONG {name}: {lost} of {int(here.sum())}")
            elif name == "the node" and here.any():
                said.append(f"{name}, {int(here.sum())} pixels")
        print(f"{file.stem}: {', '.join(said) or 'no node'}")
    print(f"{len(files)} images, {wrong} faults")
    return wrong


if __name__ == "__main__":
    Image.MAX_IMAGE_PIXELS = None
    sys.exit(bool(main(*map(Path, sys.argv[1:3]))))
