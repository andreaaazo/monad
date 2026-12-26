# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later

import math
import pathlib
import re
import sys

from PIL import Image

FOLDER, *CSS = sys.argv[1:]
UNDER = "a white button under the veil"
ALLOWED = {
    ("choice-behind-light.png", (152, 150, 152)): "a black veil, refused",
    ("choice-behind-light.png", (146, 144, 146)): "a black veil, refused",
    ("files-after-forced-1440-choice.png", (115, 115, 115)): UNDER,
    ("files-after-forced-1440-dialog.png", (115, 115, 115)): UNDER,
    ("files-after-forced-390x844-dialog.png", (115, 115, 115)): UNDER,
    ("states-after-forced.png", (0, 184, 204)): "Highlight, as Chrome has it",
}
FORCED = {(0, 0, 0): "ground", (255, 255, 255): "ink"}


def rgb(lightness, chroma, hue):
    a, b = (
        chroma * math.cos(math.radians(hue)),
        chroma * math.sin(math.radians(hue)),
    )
    long = (lightness + 0.3963377774 * a + 0.2158037573 * b) ** 3
    middle = (lightness - 0.1055613458 * a - 0.0638541728 * b) ** 3
    short = (lightness - 0.0894841775 * a - 1.2914855480 * b) ** 3
    linear = (
        4.0767416621 * long - 3.3077115913 * middle + 0.2309699292 * short,
        -1.2684380046 * long + 2.6097574011 * middle - 0.3413193965 * short,
        -0.0041960863 * long - 0.7034186147 * middle + 1.7076147010 * short,
    )
    return tuple(
        round(
            255
            * min(
                1,
                max(
                    0,
                    12.92 * c
                    if c <= 0.0031308
                    else 1.055 * c ** (1 / 2.4) - 0.055,
                ),
            )
        )
        for c in linear
    )


tokens = {"light": {}, "dark": {}}
for sheet in CSS:
    for name, value in re.findall(
        r"--(color-[a-z0-9-]+): (light-dark\(.*?\)\)|oklch\([^)]*\))",
        pathlib.Path(sheet).read_text(),
    ):
        found = [
            tuple(map(float, part.split("/")[0].split()))
            for part in re.findall(r"oklch\(([^)]*)\)", value)
        ]
        for theme, parts in zip(
            ("light", "dark"),
            found if len(found) == 2 else found * 2,
            strict=True,
        ):
            tokens[theme].setdefault(name, rgb(*parts))
for theme, alpha in (("light", 0.75), ("dark", 0.55)):
    page = tokens[theme]["color-surface-page"]
    for name, value in list(tokens[theme].items()):
        tokens[theme][f"{name}, under the veil"] = tuple(
            round(alpha * p + (1 - alpha) * v)
            for p, v in zip(page, value, strict=True)
        )
faults = []
files = sorted(pathlib.Path(FOLDER).glob("*.png"))
if not files:
    sys.exit(f"no image in {FOLDER}: nothing was checked")
for file in files:
    theme = next(
        (one for one in ("light", "dark", "forced") if one in file.stem), None
    )
    if theme is None:
        faults.append(f"{file.name}: no theme in its name")
        continue
    image = Image.open(file).convert("RGB")
    known = (
        FORCED
        if theme == "forced"
        else {value: name for name, value in tokens[theme].items()}
    )
    pixels = image.width * image.height
    large = [
        (count, colour)
        for count, colour in image.getcolors(1 << 24)
        if count > pixels * 0.004
    ]
    near = {
        colour: min(
            known,
            key=lambda one: max(
                abs(a - b) for a, b in zip(one, colour, strict=True)
            ),
        )
        for _, colour in large
    }
    odd = [
        (count, colour)
        for count, colour in large
        if max(abs(a - b) for a, b in zip(near[colour], colour, strict=True))
        > 1
    ]
    most = max(large)[1]
    print(
        f"{file.name}: {len(large)} colours over 0.4% of it, the ground {known.get(near[most], '?')} {most}"
    )
    if theme != "forced" and near[most] != tokens[theme]["color-surface-page"]:
        faults.append(f"{file.name}: its ground is {most}")
    faults += [
        f"{file.name}: {colour} on {count / pixels:.1%} of it is no token"
        for count, colour in odd
        if (file.name, colour) not in ALLOWED
    ]
    for _, colour in odd:
        if (file.name, colour) in ALLOWED:
            print(
                f"allowed {file.name}: {colour}, {ALLOWED[file.name, colour]}"
            )
print(
    "not looked at: a colour on less than 0.4% of an image; the images inside "
    "a page; whether an image is what the page draws today"
)
print(f"{len(files)} images, {len(faults)} faults")
print("\n".join(faults))
