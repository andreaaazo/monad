# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What a page needs to know of its letters before it is drawn, read from the files of the fonts."""

from functools import cache
from pathlib import Path

from fontTools.ttLib import TTFont
from PIL import ImageFont

FONTS = Path(__file__).parent / "fonts"
SCALE = 1000


@cache
def inter(size):
    font = ImageFont.truetype(FONTS / "InterVariable.ttf", SCALE)
    font.set_variation_by_axes([min(32, max(14, size)), 400])
    return font


@cache
def barlow():
    return TTFont(FONTS / "Barlow-Medium.ttf")


def bearing(text, size):
    """The white before the first letter of a claim, which the edge of the column takes back."""
    font = barlow()
    return (
        font["hmtx"][font.getBestCmap()[ord(text[0])]][1]
        * size
        / font["head"].unitsPerEm
    )


def width(text, size):
    """A name beside a level, in the role data: Inter, with figures of one width."""
    return inter(size).getlength(text, features=["tnum"]) * size / SCALE
