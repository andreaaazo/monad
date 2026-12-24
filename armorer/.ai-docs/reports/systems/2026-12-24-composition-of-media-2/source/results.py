# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The results the pieces show, each with its runs, its statistic, its rule and its verdict.

python3 results.py > results.json
"""

import json
import sys
from pathlib import Path
from random import Random
from statistics import mean, median

from rule import passes

LIB = Path(__file__).parent / "lib"
GARDEN = json.loads((LIB / "data.json").read_text())
MONADOS = json.loads((LIB / "monados.json").read_text())
BEDS = GARDEN["beds"]
WHO = ("timer", "soil")
WHERE = ("One garden, one summer, sandy soil.",)
NAMES = (("Timer",), ("Controller that", "reads the soil"))
SHORT = ("timer", "controller")


def interval(pairs, measure):
    """The middle 95 of 100 of the measure, on 10,000 draws of the pairs with one seed."""
    dice = Random(20261224)
    drawn = sorted(
        measure([dice.choice(pairs) for _ in pairs]) for _ in range(10_000)
    )
    return [drawn[249], drawn[9749]]


def garden(what, field, unit, digits):
    runs = [[bed[who][field] for bed in BEDS] for who in WHO]
    pairs = list(zip(*runs, strict=True))
    low, high = interval(
        pairs,
        lambda drawn: mean(b for _, b in drawn) - mean(a for a, _ in drawn),
    )
    return {
        "better": "less",
        "digits": digits,
        "each": "bed",
        "groups": [
            {"names": names, "runs": group, "short": short}
            for names, short, group in zip(NAMES, SHORT, runs, strict=True)
        ],
        "invented": True,
        "limits": WHERE,
        "pairs": True,
        "rule": {
            "interval": [low, high],
            "name": "the 95% interval of the difference leaves out zero",
        },
        "statistic": "mean",
        "unit": unit,
        "verdict": not low <= 0 <= high,
        "what": what,
    }


def trend():
    before, after = GARDEN["hot"][0] - 1, GARDEN["hot"][-1]
    beds = [bed["timer"]["water"] for bed in BEDS]
    low, high = interval(
        [(bed[before], bed[after]) for bed in beds],
        lambda drawn: mean(b for _, b in drawn) - mean(a for a, _ in drawn),
    )
    return {
        "beds": beds,
        "better": "more",
        "digits": 0,
        "each": "bed",
        "invented": True,
        "limits": WHERE,
        "moments": [before, after],
        "names": [["6 July"], ["14 July"]],
        "rule": {
            "interval": [low, high],
            "name": "the 95% interval of the change leaves out zero",
        },
        "statistic": "mean",
        "unit": "% of water",
        "verdict": not low <= 0 <= high,
        "what": "water in the soil",
    }


def measured(key, what, unit, digits, scale=1):
    """A measure of Monad, by its rule: the two do not overlap, and their medians differ by 10%."""
    found = MONADOS[key]
    runs = [
        [value * scale for value in group]
        for group in (one["runs"] for one in found["groups"])
    ]
    rule = {
        "apart": True,
        "name": "no run mixes, and 10% or more apart",
        "percent": 10,
    }
    return {
        "better": found["better"],
        "digits": digits,
        "each": "run",
        "groups": [
            {
                "names": (name,),
                "runs": group,
                "short": "default" if "default" in name else name,
            }
            for name, group in zip(
                (one["name"] for one in found["groups"]), runs, strict=True
            )
        ],
        "invented": False,
        "limits": (),
        "pairs": False,
        "rule": rule,
        "statistic": "median",
        "unit": unit,
        "verdict": passes(runs, rule),
        "what": what,
    }


def total():
    water = garden("water", "litres", "litres", 0)
    return {
        **water,
        "each": "sum",
        "groups": [
            {**group, "runs": [sum(group["runs"])]} for group in water["groups"]
        ],
        "pairs": False,
        "statistic": "sum",
    }


RESULTS = {
    "boot": measured("boot", "wait for the passphrase", "s", 1),
    "dns": measured("dns", "wait for a name", "ms", 0),
    "dry": garden("days too dry", "dryDays", "days", 1),
    "fragments": measured("fragments", "pieces of the file", "pieces", 0),
    "hdd": measured("hdd", "first read of a game", "MiB/s", 1),
    "read": measured("read", "read of a large file", "MiB/s", 0),
    "read-cover": measured(
        "read", "read of a large file", "GiB/s", 1, 1 / 1024
    ),
    "total": total(),
    "trend": trend(),
    "water": garden("water", "litres", "litres", 0),
    "weeds": garden("weeds", "weeds", "kg", 1),
}

STATISTIC = {"mean": mean, "median": median, "sum": sum}

if __name__ == "__main__":
    json.dump(RESULTS, sys.stdout, indent=1)
