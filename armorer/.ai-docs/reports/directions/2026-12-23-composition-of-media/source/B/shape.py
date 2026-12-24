# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The thing shown and its tie, as SVG, from kit/data.json: python3 shape.py"""

import json
from pathlib import Path

HERE = Path(__file__).parent
DATA = json.loads((HERE / "../kit/data.json").read_text())


def number(x):
    return f"{x:.1f}".rstrip("0").rstrip(".")


def box(kind, x, y, w, h):
    return f'<rect class="{kind}" x="{number(x)}" y="{number(y)}" width="{number(w)}" height="{number(h)}"/>'


def tie(floor, levels, start, end, top, stroke):
    """A thin line down to the levels, and a thick one between them: the gap itself."""
    high, low = (floor - level for level in sorted(levels, reverse=True))
    half = stroke / 2
    return (
        f'<path class="tie" stroke-width="{4 * stroke}" d="M{end} {number(high - half)}V{number(low + half)}"/>'
        f'<path class="tie" stroke-width="{stroke}" d="M{end} {top}V{number(low)}'
        f'M{start} {number(high)}H{end}M{start} {number(low)}H{end}"/>'
    )


def vessel(x, floor, width, height, line):
    half = line / 2
    return (
        f'<path class="vessel" stroke-width="{line}" d="M{number(x + half)} {number(floor)}'
        f'V{number(floor - height + half)}H{number(x + width - half)}V{number(floor)}"/>'
    )


def pairs(floor, scale, ours, other, pitch, outer, gap, line):
    zero = f"M0 {floor}H{number(len(ours) * pitch - pitch + outer)}"
    out = [f'<path class="tie" stroke-width="{line}" d="{zero}"/>']
    inset = line + gap
    for index, (mine, theirs) in enumerate(zip(ours, other)):
        x = index * pitch
        out.append(
            box(
                "solid",
                x + inset,
                floor - mine * scale,
                outer - 2 * inset,
                mine * scale,
            )
        )
        if theirs:
            out.append(vessel(x, floor, outer, theirs * scale, line))
        else:
            out.append(box("flat", x, floor - line, outer, 2 * line))
    return "".join(out)


def names(floor, scale, x, size, line, lift, rows):
    out = []
    for level, name, value in rows:
        y = floor - level * scale - lift
        out.append(f'<text x="{x}" y="{number(y - line)}">{name}</text>')
        out.append(f'<text x="{x}" y="{number(y)}">{value}</text>')
    return "".join(out)


def many(measure, unit, top, spec, title):
    ours = [bed["soil"][measure] for bed in DATA["beds"]]
    other = [bed["timer"][measure] for bed in DATA["beds"]]
    mean = {"litres": DATA["water"], "dryDays": DATA["dry"]}[measure]
    scale = spec["tall"] / top
    floor = spec["floor"]
    said = (
        (lambda v: f"{v:.0f}")
        if measure == "litres"
        else (lambda v: f"{v:.1f}")
    )
    levels = (mean["soil"] * scale, mean["timer"] * scale)
    rows = (
        (mean["soil"], "Controller", f"{said(mean['soil'])} {unit}"),
        (
            mean["timer"],
            "Timer",
            f"{said(int(mean['timer'] * 10 + 0.5) / 10)} {unit}",
        ),
    )
    return (
        f'<svg role="img" aria-label="{title}" width="{spec["end"]}" height="{floor}" viewBox="0 0 {spec["end"]} {floor}">'
        + tie(floor, levels, 0, spec["end"], spec["from"], spec["stroke"])
        + pairs(
            floor,
            scale,
            ours,
            other,
            spec["pitch"],
            spec["outer"],
            spec["gap"],
            spec["line"],
        )
        + names(
            floor,
            scale,
            spec["names"],
            spec["size"],
            spec["lead"],
            spec["lift"],
            rows,
        )
        + "</svg>"
    )


WATER = (
    "Litres of water in 60 days, for each of 12 pairs of beds, from zero. With the controller: "
    + ", ".join(str(b["soil"]["litres"]) for b in DATA["beds"])
    + "; mean 304. With the timer: "
    + ", ".join(str(b["timer"]["litres"]) for b in DATA["beds"])
    + "; mean 478. The controller used less in all 12 pairs."
)
DRY = (
    "Days of 60 with too dry soil, for each of 12 pairs of beds, from zero. With the controller: "
    + ", ".join(str(b["soil"]["dryDays"]) for b in DATA["beds"])
    + "; mean 9.6. With the timer: "
    + ", ".join(str(b["timer"]["dryDays"]) for b in DATA["beds"])
    + "; mean 5.3. The controller was worse in 10 of the 12 pairs."
)
SLIDE = dict(
    floor=676,
    tall=540,
    end=1008,
    pitch=65,
    outer=50,
    gap=4,
    line=3,
    names=800,
    size=36,
    lead=45,
    lift=16,
    stroke=2,
)
SLIDE["from"] = 0
SHEET = dict(
    floor=391,
    tall=300,
    end=324,
    pitch=18.5,
    outer=15,
    gap=1.5,
    line=1,
    names=236,
    size=16,
    lead=20,
    lift=7,
    stroke=1,
)
SHEET["from"] = 0


def one():
    floor = 407
    scale = 280 / 478
    ours, other = 304 * scale, 280
    return (
        '<svg role="img" aria-label="Water in litres a bed, from zero: 304 with the controller, 478 with the timer." '
        f'width="360" height="{floor}" viewBox="0 0 360 {floor}">'
        + tie(floor, (ours, other), 72, 360, 0, 3)
        + box("solid", 11, floor - ours, 50, ours)
        + vessel(0, floor, 72, other, 4)
        + f'<text x="90" y="{number(floor - other - 18)}">Timer</text>'
        + f'<text x="90" y="{number(floor - ours - 18)}">Controller</text></svg>'
    )


def put(page, name, shape):
    path = HERE / page
    text = path.read_text()
    start, end = f'data-part="shape" id="{name}">', "</div>"
    head, rest = text.split(start)
    path.write_text(head + start + shape + end + rest.split(end, 1)[1])


if __name__ == "__main__":
    put("cover.html", "water", one())
    put("slide-2.html", "water", many("litres", "litres", 510, SLIDE, WATER))
    put("slide-3.html", "dry", many("dryDays", "days", 20.4, SLIDE, DRY))
    put("page.html", "water", many("litres", "litres", 510, SHEET, WATER))
    put("page.html", "dry", many("dryDays", "days", 20.4, SHEET, DRY))
