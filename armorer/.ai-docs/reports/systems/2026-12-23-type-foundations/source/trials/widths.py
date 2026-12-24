# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import re
import subprocess
import sys

from fontTools.ttLib import TTFont

fonts, repository, commit = sys.argv[1:]
font = TTFont(f"{fonts}/Barlow-Medium.woff2")
glyphs, advances = font.getBestCmap(), font["hmtx"]


def em(text):
    units = sum(advances[glyphs[ord(c)]][0] for c in text)
    return units / font["head"].unitsPerEm


values = set()
for page in ("network", "disks", "memory", "audio", "boot"):
    text = subprocess.run(
        ["git", "show", f"{commit}:monados/docs/benchmarks/{page}.md"],
        cwd=repository,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    values |= set(re.findall(r"\| (-?[\d.,]+ [A-Za-z%/]+) (?=\|)", text))
print(len(values), "values")
for width, size in ((528, 138), (528, 98), (354, 98), (354, 58), (284, 58)):
    wider = sum(em(value) * size > width for value in values)
    print(f"{wider} wider than {width} px at {size} px")
