# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Lays renders side by side on a grey ground: python3 sheet.py <out> <columns> <height> <render>..."""

import sys

from PIL import Image

out, columns, height, *names = sys.argv[1:]
columns, height = int(columns), int(height)
images = []
for name in names:
    one = Image.open(name).convert("RGB")
    images.append(
        one.resize(
            (round(one.width * height / one.height), height), Image.LANCZOS
        )
    )
rows = [images[at : at + columns] for at in range(0, len(images), columns)]
wide = max(sum(one.width + 12 for one in row) for row in rows) + 12
sheet = Image.new("RGB", (wide, (height + 12) * len(rows) + 12), "#8a8a8a")
for line, row in enumerate(rows):
    x = 12
    for one in row:
        sheet.paste(one, (x, 12 + line * (height + 12)))
        x += one.width + 12
sheet.save(out)
