# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import sys

import numpy as np
from PIL import Image

sys.path.insert(0, "../kit")
from field import VOID, check, hill, render, smooth


def step(t):
    return 0.5 + 0.5 * np.tanh(t)


def front(y, start, ledges):
    x = np.full_like(y, start)
    for at, reach, soft in ledges:
        x -= reach * step((y - at) / soft)
    return x


def shade(path, mask):
    image = np.asarray(Image.open(path).convert("RGB"), float)
    ys, xs = np.mgrid[0 : image.shape[0], 0 : image.shape[1]]
    void = np.array(VOID, float)
    out = void + (image - void) * np.clip(mask(xs, ys), 0, 1)[..., None]
    Image.fromarray(np.round(out).astype(np.uint8)).save(path)


WIDE = [
    (120, 180, 64),
    (405, 420, 112),
    (690, 90, 44),
    (905, 300, 78),
    (1150, 230, 64),
]


def wide_front(y):
    return front(y, 1840.0, WIDE)


def wide_bend(x, y):
    d = x - wide_front(y)
    rise = 170 + 120 * hill(x, y, 1500, 420, 900, 330)
    swell = 34 * np.sin(x / 330 + y / 500 + 0.6) + 18 * np.sin(
        x / 190 - y / 240
    )
    low = 170 * hill(x, y, 330, 900, 420, 230, -14)
    return rise * step(d / 150) + swell * (1 - 0.7 * step(d / 220)) - low


def reach(d, before, after):
    return np.exp(
        -((np.minimum(d, 0) / before) ** 2) - (np.maximum(d, 0) / after) ** 2
    )


def wide_light(x, y, tight):
    d = x - wide_front(y)
    main = 0.52 + 0.48 * np.exp(-(((y - 430) / 190) ** 2))
    crest = reach(d, 360, 150) * smooth(1.3, 3.2, tight)
    slope = reach(d, 760, 190) * smooth(0.95, 2.1, tight)
    floor = 0.34 * hill(x, y, 300, 1090, 640, 210, -8) * smooth(0.9, 1.7, tight)
    return 0.05 + 0.34 * slope + 0.82 * main * crest + floor


def wide_mask(x, y):
    d = x - wide_front(np.asarray(y, float))
    corner = 1 - 0.92 * np.exp(-((x / 1050) ** 2) - ((y / 500) ** 2))
    return corner * (1 - 0.98 * smooth(50, 400, d))


PHONE = [
    (330, 100, 50),
    (600, 240, 100),
    (860, 50, 40),
    (1060, 170, 74),
    (1310, 110, 56),
]


def phone_front(y):
    return front(y, 720.0, PHONE)


def phone_bend(x, y):
    d = x - phone_front(y)
    rise = 190 + 130 * hill(x, y, 520, 600, 420, 260)
    swell = 22 * np.sin(x / 190 + y / 420) + 12 * np.sin(x / 110 - y / 250)
    low = 190 * hill(x, y, 90, 1330, 250, 210, -12)
    return rise * step(d / 105) + swell * (1 - 0.7 * step(d / 150)) - low


def phone_light(x, y, tight):
    d = x - phone_front(y)
    main = 0.5 + 0.5 * np.exp(-(((y - 610) / 200) ** 2))
    crest = reach(d, 230, 100) * smooth(1.3, 3.0, tight)
    slope = reach(d, 420, 130) * smooth(0.95, 2.2, tight)
    floor = 0.3 * hill(x, y, 60, 1540, 330, 200, -8) * smooth(0.9, 1.7, tight)
    return 0.05 + 0.34 * slope + 0.82 * main * crest + floor


def phone_mask(x, y):
    d = x - phone_front(np.asarray(y, float))
    top = 0.06 + 0.94 * smooth(60, 620, y + 0.25 * x)
    return top * (1 - 0.98 * smooth(40, 330, d))


if __name__ == "__main__":
    render(
        "out/field-wide.png",
        2048,
        1152,
        wide_bend,
        wide_light,
        pitch=24.0,
        thick=2.5,
    )
    shade("out/field-wide.png", wide_mask)
    check("out/field-wide.png")
    render(
        "out/field-phone.png",
        780,
        1688,
        phone_bend,
        phone_light,
        pitch=22.0,
        thick=2.5,
    )
    shade("out/field-phone.png", phone_mask)
    check("out/field-phone.png")
