# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import sys
from pathlib import Path

SHEETS = {
    "layouts": (
        3,
        [
            ("Names left of the axis", "layout-a", 1),
            ("One column from the left", "layout-b", 1),
            ("The heads of the route, over the text", "layout-c", 1),
        ],
    ),
    "before-after": (
        1,
        [
            ("The route, signed on 23 December", "before", 1),
            ("The foundations", "after", 1),
        ],
    ),
    "claim-phone": (
        4,
        [
            ("58 px, one step", "phone-a", 1),
            ("98 px", "phone-b", 1),
            ("58 px, a longer value", "phone-c", 1),
            ("98 px, the value breaks", "phone-d", 1),
        ],
    ),
    "phone": (
        5,
        [
            ("Network", "p1", 1),
            ("Its table of figures", "p2", 1),
            ("A table of words", "p3", 1),
            ("Product", "p4", 1),
            ("Brand", "p5", 1),
        ],
    ),
    "enlarged": (
        2,
        [
            ("Grows with the text: 1440 px, text at 200%", "large-1440-a", 1),
            ("Stays: 1440 px, text at 200%", "large-1440-b", 1),
            ("Grows: 390 px, text at 200%", "large-390-a", 1),
            ("Stays: 390 px, text at 200%", "large-390-b", 1),
        ],
    ),
    "tables": (
        4,
        [
            ("Words, stacked: 390 px", "words-390-a", 1),
            ("Words, scrolling: 390 px", "words-390-b", 1),
            ("Five columns, in place: 390 px", "five-390-a", 1),
            ("Five columns, scrolling: 390 px", "five-390-b", 1),
        ],
    ),
    "tables-wide": (
        1,
        [
            ("Words, the names left of the axis: 1440 px", "words-1440-a", 1),
            ("Words, scrolling in the column: 1440 px", "words-1440-b", 1),
        ],
    ),
    "commands": (
        2,
        [
            ("Wrapping, the rest indented: 390 px", "command-390-a", 1),
            ("Scrolling: 390 px", "command-390-b", 1),
        ],
    ),
    "small": (
        1,
        [
            ("One size of text, 18 px", "small-a", 1),
            ("Controls at 16 px and 600, dates at 12 px and 500", "small-b", 1),
        ],
    ),
}
for name, (columns, shots) in SHEETS.items():
    figures = "".join(
        f'<figure><figcaption>{c}</figcaption><img src="../shots/k/{s}.png"></figure>'
        for c, s, _ in shots
    )
    Path(sys.argv[1], f"{name}.html").write_text(
        f'<!DOCTYPE html><html lang="en"><meta charset="utf-8"><title>{name}</title><link rel="stylesheet" href="../out/fonts.css">'
        f"<style>body{{margin:0;padding:24px;background:#C2BFC6;display:grid;grid-template-columns:repeat({columns},max-content);gap:24px;font:600 20px/28px Inter;width:max-content}}figure{{margin:0}}figcaption{{padding-bottom:8px}}img{{display:block}}</style><body>{figures}</body></html>\n"
    )
