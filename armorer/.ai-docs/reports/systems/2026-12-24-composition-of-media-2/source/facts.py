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
    digits = result["digits"]
    more = second > first
    better = more == (result["better"] == "more")
    out = {
        "better": "Better" if better else "Worse",
        "difference": said(abs(second - first), digits),
        "first": said(first, digits),
        "fewer": "more" if more else "fewer",
        "less": "more" if more else "less",
        "percent": f"{said(100 * abs(1 - second / first))}%",
        "runs": said(len(result["groups"][0]["runs"])),
        "second": said(second, digits),
    }
    if result["pairs"]:
        pairs = list(
            zip(*(group["runs"] for group in result["groups"]), strict=True)
        )
        same = sum((b > a) == more and a != b for a, b in pairs)
        out["pairs"] = (
            f"All {len(pairs)} pairs"
            if same == len(pairs)
            else f"{same} of the {len(pairs)} pairs"
        )
    if "interval" in result["rule"]:
        low, high = sorted(abs(end) for end in result["rule"]["interval"])
        out["interval"] = f"{said(low, digits)} to {said(high, digits)}"
    return out


def share(part, whole):
    return f"{said(100 * part / whole)}%"


def change(result):
    before, after = (
        mean(bed[day] for bed in result["beds"]) for day in result["moments"]
    )
    fell = sum(
        bed[result["moments"][1]] < bed[result["moments"][0]]
        for bed in result["beds"]
    )
    return {
        "after": f"{said(after)}%",
        "before": f"{said(before)}%",
        "beds": f"All {fell}" if fell == len(result["beds"]) else f"{fell}",
        "points": said(before - after),
        "word": "lost" if after < before else "gained",
    }


def garden():
    plan, beds, days = GARDEN["plan"], GARDEN["beds"], GARDEN["days"]
    hot = GARDEN["hot"]
    eve = hot[0] - 1
    dry = RESULTS["dry"]
    timer, soil = (level(dry, group) for group in dry["groups"])
    lost = all(
        bed[who]["water"][day - 1]
        + bed[who]["pours"][day] / plan["litresPerPoint"]
        + GARDEN["rain"][day]
        - bed[who]["water"][day]
        > bed[who]["pours"][day] / plan["litresPerPoint"]
        for bed in beds
        for who in ("soil", "timer")
        for day in hot
    )
    runs = [bed["soil"]["dryDays"] for bed in beds]
    water, weeds = GARDEN["water"]["interval"], GARDEN["weeds"]["interval"]
    return {
        "beds": said(2 * len(beds)),
        "daily": said(plan["daily"]),
        "days": said(days),
        "drought": f"{said(min(runs))} to {said(max(runs))}",
        "dry": f"{plan['dry']}%",
        "each": said(len(beds)),
        "eve.soil": f"{said(mean(bed['soil']['water'][eve] for bed in beds))}%",
        "eve.timer": f"{said(mean(bed['timer']['water'][eve] for bed in beds))}%",
        "hot": SMALL[len(hot)],
        "limits": RESULTS["dry"]["limits"][0],
        "lost": "lost more" if lost else "lost less",
        "pour": said(plan["pour"]),
        "sandy": "sandy soil",
        "size": f"{plan['metres']} square metres",
        "share.soil": share(soil, days),
        "share.timer": share(timer, days),
        "threshold": f"{plan['threshold']}%",
        "when": plan["when"],
        "water.interval": f"{said(100 * water[0])} to {said(100 * water[1])}%",
        "weeds.interval": f"{said(100 * abs(weeds[1]))}% fewer to {said(100 * abs(weeds[0]))}% more",
    }


def facts():
    out = {f"garden.{key}": value for key, value in garden().items()}
    out["sure"] = "95% interval"
    for name, result in RESULTS.items():
        found = change(result) if "moments" in result else two(result)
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
