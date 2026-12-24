# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Every word of every piece, written again from the raw data by other code than the build.

It reads lib/ and never results.json nor facts.py. A page that says anything else is refused,
a figure, a word of comparison or a name in the wrong place: python3 figures.py
"""

import json
import random
import re
import statistics
import sys
from decimal import ROUND_HALF_UP, Decimal
from html import unescape
from pathlib import Path

HERE = Path(__file__).parent
GARDEN = json.loads((HERE / "lib" / "data.json").read_text())
MONADOS = json.loads((HERE / "lib" / "monados.json").read_text())
PIECES = json.loads((HERE / "pieces.json").read_text())
WORKS = json.loads((HERE / "works.json").read_text())
BEDS = GARDEN["beds"]
HOT = GARDEN["hot"]
FIELDS = {"dry": ("dryDays", 1), "water": ("litres", 0), "weeds": ("weeds", 1)}
REAL = {
    "dns": ("dns", 0, 1),
    "fragments": ("fragments", 0, 1),
    "hdd": ("hdd", 1, 1),
    "read": ("read", 0, 1),
    "read-cover": ("read", 1, 1024),
}


def write(value, digits=0):
    step = Decimal(1).scaleb(-digits)
    exact = Decimal(repr(round(value, 9)))
    return f"{exact.quantize(step, ROUND_HALF_UP):,}"


def ninety_five(pairs, measure, draws=4000):
    """Another seed and fewer draws than the results: only the rounded ends must agree."""
    dice = random.Random(11)
    seen = sorted(
        measure(dice.choices(pairs, k=len(pairs))) for _ in range(draws)
    )
    return seen[round(draws * 0.025)], seen[round(draws * 0.975) - 1]


def agreed(mine, theirs, digits):
    """Two sets of draws agree when each end is within one step of the last digit said."""
    step = 10**-digits
    assert all(abs(a - b) <= step for a, b in zip(mine, theirs, strict=True)), (
        mine,
        theirs,
    )
    return theirs


def compared(first, second, digits, less_is_better):
    down = second < first
    good = down == less_is_better
    return {
        "better": "Better" if good else "Worse",
        "difference": write(abs(first - second), digits),
        "fewer": "fewer" if down else "more",
        "first": write(first, digits),
        "less": "less" if down else "more",
        "percent": write(100 * abs(first - second) / first) + "%",
        "second": write(second, digits),
    }


def known():
    out = {"sure": "95% interval"}
    for name, (field, digits) in FIELDS.items():
        timer = [bed["timer"][field] for bed in BEDS]
        soil = [bed["soil"][field] for bed in BEDS]
        first, second = statistics.fmean(timer), statistics.fmean(soil)
        out |= {
            f"{name}.{key}": value
            for key, value in compared(first, second, digits, True).items()
        }
        sign = 1 if second > first else -1
        side = sum(sign * (b - a) > 0 for a, b in zip(timer, soil, strict=True))
        out[f"{name}.pairs"] = (
            "All 12 pairs" if side == 12 else f"{side} of the 12 pairs"
        )
        ratio = ninety_five(
            list(zip(timer, soil, strict=True)),
            lambda drawn: (
                sum(b for _, b in drawn) / sum(a for a, _ in drawn) - 1
            ),
        )
        out[f"{name}.ratio"] = ratio
        gap = ninety_five(
            [b - a for a, b in zip(timer, soil, strict=True)], statistics.fmean
        )
        out[f"{name}.gap"] = gap
    totals = [
        sum(bed[who]["litres"] for bed in BEDS) for who in ("timer", "soil")
    ]
    out |= {
        f"total.{key}": value
        for key, value in compared(*totals, 0, True).items()
    }
    for name, (key, digits, scale) in REAL.items():
        groups = [one["runs"] for one in MONADOS[key]["groups"]]
        first, second = (statistics.median(one) / scale for one in groups)
        out |= {
            f"{name}.{word}": value
            for word, value in compared(
                first, second, digits, MONADOS[key]["better"] == "less"
            ).items()
        }
        out[f"{name}.runs"] = str(len(groups[0]))
    low, high = agreed(out.pop("dry.gap"), GARDEN["dry"]["interval"], 1)
    out["dry.interval"] = f"{write(low, 1)} to {write(high, 1)}"
    for name in ("water", "weeds"):
        less = [-100 * end for end in reversed(out.pop(f"{name}.ratio"))]
        out[f"{name}.saved"] = agreed(
            less, [100 * end for end in GARDEN[name]["interval"]], 0
        )
    low, high = out.pop("water.saved")
    out["garden.water.interval"] = f"{write(low)} to {write(high)}%"
    low, high = out.pop("weeds.saved")
    assert low < 0 < high
    out["garden.weeds.interval"] = (
        f"{write(high)}% fewer to {write(-low)}% more"
    )
    eve, end = HOT[0] - 1, HOT[-1]
    water = {
        (who, day): statistics.fmean(bed[who]["water"][day] for bed in BEDS)
        for who in ("soil", "timer")
        for day in (eve, end)
    }
    out |= {
        "trend.after": write(water["timer", end]) + "%",
        "trend.before": write(water["timer", eve]) + "%",
        "trend.points": write(water["timer", eve] - water["timer", end]),
        "trend.word": "lost",
        "trend.beds": "All 12",
        "garden.eve.soil": write(water["soil", eve]) + "%",
        "garden.eve.timer": write(water["timer", eve]) + "%",
    }
    assert all(
        bed["timer"]["water"][end] < bed["timer"]["water"][eve] for bed in BEDS
    )
    points = GARDEN["plan"]["litresPerPoint"]
    kept = [
        GARDEN["rain"][day]
        + bed[who]["water"][day - 1]
        - bed[who]["water"][day]
        for bed in BEDS
        for who in ("soil", "timer")
        for day in HOT
    ]
    out["garden.lost"] = "lost more" if min(kept) > 0 else "lost less"
    assert points > 0
    dry = [bed["soil"]["dryDays"] for bed in BEDS]
    recounted = [
        sum(one < GARDEN["plan"]["dry"] for one in bed["soil"]["water"])
        for bed in BEDS
    ]
    assert all(abs(a - b) <= 1 for a, b in zip(dry, recounted, strict=True))
    out |= {
        "garden.beds": str(2 * len(BEDS)),
        "garden.daily": str(GARDEN["plan"]["daily"]),
        "garden.days": str(len(BEDS[0]["soil"]["water"])),
        "garden.drought": f"{min(dry)} to {max(dry)}",
        "garden.dry": f"{GARDEN['plan']['dry']}%",
        "garden.each": str(len(BEDS)),
        "garden.hot": {8: "eight"}[len(HOT)],
        "garden.limits": "One garden, one summer, sandy soil.",
        "garden.pour": str(GARDEN["plan"]["pour"]),
        "garden.sandy": "sandy soil",
        "garden.share.soil": write(100 * statistics.fmean(dry) / 60) + "%",
        "garden.share.timer": write(
            100 * statistics.fmean(bed["timer"]["dryDays"] for bed in BEDS) / 60
        )
        + "%",
        "garden.size": f"{GARDEN['plan']['metres']} square metres",
        "garden.threshold": f"{GARDEN['plan']['threshold']}%",
        "garden.when": GARDEN["plan"]["when"],
    }
    return out


KNOWN = known()
NAME = re.compile(r"\[([\w.-]+)\]")
WHOSE = (
    (
        r"\b(?:controller|monados) (?:at )?\[[\w-]+\.first\]",
        "the timer's figure given to the controller",
    ),
    (
        r"\b(?:timer|default) (?:at )?\[[\w-]+\.second\]",
        "the controller's figure given to the timer",
    ),
    (
        r"\bnot (?:the )?\[[\w-]+\.second\]",
        "the two figures the wrong way round",
    ),
    (
        r"\[[\w-]+\.second\],? with the timer",
        "the controller's figure given to the timer",
    ),
    (
        r"\[[\w-]+\.first\][\w ]* with the controller",
        "the timer's figure given to the controller",
    ),
)


def fill(text):
    return NAME.sub(lambda found: KNOWN[found[1]], text)


def sentences(piece):
    """What a piece must say, in the order in which it is read, without its drawing."""
    names = ["Monad"] + (["Andrea Zorzi"] if piece["medium"] != "cover" else [])
    if piece["form"] == "brand":
        return names[:1] if piece["name"] else []
    rows = []
    if piece["form"] == "sheet":
        rows.append(piece["title"])
    if piece["form"] in ("open", "words"):
        rows += piece["lines"]
    for one in piece.get("findings", [piece]):
        if "claim" in one:
            rows += [one["claim"], *one["proof"]]
        for heading, text in one.get("parts", []):
            rows += [heading, text]
    for group in piece.get("label", []):
        rows += group
    for part in piece.get("text", []):
        rows += [part["name"], *part["lines"]]
    if piece["form"] != "open":
        work = WORKS[piece["work"]]
        if piece["medium"] != "cover" or work["invented"]:
            rows.append(work["from"])
        rows.append(piece.get("address", work["address"]))
    return [*rows, *names]


def said(page):
    body = re.sub(
        r"<svg.*?</svg>",
        " ",
        page.split("<body", 1)[1].split(">", 1)[1],
        flags=re.DOTALL,
    )
    return " ".join(unescape(re.sub(r"<[^>]+>", " ", body)).split())


def judge(name, page):
    want = " ".join(fill(" ".join(sentences(PIECES[name]))).split())
    have = said(page)
    if want == have:
        return []
    at = next(
        (i for i, (a, b) in enumerate(zip(want, have)) if a != b),
        min(len(want), len(have)),
    )
    return [
        f"says {have[max(0, at - 24) : at + 24]!r}, the data gives {want[max(0, at - 24) : at + 24]!r}"
    ]


def order(name, piece):
    text = " ".join(sentences(piece))
    return [
        f"{why}: {found[0]!r}"
        for rule, why in WHOSE
        for found in [re.search(rule, text)]
        if found
    ]


FAULTS = (
    ("sheet-garden", "under 17% of water", "under 41% of water"),
    ("sheet-garden", "gives 8 litres", "gives 80 litres"),
    ("slide-water", "over 60 days", "over 90 days"),
    ("slide-dry", "Worse in 10", "Better in 10"),
    ("slide-water", "304 litres", "999 litres"),
    ("cover-worse", "controller 9.6, timer 5.3", "controller 5.3, timer 9.6"),
    ("cover-result", "less water", "more water"),
    ("slide-decision", "at 17% of water, not 30%", "at 30% of water, not 17%"),
    ("slide-decision", "lost more", "lost less"),
    ("slide-share", "9% with the timer", "19% with the timer"),
    ("slide-unclear", "10% fewer to 1% more", "10% fewer to 1% fewer"),
    ("slide-dry", "One garden, one summer, sandy soil.", ""),
    ("slide-method", "Sample: invented data", ""),
    (
        "slide-trend",
        "All 12 beds lost water.",
        "All 12 beds lost water in 90 days.",
    ),
    ("slide-long", "litres a bed each day", "litres each day"),
)

if __name__ == "__main__":
    wrong = 0
    for name, piece in PIECES.items():
        page = (HERE / f"{name}.html").read_text()
        for line in (*judge(name, page), *order(name, piece)):
            wrong += 1
            print(f"FAIL {name}: {line}")
    missed = 0
    for name, old, new in FAULTS:
        page = (HERE / f"{name}.html").read_text().replace("<br>", " ")
        assert old in page, (name, old)
        if not judge(name, page.replace(old, new)):
            missed += 1
            print(f"MISSED {name}: {new!r}")
    figures = sum(
        len(NAME.findall(" ".join(sentences(one)))) for one in PIECES.values()
    )
    print(
        f"{figures} figures and words in {len(PIECES)} pieces, {wrong} wrong; {len(FAULTS)} faults put in, {missed} missed"
    )
    sys.exit(bool(wrong or missed))
