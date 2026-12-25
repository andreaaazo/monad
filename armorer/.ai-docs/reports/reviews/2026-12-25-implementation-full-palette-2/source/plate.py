# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Draw the ten families in light and in dark, beside the eight colours of before, and read the colours back.

plate.py ARMORER BEFORE BROWSER FOLDER

ARMORER is the module with the families, BEFORE the primitives as they were, `tokens/primitive.tokens.json`
of the commit before the change, BROWSER the pinned chrome-headless-shell, and FOLDER where plate.html and
palette.png go. Every colour is read from the tokens; the ground, the ink and the lines are the roles of the
style sheet. The page is drawn at twice its size.
"""

import json
import math
import pathlib
import re
import subprocess
import sys

from PIL import Image

ARMORER, BEFORE, BROWSER, FOLDER = sys.argv[1:]
ARMORER, FOLDER = (
    pathlib.Path(ARMORER).resolve(),
    pathlib.Path(FOLDER).resolve(),
)
SCALE, WIDTH, HEIGHT = 2, 2560, 966
SIZE, GAP, ROW, TOP = 44, 6, 56, 236
NAME, WAS, NOW, BETWEEN = 40, 170, 366, 1052
GRID = json.loads((ARMORER / "tokens/rules/chromatic.json").read_text())[
    "steps"
]


def steps(path):
    held = json.loads(pathlib.Path(path).read_text())["primitive"]["chromatic"]
    return {
        (family, int(step)): token["$value"]["components"]
        for family, steps in held.items()
        if family[0] != "$"
        for step, token in steps.items()
        if step[0] != "$"
    }


def seen(components):
    """The bytes of a colour in OKLCH, by the matrices of CSS Color 4."""
    light, chroma, hue = components
    a, b = (chroma * turn(math.radians(hue)) for turn in (math.cos, math.sin))
    long, middle, short = (
        (light + of_a * a + of_b * b) ** 3
        for of_a, of_b in (
            (0.3963377773761749, 0.2158037573099136),
            (-0.1055613458156586, -0.0638541728258133),
            (-0.0894841775298119, -1.2914855480194092),
        )
    )
    return tuple(
        round(
            255
            * (
                12.92 * line
                if line <= 0.0031308
                else 1.055 * line ** (1 / 2.4) - 0.055
            )
        )
        for line in (
            4.0767416360759574 * long
            - 3.3077115392580616 * middle
            + 0.2309699031821044 * short,
            -1.2684379732850317 * long
            + 2.6097573492876887 * middle
            - 0.3413193760026573 * short,
            -0.0041960761386756 * long
            - 0.7034186179359362 * middle
            + 1.7076146940746117 * short,
        )
    )


made = json.loads(
    (ARMORER / "tokens/generated/chromatic.tokens.json").read_text()
)
now, was = (
    steps(ARMORER / "tokens/generated/chromatic.tokens.json"),
    steps(BEFORE),
)
words = {
    family: next(
        token["$description"].split(". ", 1)[1].split(",")[0].strip(".")
        for step, token in held.items()
        if step[0] != "$"
    )
    for family, held in made["primitive"]["chromatic"].items()
    if family[0] != "$"
}
families = sorted(words, key=int)
if any(now[key] != value for key, value in was.items()):
    raise SystemExit("a colour of before has another value")

places, marks = [], []


def swatch(left, top, key, held):
    components = now[key]
    value = " ".join(str(part) for part in components)
    places.append((left + SIZE // 2, top + SIZE // 2, components, key))
    marks.append(
        f'<i class="{"held" if held else ""}" style="left:{left}px;top:{top}px;background:oklch({value})"></i>'
    )


def text(left, top, words, kind=""):
    marks.append(
        f'<p class="{kind}" style="left:{left}px;top:{top}px">{words}</p>'
    )


def panel(theme, origin):
    marks.append(
        f'<section data-theme="{theme}" style="left:{origin}px;width:{WIDTH // 2}px;height:{HEIGHT}px">'
    )
    text(NAME, 28, f"The colours of Armorer, in {theme}", "title")
    text(
        NAME,
        78,
        f"{len(now)} steps in {len(families)} families, where there were {len(was)} colours. "
        "They are the same in light and in dark.<br>"
        "No page changes yet: a colour reaches a page once a role takes its step.",
    )
    text(WAS, TOP - 62, "Before", "head")
    text(NOW, TOP - 62, "Now, from dark to light", "head")
    text(BETWEEN, TOP - 62, "and between two steps", "head")
    for index, step in enumerate(GRID):
        text(NOW + index * (SIZE + GAP), TOP - 30, step, "step")
    for row, family in enumerate(families):
        top = TOP + row * ROW
        text(NAME, top + 9, words[family], "head")
        for index, key in enumerate(
            sorted(key for key in was if key[0] == family)
        ):
            swatch(WAS + index * (SIZE + GAP), top, key, False)
            places[-1] = (origin + places[-1][0], *places[-1][1:])
        for index, step in enumerate(GRID):
            swatch(
                NOW + index * (SIZE + GAP),
                top,
                (family, step),
                (family, step) in was,
            )
            places[-1] = (origin + places[-1][0], *places[-1][1:])
        between = [
            step
            for held, step in sorted(now)
            if held == family and step not in GRID
        ]
        for index, step in enumerate(between):
            left = BETWEEN + index * 2 * (SIZE + GAP)
            swatch(left, top, (family, step), (family, step) in was)
            places[-1] = (origin + places[-1][0], *places[-1][1:])
            text(left + SIZE + GAP + 4, top + 9, step, "between")
    foot = TOP + len(families) * ROW + 14
    marks.append(
        f'<i class="held key" style="left:{NAME}px;top:{foot + 5}px"></i>'
    )
    text(
        NAME + 34,
        foot,
        "One of the eight colours of before: each keeps its name and its value.",
    )
    text(
        NAME,
        foot + 38,
        "Copper and violet are for artwork: no role takes one of their steps.<br>"
        "Two neighbours, as copper and amber, never tell two things apart by colour alone.",
    )
    marks.append("</section>")


panel("light", 0)
panel("dark", WIDTH // 2)
faces = "".join(
    f'@font-face{{font-family:{family};font-weight:{weight};src:url("{(ARMORER / "fonts" / file).as_uri()}")}}'
    for family, weight, file in (
        ("Barlow", 500, "barlow/Barlow-Medium.woff2"),
        ("Inter", "100 900", "inter/InterVariable.woff2"),
    )
)
for file in re.findall(r'fonts/([^"]+)"', faces):
    if not (ARMORER / "fonts" / file).is_file():
        raise SystemExit(f"no font {file}")
FOLDER.mkdir(parents=True, exist_ok=True)
(FOLDER / "plate.html").write_text(
    '<!doctype html><html lang="en"><meta charset="utf-8"><title>The colours of Armorer</title>'
    f'<link rel="stylesheet" href="{(ARMORER / "tokens/generated/armorer.css").as_uri()}"><style>{faces}'
    "body{margin:0}section{position:absolute;top:0;overflow:hidden;background:var(--color-surface-page);"
    "color:var(--color-text-primary)}"
    "p{position:absolute;margin:0;font:400 18px/26px Inter;white-space:nowrap}"
    ".title{font:500 32px/40px Barlow}.head{font-weight:600}"
    f".step{{width:{SIZE}px;text-align:center;color:var(--color-text-secondary)}}"
    ".between{color:var(--color-text-secondary)}"
    f"i{{position:absolute;box-sizing:border-box;width:{SIZE}px;height:{SIZE}px;"
    "border:1px solid var(--color-border-control)}"
    ".held{outline:3px solid var(--color-text-primary);outline-offset:-1px}"
    ".key{width:18px;height:18px;border:0}"
    f"</style>{''.join(marks)}</html>\n"
)
plate = FOLDER / "palette.png"
subprocess.run(
    [
        *(
            BROWSER,
            "--no-sandbox",
            "--hide-scrollbars",
            "--allow-file-access-from-files",
        ),
        *(
            f"--force-device-scale-factor={SCALE}",
            f"--window-size={WIDTH},{HEIGHT}",
        ),
        *("--virtual-time-budget=4000", f"--screenshot={plate}"),
        (FOLDER / "plate.html").as_uri(),
    ],
    check=True,
    capture_output=True,
)
image = Image.open(plate).convert("RGB")
if image.size != (WIDTH * SCALE, HEIGHT * SCALE):
    raise SystemExit(f"the plate is {image.size}")
wrong = 0
for left, top, components, key in places:
    drawn = image.getpixel((left * SCALE, top * SCALE))
    if any(abs(one - other) > 1 for one, other in zip(drawn, seen(components))):
        wrong += 1
        print(
            f"{'.'.join(map(str, key))} is drawn {drawn}, its token gives {seen(components)}"
        )
for name, left in (("light", 6), ("dark", WIDTH // 2 + 6)):
    print(
        f"the ground in {name} is #%02X%02X%02X"
        % image.getpixel((left * SCALE, 6 * SCALE))
    )
print(
    f"{len(places)} colours read back, {wrong} wrong; before {len(was)}, now {len(now)}"
)
sys.exit(bool(wrong))
