# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import re
from collections import Counter
from pathlib import Path
from typing import TypedDict

MEBIBYTE = 1 << 20
MARGIN = 0.05
LISTED = 10
SMALL = f"the packages under {LISTED} MiB"
FILE = "tests/sizes.json"


class Size(TypedDict):
    mebibytes: int
    packages: dict[str, int]


class Weighed(TypedDict):
    name: str
    kept: Size
    contents: list[tuple[str, int]]


def package(name: str) -> str:
    return re.split(r"-(?=\d)", name, maxsplit=1)[0]


def size(weighed: Weighed) -> Size:
    each: Counter[str] = Counter()
    for name, held in weighed["contents"]:
        each[package(name)] += held
    packages: Counter[str] = Counter()
    for name, held in each.items():
        packages[name if held >= LISTED * MEBIBYTE else SMALL] += held
    return {
        "mebibytes": round(packages.total() / MEBIBYTE),
        "packages": {
            name: round(packages[name] / MEBIBYTE) for name in sorted(packages)
        },
    }


def grown(found: dict[str, int], kept: dict[str, int]) -> list[str]:
    more = {name: held - kept.get(name, 0) for name, held in found.items()}
    return [
        f"{name} {found[name]}, not {kept[name]}"
        if name in kept
        else f"{name} {found[name]}, not listed before"
        for name in sorted(more, key=lambda name: (-more[name], name))
        if more[name] > 0
    ]


def too_heavy(weighed: Weighed) -> str:
    name, kept = weighed["name"], weighed["kept"]
    mebibytes = sum(held for _, held in weighed["contents"]) / MEBIBYTE
    if mebibytes <= kept["mebibytes"] * (1 + MARGIN):
        return ""
    found = size(weighed)
    more = "; ".join(grown(found["packages"], kept["packages"]))
    return (
        f"{name} weighs {mebibytes:.0f} MiB,"
        f" {mebibytes / kept['mebibytes'] - 1:.0%} more than the"
        f" {kept['mebibytes']} of {FILE}, which lets it grow by {MARGIN:.0%}."
        f" What grew, in MiB: {more}."
        f" Take away what nobody needs, or write its new size in {FILE}:\n"
        f'"{name}": {json.dumps(found, indent=2)}'
    )


def weigh(weighed: str) -> None:
    if message := too_heavy(
        json.loads(Path(weighed).read_text(encoding="utf-8"))
    ):
        raise AssertionError(message)
