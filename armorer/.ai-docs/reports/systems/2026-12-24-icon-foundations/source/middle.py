# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json, sys
import numpy as np
from PIL import Image

prefix = sys.argv[1] if len(sys.argv) > 1 else ""
scales = (1,) if prefix else (1, 1.25, 1.5, 2)
cells = json.load(open("out/middle.json"))
image = {
    s: 1
    - np.asarray(Image.open(f"out/{prefix}middle-{s}.png").convert("L")).astype(
        float
    )
    / 255
    for s in scales
}


def edges(a, scale):
    full = a.max(1)
    rows = np.where(full > 0.04)[0]
    peak = full.max()
    return (rows[0] + 1 - full[rows[0]] / peak) / scale, (
        rows[-1] + full[rows[-1]] / peak
    ) / scale


got = {}
for c in cells:
    for s in scales:
        a = image[s][
            round(c["y"] * s) : round((c["y"] + 78) * s),
            round(c["x"] * s) : round((c["x"] + 108) * s),
        ]
        cols = np.where((a > 0.04).any(0))[0]
        icon, letter = np.split(cols, np.where(np.diff(cols) > 3 * s)[0] + 1)[
            :2
        ]
        i, h = (edges(a[:, k[0] : k[-1] + 1], s) for k in (icon, letter))
        got[c["way"], c["face"], s, c["shift"]] = (sum(i) - sum(h)) / 2
for way in dict.fromkeys(c["way"] for c in cells):
    print(way)
    for face in dict.fromkeys(c["face"] for c in cells):
        print(
            f"  {face:26}",
            " | ".join(
                f"{s}: "
                + " ".join(
                    f"{got[way, face, s, k]:+.2f}" for k in (0, 0.25, 0.5, 0.75)
                )
                for s in scales
            ),
        )
