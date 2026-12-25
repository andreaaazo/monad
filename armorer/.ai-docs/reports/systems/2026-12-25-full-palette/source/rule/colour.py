# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""OKLCH to the bytes of sRGB, APCA contrast, the simulated kinds of colour vision and the OKLab distance, on arrays.

The conversion is that of CSS Color 4 and the contrast that of the published document, as in internal/oklch and
internal/contrast: check() holds both to the Go of the project. The matrices are those of Machado, Oliveira and
Fernandes, 2009, at severity 1.0, applied to linear sRGB.
"""

import json
import pathlib
import sys

import numpy as np

HERE = pathlib.Path(__file__).parent
sys.path.insert(0, str(HERE.parent))

LMS = np.array(
    [
        [1, 0.3963377773761749, 0.2158037573099136],
        [1, -0.1055613458156586, -0.0638541728258133],
        [1, -0.0894841775298119, -1.2914855480194092],
    ]
)
XYZ = np.array(
    [
        [1.2268798758459243, -0.5578149944602171, 0.2813910456659647],
        [-0.0405757452148008, 1.1122868032803170, -0.0717110580655164],
        [-0.0763729366746601, -0.4214933324022432, 1.5869240198367816],
    ]
)
RGB = np.array(
    [
        [12831 / 3959, -329 / 214, -1974 / 3959],
        [-851781 / 878810, 1648619 / 878810, 36519 / 878810],
        [705 / 12673, -2585 / 12673, 705 / 667],
    ]
)
TO_LMS = np.linalg.inv(RGB @ XYZ)
TO_LAB = np.linalg.inv(LMS)
KINDS = {
    "typical": np.eye(3),
    "deuteranopia": np.array(
        [
            [0.367322, 0.860646, -0.227968],
            [0.280085, 0.672501, 0.047413],
            [-0.011820, 0.042940, 0.968881],
        ]
    ),
    "protanopia": np.array(
        [
            [0.152286, 1.052583, -0.204868],
            [0.114503, 0.786281, 0.099216],
            [-0.003882, -0.048116, 1.051998],
        ]
    ),
    "tritanopia": np.array(
        [
            [1.255528, -0.076749, -0.178779],
            [-0.078411, 0.930809, 0.147602],
            [0.004733, 0.691367, 0.303900],
        ]
    ),
    "no colour": np.array([[0.2126, 0.7152, 0.0722]] * 3),
}


def linear(lch):
    light, chroma, hue = np.moveaxis(np.asarray(lch, float), -1, 0)
    turn = np.radians(hue)
    lab = np.stack([light, chroma * np.cos(turn), chroma * np.sin(turn)], -1)
    return ((lab @ LMS.T) ** 3) @ XYZ.T @ RGB.T


def inside(lch):
    v = linear(lch)
    return ((v >= -1e-9) & (v <= 1 + 1e-9)).all(-1)


def shown(lch):
    v = np.clip(linear(lch), 0, 1)
    v = np.where(v <= 0.0031308, 12.92 * v, 1.055 * v ** (1 / 2.4) - 0.055)
    return np.floor(v * 255 + 0.5).astype(int)


def hexed(lch):
    return ["#%02X%02X%02X" % tuple(c) for c in np.atleast_2d(shown(lch))]


def bytes_of(text):
    return np.array([int(text[i : i + 2], 16) for i in (1, 3, 5)])


def opened(rgb):
    v = np.asarray(rgb) / 255
    return np.where(v <= 0.04045, v / 12.92, ((v + 0.055) / 1.055) ** 2.4)


def lab(rgb, kind="typical"):
    v = np.clip(opened(rgb) @ KINDS[kind].T, 0, 1)
    return np.cbrt(v @ TO_LMS.T) @ TO_LAB.T


def luminance(rgb):
    y = (np.asarray(rgb) / 255) ** 2.4 @ np.array(
        [0.2126729, 0.7151522, 0.0721750]
    )
    return np.where(y < 0.022, y + np.maximum(0.022 - y, 0) ** 1.414, y)


def contrast(shape, ground):
    over, under = luminance(shape), luminance(ground)
    dark = under**0.56 - over**0.57
    light = under**0.65 - over**0.62
    d = np.where(over > under, light, dark) * 1.14
    return np.where(np.abs(d) < 0.1, 0, (d - np.copysign(0.027, d)) * 100)


def most(light, hue):
    low, high = (
        np.zeros(np.broadcast(light, hue).shape),
        np.full(np.broadcast(light, hue).shape, 0.5),
    )
    for _ in range(40):
        middle = (low + high) / 2
        good = inside(np.stack(np.broadcast_arrays(light, middle, hue), -1))
        low, high = np.where(good, middle, low), np.where(good, high, middle)
    return low


def check():
    from probe import probe

    rows = {
        f"{h}.{s}": (s / 100, 0.04 + 0.01 * (h % 3), h)
        for h in (27, 80, 150, 199, 240, 274, 299, 345)
        for s in (30, 45, 60, 75, 84)
    }
    said = probe(rows, [[a, b] for a in rows for b in rows])
    mine = {k: shown(v) for k, v in rows.items() if inside(v)}
    assert set(said["outside"]) == set(rows) - set(mine), "gamut"
    assert all(
        said["hex"][k] == "#%02X%02X%02X" % tuple(v) for k, v in mine.items()
    ), "bytes"
    worst = max(
        abs(p["lc"] - contrast(mine[p["shape"]], mine[p["ground"]]))
        for p in said["pairs"]
        if p["shape"] in mine and p["ground"] in mine
    )
    assert worst < 1e-9, worst
    print(
        f"held to the Go of the project: {len(mine)} colours, {len(said['pairs'])} pairs, worst gap {worst:.1e}"
    )


if __name__ == "__main__":
    check()
