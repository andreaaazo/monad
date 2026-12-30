# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: beside.py <the folder armorer> <the folder drawn of same.py> <the picture to write>

Puts the disabled controls of the approved sheets of states beside the same ones drawn again with
another edge, in light and in dark, at their size of use. In each pair of options the first does
not answer and the second does.
"""

import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ARMORER, DRAWN, OUT = (Path(a) for a in sys.argv[1:4])
KEPT = ARMORER / ".ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3"
FACE = ImageFont.truetype(ARMORER / "fonts/inter/InterVariable.woff2", 16)
PARTS = [
    (1261, 2147, 1442, 2211),
    (644, 2241, 956, 2305),
    (26, 2345, 146, 2389),
]
WIDTH, TALL, LEFT = 940, 74, 270

board = Image.new("RGB", (WIDTH, 4 * TALL + 20), "white")
pen = ImageDraw.Draw(board)
rows = [(t, s) for t in ("light", "dark") for s in ("as approved", "at Lc 45")]
for at, (theme, said) in enumerate(rows):
    folder = KEPT if said == "as approved" else DRAWN
    sheet = Image.open(folder / f"states-after-{theme}.png").convert("RGB")
    top, left = 10 + at * TALL, LEFT
    pen.rectangle(
        (LEFT - 8, top, WIDTH, top + TALL), fill=sheet.getpixel((10, 10))
    )
    pen.text(
        (12, top + 26), f"{theme}, the edge {said}", fill="black", font=FACE
    )
    for box in PARTS:
        part = sheet.crop(box)
        board.paste(part, (left, top + (TALL - part.height) // 2))
        left += part.width + 10
board.save(OUT, optimize=True)
