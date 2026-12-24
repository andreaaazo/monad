# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The new field of route A: every line is level, until one place lifts them."""

import sys

import numpy as np

sys.path.insert(0, "../kit")
from field import check, hill, render, smooth  # noqa: E402


def wide(x, y):
    lift = 420 * hill(x, y, 1330, 1010, 420, 400, -12)
    lift += 190 * hill(x, y, 1690, 700, 260, 200, 26)
    lift -= 130 * hill(x, y, 1230, 420, 420, 130, -10)
    return (
        lift
        + 110 * hill(x, y, 1780, 250, 300, 130, 14)
        - 60 * hill(x, y, 520, 980, 420, 160, 8)
    )


def wide_light(x, y, tight):
    crest = 0.92 * smooth(1.55, 2.9, tight) * smooth(900, 1420, x)
    fold = 0.75 * smooth(1.25, 1.7, tight) * hill(x, y, 1720, 330, 260, 160, 14)
    return 0.1 + crest + fold


def phone(x, y):
    lift = 400 * hill(x, y, 400, 1520, 290, 400, -12)
    lift += 190 * hill(x, y, 690, 1210, 210, 190, 26)
    lift -= 120 * hill(x, y, 300, 930, 350, 130, -10)
    return lift + 100 * hill(x, y, 640, 700, 260, 120, 14)


def phone_light(x, y, tight):
    crest = 0.92 * smooth(1.55, 2.8, tight) * smooth(20, 420, x)
    return (
        0.1
        + crest
        + 0.7 * smooth(1.2, 1.6, tight) * hill(x, y, 620, 790, 220, 140, 14)
    )


render("out/field-wide.png", 2048, 1152, wide, wide_light, pitch=21)
render("out/field-phone.png", 780, 1688, phone, phone_light, pitch=21)
check("out/field-wide.png")
check("out/field-phone.png")
