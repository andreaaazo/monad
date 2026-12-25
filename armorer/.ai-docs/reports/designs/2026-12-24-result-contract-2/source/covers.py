# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Say how many covers have a form whose rows fit, with and without a colon after a name.

covers.py <InterVariable.woff2> <a file to write the font in> <the covers>

The covers are lines of JSON, {"cover": ["claim | row/row | row/row | zero", ...]}, as the signed
reading writes them. The size, the room and the axes are those of the signed cover: 56, 614, 32.
The claim is not measured: the colon does not change it.
"""

import json
import pathlib
import re
import sys

from fontTools.ttLib import TTFont
from PIL import ImageFont

SIZE, ROOM, SCALE = 56, 614, 1000
KNOWN = {
    "monados 0.00, disko 6.76": 623,
    "monados 1,530, disko 550": 638,
    "monados 2,402, disko 3,907": 691,
    "faster to read a save, MiB/s:": 669,
}
NAME = re.compile(r"(^|, )([A-Za-z]+) (?=[−\d])")
ROW = re.compile(r"/(?!s\b)")


def main() -> None:
    """Measure the known rows, then each cover."""
    ttf = pathlib.Path(sys.argv[2])
    font = TTFont(sys.argv[1])
    font.flavor = None
    font.save(ttf)
    inter = ImageFont.truetype(ttf, SCALE)
    inter.set_variation_by_axes([32, 400])

    def wide(row: str) -> float:
        return inter.getlength(row) * SIZE / SCALE

    for row, signed in KNOWN.items():
        print(f"{row!r}: {wide(row):.0f}, and {signed} in the signed report")
    fit = {"no colon": 0, "a colon": 0}
    for line in pathlib.Path(sys.argv[3]).read_text().splitlines():
        whole = {}
        for name in fit:
            whole[name] = any(
                all(
                    wide(NAME.sub(r"\1\2: ", row) if name == "a colon" else row)
                    <= ROOM
                    for part in form.split(" | ")[1:3]
                    for row in ROW.split(part)
                )
                for form in json.loads(line)["cover"]
            )
            fit[name] += whole[name]
        if whole["no colon"] and not whole["a colon"]:
            print("lost:", json.loads(line)["cover"][0])
    print(fit)


if __name__ == "__main__":
    main()
