# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What each canvas must say and draw, read from the data by the same own reading as the pages."""

import json
import sys
from pathlib import Path

from expect import CASES, SPACE, change, comparison, digits_of, judged, level

PIECES = {
    "cover-holds": ("down",),
    "cover-unclear": ("mixed",),
    "sheet-two": ("up", "down"),
    "slide-holds": ("up",),
    "slide-too-little": ("short",),
    "slide-unclear": ("mixed",),
}


def wanted(key, piece, first):
    result = CASES[key]
    cover = piece.startswith("cover")
    drawn = comparison(result)
    runs = [t["runs"] for t in result["things"]]
    found = judged(result, *runs)
    holds = found["why"] == "holds"
    digits = digits_of(
        result, [level(r, "median") for r in runs], [x for r in runs for x in r]
    )
    claim = "Not clear"
    if holds:
        claim = change(result, found, digits)[1:].replace(SPACE, " ")
        claim = claim.split(" ")[0] if cover else claim
    names = [t["name"] for t in result["things"]]
    (_, start), (_, end) = (g["level"] for g in drawn["groups"])
    if cover:
        says = [f"{names[1]} {end}, {names[0].split()[0]} {start}"]
    else:
        unit = f" {result['unit']}"
        says = [
            [f"{end} with {names[1]}", f"{end}{unit} with {names[1]}"],
            f"{start} with the {names[0]}",
            "from the lowest",
        ]
    says += [[c["long"], c["short"]] for c in result["conditions"]]
    says += [f"median of {len(runs[0])} runs", result["unit"]]
    way = ("more" if found["end"] > found["start"] else "less") if holds else ""
    return {
        "claim": claim,
        "cover": cover,
        "groups": drawn["groups"],
        "holds": holds,
        "measure": result["measure"],
        "node": holds and first,
        "says": says,
        "size": 112 if cover and not holds else 0,
        "way": way,
    }


if __name__ == "__main__":
    out = {
        piece: [wanted(key, piece, not i) for i, key in enumerate(keys)]
        for piece, keys in PIECES.items()
    }
    Path(sys.argv[1]).write_text(json.dumps(out, ensure_ascii=False))
