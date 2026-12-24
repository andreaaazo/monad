# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import io, json, sys
from itertools import combinations
import numpy as np
import resvg_py
from PIL import Image
from scipy.ndimage import gaussian_filter

LIMIT = 0.75


def draw(body, px, soft=0):
    svg = f'<svg xmlns="http://www.w3.org/2000/svg" width="{px}" height="{px}" viewBox="0 0 16 16" fill="none" color="#000"><rect width="16" height="16" fill="#fff"/>{body}</svg>'
    im = Image.open(io.BytesIO(bytes(resvg_py.svg_to_bytes(svg_string=svg))))
    return gaussian_filter(
        np.pad(1 - np.asarray(im.convert("L")) / 255, 4), soft
    )


def extent(body):
    a = draw(body, 320)[4:-4, 4:-4] > 0.5
    y, x = np.where(a.any(1))[0], np.where(a.any(0))[0]
    return [round(v / 20, 2) for v in (x[0], y[0], x[-1] + 1, y[-1] + 1)]


for path in sys.argv[1:] if __name__ == "__main__" else []:
    data = json.load(open(path))
    versions = data if "error" not in data else {"signs": data}
    for name, signs in versions.items():
        worst = {}
        for px in (16, 18, 20):
            d = {k: draw(v, px) for k, v in signs.items()}
            for a, b in combinations(signs, 2):
                r = float(np.corrcoef(d[a].ravel(), d[b].ravel())[0, 1])
                worst[a, b] = max(worst.get((a, b), -1), r)
        order = sorted(worst.items(), key=lambda x: -x[1])
        ink = {
            k: round(float(draw(v, 320).sum() / 320**2), 3)
            for k, v in signs.items()
        }
        box = {k: extent(v) for k, v in signs.items()}
        print(
            "OK  " if order[0][1] <= LIMIT else "FAIL",
            name,
            " ".join(f"{a}/{b} {v:.2f}" for (a, b), v in order[:3]),
        )
        if len(versions) == 1:
            print("  ink, share of the square:", ink)
            print("  drawn from x, y to x, y on 16:", box)
