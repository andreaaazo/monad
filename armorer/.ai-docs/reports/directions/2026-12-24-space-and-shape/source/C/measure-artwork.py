# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import sys
import numpy as np
from PIL import Image

for path in sys.argv[1:]:
    light = (
        np.asarray(Image.open(path).convert("RGB")).astype(float).max(axis=2)
    )
    pairs = []
    for x in range(100, light.shape[1] - 100, 24):
        column = np.convolve(
            light[:, x - 1 : x + 2].mean(axis=1), np.ones(3) / 3, "same"
        )
        tops = [
            y
            for y in range(4, len(column) - 4)
            if column[y] == column[y - 4 : y + 5].max()
            and column[y] - column[y - 4 : y + 5].min() > 8
        ]
        lines = [y for i, y in enumerate(tops) if i == 0 or y - tops[i - 1] > 2]
        pairs += [
            (b - a, (column[a] + column[b]) / 2)
            for a, b in zip(lines, lines[1:])
            if b - a < 80
        ]
    gap, glow = np.array(pairs).T
    order = np.argsort(glow)
    fifth = len(order) // 5
    print(
        path.split("/")[-1],
        "intervals",
        len(gap),
        "percentiles 5 50 95:",
        np.percentile(gap, [5, 50, 95]).round(1),
    )
    for name, part in (
        ("darkest fifth", order[:fifth]),
        ("brightest fifth", order[-fifth:]),
    ):
        print(
            "  ",
            name,
            "median interval",
            np.median(gap[part]).round(1),
            "light",
            glow[part].mean().round(0),
        )
    print(
        "   rank correlation",
        np.corrcoef(np.argsort(np.argsort(gap)), np.argsort(np.argsort(glow)))[
            0, 1
        ].round(2),
    )
