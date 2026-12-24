# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import numpy as np
from PIL import Image


def edges(ink):
    row = ink.max(axis=1)
    at = np.where(row > 0.02)[0]
    return (at[0] + 1 - row[at[0]] + at[-1] + row[at[-1]]) / 2


print("Middle of the octagon less the middle of H, px, scale 1, four positions")
for how in ("inline", "center", "baseline"):
    ink = 1 - np.asarray(Image.open(f"out/line-{how}.png").convert("L")) / 255
    y, found = 8.0, []
    for size in (16, 18, 36):
        for move in (0, 0.25, 0.5, 0.75):
            y += move
            top = round(y)
            box = ink[top : top + 64]
            y += 64
            word = box[:, 12 + size : 16 + 2 * size]
            found.append(edges(box[:, 8 : 8 + size]) - edges(word))
    for k, size in enumerate((16, 18, 36)):
        print(
            f"  {how:8} {size}: ",
            " ".join(f"{v:+.2f}" for v in found[4 * k : 4 * k + 4]),
        )

grey = np.asarray(Image.open("out/marks.png").convert("L")).astype(int)
ground, ink = grey[1, 1], grey.min()


def runs(filled):
    at = np.where(filled)[0]
    cut = np.split(at, np.where(np.diff(at) != 1)[0] + 1)
    return [(int(c[0]), int(c[-1]) + 1) for c in cut]


print("Ink down the middle of each sign, % of the darkest, scale 1")
for (y0, y1), size in zip(runs((grey < ground - 50).any(axis=1)), (16, 18)):
    rows = grey[y0:y1]
    names = ("warning, signed", "info, signed", "warning, 1.5", "info, 1.5")
    for (x0, x1), name in zip(runs((rows < ground - 50).any(axis=0)), names):
        mid = (x0 + x1) // 2
        down = rows[:, mid - 1 : mid + 1].min(axis=1)
        print(
            f"  {size} {name:16}",
            " ".join(
                f"{round(100 * (ground - v) / (ground - ink)):3}" for v in down
            ),
        )
marks = Image.open("out/marks.png").convert("RGB")
marks.resize((marks.width * 6, marks.height * 6), Image.NEAREST).save(
    "out/marks-6x.png"
)
