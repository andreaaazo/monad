# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What each drawing must say and measure, read from the data by code that no drawing uses."""

import json
import math
import sys
from decimal import ROUND_HALF_UP, Decimal
from fractions import Fraction
from itertools import groupby
from pathlib import Path

HERE = Path(__file__).parent
CASES = json.loads((HERE / "cases.json").read_text(), parse_float=Decimal)
EVERY = json.loads((HERE / "every.json").read_text(), parse_float=Decimal)
STATES = json.loads((HERE / "states.json").read_text(), parse_float=Decimal)
SPACE = "\u00a0"


def half(x, digits):
    exact = Decimal(x.numerator) / Decimal(x.denominator)
    return exact.quantize(Decimal(1).scaleb(-digits), ROUND_HALF_UP)


def text(x, digits):
    shown = half(Fraction(x), digits)
    return ("−" if shown < 0 else "") + f"{abs(shown):,}"


def level(runs, statistic):
    ordered = sorted(map(Fraction, runs))
    if statistic == "mean":
        return sum(ordered) / len(ordered)
    middle = len(ordered) // 2
    if len(ordered) % 2:
        return ordered[middle]
    return (ordered[middle - 1] + ordered[middle]) / 2


def digits_of(result, levels, runs):
    if "digits" in result:
        return result["digits"]
    known = [abs(x) for x in levels if x]
    least = min(known) if known else Fraction(0)
    if all(Fraction(x).denominator == 1 for x in runs) or least >= 10:
        return 0
    if least >= Fraction(1, 10):
        return 2
    return 1 - math.floor(math.log10(least))


def with_unit(result, said):
    return (
        f"{said}%"
        if result["unit"] == "%"
        else f"{said}{SPACE}{result['unit']}"
    )


def judged(result, first, second):
    if not first or not second:
        return {"why": "missing"}
    kind = result["statistic"]
    start, end = level(first, kind), level(second, kind)
    asks = max(
        Fraction(result["rule"].get("percent", 0)) * abs(start) / 100,
        Fraction(result["rule"].get("least", 0)),
    )
    found = {"asks": asks, "end": end, "start": start}
    if len(first) < 2 or len(second) < 2:
        return found | {"why": "one run"}
    mixed = not (max(first) < min(second) or max(second) < min(first))
    if mixed:
        return found | {"why": "mixed"}
    far = abs(end - start) >= asks and end != start
    return found | {"why": "holds" if far else "too little"}


def change(result, found, digits):
    start, end = found["start"], found["end"]
    sign = "+" if end > start else "−"
    if start and result["unit"] != "%":
        part = 100 * abs(end - start) / abs(start)
        asks = (
            result["rule"].get("percent", 0)
            if found["why"] == "too little"
            else 0
        )
        places = 0
        while places < 4 and (
            (half(part, places) == 0 and part > 0)
            or (asks and half(part, places) >= asks)
        ):
            places += 1
        if half(part, places) < 100:
            return f"{sign}{half(part, places)}%"
    apart = abs(half(end, digits) - half(start, digits))
    unit = "points" if result["unit"] == "%" else result["unit"]
    return f"{sign}{apart:,}{SPACE}{unit}"


def count(n, noun):
    return f"one {noun}" if n == 1 else f"{n}{SPACE}{noun}s"


def span(runs, digits):
    low, high = text(min(runs), digits), text(max(runs), digits)
    return f"all {low}" if low == high else f"{low} to {high}"


def asked(result, found):
    share, least = (
        result["rule"].get("percent", 0),
        result["rule"].get("least", 0),
    )
    if share and Fraction(share) * abs(found["start"]) / 100 >= least:
        return f"{share}%"
    return with_unit(result, str(least))


def outcomes(result):
    ordered = sorted(result["thing"]["runs"])
    gaps = [b - a for a, b in zip(ordered, ordered[1:])]
    cut = gaps.index(max(gaps)) + 1
    return [
        {**result["thing"], "runs": ordered[:cut]},
        {**result["thing"], "runs": ordered[cut:]},
    ]


def number(x):
    return float(Fraction(x))


