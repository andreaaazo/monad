# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Count the lines that the titles of tries.txt take in Barlow Medium, at the sizes of the role "title".

fit.py, from armorer/. It needs fontTools with brotli, and Pillow.
"""

import io
import pathlib

from fontTools.ttLib import TTFont
from PIL import ImageFont

TRIES = pathlib.Path(__file__).with_name("tries.txt")
FACE = pathlib.Path("fonts/barlow/Barlow-Medium.woff2")
PLACES = (
    ("a page, from margin to margin", 30, 1328),
    ("a page, in a column of 832", 30, 832),
    ("a page of Product or Brand, from margin to margin", 58, 1328),
    ("a page of Product or Brand, in a column of 832", 58, 832),
    ("a phone of 390", 30, 350),
    ("a sheet of A4", 27, 694),
    ("a slide", 60, 1752),
    ("a cover", 92, 1088),
)


def lines(title: str, face: ImageFont.FreeTypeFont, width: int) -> int:
    """Break a title at its spaces, as a browser does, and count its lines."""
    count, row = 1, ""
    for word in title.split():
        if row and face.getlength(f"{row} {word}") > width:
            count, row = count + 1, word
        else:
            row = f"{row} {word}".strip()
    return count


def main() -> None:
    """Print the lines of the longest title and of the median one in each place."""
    font, plain = TTFont(FACE), io.BytesIO()
    font.flavor = None
    font.save(plain)
    first = TRIES.read_text().split("\n2. ")[0]
    titles = [
        row.split(" | ")[1]
        for row in first.splitlines()
        if " than with " in row
    ]
    longest = max(titles, key=len)
    print(f"{len(titles)} titles, the longest of {len(longest)}: {longest}")
    for place, size, width in PLACES:
        plain.seek(0)
        face = ImageFont.truetype(plain, size)
        counts = sorted(lines(title, face, width) for title in titles)
        print(
            f"{place}, {size} px in {width}: the longest {lines(longest, face, width)}, "
            f"the median {counts[len(counts) // 2]}, the most {counts[-1]}"
        )


if __name__ == "__main__":
    main()
