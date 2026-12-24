# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen

J = os.environ["WORK"] + "/"
C = "search settings close check chevron-down arrow-right download copy trash info warning file external calendar code lock".split()
N = "search settings close check keyboard_arrow_down arrow_forward download content_copy delete info warning description open_in_new calendar_today code lock".split()
cp = dict(l.split() for l in open(J + "material/codepoints"))
style, opsz, out = sys.argv[1], float(sys.argv[2]), sys.argv[3]
f = TTFont(J + f"material/{style}.ttf")
f = instancer.instantiateVariableFont(
    f,
    {
        "FILL": 0,
        "GRAD": 0,
        "opsz": opsz,
        "wght": float(sys.argv[4]) if len(sys.argv) > 4 else 400,
    },
)
cm = f.getBestCmap()
gs = f.getGlyphSet()
upm = f["head"].unitsPerEm
d = J + "norm/" + out
os.makedirs(d, exist_ok=True)
top = f["head"].unitsPerEm
for c, n in zip(C, N):
    p = SVGPathPen(gs)
    gs[cm[int(cp[n], 16)]].draw(TransformPen(p, (1, 0, 0, -1, 0, top)))
    open(f"{d}/{c}.svg", "w").write(
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {upm} {upm}" fill="#000"><path d="{p.getCommands()}"/></svg>'
    )
print(out, upm, top, f["hhea"].descent, len(cp))
