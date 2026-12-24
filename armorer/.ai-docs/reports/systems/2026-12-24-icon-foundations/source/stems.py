# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import glob, sys
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont
from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.pens.boundsPen import BoundsPen

STROKE = 1.5 / 16
root = sys.argv[1]
faces = [
    (
        "Inter",
        "InterVariable.woff2",
        [(w, o) for w in (400, 500, 600) for o in (16, 18, 24, 32)],
    ),
    ("JetBrains Mono", "JetBrainsMono[[]wght].ttf", [(400, None)]),
]


def flat(font, glyph):
    gs = font.getGlyphSet()
    pen = DecomposingRecordingPen(gs)
    gs[glyph].draw(pen)
    return [a for _, args in pen.value for a in args]


for name, file, spots in faces:
    path = glob.glob(f"{root}/{file}")[0]
    for w, o in spots:
        f = TTFont(path)
        if w:
            axes = {a.axisTag for a in f["fvar"].axes}
            loc = {"wght": w} | ({"opsz": o} if "opsz" in axes and o else {})
            f = instantiateVariableFont(f, loc)
        em = f["head"].unitsPerEm
        cap = f["OS/2"].sCapHeight / em
        glyph = f.getBestCmap()[ord("H")]
        mid = f["OS/2"].sCapHeight / 5
        pts = sorted({round(p[0]) for p in flat(f, glyph)})
        gs = f.getGlyphSet()
        bp = BoundsPen(gs)
        gs[glyph].draw(bp)
        real = bp.bounds[3] / em
        low = f.getBestCmap()[ord("n")]
        nx = sorted({round(p[0]) for p in flat(f, low) if abs(p[1]) < 2})
        hs, ns = (pts[1] - pts[0]) / em, (nx[1] - nx[0]) / em
        print(
            f"{name:15} wght {w} opsz {o}  cap {cap:.4f} drawn {real:.4f}  stem H {hs:.4f} n {ns:.4f} em  icon stroke over it: H {STROKE / hs:.3f} n {STROKE / ns:.3f}"
        )
