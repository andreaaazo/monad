# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: board.py <the folder of edge.mjs, its PDFs turned into PNGs> <the picture to write>

Puts each picture of before over the one of after.
"""

import sys
from pathlib import Path

from PIL import Image

FOLDER, OUT = (Path(a) for a in sys.argv[1:3])
shots = [
    Image.open(FOLDER / f"{name}-{said}.png").convert("RGB")
    for name in ("themes", "forced-light", "forced-dark", "paper")
    for said in ("before", "after")
]
board = Image.new("RGB", (shots[0].width, sum(one.height for one in shots)), "white")
top = 0
for one in shots:
    board.paste(one, (0, top))
    top += one.height
board.save(OUT, optimize=True)
