# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import re, sys, json
from collections import Counter

for kind, scale in (("slide", 0.3), ("cover", 0.4), ("sheet", 0.6)):
    h = open(f"canvas/every-{kind}.html").read()
    cells = re.findall(r'<div class="cell">(.*?)</main></div>', h, re.S)
    n = Counter()
    ex = []
    for c in cells:
        svg = re.search(r"<svg.*?</svg>", c, re.S).group(0)
        cl = re.search(r'class="claim"[^>]*><span>(.*?)</span>', c).group(1)
        runs = [
            tuple(map(float, m))
            for m in re.findall(
                r'<rect class="run" x="([-\d.]+)" y="([-\d.]+)" width="([-\d.]+)" height="([-\d.]+)"',
                svg,
            )
        ]
        levels = [
            tuple(map(float, m))
            for m in re.findall(
                r'<rect class="level" x="([-\d.]+)" y="([-\d.]+)" width="([-\d.]+)" height="([-\d.]+)"',
                svg,
            )
        ]
        vals = re.findall(
            r'<text x="([-\d.]+)" y="([-\d.]+)" text-anchor="(\w+)"><tspan class="value">([^<]+)</tspan>',
            svg,
        )
        half = len(runs) // 2
        for i, (x, y, a, t) in enumerate(vals):
            x = float(x)
            y = float(y)
            g = (
                min(
                    range(len(levels)),
                    key=lambda k: min(
                        abs(levels[k][1] - y), abs(levels[k][1] - (y - 26))
                    ),
                )
                if levels
                else 0
            )
            size = {"slide": 36, "cover": 48, "sheet": 16}[kind]
            wide = len(t) * size * 0.6
            lo, hi = (x, x + wide) if a == "start" else (x - wide, x)
            over = [r for r in runs if r[0] < hi - 2 and r[0] + r[2] > lo + 2]
            lv = None
            n["values"] += 1
            ly = min(
                (l[1] for l in levels),
                key=lambda q: min(abs(q - y), abs(q - (y - 0.7 * size))),
            )
            med = [
                r
                for r in over
                if abs(r[1] + r[3] / 2 - ly - levels[0][3] / 2) < 1.6
            ]
            if over and not med:
                n["over other runs only"] += 1
                ex.append((cl, t))
            lane = runs[0][2]
            if wide <= lane:
                n["narrower than its lane"] += 1
            if wide <= lane and over and not med:
                n["narrower, yet over another run"] += 1
    print(kind, len(cells), dict(n), ex[:6])
