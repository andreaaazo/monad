# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Every figure and every word of comparison that a piece may say, computed from the results.

A text of pieces.json holds no figure: it names one, as "[water.percent]".
"""

import json
import re
from math import floor
from pathlib import Path
from statistics import mean, median

from rule import DRAWS

HERE = Path(__file__).parent
RESULTS = json.loads((HERE / "results.json").read_text())
GARDEN = json.loads((HERE / "lib" / "data.json").read_text())
STATISTIC = {"mean": mean, "median": median, "sum": sum}
SMALL = "zero one two three four five six seven eight nine ten".split()


def said(value, digits=0):
    """A half goes up, and a thousand takes its comma."""
    return f"{floor(value * 10**digits + 0.5 + 1e-9) / 10**digits:,.{digits}f}"


def level(result, group):
    return STATISTIC[result["statistic"]](group["runs"])


def two(result):
    first, second = (level(result, group) for group in result["groups"])
    digits, pairs = result["digits"], result["pairs"]
    gap = second - first
    percent = 100 * gap / first
    out = {}
    if pairs:
        each = pairs["differences"]
        middle = mean(each)
        gap, percent = (gap, middle) if pairs["percent"] else (middle, percent)
        same = sum(one * middle > 0 for one in each)
        out["pairs"] = (
            f"All {len(each)} pairs"
            if same == len(each)
            else f"{same} of the {len(each)} pairs"
        )
        out["same"] = said(same)
        low, high = result["rule"]["interval"]
        sign = "%" if pairs["percent"] else ""
        shown = 0 if pairs["percent"] else digits
        ends = [said(abs(end), shown) for end in (low, high)]
        out["interval"] = (
            f"{ends[0]}{sign} fewer to {ends[1]}{sign} more"
            if low < 0 < high
            else " to ".join(sorted(ends, key=float)) + sign
        )
    more = gap > 0
    return out | {
        "better": "Better" if more == (result["better"] == "more") else "Worse",
        "difference": said(abs(gap), digits),
        "fewer": "more" if more else "fewer",
        "first": said(first, digits),
        "less": "more" if more else "less",
        "percent": f"{said(abs(percent))}%",
        "second": said(second, digits),
    }


def share(part, whole):
    return f"{said(100 * part / whole)}%"


def ends(result):
    """The two medians a trend is measured between, on the mean of the beds."""
    line = [mean(day) for day in zip(*result["beds"], strict=True)]
    return median(line[: result["ends"]]), median(line[-result["ends"] :])


def change(result):
    before, after = ends(result)
    digits, gap = result["digits"], after - before
    same = sum(one * gap > 0 for one in result["changes"])
    count = len(result["changes"])
    points = said(abs(gap), digits)
    return {
        "after": f"{said(after, digits)}%",
        "before": f"{said(before, digits)}%",
        "beds": f"All {count}" if same == count else f"{same} of the {count}",
        "ends": said(result["ends"]),
        "points": points,
        "unit": "point" if points == "1" else "points",
        "word": "lost" if gap < 0 else "gained",
    }


def losses(who):
    """The litres each bed lost on each hot day: what it had, what it got, less what was left."""
    litres = GARDEN["plan"]["litresPerPoint"]
    return [
        litres * (bed[who]["water"][day - 1] - bed[who]["water"][day])
        + bed[who]["pours"][day]
        + litres * GARDEN["rain"][day]
        for bed in GARDEN["beds"]
        for day in GARDEN["hot"]
    ]


def garden():
    plan, beds, days = GARDEN["plan"], GARDEN["beds"], GARDEN["days"]
    eve = GARDEN["hot"][0] - 1
    dry = RESULTS["dry"]
    timer, soil = (level(dry, group) for group in dry["groups"])
    runs = [bed["soil"]["dryDays"] for bed in beds]
    return {
        "beds": said(2 * len(beds)),
        "daily": said(plan["daily"]),
        "days": said(days),
        "draws": said(DRAWS),
        "drought": f"{said(min(runs))} to {said(max(runs))}",
        "dry": f"{plan['dry']}%",
        "each": said(len(beds)),
        "eve.soil": f"{said(mean(bed['soil']['water'][eve] for bed in beds))}%",
        "eve.timer": f"{said(mean(bed['timer']['water'][eve] for bed in beds))}%",
        "lost": "lost more"
        if min(losses("soil")) > plan["pour"]
        and min(losses("timer")) > plan["daily"]
        else "lost less",
        "pour": said(plan["pour"]),
        "size": f"{plan['metres']} square metres",
        "share.soil": share(soil, days),
        "share.timer": share(timer, days),
        "threshold": f"{plan['threshold']}%",
        "when": plan["when"],
    }


def facts():
    out = {f"garden.{key}": value for key, value in garden().items()}
    out |= {"one": "1", "sure": "95% interval"}
    for name, result in RESULTS.items():
        if result["invented"]:
            found = change(result) if "beds" in result else two(result)
            out |= {f"{name}.{key}": value for key, value in found.items()}
    return out


FACTS = facts()
NAMED = re.compile(r"\[([\w.-]+)\]")
TYPED = re.compile(
    r"\d|\b(less|more|fewer|better|worse|faster|slower|all|every|half|twice|"
    + "|".join(SMALL[2:])
    + r")\b",
    re.IGNORECASE,
)


def fill(text):
    """The text with each name turned into what the data gives; a figure typed by hand is refused."""
    typed = TYPED.search(NAMED.sub("", text))
    if typed:
        raise ValueError(f"{typed[0]!r} is typed by hand in {text!r}")
    return NAMED.sub(lambda found: FACTS[found[1]], text)
