# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import math
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
OUT = Path(sys.argv[1])
MAIN = Path(sys.argv[2])
ROLES = json.loads((HERE / "roles.json").read_text())
COLOUR = json.loads((MAIN / "armorer.resolver.json").read_text())
MODIFIERS = COLOUR["modifiers"]
KEY = "io.github.andreaaazo.armorer"
SCHEMA = "https://www.designtokens.org/schemas/2025.10/"
FACES = {
    "Barlow": "barlow",
    "Inter": "inter",
    "Literata": "literata",
    "JetBrains Mono": "jetbrains-mono",
}
STACKS = {
    "Barlow": "sans-serif",
    "Inter": "sans-serif",
    "Literata": "serif",
    "JetBrains Mono": "monospace",
}
WEIGHTS = {400: "regular", 500: "medium", 600: "semibold"}
WORDS = {
    "body": "Running text: what explains.",
    "claim.2": "A measured result with a proof of two lines: as tall as they are, never taller.",
    "claim.3": "A measured result with a proof of three lines: as tall as they are, never taller.",
    "claim.4": "A measured result with a proof of four lines: as tall as they are, never taller.",
    "code": "Commands, paths, names and values as a machine writes them.",
    "data": "Figures to compare: tables and dates, each digit as wide as the next.",
    "heading": "The name of a part of a page, of a group or of a row.",
    "label": "The name of a small thing: a control, a column, a state, a byline. The only role that may take the secondary ink.",
    "name": "The name that opens a page of Brand or a CV: of a person or of an idea.",
    "proof": "What a claim rests on: what was measured, on how many samples, in which conditions and with which limits.",
    "strong": "The words a reader looks for inside running text, and the name of a part inside a part.",
    "title": "The name of a whole: a page, a task, a work.",
    "voice": "The author in person: a quote, a thesis, an opening, a judgement.",
}
SETTINGS = {
    "claim": {
        "figures": "proportional",
        "trim": "cap alphabetic",
        "wordSpacing": -0.1,
    },
    "code": {"ligatures": "none"},
    "data": {"figures": "tabular"},
    "proof": {"trim": "cap alphabetic"},
    "title": {"wrap": "balance"},
}


def plain(number: float) -> float | int:
    return int(number) if number == int(number) else number


def dimension(value: float, unit: str) -> dict:
    return {
        "unit": unit,
        "value": plain(round(value / 16 if unit == "rem" else value, 6)),
    }


def token(role: str, step: list, unit: str) -> dict:
    face = ROLES["roles"][role]
    size, line, tracking, ink = step
    path = role.replace("-", ".")
    settings = SETTINGS.get(role.split("-")[0], {})
    return {
        "$description": WORDS[path],
        "$extensions": {KEY: {"ink": f"color.text.{ink}", **settings}},
        "$value": {
            "fontFamily": f"{{primitive.family.{FACES[face['family']]}}}",
            "fontSize": dimension(size, unit),
            "fontWeight": f"{{primitive.weight.{WEIGHTS[face['weight']]}}}",
            "letterSpacing": dimension(size * tracking, unit),
            "lineHeight": plain(round(line / size, 4)),
        },
    }


def tree(steps: dict, unit: str) -> dict:
    group: dict = {}
    for role, step in steps.items():
        if not isinstance(step, list):
            continue
        at = group
        *over, last = role.split("-")
        for part in over:
            at = at.setdefault(part, {})
        at[last] = token(role, step, unit)
    return {
        "$schema": SCHEMA + "format.json",
        "type": {"$type": "typography", **group},
    }


def write(path: str, data: dict) -> None:
    file = OUT / path
    file.parent.mkdir(parents=True, exist_ok=True)
    file.write_text(
        json.dumps(data, indent=2, sort_keys=True, ensure_ascii=False) + "\n"
    )


media = ROLES["media"]
for medium, steps in media.items():
    if medium != "narrow":
        size, line, *_ = steps["body"]
        for lines in (2, 3, 4):
            most = math.floor(((lines - 1) * line + size * 1490 / 2048) / 0.7)
            here = steps[f"claim-{lines}"][0]
            print(
                medium,
                f"claim.{lines}",
                here,
                "the formula" if here == most else f"below its formula, {most}",
            )
write(
    "type.tokens.json",
    {
        **tree(media["window"], "rem"),
        "primitive": {
            "family": {
                "$type": "fontFamily",
                **{FACES[f]: {"$value": [f, STACKS[f]]} for f in FACES},
            },
            "weight": {
                "$type": "fontWeight",
                **{WEIGHTS[w]: {"$value": w} for w in WEIGHTS},
            },
        },
    },
)
write(
    "context/product.tokens.json",
    tree(media["window"]["contexts"]["product"], "rem"),
)
brand = json.loads((MAIN / "context/brand.tokens.json").read_text())
write(
    "context/brand.tokens.json",
    {**brand, **tree(media["window"]["contexts"]["brand"], "rem")},
)
narrow = {**media["narrow"], "title": media["window"]["title"]}
write("medium/narrow.tokens.json", tree(narrow, "rem"))
for medium in ("sheet", "slide", "cover"):
    write(f"medium/{medium}.tokens.json", tree(media[medium], "px"))
files = lambda *names: [{"$ref": n} for n in names]
write(
    "armorer.resolver.json",
    {
        "$schema": SCHEMA + "resolver.json",
        "description": "The tokens of Armorer: the primitives and the type, then the appearance, then the context of the view, then the medium.",
        "modifiers": {
            "context": {
                "contexts": {
                    "brand": files(
                        "theme/dark.tokens.json", "context/brand.tokens.json"
                    ),
                    "evidence": [],
                    "product": files("context/product.tokens.json"),
                },
                "default": "evidence",
                "description": MODIFIERS["context"]["description"]
                + " It also doses the title.",
            },
            "medium": {
                "contexts": {
                    "cover": files("medium/cover.tokens.json"),
                    "narrow": files("medium/narrow.tokens.json"),
                    "sheet": files("medium/sheet.tokens.json"),
                    "slide": files("medium/slide.tokens.json"),
                    "wide": [],
                },
                "default": "wide",
                "description": "What the text is read on: a wide or a narrow window, a sheet of A4, a slide of 1920 by 1080 or a cover of 1200 by 630.",
            },
            "theme": {
                "contexts": {
                    "dark": files("theme/dark.tokens.json"),
                    "light": files("theme/light.tokens.json"),
                },
                "default": "light",
                "description": MODIFIERS["theme"]["description"],
            },
        },
        "name": "Armorer",
        "resolutionOrder": files(
            "#/sets/primitive",
            "#/sets/type",
            "#/modifiers/theme",
            "#/modifiers/context",
            "#/modifiers/medium",
        ),
        "sets": {
            "primitive": {
                "description": COLOUR["sets"]["primitive"]["description"],
                "sources": files(
                    "primitive.tokens.json", "generated/neutral.tokens.json"
                ),
            },
            "type": {
                "description": "The faces, the weights and the roles of the text, for a wide window.",
                "sources": files("type.tokens.json"),
            },
        },
        "version": "2025.10",
    },
)
