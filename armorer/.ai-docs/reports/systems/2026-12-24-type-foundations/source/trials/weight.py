# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import sys
from pathlib import Path

from fontTools.pens.areaPen import AreaPen
from fontTools.pens.basePen import BasePen
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

FONTS, SUBSTITUTES = (Path(each) for each in sys.argv[1:3])
TEXT = "thequickbrownfoxjumpsoverthelazydog"


class Edges(BasePen):
    def __init__(self, glyphs):
        super().__init__(glyphs)
        self.lines = []

    def _moveTo(self, point):
        self.at = self.start = point

    def _lineTo(self, point):
        self.lines.append((self.at, point))
        self.at = point

    def _curveToOne(self, one, two, end):
        start = self.at
        for i in range(1, 17):
            t = i / 16
            self._lineTo(
                tuple(
                    (1 - t) ** 3 * start[k]
                    + 3 * (1 - t) ** 2 * t * one[k]
                    + 3 * (1 - t) * t * t * two[k]
                    + t**3 * end[k]
                    for k in (0, 1)
                )
            )

    def _closePath(self):
        self._lineTo(self.start)


def stem(font):
    glyphs, name = font.getGlyphSet(), font.getBestCmap()[ord("l")]
    pen = Edges(glyphs)
    glyphs[name].draw(pen)
    y = font["OS/2"].sxHeight / 2 + 0.3
    crossed = sorted(
        a[0] + (y - a[1]) * (b[0] - a[0]) / (b[1] - a[1])
        for a, b in pen.lines
        if (a[1] - y) * (b[1] - y) < 0
    )
    return (crossed[1] - crossed[0]) / font["head"].unitsPerEm


def ink(font):
    glyphs, names = font.getGlyphSet(), font.getBestCmap()
    area = width = 0
    for letter in TEXT:
        pen = AreaPen(glyphs)
        glyphs[names[ord(letter)]].draw(pen)
        area += abs(pen.value)
        width += glyphs[names[ord(letter)]].width
    return area / (width * font["OS/2"].sxHeight)


def of(name, **axes):
    font = TTFont(FONTS / name)
    return instantiateVariableFont(font, axes) if axes else font


faces = {
    "Barlow 400": of("Barlow-Regular.woff2"),
    "Inter 400": of("InterVariable.woff2", wght=400, opsz=18),
    "Literata 400": of("Literata.woff2", wght=400, opsz=24),
    "JetBrains Mono 400": of("JetBrainsMono.ttf", wght=400),
    "Liberation Sans 400": TTFont(SUBSTITUTES / "LiberationSans-Regular.ttf"),
}
rows = {
    name: (
        font["OS/2"].sxHeight / font["head"].unitsPerEm,
        stem(font),
        ink(font),
    )
    for name, font in faces.items()
}
print("face | height of the x, em | stem, em | ink | each over Barlow 400")
for name, row in rows.items():
    over = [a / b for a, b in zip(row, rows["Barlow 400"], strict=True)]
    print(
        name,
        *(f"{each:.3f}" for each in row),
        "/".join(f"{each:.2f}" for each in over),
        sep=" | ",
    )
