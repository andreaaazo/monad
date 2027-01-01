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


class Start(TypedDict):
    beside: int
    bytes: int
    host: str
    microcode: bool
    room: int
    versions: int


class Weighed(TypedDict):
    name: str
    kept: Size
    contents: list[tuple[str, int]]
    start: Start


def package(name: str) -> str:
    return re.split(r"-(?=\d)", name, maxsplit=1)[0]


def weights(weighed: Weighed) -> Counter[str]:
    each: Counter[str] = Counter()
    for name, held in weighed["contents"]:
        each[package(name)] += held
    return each


def size(weighed: Weighed) -> Size:
    packages: Counter[str] = Counter()
    for name, held in weights(weighed).items():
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


def not_listed(weighed: Weighed) -> dict[str, int]:
    return {
        name: round(held / MEBIBYTE)
        for name, held in weights(weighed).most_common()
        if name not in weighed["kept"]["packages"]
        and held > LISTED * MEBIBYTE * (1 + MARGIN)
    }


def wrong(weighed: Weighed) -> str:
    name, kept = weighed["name"], weighed["kept"]
    found = size(weighed)
    ratio = weights(weighed).total() / MEBIBYTE / kept["mebibytes"]
    weighs = (
        f"{name} weighs {found['mebibytes']} MiB, {abs(ratio - 1):.0%}"
        f" {'more' if ratio > 1 else 'less'} than the {kept['mebibytes']} of"
        f" {FILE}"
    )
    rewrite = (
        f"write its new size in {FILE}:\n"
        f'"{name}": {json.dumps(found, indent=2)}'
    )
    if ratio > 1 + MARGIN:
        more = "; ".join(grown(found["packages"], kept["packages"]))
        return (
            f"{weighs}, which lets it grow by {MARGIN:.0%}."
            f" What grew, in MiB: {more}."
            f" Take away what nobody needs, or {rewrite}"
        )
    if new := not_listed(weighed):
        return (
            f"{name} holds what {FILE} does not list."
            f" Take away what nobody needs, or list it there, in MiB:\n"
            f"{json.dumps(new, indent=2)}"
        )
    if ratio < 1 - MARGIN:
        return f"{weighs}: what it lost could come back unseen, so {rewrite}"
    return ""


def too_large(weighed: Weighed) -> str:
    start = weighed["start"]
    held = start["versions"] * start["bytes"] + start["beside"] * MEBIBYTE
    if held * 2 <= start["room"] * MEBIBYTE:
        return ""
    added = ", with Intel's microcode added," if start["microcode"] else ""
    return (
        f"the start of {start['host']}{added} takes"
        f" {start['bytes'] / MEBIBYTE:.1f} MiB. Its start partition holds"
        f" {start['versions']} at once, beside {start['beside']} MiB of other"
        f" files: {held / MEBIBYTE:.0f} of {start['room']} MiB, more than"
        " half. Once it is full no update enters, and no formatted disk gets"
        " a larger one: the other half is there to leave years to act. Take out"
        " of the start what it does not need"
    )


def weigh(weighed: str) -> None:
    read: Weighed = json.loads(Path(weighed).read_text(encoding="utf-8"))
    if message := "\n".join(filter(None, (wrong(read), too_large(read)))):
        raise AssertionError(message)
