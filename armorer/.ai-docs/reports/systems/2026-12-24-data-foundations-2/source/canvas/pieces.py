# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Whole canvases from the one reading of the data: python3 pieces.py

A canvas gets a result already judged. It draws it, and says every word the result needs, or it is refused.
"""

import json
import re
from collections import Counter
from html import escape
from pathlib import Path

from measure import barlow_width, bearing, width
from shape import Slot, two
from tokens import css, medium

HERE = Path(__file__).parent
GIVEN = json.loads((HERE / "given.json").read_text())
CAP = 0.7
SMALL = 112
KIND = {name: medium(name) for name in ("cover", "sheet", "slide")}
FROM = {
    "cover": ("monad.example/results",),
    "sheet": ("Runs of December 2026", "monad.example/results"),
    "slide": ("Runs of December 2026", "monad.example/results"),
}


def room(tokens):
    return (
        tokens["layout.canvas.width"]
        - tokens["layout.axis"]
        - tokens["layout.margin"]
    )


def wrap(text, tokens):
    """The rows of a text at the width of its column."""
    size, wide = tokens["type.body.size"], room(tokens)
    rows, row = [], ""
    for word in text.split(" "):
        longer = f"{row} {word}".strip()
        if row and width(longer, size) > wide:
            rows.append(row)
            row = word
        else:
            row = longer
        if width(row, size) > wide:
            raise ValueError(f"{row!r} is wider than its column")
    return [*rows, row]


def filled(text, d):
    first, second = d["groups"]
    values = {
        "a": first["said"],
        "a1": first["name"].split(" ")[0],
        "b": second["said"],
        "from": first["value"],
        "n": str(len(first["runs"])),
        "statistic": d["statistic"],
        "to": second["value"],
        "unit": d["unit"],
        "word": d["word"],
    }
    if re.search(r"\d", re.sub(r"\{\w+\}", "", text)):
        raise ValueError(f"{text!r} holds a figure typed by hand")
    return text.format(**values)


def plain(html):
    text = re.sub(r"<[^>]*>", " ", html).replace("&amp;", "&")
    return re.sub(r"\s+", " ", text.replace("\u00a0", " ")).lower()


def lacking(d, html, kind):
    """What the words of a piece leave out of what its result needs; a cover may spare some."""
    text = plain(html)
    return [
        need["say"]
        for need in d["needs"]
        if need.get("must")
        and (need.get("spare") != kind or kind == "all")
        and not any(
            plain(said).strip() in text
            for said in (need["say"], need.get("or"))
            if said
        )
    ]


def claim_of(d, tokens, kind, rows):
    """The words of a claim and their size: that of its proof, or the largest under it that fits."""
    if not d["claim"]:
        raise ValueError("a result with one run claims nothing")
    if d["claim"] == "Not clear":
        if kind == "cover":
            return d["claim"], SMALL
        words = d["claim"]
    else:
        words = d["claim"][1:]
        if kind == "cover":
            words = words.split(" ")[0]
    for step in range(min(rows, 4), 1, -1):
        size = tokens[f"type.claim.{step}.size"]
        if barlow_width(words, size) <= tokens["layout.thing"]:
            return words, size
    wide = barlow_width(words, tokens["type.claim.2.size"])
    raise ValueError(f"the claim {words!r} is {wide:.0f} px wide")


def drawn(d, tokens, kind, size, height):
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
    )
    result = {
        "better": d["better"],
        "digits": d["digits"],
        "groups": [
            {
                "names": (g["name"],),
                "runs": g["runs"],
                "short": g["name"].split(" ")[0],
            }
            for g in d["groups"]
        ],
        "statistic": d["statistic"],
        "unit": d["unit"],
        "verdict": d["why"] == "holds",
    }
    bare = {"bare": True} if kind == "cover" else {}
    try:
        return two(bare, slot, result)
    except ValueError as why:
        if bare or "the zero" not in str(why):
            raise
        return two({"short": True}, slot, result)


def finding(d, kind, proof, label, tail="", node=True, height=None, tag="h1"):
    tokens = KIND[kind]
    height = (
        height or tokens["layout.canvas.height"] - 2 * tokens["layout.margin"]
    )
    rows = proof if isinstance(proof, list) else wrap(filled(proof, d), tokens)
    rows = [filled(row, d) for row in rows] if isinstance(proof, list) else rows
    for row in rows:
        if width(row, tokens["type.body.size"]) > room(tokens):
            raise ValueError(f"{row!r} is wider than its column")
    words, size = claim_of(d, tokens, kind, len(rows))
    step = f"type.claim.{min(len(rows), 4)}"
    tracking = tokens[f"{step}.tracking"] * size / tokens[f"{step}.size"]
    marks = (
        '<i class="lead" aria-hidden="true"></i><i class="node" aria-hidden="true"></i>'
        if node and d["why"] == "holds"
        else ""
    )
    said = [
        f'<p class="limits">{"<br>".join(wrap(filled(one, d), tokens))}</p>'
        for one in label
    ]
    tall = (len(rows) - 1) * tokens["type.body.line"] + 0.7273 * tokens[
        "type.body.size"
    ]
    for one in (*said, tail):
        for part in re.findall(r"<p\b.*?</p>|<section\b.*?</section>", one):
            count = part.count("<br>") + 1
            tall += tokens["gap.seen"] + (count - 1) * tokens["type.body.line"]
            tall += 0.7273 * tokens["type.body.size"]
    if tall > height + 1:
        raise ValueError(f"its words are {tall:.0f} px tall, of {height:.0f}")
    return (
        f'<section class="finding" style="height:{height:g}px"><hgroup><{tag} class="claim" style="--claim-size:{size}px;'
        f'--claim-tracking:{tracking:.2f}px;--claim-bearing:{bearing(words, size):.1f}px"><span>{words}</span>{marks}</{tag}> '
        f'<p class="proof">{"<br>".join(escape(row, quote=False) for row in rows)}</p></hgroup>'
        f'<div class="shape">{drawn(d, tokens, kind, size, height)}</div><div class="label">{"".join(said)}{tail}</div></section>'
    )


def end(kind):
    owner = "" if kind == "cover" else '<span class="owner">Andrea Zorzi</span>'
    return (
        f'<p class="from">{"<br>".join(FROM[kind])}</p>'
        f'<p class="whose"><b class="heading">Monad</b>{owner}</p>'
    )


def page(title, kind, body, theme):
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
        f'<style>{css(tokens)} {size}</style></head><body class="{kind}"><main class="piece">{body}</main></body></html>\n'
    )


def checked(d, html, kind):
    left = lacking(d, html, kind)
    if left:
        raise ValueError(f"it leaves out {', '.join(left)}")
    return html


HOW = "Each line is a run, from the lowest; each value is the {statistic} of {n} runs."
PIECES = {
    "cover-holds": (
        "down",
        "cover",
        "brand",
        ["{word} {unit} in writing:", "{b} {to}, {a1} {from}"],
        ["Simulated disk, {statistic} of {n} runs"],
    ),
    "cover-unclear": (
        "mixed",
        "cover",
        "brand",
        ["in {unit} written:", "{b} {to}, {a1} {from}"],
        ["Simulated disk, {statistic} of {n} runs"],
    ),
    "slide-holds": (
        "up",
        "slide",
        "light",
        "{word} to read a large file: {to} with {b}, {from} with {a}. No run of one passes a run of the other.",
        [HOW, "On a processor without AES, with a simulated disk."],
    ),
    "slide-unclear": (
        "mixed",
        "slide",
        "light",
        "if a large file is written faster: {to} {unit} with {b}, {from} with {a}. The runs of one mix with those of the other.",
        [HOW, "With a simulated disk."],
    ),
    "slide-too-little": (
        "short",
        "slide",
        "dark",
        "if small reads wait less: {to} {unit} with {b}, {from} with {a}. That is under the tenth that the rule asks.",
        [HOW, "On a SATA SSD, with a simulated disk."],
    ),
}


def sheet():
    """An A4 page with two results: the node stands on the first that holds, and on no other."""
    tokens = KIND["sheet"]
    head = CAP * tokens["type.title.size"] + tokens["space.part"]
    height = (
        tokens["layout.canvas.height"]
        - 2 * tokens["layout.margin"]
        - head
        - tokens["space.part"]
    ) / 2

    def part(name, text, d):
        rows = "<br>".join(wrap(filled(text, d), tokens))
        return (
            f'<section><h3 class="heading">{name}</h3><p>{rows}</p></section>'
        )

    up, down = GIVEN["cases"]["up"], GIVEN["cases"]["down"]
    findings = [
        checked(
            up,
            finding(
                up,
                "sheet",
                "{word} to read a large file: {to} with {b}, {from} with {a}.",
                [],
                part(
                    "How it was measured",
                    HOW + " On a processor without AES, with a simulated disk.",
                    up,
                )
                + part(
                    "How sure it is",
                    "No run of one passes a run of the other, and the two are apart by more than the tenth that the rule asks.",
                    up,
                ),
                True,
                height,
                "h2",
            ),
            "sheet",
        ),
        checked(
            down,
            finding(
                down,
                "sheet",
                "{word} to write the programs: {to} {unit} with {b}, {from} with {a}.",
                [],
                part("How far it holds", HOW + " With a simulated disk.", down)
                + end("sheet"),
                False,
                height,
                "h2",
            ),
            "sheet",
        ),
    ]
    title = "Reading is faster, writing slower"
    return f'<h1 class="title">{title}</h1>{"".join(findings)}'


def first_that_fits(d, tries):
    """The words of a cover that say the most in the room there is."""
    for proof, label in tries:
        try:
            return finding(d, "cover", proof, label, end("cover"))
        except ValueError as fault:
            last = fault
            if not re.search(r"wider than its column|px tall", str(fault)):
                raise
    raise last


def every(kind):
    """Each real result of two things as a whole canvas, with words made by one pattern."""
    cells, why, spared = [], Counter(), Counter()
    for d in GIVEN["every"]:
        limits = ", ".join(
            c["short" if kind == "cover" else "long"] for c in d["conditions"]
        )
        unclear = d["why"] != "holds"
        try:
            if kind == "cover":
                start = (
                    "in {unit}:"
                    if unclear
                    else (
                        "{word}, in {unit}:"
                        if "%" in d["claim"]
                        else "{unit} {word}:"
                    )
                )
                limits = f"{limits[0].upper()}{limits[1:]}"
                body = first_that_fits(
                    d,
                    [
                        (proof, [f"{limits}{more}"])
                        for more in (
                            ", {statistic} of {n} runs",
                            ", {statistic} of {n}",
                            ", of {n}",
                            "",
                        )
                        for proof in (
                            [start, "{b} {to}, {a1} {from}"],
                            [start, "{b} {to},", "{a1} {from}"],
                        )
                    ],
                )
                spared["; ".join(lacking(d, body, "all")) or "nothing"] += 1
            else:
                what = d["measure"].replace("{", "")
                lead = "" if unclear else "{word}. "
                proof = wrap(
                    filled(lead, d)
                    + f"{what}: "
                    + filled("{to} {unit} with {b}, {from} with {a}.", d),
                    KIND[kind],
                )
                body = rows_only(
                    d, kind, proof, [HOW, f"{limits[0].upper()}{limits[1:]}."]
                )
            checked(d, body, kind)
        except ValueError as fault:
            text = re.sub(r"'[^']*'|\d[\d,.]*", "…", str(fault))
            why[text] += 1
            print(f"{kind}: {d['part']}, {d['measure']}: {fault}")
        else:
            cells.append(body)
    print(
        kind,
        "whole pieces:",
        len(cells),
        "refused:",
        dict(why),
        *(["left out:", dict(spared)] if spared else []),
    )
    return cells


def rows_only(d, kind, proof, label):
    """A proof whose rows hold figures of the measure's own name stands as written."""
    keep, globals()["filled"] = (
        globals()["filled"],
        lambda text, d: text.format(**{}) if "{" not in text else keep(text, d),
    )
    try:
        return finding(d, kind, proof, label, end(kind))
    finally:
        globals()["filled"] = keep


