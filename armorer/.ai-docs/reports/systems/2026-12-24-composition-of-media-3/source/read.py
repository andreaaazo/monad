# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The sentences of the pieces that a person has read, each with the facts in the data that prove it.

No program knows what a sentence means. So a sentence enters read.json when a person has read it,
with the proofs of what it says, and with what no data proves. A changed word is a new sentence,
and the build refuses it until it is read. python3 read.py runs the proofs, and lists the rest.
"""

import json
import sys
from pathlib import Path
from statistics import mean, median

HERE = Path(__file__).parent
READ = json.loads((HERE / "read.json").read_text())
GARDEN = json.loads((HERE / "lib" / "data.json").read_text())
BEDS, PLAN, HOT = GARDEN["beds"], GARDEN["plan"], GARDEN["hot"]


def sentences(piece):
    """Every sentence of a piece as it is written, before a figure is put in."""
    if piece["form"] == "brand":
        return []
    if piece["form"] in ("open", "words"):
        out = [" ".join(piece["lines"])]
    else:
        out = [piece["title"]]
    for one in piece.get("findings", [piece]):
        if "claim" in one:
            out.append(" ".join([one["claim"], *one["proof"]]))
            out.append(one["title"])
        out += [f"{name}: {said}" for name, said in one.get("parts", ())]
    out += [" ".join(rows) for rows in piece.get("label", ())]
    out += [
        f"{part['name']}: {' '.join(part['lines'])}"
        for part in piece.get("text", ())
    ]
    return list(dict.fromkeys(out))


def unread(piece):
    return [said for said in sentences(piece) if said not in READ]


def runs(who, field):
    return [bed[who][field] for bed in BEDS]


def losses(who):
    litres = PLAN["litresPerPoint"]
    return [
        litres * (bed[who]["water"][day - 1] - bed[who]["water"][day])
        + bed[who]["pours"][day]
        + litres * GARDEN["rain"][day]
        for bed in BEDS
        for day in HOT
    ]


def eve(who):
    return mean(bed[who]["water"][HOT[0] - 1] for bed in BEDS)


def dry_days(who, days):
    return sum(
        bed[who]["water"][day] < PLAN["dry"] for bed in BEDS for day in days
    )


def dry_is_under():
    """The days counted as too dry are those that end under the limit; the data keeps one decimal."""
    return all(
        abs(
            sum(day < PLAN["dry"] for day in bed[who]["water"])
            - bed[who]["dryDays"]
        )
        <= 1
        for bed in BEDS
        for who in ("soil", "timer")
    )


def heat_dries():
    """Most of the days too dry of the controller are the hot ones and those after them."""
    in_heat = dry_days("soil", HOT)
    return in_heat > 0.6 * dry_days("soil", range(GARDEN["days"]))


PROOFS = {
    "beds": lambda: (
        len(BEDS) == 12 and all({"soil", "timer"} <= bed.keys() for bed in BEDS)
    ),
    "controller less water": lambda: (
        mean(runs("soil", "litres")) < mean(runs("timer", "litres"))
    ),
    "controller more dry days": lambda: (
        mean(runs("soil", "dryDays")) > mean(runs("timer", "dryDays"))
    ),
    "controller fewer weeds, not clear": lambda: (
        mean(runs("soil", "weeds")) < mean(runs("timer", "weeds"))
    ),
    "controller waters by the soil": lambda: (
        all(
            pour == 0 or before < PLAN["threshold"] + 5
            for bed in BEDS
            for before, pour in zip(
                bed["soil"]["water"], bed["soil"]["pours"][1:], strict=False
            )
        )
        and any(pour == 0 for bed in BEDS for pour in bed["soil"]["pours"])
    ),
    "dry is under the limit": dry_is_under,
    "heat dries": heat_dries,
    "lost more than a pour": lambda: (
        min(losses("soil")) > PLAN["pour"]
        and min(losses("timer")) > PLAN["daily"]
    ),
    "met the heat drier": lambda: eve("soil") < eve("timer"),
    "timer waters each day": lambda: all(
        0.8 * PLAN["daily"] < pour < 1.2 * PLAN["daily"]
        for bed in BEDS
        for pour in bed["timer"]["pours"]
    ),
    "water fell": lambda: all(
        median(bed["timer"]["water"][:5]) > median(bed["timer"]["water"][-5:])
        for bed in BEDS
    ),
}


if __name__ == "__main__":
    pieces = json.loads((HERE / "pieces.json").read_text())
    said = {
        one
        for piece in pieces.values()
        if "claim" in piece
        or "findings" in piece
        and "claim" in piece["findings"][0]
        or "text" in piece
        or piece["form"] == "open"
        for one in sentences(piece)
    }
    wrong = [f"NOT READ {one}" for one in sorted(said - READ.keys())]
    wrong += [f"NOT SAID ANY MORE {one}" for one in sorted(READ.keys() - said)]
    for name, proof in PROOFS.items():
        if not proof():
            wrong.append(f"FALSE {name}")
    used = {proof for one in READ.values() for proof in one["proved"]}
    wrong += [f"NO SENTENCE NEEDS {name}" for name in PROOFS.keys() - used]
    wrong += [f"NO PROOF NAMED {name}" for name in used - PROOFS.keys()]
    for line in wrong:
        print(line)
    for who, pour in (("soil", PLAN["pour"]), ("timer", PLAN["daily"])):
        lost = losses(who)
        first, last = HOT[0], HOT[-1] + 1
        print(
            f"{who}: lost {min(lost):.1f} to {max(lost):.1f} l a hot day, over a pour of {pour} l in "
            f"{sum(one > pour for one in lost)} of {len(lost)} cases; days too dry before, in and after the heat: "
            f"{dry_days(who, range(first))}, {dry_days(who, HOT)}, {dry_days(who, range(last, GARDEN['days']))}; "
            f"counted by the study: {sum(runs(who, 'dryDays'))}"
        )
    alone = [one for one in READ.values() if one.get("person")]
    print(
        f"{len(said)} sentences, {len(PROOFS)} proofs, {len(alone)} sentences with a part that only a person reads; {len(wrong)} wrong"
    )
    sys.exit(bool(wrong))
