# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: least.py <the folder armorer> > least.html

A page with a live control and the same control disabled, its edge at three steps of the neutrals,
in dark and in Brand, on the page and on a raised ground. The colours are those of the tokens.
"""

import json
import pathlib
import sys

ROOT = pathlib.Path(sys.argv[1]).resolve()
STEPS = json.loads((ROOT / "tokens/generated/neutral.tokens.json").read_text())
STEPS = STEPS["primitive"]["neutral"]


def ink(step):
    light, chroma, hue = STEPS[str(step)]["$value"]["components"]
    return f"oklch({light} {chroma} {hue})"


EDGES = {
    "58, as drawn": 58,
    "60, for a least of 30": 60,
    "70, live and dashed": 70,
}
rows = []
for theme, page in {"dark": ink(19), "Brand": "#030306"}.items():
    for name, step in EDGES.items():
        cells = "".join(
            f'<div class="ground" style="background:{ground}">'
            f'<span class="live">Export</span>'
            f'<span class="off" style="border-color:{ink(step)}">Export</span>'
            f'<span class="off wide" style="border-color:{ink(step)}">Barlow</span>'
            f'<span class="off box" style="border-color:{ink(step)}"></span></div>'
            for ground in (page, ink(24))
        )
        rows.append(f'<div class="row"><b>{theme}, {name}</b>{cells}</div>')

print(
    f"""<!doctype html><meta charset="utf-8"><style>
@font-face {{ font-family: Inter; src: url("{next((ROOT / "fonts").rglob("Inter*.woff2")).as_uri()}"); font-weight: 100 900; }}
body {{ margin: 0; font: 500 16px/28px Inter; background: #fff; width: 1010px; }}
.row {{ display: flex; align-items: stretch; }}
b {{ width: 210px; font: 13px/64px Inter; padding-left: 10px; color: #000; }}
.ground {{ display: flex; gap: 6px; padding: 10px 14px; align-items: center; }}
.live, .off {{ box-sizing: border-box; height: 44px; padding: 7px 13px; }}
.live {{ border: 1px solid {ink(70)}; background: {ink(24)}; color: {ink(95)}; }}
.off {{ border: 1px dashed; color: {ink(77)}; }}
.wide {{ width: 148px; }}
.box {{ width: 24px; height: 24px; padding: 0; }}
</style>{"".join(rows)}"""
)
