# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import sys

from PIL import Image, ImageDraw, ImageFont

root, out, font = sys.argv[1:]
face = ImageFont.truetype(font, 20)
sets = {
    "A": (2600, [0, 10, 25, 50, 75, 100]),
    "B": (2100, [0, 30, 60, 90, 100]),
    "C": (2600, [0, 13, 25, 50, 75, 100]),
}
w = 720
h = 450
sheet = Image.new("RGB", (6 * (w + 12) + 12, 3 * (h + 44) + 12), (3, 3, 6))
d = ImageDraw.Draw(sheet)
for r, (k, (ms, at)) in enumerate(sets.items()):
    for i, s in enumerate(at):
        im = (
            Image.open(f"{root}/{k}-sig/signature-{s:03d}.png")
            .convert("RGB")
            .resize((w, h), Image.LANCZOS)
        )
        x, y = 12 + i * (w + 12), r * (h + 44)
        sheet.paste(im, (x, y + 38))
        d.text(
            (x, y + 8),
            (f"{k}, " if i == 0 else "")
            + f"{ms * s // 100} ms"
            + (", the artwork" if s == 100 else ""),
            font=face,
            fill=(240, 237, 241),
        )
sheet.save(out)
