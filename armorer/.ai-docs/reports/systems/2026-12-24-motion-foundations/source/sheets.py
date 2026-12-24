# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

shots, out = map(Path, sys.argv[1:3])
FONT = "kit/fonts/InterVariable.ttf"
DARK, INK, PAPER, GREY = "#15161C", "#15161C", "#F3F1F4", "#4A4954"


def font(size):
    return ImageFont.truetype(FONT, size)


def shot(name):
    return Image.open(shots / f"{name}.png").convert("RGB")


def grid(name, rows, columns, picture, size, lead, text=15):
    width, height = size
    sheet = Image.new(
        "RGB",
        (lead + len(columns) * (width + 10), 34 + len(rows) * (height + 12)),
        DARK,
    )
    pen = ImageDraw.Draw(sheet)
    for i, (title, _) in enumerate(columns):
        pen.text(
            (lead + i * (width + 10), 8), title, font=font(text), fill="white"
        )
    for r, (title, row) in enumerate(rows):
        top = 34 + r * (height + 12)
        pen.text(
            (8, top + height // 2 - 8), title, font=font(text), fill="white"
        )
        for i, (_, column) in enumerate(columns):
            sheet.paste(picture(row, column), (lead + i * (width + 10), top))
    sheet.save(out / f"{name}.png", optimize=True)


def times(values):
    return [(f"{value} ms", value) for value in values]


def durations():
    names, spans, zoom = ["route", "sharp", "soft"], [160, 200, 240, 300], 3
    width, height = 52 * zoom, 12 * zoom
    sheet = Image.new("RGB", (2174, 764), PAPER)
    pen = ImageDraw.Draw(sheet)
    for frame in range(19):
        pen.text(
            (8, 72 + frame * height),
            f"{frame * 1000 / 60:.0f} ms",
            font=font(15),
            fill=GREY,
        )
    left = 70
    for span in spans:
        pen.text((left, 8), f"{span} ms", font=font(15), fill=INK)
        for name in names:
            pen.text((left, 32), name, font=font(15), fill=GREY)
            for frame in range(19):
                picture = shot(f"time/{span}-{name}-{frame:02d}")
                sheet.paste(
                    picture.resize((width, height), Image.Resampling.NEAREST),
                    (left, 64 + frame * height),
                )
            left += width + 14
        left += 16
    sheet.save(out / "durations-and-curves.png", optimize=True)


def side(name, pictures, columns, size, gap=20):
    width, height = size
    rows = -(-len(pictures) // columns)
    sheet = Image.new(
        "RGB",
        (columns * (width + gap) - gap, rows * (height + gap) - gap),
        "#888888",
    )
    for i, picture in enumerate(pictures):
        sheet.paste(
            picture,
            (i % columns * (width + gap), i // columns * (height + gap)),
        )
    sheet.save(out / f"{name}.png", optimize=True)


def cut(name, left, top, size):
    return shot(name).crop((left, top, left + size[0], top + size[1]))


durations()
grid(
    "reach",
    [(f"{far} px", far) for far in (14, 20, 28, 42)],
    times((0, 17, 33, 50, 67, 100)),
    lambda far, time: cut(f"reach/{far}-{time}", 10, 590, (300, 120)),
    (300, 120),
    70,
)
grid(
    "fade-evidence",
    [(f"{span} ms", span) for span in (60, 100, 160)],
    times((0, 17, 33, 50, 67, 83, 100, 117, 133, 150, 167)),
    lambda span, time: cut(f"fade/{span}-{time}", 575, 350, (170, 110)),
    (170, 110),
    70,
)
grid(
    "phone",
    [
        ("choose, fit", ("fit-choose", 560)),
        ("choose, whole", ("whole-choose", 560)),
        ("dialog, fit", ("fit-dialog", 480)),
        ("dialog, whole", ("whole-dialog", 480)),
    ],
    times((0, 17, 33, 50, 67, 100, 240)),
    lambda row, time: cut(f"phone/{row[0]}-{time:03d}", 0, row[1], (260, 380)),
    (260, 380),
    170,
    20,
)
wide = (960, 600)
side(
    "at-rest",
    [
        cut(f"rest/{name}", left, top, wide)
        for name, left, top in (
            ("dialog-1440-light", 240, 200),
            ("dialog-1440-dark", 240, 200),
            ("three-1440-light", 480, 150),
            ("three-1440-dark", 480, 150),
        )
    ],
    2,
    wide,
)
side(
    "forced-colours",
    [
        cut(f"rest/{name}", left, top, wide)
        for name, left, top in (
            ("dialog-1440-forced-light", 240, 200),
            ("dialog-1440-forced-dark", 240, 200),
            ("choose-1440-forced-light", 0, 300),
            ("choose-1440-forced-dark", 0, 300),
        )
    ],
    2,
    wide,
)
narrow = [
    shot(f"rest/{name}")
    for name in ("three-320-light", "dialog-320-light", "dialog-390-double")
]
side("at-rest-narrow", narrow, 3, (780, 1688))
new = ("add", "wrong", "note", "menu")
side(
    "new-screen",
    [cut(f"new/{name}-wide-full-33", 0, 0, (1440, 640)) for name in new],
    2,
    (1440, 640),
)
side(
    "new-screen-phone",
    [shot(f"new/{name}-phone-full-33") for name in new],
    4,
    (780, 2342),
)
