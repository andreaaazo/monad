# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Whole canvases from the one reading of the data: python3 pieces.py [cover|sheet|slide]

A canvas gets a result already judged and the ways its words may be said. It places the first way
that its room holds, and writes no word of a result; what it wrote is compared with what it got.
"""

import json
import re
import sys
from collections import Counter
from html import escape, unescape
from pathlib import Path

from measure import barlow_width, bearing, width
from shape import Slot, two
from tokens import CAP, css, medium

HERE = Path(__file__).parent
GIVEN = json.loads((HERE / "given.json").read_text())
KIND = {name: medium(name) for name in ("cover", "sheet", "slide")}
FROM = {
    "cover": ("monad.example/results",),
    "sheet": ("Runs of December 2026", "monad.example/results"),
    "slide": ("Runs of December 2026", "monad.example/results"),
}
UNCLEAR = "Not clear"
ROWS = range(2, 5)


class NoRoom(ValueError):
    """The words are right, and this canvas does not hold them."""


def room(tokens):
    return (
        tokens["layout.canvas.width"]
        - tokens["layout.axis"]
        - tokens["layout.margin"]
    )


def wrap(text, tokens):
    """The rows of a text at the width of its column; the last is never one word."""
    size, wide = tokens["type.body.size"], room(tokens)
    rows = [""]
    for word in text.split(" "):
        longer = f"{rows[-1]} {word}".strip()
        if rows[-1] and width(longer, size) > wide:
            rows.append(word)
        else:
            rows[-1] = longer
    if len(rows) > 1 and " " not in rows[-1] and " " in rows[-2]:
        before, last = rows[-2].rsplit(" ", 1)
        rows[-2:] = [before, f"{last} {rows[-1]}"]
    return held(rows, tokens)


def held(rows, tokens):
    for row in rows:
        wide = width(row, tokens["type.body.size"])
        if wide > room(tokens):
            raise NoRoom(
                f"{row!r} is {wide:.0f} px wide, of {room(tokens):.0f}"
            )
    return rows


def lines(rows):
    return "<br>".join(escape(row, quote=False) for row in rows)


def seen(html):
    """The words of a piece as they are read, without its drawing."""
    bare = re.sub(r"<svg\b.*?</svg>", " ", html, flags=re.DOTALL)
    text = unescape(re.sub(r"<[^>]*>", " ", bare))
    return re.sub(r"\s+", " ", text).strip()


def words_of(d, kind, tried):
    """All that a finding says, in order."""
    proof, label = tried["proof"], tried["label"]
    if kind == "cover":
        return " ".join(
            [tried["claim"], *proof, *(row for part in label for row in part)]
        )
    parts = (
        [part for pair in zip(d["heads"], label) for part in pair]
        if kind == "sheet"
        else label
    )
    return " ".join([tried["claim"], proof, *parts])


def checked(d, html, kind):
    """A piece is refused when its words are not, whole, one of the ways of its reading."""
    text = seen(html.split("<!--end-->")[0])
    if text not in {words_of(d, kind, one) for one in d["tries"][kind]}:
        raise ValueError(
            f"{d['measure']}: the words of this {kind} are not those of its reading"
        )
    return html


def step_of(kind, tried, rows):
    if kind == "cover" and tried["claim"] == UNCLEAR:
        return "type.claim.unclear"
    if len(rows) not in ROWS:
        raise NoRoom(f"a proof of {len(rows)} lines")
    return f"type.claim.{len(rows)}"


def finding(d, kind, tried, tail="", node=True, height=None, tag="h1"):
    tokens = KIND[kind]
    height = (
        height or tokens["layout.canvas.height"] - 2 * tokens["layout.margin"]
    )
    cover, claim = kind == "cover", tried["claim"]
    rows = (held if cover else wrap)(tried["proof"], tokens)
    step = step_of(kind, tried, rows)
    size, tracking = tokens[f"{step}.size"], tokens[f"{step}.tracking"]
    wide = barlow_width(claim, size, tracking)
    apart = cover and claim == UNCLEAR
    place = tokens["layout.thing"] + apart * tokens["layout.gutter"]
    if wide > place:
        raise NoRoom(f"the claim {claim!r} is {wide:.0f} px wide, of {place}")
    label = [(held if cover else wrap)(one, tokens) for one in tried["label"]]
    line, cap = (
        tokens["type.body.line"],
        CAP * tokens["type.body.size"],
    )
    tall = (len(rows) - 1) * line + cap
    for one in label:
        tall += tokens["gap.seen"] + (len(one) - 1) * line + cap
        if kind == "sheet":
            tall += tokens["type.heading.line"]
    for part in re.findall(r"<p\b.*?</p>", tail):
        tall += tokens["gap.seen"] + part.count("<br>") * line + cap
    if tall > height + 1:
        raise NoRoom(f"its words are {tall:.0f} px tall, of {height:.0f}")
    slot = Slot(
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
    try:
        drawn = two(slot, d, tried["zero"], cover)
    except ValueError as why:
        raise NoRoom(str(why)) from why
    marks = (
        '<i class="lead" aria-hidden="true"></i><i class="node" aria-hidden="true"></i>'
        if node and d["holds"]
        else ""
    )
    said = "".join(
        f'<section><h3 class="heading">{head}</h3><p>{lines(one)}</p></section>'
        if kind == "sheet"
        else f'<p class="limits">{lines(one)}</p>'
        for head, one in zip(d["heads"], label)
    )
    return checked(
        d,
        f'<section class="finding" style="height:{height:g}px"><hgroup><{tag} class="claim" style="--claim-size:{size}px;'
        f'--claim-tracking:{tracking:.2f}px;--claim-bearing:{bearing(claim, size):.1f}px"><span>{escape(claim)}</span>{marks}</{tag}> '
        f'<p class="proof">{lines(rows)}</p></hgroup>'
        f'<div class="shape">{drawn}</div><div class="label">{said}<!--end-->{tail}</div></section>',
        kind,
    )


def placed(d, kind, **rest):
    """The first way to say a result that this canvas holds."""
    why = None
    for tried in d["tries"][kind]:
        try:
            return finding(d, kind, tried, **rest)
        except NoRoom as fault:
            why = why or fault
    raise why


def end(kind):
    owner = "" if kind == "cover" else '<span class="owner">Andrea Zorzi</span>'
    return (
        f'<p class="from">{"<br>".join(FROM[kind])}</p>'
        f'<p class="whose"><b class="heading">Monad</b>{owner}</p>'
    )


def page(title, kind, body, theme, extra=""):
    tokens = KIND[kind]
    root = (
        'data-theme="dark" data-context="brand"'
        if theme == "brand"
        else f'data-context="evidence" data-theme="{theme}"'
    )
    size = f"@page {{ size: {tokens['layout.canvas.width']}px {tokens['layout.canvas.height']}px; margin: 0 }}"
    return (
        "<!doctype html>\n<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->\n<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->\n"
        f'<html lang="en" {root}><head><meta charset="utf-8"><title>{escape(title)}</title>'
        '<link rel="stylesheet" href="tokens/armorer.css"><link rel="stylesheet" href="system.css">'
        f'<style>{css(tokens)} {size}{extra}</style></head><body class="{kind}">{body}</body></html>\n'
    )


def sheet(title, results):
    """An A4 page of two results: the node stands on the first that holds, and on no other."""
    tokens = KIND["sheet"]
    head = round(CAP * tokens["type.title.size"]) + tokens["space.part"]
    height = (
        tokens["layout.canvas.height"]
        - 2 * tokens["layout.margin"]
        - head
        - tokens["space.part"] * (len(results) - 1)
    ) / len(results)
    first = next((i for i, d in enumerate(results) if d["holds"]), None)
    return f'<h1 class="title">{escape(title)}</h1>' + "".join(
        placed(
            d,
            "sheet",
            tail=end("sheet") if i == len(results) - 1 else "",
            node=i == first,
            height=height,
            tag="h2",
        )
        for i, d in enumerate(results)
    )


PIECES = {
    "cover-holds": ("cover", "brand", "down"),
    "cover-unclear": ("cover", "brand", "mixed"),
    "sheet-two": ("sheet", "light", "up", "down"),
    "slide-holds": ("slide", "light", "up"),
    "slide-too-little": ("slide", "dark", "short"),
    "slide-unclear": ("slide", "light", "mixed"),
}
TITLE = "Reading is faster, writing slower"


def every(kind):
    """Each real result as a whole canvas; on paper, each beside the next that has a place."""
    real, why, out = [], Counter(), []
    for d in GIVEN["every"]:
        try:
            if kind == "sheet":
                sheet("", [d, d])
            else:
                out.append((placed(d, kind, tail=end(kind)), [d]))
            real.append(d)
        except NoRoom as fault:
            why[re.sub(r"'[^']*'|\d[\d,.]*", "…", str(fault))] += 1
            print(f"{kind}: {d['part']}, {d['measure']}: {fault}")
    if kind == "sheet":
        for d, after in zip(real, [*real[1:], *real[:1]], strict=True):
            out.append((sheet("What was measured", [d, after]), [d, after]))
    print(
        f"{kind}: {len(real)} of {len(GIVEN['every'])} results are whole, {len(out)} pieces; refused: {dict(why)}"
    )
    return out


def on_one(kind, pieces):
    tokens = KIND[kind]
    across = {"cover": 8, "sheet": 7, "slide": 8}[kind]
    scale = {"cover": 0.4, "sheet": 0.6, "slide": 0.3}[kind]
    wide, tall = tokens["layout.canvas.width"], tokens["layout.canvas.height"]
    return page(
        "Every result",
        kind,
        "".join(
            f'<div class="cell"><main class="piece">{one}</main></div>'
            for one, _ in pieces
        ),
        "brand" if kind == "cover" else "light",
        f"html,body{{width:auto;height:auto;overflow:visible}}body{{display:grid;grid-template-columns:repeat({across},max-content);gap:12px;padding:12px;background:#808080}}"
        f".cell{{width:{wide * scale:g}px;height:{tall * scale:g}px;overflow:hidden}}.cell .piece{{zoom:{scale};background:var(--color-surface-page)}}",
    )


if __name__ == "__main__":
    index = {}
    for kind in sys.argv[1:] or KIND:
        for name, (medium_of, theme, *keys) in PIECES.items():
            if medium_of != kind:
                continue
            results = [GIVEN["cases"][key] for key in keys]
            body = (
                sheet(TITLE, results)
                if kind == "sheet"
                else placed(results[0], kind, tail=end(kind))
            )
            title = TITLE if kind == "sheet" else results[0]["measure"]
            (HERE / f"{name}.html").write_text(
                page(title, kind, f'<main class="piece">{body}</main>', theme)
            )
        pieces = every(kind)
        (HERE / f"every-{kind}.html").write_text(on_one(kind, pieces))
        index = [
            [GIVEN["every"].index(d) for d in results] for _, results in pieces
        ]
        (HERE / f"every-{kind}.json").write_text(json.dumps(index))
