# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Every real result that compares two things, drawn on each medium or refused by name.

python3 trials/every.py <folder of the results of monados>
"""

import json
import sys
from collections import Counter
from pathlib import Path
from statistics import median

HERE = Path(__file__).parent.parent
sys.path.insert(0, str(HERE))

from facts import said
from measure import barlow_width
from rule import passes
from shape import Slot, two
from tokens import CAP, css, medium

RULE = {
    "apart": True,
    "name": "no run mixes, and 10% or more apart",
    "percent": 10,
}
PROOF = {"cover": 2, "sheet": 2, "slide": 3}


def found(node, path=()):
    if isinstance(node, dict):
        if "samples" in node:
            yield " / ".join(path), node
            return
        for key, value in node.items():
            yield from found(value, (*path, key))
    elif isinstance(node, list):
        for index, value in enumerate(node):
            yield from found(value, (*path, str(index)))


def results(folder):
    for path in sorted(Path(folder).glob("*.jsonl")):
        last = json.loads(path.read_text().strip().splitlines()[-1])
        for name, node in found(last):
            groups = (
                list(node["samples"].items())
                if isinstance(node["samples"], dict)
                else []
            )
            runs = [group for _, group in groups]
            number = all(
                isinstance(run, (int, float)) and not isinstance(run, bool)
                for group in runs
                for run in group
            )
            if len(groups) == 2 and number and min(map(len, runs)) >= 3:
                yield f"{path.stem} {name} {node.get('name', '')}", node, groups


def slot(tokens, lines, rows=1):
    """The place under a claim: "Not clear" stands on two rows of a cover."""
    margin = tokens["layout.margin"]
    size = tokens[f"type.claim.{lines}.size"]
    height = tokens["layout.canvas.height"] - 2 * margin
    if tokens["layout.canvas.width"] == 794:
        height = (
            height - CAP * tokens["type.title.size"] - 2 * tokens["space.part"]
        ) / 2
    return Slot(
        thing=tokens["layout.thing"],
        height=round(
            height
            - CAP * size
            - (rows - 1) * tokens[f"type.claim.{lines}.line"]
        ),
        gutter=tokens["layout.gutter"],
        under=tokens["gap.seen"],
        text=tokens["type.data.size"],
        tie=tokens["mark.tie"],
        run=(tokens["data.run.thickness"], tokens["data.run.gap"]),
        small=(
            tokens["data.run-small.thickness"],
            tokens["data.run-small.gap"],
        ),
        step=tokens["mark.step"],
    )


def digits(values, bare):
    least = min(abs(value) for value in values)
    whole = all(value == round(value) for value in values)
    return 0 if whole or least >= 10 else 1 if bare else 2


def claim(values, unit, places, bare):
    first, second = values
    change = abs(second - first)
    part = 100 * change / first if first else 100
    word = "more" if second > first else "less"
    if round(part) < 100:
        return [f"{said(part, 0)}%" + ("" if bare else f" {word}")]
    ends = ("",) if bare else (f" {unit}", f" {word}")
    return [said(change, places) + end for end in ends]


count = Counter()
drawn = {name: [] for name in PROOF}
tokens = {name: medium(name) for name in PROOF}
for name, node, groups in results(sys.argv[1]):
    levels = [median(group) for _, group in groups]
    holds = passes([group for _, group in groups], RULE)
    count["holds" if holds else "not clear"] += 1
    for carrier, lines in PROOF.items():
        bare = carrier == "cover"
        places = digits(levels, bare)
        result = {
            "better": node.get("better") or "more",
            "digits": places,
            "groups": [
                {"names": (label,), "runs": group, "short": label}
                for label, group in groups
            ],
            "statistic": "median",
            "unit": node["unit"],
            "verdict": holds,
        }
        try:
            place = slot(tokens[carrier], lines, 2 if bare and not holds else 1)
            try:
                svg = two({"bare": bare}, place, result)
            except ValueError as why:
                if "the zero" not in str(why):
                    raise
                svg = two({"bare": bare, "short": True}, place, result)
                count[f"{carrier} with a short zero"] += 1
            size = tokens[carrier][f"type.claim.{lines}.size"]
            wide, head = min(
                (barlow_width(head, size), head)
                for head in claim(levels, node["unit"], places, bare)
            )
            if holds and wide > tokens[carrier]["layout.thing"]:
                raise ValueError(f"the claim {head!r} is {wide:.0f} px wide")
        except ValueError as why:
            count[f"{carrier} refused"] += 1
            print(f"{carrier}: {name}: {why}")
        else:
            count[f"{carrier} drawn"] += 1
            said_claim = head if holds else "Not clear"
            drawn[carrier].append(
                f'<div class="shape"><b>{said_claim}</b>{svg}</div>'
            )
print(dict(count))

for carrier, cells in drawn.items():
    (HERE / f"trial-every-{carrier}.html").write_text(
        '<!doctype html><html lang="en" data-theme="light" data-context="evidence"><meta charset="utf-8"><title>Every result</title>'
        f"<style>{css(tokens[carrier])}</style>"
        '<link rel="stylesheet" href="tokens/armorer.css"><link rel="stylesheet" href="system.css">'
        "<style>html, body { width: auto; height: auto; overflow: visible } body { display: grid; grid-template-columns: repeat(8, max-content); gap: 90px 70px; padding: 40px; font: 500 40px Barlow } .shape { position: static; grid-area: auto } .shape svg { position: static; display: block } b { display: block; font-weight: 500 }</style>"
        f"<body>{''.join(cells)}</body></html>"
    )
