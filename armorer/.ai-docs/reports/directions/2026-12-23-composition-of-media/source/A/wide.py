# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The wide sheet of route A: where the line stands, and what it means."""

import json
from pathlib import Path

D = json.loads(Path("../kit/data.json").read_text())
SOIL = [b["soil"]["litres"] for b in D["beds"]]
TIMER = [b["timer"]["litres"] for b in D["beds"]]
W, H = 1920, 1080
PROOF = "less water than the timer:<br>304 litres a bed against 478.<br>Mean of 12 beds each, 60 days.<br>One garden, one summer."


def rule(y, x0=0, x1=W):
    return (
        f'<i class="rule" style="left:{x0}px;top:{y}px;width:{x1 - x0}px"></i>'
    )


def box(x, y, w, h, tone="one"):
    return f'<i class="{tone}" style="left:{x}px;top:{y}px;width:{w}px;height:{h}px"></i>'


def node(x, y):
    return f'<i class="node" style="left:{x - 17}px;top:{y - 17}px"></i>'


def text(x, y, s, cls=""):
    return f'<p class="{cls}" style="left:{x}px;top:{y}px">{s}</p>'


def unit(x, y, axis=530):
    """The claim and its four lines; y is the base line of both."""
    return (
        f'<b style="left:{x}px;top:{y - 188}px">36%</b>'
        f'<p class="proof" style="left:{x + axis}px;top:{y - 188}px">{PROOF}</p>'
    )


def columns(x, w, gap, line, high, values=SOIL, zero=None, tone="one"):
    zero = zero or line + high
    out = ""
    for i, v in enumerate(values):
        h = v / 478 * high
        out += box(x + i * (w + gap), zero - h, w, h, tone)
    return out


def ticks(x, w, gap, line, high):
    zero = line + high
    return "".join(
        box(x + i * (w + gap), zero - v / 478 * high - 2, w, 4, "tick")
        for i, v in enumerate(TIMER)
    )


FOOT = text(88, 988, "Monad", "name")
V = []
V.append(
    (
        "a horizon: it only parts words from shape",
        rule(560)
        + unit(88, 500)
        + node(580, 560)
        + box(88, 660, 1744, 60, "two")
        + box(88, 760, 1109, 60)
        + FOOT,
    )
)
V.append(
    (
        "the horizon at one third",
        rule(360)
        + unit(88, 700)
        + node(580, 360)
        + box(88, 800, 1744, 40, "two")
        + box(88, 870, 1109, 40)
        + FOOT,
    )
)
V.append(
    (
        "the line is the timer; 12 beds stand under it",
        rule(740)
        + unit(88, 680)
        + node(580, 740)
        + columns(1180, 40, 15, 740, 200)
        + text(1180, 672, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "the same, one mass of 12 beds",
        rule(740)
        + unit(88, 680)
        + node(580, 740)
        + columns(1180, 54, 0, 740, 200)
        + text(1180, 672, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "the mean alone, one block",
        rule(740)
        + unit(88, 680)
        + node(580, 740)
        + box(1180, 940 - 127, 652, 127)
        + text(1180, 672, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "the line high, the beds hang far below",
        rule(300)
        + text(88, 230, "Timer, 478 L")
        + unit(88, 780)
        + node(580, 300)
        + columns(1180, 40, 15, 300, 600)
        + FOOT,
    )
)
V.append(
    (
        "the line itself steps down where we begin",
        rule(420, 0, 1180)
        + rule(636, 1180, W)
        + '<i class="rule" style="left:1180px;top:420px;width:3px;height:218px"></i>'
        + unit(88, 780)
        + node(1181, 636)
        + text(88, 350, "Timer, 478 L")
        + text(1220, 566, "Soil, 304 L")
        + FOOT,
    )
)
V.append(
    (
        "only the difference hangs: no zero",
        rule(420)
        + unit(88, 780)
        + node(580, 420)
        + "".join(
            box(1180 + i * 55, 420, 40, (478 - v) * 1.2)
            for i, v in enumerate(SOIL)
        )
        + text(1180, 350, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "the claim under the line, in the gap it names",
        rule(420)
        + unit(88, 700)
        + node(580, 420)
        + columns(1180, 40, 15, 420, 480)
        + text(1180, 350, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "two lines: the timer and zero",
        rule(740)
        + rule(940)
        + unit(88, 680)
        + node(580, 740)
        + columns(1180, 40, 15, 740, 200)
        + text(1180, 672, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "a standing line, the beds lie against it",
        '<i class="rule" style="left:1200px;top:0;width:3px;height:1080px"></i>'
        + unit(88, 500)
        + node(1201, 500)
        + "".join(
            box(618, 560 + i * 30, v / 478 * 582, 18)
            for i, v in enumerate(SOIL)
        )
        + text(1230, 850, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "the line stops for the claim",
        rule(620, 0, 60)
        + rule(620, 1140, W)
        + unit(88, 680)
        + node(1160, 620)
        + columns(1220, 38, 13, 620, 300)
        + text(1220, 550, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "the beds on the left, the claim on the right",
        rule(740)
        + unit(800, 680)
        + node(1290, 740)
        + columns(88, 40, 15, 740, 200)
        + text(88, 672, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "each bed beside its neighbour on the timer",
        rule(740)
        + unit(88, 680)
        + node(580, 740)
        + columns(1180, 40, 15, 740, 200)
        + ticks(1180, 40, 15, 740, 200)
        + text(1180, 652, "Timer, 478 L")
        + FOOT,
    )
)
V.append(
    (
        "the line at half, taller beds",
        rule(560)
        + unit(88, 500)
        + node(580, 560)
        + columns(1180, 40, 15, 560, 380)
        + text(1180, 492, "Timer, 478 L")
        + FOOT,
    )
)

css = f"""
@import url("../kit/fonts.css"); @import url("../kit/colour.css");
* {{ margin: 0; box-sizing: border-box; }}
body {{ background: var(--color-surface-pressed); width: 1960px; padding: 20px; display: grid; grid-template-columns: repeat(3, 1fr); gap: 20px; }}
figure {{ width: 626px; }} figcaption {{ font: 500 18px/27px Inter; color: var(--color-text-primary); padding: 6px 0 4px; }}
.clip {{ width: 626px; height: 352px; overflow: hidden; background: var(--color-surface-page); }}
.board {{ position: relative; width: {W}px; height: {H}px; transform: scale(.326); transform-origin: 0 0; font: 400 36px/54px Inter; color: var(--color-text-primary); }}
.board > * {{ position: absolute; white-space: nowrap; }}
.rule {{ height: 3px; background: var(--color-border-structure); }}
.one {{ background: var(--color-data-series-1); }} .two {{ background: var(--color-data-series-4); }} .tick {{ background: var(--color-data-series-4); }}
.node {{ width: 34px; height: 34px; border-radius: 50%; background: var(--color-mark-node); border: 4px solid var(--color-mark-ring); }}
b {{ font: 500 269px/1 Barlow; color: var(--color-text-display); text-box: trim-both cap alphabetic; }}
.proof {{ text-box: trim-both cap alphabetic; }} .name {{ font: 600 36px/54px Barlow; }}
"""
html = f'<!doctype html><html lang="en" data-theme="light"><head><meta charset="utf-8"><title>Route A, wide</title><style>{css}</style></head><body>'
html += "".join(
    f'<figure><div class="clip"><div class="board">{b}</div></div><figcaption>{i}. {t}</figcaption></figure>'
    for i, (t, b) in enumerate(V, 1)
)
Path("wide-1.html").write_text(html + "</body></html>\n")
