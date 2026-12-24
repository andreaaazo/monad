# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json, sys
import numpy as np
from PIL import Image

LIMIT = 0.5
cells = json.load(open("out/pixels.json"))
failed = 0
for browser, scale in (("", 1), ("", 2), ("ff-", 1), ("ff-", 2)):
    path = f"out/{browser}pixels-{scale}.png"
    a = 1 - np.asarray(Image.open(path).convert("L")).astype(float) / 255
    print(
        f"{'Firefox' if browser else 'Chromium'}, scale {scale}: worst of four positions, in px of the page"
    )
    worst = {}
    for c in cells:
        part = a[
            round(c["y"] * scale) : round((c["y"] + 78) * scale),
            round(c["x"] * scale) : round((c["x"] + 108) * scale),
        ]
        cols = np.where((part > 0.04).any(0))[0]
        runs = np.split(cols, np.where(np.diff(cols) > 3 * scale)[0] + 1)
        middle = []
        for run in runs[:2]:
            full = part[:, run[0] : run[-1] + 1].max(1)
            rows, peak = np.where(full > 0.04)[0], full.max()
            top = rows[0] + 1 - full[rows[0]] / peak
            foot = rows[-1] + full[rows[-1]] / peak
            middle.append((top + foot) / 2 / scale)
        off = middle[0] - middle[1]
        key = c["place"], c["size"]
        worst[key] = max(worst.get(key, 0), off, key=abs)
    for place in dict.fromkeys(c["place"] for c in cells):
        got = [worst[place, s] for s in (16, 18, 36)]
        bad = any(abs(v) > LIMIT for v in got)
        wrong = place.startswith("FAULT")
        failed += bad and not wrong
        says = "over 0.5" if bad else "ok"
        print(f"  {place:34}", "  ".join(f"{v:+.2f}" for v in got), says)
print(f"{failed} places over {LIMIT} px, the seeded faults apart")
