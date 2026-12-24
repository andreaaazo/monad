# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import io, os, sys
from itertools import combinations
import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter
import resvg_py

OCT = '<path d="M6.9 2.5h6.2l4.4 4.4v6.2l-4.4 4.4H6.9L2.5 13.1V6.9z"/>'
TRI = '<path d="M10 2.8l7.6 13.7H2.4z"/>'
CIR = '<circle cx="10" cy="10" r="7.6"/>'
SQU = '<rect x="2.6" y="2.6" width="14.8" height="14.8" rx="1"/>'
BANG = '<path d="M10 5.8v5M10 12.6v1.7"/>'
LOW = '<path d="M10 7.5v4M10 12.8v1.7"/>'
CROSS = '<path d="M7.2 7.2l5.6 5.6M12.8 7.2l-5.6 5.6"/>'
TICK = '<path d="M6.6 10.2l2.3 2.3 4.6-4.8"/>'
EYE = '<path d="M10 9v5.2M10 5.7v1.7"/>'
DIA = '<path d="M10 1.8l8.2 8.2-8.2 8.2L1.8 10z"/>'
SOLID = '<path fill="#000" d="M6.9 2.5h6.2l4.4 4.4v6.2l-4.4 4.4H6.9L2.5 13.1V6.9z"/>'
CUT = '<path stroke="#fff" d="M10 5.8v5M10 12.6v1.7"/>'
SETS = {
    "common, error with !": (OCT + BANG, TRI + LOW, CIR + TICK, CIR + EYE),
    "common, error with x": (OCT + CROSS, TRI + LOW, CIR + TICK, CIR + EYE),
    "information in a square": (OCT + BANG, TRI + LOW, CIR + TICK, SQU + EYE),
    "error in a diamond": (DIA + BANG, TRI + LOW, CIR + TICK, SQU + EYE),
    "error in a solid octagon": (SOLID + CUT, TRI + LOW, CIR + TICK, SQU + EYE),
}
NAMES = ("error", "warning", "success", "information")


def draw(shape, px):
    svg = f'<svg xmlns="http://www.w3.org/2000/svg" width="{px}" height="{px}" viewBox="0 0 20 20" fill="none" stroke="#000" stroke-width="{1.69 * 20 / px:.3f}"><rect width="20" height="20" fill="#fff" stroke="none"/>{shape}</svg>'
    im = Image.open(io.BytesIO(bytes(resvg_py.svg_to_bytes(svg_string=svg))))
    return 1 - np.asarray(im.convert("L")) / 255


def alike(a, b, soft):
    a, b = (gaussian_filter(np.pad(x, 4), soft).ravel() for x in (a, b))
    return float(np.corrcoef(a, b)[0, 1])


for px in (16, 18, 20):
    for name, shapes in SETS.items():
        d = [draw(s, px) for s in shapes]
        r = {
            f"{NAMES[i]}/{NAMES[j]}": alike(d[i], d[j], 0)
            for i, j in combinations(range(4), 2)
        }
        print(
            px,
            name,
            *(
                f"{k} {v:.2f}"
                for k, v in sorted(r.items(), key=lambda x: -x[1])
            ),
            sep="  ",
        )
rows = [
    np.concatenate([np.pad(draw(s, 18), ((4, 2), (2, 6))) for s in shapes], 1)
    for shapes in SETS.values()
]
sheet = np.concatenate(rows, 0)
pair = np.concatenate([sheet, gaussian_filter(sheet, 1)], 1)
Image.fromarray((242 - pair * 220).astype("uint8")).resize(
    (pair.shape[1] * 6, pair.shape[0] * 6), Image.Resampling.NEAREST
).save(sys.argv[1])
