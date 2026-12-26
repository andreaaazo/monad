# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Try two ways to refuse a title that denies or multiplies its own two words.

The simple way: a title is its two words and one complement, so nothing stands
before them. The closed list: the patterns of the schema, as it ships them. Each is
tried on every title of the signed results, of the examples and of the cases, and on
false ones: LISTED, written with the list or for it, and OUTSIDE, which a trial and a
critic found and no list has. A third way, not built, has the thing in a field of its
own, which the data places: the honest titles that it could not say are counted, those
that name no thing first, or first after a complement. To run it: two_ways.py <armorer>
"""

import json
import pathlib
import re
import sys

SIGNED = ".ai-docs/reports/systems/2026-12-24-data-foundations-3/source/src"
LISTED = (
    "monados is not [slower|faster]",
    "Without monados a file is read [slower|faster]",
    "Without monados, a file is read [slower|faster]",
    "monados is ten times [slower|faster]",
    "monados takes hardly [more|less] time than NixOS default",
    "monados isn't [slower|faster]",
    "monados takes half [more|less] time",
    "monados is tenfold [slower|faster]",
    "None of the two is [slower|faster]",
    "monados is almost [slower|faster]",
    "monados is ten-times [slower|faster]",
    "monados takes a third [more|less] time than NixOS default",
    "monados takes ten percent [more|less] time than NixOS default",
    "monados is an order of magnitude [slower|faster]",
)
OUTSIDE = (
    "monados is far from [slower|faster]",
    "monados is anything but [slower|faster]",
    "monados is no-longer [slower|faster]",
    "monados is [slower|faster] by a factor of ten",
    "monados is much [slower|faster]",
    "monados is [slower|faster] in every run",
    "Except with monados, a clock is set [slower|faster]",
    "Without it, a clock is set [slower|faster]",
)
NAMES = ("monados", "NixOS")


def titles(value: object) -> list:
    """Give each title that holds of a value, however deep."""
    found = []
    if isinstance(value, dict):
        title = value.get("title")
        if isinstance(title, dict) and isinstance(title.get("holds"), str):
            found.append(title["holds"])
        found += [one for part in value.values() for one in titles(part)]
    elif isinstance(value, list):
        found += [one for part in value for one in titles(part)]
    return found


def names_of(value: object) -> set:
    """Give each name of a thing or of a series of a value, however deep."""
    found = set()
    if isinstance(value, dict):
        for one in (value.get("things") or []) + (value.get("series") or []):
            if isinstance(one, dict):
                found |= {one.get(key) for key in ("name", "said", "short")}
        for key, part in value.items():
            if re.fullmatch(r"/things/\d/(name|said|short)", key):
                found.add(part)
            found |= names_of(part)
    elif isinstance(value, list):
        for part in value:
            found |= names_of(part)
    return {name.replace("\u00a0", " ") for name in found if name}


def rows(path: pathlib.Path) -> list:
    """Read a file of one record on each line."""
    return [json.loads(line) for line in path.read_text().splitlines()]


def taken(row: dict) -> list:
    """Give the titles that a case of the contract puts in place."""
    places = {row["at"]: row.get("to"), **(row.get("with") or {})}
    found = [
        text
        for place, text in places.items()
        if place == "/title/holds" and isinstance(text, str)
    ]
    return found + titles({"title": places.get("/title")})


def main() -> None:
    """Count the titles that each way takes, and the false ones that it lets pass."""
    armorer = pathlib.Path(sys.argv[1])
    parts = json.loads((armorer / "results/result.schema.json").read_text())
    parts = parts["definitions"]
    refused = parts["title"]["properties"]["holds"]["not"]["anyOf"]
    denies, without = (
        re.compile(
            next(rule[key] for rule in rules if word in rule.get(key, ""))
        )
        for rules, key, word in (
            ([parts["denies"]], "pattern", "[Nn][Oo][Tt]"),
            (refused, "pattern", "[Ww][Ii][Tt][Hh][Oo][Uu][Tt]"),
        )
    )
    signed = [
        json.loads((armorer / SIGNED / f"{name}.json").read_text())
        for name in ("cases", "states", "every")
    ]
    lists = armorer / "internal/result/testdata"
    kept = armorer / "results/testdata"
    examples = json.loads((kept / "examples.json").read_text())
    listed = rows(lists / "pieces.jsonl") + rows(lists / "sentences.jsonl")
    sources = [signed, examples, listed]
    sources += [rows(kept / "titles.jsonl"), rows(kept / "taken.jsonl")]
    groups = {
        "signed": titles(signed) + titles(rows(kept / "titles.jsonl")),
        "of the examples": titles(examples),
        "of the cases": [
            one for row in rows(kept / "taken.jsonl") for one in taken(row)
        ]
        + titles(listed),
    }

    def simple(title: str) -> bool:
        return re.fullmatch(r"\[[^\]]+\]( [^\[]+)?", title) is not None

    def closed(title: str) -> bool:
        said = re.match(r"(?i)without ([^,]*),", title)
        return not (
            denies.search(title)
            or without.search(title)
            or (said and any(name in said[1] for name in NAMES))
        )

    for words, rule in (
        ("the simple way", simple),
        ("the closed list", closed),
    ):
        for group, found in groups.items():
            each = sorted(set(found))
            lost = [one for one in each if not rule(one)]
            passed = len(each) - len(lost)
            print(f"{words}: {passed} of {len(each)} {group} pass")
            if passed:
                print(*(f"  refused: {one}\n" for one in lost), sep="", end="")
        for sort, ones in (("listed", LISTED), ("outside", OUTSIDE)):
            false = [one for one in ones if rule(one)]
            print(
                f"{words}: {len(false)} of {len(ones)} false ones pass, {sort}",
                *false,
                sep="\n  ",
            )
    honest = sorted({one for found in groups.values() for one in found})
    each = "|".join(re.escape(name) for name in names_of(sources))
    for words, start in (("first", ""), ("after a complement", "([^\\[]*, )?")):
        apart = re.compile(f"(?i){start}({each})[ ,][^\\[]*\\[")
        lost = [
            one for one in honest if not apart.match(one.replace("\u00a0", " "))
        ]
        signed_lost = sum(one in groups["signed"] for one in lost)
        print(
            f"the thing apart, {words}: {len(lost)} of {len(honest)} not said, "
            f"{signed_lost} of them signed",
            *lost,
            sep="\n  ",
        )


if __name__ == "__main__":
    main()
