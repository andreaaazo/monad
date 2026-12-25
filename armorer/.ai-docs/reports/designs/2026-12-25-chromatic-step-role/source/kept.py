# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Compares one pixel of each surface of the two images with its token: kept.py <folder of the images> <tokens>."""

import json
import pathlib
import subprocess
import sys

folder, tokens = map(pathlib.Path, sys.argv[1:])
views = json.loads((tokens / "generated/armorer.views.json").read_text())[
    "views"
]
AT = (
    ("delete-elsewhere.png", 242, 126, "light", "surface.page"),
    ("delete-elsewhere.png", 266, 176, "light", "surface.raised"),
    ("delete-elsewhere.png", 780, 176, "light", "action.destructive.pressed"),
    ("delete-elsewhere.png", 242, 222, "dark", "surface.page"),
    ("delete-elsewhere.png", 266, 272, "dark", "surface.raised"),
    ("delete-elsewhere.png", 780, 272, "dark", "action.destructive.pressed"),
    ("violet-and-ember.png", 5, 5, "light", "surface.page"),
    ("violet-and-ember.png", 5, 800, "dark", "surface.page"),
    ("violet-and-ember.png", 1003, 84, "light", "mark.node"),
    ("violet-and-ember.png", 867, 162, "light", "border.structure"),
    ("violet-and-ember.png", 1018, 742, "dark", "border.structure"),
    ("violet-and-ember.png", 608, 318, "light", "state.warning"),
    ("violet-and-ember.png", 1200, 898, "dark", "state.warning"),
    ("violet-and-ember.png", 638, 396, "light", "state.error"),
    ("violet-and-ember.png", 1200, 976, "dark", "state.error"),
)
wrong = 0
for name, x, y, theme, role in AT:
    want = next(
        v["tokens"]["color." + role]["hex"]
        for v in views
        if v["input"]
        == {"context": "product", "medium": "wide", "theme": theme}
    ).upper()
    got = subprocess.run(
        [
            "magick",
            str(folder / name),
            "-format",
            f"%[hex:p{{{x},{y}}}]",
            "info:",
        ],
        capture_output=True,
        check=True,
        text=True,
    ).stdout
    same = "#" + got[:6].upper() == want
    wrong += not same
    print("same" if same else "DIFFERS", name, theme, role, want, "#" + got[:6])
print(f"{len(AT)} pixels, {wrong} that differ")
