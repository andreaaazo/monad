# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Write the advance of each character the drawings use, in em, from the font itself."""

import json
import pathlib
import string
import sys

from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont

fonts, out = map(pathlib.Path, sys.argv[1:3])
CHARS = (
    string.ascii_letters
    + string.digits
    + string.punctuation
    + " \u00a0\u2212\u00b5\u00b2\u2019"
    + "".join(map(chr, range(0xC0, 0x100)))
)


def advances(weight: int) -> dict[str, float]:
    font = instantiateVariableFont(
        TTFont(fonts / "InterVariable.woff2"), {"opsz": 18, "wght": weight}
    )
    gsub, cmap = font["GSUB"].table, font.getBestCmap()
    asked = [
        i
        for f in gsub.FeatureList.FeatureRecord
        if f.FeatureTag == "tnum"
        for i in f.Feature.LookupListIndex
    ]
    swap = {}
    for i in asked:
        for table in gsub.LookupList.Lookup[i].SubTable:
            table = getattr(table, "ExtSubTable", table)
            swap |= getattr(table, "mapping", {})
    em = font["head"].unitsPerEm
    return {
        f"U+{ord(c):04X}": round(
            font["hmtx"][swap.get(cmap[ord(c)], cmap[ord(c)])][0] / em, 4
        )
        for c in CHARS
        if ord(c) in cmap
    }


def plain(name: str) -> dict[str, float]:
    font = TTFont(fonts / name)
    cmap, em = font.getBestCmap(), font["head"].unitsPerEm
    return {
        f"U+{ord(c):04X}": round(font["hmtx"][cmap[ord(c)]][0] / em, 4)
        for c in CHARS
        if ord(c) in cmap
    }


mono = TTFont(fonts / "JetBrainsMono.ttf")
found = {
    "claim": plain("Barlow-Medium.woff2"),
    "code": round(
        mono["hmtx"][mono.getBestCmap()[ord("a")]][0] / mono["head"].unitsPerEm,
        4,
    ),
    "regular": advances(400),
    "strong": advances(600),
}
out.write_text(json.dumps(found, indent=2, ensure_ascii=False) + "\n")
