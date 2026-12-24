# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import io, os, sys
import numpy as np
from PIL import Image
import resvg_py

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from candidates import SETS, WANT

for title, k, f, px in SETS:
    r = {}
    for c, names in WANT.items():
        svg = (
            f(names[k])
            .replace("currentColor", "#000")
            .replace("currentcolor", "#000")
            .replace(
                "<svg ",
                '<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" ',
                1,
            )
        )
        im = Image.open(
            io.BytesIO(bytes(resvg_py.svg_to_bytes(svg_string=svg)))
        )
        a = np.asarray(im.convert("RGBA"))[..., 3] > 127
        y, x = np.nonzero(a)
        r[c] = (
            (x.max() - x.min() + 1) * px / 1024,
            (y.max() - y.min() + 1) * px / 1024,
        )
    big = {c: max(v) for c, v in r.items()}
    body = [
        big[c]
        for c in ("copy", "retry", "delete", "external", "download", "search")
    ]
    print(
        title,
        " ".join(f"{c} {v:.1f}" for c, v in big.items()),
        f"| six bodies {min(body):.1f} to {max(body):.1f}, ratio {max(body) / min(body):.2f}",
    )
