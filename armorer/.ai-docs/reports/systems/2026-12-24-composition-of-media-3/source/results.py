# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The results the pieces show, each with its runs, its statistic, its rule, its verdict and its condition.

python3 results.py > results.json
"""

import json
import sys
from pathlib import Path
from statistics import mean, median

from rule import RULE, interval, passes

LIB = Path(__file__).parent / "lib"
GARDEN = json.loads((LIB / "data.json").read_text())
MONADOS = json.loads((LIB / "monados.json").read_text())
WORDS = json.loads((LIB / "measures.json").read_text())
STATISTIC = {"mean": mean, "median": median, "sum": sum}
BEDS = GARDEN["beds"]
WHO = ("timer", "soil")
SHORT = ("timer", "controller")
NAMES = (("Timer",), ("Controller that", "reads the soil"))
ENDS = 5
LIMIT = "One garden, one summer, sandy soil."
SURE = {"name": "the 95% interval of the difference leaves out zero"}


def differences(runs, percent):
    """The second of each pair less the first, in percent of the first when the claim is in percent."""
    return [
        100 * (second - first) / first if percent else second - first
        for first, second in zip(*runs, strict=True)
    ]


def garden(field, unit, digits, percent=False):
    """Twelve pairs of beds: the claim, its interval and the drawing are of one mean, that of the differences."""
    runs = [[bed[who][field] for bed in BEDS] for who in WHO]
    each = differences(runs, percent)
    low, high = interval(each, mean)
    return {
        "better": "less",
        "digits": digits,
        "each": "pair",
        "groups": [
            {"names": names, "runs": group, "short": short}
            for names, short, group in zip(NAMES, SHORT, runs, strict=True)
        ],
        "invented": True,
        "pairs": {"differences": each, "percent": percent},
        "rule": {**SURE, "interval": [low, high]},
        "says": {
            "cover": ["mean", "12 pairs", "1 garden", "60"],
            "sheet": ["mean", "12", "from the lowest", LIMIT],
            "slide": ["mean", "12 pairs", "from the lowest", LIMIT],
        },
        "statistic": "mean",
        "unit": unit,
        "verdict": not low <= 0 <= high,
    }


def shares():
    """One of the two groups, against the whole: the days too dry of the beds with the controller."""
    dry = garden("dryDays", "days", 1)
    return {
        **dry,
        "each": "bed",
        "pairs": None,
        "says": {"slide": ["mean", "of the 12", "from the lowest", LIMIT]},
        "whole": GARDEN["days"],
    }


def total():
    water = garden("litres", "litres", 0, True)
    return {
        **water,
        "each": "sum",
        "groups": [
            {**group, "runs": [sum(group["runs"])]} for group in water["groups"]
        ],
        "pairs": None,
        "says": {"slide": ["sum", "12 beds", "60 days", LIMIT]},
        "statistic": "sum",
    }


def trend(first=0, last=GARDEN["days"], ends=ENDS):
    """The water of the beds of the timer, from the median of the first days to that of the last."""
    if ends < 3:
        raise ValueError("a median of fewer than 3 days")
    beds = [bed["timer"]["water"][first:last] for bed in BEDS]
    line = [mean(day) for day in zip(*beds, strict=True)]
    changes = [median(bed[-ends:]) - median(bed[:ends]) for bed in beds]
    low, high = interval(changes, mean)
    return {
        "beds": beds,
        "better": "more",
        "changes": changes,
        "digits": places([median(line[:ends]), median(line[-ends:])], 0),
        "each": "bed",
        "ends": ends,
        "invented": True,
        "names": [f"first {ends} days", f"last {ends} days"],
        "pairs": None,
        "rule": {**SURE, "interval": [low, high]},
        "says": {
            "slide": ["mean", "median", "12", f"{ends} days", "timer", LIMIT]
        },
        "statistic": "median",
        "unit": "% of water",
        "verdict": not low <= 0 <= high,
    }


def places(levels, digits):
    """One digit more when two levels that differ would be said as one."""
    first, second = levels
    alike = round(first, digits) == round(second, digits)
    return digits + 1 if alike and first != second else digits


def measured(found):
    """A measure of Monad, its groups as the data names them, each short name the first word of its own."""
    words = WORDS["measures"][found["name"]]
    part = WORDS["parts"][found["part"]]
    runs = [group["runs"] for group in found["groups"]]
    short = [
        text
        for text in (
            words["when_short"],
            part["short"] if found["contested"] else "",
        )
        if text
    ]
    said = [text for text in (part["said"], words["when"]) if text]
    return {
        "better": found["better"],
        "condition": {"short": short, "said": said},
        "digits": places([median(group) for group in runs], words["digits"]),
        "each": "run",
        "groups": [
            {
                "names": [group["name"]],
                "runs": group["runs"],
                "short": group["name"].split()[0],
            }
            for group in found["groups"]
        ],
        "invented": False,
        "pairs": None,
        "rule": RULE,
        "says": {
            "cover": short,
            "sheet": [*said, "median", "from the lowest"],
            "slide": [*said, "median", "from the lowest"],
        },
        "statistic": "median",
        "unit": words["unit"],
        "verdict": passes(runs, RULE),
        "words": words,
    }


def key(found):
    return f"{found['of']} / {found['part']} / {found['name']}"


def results():
    return {
        "dry": garden("dryDays", "days", 1),
        "share": shares(),
        "total": total(),
        "trend": trend(),
        "water": garden("litres", "litres", 0, True),
        "weeds": garden("weeds", "kg", 1, True),
    } | {key(found): measured(found) for found in MONADOS}


if __name__ == "__main__":
    json.dump(results(), sys.stdout, indent=1, ensure_ascii=False)
