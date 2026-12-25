# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed faults in the corrected drafts, one at a time, and say which test catches each.

faults.py SOURCE SCRATCH RUN DRAFT: SOURCE is armorer/ with the drafts laid on it, SCRATCH a new
folder, RUN a program that runs a command in a folder with the pinned tools, RUN FOLDER COMMAND,
and DRAFT is narrow, over narrow.diff alone, or, over the three, type, or members, which changes
each member of each style alone.
"""

import json
import re
import shutil
import subprocess
import sys
from collections.abc import Callable, Iterator
from concurrent.futures import ThreadPoolExecutor
from functools import reduce
from pathlib import Path
from queue import Queue
from typing import Any

Data = dict[str, Any]
Edit = tuple[str, Callable[[str], str]]
Fault = tuple[str, list[Edit]]

KEY = "io.github.andreaaazo.armorer"
WORKERS = 4
DOCUMENT = "tokens/armorer.resolver.json"
VIEWS = "tokens/generated/armorer.views.json"
VIEWS_SCHEMA = "tokens/armorer.views.schema.json"
PAIRS = "tokens/contrast.json"
PAIRS_SCHEMA = "tokens/contrast.schema.json"
EXTENSIONS = "tokens/extensions.schema.json"
PRIMITIVES = "tokens/primitive.tokens.json"
WIDE = "tokens/type.tokens.json"
NARROW = "tokens/medium/narrow.tokens.json"
SHEET = "tokens/medium/sheet.tokens.json"
SLIDE = "tokens/medium/slide.tokens.json"
COVER = "tokens/medium/cover.tokens.json"
PRODUCT = "tokens/context/product.tokens.json"
BRAND = "tokens/context/brand.tokens.json"
MAIN = "cmd/generate/main.go"
WRITER = "internal/css/css.go"
VALUES = "internal/css/values.go"
LEAST = "internal/contrast/least.go"
SIGNED = "tokens/type_test.go"
TABLE = "tokens/tokens_test.go"
READ = ("body", "code", "data", "label", "proof", "strong")
COLOUR = '{"color": {"$type": "color", "surface": {"raised": {"$description": "x", "$value": "%s"}}}}'
OLD_WORDS = (
    "For the rest take wide, unless the window is under 75 rem, which is 1200 CSS pixels where "
    "the text of the browser or of the system is 16: then take narrow."
)
NEW_WORDS = "For the rest take wide."


def text(file: str, old: str, new: str) -> Edit:
    """Replace a text that the file holds."""

    def edit(content: str) -> str:
        if old not in content:
            message = f"{file} does not hold {old!r}"
            raise ValueError(message)
        return content.replace(old, new)

    return file, edit


def data(file: str, change: Callable[[Data], object]) -> Edit:
    """Change the data of a JSON file."""

    def edit(content: str) -> str:
        held = json.loads(content)
        change(held)
        return json.dumps(held, indent=2, ensure_ascii=False) + "\n"

    return file, edit


def whole(file: str, content: str) -> Edit:
    """Write a file that may not be there."""
    return file, lambda _: content


def at(held: Data, path: str) -> Data:
    """Give the object at a path."""
    return reduce(lambda node, part: node[part], path.split("."), held)


def value(file: str, path: str, **members: float | str) -> Edit:
    """Change members of the value of a style."""

    def change(held: Data) -> None:
        style = at(held, path)["$value"]
        for name, new in members.items():
            if isinstance(style[name], dict):
                style[name]["value"] = new
            else:
                style[name] = new

    return data(file, change)


def ink(file: str, path: str, name: str) -> Edit:
    """Change the ink of a style."""
    return data(
        file, lambda held: at(held, path)["$extensions"][KEY].update(ink=name)
    )


def words(file: str, path: str, old: str, new: str) -> Edit:
    """Change words of a description."""

    def change(held: Data) -> None:
        token = at(held, path)
        if old not in token["$description"]:
            message = f"{path} does not say {old!r}"
            raise ValueError(message)
        token["$description"] = token["$description"].replace(old, new)

    return data(file, change)


def everywhere(path: str, old: str, new: str) -> list[Edit]:
    """Change words of a description in each file that holds a style."""
    files = [WIDE, SHEET, SLIDE, COVER]
    if path in {"type.claim.3", "type.claim.4"}:
        files.append(NARROW)
    return [words(file, path, old, new) for file in files]


def rows(file: str, size: float, line: float, old: str, new: str) -> list[Edit]:
    """Change what is read in a medium, and its signed row."""
    edits = [
        value(file, f"type.{role}", fontSize=size, lineHeight=line)
        for role in READ
    ]
    return [*edits, text(SIGNED, old, new)]


def contexts(held: Data) -> Data:
    """Give the values of the choice medium."""
    return held["modifiers"]["medium"]["contexts"]


def narrow_names(target: str) -> list[Edit]:
    """Give a colour to a narrow window alone, with its signed row."""
    return [
        whole(NARROW, COLOUR % ("{" + target + "}")),
        data(
            DOCUMENT,
            lambda held: contexts(held).update(
                narrow=[{"$ref": "medium/narrow.tokens.json"}]
            ),
        ),
        text(
            TABLE,
            "\tfor path, pixels := range signedMeasures()[shown.medium] {",
            '\tif shown.medium == "narrow" {\n\t\ttokens["color.surface.raised"] = dtcg.Token{\n'
            f'\t\t\tPath: "color.surface.raised", Alias: "{target}", '
            f'Value: tokens["{target}"].Value,\n\t\t}}\n\t}}\n\n'
            "\tfor path, pixels := range signedMeasures()[shown.medium] {",
        ),
    ]


def drop_view(held: Data) -> None:
    """Take one narrow view out of the file."""
    index = next(
        index
        for index, view in enumerate(held["views"])
        if view["input"]["medium"] == "narrow"
    )
    held["views"].pop(index)


def without_rules(token: str, weight: int | None) -> Edit:
    """Take the rules of a text out of the pairs."""

    def change(held: Data) -> None:
        held["rules"] = [
            rule
            for rule in held["rules"]
            if rule["token"] != token
            or rule["use"] != "text"
            or weight not in {None, rule["weight"]}
        ]

    return data(PAIRS, change)


def narrow_faults() -> Iterator[Fault]:
    """Give the faults of the first increment."""
    enum = '                  "narrow",\n'
    yield (
        "narrow gone from the document",
        [data(DOCUMENT, lambda held: contexts(held).pop("narrow"))],
    )
    yield (
        "narrow gone from the schema of the views",
        [text(VIEWS_SCHEMA, enum, "")],
    )
    yield (
        "narrow gone from the schema of the pairs",
        [text(PAIRS_SCHEMA, "  " + enum, "")],
    )
    yield (
        "the rule of a reader gone from the schema",
        [text(VIEWS_SCHEMA, OLD_WORDS, NEW_WORDS)],
    )
    yield (
        "the rule of a reader gone from README",
        [text("README.md", OLD_WORDS, NEW_WORDS)],
    )
    for file in ("README.md", VIEWS_SCHEMA):
        yield (
            f"another width in {file}",
            [
                text(
                    file,
                    "under 75 rem, which is 1200",
                    "under 80 rem, which is 1280",
                )
            ],
        )
    yield (
        "another width in the document",
        [text(DOCUMENT, "a window under 75 rem;", "a window under 80 rem;")],
    )
    yield (
        "narrow unsaid in the document",
        [text(DOCUMENT, " narrow, a window under 75 rem;", "")],
    )
    yield (
        "narrow gone from the changelog",
        [text("CHANGELOG.md", "`narrow`, a window under 75 rem;", "")],
    )
    yield (
        "the line of the change of wide gone",
        [
            text(
                "CHANGELOG.md",
                "- `wide`, of the choice",
                "- This, of the choice",
            )
        ],
    )
    yield (
        "another width in the changelog",
        [
            text(
                "CHANGELOG.md",
                "a window under 75 rem;",
                "a window under 80 rem;",
            )
        ],
    )
    yield (
        "wide and narrow swapped in the changelog",
        [
            text(
                "CHANGELOG.md",
                "`wide`, a window of 75 rem or more",
                "`wide`, a window under 75 rem",
            ),
            text(
                "CHANGELOG.md",
                "`narrow`, a window under 75 rem",
                "`narrow`, a window over 75 rem",
            ),
        ],
    )
    yield (
        "a value that narrow changes is dropped unseen",
        [
            text(
                VALUES,
                'sheet.Width == "" {\n\t\t\treturn nil',
                'sheet.Width == "." {\n\t\t\treturn nil',
            ),
        ],
    )
    yield (
        "one context alone changes a value unseen",
        [
            text(
                VALUES,
                "if medium == screen || held",
                'if medium == screen || context != "loud" && context != "cave" && held',
            ),
        ],
    )
    yield (
        "a colour that narrow changes is dropped unseen",
        [
            text(
                WRITER,
                'if sheet.Narrow != "" && ',
                'if sheet.Width != "" && ',
            ),
        ],
    )
    yield (
        "a width is asked for where nothing changes",
        [
            text(
                VALUES,
                'if sheet.Width == "" {\n\t\treturn "", nil',
                'if sheet.Narrow == "" {\n\t\treturn "", nil',
            ),
        ],
    )
    yield (
        "the writer is not told of narrow",
        [
            text(
                MAIN,
                "Narrow: narrowName, ",
                "",
            ),
        ],
    )
    yield (
        "narrow left out before the writer sees it",
        [
            text(
                MAIN,
                "{coverName, slideName}",
                "{coverName, narrowName, slideName}",
            ),
        ],
    )
    yield (
        "narrow left out, and the writer not told",
        [
            text(
                MAIN,
                "Narrow: narrowName, ",
                "",
            ),
            text(
                MAIN,
                "{coverName, slideName}",
                "{coverName, narrowName, slideName}",
            ),
        ],
    )
    yield (
        "the screen is a word, not the default",
        [
            text(
                MAIN,
                "Screen: defaultOf(document, mediumName)",
                'Screen: "wide"',
            ),
        ],
    )
    yield (
        "a slide drawn by the style sheet",
        [
            text(
                MAIN,
                "{coverName, slideName}",
                "{coverName}",
            ),
        ],
    )
    yield (
        "narrow by default",
        [
            data(
                DOCUMENT,
                lambda held: held["modifiers"]["medium"].update(
                    default="narrow"
                ),
            )
        ],
    )
    yield (
        "narrow takes the file of a sheet",
        [
            data(
                DOCUMENT,
                lambda held: contexts(held).update(
                    narrow=[{"$ref": "medium/sheet.tokens.json"}]
                ),
            )
        ],
    )
    yield "a view of narrow lost from the file", [data(VIEWS, drop_view)]
    yield (
        "narrow lost from the views of the tests",
        [text(TABLE, '"wide", "narrow", "sheet"', '"wide", "sheet"')],
    )
    yield (
        "a colour of narrow alone, with its row",
        narrow_names("color.surface.pressed"),
    )


def size_faults() -> Iterator[Fault]:
    """Give the sizes and the lines that are wrong with their signed row."""
    yield (
        "claim.4 taller than its proof",
        [
            value(WIDE, "type.claim.4", fontSize=8.6875),
            text(
                SIGNED,
                '"claim.4", "display", 8.625',
                '"claim.4", "display", 8.6875',
            ),
        ],
    )
    yield (
        "claim.3 shorter than its proof",
        [
            value(WIDE, "type.claim.3", fontSize=6),
            text(
                SIGNED, '"claim.3", "display", 6.125', '"claim.3", "display", 6'
            ),
        ],
    )
    yield (
        "the claims of a sheet a pixel larger",
        [
            *(
                value(SHEET, f"type.claim.{lines}", fontSize=53)
                for lines in "234"
            ),
            text(SIGNED, '"display", 52, 1', '"display", 53, 1'),
        ],
    )
    for size in (158, 157):
        yield (
            f"a claim that is not clear at {size} px, a win has 158",
            [
                value(COVER, "type.claim.unclear", fontSize=size),
                text(SIGNED, '"display", 112, 1', f'"display", {size}, 1'),
            ],
        )
    wide = '{read, "primary", 1.125, 1.5556, 0}'
    for name, size, line in (
        ("at 17 px", 1.0625, 1.647),
        ("of 0", 0, 1.5556),
        ("under 0", -1.125, 1.5556),
        ("on lines of 26 px", 1.125, 1.4444),
    ):
        yield (
            f"the text of a window {name}",
            rows(
                WIDE,
                size,
                line,
                wide,
                f'{{read, "primary", {size}, {line}, 0}}',
            ),
        )
    yield (
        "the text of a sheet at 15 px",
        rows(
            SHEET,
            15,
            1.6667,
            '{read, "primary", 16, 1.5625, 0}',
            '{read, "primary", 15, 1.6667, 0}',
        ),
    )
    yield (
        "the text of a cover at 54 px",
        [
            value(COVER, "type.voice", fontSize=54, lineHeight=1.2963),
            *rows(
                COVER,
                54,
                1.2963,
                '"primary", 56, 1.25, 0',
                '"primary", 54, 1.2963, 0',
            ),
        ],
    )
    yield (
        "a line of no whole pixel",
        [
            value(WIDE, "type.voice", lineHeight=1.51),
            text(
                SIGNED,
                '"voice", "primary", 1.5, 1.5,',
                '"voice", "primary", 1.5, 1.51,',
            ),
        ],
    )
    for name, line in (("off the pixel", 1.19), ("on 24 px again", 1.1429)):
        yield (
            f"the heading of a sheet {name}",
            [
                value(SHEET, "type.heading", lineHeight=line),
                text(SIGNED, "21, 1.1905, 0", f"21, {line}, 0"),
            ],
        )
    yield (
        "a heading tighter than its face",
        [
            value(WIDE, "type.heading", letterSpacing=-0.01),
            text(
                SIGNED,
                '"heading", "primary", 1.5, 1.1667, 0}',
                '"heading", "primary", 1.5, 1.1667, -0.01}',
            ),
        ],
    )


def ink_faults() -> Iterator[Fault]:
    """Give the inks, the faces and the words that are wrong with their signed row."""
    yield (
        "the title of a slide in the ink of small text",
        [
            ink(SLIDE, "type.title", "color.text.primary"),
            text(SIGNED, '"title", "display", 60', '"title", "primary", 60'),
        ],
    )
    yield (
        "the heading of a slide in the ink of large text",
        [
            ink(SLIDE, "type.heading", "color.text.display"),
            text(
                SIGNED, '"heading", "primary", 48', '"heading", "display", 48'
            ),
        ],
    )
    yield (
        "the names of a cover in the ink of large text",
        [
            *(
                ink(COVER, f"type.{role}", "color.text.display")
                for role in ("name", "title")
            ),
            text(SIGNED, '"name title", "primary"', '"name title", "display"'),
        ],
    )
    yield (
        "an ink that is no token",
        [
            ink(WIDE, "type.heading", "color.text.heading"),
            text(
                SIGNED, '"heading", "primary", 1.5', '"heading", "heading", 1.5'
            ),
        ],
    )
    yield (
        "a label at the weight of what is read",
        [
            value(WIDE, "type.label", fontWeight="{primitive.weight.regular}"),
            text(
                SIGNED,
                '{roles: "label", family: inter, weight: 500}',
                '{roles: "label", family: inter, weight: 400}',
            ),
        ],
    )
    yield (
        "a family written as a value",
        [value(WIDE, "type.body", fontFamily=["Inter", "sans-serif"])],
    )
    yield (
        "a weight written as a value",
        [value(WIDE, "type.body", fontWeight=400)],
    )
    also = (
        "It may also take color.text.secondary, color.text.disabled, color.text.inverse or the "
        "ink of a state."
    )
    yield "a label that names no ink", everywhere("type.label", " " + also, "")
    yield (
        "a label that promises one ink more",
        everywhere(
            "type.label",
            "color.text.inverse",
            "color.text.inverse, color.text.disabled",
        ),
    )
    yield (
        "a strong word that takes no state",
        everywhere(
            "type.strong", " A word that names a state may take its ink.", ""
        ),
    )
    yield (
        "a body that promises a state",
        everywhere(
            "type.body", "Running text: what explains.", "The ink of a state."
        ),
    )
    yield (
        "a body with other words on a slide",
        [words(SLIDE, "type.body", "Running text: what", "What")],
    )
    yield (
        "words that name a style that is not",
        everywhere("type.body", "Running text", "As type.text"),
    )
    lines = "never taller than they are"
    for name, old, new in (
        ("as tall again", lines, "as tall as they are"),
        ("of other lines", " lines:", " or five lines:"),
    ):
        yield (
            f"claims {name}",
            [
                edit
                for number in "234"
                for edit in everywhere(f"type.claim.{number}", old, new)
            ],
        )
    yield (
        "a claim of three lines that says four",
        everywhere("type.claim.3", "three", "four"),
    )
    yield (
        "Barlow by another name",
        [
            data(
                PRIMITIVES,
                lambda held: at(held, "primitive.family.barlow").update(
                    {"$value": ["Barlow Condensed", "sans-serif"]}
                ),
            ),
            text(
                SIGNED,
                '"Barlow", "sans-serif"',
                '"Barlow Condensed", "sans-serif"',
            ),
        ],
    )
    yield (
        "a face that the project does not ship",
        [
            data(
                PRIMITIVES,
                lambda held: at(held, "primitive.family").update(
                    arial={
                        "$description": "A face.",
                        "$value": ["Arial", "sans-serif"],
                    }
                ),
            ),
            text(
                SIGNED,
                '"primitive.family.barlow": ',
                '"primitive.family.arial": dtcg.FontFamily{"Arial", "sans-serif"},\n'
                '\t\t"primitive.family.barlow": ',
            ),
        ],
    )


def name_faults() -> Iterator[Fault]:
    """Give the faults of the names, of the files and of the pairs."""
    yield (
        "a style in a theme",
        [
            data(
                "tokens/theme/light.tokens.json",
                lambda held: held.update(type={"$type": "typography"}),
            )
        ],
    )
    yield (
        "styles with no type",
        [data(WIDE, lambda held: held["type"].pop("$type"))],
    )
    yield (
        "a style with no row",
        [
            data(
                WIDE,
                lambda held: held["type"].update(note=held["type"]["body"]),
            )
        ],
    )
    yield (
        "a style named by its size",
        [
            data(
                WIDE,
                lambda held: held["type"].update(small=held["type"]["body"]),
            ),
            text(SIGNED, 'const read = "body', 'const read = "small body'),
            text(SIGNED, '"body proof"', '"small body proof"'),
        ],
    )
    yield (
        "a style of the changelog that is not",
        [
            text(
                "CHANGELOG.md",
                "`type.data` and",
                "`type.note`, `type.data` and",
            )
        ],
    )
    yield (
        "a style that the changelog leaves out",
        [text("CHANGELOG.md", "`type.data` and", "and")],
    )
    for weight in (500, 600):
        yield (
            f"the pairs of an error at {weight} gone",
            [without_rules("color.state.error", weight)],
        )
    yield (
        "the pairs of an error gone, with their rows",
        [
            without_rules("color.state.error", None),
            (
                "tokens/contrast_test.go",
                lambda held: re.sub(
                    r'\n\t\t\{"state\.error", [^\n]* text, [^\n]*', "", held
                ),
            ),
        ],
    )
    yield (
        "the inverse at 600 again",
        [
            data(
                PAIRS,
                lambda held: [
                    rule.update(weight=600)
                    for rule in held["rules"]
                    if rule["token"] == "color.text.inverse"
                    and rule.get("weight") == 500
                ],
            )
        ],
    )
    yield (
        "an error a step paler in light",
        [
            text(
                "tokens/theme/light.tokens.json",
                "{primitive.chromatic.27.47}",
                "{primitive.chromatic.80.45}",
            )
        ],
    )
    for name in ("sheetName", "viewsName"):
        yield (
            f"the styles enter the file of {name}",
            [
                text(
                    MAIN,
                    name + ": {primitivePrefix, typePrefix}",
                    name + ": {primitivePrefix}",
                )
            ],
        )
    for name in ("sheetName", "viewsName"):
        yield (
            f"a group almost called type leaves the file of {name}",
            [
                text(
                    MAIN,
                    name + ": {primitivePrefix, typePrefix}",
                    name + ': {primitivePrefix, "type"}',
                )
            ],
        )
    yield (
        "an ink of a text that no style takes",
        [
            text(
                PAIRS,
                '"token": "color.text.placeholder"',
                '"token": "color.focus.ring"',
            )
        ],
    )
    yield (
        "a highlight as pale in dark as a hovered fill",
        [
            (
                "tokens/theme/dark.tokens.json",
                lambda held: re.sub(
                    r'("highlight": \{[^}]*"\$value": )"[^"]+"',
                    r'\1"{primitive.neutral.90}"',
                    held,
                ),
            )
        ],
    )
    for file, old, new in (
        ("README.md", "whose proof has three", "whose proof has four"),
        ("README.md", "for a proof of one", "for a proof of two"),
        ("README.md", "window of 1280", "window of 1440"),
        (
            "CHANGELOG.md",
            "Product and Brand have a larger",
            "Evidence has a larger",
        ),
        ("CHANGELOG.md", "the 36 px between", "the 40 px between"),
    ):
        yield f"{file} says {new!r}", [text(file, old, new)]
    for old, new in (
        ("90, 75, 70, 60, 60, 0}", "89, 75, 70, 60, 60, 0}"),
        ("90, 75, 70, 60, 60, 0}", "90, 74, 70, 60, 60, 0}"),
        ("90, 75, 70, 60, 60, 0}", "90, 75, 70, 60, 60, 60}"),
        ("\t\t{16, [", "\t\t{15, ["),
    ):
        yield f"the row of 16 px: {new.strip()}", [text(LEAST, old, new)]


def schema_faults() -> Iterator[Fault]:
    """Give the schema of the extensions with each keyword taken away."""

    def fault(name: str, change: Callable[[Data, Data], object]) -> Fault:
        return (
            f"schema: {name}",
            [
                data(
                    EXTENSIONS,
                    lambda held: change(held, held["properties"][KEY]),
                )
            ],
        )

    for keyword in ("additionalProperties", "required", "type"):
        yield fault(
            f"{keyword} of the object",
            lambda held, _, name=keyword: held.pop(name),
        )
    for keyword in ("additionalProperties", "minProperties", "type"):
        yield fault(
            f"{keyword} of our part",
            lambda _, part, name=keyword: part.pop(name),
        )
    for keyword in ("pattern", "type"):
        yield fault(
            f"{keyword} of the ink",
            lambda _, part, name=keyword: part["properties"]["ink"].pop(name),
        )
    yield fault(
        "the ink with an open end",
        lambda _, part: part["properties"]["ink"].update(
            pattern=part["properties"]["ink"]["pattern"][:-1]
        ),
    )
    yield fault(
        "the ink with an open start",
        lambda _, part: part["properties"]["ink"].update(
            pattern=part["properties"]["ink"]["pattern"][1:]
        ),
    )
    for member in ("figures", "ligatures", "trim", "wrap"):
        yield fault(
            f"any {member}",
            lambda _, part, name=member: [
                part["properties"][name].pop(keyword, None)
                for keyword in ("enum", "const")
            ],
        )
        yield fault(
            f"no {member}",
            lambda _, part, name=member: part["properties"].pop(name),
        )
        yield fault(
            f"no words of {member}",
            lambda _, part, name=member: (
                part["properties"][name].pop("$description", None)
                or part["properties"][name].pop("description")
            ),
        )
    yield fault(
        "a member more",
        lambda _, part: part["properties"].update(
            wordSpacing={"type": "number", "description": "x"}
        ),
    )


def styles_in(group: Data, path: str) -> Iterator[tuple[str, Data]]:
    """Give each style of a group with its path."""
    for name, held in group.items():
        if name.startswith("$") or not isinstance(held, dict):
            continue
        if "$value" in held:
            yield f"{path}.{name}", held
        else:
            yield from styles_in(held, f"{path}.{name}")


def member_faults(source: Path) -> Iterator[Fault]:
    """Change each member of each style, and each face and weight, alone."""

    def other(token: Data, name: str) -> None:
        style = token["$value"]
        if name == "fontWeight":
            style[name] = (
                "{primitive.weight.regular}"
                if "medium" in style[name]
                else "{primitive.weight.medium}"
            )
        elif name == "fontFamily":
            style[name] = (
                "{primitive.family.barlow}"
                if "inter" in style[name]
                else "{primitive.family.inter}"
            )
        elif name == "lineHeight":
            style[name] += 0.001
        else:
            style[name]["value"] += 0.001

    for file in (WIDE, PRODUCT, BRAND, NARROW, SHEET, SLIDE, COVER):
        for path, token in styles_in(
            json.loads((source / file).read_text())["type"], "type"
        ):
            parent, _, last = path.rpartition(".")
            for name in token["$value"]:
                yield (
                    f"{file} {path} {name}",
                    [
                        data(
                            file,
                            lambda held, path=path, name=name: other(
                                at(held, path), name
                            ),
                        )
                    ],
                )
            for name in token["$extensions"][KEY]:
                yield (
                    f"{file} {path} without {name}",
                    [
                        data(
                            file,
                            lambda held, path=path, name=name: at(held, path)[
                                "$extensions"
                            ][KEY].pop(name),
                        )
                    ],
                )
            yield (
                f"{file} {path} with no words",
                [
                    data(
                        file,
                        lambda held, path=path: at(held, path).pop(
                            "$description"
                        ),
                    )
                ],
            )
            yield (
                f"{file} {path} gone",
                [
                    data(
                        file,
                        lambda held, up=parent, name=last: at(held, up).pop(
                            name
                        ),
                    )
                ],
            )
    primitives = json.loads((source / PRIMITIVES).read_text())["primitive"]
    for group, new in (("family", ["Arial", "serif"]), ("weight", 450)):
        for name in primitives[group]:
            if name.startswith("$"):
                continue
            path = f"primitive.{group}.{name}"
            yield (
                f"{path} with no words",
                [
                    data(
                        PRIMITIVES,
                        lambda held, path=path: at(held, path).pop(
                            "$description"
                        ),
                    )
                ],
            )
            yield (
                f"{path} of another value",
                [
                    data(
                        PRIMITIVES,
                        lambda held, path=path, new=new: at(held, path).update(
                            {"$value": new}
                        ),
                    )
                ],
            )


def main() -> int:
    """Seed the faults of a draft and print what caught each."""
    source, scratch, run, draft = (
        Path(sys.argv[1]),
        Path(sys.argv[2]),
        sys.argv[3],
        sys.argv[4],
    )
    faults = {
        "narrow": lambda: [*narrow_faults()],
        "type": lambda: [
            *size_faults(),
            *ink_faults(),
            *name_faults(),
            *schema_faults(),
        ],
        "members": lambda: [*member_faults(source)],
    }[draft]()
    folders: Queue[Path] = Queue()
    for index in range(WORKERS):
        folder = scratch / f"copy-{index}"
        for part in ("cmd", "internal", "tokens", "scripts"):
            shutil.copytree(source / part, folder / part)
        for name in (
            "go.mod",
            "go.sum",
            "mise.toml",
            "mise.lock",
            "README.md",
            "CHANGELOG.md",
        ):
            shutil.copy(source / name, folder / name)
        (folder / "fonts").symlink_to(source / "fonts")
        folders.put(folder)
    packages = [
        "./tokens",
        "./cmd/generate",
        "./internal/contrast",
        "./internal/css",
    ]
    tests = [str(scratch / package.replace("/", "-")) for package in packages]
    for package, test in zip(packages, tests, strict=True):
        subprocess.run(
            [run, str(source), "go", "test", "-c", "-o", test, package],
            check=True,
        )

    def tried(folder: Path, edits: list[Edit]) -> tuple[int, str]:
        if any(file.endswith(".go") for file, _ in edits):
            command = [
                run,
                str(folder),
                "go",
                "test",
                "-skip",
                "Browser",
                *packages,
            ]
            ran = subprocess.run(
                command, capture_output=True, text=True, check=False
            )
            return ran.returncode, ran.stdout + ran.stderr
        status, output = 0, ""
        for package, test in zip(packages, tests, strict=True):
            only = "Token|Style|Claim|Text|Lines|Heading|Ink|Face|Extensions|Description"
            command = [test, "-test.skip", "Browser"]
            if draft == "members":
                command = [test, "-test.skip", "Browser", "-test.run", only]
            ran = subprocess.run(
                command,
                cwd=folder / package,
                capture_output=True,
                text=True,
                check=False,
            )
            status, output = (
                status or ran.returncode,
                output + ran.stdout + ran.stderr,
            )
        return status, output

    def seed(fault: Fault) -> tuple[bool, str]:
        name, edits = fault
        folder = folders.get()
        kept = {
            file: (folder / file).read_text()
            if (folder / file).exists()
            else None
            for file, _ in edits
        }
        for file, edit in edits:
            before = (
                (folder / file).read_text() if (folder / file).exists() else ""
            )
            (folder / file).write_text(edit(before))
        status, output = tried(folder, edits)
        for file, content in kept.items():
            if content is None:
                (folder / file).unlink()
            else:
                (folder / file).write_text(content)
        folders.put(folder)
        failed = sorted(
            set(re.findall(r"^--- FAIL: (\w+)", output, re.MULTILINE))
        )
        if status and not failed:
            message = f"{name} does not run: {output[:400]}"
            raise RuntimeError(message)
        return bool(
            failed
        ), f"{'caught' if failed else 'MISSED'} | {name} | {', '.join(failed)}"

    with ThreadPoolExecutor(WORKERS) as pool:
        results = list(pool.map(seed, faults))
    if draft == "members":
        alone = sum(
            row.endswith("| TestTokensAreTheSignedOnes") for _, row in results
        )
        print(*(row for caught, row in results if not caught), sep="\n")
        print(f"{alone} caught by the signed table alone")
    else:
        print(*(row.rstrip(" |") for _, row in results), sep="\n")
    print(f"{sum(caught for caught, _ in results)} caught of {len(results)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
