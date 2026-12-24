# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

from PIL import Image

CLEAR = 3
found = []
for case in json.loads(Path(sys.argv[1]).read_text()):
    picture = Image.open(case["file"]).convert("RGB")
    ground = picture.getpixel((0, picture.height - 1))
    dirty = 0
    for line in case["lines"]:
        level = line["right"] - line["left"] > line["bottom"] - line["top"]
        wide, tall = (0, CLEAR) if level else (CLEAR, 0)
        box = (
            max(0, round((line["left"] - wide) * case["scale"])),
            max(0, round((line["top"] - tall) * case["scale"])),
            min(picture.width, round((line["right"] + wide) * case["scale"])),
            min(picture.height, round((line["bottom"] + tall) * case["scale"])),
        )
        colours = (
            picture.crop(box).getcolors(1 << 24) if box[1] < box[3] else []
        )
        dirty += any(colour != ground for _, colour in colours)
    found.append(
        {
            "act": case["act"],
            "count": len(case["lines"]),
            "dirty": dirty,
            "name": case["name"],
        }
    )
print(json.dumps(sorted(found, key=lambda one: (one["act"], one["name"]))))
