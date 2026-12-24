# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Every word of every piece, and every result, counted again from the raw data by other code than the build.

It reads lib/, never facts.py, phrases.py nor results.py: python3 figures.py
"""

import copy
import json
import random
import re
import statistics
import sys
from decimal import ROUND_HALF_UP, Decimal
from html import unescape
from pathlib import Path

HERE = Path(__file__).parent


def read(path):
    return json.loads((HERE / path).read_text())


GARDEN = read("lib/data.json")
MONADOS = {
    f"{one['of']} / {one['part']} / {one['name']}": one
    for one in read("lib/monados.json")
}
MEASURES = read("lib/measures.json")
PIECES = read("pieces.json")
WORKS = read("works.json")
RESULTS = read("results.json")
BEDS, PLAN, HOT = GARDEN["beds"], GARDEN["plan"], GARDEN["hot"]
FIELDS = {
    "dry": ("dryDays", 1, False),
    "water": ("litres", 0, True),
    "weeds": ("weeds", 1, True),
}


def write(value, digits=0):
    step = Decimal(1).scaleb(-digits)
    exact = Decimal(repr(round(value, 9)))
    return f"{exact.quantize(step, ROUND_HALF_UP):,}"


def ninety_five(each, draws=4000):
    """Another seed and fewer draws than the results: only the rounded ends must agree."""
    dice = random.Random(11)
    seen = sorted(
        statistics.fmean(dice.choices(each, k=len(each))) for _ in range(draws)
    )
    return seen[round(draws * 0.025)], seen[round(draws * 0.975) - 1]


def near(mine, theirs, step):
    return all(abs(a - b) <= step for a, b in zip(mine, theirs, strict=True))


def gaps(field, percent):
    return [
        (100 / bed["timer"][field] if percent else 1)
        * (bed["soil"][field] - bed["timer"][field])
        for bed in BEDS
    ]


def recount(name, result):
    """What is wrong in one result: its runs, its names, its direction, its rule and its verdict."""
    bad = []

    def want(what, given, right):
        if given != right:
            bad.append(f"{name}: {what} is {given!r}, the data gives {right!r}")

    runs = [group["runs"] for group in result.get("groups", [])]
    if name in MONADOS:
        one = MONADOS[name]
        first, second = (group["runs"] for group in one["groups"])
        want("better", result["better"], one["better"])
        want("the runs", runs, [first, second])
        want(
            "the names",
            [group["names"] for group in result["groups"]],
            [[group["name"]] for group in one["groups"]],
        )
        want(
            "the unit",
            result["unit"],
            MEASURES["measures"][one["name"]]["unit"],
        )
        a, b = (
            Decimal(str(statistics.median(group))) for group in (first, second)
        )
        apart = min(second) > max(first) or max(second) < min(first)
        want("the verdict", result["verdict"], apart and abs(b - a) >= a / 10)
        want("the statistic", result["statistic"], "median")
        return bad
    if name == "trend":
        want("better", result["better"], "more")
        water = [bed["timer"]["water"] for bed in BEDS]
        want("the runs", result["beds"], water)
        size = result["ends"]
        each = [
            statistics.median(bed[-size:]) - statistics.median(bed[:size])
            for bed in water
        ]
        step = 0.5
    else:
        field, _, percent = FIELDS[
            {"share": "dry", "total": "water"}.get(name, name)
        ]
        want("better", result["better"], "less")
        want(
            "the statistic",
            result["statistic"],
            "sum" if name == "total" else "mean",
        )
        timer = [bed["timer"][field] for bed in BEDS]
        soil = [bed["soil"][field] for bed in BEDS]
        want(
            "the runs",
            runs,
            [[sum(timer)], [sum(soil)]] if name == "total" else [timer, soil],
        )
        want(
            "the names",
            [" ".join(group["names"]) for group in result["groups"]],
            ["Timer", "Controller that reads the soil"],
        )
        each = gaps(field, percent)
        if result["pairs"] and not near(
            result["pairs"]["differences"], each, 1e-9
        ):
            bad.append(f"{name}: the differences are not those of the pairs")
        step = 1 if percent else 0.3
    ends = ninety_five(each)
    if not near(ends, result["rule"]["interval"], step):
        bad.append(
            f"{name}: the interval is {result['rule']['interval']}, the data gives {ends}"
        )
    want("the verdict", result["verdict"], ends[0] * ends[1] > 0)
    return bad


def known():
    out = {"sure": "95% interval", "one": "1"}
    for name, (field, digits, percent) in FIELDS.items():
        timer = [bed["timer"][field] for bed in BEDS]
        soil = [bed["soil"][field] for bed in BEDS]
        each = gaps(field, percent)
        middle = statistics.fmean(each)
        same = sum(one * middle > 0 for one in each)
        low, high = RESULTS[name]["rule"]["interval"]
        sign, shown = ("%", 0) if percent else ("", digits)
        ends = [write(abs(end), shown) + sign for end in (low, high)]
        out |= {
            f"{name}.{key}": value
            for key, value in {
                "better": "Better" if middle < 0 else "Worse",
                "difference": write(abs(middle), digits),
                "fewer": "fewer" if middle < 0 else "more",
                "first": write(statistics.fmean(timer), digits),
                "less": "less" if middle < 0 else "more",
                "pairs": "All 12 pairs"
                if same == 12
                else f"{same} of the 12 pairs",
                "percent": write(abs(middle)) + "%",
                "same": str(same),
                "second": write(statistics.fmean(soil), digits),
                "interval": f"{ends[0]} fewer to {ends[1]} more"
                if low < 0 < high
                else (
                    f"{ends[0]} to {ends[1]}"
                    if low > 0
                    else f"{ends[1]} to {ends[0]}"
                ).replace("% to", " to"),
            }.items()
        }
    timer, soil = (
        sum(bed[who]["litres"] for bed in BEDS) for who in ("timer", "soil")
    )
    line = [
        statistics.fmean(bed["timer"]["water"][day] for bed in BEDS)
        for day in range(GARDEN["days"])
    ]
    before, after = statistics.median(line[:5]), statistics.median(line[-5:])
    eve = {
        who: statistics.fmean(bed[who]["water"][HOT[0] - 1] for bed in BEDS)
        for who in ("soil", "timer")
    }
    dry = [bed["soil"]["dryDays"] for bed in BEDS]
    kept = [
        PLAN["litresPerPoint"]
        * (
            bed[who]["water"][day - 1]
            - bed[who]["water"][day]
            + GARDEN["rain"][day]
        )
        + bed[who]["pours"][day]
        - {"soil": PLAN["pour"], "timer": PLAN["daily"]}[who]
        for bed in BEDS
        for who in ("soil", "timer")
        for day in HOT
    ]
    assert all(
        statistics.median(bed["timer"]["water"][-5:])
        < statistics.median(bed["timer"]["water"][:5])
        for bed in BEDS
    )
    return out | {
        "total.difference": write(abs(soil - timer)),
        "total.first": write(timer),
        "total.less": "less" if soil < timer else "more",
        "total.second": write(soil),
        "trend.after": write(after) + "%",
        "trend.beds": "All 12",
        "trend.before": write(before) + "%",
        "trend.ends": "5",
        "trend.points": write(before - after),
        "trend.unit": "points",
        "trend.word": "lost",
        "garden.beds": str(2 * len(BEDS)),
        "garden.daily": str(PLAN["daily"]),
        "garden.days": str(len(BEDS[0]["soil"]["water"])),
        "garden.draws": "10,000",
        "garden.drought": f"{min(dry)} to {max(dry)}",
        "garden.dry": f"{PLAN['dry']}%",
        "garden.each": str(len(BEDS)),
        "garden.eve.soil": write(eve["soil"]) + "%",
        "garden.eve.timer": write(eve["timer"]) + "%",
        "garden.lost": "lost more" if min(kept) > 0 else "lost less",
        "garden.pour": str(PLAN["pour"]),
        "garden.share.soil": write(100 * statistics.fmean(dry) / 60) + "%",
        "garden.share.timer": write(
            100 * statistics.fmean(bed["timer"]["dryDays"] for bed in BEDS) / 60
        )
        + "%",
        "garden.size": f"{PLAN['metres']} square metres",
        "garden.threshold": f"{PLAN['threshold']}%",
        "garden.when": PLAN["when"],
    }


KNOWN = known()
NAME = re.compile(r"\[([\w.-]+)\]")
FIRST, SECOND = (
    r"\[(?:dry|water|weeds|total)\.first\]",
    r"\[(?:dry|water|weeds|total)\.second\]",
)
WHOSE = (
    (
        rf"\bcontroller (?:at )?{FIRST}",
        "the timer's figure given to the controller",
    ),
    (
        rf"\btimer (?:at )?{SECOND}",
        "the controller's figure given to the timer",
    ),
    (rf"\bnot (?:the )?{SECOND}", "the two figures the wrong way round"),
    (
        rf"{SECOND}[\w ]* with the timer",
        "the controller's figure given to the timer",
    ),
    (
        rf"{FIRST}[\w ]* with the controller",
        "the timer's figure given to the controller",
    ),
    (
        r"controller’s[\w ]* \[garden\.eve\.timer\]",
        "the soil of the timer given to the controller",
    ),
    (
        r"timer’s[\w ]* \[garden\.eve\.soil\]",
        "the soil of the controller given to the timer",
    ),
    (
        r"\[garden\.share\.timer\] of days",
        "the share of the timer as the claim",
    ),
)


def fill(text):
    return NAME.sub(lambda found: KNOWN[found[1]], text)


def sentences(piece):
    """What an invented piece must say, in the order in which it is read, without its drawing."""
    names = ["Monad"] + (["Andrea Zorzi"] if piece["medium"] != "cover" else [])
    if piece["form"] == "brand":
        return names[:1] if piece["name"] else []
    rows = [piece["title"]] if piece["form"] == "sheet" else []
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
    work = WORKS[piece["work"]]
    rows.append(work["from"])
    if piece["form"] != "open":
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


def real(key, medium):
    """What a page must say of a real result, and what it may not, whatever its order."""
    one = MONADOS[key]
    words, part = (
        MEASURES["measures"][one["name"]],
        MEASURES["parts"][one["part"]],
    )
    first, second = (group["runs"] for group in one["groups"])
    a, b = statistics.median(first), statistics.median(second)
    digits = words["digits"]
    if a != b and round(a, digits) == round(b, digits):
        digits += 1
    other, mine = (group["name"].split()[0] for group in one["groups"])
    up = b > a
    mix = max(first) >= min(second) and max(second) >= min(first)
    holds = (
        not mix
        and abs(Decimal(str(b)) - Decimal(str(a))) >= Decimal(str(a)) / 10
    )
    percent = 100 * abs(b - a) / a
    word, wrong = words["words"][up], words["words"][not up]
    plain = {"faster": "more", "slower": "less"}
    must = [
        (
            f"{write(percent)}%"
            if round(percent) < 100
            else write(abs(b - a), digits)
        )
        if holds
        else "Not clear",
        rf"({word}|{plain.get(word, word)})\b",
    ]
    never = [rf"\b{wrong}\b"]
    if medium == "cover":
        must += [
            rf"{mine} {re.escape(write(b, digits))}\b",
            rf"{other} {re.escape(write(a, digits))}\b",
        ]
        if words["when_short"]:
            must.append(words["when_short"])
        if one["contested"]:
            must.append(part["short"])
        return must, never
    must += [
        f"with {mine} than with {other}: {re.escape(write(b, digits))}",
        f"median of the {len(first)}\\.",
        *(re.escape(text) for text in (part["said"], words["when"]) if text),
        rf"No run of {other} is as {words['ways'][up]}\."
        if holds
        else (
            "The runs of the two mix" if mix else "They are less than 10% apart"
        ),
    ]
    never += [r"\bmean\b"]
    never += [r"runs of the two mix"] if not mix else [r"No run of"]
    return must, never


def judge(name, page):
    piece, have = PIECES[name], said(page)
    parts = piece.get("findings", [piece])
    if piece.get("work") == "monados":
        bad = []
        for one, text in zip(parts, cut(page, len(parts)), strict=True):
            must, never = real(one["of"], piece["medium"])
            bad += [
                f"does not say {asked!r}"
                for asked in must
                if not re.search(asked, text, re.IGNORECASE)
            ]
            bad += [f"says {no!r}" for no in never if re.search(no, text)]
        if WORKS["monados"]["address"] not in have:
            bad.append("does not say where the data is")
        return bad
    want = " ".join(fill(" ".join(sentences(piece))).split())
    if want == have:
        return []
    at = next(
        (i for i, (a, b) in enumerate(zip(want, have)) if a != b),
        min(len(want), len(have)),
    )
    return [
        f"says {have[max(0, at - 24) : at + 24]!r}, the data gives {want[max(0, at - 24) : at + 24]!r}"
    ]


def cut(page, count):
    """The words of each finding of a page."""
    head, *rest = page.split('<section class="finding"')
    assert len(rest) == count
    return [said(f'<body class="x"><section{one}') for one in rest]


def order(piece):
    if "work" not in piece or piece["work"] == "monados":
        return []
    text = " ".join(sentences(piece))
    return [
        f"{why}: {found[0]!r}"
        for rule, why in WHOSE
        for found in [re.search(rule, text)]
        if found
    ]


FAULTS = (
    ("sheet-garden", "under 17% of water", "under 41% of water"),
    ("sheet-garden", "to 8 litres", "to 80 litres"),
    ("slide-water", "over 60 days", "over 90 days"),
    ("slide-dry", "Worse in 10", "Better in 10"),
    ("slide-water", "304 litres", "999 litres"),
    ("slide-water", "33 to 40%", "30 to 40%"),
    ("cover-worse", "controller 9.6, timer 5.3", "controller 5.3, timer 9.6"),
    ("cover-worse", "Mean, 12 pairs", "12 pairs"),
    ("cover-result", "fewer litres", "more litres"),
    ("cover-open", "Sample: invented data", ""),
    (
        "slide-decision",
        "at 17% of water, the timer’s at 30%",
        "at 30% of water, the timer’s at 17%",
    ),
    ("slide-decision", "lost more", "lost less"),
    ("slide-share", "9% with the timer", "19% with the timer"),
    ("slide-unclear", "9% fewer to 1% more", "9% fewer to 1% fewer"),
    ("slide-dry", "One garden, one summer, sandy soil.", ""),
    ("slide-method", "Sample: invented data", ""),
    (
        "slide-trend",
        "from 36% in the first 5 days",
        "from 36% in the first 9 days",
    ),
    ("slide-long", "litres a bed each day", "litres each day"),
    ("real-slide-read", "median of the 3", "mean of the 3"),
    (
        "real-slide-read",
        "No run of disko is as fast.",
        "The runs of the two mix.",
    ),
    ("real-slide-read", "1,291 MiB/s, not 395", "395 MiB/s, not 1,291"),
    ("real-slide-read", "faster", "slower"),
    (
        "real-slide-read",
        "with monados than with disko",
        "with disko than with monados",
    ),
    ("real-slide-disk", "On a first read.", ""),
    (
        "real-slide-disk",
        "The runs of the two mix.",
        "No run of disko is as slow.",
    ),
    ("real-cover-name", "after 20 s idle", ""),
    ("real-cover-name", "NixOS 33", "default 33"),
    ("real-cover-read", "no AES", "desktop"),
    ("real-sheet", "Not clear", "1% slower"),
)


def spoil(name, change):
    result = copy.deepcopy(RESULTS[name])
    change(result)
    return name, result


def typed(result):
    result["rule"]["interval"] = [-9.4, -0.4]
    result["verdict"] = True


def moved(result):
    runs = result["groups"][0]["runs"]
    runs[0] -= 150
    runs[1] += 150


def swapped(result):
    first, second = result["groups"]
    first["names"], second["names"] = second["names"], first["names"]


READ = "disks / CPU without AES, NVMe / Large file, read"
DATA = (
    (
        "the interval of the weeds typed by hand, and said to hold",
        "weeds",
        typed,
    ),
    (
        "two runs of the water moved by 150 litres, the same mean",
        "water",
        moved,
    ),
    (
        "more water said to be better",
        "water",
        lambda one: one.update(better="more"),
    ),
    ("the names of two real groups swapped", READ, swapped),
    (
        "a real result said not clear",
        READ,
        lambda one: one.update(verdict=False),
    ),
    (
        "a day taken from the trend",
        "trend",
        lambda one: [bed.pop() for bed in one["beds"]],
    ),
)

if __name__ == "__main__":
    wrong = [
        line
        for name, result in RESULTS.items()
        for line in recount(name, result)
    ]
    for name, piece in PIECES.items():
        page = (HERE / f"{name}.html").read_text()
        wrong += [
            f"{name}: {line}" for line in (*judge(name, page), *order(piece))
        ]
    for line in wrong:
        print(f"FAIL {line}")
    missed = 0
    for name, old, new in FAULTS:
        page = (HERE / f"{name}.html").read_text().replace("<br>", " ")
        assert old in page, (name, old)
        if not judge(name, page.replace(old, new)):
            missed += 1
            print(f"MISSED {name}: {new!r}")
    for what, name, change in DATA:
        if not recount(*spoil(name, change)):
            missed += 1
            print(f"MISSED {what}")
    print(
        f"{len(RESULTS)} results and {len(PIECES)} pieces counted again, {len(wrong)} wrong; "
        f"{len(FAULTS)} faults put in the words and {len(DATA)} in the data, {missed} missed"
    )
    sys.exit(bool(wrong or missed))
