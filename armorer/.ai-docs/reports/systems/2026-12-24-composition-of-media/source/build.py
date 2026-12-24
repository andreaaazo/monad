# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The pages of the pieces, from their content and the tokens: python3 build.py [--reference]"""

import json
import sys
from html import escape
from pathlib import Path

from measure import bearing
from shape import Slot, draw
from tokens import css, medium

HERE = Path(__file__).parent
CAP = 0.7
RUN = {"cover": 8, "sheet": 4, "slide": 9}


def lines(rows):
    return "<br>".join(escape(row, quote=False) for row in rows)


def whose(owner):
    second = '<p class="owner">Andrea Zorzi</p>' if owner else ""
    return f'<div class="whose" data-part="name"><p class="heading">Monad</p>{second}</div>'


def label(piece):
    groups = piece.get("label", [])
    out = [
        f'<p class="{"from" if index == len(groups) - 1 else "limits"}" data-part="group">{lines(group)}</p>'
        for index, group in enumerate(groups)
    ]
    return "".join(out) + whose(piece.get("owner"))


def claim(piece, tokens, height, tag="h1"):
    step = f"type.claim.{len(piece['proof'])}"
    size = tokens[f"{step}.size"]
    line = tokens["type.proof.line"]
    text = tokens["type.data.size"]
    slot = Slot(
        thing=tokens["layout.thing"],
        height=round(height - CAP * size),
        gutter=tokens["layout.gutter"],
        group=tokens["blank.next"] + line - 0.7273 * text,
        text=text,
        tie=tokens["mark.tie"],
        run=RUN[piece.get("medium", "sheet")],
    )
    node = (
        '<span class="node" aria-hidden="true"></span>'
        if piece["holds"] and tag == "h1"
        else ""
    )
    style = f"--claim-size:{size}px;--claim-tracking:{tokens[f'{step}.tracking']}px;--claim-bearing:{bearing(piece['claim'], size):.1f}px"
    return (
        f'<hgroup{" data-one" if tag == "h1" else ""}><{tag} class="claim" data-part="claim" style="{style}" aria-label="{escape(piece["title"])}">'
        f"<span>{piece['claim']}</span>{node}</{tag}>"
        f'<p class="proof" data-part="proof">{lines(piece["proof"])}</p></hgroup>'
        f'<div class="shape" data-part="shape">{draw(piece["shape"], slot, piece["holds"])}</div>'
    )


def proof(piece, tokens):
    height = tokens["layout.canvas.height"] - 2 * tokens["layout.margin"]
    return f'<section class="finding">{claim(piece, tokens, height)}<div class="label">{label(piece)}</div></section>'


def sheet(piece, tokens):
    between = tokens["blank.four"]
    height = tokens["layout.canvas.height"] - 2 * tokens["layout.margin"]
    each = (height - between * (len(piece["findings"]) - 1)) / len(
        piece["findings"]
    )
    out = []
    for index, finding in enumerate(piece["findings"]):
        last = index == len(piece["findings"]) - 1
        parts = "".join(
            f'<section data-part="group"><h2 class="heading">{name}</h2><p>{text}</p></section>'
            for name, text in finding["parts"]
        )
        groups = "".join(
            f'<p class="from" data-part="group">{lines(group)}</p>'
            for group in finding.get("label", [])
        )
        end = whose(piece["owner"]) if last else ""
        tag = "h2" if index else "h1"
        out.append(
            f'<section class="finding" style="height:{each:g}px">{claim(finding, tokens, each, tag)}'
            f'<div class="label">{parts}{groups}{end}</div></section>'
        )
    return "".join(out)


def opening(piece, tokens):
    art = piece["art"]
    style = f"background-image:url(artwork/{art['file']});background-size:{art['size']};background-position:{art['at']}"
    return (
        f'<div class="art" data-art role="img" aria-label="Violet lines on black that gather into lit crests." style="{style}"></div>'
        f'<section class="finding"><h1 class="title proof" data-part="title" data-one>{lines(piece["lines"])}</h1>'
        f'<div class="label">{whose(piece.get("owner"))}</div></section>'
    )


def words(piece, tokens):
    groups = "".join(
        f'<section data-part="group"><h2 class="heading">{part["name"]}</h2><p>{lines(part["lines"])}</p></section>'
        for part in piece["text"]
    )
    return (
        f'<section class="finding"><h1 class="title statement" data-part="title" data-one>{lines(piece["lines"])}</h1>'
        f'<div class="label beside">{groups}{whose(piece.get("owner"))}</div></section>'
    )


def brand(piece, tokens):
    art = piece["art"]
    name = (
        '<h1 class="heading" data-part="name" data-ground="#030306">Monad</h1>'
        if piece["name"]
        else ""
    )
    return f'<img class="work" data-art src="artwork/{art["file"]}" alt="{art["alt"]}">{name}'


FORMS = {
    "brand": brand,
    "open": opening,
    "proof": proof,
    "sheet": sheet,
    "words": words,
}


def page(name, piece):
    tokens = medium(piece["medium"])
    if "canvas" in piece:
        tokens["layout.canvas.width"], tokens["layout.canvas.height"] = piece[
            "canvas"
        ]
    root = (
        'data-theme="dark" data-context="brand"'
        if piece.get("theme") == "brand"
        else 'data-theme="light"'
    )
    size = f"@page {{ size: {tokens['layout.canvas.width']}px {tokens['layout.canvas.height']}px; margin: 0 }}"
    return (
        "<!doctype html>\n<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->\n<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->\n"
        f'<html lang="en" {root}>\n<head><meta charset="utf-8"><title>{escape(piece["title"])}</title>'
        '<link rel="stylesheet" href="tokens/armorer.css"><link rel="stylesheet" href="system.css">'
        f"<style>{css(tokens)} {size}</style></head>\n"
        f'<body class="{piece["medium"]}">\n<main class="piece">{FORMS[piece["form"]](piece, tokens)}</main>\n</body>\n</html>\n'
    )


if __name__ == "__main__":
    pieces = json.loads((HERE / "pieces.json").read_text())
    for name in sys.argv[1:] or pieces:
        (HERE / f"{name}.html").write_text(page(name, pieces[name]))