def comparison(result, alone=False):
    parts = result["kind"] == "outcomes"
    things = outcomes(result) if parts else result["things"]
    kind = result.get("statistic", "median")
    runs = [sorted(t.get("runs") or []) for t in things]
    levels = [level(r, kind) if r else None for r in runs]
    digits = digits_of(result, levels, [x for r in runs for x in r])
    found = [] if parts else [judged(result, runs[0], r) for r in runs[1:]]
    lead = next((i for i, v in enumerate(found) if v["why"] == "holds"), 0)
    same = len({len(r) for r in runs}) == 1
    groups, steps = [], []
    for k, (thing, ordered) in enumerate(zip(things, runs)):
        verdict = found[k - 1] if k and found else None
        told = ""
        if verdict and (len(things) > 2 or verdict["why"] == "too little"):
            silent = {"missing": "", "mixed": "not clear", "one run": ""}
            told = silent.get(verdict["why"])
            if told is None:
                told = change(result, verdict, digits)
        size = thing.get("missing", "") if not ordered else ""
        if ordered and (parts or not same):
            size = count(len(ordered), result["each"])
        own = (
            not parts
            and len(ordered) > 1
            and (kind == "mean" or len(ordered) % 2 == 0)
        )
        groups.append(
            {
                "level": None
                if parts or not ordered
                else [number(levels[k]), text(levels[k], digits)],
                "name": thing["name"] if not (parts and k) else "",
                "own": own,
                "range": span(ordered, digits) if len(ordered) > 1 else "",
                "runs": [[number(x), text(x, digits)] for x in ordered],
                "size": size,
                "verdict": told,
            }
        )
        if verdict and verdict["why"] in ("holds", "too little"):
            way = 1 if verdict["end"] > verdict["start"] else -1
            holds = verdict["why"] == "holds"
            steps.append(
                {
                    "asked": "" if holds else f"needs {asked(result, verdict)}",
                    "from": number(verdict["start"]),
                    "holds": holds,
                    "k": k,
                    "node": holds and k == lead + 1,
                    "to": number(verdict["end"])
                    if holds
                    else number(verdict["start"] + way * verdict["asks"]),
                }
            )
    unlike = any(len(set(r)) > 1 for r in runs)
    sizes = [len(r) for r in runs]
    foot = [
        with_unit(result, "0"),
        f"{result['better']} is better" if result.get("better") else "",
        count(sum(sizes), result["each"])
        if parts
        else (f"{count(sizes[0], result['each'])}{SPACE}each" if same else ""),
        "lowest first" if unlike else "",
    ]
    said = ", ".join(filter(None, foot))
    if len(things) > 2 and steps:
        said += (
            f". Each step is from {things[0].get('said', things[0]['name'])}"
        )
    if alone and result["conditions"]:
        limits = ", ".join(c["long"] for c in result["conditions"])
        said += f". {limits[0].upper()}{limits[1:]}"
    every = [x for r in runs for x in r]
    return {
        "foot": said,
        "form": "comparison",
        "groups": groups,
        "high": number(max([0, *every])),
        "low": 0,
        "measure": result["measure"],
        "parts": parts,
        "steps": steps,
        "unit": with_unit(result, ""),
        "words": [],
    }


def percent(x):
    shown = half(x, 1)
    return (
        "0%" if shown == 0 else ("−" if shown < 0 else "+") + f"{abs(shown):,}%"
    )


def closer(result):
    things = result["things"]
    kind = result["statistic"]
    found = judged(result, things[0]["runs"], things[1]["runs"])
    start = found["start"]
    way = 1 if found["end"] > start else -1
    goal = way * 100 * found["asks"] / start
    groups = []
    for k, thing in enumerate(things):
        near = sorted(100 * (Fraction(x) / start - 1) for x in thing["runs"])
        middle = level(near, kind)
        groups.append(
            {
                "level": [number(middle), percent(middle)] if k else None,
                "name": thing["name"],
                "own": False,
                "range": f"{percent(near[0])} to {percent(near[-1])}",
                "runs": [[number(x), percent(x)] for x in near],
                "size": "",
                "verdict": "",
            }
        )
    every = [x for g in groups for x, _ in g["runs"]] + [0, number(goal)]
    first = things[0].get("said", things[0]["name"])
    runs = f"{count(len(things[0]['runs']), result['each'])}{SPACE}each"
    return {
        "foot": f"0% is the {kind} of {first}, {runs}, lowest first",
        "form": "closer",
        "groups": groups,
        "high": max(every),
        "low": min(every),
        "measure": result["measure"],
        "parts": False,
        "steps": [],
        "unit": "",
        "words": [
            [0, "0%"],
            [
                number(goal),
                f"{'+' if way > 0 else '−'}{asked(result, found)}, needed",
            ],
        ],
    }


