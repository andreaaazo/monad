# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The fixes the crit tried, as pages: python3 trials.py, after fixes.diff."""

import copy
import json

import build
import shape
from tokens import css, medium

PIECES = json.loads((build.HERE / "pieces.json").read_text())
WHY = (
    "The controller waits until the soil is",
    "dry, and sandy beds dry in a day.",
)
CHANGE = (
    "A second probe, set deeper, that ends",
    "the days with too dry soil.",
)


def write(name, page):
    (build.HERE / f"{name}.html").write_text(page)


def body(page, inside, main='<main class="piece">'):
    """The page with other parts inside its piece."""
    start, end = page.index('<main class="piece">'), page.index("</main>")
    return page[:start] + main + inside + page[end:]


def style(page, rules):
    return page.replace("</head>", f"<style>{rules}</style></head>")


def joined(piece, reach):
    """A thin line from the end of the claim to the node."""
    return style(
        build.page("", piece),
        '.claim > .node::before { content: ""; position: absolute; '
        "right: calc(var(--mark-node) - 2 * var(--mark-ring)); "
        "top: calc(50% - var(--mark-tie) / 2); height: var(--mark-tie); "
        f"width: {reach}px; background: var(--color-border-structure) }}",
    )


def share():
    piece = copy.deepcopy(PIECES["slide-share"])
    piece["claim"] = "16% too dry"
    piece["proof"] = [
        "of the 60 days with the controller,",
        "9% with the timer: 9.6 and 5.3 days,",
        "means of 12 beds.",
    ]
    return piece


def decision():
    """The decision at the size of a claim with two lines of proof, already signed."""
    groups = "".join(
        f'<section{margin}><h2 class="heading">{name}</h2><p>{build.lines(rows)}</p></section>'
        for name, rows, margin in (
            ("Why", WHY, ' style="margin-top: var(--group)"'),
            ("What would change it", CHANGE, ""),
        )
    )
    return body(
        build.page("", PIECES["slide-decision"]),
        '<section class="finding"><hgroup data-one><h1 class="claim" style="'
        '--claim-size: 117px; --claim-tracking: -1.17px; --claim-bearing: 3px">'
        '<span>The timer stays</span></h1><p class="proof">where the soil dries fast.</p>'
        f'</hgroup><div class="label">{groups}{build.whose(True)}</div></section>',
    )


def fades(name, size, at, full, end):
    """The lines of an opening die out before its title: a stand-in for a new field."""
    mask = f"linear-gradient(to right, #000 {full}%, transparent {end}%)"
    return style(
        build.page("", PIECES[name]),
        f".art {{ width: 100% !important; background-size: {size} !important; "
        f"background-position: {at} 0 !important; mask-image: {mask} }}",
    )


def whole(name, width, height, under):
    """The title of an opening in the quiet corner of a work shown whole."""
    piece = PIECES[name]
    return body(
        build.page("", piece),
        '<img src="artwork/wallpaper-monogram.png" alt="" style="position: absolute; '
        f'left: 0; top: 0; width: {width}px; height: {height}px; object-fit: cover">'
        '<section class="finding"><h1 class="title statement" style="position: relative; white-space: nowrap">'
        f"{build.lines(piece['lines'])}</h1>"
        f'<div style="position: absolute; top: {under}px">{build.whose(piece.get("owner"))}</div></section>',
    )


def titled():
    """The A4 page with its title over the first finding, 46 px taken from the findings."""
    kept = build.medium

    def lower(name):
        tokens = kept(name)
        tokens["layout.canvas.height"] -= 46
        return tokens

    build.medium = lower
    page = build.page("", PIECES["sheet-garden"])
    build.medium = kept
    start, end = page.index('<main class="piece">'), page.index("</main>")
    return body(
        page,
        page[start + len('<main class="piece">') : end],
        '<p class="heading" style="position: absolute; left: 50px; top: 50px; '
        'z-index: 1; text-box: trim-both cap alphabetic">A garden watered by what its '
        'soil measures, against a timer</p><main class="piece" style="top: 46px">',
    )


