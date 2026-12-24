# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""New fields of lines in the matter of the owner's artwork.

A field is the level lines of phi(x, y) = y + bend(x, y): lines never cross, they
gather where phi is steep and open where it is flat. render() draws them on Void
Black, violet on the crests only; check() measures criterion 8 of the brief.
"""

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter

VIOLET = (0xB1, 0x84, 0xFF)
VOID = (0x03, 0x03, 0x06)
TO_LMS = np.array(
    [
        [0.4122214708, 0.5363325363, 0.0514459929],
        [0.2119034982, 0.6806995451, 0.1073969566],
        [0.0883024619, 0.2817188376, 0.6299787005],
    ]
)
TO_LAB = np.array(
    [
        [0.2104542553, 0.7936177850, -0.0040720468],
        [1.9779984951, -2.4285922050, 0.4505937099],
        [0.0259040371, 0.7827717662, -0.8086757660],
    ]
)


def oklab(rgb):
    c = np.asarray(rgb, float) / 255
    linear = np.where(c <= 0.04045, c / 12.92, ((c + 0.055) / 1.055) ** 2.4)
    return np.cbrt(linear @ TO_LMS.T) @ TO_LAB.T


def smooth(low, high, x):
    t = np.clip((x - low) / (high - low), 0, 1)
    return t * t * (3 - 2 * t)


def hill(x, y, cx, cy, rx, ry, turn=0.0):
    """A smooth hill of height 1 at (cx, cy); turn is in degrees."""
    a = np.radians(turn)
    u = (x - cx) * np.cos(a) + (y - cy) * np.sin(a)
    v = -(x - cx) * np.sin(a) + (y - cy) * np.cos(a)
    return np.exp(-((u / rx) ** 2) - (v / ry) ** 2)


def render(
    path,
    width,
    height,
    bend,
    light,
    pitch=20.0,
    thin=0.85,
    thick=2.6,
    scale=2,
    end=None,
):
    """bend(x, y) in px moves the lines; light(x, y, tight) from 0 to 1 lights them.

    x and y are in px of the final image; tight is how many times closer than the
    pitch the lines are there. thin and thick are half widths, unlit and lit.
    end(x, y, line) from 1 to 0 puts out each line, by its number, where it stops.
    """
    ys, xs = np.mgrid[0 : height * scale, 0 : width * scale] / scale
    phi = ys + bend(xs, ys)
    dy, dx = np.gradient(phi, 1 / scale)
    tight = np.hypot(dx, dy)
    lit = np.clip(light(xs, ys, tight), 0, 1)
    phase = phi / pitch
    away = np.abs(phase - np.round(phase)) * pitch / np.maximum(tight, 1e-3)
    if end is not None:
        alive = end(xs, ys, np.round(phase))
        lit = lit * alive
    half = thin + (thick - thin) * lit
    line = np.clip(half + 0.5 - away, 0, 1)
    value = line * (0.16 + 0.84 * lit)
    if end is not None:
        value = value * alive
    glow = gaussian_filter(line * lit**2, 9 * scale) * 0.55
    glow += gaussian_filter(line * lit**2, 30 * scale) * 0.35
    value = 1 - (1 - value) * (1 - np.clip(glow, 0, 0.6))
    value = value.reshape(height, scale, width, scale).mean((1, 3))
    void, violet = np.array(VOID, float), np.array(VIOLET, float)
    image = void + value[..., None] * (violet - void)
    Image.fromarray(np.round(image).astype(np.uint8)).save(path)


def check(path):
    lab = oklab(np.asarray(Image.open(path).convert("RGB")).reshape(-1, 3))
    violet = oklab(VIOLET)
    chroma = np.hypot(lab[:, 1], lab[:, 2])
    hue = np.degrees(np.arctan2(lab[:, 2], lab[:, 1]))
    target = np.degrees(np.arctan2(violet[2], violet[1]))
    off = np.abs((hue - target + 180) % 360 - 180)[chroma > 0.03]
    near = (np.sqrt(((lab - violet) ** 2).sum(1)) < 0.08).mean()
    print(
        path,
        f"hue: worst {off.max():.1f} of 10 degrees; near-full violet {near:.2%} of 1%",
        "PASS" if off.max() <= 10 and near < 0.01 else "FAIL",
    )
