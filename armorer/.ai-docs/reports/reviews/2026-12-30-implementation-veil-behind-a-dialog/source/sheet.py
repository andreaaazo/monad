# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: sheet.py <the folder of the pictures> <the sheet to write> <case>... lays them side by side."""

import sys
from PIL import Image
folder, out, *names = sys.argv[1:]
pictures = [Image.open(f"{folder}/{name}.png").convert("RGB") for name in names]
width, height = pictures[0].size
columns = 3 if len(names) % 3 == 0 else 2
rows = -(-len(names) // columns)
sheet = Image.new("RGB", (columns * width + (columns + 1) * 16, rows * height + (rows + 1) * 16), (128, 128, 128))
for index, picture in enumerate(pictures):
    sheet.paste(picture, (16 + index % columns * (width + 16), 16 + index // columns * (height + 16)))
sheet.save(out, optimize=True)
