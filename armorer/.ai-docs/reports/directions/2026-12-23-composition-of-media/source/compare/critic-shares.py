# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
from PIL import Image
import numpy as np


def g(p):
    return np.asarray(Image.open(p).convert("L")).astype(float)


for r in "ABC":
    a = g(f"{r}/out/cover.png")
    print(
        r,
        "cover share L>100",
        (a > 100).mean().round(3),
        "near void",
        (a < 12).mean().round(3),
    )
    a = g(f"{r}/out/page.png")
    print(
        r,
        "page share dark<140",
        (a < 140).mean().round(3),
        "mean ink",
        ((255 - a) / 255).mean().round(3),
    )
    a = g(f"{r}/out/slide-2-dark.png")
    print(r, "dark slide share light", (a > 150).mean().round(3))
    for f in ("brand", "slide-1"):
        a = g(f"{r}/out/{f}.png")
        print(r, f, "near-void", (a < 14).mean().round(3))
