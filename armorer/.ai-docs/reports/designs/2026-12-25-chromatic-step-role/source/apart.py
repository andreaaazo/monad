# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""How far, in OKLab, a step of the ember is from the signed states: apart.py <source/rule of the report of the chromatic steps>."""

import json
import math
import pathlib
import sys

rule = pathlib.Path(sys.argv[1])
steps = {
    name: step["lch"]
    for kept in ("families", "brand")
    for name, step in json.loads((rule / f"{kept}.json").read_text()).items()
}


def apart(one, other):
    (light, chroma, hue), (dark, grey, turn) = steps[one], steps[other]
    angle = math.radians(hue - turn)
    return math.sqrt(
        (light - dark) ** 2
        + chroma**2
        + grey**2
        - 2 * chroma * grey * math.cos(angle)
    )


for theme, warning, error in (
    ("light", "80.45", "27.47"),
    ("dark", "80.84", "27.84"),
):
    near = min(
        (n for n in steps if n.startswith("59.")),
        key=lambda n: apart(n, warning),
    )
    print(
        f"{theme}: warning {warning} from error {error} {apart(warning, error):.3f}"
    )
    print(
        f"{theme}: warning {warning} from the nearest ember, {near}, {apart(warning, near):.3f}"
    )
    print(
        "  every ember: "
        + "  ".join(
            f"{n} {apart(n, warning):.3f}" for n in steps if n.startswith("59.")
        )
    )
