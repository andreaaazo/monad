# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: second.py <the folder armorer>

The second calculation of the contrast of the two new roles, written from the published document
of the formula and with nothing of internal/. It checks its bytes against the HEX of the list of
the roles, then prints each pair in light, in dark and in Brand.
"""

import json
import math
import pathlib
import re
import sys

TOKENS = pathlib.Path(sys.argv[1]) / "tokens"
STEPS = json.loads((TOKENS / "generated/neutral.tokens.json").read_text())[
    "primitive"
]["neutral"]
STEPS = {k: v["$value"]["components"] for k, v in STEPS.items() if k.isdigit()}
VOID = (0x03, 0x03, 0x06)


def in_bytes(step):
    light, chroma, hue = STEPS[step]
    a, b = (chroma * f(math.radians(hue)) for f in (math.cos, math.sin))
    long = (light + 0.3963377774 * a + 0.2158037573 * b) ** 3
    middle = (light - 0.1055613458 * a - 0.0638541728 * b) ** 3
    short = (light - 0.0894841775 * a - 1.2914855480 * b) ** 3
    linear = (
        4.0767416621 * long - 3.3077115913 * middle + 0.2309699292 * short,
        -1.2684380046 * long + 2.6097574011 * middle - 0.3413193965 * short,
        -0.0041960863 * long - 0.7034186147 * middle + 1.7076147010 * short,
    )
    curved = (
        12.92 * c if c <= 0.0031308 else 1.055 * c ** (1 / 2.4) - 0.055
        for c in linear
    )
    return tuple(round(255 * min(1, max(0, c))) for c in curved)


def luminance(color):
    shares = (0.2126729, 0.7151522, 0.0721750)
    y = sum(s * (c / 255) ** 2.4 for s, c in zip(shares, color, strict=True))
    return y + (0.022 - y) ** 1.414 if y < 0.022 else y


def contrast(shape, ground):
    over, under = luminance(shape), luminance(ground)
    power = (0.56, 0.57) if under > over else (0.65, 0.62)
    size = 1.14 * (under ** power[0] - over ** power[1])
    return 0.0 if abs(size) < 0.1 else 100 * (size - math.copysign(0.027, size))


listed = (TOKENS / "generated/roles.md").read_text()
for role, step in {"page": "96", "raised": "99", "pressed": "93"}.items():
    shown = re.search(
        rf"^\| `color.surface.{role}` .*?`#(\w{{6}})`", listed, re.MULTILINE
    )[1]
    assert bytes(in_bytes(step)).hex().upper() == shown, (role, step, shown)

GROUNDS = {
    "light": [in_bytes(s) for s in ("96", "99", "93")],
    "dark": [in_bytes(s) for s in ("19", "24", "16")],
    "brand": [VOID, in_bytes("24"), in_bytes("16")],
}
ROLES = {
    "border.control.disabled": ("77", "58"),
    "border.layer.front": ("20", "95"),
}
for role, (light, dark) in ROLES.items():
    for view, grounds in GROUNDS.items():
        step = light if view == "light" else dark
        found = [contrast(in_bytes(step), ground) for ground in grounds]
        print(
            f"{role} in {view}: page, raised, pressed",
            *(f"{c:.2f}" for c in found),
        )
