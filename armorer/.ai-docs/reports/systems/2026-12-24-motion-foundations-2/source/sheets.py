# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

shots, out = map(Path, sys.argv[1:3])
DARK, GAP, LEAD = "#15161C", 12, 170
FACE = ImageFont.truetype("kit/fonts/InterVariable.ttf", 16)
BOXES = {
    (one["act"], one["look"]): one["box"]
    for part in ("acts", "phone", "rest", "forced")
    for one in json.loads((shots / f"{part}.json").read_text())
}


def shot(act, look, time):
    return Image.open(shots / f"{act}-{look}-{time}.png").convert("RGB")


def cut(act, look, time, start, size):
    (left, top), (width, height) = start, size
    return shot(act, look, time).crop((left, top, left + width, top + height))


def stack(name, rows):
    tall = [max(picture.height for _, picture in row) for _, row in rows]
    wide = max(
        sum(picture.width + GAP for _, picture in row) for _, row in rows
    )
    sheet = Image.new(
        "RGB", (LEAD + wide, sum(tall) + len(rows) * (30 + GAP)), DARK
    )
    pen = ImageDraw.Draw(sheet)
    top = 0
    for (title, row), height in zip(rows, tall, strict=True):
        pen.text(
            (10, top + 30 + height // 2 - 10), title, font=FACE, fill="white"
        )
        left = LEAD
        for caption, picture in row:
            pen.text((left, top + 6), caption, font=FACE, fill="white")
            sheet.paste(picture, (left, top + 30))
            left += picture.width + GAP
        top += height + 30 + GAP
    sheet.save(out / f"{name}.png", optimize=True)


def strip(act, times, start, size, looks=("light", "dark", "less")):
    return [
        (
            {"less": "less motion"}.get(look, look),
            [
                (f"{time} ms", cut(act, look, time, start, size))
                for time in times
            ],
        )
        for look in looks
    ]


def removal():
    stack(
        "removal",
        [
            (
                "whole",
                [
                    (
                        "light, 0 ms",
                        cut("remove", "light", 0, (40, 230), (930, 400)),
                    )
                ],
            ),
            *strip("remove", (0, 17, 33, 83, 160), (50, 290), (440, 130)),
            (
                "the words",
                [
                    (
                        "less motion, 0 ms",
                        cut("remove", "less", 0, (50, 540), (930, 90)),
                    )
                ],
            ),
        ],
    )


def landing():
    stack(
        "landing",
        [
            *[
                (f"fail, {title}", row)
                for title, row in strip(
                    "fail", (0, 33, 67, 120, 200, 240), (56, 520), (340, 100)
                )
            ],
            *[
                (f"back, {title}", row)
                for title, row in strip(
                    "restore", (0, 33, 67, 120, 200, 240), (26, 305), (340, 100)
                )
            ],
        ],
    )


def note():
    times = (0, 17, 33, 83, 160)
    box = BOXES["note-brand-close", "dark"]
    start = (box["left"] - 40, box["top"] - 30)
    stack(
        "note-brand-close",
        strip("note-brand-close", times, start, (440, 150), ("dark", "less")),
    )


def phone():
    stack(
        "removal-phone",
        [
            (
                "390 px",
                [
                    (
                        title,
                        shot("remove", look, 0).resize(
                            (390, 844), Image.LANCZOS
                        ),
                    )
                    for title, look in (
                        ("the place out of the window", "phone"),
                        ("the place in the window", "phone-near"),
                        ("less motion", "phone-less"),
                        ("text at 200%", "phone-double"),
                    )
                ],
            )
        ],
    )


def room():
    stack(
        "room",
        [
            (
                f"{px} px",
                [
                    (
                        f"{time} ms",
                        cut("choose", f"room-{px}", time, (0, 650), (780, 170)),
                    )
                    for time in (0, 33)
                ],
            )
            for px in (16, 12, 11, 10, 8, 4)
        ],
    )


def rest():
    box = BOXES["note-evidence", "now-light-1"]
    rows = []
    for theme in ("light", "dark"):
        for scale in (1, 2):
            row = []
            for title, when in (
                ("1, 4, 10 px", "now"),
                ("before: 1, 5, 10 px", "old"),
            ):
                for act, left, top in (
                    ("dialog", 430, 300),
                    ("note-evidence", box["left"] - 40, box["top"] - 15),
                ):
                    row.append(
                        (
                            f"{title}, scale {scale}",
                            cut(
                                act,
                                f"{when}-{theme}-{scale}",
                                240,
                                (left * scale, top * scale),
                                (260 * scale, 150 * scale),
                            ),
                        )
                    )
            rows.append((theme, row))
    stack("rest", rows)


def new_screen():
    stack(
        "new-screen",
        [
            (
                title,
                [(caption, cut(act, look, time, (40, 60), (1330, 560)))],
            )
            for title, act, look, time, caption in (
                ("added", "add", "light", 33, "light, 33 ms"),
                ("added", "add", "less", 0, "less motion, 0 ms"),
                ("wrong", "wrong", "dark", 33, "dark, 33 ms"),
            )
        ],
    )


def forced():
    box = BOXES["note-evidence", "forced-light"]
    rows = []
    for system in ("light", "dark"):
        look = f"forced-{system}"
        rows.append(
            (
                system,
                [
                    (
                        "choose, 0 ms",
                        cut("choose", look, 0, (20, 395), (420, 160)),
                    ),
                    (
                        "remove, 0 ms",
                        cut("remove", look, 0, (40, 270), (420, 160)),
                    ),
                    (
                        "dialog, at rest",
                        cut("dialog", look, 240, (430, 300), (420, 160)),
                    ),
                    (
                        "answer, at rest",
                        cut(
                            "note-evidence",
                            look,
                            240,
                            (box["left"] - 40, box["top"] - 15),
                            (420, 160),
                        ),
                    ),
                ],
            )
        )
    stack("forced-colours", rows)


for sheet in (removal, landing, note, phone, room, rest, new_screen, forced):
    sheet()
