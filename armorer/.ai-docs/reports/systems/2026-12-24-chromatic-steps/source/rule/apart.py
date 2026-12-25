# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""How far apart four series are, as the least OKLab distance between two of them, by kind of colour vision.

The matrices are those of Machado, Oliveira and Fernandes, 2009, at full severity. The method is the critic's.
"""

import itertools, json, math, pathlib

HERE = pathlib.Path(__file__).parent
F = {k: v["hex"] for k, v in json.load(open(HERE / "families.json")).items()}
KINDS = {
    "typical": None,
    "deuteranopia": (
        (0.367322, 0.860646, -0.227968),
        (0.280085, 0.672501, 0.047413),
        (-0.011820, 0.042940, 0.968881),
    ),
    "protanopia": (
        (0.152286, 1.052583, -0.204868),
        (0.114503, 0.786281, 0.099216),
        (-0.003882, -0.048116, 1.051998),
    ),
    "tritanopia": (
        (1.255528, -0.076749, -0.178779),
        (-0.078411, 0.930809, 0.147602),
        (0.004733, 0.691367, 0.303900),
    ),
    "no colour": ((0.2126, 0.7152, 0.0722),) * 3,
}
LMS = (
    (0.4122214708, 0.5363325363, 0.0514459929),
    (0.2119034982, 0.6806995451, 0.1073969566),
    (0.0883024619, 0.2817188376, 0.6299787005),
)
LAB = (
    (0.2104542553, 0.793617785, -0.0040720468),
    (1.9779984951, -2.428592205, 0.4505937099),
    (0.0259040371, 0.7827717662, -0.808675766),
)
times = lambda m, v: [sum(a * b for a, b in zip(r, v)) for r in m]


def lab(hexed, kind):
    v = [int(hexed[i : i + 2], 16) / 255 for i in (1, 3, 5)]
    v = [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in v]
    if KINDS[kind]:
        v = [min(1, max(0, c)) for c in times(KINDS[kind], v)]
    return times(LAB, [c ** (1 / 3) for c in times(LMS, v)])


def least(colours, kind):
    return min(
        math.dist(a, b)
        for a, b in itertools.combinations([lab(c, kind) for c in colours], 2)
    )


SETS = {
    "light": (
        ("A, today", ("#4A4954", "#63626C", "#7B7982", "#939199")),
        ("C, one lightness", ("274.47", "27.56", "150.56", "80.56")),
        ("C, spread", ("274.56", "27.56", "150.38", "80.65")),
    ),
    "dark": (
        ("A, today", ("#D2D0D5", "#C2BFC6", "#B2B0B6", "#9F9DA5")),
        ("C, one lightness", ("274.84", "27.74", "150.74", "80.74")),
        ("C, spread", ("274.72", "27.84", "150.92", "80.74")),
    ),
}
for theme, sets in SETS.items():
    for name, colours in sets:
        print(
            f"{theme:5} {name:16} "
            + "  ".join(
                f"{k} {least([F.get(c, c) for c in colours], k):.3f}"
                for k in KINDS
            )
        )
# The best four that the full families hold, one of each hue, each at Lc 45 or more on its page, over every kind.
import sys

sys.path.insert(0, str(HERE.parent))
from probe import probe

PAGE = {"light": (0.96, 0.0053, 313.27), "dark": (0.19, 0.0118, 277.88)}
ALL = {
    k: v["lch"]
    for k, v in json.load(open(HERE / "families.json")).items()
    if k != "27.88"
}
for theme, ground in PAGE.items():
    r = probe({**ALL, "page": ground}, [[k, "page"] for k in ALL])
    seen = [p["shape"] for p in r["pairs"] if abs(p["lc"]) >= 45]
    sets = itertools.product(
        *[
            [k for k in seen if k.startswith(h + ".")]
            for h in ("274", "27", "150", "80")
        ]
    )
    labs = {(k, kind): lab(F[k], kind) for k in seen for kind in KINDS}
    worst = lambda s: min(
        math.dist(labs[a, kind], labs[b, kind])
        for kind in KINDS
        for a, b in itertools.combinations(s, 2)
    )
    best = max(sets, key=worst)
    print(
        f"{theme:5} C, best of all   "
        + "  ".join(f"{k} {least([F[c] for c in best], k):.3f}" for k in KINDS),
        best,
    )
