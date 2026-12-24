# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Keeps renders in at most 256 colours, their main colours exact: python3 keep.py <folder> <name>..."""

import sys
from pathlib import Path

import numpy as np
from PIL import Image

HERE = Path(__file__).parent / "out"
EXACT = 24
"""How many of the most used colours keep their value to the last digit."""
NODE = (177, 132, 255)
"""The violet of the node, as rendered: a small mark, whose colour a palette would lose."""
NEAR = 60
"""How far from it a pixel still belongs to the node, once a render is made smaller."""


def keep(name, folder):
    seen = Image.open(HERE / f"{name}.png").convert("RGB")
    pixels = np.asarray(seen).reshape(-1, 3)
    colours, where, count = np.unique(
        pixels, axis=0, return_inverse=True, return_counts=True
    )
    main = colours[np.argsort(-count)[:EXACT]]
    far = np.sqrt(((colours.astype(int) - NODE) ** 2).sum(1))
    order = np.argsort(-count)
    node = colours[order[far[order] < NEAR][:8]]
    main = np.vstack([main, node])
    rest = seen.quantize(256 - len(main), dither=Image.Dither.NONE).getpalette()
    palette = np.vstack([main, np.array(rest).reshape(-1, 3)])[:256]
    near = np.concatenate(
        [
            np.argmin(
                ((part[:, None].astype(int) - palette[None]) ** 2).sum(2), 1
            )
            for part in np.array_split(colours, len(colours) // 2000 + 1)
        ]
    )
    out = Image.fromarray(
        near[where.reshape(-1)].astype("uint8").reshape(seen.size[::-1])
    )
    out.putpalette(palette.astype("uint8").flatten().tolist())
    out.save(folder / f"{name}.png", optimize=True)
    back = np.asarray(Image.open(folder / f"{name}.png").convert("RGB"))
    off = np.abs(back.reshape(-1, 3).astype(int) - pixels).max()
    exact = all(
        (back.reshape(-1, 3)[(pixels == one).all(1)] == one).all()
        for one in (*main[:8], *node[:1])
    )
    print(
        f"{name}: {len(colours)} colours, the main ones and the node {'exact' if exact else 'CHANGED'}, the worst off by {off}"
    )
    return exact


if __name__ == "__main__":
    folder = Path(sys.argv[1])
    done = [keep(name, folder) for name in sys.argv[2:]]
    sys.exit(not all(done))
