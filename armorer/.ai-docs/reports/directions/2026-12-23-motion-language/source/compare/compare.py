# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Puts one act of the three routes on one sheet, a row for each route.

python3 compare.py <frames root> <out.png> <font.ttf> <light|dark[-reduced]> <act:x,y,w,h> [--at rest,0,25,...]
"""

import json
import pathlib
import sys

from PIL import Image, ImageDraw, ImageFont

args = sys.argv[1:]
at = ["rest", "0", "25", "50", "75", "100"]
if "--at" in args:
    i = args.index("--at")
    at = args[i + 1].split(",")
    del args[i : i + 2]
root, out, font, setting, act = args
dark = setting.startswith("dark") or "brand" in act
paper, ink = (
    ((243, 241, 244), (21, 22, 28))
    if not dark
    else ((3, 3, 6), (240, 237, 241))
)
face = ImageFont.truetype(font, 22)
name, box = act.split(":")
x, y, w, h = map(int, box.split(","))
sheet = Image.new("RGB", (len(at) * (w + 16) + 16, 3 * (h + 48) + 16), paper)
draw = ImageDraw.Draw(sheet)
for r, route in enumerate("ABC"):
    folder = pathlib.Path(root) / f"{route}-{setting}"
    ms = json.loads((folder / "times.json").read_text())[name]
    for i, share in enumerate(at):
        left, top = 16 + i * (w + 16), r * (h + 48)
        file = folder / (
            f"{name}-rest.png"
            if share == "rest"
            else f"{name}-{int(share):03d}.png"
        )
        sheet.paste(
            Image.open(file).convert("RGB").crop((x, y, x + w, y + h)),
            (left, top + 40),
        )
        said = (
            "before"
            if share == "rest"
            else "at once"
            if ms == 0
            else f"{round(ms * int(share) / 100)} ms"
        )
        draw.text(
            (left, top + 8),
            f"{route}, {name}, {said}" if i == 0 else said,
            font=face,
            fill=ink,
        )
        if ms == 0 and share != "rest":
            break
sheet.save(out)
print(out, sheet.size)
