# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

made, out = map(Path, sys.argv[1:])
FONT = ImageFont.truetype(made / "lab/kit/fonts/InterVariable.ttf", 16)
GAP = 10
TOP = 34


def sheet(name, columns, rows, side):
    wide, high = columns[0][1][0].size
    size = (
        side + len(columns) * (wide + GAP),
        TOP + len(rows) * (high + GAP),
    )
    image = Image.new("RGB", size, "#15161C")
    draw = ImageDraw.Draw(image)
    for y, row in enumerate(rows):
        middle = TOP + y * (high + GAP) + high // 2 - 8
        draw.text((6, middle), row, font=FONT, fill="white")
    for x, (title, cuts) in enumerate(columns):
        left = side + x * (wide + GAP)
        draw.text((left, 8), title, font=FONT, fill="white")
        for y, cut in enumerate(cuts):
            image.paste(cut, (left, TOP + y * (high + GAP)))
    image.save(out / f"{name}.png")


def cut(file, box):
    x, y, wide, high = box
    return Image.open(file).convert("RGB").crop((x, y, x + wide, y + high))


def lasts(folder, act):
    lines = (made / f"{folder}.log").read_text().splitlines()
    return next(e["ms"] for e in map(json.loads, lines) if e["act"] == act)


ACTS = {
    "choose": (0, 470, 560, 240),
    "fail": (0, 390, 560, 260),
    "remove": (0, 190, 560, 300),
    "restore": (0, 190, 560, 300),
    "dialog": (420, 300, 600, 300),
    "note-evidence": (560, 300, 560, 240),
    "note-brand": (600, 680, 560, 220),
    "note-brand-close": (600, 680, 560, 220),
}
MOMENTS = ("000", "007", "014", "028", "050", "100")
for act, box in ACTS.items():
    columns = [
        (
            f"{act}, {folder}, {lasts(folder, act)} ms in all",
            [cut(made / folder / f"{act}-{m}.png", box) for m in MOMENTS],
        )
        for folder in ("light", "dark", "reduced")
    ]
    sheet(f"act-{act}", columns, [f"{int(m)}%" for m in MOMENTS], 90)

FIRST = ("000", "014", "028", "050")
sheet(
    "removal-trials",
    [
        (
            title,
            [
                cut(made / folder / f"remove-{m}.png", (16, 240, 470, 230))
                for m in FIRST
            ],
        )
        for folder, title in (
            ("light", "as designed"),
            ("seam", "around the seam"),
            ("wide", "the width of the list"),
            ("wide-dark", "the width of the list, dark"),
        )
    ],
    [f"{int(m)}%" for m in FIRST],
    60,
)
sheet(
    "rest-trials",
    [
        (
            f"{theme}, at scale 2",
            [
                Image.open(made / f"rest-{n}-{theme}.png").convert("RGB")
                for n in (5, 4)
            ],
        )
        for theme in ("light", "dark")
    ],
    ["1, 5, 10 px", "1, 4, 10 px"],
    120,
)