if __name__ == "__main__":
    for name, (key, kind, theme, proof, label) in PIECES.items():
        d = GIVEN["cases"][key]
        body = checked(d, finding(d, kind, proof, label, end(kind)), kind)
        (HERE / f"{name}.html").write_text(
            page(d["measure"], kind, body, theme)
        )
    (HERE / "sheet-two.html").write_text(
        page("Two results of a disk", "sheet", sheet(), "light")
    )
    for kind in KIND:
        tokens = KIND[kind]
        cells = every(kind)
        wide, tall = (
            tokens["layout.canvas.width"],
            tokens["layout.canvas.height"],
        )
        across = {"cover": 8, "sheet": 7, "slide": 8}[kind]
        scale = {"cover": 0.4, "sheet": 0.6, "slide": 0.3}[kind]
        body = "".join(
            f'<div class="cell"><main class="piece">{cell}</main></div>'
            for cell in cells
        )
        text = page(
            "Every result", kind, "", "brand" if kind == "cover" else "light"
        ).replace('<main class="piece"></main>', body)
        (HERE / f"every-{kind}.html").write_text(
            text.replace(
                "</head>",
                f"<style>html,body{{width:auto;height:auto;overflow:visible}}body{{display:grid;grid-template-columns:repeat({across},max-content);gap:12px;padding:12px;background:#808080}}"
                f".cell{{width:{wide * scale}px;height:{tall * scale}px;overflow:hidden}}.cell .piece{{zoom:{scale};background:var(--color-surface-page)}}</style></head>",
            )
        )
