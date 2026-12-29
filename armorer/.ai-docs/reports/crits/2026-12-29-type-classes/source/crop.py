# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: crop.py <image out> <image,left,top,width,height> ...: the pieces side by side, at 1:1."""

import pathlib
import sys

from PIL import Image

HERE = pathlib.Path(__file__).resolve().parent
pieces = []
for asked in sys.argv[2:]:
    name, left, top, width, height = asked.split(",")
    box = (int(left), int(top), int(left) + int(width), int(top) + int(height))
    pieces.append(Image.open(HERE / "shots" / name).convert("RGB").crop(box))
sheet = Image.new(
    "RGB",
    (
        sum(piece.width for piece in pieces) + 16 * (len(pieces) - 1),
        max(piece.height for piece in pieces),
    ),
    (255, 0, 128),
)
left = 0
for piece in pieces:
    sheet.paste(piece, (left, 0))
    left += piece.width + 16
sheet.save(HERE / "shots" / sys.argv[1])
print(sheet.size)
