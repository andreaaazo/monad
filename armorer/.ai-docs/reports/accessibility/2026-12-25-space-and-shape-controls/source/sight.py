# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""How far apart the edges that tell two states are, as an OKLab distance, by kind of colour vision.

The matrices are those of Machado, Oliveira and Fernandes, 2009, at full severity, as the report of the
chromatic steps holds them. No threshold is official.
"""

import math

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


def times(matrix, vector):
    return [
        sum(a * b for a, b in zip(row, vector, strict=True)) for row in matrix
    ]


def lab(hexed, kind):
    v = [int(hexed[i : i + 2], 16) / 255 for i in (1, 3, 5)]
    v = [c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4 for c in v]
    if KINDS[kind]:
        v = [min(1, max(0, c)) for c in times(KINDS[kind], v)]
    return times(LAB, [c ** (1 / 3) for c in times(LMS, v)])


EDGES = {
    "light": {
        "rest": "#817f88",
        "error": "#8a423b",
        "pointer, focus": "#15161c",
    },
    "dark": {
        "rest": "#9f9da5",
        "error": "#eabfb9",
        "pointer, focus": "#f0edf1",
    },
}
for theme, edges in EDGES.items():
    for one, two in (
        ("error", "pointer, focus"),
        ("error", "rest"),
        ("rest", "pointer, focus"),
    ):
        apart = {
            kind: math.dist(lab(edges[one], kind), lab(edges[two], kind))
            for kind in KINDS
        }
        print(
            f"{theme}: {one} | {two}: "
            + ", ".join(f"{kind} {value:.3f}" for kind, value in apart.items())
        )
