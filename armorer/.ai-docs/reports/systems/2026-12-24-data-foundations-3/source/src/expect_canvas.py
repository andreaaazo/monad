# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What each canvas must say and draw, read from the data by the same own reading as the pages.

Its sentences are put together here again, from the words of the data and the numbers of expect.py.
"""

import json
import sys
from pathlib import Path

from expect import CASES, EVERY, SPACE, change, comparison, judged

PIECES = {
    "cover-holds": ("down",),
    "cover-unclear": ("mixed",),
    "sheet-two": ("up", "down"),
    "slide-holds": ("up",),
    "slide-too-little": ("short",),
    "slide-unclear": ("mixed",),
}
TWO = [
    e["result"]
    for e in EVERY
    if e["result"]["kind"] == "things"
    and len(e["result"]["things"]) == 2
    and min(len(t["runs"]) for t in e["result"]["things"]) > 1
]


def upper(said):
    return said[0].upper() + said[1:]


def short(thing):
    return thing.get("short", thing["name"])


def told(result, kind):
    """Every way in which this medium may say a result: its claims with their proofs, its labels, its zeros."""
    words = result["words"]
    unit = result["unit"]
    first, second = result["things"]
    drawn = comparison(result)
    start, end = (g["level"][1] for g in drawn["groups"])
    found = judged(result, first["runs"], second["runs"])
    holds = found["why"] == "holds"
    up = found["end"] > found["start"]
    word = words["words"][up]
    counts = words["words"][0] == "fewer"
    more = ("fewer" if counts else "less", "more")[up]
    named = "{unit}" in words["difference"]
    rate = unit.startswith("per ")
    tail = f" {unit}" if named or not (counts or rate) else ""
    number = ""
    if holds:
        digits = max(len(x.partition(".")[2]) for x in (start, end))
        number = change(result, found, digits)[1:].split(SPACE)[0]
    percent = number.endswith("%")

    def filled(text, said):
        return text.replace("{word}", said).replace("{unit}", unit)

    limits = [words["when"]] if "when" in words else []
    limits += result["conditions"]
    better = f"{result['better']} is better"
    unlike = any(len(set(t["runs"])) > 1 for t in (first, second))
    zero = any(float(x.replace(",", "")) == 0 for x in (start, end))
    n = len(first["runs"])
    if kind == "cover":
        row = f"{short(second)} {end}, {short(first)} {start}"
        rows = f"{short(second)} {end}{tail}, {short(first)} {start}{tail}"
        gap, own = (
            filled(words["difference"], more),
            filled(words["percent"], word),
        )
        front = "" if holds else "if "
        after = f", {unit}" if tail else ""
        ways = [f"{front}{gap}: {row}", f"{front}{gap}: {rows}"]
        if percent or not holds:
            ways += [f"{front}{own}{after}: {row}", f"{front}{own}: {rows}"]
        claim = number if holds else "Not clear"
        opening = [unit] if rate else []
        runs = f"{n} {result['each']['many']}"
        labels = [
            upper(", ".join([*opening, *how, *(c["short"] for c in limits)]))
            for how in ([f"{result['statistic']} of {runs}"], [runs], [])
        ]
        aside = ["lowest first"] if unlike else []
        zeros = [", ".join([*([] if zero else ["0"]), *aside])]
        zeros += [] if zero else ["0"]
        return [[claim, way] for way in ways], labels, zeros
    pair = (
        f"{end}{tail} with both"
        if start == end
        else f"{end}{tail}, not {start}"
    )
    whole = filled(words["whole"], word)
    than = f"with {short(second)} than with {short(first)}: {pair}."
    each = result["each"]
    rule = f"{result['rule']['percent']}%"
    if holds:
        size = number if percent or not tail else f"{number} {unit}"
        text = f"{size} {whole} {than} No {each['one']} of {short(first)} is as {words['ways'][up]}."
    elif found["why"] == "mixed":
        text = f"Not clear if {words['verb']} {whole} {than} The {each['many']} of the two mix."
    else:
        text = f"Not clear if {words['verb']} {whole} {than} They are less than {rule} apart."
    how = f"Each line is a {each['one']}, from the lowest; each value is the {result['statistic']} of the {n}."
    where = upper(", ".join(c["long"] for c in limits)) + "."
    heads = ("How it was measured ", "The conditions ")
    a, b = heads if kind == "sheet" else ("", "")
    labels = [
        f"{a}{how}{more_} {b}{where}" for more_ in ("", f" {upper(better)}.")
    ]
    ground = "" if zero else ("0" if unit == "%" else "0 ")
    return (
        [[None, text]],
        labels,
        [f"{ground}{unit}, {better}", f"{ground}{unit}"],
    )


def heard(result):
    """What a screen reader hears for the drawing."""
    limits = [c["long"] for c in result["conditions"]]
    drawn = comparison(result)
    unlike = any(len(set(t["runs"])) > 1 for t in result["things"])
    order = ", lowest first" if unlike else ""
    parts = [", ".join([result["measure"], result["unit"], *limits])]
    for g in drawn["groups"]:
        runs = "; ".join(x for _, x in g["runs"])
        parts.append(
            f"{g['name']}{order}: {runs}; {result['statistic']} {g['level'][1]}"
        )
    return " ".join(f"{part}." for part in parts)


def wanted(result, kind, first):
    found = judged(result, *(t["runs"] for t in result["things"]))
    holds = found["why"] == "holds"
    ways, labels, zeros = told(result, kind)
    return {
        "alt": heard(result),
        "cover": kind == "cover",
        "groups": comparison(result)["groups"],
        "holds": holds,
        "labels": labels,
        "measure": result["measure"],
        "node": holds and first,
        "size": 112 if kind == "cover" and not holds else 0,
        "ways": ways,
        "zeros": zeros,
    }


def piece(results, kind):
    holds = [
        judged(r, *(t["runs"] for t in r["things"]))["why"] == "holds"
        for r in results
    ]
    first = holds.index(True) if any(holds) else None
    return [wanted(r, kind, i == first) for i, r in enumerate(results)]


if __name__ == "__main__":
    folder, target = map(Path, sys.argv[1:])
    out = {
        name: [piece([CASES[k] for k in keys], name.split("-")[0])]
        for name, keys in PIECES.items()
    }
    for kind in ("cover", "sheet", "slide"):
        index = json.loads((folder / f"every-{kind}.json").read_text())
        out[f"every-{kind}"] = [
            piece([TWO[i] for i in one], kind) for one in index
        ]
    target.write_text(json.dumps(out, ensure_ascii=False))
