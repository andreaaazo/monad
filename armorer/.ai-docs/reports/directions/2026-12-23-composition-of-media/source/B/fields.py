# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Two fields of lines tied at one point, that open round an empty place.

python3 fields.py wide | phone | both [scale]
"""

import sys
from pathlib import Path

import numpy as np

HERE = Path(__file__).parent
sys.path.insert(0, str(HERE / "../kit"))
from field import check, hill, render, smooth  # noqa: E402


def tied(
    at, axis, pull, waist, reach, sides, opening, follow, folds, folds_from=300
):
    """Lines within pull px of the axis meet in a waist at the point `at`, follow the
    axis, and leave between them an opening that no line crosses."""
    kx, ky = at
    wide, start, span, corner = opening

    def bend(x, y):
        c = axis(x)
        u = y - c
        near = np.exp(-(((x - kx) / np.where(x < kx, *sides)) ** 2))
        half = wide * smooth(start, start + span, x) + 1e-3
        away = np.clip(np.abs(u) / half, 0, 6)
        gap = -u * np.exp(-(away**corner))
        tie = pull * np.tanh(u / waist) * np.exp(-((u / reach) ** 2)) * near
        rest = 1 - np.exp(-((u / folds_from) ** 2))
        return (
            tie
            + gap
            - (c - ky) * np.exp(-((u / follow) ** 2))
            + folds(x, y) * rest
        )

    return bend


def tops(bend, x, y, soft):
    """1 where a line runs level, at the top or the foot of a fold, and 0 on its slopes."""
    d = 2.0
    across = (bend(x + d, y) - bend(x - d, y)) / (2 * d)
    down = 1 + (bend(x, y + d) - bend(x, y - d)) / (2 * d)
    return np.exp(-((across / np.maximum(down, 0.05) / soft) ** 2))


def wide(scale):
    kx, ky = 640, 583

    def axis(x):
        return (
            ky
            - 0.42 * (x - kx) * np.exp(-(((x - kx) / 520) ** 2))
            + 215 * smooth(900, 2050, x)
            + 40 * smooth(620, 0, x)
        )

    def folds(x, y):
        return (
            58 * np.sin(x / 330 + 0.5 + y / 620)
            + 26 * np.sin(x / 170 - y / 380)
            + 60 * hill(x, y, 330, 170, 170, 260, 14)
            - 64 * hill(x, y, 1010, 1010, 260, 170, -12)
            + 46 * hill(x, y, 1560, 150, 220, 190, 0)
        )

    bend = tied(
        (kx, ky),
        axis,
        222,
        58,
        420,
        (300, 380),
        (300, 790, 1240, 2.6),
        620,
        folds,
    )

    def light(x, y, tight):
        knot = smooth(1.6, 4.3, tight) * (
            0.7 * np.exp(-(((x - kx - 40) / 340) ** 2))
            + 0.3 * np.exp(-(((x - kx - 60) / 110) ** 2))
        )
        rims = (
            0.62
            * smooth(1.2, 2.1, tight)
            * smooth(850, 1250, x)
            * (1 - 0.65 * smooth(1500, 2048, x))
        )
        top = tops(bend, x, y, 0.2)
        crests = top * (
            0.95 * hill(x, y, 300, 190, 150, 210, 10)
            + 0.8 * hill(x, y, 1500, 250, 210, 190, 0)
            + 0.85 * hill(x, y, 1010, 1020, 190, 150, -10)
            + 0.5 * hill(x, y, 90, 880, 200, 190, 0)
        )
        air = 0.25 + 0.19 * np.sin(x / 290 + y / 210) * np.sin(
            y / 150 - x / 700
        )
        return np.maximum(knot, np.minimum(rims + crests + air, 0.82))

    path = HERE / "out/field-wide.png"
    render(
        path,
        2048,
        1152,
        bend,
        light,
        pitch=22,
        thin=0.95,
        thick=1.7,
        scale=scale,
    )
    check(path)


def phone(scale):
    kx, ky = 300, 1020

    def axis(x):
        return (
            ky
            - 0.95 * (x - kx) * np.exp(-(((x - kx) / 330) ** 2))
            + 250 * smooth(330, 800, x)
            + 60 * smooth(300, 0, x)
        )

    def folds(x, y):
        return (
            44 * np.sin(x / 190 + 0.4 + y / 420)
            + 18 * np.sin(x / 105 - y / 300)
            - 60 * hill(x, y, 210, 1440, 170, 190, -10)
        )

    bend = tied(
        (kx, ky),
        axis,
        250,
        74,
        470,
        (170, 210),
        (330, 370, 560, 2.6),
        760,
        folds,
        360,
    )

    def light(x, y, tight):
        knot = smooth(1.7, 4.6, tight) * (
            0.72 * np.exp(-(((x - kx - 30) / 180) ** 2))
            + 0.28 * np.exp(-(((x - kx - 30) / 70) ** 2))
        )
        rims = (
            0.62
            * smooth(1.2, 2.2, tight)
            * smooth(380, 560, x)
            * (1 - 0.5 * smooth(620, 780, x))
        )
        crests = (
            0.8 * tops(bend, x, y, 0.12) * hill(x, y, 210, 1450, 150, 160, -10)
        )
        air = (
            0.24 + 0.18 * np.sin(x / 170 + y / 210) * np.sin(y / 150 - x / 400)
        ) * smooth(-100, 760, y)
        return np.maximum(knot, np.minimum(rims + crests + air, 0.82))

    path = HERE / "out/field-phone.png"
    render(
        path,
        780,
        1688,
        bend,
        light,
        pitch=24,
        thin=0.95,
        thick=1.7,
        scale=scale,
    )
    check(path)


if __name__ == "__main__":
    which = sys.argv[1] if len(sys.argv) > 1 else "both"
    detail = int(sys.argv[2]) if len(sys.argv) > 2 else 2
    if which in ("wide", "both"):
        wide(detail)
    if which in ("phone", "both"):
        phone(detail)
