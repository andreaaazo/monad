# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import numpy as np
from PIL import Image

a = 1 - np.asarray(Image.open("out/grow.png").convert("L")).astype(float) / 255


def edges(k):
    full = k.max(1)
    rows = np.where(full > 0.04)[0]
    peak = full.max()
    return rows[0] + 1 - full[rows[0]] / peak + rows[-1] + full[rows[-1]] / peak


row = {}
for c in json.load(open("out/grow.json")):
    k = a[c["y"] : c["y"] + 88, c["x"] : c["x"] + 84]
    cols = np.where((k > 0.04).any(0))[0]
    icon, letter = np.split(cols, np.where(np.diff(cols) > 4)[0] + 1)[:2]
    row.setdefault((c["face"], c["shift"]), []).append(
        (
            c["way"],
            (
                edges(k[:, icon[0] : icon[-1] + 1])
                - edges(k[:, letter[0] : letter[-1] + 1])
            )
            / 2,
        )
    )
for key, v in row.items():
    print(*key, " ".join(f"{s}:{o:+.2f}" for s, o in v))
    print("   beyond 0.5 px at:", [s for s, o in v if abs(o) > 0.5])
