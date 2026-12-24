# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The fields of the openings: the lines of the approved field, each put out before the axis.

python3 fields/openings.py slide | cover [scale]
"""

import sys
from pathlib import Path

import numpy as np

HERE = Path(__file__).parent
sys.path.insert(0, str(HERE))
from field import check, hill, render, smooth  # noqa: E402


def tied(at, axis, pull, waist, reach, sides, opening, follow, folds, calm):
    """Lines near the axis meet in a waist at the point `at`, follow the axis, and part after it."""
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
        rest = 1 - np.exp(-((u / calm) ** 2))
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


def ends(last, spread, length):
    """Each line stops at its own place, none after `last`, and goes dark over `length` px."""

    def end(x, _, line):
        own = 0.5 + 0.3 * np.sin(line * 0.61 + 0.4) + 0.2 * np.sin(line * 1.93)
        stop = last - spread * own
        return 1 - smooth(stop - length, stop, x)

    return end


def slide(scale, path):
    kx, ky = 560, 547

    def axis(x):
        return (
            ky
            - 0.42 * (x - kx) * np.exp(-(((x - kx) / 520) ** 2))
            + 215 * smooth(820, 1970, x)
            + 40 * smooth(540, -80, x)
        )

    def folds(x, y):
        return (
            58 * np.sin((x + 80) / 330 + 0.5 + y / 620)
            + 26 * np.sin((x + 80) / 170 - y / 380)
            + 60 * hill(x, y, 250, 134, 170, 260, 14)
            - 64 * hill(x, y, 900, 960, 260, 170, -12)
        )

    bend = tied(
        (kx, ky),
        axis,
        222,
        58,
        420,
        (300, 380),
        (300, 710, 1240, 2.6),
        620,
        folds,
        300,
    )

    def light(x, y, tight):
        knot = smooth(1.6, 4.3, tight) * (
            0.7 * np.exp(-(((x - kx - 40) / 340) ** 2))
            + 0.3 * np.exp(-(((x - kx - 60) / 110) ** 2))
        )
        rims = 0.6 * smooth(1.2, 2.1, tight) * smooth(700, 900, x)
        crests = tops(bend, x, y, 0.2) * (
            0.95 * hill(x, y, 220, 154, 150, 210, 10)
            + 0.8 * hill(x, y, 860, 950, 190, 150, -10)
            + 0.5 * hill(x, y, 10, 844, 200, 190, 0)
        )
        air = 0.25 + 0.19 * np.sin(x / 290 + y / 210) * np.sin(
            y / 150 - x / 700
        )
        return np.maximum(knot, np.minimum(rims + crests + air, 0.82))

    render(
        path,
        1920,
        1080,
        bend,
        light,
        pitch=22,
        thin=0.95,
        thick=1.7,
        scale=scale,
        end=ends(1148, 330, 420),
    )


def cover(scale, path):
    kx, ky = 200, 330

    def axis(x):
        return (
            ky
            - 0.5 * (x - kx) * np.exp(-(((x - kx) / 230) ** 2))
            + 110 * smooth(300, 800, x)
            + 26 * smooth(200, -40, x)
        )

    def folds(x, y):
        return (
            30 * np.sin(x / 150 + 0.5 + y / 330)
            + 12 * np.sin(x / 80 - y / 200)
            + 34 * hill(x, y, 90, 80, 90, 130, 14)
            - 40 * hill(x, y, 330, 560, 120, 100, -12)
        )

    bend = tied(
        (kx, ky),
        axis,
        150,
        44,
        270,
        (150, 180),
        (170, 260, 560, 2.6),
        400,
        folds,
        190,
    )

    def light(x, y, tight):
        knot = smooth(1.6, 4.2, tight) * (
            0.72 * np.exp(-(((x - kx - 20) / 150) ** 2))
            + 0.28 * np.exp(-(((x - kx - 30) / 55) ** 2))
        )
        rims = 0.55 * smooth(1.2, 2.1, tight) * smooth(270, 350, x)
        crests = tops(bend, x, y, 0.2) * (
            0.95 * hill(x, y, 80, 90, 80, 110, 10)
            + 0.8 * hill(x, y, 320, 560, 100, 90, -10)
        )
        air = 0.27 + 0.18 * np.sin(x / 140 + y / 110) * np.sin(y / 80 - x / 340)
        return np.maximum(knot, np.minimum(rims + crests + air, 0.82))

    render(
        path,
        1200,
        630,
        bend,
        light,
        pitch=20,
        thin=1.0,
        thick=1.7,
        scale=scale,
        end=ends(500, 130, 190),
    )


if __name__ == "__main__":
    name = sys.argv[1]
    out = HERE / f"../artwork/field-{name}.png"
    {"cover": cover, "slide": slide}[name](
        int(sys.argv[2]) if len(sys.argv) > 2 else 2, out
    )
    check(out)
