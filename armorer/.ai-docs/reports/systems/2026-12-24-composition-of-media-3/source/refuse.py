# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The faults that the build itself must refuse, before any page exists: python3 refuse.py

The table of the sentences read (read.json) refuses any changed word. So each fault runs twice, with
the table and without it: the second count says what the rules catch when somebody reads badly.
"""

import copy
import json
import re
import sys

import build
from build import HERE, page
from figures import judge, order, recount
from figures import PIECES as CHECKED

PIECES = json.loads((HERE / "pieces.json").read_text())
READ = "disks / CPU without AES, NVMe / Large file, read"
NAMED = PIECES["real-cover-name"]["of"]
MUTE = {"said": [], "short": []}
"""A result whose condition never reaches the words, while the study still asks for it."""


def change(name, **parts):
    return name, {**copy.deepcopy(PIECES[name]), **parts}


def swap(name, old, new):
    text = json.dumps(PIECES[name], ensure_ascii=False)
    assert old in text, (name, old)
    return name, json.loads(text.replace(old, new))


def spoil(key, **parts):
    return {key: {**copy.deepcopy(build.RESULTS[key]), **parts}}


def runs(key, first=None, second=None):
    result = copy.deepcopy(build.RESULTS[key])
    for group, given in zip(result["groups"], (first, second), strict=True):
        group["runs"] = given or group["runs"]
    return {key: result}


def label(name, index):
    return change(
        name,
        label=[
            group
            for place, group in enumerate(PIECES[name]["label"])
            if place != index
        ],
    )


FEW = copy.deepcopy(build.RESULTS[READ])["groups"][0]["runs"]
WEEDS = swap("slide-unclear", '"Not clear"', '"[weeds.percent] [weeds.fewer]"')
DECISION = PIECES["slide-decision"]["text"]
OWN = (
    (
        "a cover without its condition",
        change("real-cover-name"),
        spoil(NAMED, condition=MUTE),
    ),
    (
        "a slide without its condition",
        change("real-slide-read"),
        spoil(READ, condition=MUTE),
    ),
    (
        "an A4 page without its condition",
        change("real-sheet"),
        spoil(PIECES["real-sheet"]["findings"][0]["of"], condition=MUTE),
    ),
    ("the weeds said to hold", WEEDS, spoil("weeds", verdict=True)),
    ("the weeds claimed, their verdict unclear", WEEDS, {}),
    (
        "an interval typed by hand",
        WEEDS,
        spoil(
            "weeds", verdict=True, rule={"interval": [-9.4, -0.4], "name": ""}
        ),
    ),
    (
        "pairs whose differences are not their runs",
        change("slide-water"),
        runs(
            "water",
            [run + 1 for run in build.RESULTS["water"]["groups"][0]["runs"]],
        ),
    ),
    (
        "runs that do not mix, 5% apart, said to hold",
        change("real-slide-read"),
        runs(READ, None, [max(FEW) + 0.05 * run for run in FEW]),
    ),
    (
        "a result that holds said not clear",
        change("slide-water", claim="Not clear"),
        {},
    ),
    (
        "a claim that names a level, not the difference",
        change("slide-water", claim="[water.second] litres"),
        {},
    ),
    (
        "the claim of another result",
        change("slide-water", claim="[dry.percent] [dry.less]"),
        {},
    ),
    (
        "the interval of another result",
        swap("slide-dry", "[dry.interval]", "[water.interval]"),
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
        swap("cover-worse", "timer [dry.first]", "not [dry.first]"),
        {},
    ),
    (
        "a cover without its statistic",
        swap("cover-worse", "Mean, [garden.each]", "[garden.each]"),
        {},
    ),
    (
        "a cover without its limit",
        swap("cover-unclear", ", [one] garden", ""),
        {},
    ),
    ("a slide without its limit", label("slide-water", 1), {}),
    (
        "a slide without its statistic",
        swap("slide-trend", "median", "value"),
        {},
    ),
    (
        "a decision with a proof of one line",
        change("slide-decision", proof=["in sandy soil"]),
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
        "pairs drawn as two groups",
        change("slide-water", shape={"kind": "two"}),
        {},
    ),
    (
        "a value under zero",
        change("real-slide-read"),
        runs(READ, [-1, *FEW[1:]]),
    ),
    (
        "a first level too low for any word under it",
        change("real-slide-read"),
        runs(READ, [0.3369, 0.3394, 0.3585], [5.255, 5.255, 5.254]),
    ),
    (
        "a sentence that nobody has read",
        swap("slide-dry", "Too dry: under", "Too dry: below"),
        {},
    ),
)
CRIT = (
    (
        "the false cause of the first crit",
        change(
            "slide-decision",
            text=[
                {
                    "name": "Why",
                    "lines": [
                        "The controller waits until the soil",
                        "is dry, and sandy beds dry in a day.",
                    ],
                },
                DECISION[1],
            ],
        ),
    ),
    (
        "the mean said a median",
        swap(
            "sheet-garden",
            "The value is their mean",
            "The value is their median",
        ),
    ),
    (
        "the statistic left out of a cover",
        swap("cover-worse", "Mean, [garden.each]", "Of [garden.each]"),
    ),
    (
        "the coin made a gardener",
        swap("slide-method", "A coin chose", "The host chose"),
    ),
    (
        "rain or not made only without rain",
        swap("slide-long", "rain or not.", "not in the rain."),
    ),
    ("the limit left out", label("slide-water", 1)),
    (
        "the interval of the water on the dry days",
        swap("slide-dry", "[dry.interval]", "[water.interval]"),
    ),
    (
        "the percent of the dry days on the water",
        swap(
            "slide-water",
            '"claim": "[water.percent]',
            '"claim": "[dry.percent]',
        ),
    ),
    (
        "a wrong title",
        change(
            "slide-water",
            title="[dry.percent] [dry.less] water with the timer than with the controller",
        ),
    ),
    (
        "the values of a cover swapped",
        swap(
            "cover-worse",
            "controller [dry.second], timer [dry.first]",
            "controller [dry.first], timer [dry.second]",
        ),
    ),
    (
        "the decision reversed",
        swap("slide-decision", "The timer stays", "The controller stays"),
    ),
    (
        "the two soils of the cause swapped",
        change(
            "slide-decision",
            text=[
                {
                    "name": "Why",
                    "lines": [
                        "In the heat a bed [garden.lost] water a day",
                        "than a pour gives: the controller’s met it",
                        "at [garden.eve.timer] of water, the timer’s at [garden.eve.soil].",
                    ],
                },
                DECISION[1],
            ],
        ),
    ),
    (
        "the share of the timer as the claim",
        swap(
            "slide-share",
            '"claim": "[garden.share.soil]',
            '"claim": "[garden.share.timer]',
        ),
    ),
    ("under made over", swap("slide-dry", "Too dry: under", "Too dry: over")),
)
"""The faults of words of the second crit. The other two, the statistic and the verdict of a real result,
have no words to change any more: phrases.py writes them, and figures.py holds those faults."""


def refused(name, piece, results=None, table=True):
    kept = {key: build.RESULTS[key] for key in results or {}}
    build.RESULTS.update(results or {})
    reads, build.unread = build.unread, build.unread if table else lambda _: []
    try:
        made = page(piece, name)
    except ValueError as why:
        return str(why)
    finally:
        build.RESULTS.update(kept)
        build.unread = reads
    for key, one in (results or {}).items():
        for line in recount(key, one):
            return line
    kept, CHECKED[name] = CHECKED[name], piece
    try:
        found = [*order(piece), *([] if table else judge(name, made))]
    finally:
        CHECKED[name] = kept
    return found[0] if found else None


if __name__ == "__main__":
    missed = alone = 0
    for what, (name, piece), results in (*OWN, *((*one, {}) for one in CRIT)):
        why, bare = (
            refused(name, piece, results, table) for table in (True, False)
        )
        missed += not why
        alone += not bare
        print(f"{'refused' if why else 'MISSED'}, {what}")
        print(
            f"  without the table of the sentences read: {bare or 'NOTHING REFUSES IT'}"
        )
    count = len(OWN) + len(CRIT)
    print(
        f"{count} faults put in, {missed} missed; without the table of the sentences read, {alone} missed"
    )
    sys.exit(bool(missed))
