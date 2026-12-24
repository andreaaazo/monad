# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
from PIL import Image

pages = []
for name in ("a4", "a4-ink"):
    part = (
        Image.open(f"out/{name}.png").convert("RGB").crop((40, 330, 790, 950))
    )
    pages += [part, part.convert("L").convert("RGB")]
order = [pages[0], pages[2], pages[1], pages[3]]
wide, high = pages[0].size
out = Image.new("RGB", (wide * 2 + 24, high * 2 + 24), "#777")
for i, part in enumerate(order):
    out.paste(part, ((wide + 24) * (i % 2), (high + 24) * (i // 2)))
out.save("out/sheet-colour-or-one-ink.png")
marks = Image.open("out/marks.png")
marks.resize((marks.width * 6, marks.height * 6), Image.NEAREST).save(
    "out/marks-enlarged.png"
)
