# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The pages of the pieces, from their content, the results and the tokens: python3 build.py [piece]...

What the data does not hold is refused: a figure typed by hand, a claim against its verdict,
a cover that does not name both things, a claim with a proof of one line.
"""

import json
import re
import sys
from html import escape
from pathlib import Path

from facts import RESULTS, fill
from measure import barlow_width, bearing, width
from rule import passes
from shape import Slot, draw
from tokens import css, medium

HERE = Path(__file__).parent
CAP = 0.7
UNCLEAR = "Not clear"
OWNED = ("sheet", "slide")
MEASURED = re.compile(r"^\[[\w-]+\.(difference|percent|points|share\.\w+)\]")
WORKS = json.loads((HERE / "works.json").read_text())


def lines(rows, tokens, room=None, size="type.body.size"):
    """Rows that stand as written: one wider than its place is refused, never wrapped."""
    room = room or (
        tokens["layout.canvas.width"]
        - tokens["layout.axis"]
        - tokens["layout.margin"]
    )
    said = [fill(row) for row in rows]
    for row in said:
        wide = (barlow_width if "title" in size else width)(row, tokens[size])
        if wide > room:
            raise ValueError(f"{row!r} is {wide:.0f} px, and has {room:.0f}")
    return "<br>".join(escape(row, quote=False) for row in said)


def holds(key):
    """The verdict of a result, which must be what its own rule gives."""
    result = RESULTS[key]
    rule = result["rule"]
    if "interval" in rule:
        low, high = rule["interval"]
        given = not low <= 0 <= high
    else:
        given = passes([group["runs"] for group in result["groups"]], rule)
    if given != result["verdict"]:
        raise ValueError(
            f"{key} is said to hold: {result['verdict']}, and its rule gives {given}"
        )
    return given


def checked(piece):
    """A claim says what its result allows."""
    said = fill(piece["claim"])
    if (said == UNCLEAR) == holds(piece["of"]):
        raise ValueError(f"{said!r} against the verdict of {piece['of']}")
    if said != UNCLEAR and not MEASURED.match(piece["claim"]):
        raise ValueError(f"{said!r} is not a length that the drawing measures")
    percent = re.match(r"(\d+)%", said)
    if percent and int(percent[1]) >= 100:
        raise ValueError(
            f"{said!r}: from 100% a difference is said in its unit"
        )
    if piece.get("medium") == "cover":
        words = " ".join(piece["proof"])
        for group in RESULTS[piece["of"]]["groups"]:
            if group["short"] not in words:
                raise ValueError(f"the cover does not name {group['short']!r}")
    return said


def source(piece):
    """Where it comes from; a cover gives the address alone, unless the data is invented."""
    work = WORKS[piece["work"]]
    rows = [work["from"], piece.get("address", work["address"])]
    if piece["medium"] == "cover" and not work["invented"]:
        rows = rows[1:]
    return f'<p class="from" data-part="from">{"<br>".join(rows)}</p>'


def whose(piece):
    owner = (
        '<span class="owner">Andrea Zorzi</span>'
        if piece["medium"] in OWNED
        else ""
    )
    return f'<p class="whose" data-part="name"><b class="heading">Monad</b>{owner}</p>'


def limits(piece, tokens):
    return "".join(
        f'<p class="limits" data-part="limits">{lines(group, tokens)}</p>'
        for group in piece.get("label", [])
    )


def named(parts, tag):
    return "".join(
        f'<section data-part="limits"><{tag} class="heading">{name}</{tag}><p>{text}</p></section>'
        for name, text in parts
    )


def rows_of(piece, said):
    """The words of a verdict are too wide for a cover, and keep their size on two rows."""
    return (
        said.split()
        if piece.get("medium") == "cover" and said == UNCLEAR
        else [said]
    )


def claim(piece, tokens, node, tag="h1"):
    """The number at its corner, the line that leaves its foot for the node, and its proof."""
    said = checked(piece) if "of" in piece else fill(piece["claim"])
    if len(piece["proof"]) < 2:
        raise ValueError(f"{said!r} has a proof of one line")
    step = f"type.claim.{len(piece['proof'])}"
    size = tokens[f"{step}.size"]
    rows = rows_of(piece, said)
    style = (
        f"--claim-size:{size}px;--claim-tracking:{tokens[f'{step}.tracking']}px;"
        f"--claim-bearing:{bearing(said, size):.1f}px"
    )
    marks = (
        '<i class="lead" aria-hidden="true"></i><i class="node" aria-hidden="true"></i>'
        if node
        else ""
    )
    return (
        f'<hgroup><{tag} class="claim" data-part="claim" style="{style}" aria-label="{escape(fill(piece["title"]))}">'
        f"<span>{'<br>'.join(rows)}</span>{marks}</{tag}>"
        f'<p class="proof" data-part="proof">{lines(piece["proof"], tokens)}</p></hgroup>'
    )


def more(piece, tokens):
    """What the second row of a claim takes from the drawing under it."""
    rows = rows_of(piece, fill(piece["claim"]))
    return (len(rows) - 1) * tokens[f"type.claim.{len(piece['proof'])}.line"]


def told(piece):
    """What a short zero leaves out stands in the words of the piece."""
    spec = piece.get("shape", {})
    better = f"{RESULTS[piece['of']]['better']} is better"
    words = " ".join(
        [
            *piece["proof"],
            *(row for rows in piece.get("label", ()) for row in rows),
        ]
    )
    if spec.get("short") and better not in words.lower():
        raise ValueError(
            f"the zero leaves {better!r} to the label, which does not say it"
        )


def shape(piece, tokens, height):
    told(piece)
    size = tokens[f"type.claim.{len(piece['proof'])}.size"]
    slot = Slot(
        thing=tokens["layout.thing"],
        height=round(height - CAP * size - more(piece, tokens)),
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
    return f'<div class="shape" data-part="shape">{draw({"of": piece["of"], **piece.get("shape", {})}, slot)}</div>'


def proof(piece, tokens):
    height = tokens["layout.canvas.height"] - 2 * tokens["layout.margin"]
    return (
        f'<section class="finding" style="--claim-more:{more(piece, tokens)}px">{claim(piece, tokens, holds(piece["of"]))}{shape(piece, tokens, height)}'
        f'<div class="label">{limits(piece, tokens)}{source(piece)}{whose(piece)}</div></section>'
    )


def decision(piece, tokens):
    parts = [
        (part["name"], lines(part["lines"], tokens)) for part in piece["text"]
    ]
    return (
        f'<section class="finding">{claim(piece, tokens, False)}'
        f'<div class="label">{named(parts, "h2")}{source(piece)}{whose(piece)}</div></section>'
    )


def sheet(piece, tokens):
    """The title of the page, then its findings; the node stands on the first that holds."""
    findings = piece["findings"]
    height = (
        tokens["layout.canvas.height"]
        - 2 * tokens["layout.margin"]
        - tokens["sheet.head"]
        - tokens["space.part"] * (len(findings) - 1)
    )
    each = height / len(findings)
    wide = tokens["layout.canvas.width"] - 2 * tokens["layout.margin"]
    first = next(
        (index for index, one in enumerate(findings) if holds(one["of"])), None
    )
    out = [
        f'<h1 class="title" data-part="title">{lines([piece["title"]], tokens, wide, "type.title.size")}</h1>'
    ]
    for index, finding in enumerate(findings):
        parts = [(name, fill(text)) for name, text in finding["parts"]]
        end = (
            f"{source(piece)}{whose(piece)}"
            if index == len(findings) - 1
            else ""
        )
        out.append(
            f'<section class="finding" style="height:{each:g}px">{claim(finding, tokens, index == first, "h2")}'
            f'{shape(finding, tokens, each)}<div class="label">{named(parts, "h3")}{end}</div></section>'
        )
    return "".join(out)


def opening(piece, tokens):
    title = lines(piece["lines"], tokens, None, "type.title.size")
    return (
        f'<img class="work" data-art src="artwork/{piece["art"]}" alt="Violet lines on black that go dark before the title.">'
        f'<section class="finding"><h1 class="title statement" data-part="title" data-one>{title}</h1>'
        f'<div class="label">{whose(piece)}</div></section>'
    )


def words(piece, tokens):
    parts = [
        (part["name"], lines(part["lines"], tokens)) for part in piece["text"]
    ]
    title = lines(
        piece["lines"], tokens, tokens["layout.thing"], "type.title.size"
    )
    return (
        f'<section class="finding"><h1 class="title" data-part="title" data-one>{title}</h1>'
        f'<div class="label beside">{named(parts, "h2")}{source(piece)}{whose(piece)}</div></section>'
    )


def brand(piece, tokens):
    name = (
        '<h1 class="heading" data-part="name" data-ground="#030306">Monad</h1>'
        if piece["name"]
        else ""
    )
    return f'<img class="work" data-art src="artwork/{piece["art"]}" alt="{piece["alt"]}">{name}'


FORMS = {
    "brand": brand,
    "decision": decision,
    "open": opening,
    "proof": proof,
    "sheet": sheet,
    "words": words,
}


def page(piece):
    tokens = medium(piece["medium"])
    tokens["sheet.head"] = (
        CAP * tokens["type.title.size"] + tokens["space.part"]
    )
    if "canvas" in piece:
        tokens["layout.canvas.width"], tokens["layout.canvas.height"] = piece[
            "canvas"
        ]
    root = (
        'data-theme="dark" data-context="brand"'
        if piece.get("theme") == "brand"
        else 'data-theme="light"'
    )
    title = fill(piece.get("title") or " ".join(piece["lines"]))
    size = f"@page {{ size: {tokens['layout.canvas.width']}px {tokens['layout.canvas.height']}px; margin: 0 }}"
    return (
        "<!doctype html>\n<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->\n<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->\n"
        f'<html lang="en" {root}>\n<head><meta charset="utf-8"><title>{escape(title)}</title>'
        '<link rel="stylesheet" href="tokens/armorer.css"><link rel="stylesheet" href="system.css">'
        f"<style>{css(tokens)} {size}</style></head>\n"
        f'<body class="{piece["medium"]}">\n<main class="piece">{FORMS[piece["form"]](piece, tokens)}</main>\n</body>\n</html>\n'
    )


if __name__ == "__main__":
    pieces = json.loads((HERE / "pieces.json").read_text())
    refused = 0
    for name in sys.argv[1:] or pieces:
        try:
            (HERE / f"{name}.html").write_text(page(pieces[name]))
        except ValueError as wrong:
            refused += 1
            print(f"REFUSED {name}: {wrong}")
    sys.exit(bool(refused))