def pairs(result):
    first, second = result["things"]
    each = sorted(
        Fraction(b) - Fraction(a) for a, b in zip(first["runs"], second["runs"])
    )
    middle = level(each, result["statistic"])
    digits = digits_of(result, [middle], each)

    def signed(x):
        shown = half(x, digits)
        return (
            "0"
            if shown == 0
            else ("−" if shown < 0 else "+") + f"{abs(shown):,}"
        )

    names = [t.get("said", t["name"]) for t in (second, first)]
    foot = [
        f"{signed(each[0])} to {signed(each[-1])}{SPACE}{result['unit']}",
        count(len(each), "pair"),
        f"{result['better']} is better",
        "lowest first",
    ]
    return {
        "foot": f"{names[0]} less {names[1]}: {', '.join(foot)}",
        "form": "pairs",
        "groups": [
            {
                "level": [number(middle), signed(middle)],
                "name": "",
                "own": len(each) % 2 == 0,
                "range": "",
                "runs": [[number(x), signed(x)] for x in each],
                "size": "",
                "verdict": "",
            }
        ],
        "high": number(max(0, each[-1])),
        "low": number(min(0, each[0])),
        "measure": result["measure"],
        "parts": False,
        "steps": [],
        "unit": with_unit(result, ""),
        "words": [[0, f"{with_unit(result, '0')}, no difference"]],
    }


def trend(result):
    claims = result.get("claims")
    names = (
        claims["series"] if claims else [s["name"] for s in result["series"]]
    )
    series = [
        next(s for s in result["series"] if s["name"] == n) for n in names
    ]
    every = [x for s in result["series"] for x in s["runs"] if x is not None]
    digits = digits_of(result, [Fraction(x) for x in every], every)
    rows = []
    for i, one in enumerate(series):
        row = {
            "head": one["name"],
            "runs": [
                None if x is None else [number(x), text(x, digits)]
                for x in one["runs"]
            ],
            "step": None,
        }
        if claims:
            ends = claims["ends"]
            at = [j for j, x in enumerate(one["runs"]) if x is not None]
            known = [one["runs"][j] for j in at]
            found = judged(result, known[:ends], known[-ends:])
            row["head"] += (
                f"{text(found['start'], digits)} to {text(found['end'], digits)}, "
                + (
                    change(result, found, digits)
                    if found["why"] == "holds"
                    else "not clear"
                )
            )
            if found["why"] == "holds":
                row["step"] = {
                    "a": at[ends - 1] + 1,
                    "b": at[-ends],
                    "from": number(found["start"]),
                    "node": i == 0,
                    "to": number(found["end"]),
                }
        rows.append(row)
    marks = [m["full"] for m in result["marks"]]
    foot = [f"In {result['unit']}"]
    if result.get("better"):
        foot.append(f"{result['better']} is better")
    foot.append(f"one mark a {result['each']}")
    said = f"{', '.join(foot)}, {marks[0]} to {marks[-1]}."
    if claims:
        n, each = claims["ends"], result["each"]
        said += (
            f" The step goes from the {result['statistic']} of the first {n} {each}s"
            f" to that of the last {n}. It holds: no {each} of one passes a {each}"
            " of the other."
        )
    return {
        "dates": [m.get("mark", "") for m in result["marks"]],
        "foot": said,
        "form": "trend",
        "full": marks,
        "high": number(max(every)),
        "measure": result["measure"],
        "rows": rows,
    }


