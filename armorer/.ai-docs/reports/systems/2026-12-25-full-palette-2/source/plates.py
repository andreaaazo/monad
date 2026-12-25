# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Puts the renders of one plate side by side, and reads one pixel of each surface back against its token."""

import pathlib

from PIL import Image

HERE = pathlib.Path(__file__).parent
V, OUT = HERE / "space/v/final", HERE / "plates"
OUT.mkdir(exist_ok=True)
PAGE = {"light": "#F3F1F4", "dark": "#121319"}
PLATES = {
    "now": [["now-light"], ["now-dark"]],
    "options": [["options-light", "options-dark"]],
    "series": [
        ["series-light", "category-light"],
        ["series-dark", "category-dark"],
    ],
    "page": [
        ["peers-1440-light", "peers-390-light", "peers-320-light"],
        ["peers-1440-dark", "peers-390-dark", "peers-320-dark"],
    ],
    "page-2x": [["peers-390-2x-light", "peers-390-2x-dark"]],
    "signed-page": [
        [half for name in ("same", "wrong") for half in (f"strip-{name}-{t}",)]
        if row
        else [f"../real2/data-{t}-after", f"../real2/data-{t}-peers"]
        for t in ("light", "dark")
        for row in (1, 0)
    ],
    "vision": [
        [
            f"{v}-{t}"
            for v in (
                "typical",
                "deuteranopia",
                "protanopia",
                "tritanopia",
                "no-colour",
                "greys",
            )
        ]
        for t in ("light", "dark")
    ],
    "states": [
        [f"states-{t}", f"states-deuteranopia-{t}", f"states-tritanopia-{t}"]
        for t in ("light", "dark")
    ],
    "forced": [["forced-light", "forced-dark", "forced-other"]],
    "guard": [
        ["category-light", "unmarked-light", "unnamed-light"],
        ["category-dark", "unmarked-dark", "unnamed-dark"],
    ],
    "places": [["brand", "paper-sheet-1"]],
    "artwork": [["artwork-light", "artwork-dark"]],
    "later": [["wait-light", "wait-dark"]],
}
SEEN = (
    "deuteranopia",
    "protanopia",
    "tritanopia",
    "no-colour",
    "greys",
    "states-deut",
    "states-trit",
)
for name, rows in PLATES.items():
    images = [
        [Image.open(V / f"{n}.png").convert("RGB") for n in row] for row in rows
    ]
    band = V / f"band-{name}.png"
    top = Image.open(band).convert("RGB") if band.exists() else None
    sheet = Image.new(
        "RGB",
        (
            max(sum(i.width for i in r) for r in images),
            sum(max(i.height for i in r) for r in images)
            + (top.height if top else 0),
        ),
    )
    y = 0
    if top:
        assert top.width == sheet.width, (name, top.size, sheet.size)
        sheet.paste(top, (0, 0))
        y = top.height
    for names, row in zip(rows, images):
        x = 0
        for n, image in zip(names, row):
            theme = next((k for k in PAGE if k in n.split("-")), "")
            if theme and not n.startswith(("forced", *SEEN)):
                got = "#%02X%02X%02X" % image.getpixel((4, 4))
                assert got == PAGE[theme], (n, got)
            sheet.paste(
                image.getpixel((0, image.height - 1)),
                (x, y, x + image.width, y + max(i.height for i in row)),
            )
            sheet.paste(image, (x, y))
            x += image.width
        y += max(i.height for i in row)
    sheet.save(OUT / f"{name}.png", optimize=True)
    print(name, sheet.size, (OUT / f"{name}.png").stat().st_size // 1024, "KiB")
