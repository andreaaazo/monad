# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The faults that the build itself must refuse, before any page exists: python3 refuse.py"""

import copy
import json
import sys

import build
from build import HERE, page

PIECES = json.loads((HERE / "pieces.json").read_text())


def change(name, **parts):
    return {**copy.deepcopy(PIECES[name]), **parts}


def verdict(key, value):
    result = copy.deepcopy(build.RESULTS[key])
    result["verdict"] = value
    return {key: result}


def close(key):
    """The same runs, 5% apart: they do not mix, and the rule of 10% is missed."""
    result = copy.deepcopy(build.RESULTS[key])
    first = result["groups"][0]["runs"]
    result["groups"][1]["runs"] = [max(first) + 0.05 * run for run in first]
    return {key: result}


def sunk(key):
    result = copy.deepcopy(build.RESULTS[key])
    result["groups"][0]["runs"][0] = -1
    return {key: result}


def packed(key):
    """The clock of the results of monados: a first level so low that no word fits under it."""
    result = copy.deepcopy(build.RESULTS[key])
    result["groups"][0]["runs"] = [0.3369, 0.3394, 0.3585]
    result["groups"][1]["runs"] = [5.255, 5.255, 5.254]
    return {key: result}


def crowd(key, count):
    result = copy.deepcopy(build.RESULTS[key])
    for group in result["groups"]:
        group["runs"] = (group["runs"] * count)[:count]
    return {key: result}


WEEDS = change("slide-unclear", claim="[weeds.percent] [weeds.fewer]")
FAULTS = (
    ("the weeds said to hold", WEEDS, verdict("weeds", True)),
    ("the weeds claimed, their verdict unclear", WEEDS, {}),
    (
        "runs that do not mix, 5% apart, said to hold",
        PIECES["real-slide-read"],
        close("read"),
    ),
    ("15 runs each on a cover", PIECES["cover-result"], crowd("water", 15)),
    (
        "a result that holds said not clear",
        change("slide-water", claim="Not clear"),
        {},
    ),
    (
        "a claim that names a level and not the difference",
        change("slide-water", claim="[water.second] litres"),
        {},
    ),
    (
        "a difference of 227%",
        change("real-slide-read", claim="[read.percent] [read.less]"),
        {},
    ),
    (
        "a figure typed by hand",
        change("slide-water", claim="36% [water.less]"),
        {},
    ),
    (
        "a word of comparison typed by hand",
        change("slide-water", claim="[water.percent] less"),
        {},
    ),
    (
        "a cover that names one thing",
        change(
            "cover-worse",
            proof=[
                "[dry.less] days too dry, of [garden.days]:",
                "[dry.second] a bed, not [dry.first]",
            ],
        ),
        {},
    ),
    (
        "a decision with a proof of one line",
        change("slide-decision", proof=["in [garden.sandy]"]),
        {},
    ),
    (
        "a row wider than the label",
        change(
            "slide-method",
            lines=[
                "How the garden was measured, and by whom, and for how long it was"
            ],
        ),
        {},
    ),
    (
        "a short zero, and a label that does not say which way is better",
        change("slide-water", shape={"of": "water", "short": True}),
        {},
    ),
    ("a value under zero", PIECES["real-slide-read"], sunk("read")),
    ("a zero with no free place", PIECES["real-slide-read"], packed("read")),
)

missed = 0
for what, piece, results in FAULTS:
    kept = {key: build.RESULTS[key] for key in results}
    build.RESULTS.update(results)
    try:
        page(piece)
    except ValueError as said:
        print(f"refused, {what}: {said}")
    else:
        missed += 1
        print(f"MISSED {what}")
    build.RESULTS.update(kept)
print(f"{len(FAULTS)} faults put in, {missed} missed")
sys.exit(bool(missed))