def table(results):
    kinds = {}
    for result in results:
        kind = (
            "yes or no"
            if result["kind"] == "answers"
            else ", ".join(filter(None, [result["unit"], result.get("better")]))
        )
        kinds.setdefault(kind, []).append(result)
    many = len(results[0]["things"]) > 2
    sizes = {
        len(t["runs"]) for r in results for t in r["things"] if t.get("runs")
    }
    rows = []
    for kind, members in kinds.items():
        own = []
        for result in members:
            runs = [sorted(t.get("runs") or []) for t in result["things"]]
            levels = [
                level(r, result["statistic"]) if r else None for r in runs
            ]
            every = [x for r in runs for x in r]
            own.append(digits_of(result, levels, every) if every else 0)
        digits = max(own)
        for result, places in zip(members, own):
            things = result["things"]
            runs = [sorted(t.get("runs") or []) for t in things]
            answers = result["kind"] == "answers"
            found = [
                None if answers else judged(result, runs[0], r)
                for r in runs[1:]
            ]

            def verdict(k):
                v = found[k - 1]
                if answers:
                    a, b = things[0]["answer"], things[k]["answer"]
                    if a == b:
                        return "the same"
                    return (
                        "better"
                        if b == (result["better"] == "more")
                        else "worse"
                    )
                if v["why"] == "missing":
                    return "no result"
                if v["why"] == "one run":
                    if len({len(r) for r in runs}) == 1:
                        return f"one {result['each']} each"
                    one = 0 if len(runs[0]) == 1 else k
                    return f"one {result['each']} of {things[one]['name']}"
                if v["why"] == "mixed":
                    return "not clear"
                said = change(result, v, places)
                if v["why"] == "too little":
                    return f"not clear, {said}"
                if not result.get("better"):
                    return said
                good = (v["end"] < v["start"]) == (result["better"] == "less")
                return f"{said}, {'better' if good else 'worse'}"

            cells = []
            for k, (thing, ordered) in enumerate(zip(things, runs)):
                if answers:
                    value = "yes" if thing["answer"] else "no"
                elif ordered:
                    value = text(level(ordered, result["statistic"]), digits)
                else:
                    value = "none"
                told = verdict(k) if k and many else ""
                if told.startswith("one "):
                    told = ""
                extra = [span(ordered, digits) if len(ordered) > 1 else ""]
                if ordered and len(sizes) > 1:
                    extra.append(count(len(ordered), result["each"]))
                extra.append(thing.get("missing", ""))
                cells.append(
                    {
                        "range": ", ".join(filter(None, extra)),
                        "value": value,
                        "verdict": told,
                    }
                )
            rows.append(
                {
                    "cells": cells,
                    "change": "" if many else verdict(1),
                    "kind": kind,
                    "measure": result["measure"],
                    "runs": [[number(x) for x in r] for r in runs],
                    "steps": [
                        [k + 1, number(v["start"]), number(v["end"])]
                        for k, v in enumerate(found)
                        if v and v["why"] == "holds"
                    ],
                }
            )
    each = f"{count(min(sizes), 'run')}{SPACE}each" if len(sizes) == 1 else ""
    how = "each short line is one run, lowest first, on the zero of its row"
    if sizes == {1}:
        each, how = "one run each", "so no difference is claimed"
    lead = ", ".join(filter(None, [each, how if sizes else ""])) + "."
    return {
        "form": "table",
        "lead": lead[0].upper() + lead[1:] if sizes else "",
        "names": [t["name"] for t in results[0]["things"]],
        "rows": rows,
    }


DRAW = {"closer": closer, "comparison": comparison, "pairs": pairs}


def of(entry):
    result = entry["result"]
    return DRAW[entry["form"]](
        CASES[result] if isinstance(result, str) else result
    )


def pages():
    states, edges = ([of(e) for e in STATES[k]] for k in ("states", "edges"))
    things = [
        comparison(e["result"])
        for e in EVERY
        if e["result"]["kind"] == "things"
    ]
    parts = {}
    for one in EVERY:
        names = tuple(t["name"] for t in one["result"]["things"])
        parts.setdefault((one["from"], one["part"], names), []).append(
            one["result"]
        )
    return {
        "cases": [
            comparison(CASES[k])
            for k in ("up", "mixed", "down", "short", "two", "one")
        ],
        "edges-least": edges,
        "edges-phone": edges,
        "edges-wide": edges,
        "every-full": things,
        "every-least": things,
        "every-phone": things,
        "every-table": [table(r) for r in parts.values()],
        "every-wide": things,
        "readme-dark": [comparison(CASES["up"], alone=True)],
        "readme-light": [comparison(CASES["up"], alone=True)],
        "sheet": [comparison(CASES["short"]), table(CASES["table"])],
        "specimen": [comparison(CASES["share"]), trend(CASES["chroma"])],
        "states-least": states,
        "states-phone": states,
        "states-phone-dark": states,
        "states-wide": states,
        "states-wide-dark": states,
        "table": [table(CASES["table"]), table(CASES["sound"])],
        "trend": [trend(CASES["ice"]), trend(CASES["trend"])],
    }


if __name__ == "__main__":
    stories = json.loads((HERE / "expected.json").read_text())
    Path(sys.argv[1]).write_text(
        json.dumps(
            {
                name: {"figures": figures, "stories": stories.get(name, [])}
                for name, figures in pages().items()
            },
            ensure_ascii=False,
        )
    )
