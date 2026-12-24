# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, json
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer
from fontTools.pens.recordingPen import RecordingPen, DecomposingRecordingPen
from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.basePen import BasePen
import numpy as np

J = os.environ["WORK"] + "/"


class Flat(BasePen):
    def __init__(s, g):
        super().__init__(g)
        s.c = []

    def _moveTo(s, p):
        s.c.append([p])

    def _lineTo(s, p):
        s.c[-1].append(p)

    def _curveToOne(s, a, b, c):
        p = s.c[-1][-1]
        for i in range(1, 17):
            t = i / 16
            s.c[-1].append(
                tuple(
                    (1 - t) ** 3 * p[k]
                    + 3 * (1 - t) ** 2 * t * a[k]
                    + 3 * (1 - t) * t * t * b[k]
                    + t**3 * c[k]
                    for k in (0, 1)
                )
            )

    def _qCurveToOne(s, a, c):
        p = s.c[-1][-1]
        for i in range(1, 17):
            t = i / 16
            s.c[-1].append(
                tuple(
                    (1 - t) ** 2 * p[k] + 2 * (1 - t) * t * a[k] + t * t * c[k]
                    for k in (0, 1)
                )
            )


def cross(cs, axis, v):
    o = []
    for c in cs:
        for a, b in zip(c, c[1:] + c[:1]):
            if (a[axis] - v) * (b[axis] - v) < 0:
                o.append(
                    a[1 - axis]
                    + (v - a[axis])
                    / (b[axis] - a[axis])
                    * (b[1 - axis] - a[1 - axis])
                )
    return sorted(o)


def m(fn, loc, name):
    f = TTFont(J + "fonts/" + fn)
    if loc:
        f = instancer.instantiateVariableFont(f, loc)
    g = f.getGlyphSet()
    cm = f.getBestCmap()
    u = f["head"].unitsPerEm

    def fl(ch):
        p = Flat(g)
        g[cm[ord(ch)]].draw(p)
        return p.c

    def b(ch):
        p = BoundsPen(g)
        g[cm[ord(ch)]].draw(p)
        return p.bounds

    cap = b("H")[3]
    xh = b("x")[3]
    I = cross(fl("H"), 1, cap * 0.25)
    stem = I[1] - I[0]
    n = cross(fl("n"), 1, xh * 0.3)
    lst = n[1] - n[0]
    hx = (b("H")[0] + b("H")[2]) / 2
    h = cross(fl("H"), 0, hx)
    hbar = h[1] - h[0]
    use = f["OS/2"].fsSelection >> 7 & 1
    a, d, gap = (
        (
            f["OS/2"].sTypoAscender,
            f["OS/2"].sTypoDescender,
            f["OS/2"].sTypoLineGap,
        )
        if use
        else (f["hhea"].ascent, f["hhea"].descent, f["hhea"].lineGap)
    )
    mid = (a + d) / 2
    r = {
        "cap": cap / u,
        "x": xh / u,
        "stem_cap": stem / u,
        "stem_lower": lst / u,
        "bar_cap": hbar / u,
        "ascent": a / u,
        "descent": d / u,
        "box_mid": mid / u,
        "cap_mid": cap / 2 / u,
        "x_mid": xh / 2 / u,
    }
    return name, {k: round(v, 4) for k, v in r.items()}


R = dict(
    [
        m("Inter.ttf", {"opsz": 18, "wght": 400}, "Inter 400 @18"),
        m("Inter.ttf", {"opsz": 18, "wght": 500}, "Inter 500 @18"),
        m("Inter.ttf", {"opsz": 18, "wght": 600}, "Inter 600 @18"),
        m("Inter.ttf", {"opsz": 16, "wght": 500}, "Inter 500 @16"),
        m("Inter.ttf", {"opsz": 14, "wght": 400}, "Inter 400 @12"),
        m("Inter.ttf", {"opsz": 14, "wght": 500}, "Inter 500 @12"),
        m("Inter.ttf", {"opsz": 16, "wght": 400}, "Inter 400 @16"),
        m("Inter.ttf", {"opsz": 24, "wght": 400}, "Inter 400 @24"),
        m("Inter.ttf", {"opsz": 30, "wght": 400}, "Inter 400 @30"),
        m("JetBrainsMono.ttf", {"wght": 400}, "JetBrains Mono 400 @18"),
        m("JetBrainsMono.ttf", {"wght": 500}, "JetBrains Mono 500 @16"),
        m("Literata.ttf", {"opsz": 18, "wght": 400}, "Literata 400 @18"),
        m("Barlow-Medium.ttf", None, "Barlow 500 @59"),
        m("Barlow-Medium.ttf", None, "Barlow 500 @28"),
        m("Barlow-SemiBold.ttf", None, "Barlow 600 @28"),
    ]
)
for k, r in R.items():
    s = float(k.split("@")[1])
    r["px"] = {
        "size": s,
        "cap": round(r["cap"] * s, 2),
        "x": round(r["x"] * s, 2),
        "stem_cap": round(r["stem_cap"] * s, 2),
        "stem_lower": round(r["stem_lower"] * s, 2),
        "bar_cap": round(r["bar_cap"] * s, 2),
        "cap_mid_minus_box_mid": round((r["cap_mid"] - r["box_mid"]) * s, 2),
        "x_mid_minus_box_mid": round((r["x_mid"] - r["box_mid"]) * s, 2),
    }
    print(
        k,
        r["px"],
        {
            a: r[a]
            for a in ("cap", "x", "stem_cap", "stem_lower", "ascent", "descent")
        },
    )
json.dump(R, open(J + "out/type.json", "w"), indent=1)
