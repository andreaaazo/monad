# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The comparison sheets, from the renders in out: python3 trials/sheets.py <folder of the renders of the route>"""

import sys
from pathlib import Path

from PIL import Image

OUT = Path(__file__).parent.parent / "out"
ROUTE = Path(sys.argv[1])
SHEETS = {
    "route-and-now": [
        ROUTE / "B-slide-2.png",
        OUT / "slide-water.png",
        ROUTE / "B-slide-3-dark.png",
        OUT / "slide-dry-dark.png",
    ],
    "tie-or-seam": [
        OUT / "slide-water.png",
        OUT / "seam-water.png",
        OUT / "slide-dry.png",
        OUT / "seam-dry.png",
    ],
    "words-trials": [
        OUT / "words-rows.png",
        OUT / "words-seam.png",
        OUT / "slide-method.png",
        OUT / "slide-decision.png",
    ],
}
for name, files in SHEETS.items():
    sheet = Image.new("RGB", (1928, 1088), (119, 119, 119))
    for index, file in enumerate(files):
        with Image.open(file) as image:
            half = image.convert("RGB").resize((960, 540), Image.LANCZOS)
        sheet.paste(half, (index % 2 * 968, index // 2 * 548))
    sheet.save(OUT / f"{name}.png")
