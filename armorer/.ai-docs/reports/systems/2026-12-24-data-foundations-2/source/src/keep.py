# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Keeps renders in at most 256 colours; the colours of every area and of the lines stay exact: python3 keep.py <from> <to> <name>..."""

import sys
from pathlib import Path

import numpy as np
from PIL import Image

EXACT = 128
"""How many colours keep their value; the others serve the edges of the letters."""
LINE = 8
"""How many equal pixels in a row or a column make a line."""


def codes_of(image):
    raw = np.asarray(image.convert("RGB")).astype(np.uint32)
    return raw[..., 0] << 16 | raw[..., 1] << 8 | raw[..., 2]


def parts(codes):
    return np.stack([codes >> 16, codes >> 8 & 255, codes & 255], -1).astype(
        int
    )


def runs(codes, long):
    """The pixels of a stretch of at least so many equal ones, along each row."""
    out = np.zeros(codes.shape, bool)
    same = codes[:, 1:] == codes[:, :-1]
    ends = np.cumsum(np.pad(same, ((0, 0), (1, 0))).astype(np.int32), 1)
    starts = (
        ends[:, long - 1 :] - ends[:, : ends.shape[1] - long + 1] == long - 1
    )
    for step in range(long):
        out[:, step : step + starts.shape[1]] |= starts
    return out


def main_of(codes):
    """Every colour of an area of 3 by 3 pixels, then those with the most pixels in lines."""
    wide = runs(codes, 3) & runs(codes.T, 3).T
    area = wide.copy()
    area[1:-1] &= (
        wide[:-2]
        & wide[2:]
        & (codes[1:-1] == codes[:-2])
        & (codes[1:-1] == codes[2:])
    )
    area[[0, -1]] = False
    areas = np.unique(codes[area])
    line = runs(codes, LINE) | runs(codes.T, LINE).T
    lines, count = np.unique(codes[line], return_counts=True)
    rest = [c for c in lines[np.argsort(-count)] if c not in areas]
    return areas, np.array(
        [*areas, *rest][: max(EXACT, len(areas))], dtype=np.uint32
    )


def keep(name, source, folder):
    seen = Image.open(source / f"{name}.png").convert("RGB")
    codes = codes_of(seen)
    areas, main = main_of(codes)
    if len(main) > 200:
        seen.save(folder / f"{name}.png", optimize=True)
        print(f"{name}: {len(areas)} colours of areas: kept whole")
        return True
    rest = seen.quantize(256 - len(main), dither=Image.Dither.NONE).getpalette()
    palette = np.vstack([parts(main), np.array(rest).reshape(-1, 3)])[:256]
    each, where = np.unique(codes, return_inverse=True)
    near = np.concatenate(
        [
            np.argmin(((part[:, None] - palette[None]) ** 2).sum(2), 1)
            for part in np.array_split(parts(each), len(each) // 2000 + 1)
        ]
    )
    out = Image.fromarray(
        near[where.reshape(-1)].astype("uint8").reshape(codes.shape)
    )
    out.putpalette(palette.astype("uint8").flatten().tolist())
    out.save(folder / f"{name}.png", optimize=True)
    back = codes_of(Image.open(folder / f"{name}.png"))
    changed = int((back != codes)[np.isin(codes, main)].sum())
    print(
        f"{name}: {len(areas)} colours of areas and {len(main) - len(areas)} of lines, {changed} of their pixels changed; {(back != codes).mean():.2%} of all pixels moved, at the edges of letters"
    )
    return not changed


if __name__ == "__main__":
    source, folder = map(Path, sys.argv[1:3])
    done = [keep(name, source, folder) for name in sys.argv[3:]]
    sys.exit(not all(done))
