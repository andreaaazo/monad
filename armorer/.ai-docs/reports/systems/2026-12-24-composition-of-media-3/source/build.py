# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The pages of the pieces, from their content, the results and the tokens: python3 build.py [piece]...

What the data does not hold is refused: a figure typed by hand, a claim against its verdict or of
another result, a piece that leaves out its statistic, its condition or its limit, a sentence that
nobody has read (read.json).
"""

import json
import re
import sys
from html import escape
from pathlib import Path

from facts import RESULTS, fill
from measure import barlow_width, bearing, width
from phrases import UNCLEAR, write
from read import unread
from results import differences
from rule import interval, passes
from shape import Slot, draw
from statistics import mean
from tokens import css, medium

HERE = Path(__file__).parent
CAP = 0.7
OWNED = ("sheet", "slide")
MEASURED = re.compile(
    r"^\[(?P<of>[\w-]+)\.(difference|percent|points|share\.soil)\]"
)
WORKS = json.loads((HERE / "works.json").read_text())


ALLOWED = {"share": {"dry"}, "total": {"water"}}
"""Another result that a piece may quote beside its own: the same beds, told another way."""


def owned(piece, rows):
    """A figure of a finding is of its own result, or of the garden."""
    own = {piece["of"], "garden", "one", "sure"} | ALLOWED.get(
        piece["of"], set()
    )
    for name in re.findall(r"\[([\w-]+)", " ".join(rows)):
        if name not in own:
            raise ValueError(f"a figure of {name} in a piece of {piece['of']}")


def text(piece, row):
    """What a row says; the words of a real result are written by phrases.py, and hold no name."""
    return row if piece.get("written") else fill(row)


def room_of(tokens):
    return (
        tokens["layout.canvas.width"]
        - tokens["layout.axis"]
        - tokens["layout.margin"]
    )


def lines(piece, rows, tokens, room=None, size="type.body.size"):
    """Rows that stand as written: one wider than its place is refused, never wrapped."""
    room = room or room_of(tokens)
    said = [text(piece, row) for row in rows]
    for row in said:
        wide = (barlow_width if "title" in size else width)(row, tokens[size])
        if wide > room:
            raise ValueError(f"{row!r} is {wide:.0f} px, and has {room:.0f}")
    return "<br>".join(escape(row, quote=False) for row in said)


def holds(key):
    """The verdict, counted again from the runs by the rule of the result."""
    result = RESULTS[key]
    rule = result["rule"]
    if "interval" in rule:
        each = result.get("changes") or differences(
            [group["runs"] for group in result["groups"]],
            bool(result["pairs"] and result["pairs"]["percent"]),
        )
        if result["pairs"] and each != result["pairs"]["differences"]:
            raise ValueError(f"the differences of {key} are not its runs")
        ends = interval(each, mean) if len(each) > 1 else rule["interval"]
        if ends != rule["interval"]:
            raise ValueError(
                f"the interval of {key} is not the one of its runs"
            )
        given = not ends[0] <= 0 <= ends[1]
    else:
        given = passes([group["runs"] for group in result["groups"]], rule)
    if given != result["verdict"]:
        raise ValueError(
            f"{key} is said to hold: {result['verdict']}, and its rule gives {given}"
        )
    return given


def checked(piece):
    """A claim says what its result allows, and is of its result."""
    said = text(piece, piece["claim"])
    if (said == UNCLEAR) == holds(piece["of"]):
        raise ValueError(f"{said!r} against the verdict of {piece['of']}")
    if said != UNCLEAR and not piece.get("written"):
        found = MEASURED.match(piece["claim"])
        if not found:
            raise ValueError(
                f"{said!r} is not a length that the drawing measures"
            )
        owner = "garden" if piece["of"] == "share" else piece["of"]
        if found["of"] != owner:
            raise ValueError(f"{said!r} is of {found['of']}, not of {owner}")
    if not piece.get("written"):
        rows = [
            *piece["proof"],
            piece["title"],
            *sum(piece.get("label", []), []),
        ]
        owned(piece, [*rows, *(part[1] for part in piece.get("parts", []))])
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


def complete(name, piece, page):
    """The statistic, the condition and the limit of each result are among the words of the page."""
    words = re.sub(r"<br>|</p>|</h\d>|</text>", " ", page.split("<body", 1)[1])
    words = " ".join(re.sub(r"<[^>]+>", "", words).split()).lower()
    told = set()
    for one in piece.get("findings", [piece]):
        if "of" not in one:
            continue
        for asked in RESULTS[one["of"]]["says"].get(piece["medium"], ()):
            told.add(asked.lower())
            if asked.lower() not in words:
                raise ValueError(f"{name} does not say {asked!r}")
        told.add(RESULTS[one["of"]]["statistic"])
    if told:
        for other in {"mean", "median"} - told:
            if re.search(rf"\b{other}\b", words):
                raise ValueError(
                    f"{name} says {other!r}, which none of its results is"
                )


def source(piece, tag="from"):
    """Where it comes from; a cover gives the address alone, unless the data is invented."""
    work = WORKS[piece["work"]]
    rows = [work["from"], piece.get("address", work["address"])]
    if piece["form"] == "open":
        rows = rows[:1] if work["invented"] else []
    elif piece["medium"] == "cover" and not work["invented"]:
        rows = rows[1:]
    return (
        f'<p class="{tag}" data-part="from">{"<br>".join(rows)}</p>'
        if rows
        else ""
    )


def whose(piece):
    owner = (
        '<span class="owner">Andrea Zorzi</span>'
        if piece["medium"] in OWNED
        else ""
    )
    return f'<p class="whose" data-part="name"><b class="heading">Monad</b>{owner}</p>'


def limits(piece, tokens):
    return "".join(
        f'<p class="limits" data-part="limits">{lines(piece, group, tokens)}</p>'
        for group in piece.get("label", [])
    )


def named(parts, tag):
    return "".join(
        f'<section data-part="limits"><{tag} class="heading">{name}</{tag}><p>{said}</p></section>'
        for name, said in parts
    )


def step_of(piece):
    """The size of a claim: by the lines of its proof, and one of its own for a cover that is not clear."""
    if piece.get("medium") == "cover" and piece["claim"] == UNCLEAR:
        return "type.claim.unclear"
    return f"type.claim.{len(piece['proof'])}"


def claim(piece, tokens, node, tag="h1"):
    """The number at its corner, the line that leaves its foot for the node, and its proof."""
    said = checked(piece) if "of" in piece else text(piece, piece["claim"])
    if len(piece["proof"]) < 2:
        raise ValueError(f"{said!r} has a proof of one line")
    step = step_of(piece)
    size, tracking = tokens[f"{step}.size"], tokens[f"{step}.tracking"]
    wide = barlow_width(said, size, tracking)
    room = tokens["layout.thing"]
    if said == UNCLEAR and piece.get("medium") == "cover":
        room += tokens["layout.gutter"]
    if "of" in piece and wide > room:
        raise ValueError(f"the claim {said!r} is {wide:.0f} px, and has {room}")
    style = (
        f"--claim-size:{size}px;--claim-tracking:{tracking}px;"
        f"--claim-bearing:{bearing(said, size):.1f}px"
    )
    marks = (
        '<i class="lead" aria-hidden="true"></i><i class="node" aria-hidden="true"></i>'
        if node
        else ""
    )
    title = escape(text(piece, piece["title"]))
    return (
        f'<hgroup><{tag} class="claim" data-part="claim" style="{style}" aria-label="{title}">'
        f"<span>{said}</span>{marks}</{tag}>"
        f'<p class="proof" data-part="proof">{lines(piece, piece["proof"], tokens)}</p></hgroup>'
    )


def slot_of(piece, tokens, height):
    size = tokens[f"{step_of(piece)}.size"]
    apart = piece.get("medium") == "cover" and piece["claim"] == UNCLEAR
    return Slot(
        thing=tokens["layout.thing"],
        height=round(height - CAP * size),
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
        top=round(tokens["gap.seen"] / 2) if apart else 0,
    )


def shape(piece, tokens, height):
    spec = {"of": piece["of"], **piece.get("shape", {})}
    drawn = draw(spec, slot_of(piece, tokens, height))
    return f'<div class="shape" data-part="shape">{drawn}</div>'


def proof(piece, tokens):
    height = tokens["layout.canvas.height"] - 2 * tokens["layout.margin"]
    return (
        f'<section class="finding">{claim(piece, tokens, holds(piece["of"]))}{shape(piece, tokens, height)}'
        f'<div class="label">{limits(piece, tokens)}{source(piece)}{whose(piece)}</div></section>'
    )


def parts_of(piece, tokens):
    return [
        (part["name"], lines(piece, part["lines"], tokens))
        for part in piece["text"]
    ]


def decision(piece, tokens):
    return (
        f'<section class="finding">{claim(piece, tokens, False)}'
        f'<div class="label">{named(parts_of(piece, tokens), "h2")}{source(piece)}{whose(piece)}</div></section>'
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
        f'<h1 class="title" data-part="title">{lines(piece, [piece["title"]], tokens, wide, "type.title.size")}</h1>'
    ]
    for index, finding in enumerate(findings):
        parts = [(name, text(finding, said)) for name, said in finding["parts"]]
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
    title = lines(piece, piece["lines"], tokens, None, "type.title.size")
    return (
        f'<img class="work" data-art src="artwork/{piece["art"]}" alt="Violet lines on black that go dark before the title.">'
        f'<section class="finding"><h1 class="title statement" data-part="title" data-one>{title}</h1>'
        f'<div class="label">{source(piece, "from foot")}{whose(piece)}</div></section>'
    )


def words(piece, tokens):
    title = lines(
        piece, piece["lines"], tokens, tokens["layout.thing"], "type.title.size"
    )
    return (
        f'<section class="finding"><h1 class="title" data-part="title" data-one>{title}</h1>'
        f'<div class="label beside">{named(parts_of(piece, tokens), "h2")}{source(piece)}{whose(piece)}</div></section>'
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


def written(one, medium_of, tokens):
    """A real result takes its words from its data, and the short zero where the long one has no place."""
    room = room_of(tokens)
    out = {**one, "written": True}
    for short in (False, True):
        said = write(RESULTS[one["of"]], medium_of, tokens, room, short)
        spec = {"bare": True} if medium_of == "cover" else {"short": short}
        trial = {**out, **said, "medium": medium_of, "shape": spec}
        try:
            draw(
                {"of": one["of"], **spec},
                slot_of(trial, tokens, one.get("height") or tokens["height"]),
            )
        except ValueError as why:
            if "the zero" not in str(why) or short or medium_of == "cover":
                raise
        else:
            return trial
    raise ValueError("no zero")


def expand(piece, tokens):
    if piece["form"] == "proof" and "claim" not in piece:
        return {**piece, **written(piece, piece["medium"], tokens)}
    if piece["form"] == "sheet" and "claim" not in piece["findings"][0]:
        return {
            **piece,
            "findings": [
                written(one, "sheet", tokens) for one in piece["findings"]
            ],
            "written": True,
        }
    return piece


def page(piece, name="a piece"):
    tokens = medium(piece["medium"])
    tokens["sheet.head"] = (
        round(CAP * tokens["type.title.size"]) + tokens["space.part"]
    )
    if "canvas" in piece:
        tokens["layout.canvas.width"], tokens["layout.canvas.height"] = piece[
            "canvas"
        ]
    height = tokens["layout.canvas.height"] - 2 * tokens["layout.margin"]
    if piece["form"] == "sheet":
        count = len(piece["findings"])
        height = (
            height - tokens["sheet.head"] - tokens["space.part"] * (count - 1)
        ) / count
    tokens["height"] = height
    piece = expand(piece, tokens)
    if not piece.get("written"):
        for said in unread(piece):
            raise ValueError(f"nobody has read {said!r}")
    root = (
        'data-theme="dark" data-context="brand"'
        if piece.get("theme") == "brand"
        else 'data-theme="light"'
    )
    title = text(piece, piece.get("title") or " ".join(piece["lines"]))
    size = f"@page {{ size: {tokens['layout.canvas.width']}px {tokens['layout.canvas.height']}px; margin: 0 }}"
    out = (
        "<!doctype html>\n<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->\n<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->\n"
        f'<html lang="en" {root}>\n<head><meta charset="utf-8"><title>{escape(title)}</title>'
        '<link rel="stylesheet" href="tokens/armorer.css"><link rel="stylesheet" href="system.css">'
        f"<style>{css(tokens)} {size}</style></head>\n"
        f'<body class="{piece["medium"]}">\n<main class="piece">{FORMS[piece["form"]](piece, tokens)}</main>\n</body>\n</html>\n'
    )
    complete(name, piece, out)
    return out


if __name__ == "__main__":
    pieces = json.loads((HERE / "pieces.json").read_text())
    refused = 0
    for name in sys.argv[1:] or pieces:
        try:
            (HERE / f"{name}.html").write_text(page(pieces[name], name))
        except ValueError as wrong:
            refused += 1
            print(f"REFUSED {name}: {wrong}")
    sys.exit(bool(refused))