def rival(name, wide=1270, tall=540):
    """The step in the drawing, with its limits, source and name at the right of it."""
    piece, tokens = PIECES[name], medium("slide")
    text = tokens["type.data.size"]
    slot = shape.Slot(
        thing=wide, height=tall, gutter=0, group=0, text=text, tie=2, run=9
    )
    kind = piece["shape"]["of"]
    field = shape.FIELDS[kind]
    groups = [
        shape.Group(
            tuple(bed[who][field[0]] for bed in shape.BEDS),
            shape.DATA[kind][who],
            (
                title,
                f"{shape.nearest(shape.DATA[kind][who] + 1e-9, field[2])} {field[1]}",
            ),
        )
        for who, title in (("timer", "Timer"), ("soil", "Controller"))
    ]
    half = (wide - 96) / 2
    scale = 440 / max(run for group in groups for run in group.runs)
    turn = half + 48
    first, second = (tall - round(group.level * scale) for group in groups)
    drawing = "".join(
        (
            shape.rect("level", 0, tall - 2, wide, 2),
            shape.rect("run", 0, first, turn, 3),
            shape.rect(
                "run", turn - 1, min(first, second), 3, abs(first - second) + 3
            ),
            shape.rect("run", turn, second, wide - turn, 3),
            shape.draw_runs(groups[0], 0, half, slot, scale),
            shape.draw_runs(groups[1], half + 96, half, slot, scale),
            shape.beside(groups[0], None, 0, half, slot, scale),
            shape.beside(groups[1], None, half + 96, half, slot, scale),
            shape.words(
                (piece["shape"]["zero"],),
                wide,
                tall - (shape.LIFT + shape.CAP) * text,
                text,
                "end",
            ),
            f'<circle cx="{turn + 0.5}" cy="{second + 1}" r="15" class="dot"/>',
        )
    )
    beside = 84 + wide + 36
    rules = (
        ".claim, .proof, .shape { grid-area: auto } .shape { position: absolute; left: 84px; top: 456px } .shape svg { position: static } "
        ".dot { fill: var(--color-mark-node); stroke: var(--color-text-primary); stroke-width: 3 } "
        ".claim { position: absolute; right: 796px; top: 84px } "
        ".proof { position: absolute; left: 1152px; top: 84px; white-space: nowrap } "
        f".limits, .from {{ position: absolute; left: {beside}px; width: {1836 - beside}px; top: 440px }} "
        f".from {{ top: 720px }} .whose {{ position: absolute; left: {beside}px; bottom: 84px }}"
    )
    limits, source = piece["label"]
    return style(
        body(
            build.page("", piece),
            '<h1 class="claim" style="--claim-size: 277px; --claim-tracking: -5.54px; '
            f'--claim-bearing: 0px"><span>{piece["claim"]}</span></h1>'
            f'<p class="proof">{build.lines(piece["proof"])}</p>'
            f'<div class="shape"><svg width="{wide}" height="{tall}">{drawing}</svg></div>'
            f'<p class="limits">{" ".join(limits)}</p><p class="from">{" ".join(source)}</p>'
            f"{build.whose(True)}",
        ),
        rules + css(tokens),
    )


if __name__ == "__main__":
    write("slide-joined-share", joined(share(), 158))
    write("slide-joined-water", joined(PIECES["slide-water"], 100))
    write("slide-joined-dry", joined(PIECES["slide-dry"], 125))
    write("cover-joined-result", joined(PIECES["cover-result"], 80))
    write("cover-joined-worse", joined(PIECES["cover-worse"], 160))
    write("slide-raised-decision", decision())
    write(
        "slide-fading-open", fades("slide-open", "1920px 1080px", "0", 34, 60)
    )
    write(
        "cover-fading-open",
        fades("cover-open", "1200px 675px", "-130px", 12, 35),
    )
    write("slide-whole-open", whole("slide-open", 1920, 1080, 348))
    write("cover-whole-open", whole("cover-open", 1200, 630, 500))
    write("sheet-titled", titled())
    write("slide-rival-water", rival("slide-water"))
    write("slide-rival-dry", rival("slide-dry"))
