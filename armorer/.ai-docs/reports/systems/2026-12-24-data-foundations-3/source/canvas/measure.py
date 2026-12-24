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
def inter(size, weight):
    font = ImageFont.truetype(FONTS / "InterVariable.ttf", SCALE)
    font.set_variation_by_axes([min(32, max(14, size)), weight])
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


@cache
def letters():
    return ImageFont.truetype(FONTS / "Barlow-Medium.ttf", SCALE)


def barlow_width(text, size, tracking=0):
    return letters().getlength(text) * size / SCALE + tracking * len(text)


def width(text, size, weight=400, figures=()):
    """A row of Inter; the shape asks for figures of one width with "tnum"."""
    return (
        inter(size, weight).getlength(text, features=list(figures))
        * size
        / SCALE
    )
