# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The pictures of the report, cut from the pictures that were measured: python3 renders.py <folder> <where>"""

import json
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

OUT, WHERE = Path(sys.argv[1]), Path(sys.argv[2])
FONT = (
    Path(__file__).resolve().parents[6]
    / "armorer/fonts/inter/InterVariable.woff2"
)
GROUND, INK = (255, 255, 255), (0, 0, 0)
DOINGS = ("rest", "hover", "pressed", "focus", "focus+hover")
NAMES = ("rest", "pointer", "pressed", "focus", "focus and pointer")


def run(solution, page, print_):
    path = OUT / "raw" / solution / page / print_ / "measures.json"
    return json.loads(path.read_text())


def state(measured, name, is_, doing, wide):
    for row in measured["states"]:
        if row["class"] == name and row["is"] == is_:
            one = row["doing"].get(doing)
            if one and one["how"] == "reached":
                box = one["box"]
                left, top = max(0, int(box["x"]) - 9), max(0, int(box["y"]) - 9)
                whole = Image.open(OUT / one["file"]).convert("RGB")
                right = min(whole.width, left + wide)
                bottom = min(whole.height, top + int(box["h"]) + 18)
                return whole.crop((left, top, right, bottom))
    return None


def words(sheet, at, said, size=13):
    ImageDraw.Draw(sheet).text(
        at, said, font=ImageFont.truetype(str(FONT), size), fill=INK
    )


def grid(name, head, rows, wide, side=190, zoom=1):
    tall = [
        max(cell.height for cell in cells if cell) * zoom + 12
        for _, cells in rows
    ]
    sheet = Image.new(
        "RGB", (side + len(head) * (wide * zoom + 12), 30 + sum(tall)), GROUND
    )
    for index, said in enumerate(head):
        words(sheet, (side + index * (wide * zoom + 12), 8), said)
    y = 30
    for (said, cells), high in zip(rows, tall, strict=True):
        for index, line in enumerate(said.split("\n")):
            words(sheet, (8, y + 10 + index * 17), line)
        for index, cell in enumerate(cells):
            if cell:
                sheet.paste(
                    cell.resize(
                        (cell.width * zoom, cell.height * zoom), Image.NEAREST
                    ),
                    (side + index * (wide * zoom + 12), y),
                )
        y += high
    save(name, sheet)


def save(name, sheet):
    sheet.save(WHERE / f"{name}.png", optimize=True)
    (WHERE / f"{name}.png.license").write_text(
        "SPDX-FileCopyrightText: 2026 Andrea Zorzi\n\nSPDX-License-Identifier: AGPL-3.0-or-later\n"
    )


CONTROLS = (
    ("Button", "btn", []),
    ("First button", "btn.first", []),
    ("Field", "in", []),
    ("Field in error", "in", ["error"]),
    ("Box", "opt.tick", []),
    ("Box in error", "opt.tick", ["error"]),
    ("Ring, chosen", "opt.ring", ["selected"]),
    ("Link alone", "link-alone", []),
    ("Row", "row", []),
    ("Row, chosen", "row", ["selected"]),
)
for theme in ("light", "dark"):
    for solution in "abc":
        measured = run(solution, "controls", f"{theme}-normal@1")
        grid(
            f"states-{solution}-{theme}",
            NAMES,
            [
                (
                    said,
                    [
                        state(measured, name, is_, doing, 200)
                        for doing in DOINGS
                    ],
                )
                for said, name, is_ in CONTROLS
            ],
            200,
            120,
        )
forced = {name: run(name, "controls", "light-forced@1") for name in "abc"}
grid(
    "disabled-forced",
    ("button", "button, disabled", "field", "field, disabled"),
    [
        (
            f"Solution {name.upper()}",
            [
                state(measured, kind, is_, "rest", 200)
                for kind in ("btn", "in")
                for is_ in ([], ["disabled"])
            ],
        )
        for name, measured in forced.items()
    ],
    200,
    110,
)


def shot(solution, page, theme, name):
    return Image.open(
        OUT / "raw" / solution / page / f"{theme}-normal@1" / f"{name}.png"
    ).convert("RGB")


def beside(name, pictures, scale):
    pictures = [
        (
            said,
            picture.resize(
                (round(picture.width * scale), round(picture.height * scale)),
                Image.LANCZOS,
            ),
        )
        for said, picture in pictures
    ]
    wide = max(picture.width for _, picture in pictures)
    high = max(picture.height for _, picture in pictures)
    across = 2 if len(pictures) in (2, 4) else 3
    down = -(-len(pictures) // across)
    sheet = Image.new(
        "RGB", (across * (wide + 12) - 12, down * (high + 34)), GROUND
    )
    for index, (said, picture) in enumerate(pictures):
        x, y = index % across * (wide + 12), index // across * (high + 34)
        words(sheet, (x, y + 6), said, 14)
        sheet.paste(picture, (x, y + 28))
    save(name, sheet)


beside(
    "blanked",
    [
        (
            "Solution C, dashboard",
            shot("c", "dashboard", "light", "layer-menu-shut"),
        ),
        (
            "The same, a menu open",
            shot("c", "dashboard", "light", "layer-menu"),
        ),
        (
            "Solution C, a menu over a dialog",
            shot("c", "form", "light", "layer-menu-on-dialog"),
        ),
        (
            "Solution C, a menu over a window over a window",
            shot("c", "desktop", "light", "layer-windows"),
        ),
    ],
    0.6,
)
for theme in ("light", "dark"):
    beside(
        f"layers-{theme}",
        [
            (
                f"Solution {name.upper()}",
                shot(name, "desktop", theme, "layer-windows"),
            )
            for name in "abc"
        ]
        + [
            (
                f"Solution {name.upper()}",
                shot(name, "settings", theme, "layer-menu-on-dialog"),
            )
            for name in "abc"
        ],
        0.5,
    )
beside(
    "sending",
    [
        (
            f"Solution {name.upper()}, a form that is being sent",
            shot(name, "form-sending", "light", "view-1440"),
        )
        for name in "abc"
    ],
    0.5,
)
