# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, glob, json, re, numpy as np

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from measure import ras, crisp
from norm import norm
from names import M, S
from native import V
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen

J = os.environ["WORK"] + "/"
import resvg_py, io
from PIL import Image


def text(fn, loc, px, dpr, word="Precision before spectacle"):
    f = TTFont(J + "fonts/" + fn)
    f = instancer.instantiateVariableFont(f, loc)
    g = f.getGlyphSet()
    cm = f.getBestCmap()
    u = f["head"].unitsPerEm
    k = px * dpr / u
    x = 4.0
    d = []
    for ch in word:
        n = cm[ord(ch)]
        p = SVGPathPen(g)
        g[n].draw(TransformPen(p, (k, 0, 0, -k, x, round(px * dpr * 1.1))))
        d.append(p.getCommands())
        x += g[n].width * k
    W, H = int(x) + 8, round(px * dpr * 1.6)
    b = bytes(
        resvg_py.svg_to_bytes(
            svg_string=f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}"><path d="{" ".join(d)}"/></svg>'
        )
    )
    a = np.asarray(Image.open(io.BytesIO(b)).convert("RGBA"))[..., 3] / 255.0
    return round(float((4 * a * (1 - a)).sum() / a.sum()), 3)


o = {
    "text": {
        f"Inter {w} @{s}": {
            d: text("Inter.ttf", {"opsz": z, "wght": w}, s, d) for d in (1, 2)
        }
        for s, w, z in ((18, 400, 18), (16, 500, 16))
    }
}
o["native"] = {}
for k in (
    "fluent-16",
    "fluent-20",
    "fluent-24",
    "carbon-16",
    "octicons-16",
    "octicons-24",
):
    p, s = V[k]
    z = int(k.split("-")[1])
    fs = [p % n for n in M[s].split() if os.path.exists(p % n)]
    o["native"][k] = {
        "n": len(fs),
        1: round(float(np.mean([crisp(norm(s, q), z)[0] for q in fs])), 3),
        2: round(float(np.mean([crisp(norm(s, q), 2 * z)[0] for q in fs])), 3),
    }
o["paint"] = {}
for s, f in S.items():
    g = (
        sorted(glob.glob(f.replace("%s", "*")))
        if s != "remix"
        else sorted(glob.glob(J + "pkg/remixicon/package/icons/*/*-line.svg"))
    )
    t = [open(q).read() for q in g[:600]]
    o["paint"][s] = {
        "files": len(t),
        "currentColor": sum("currentcolor" in x.lower() for x in t),
        "context/var": sum("var(--" in x or "context-" in x for x in t),
        "fixed hex": sum(
            bool(re.search(r'(fill|stroke)[=:]\s*"?#', x)) for x in t
        ),
        "no paint": sum(
            not re.search(
                r'(fill|stroke)(=|:)\s*"?(#|currentcolor|var|context)',
                x.lower(),
            )
            for x in t
        ),
    }
json.dump(o, open(J + "out/reference.json", "w"), indent=1)
for k, v in o.items():
    print(k)
    [print("  ", a, b) for a, b in v.items()]
