# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Reads one pixel of each surface in the kept images and compares it with the token it shows."""

import json, pathlib, subprocess, sys

folder, tokens = map(pathlib.Path, sys.argv[1:3])
views = {
    (v["input"]["theme"], v["input"]["context"], v["input"]["medium"]): {
        k: t["hex"] for k, t in v["tokens"].items()
    }
    for v in json.loads((tokens / "generated/armorer.views.json").read_text())[
        "views"
    ]
}
L, D = (views[(t, "product", "wide")] for t in ("light", "dark"))
AT = [
    ("delete.png", 560, 152, L, "surface.raised"),
    ("delete.png", 250, 135, L, "action.destructive.pressed"),
    ("delete.png", 560, 224, D, "surface.raised"),
    ("delete.png", 250, 207, D, "action.destructive.pressed"),
    ("states-light.png", 60, 400, L, "surface.page"),
    ("states-dark.png", 60, 400, D, "surface.page"),
    ("states-light.png", 138, 424, L, "surface.raised"),
    ("states-dark.png", 138, 424, D, "surface.raised"),
    ("series-light.png", 60, 560, L, "surface.page"),
    ("series-dark.png", 60, 560, D, "surface.page"),
    ("series-light.png", 200, 217, L, "data.series.1"),
    ("series-dark.png", 200, 217, D, "data.series.1"),
    ("families.png", 5, 5, L, "surface.page"),
    ("families.png", 5, 1300, D, "surface.page"),
    ("families.png", 1003, 104, L, "mark.node"),
    ("families.png", 1003, 1300, D, "mark.node"),
    ("families.png", 1018, 1384, D, "border.structure"),
    ("families.png", 638, 356, L, "state.error"),
    ("families.png", 1200, 1552, D, "state.error"),
    ("families.png", 608, 440, L, "state.warning"),
    ("families.png", 1200, 1636, D, "state.warning"),
    ("families.png", 608, 524, L, "state.success"),
    ("families.png", 1200, 1720, D, "state.success"),
    ("brand.png", 5, 5, L, "surface.page"),
    ("brand.png", 5, 700, D, "surface.page"),
    ("brand.png", 1003, 104, L, "mark.node"),
    ("brand.png", 1003, 550, D, "mark.node"),
]
bad = 0
for name, x, y, view, role in AT:
    got = (
        "#"
        + subprocess.run(
            [
                "magick",
                str(folder / name),
                "-format",
                f"%[hex:u.p{{{x},{y}}}]",
                "info:",
            ],
            capture_output=True,
            text=True,
            check=True,
        ).stdout[:6]
    )
    want = view["color." + role]
    ok = got == want
    bad += not ok
    print(
        f"{name:17} {x:4},{y:<4} color.{role:27} {want} {got} {'same' if ok else 'DIFFERS'}"
    )
print(f"{len(AT)} pixels, {bad} that differ")
sys.exit(bool(bad))
