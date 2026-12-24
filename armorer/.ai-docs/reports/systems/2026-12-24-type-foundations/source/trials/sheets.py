# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import subprocess
import sys
from pathlib import Path

SHOTS = [Path(each) for each in sys.argv[1:]]
SHEETS = {
    "slides": (
        2,
        [
            ("A result, four lines of proof", "k-slide", 1280),
            ("A result, three lines of proof", "k-slide-network", 1280),
            ("Where it is slower, with its conditions", "k-slide-limits", 1280),
            ("The opening", "k-slide-open", 1280),
        ],
    ),
    "covers": (
        2,
        [
            ("Of a page with a result", "k-cover", 390),
            ("Of a page with none", "k-cover-quiet", 390),
        ],
    ),
    "product": (
        1,
        [
            ("Light", "product-light", None),
            ("Dark", "product-dark", None),
        ],
    ),
    "specimen-canvas": (
        2,
        [
            ("Slide, 1920 px wide, seen at 1280", "sp-slide", 1280),
            ("Cover, 1200 px wide, seen at 390", "sp-cover", 390),
        ],
    ),
    "specimen": (
        3,
        [
            ("Wide window, from 1200 px", "sp-window", None),
            ("Sheet, A4", "sp-sheet", None),
            ("Narrow window", "sp-narrow", None),
        ],
    ),
    "phone": (
        6,
        [
            ("Network", "ph-net", None),
            ("Its figures", "ph-table", None),
            ("A table of words", "ph-words", None),
            ("Commands and lists", "ph-setup", None),
            ("Product", "ph-product", None),
            ("320 px", "ph-320", None),
        ],
    ),
    "phone-2x": (
        3,
        [
            ("Network", "x2-phone", None),
            ("A table of words", "x2-phone-words", None),
            ("Product", "x2-phone-product", None),
        ],
    ),
    "text-2x": (
        1,
        [
            ("Running text and commands", "x2-prose-cut", None),
            ("Product", "x2-product-cut", None),
        ],
    ),
    "before-after": (
        1,
        [
            ("Before, 1440 px", "old-claims", None),
            ("After", "new-claims", None),
        ],
    ),
    "before-after-phone": (
        4,
        [
            ("Before: commands", "old-setup", None),
            ("After", "new-setup", None),
            ("Before: a table of words", "old-words", None),
            ("After", "new-words", None),
        ],
    ),
    "enlarged": (
        3,
        [
            ("Text at 200%, 1440 px", "z-1440", None),
            ("Text at 200%, 390 px", "z-390", None),
            (
                "The spacing of the reader, 320 px: both values break",
                "r-320",
                None,
            ),
        ],
    ),
}


def find(name: str) -> Path:
    return next(
        d / f"{name}.png" for d in SHOTS if (d / f"{name}.png").exists()
    )


jobs = []
Path("sheets").mkdir(exist_ok=True)
for name, (columns, shots) in SHEETS.items():
    figures = ""
    for caption, shot, wide in shots:
        path = find(shot)
        if wide:
            tall = int(
                subprocess.run(
                    ["magick", "identify", "-format", "%h/%w", path],
                    capture_output=True,
                    text=True,
                    check=True,
                ).stdout.split("/")[0]
            )
            seen = Path("sheets") / f"{shot}.png"
            subprocess.run(
                [
                    "magick",
                    path,
                    "-filter",
                    "Lanczos",
                    "-resize",
                    f"{wide}x",
                    seen,
                ],
                check=True,
            )
            path = seen
        figures += f'<figure><figcaption>{caption}</figcaption><img data-of="{shot}" src="../{path}"></figure>'
    Path("sheets", f"{name}.html").write_text(
        f'<!doctype html><html lang="en"><meta charset="utf-8"><title>{name}</title><link rel="stylesheet" href="../out/fonts.css">'
        f"<style>body{{margin:0;padding:24px;background:#C2BFC6;display:grid;grid-template-columns:repeat({columns},max-content);align-items:start;gap:24px;font:600 20px/28px Inter;width:max-content}}figure{{margin:0}}figcaption{{padding-bottom:8px}}img{{display:block}}</style><body>{figures}</body></html>\n"
    )
    jobs.append(name)
Path("sheets/places.js").write_text(
    'JSON.stringify([...document.images].map((i)=>({of:i.dataset.of,x:i.x,y:i.y,wide:i.width})).concat([{of:"page",x:document.body.scrollWidth,y:document.body.scrollHeight}]))\n'
)
Path("jobs/sheets.json").write_text(
    json.dumps(
        [
            {
                "name": name,
                "page": f"sheets/{name}.html",
                "w": 3400,
                "h": 900,
                "eval": "sheets/places.js",
                "full": True,
            }
            for name in jobs
        ]
    )
    + "\n"
)
