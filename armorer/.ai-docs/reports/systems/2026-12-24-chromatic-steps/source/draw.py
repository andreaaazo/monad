# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Writes the pages of the trial: the families, Delete in its confirmation, the states and a chart."""

import json, pathlib

T = pathlib.Path(__file__).parent
OUT = T / "space/out"
F = json.load(open(T / "rule/families.json"))
SIGNS = json.load(open(T / "signs/versions.json"))["now"]
ICE = json.load(open(T / "cases.json"))["ice"]
hx = lambda n: F[n]["hex"]
LINKS = "".join(
    f'<link rel="stylesheet" href="{c}.css">'
    for c in ("fonts", "colour", "roles", "space", "page")
)


def page(name, title, body, css=""):
    (OUT / f"{name}.html").write_text(
        "<!doctype html>\n"
        '<html lang="en" data-theme="light" data-context="product"><head><meta charset="utf-8">'
        f'<title>{title}</title>{LINKS}<style>{css}</style></head><body><div class="page">{body}</div></body></html>\n'
    )


def sign(s):
    return f'<svg class="sign" width="16" height="16" fill="none" viewBox="0 0 16 16" aria-hidden="true">{SIGNS[s]}</svg>'


def steps(theme, values):
    where = ":root" if theme == "light" else ':root[data-theme="dark"]'
    return where + "{" + "".join(f"--{k}:{v};" for k, v in values.items()) + "}"


# Delete in its confirmation. The lines are those of ADR 0092, in the ink of the words.
DELETE = """
.ask{width:512px;margin:24px;padding:28px;background:var(--color-surface-raised);display:grid;row-gap:14px}
.ask p{margin:0}.ask .acts{width:max-content;gap:14px}
.btn.gone:enabled{border-color:var(--gone);background:var(--gone);color:var(--color-text-inverse)}
.btn.gone:enabled:hover{border-color:var(--gone-hover);background:var(--gone-hover);outline:var(--edge-active) solid var(--color-text-inverse);outline-offset:calc(-1*(var(--edge-active) + var(--edge-gap)))}
.btn.gone:enabled:active{padding:0 calc(var(--space-within) - var(--edge-active));border:var(--edge-active) solid var(--gone-pressed);background:var(--gone-pressed);outline:var(--pressed) double var(--color-text-inverse);outline-offset:calc(-1*(var(--pressed) + var(--edge-gap)))}
.btn.gone:enabled:focus-visible{outline:var(--edge-active) solid var(--color-focus-ring);outline-offset:var(--edge-gap)}
.btn.gone:enabled:focus-visible:is(:hover,:active){box-shadow:inset 0 0 0 var(--edge-gap) var(--now),inset 0 0 0 calc(var(--edge-gap) + var(--edge-active)) var(--color-text-inverse)}
.btn.gone:enabled:focus-visible:hover{--now:var(--gone-hover)}
.btn.gone:enabled:focus-visible:active{--now:var(--gone-pressed);box-shadow:inset 0 0 0 2px var(--color-text-inverse),inset 0 0 0 4px var(--now),inset 0 0 0 6px var(--color-text-inverse)}
@media (forced-colors:active){
.btn.gone:enabled{forced-color-adjust:none;border-color:CanvasText;background:CanvasText;color:Canvas;--color-text-inverse:HighlightText;--color-focus-ring:CanvasText}
.btn.gone:enabled:is(:hover,:active){--gone-hover:Highlight;--gone-pressed:Highlight;background:Highlight;border-color:Highlight;color:HighlightText}
}
"""
ASK = (
    '<section class="ask" id="ask"><h2 class="heading">Delete 23 results?</h2><p>They cannot be brought back.</p>'
    '<p class="acts" id="acts"><button class="btn gone" id="gone" type="button">Delete 23 results</button>'
    '<button class="btn" id="keep" type="button">Keep them</button></p></section>'
)
ONE = ":root{--gone:var(--color-action-destructive-pressed);--gone-hover:var(--gone);--gone-pressed:var(--gone)}"
FILLS = steps(
    "light",
    {
        "gone": hx("27.42"),
        "gone-hover": hx("27.47"),
        "gone-pressed": hx("27.56"),
    },
) + steps(
    "dark",
    {
        "gone": hx("27.84"),
        "gone-hover": hx("27.88"),
        "gone-pressed": hx("27.92"),
    },
)
PLAIN = ".btn.gone:enabled:is(:hover,:active){outline:none!important;box-shadow:none!important}"
page("delete-lines", "Delete, one red and the lines", ASK, DELETE + ONE)
page("delete-reds", "Delete, three reds and the lines", ASK, DELETE + FILLS)
page(
    "delete-fault",
    "Delete, one red and no line",
    ASK,
    DELETE + ONE + PLAIN,
)

# The states: the same words in the same places, with and without a tint behind them.
USE = """
.use{padding:28px;display:grid;row-gap:28px;width:644px;min-height:560px;align-content:start}
.use>section{display:grid;row-gap:14px}.use p{margin:0}.sign{flex:none;width:1em;height:1em}
.say{display:flex;gap:.45em;align-items:center;font:var(--label);color:var(--ink)}
.note{padding:14px;margin-inline:-14px;display:grid;row-gap:14px}
.note.bad{--ink:var(--color-state-error)}.note.warn{--ink:var(--color-state-warning)}.note.ok{--ink:var(--color-state-success)}
"""
STATES = f"""<div class="use"><section><h2 class="heading">Network</h2><p>Names, clocks and transfers, by cable and by Wi-Fi</p>
<div class="note ok"><p class="say">{sign("success")}Saved on 24 December 2026 at 10:42.</p></div></section>
<section><h2 class="heading">Memory</h2><div class="note bad"><p class="say">{sign("error")}Not loaded: the file of this run was not found.</p>
<p class="acts"><button class="btn" type="button">Try again</button></p></div></section>
<section><h2 class="heading">Disks</h2><div class="note warn"><p class="say">{sign("warning")}Measured before the last change of the disks.</p></div></section></div>"""


def tint(ground, words):
    return "".join(
        f".note.{k}{{background:{hx(h + '.' + ground)};--ink:{hx(h + '.' + w)}}}"
        for (k, h), w in zip(
            (("bad", "27"), ("warn", "80"), ("ok", "150")), words
        )
    )


page("use-now", "States, today", STATES, USE)
page(
    "use-more-light",
    "States, on a tint",
    STATES,
    USE + tint("92", ("42", "38", "45")),
)
page(
    "use-more-dark",
    "States, on a tint",
    STATES,
    USE + tint("30", ("92", "84", "84")),
)

# A chart of four series, each with its name at its end: the sea ice of the data foundations.
HUES = {
    "light": ("274.56", "27.56", "150.38", "80.65"),
    "dark": ("274.72", "27.84", "150.92", "80.74"),
}
W, H, X, Y = 700, 440, 52, 60
LAST = max(len(s["runs"]) for s in ICE["series"]) - 1
x = lambda i: X + i / LAST * 490
y = lambda v: Y + 340 - v / 17 * 340


def chart():
    out = "".join(
        f'<line x1="{X}" x2="{X + 490}" y1="{round(y(v)) + 0.5}" y2="{round(y(v)) + 0.5}" stroke="var(--color-border-structure)"/>'
        f'<text class="n" x="{X - 10}" y="{y(v) + 6}" text-anchor="end">{v}</text>'
        for v in (0, 4, 8, 12, 16)
    )
    marks = (
        lambda a, b: f'<circle cx="{a}" cy="{b}" r="4.5"/>',
        lambda a, b: (
            f'<rect x="{a - 4.5}" y="{b - 4.5}" width="9" height="9"/>'
        ),
        lambda a, b: (
            f'<path d="M{a} {b - 5.5}L{a + 5.5} {b + 4.5}L{a - 5.5} {b + 4.5}z"/>'
        ),
        lambda a, b: (
            f'<path d="M{a} {b - 6}L{a + 6} {b}L{a} {b + 6}L{a - 6} {b}z"/>'
        ),
    )
    ends = {}
    for s in sorted(ICE["series"], key=lambda s: -s["runs"][0]):
        last = [v for v in s["runs"] if v is not None][-1]
        ends[s["name"]] = max(y(last), max(ends.values(), default=0) + 24)
    for i, s in enumerate(ICE["series"]):
        ink = f"var(--color-data-series-{i + 1})"
        dots = [
            (round(x(j), 1), round(y(v), 1))
            for j, v in enumerate(s["runs"])
            if v is not None
        ]
        out += f'<polyline fill="none" stroke="{ink}" stroke-width="2" points="{" ".join(f"{a},{b}" for a, b in dots)}"/>'
        out += f'<g fill="{ink}" stroke="var(--color-surface-page)" stroke-width="2" paint-order="stroke">{"".join(marks[i](*p) for p in dots[3::11])}</g>'
        out += f'<text class="w" x="{x(LAST) + 10}" y="{ends[s["name"]] + 6}">{s["name"]}</text>'
    return f'<div class="ice" id="ice"><svg width="{W}" height="{H}"><text class="w" x="0" y="24">Sea ice of the Arctic, million km², 1979 to 2026</text>{out}</svg></div>'


def series(theme):
    return "".join(
        f"--color-data-series-{i + 1}:{hx(n)};"
        for i, n in enumerate(HUES[theme])
    )


SVG = ".ice{padding:16px;width:700px}svg text{font:var(--label);fill:var(--color-text-primary)}svg .n{fill:var(--color-text-secondary)}"
page("ice-now", "Four series, today", chart(), SVG)
for theme in HUES:
    page(
        f"ice-hues-{theme}",
        "Four series, in hues",
        chart(),
        SVG + f':root[data-theme="{theme}"]{{{series(theme)}}}',
    )

# The families, each step at its lightness, with the brand colours.
BRAND = {
    "274": ("62", "#7883B2", "Flux Blue"),
    "299": ("71", "#B184FF", "Signal Violet"),
    "59": ("66", "#BF8557", "Resonance Ember"),
}
ROWS = (
    ("299", "Hue 299"),
    ("274", "Hue 274"),
    ("59", "Hue 59"),
    ("27", "Hue 27"),
    ("80", "Hue 80"),
    ("150", "Hue 150"),
)
TRIED = {"27.88"}


def row(h, full, label):
    at = lambda s: 150 + (int(s) - 18) * 15.2
    cells = ""
    if h in BRAND:
        s, colour, name = BRAND[h]
        cells += f'<i class="brand" title="{name}" style="left:{at(s):.0f}px;background:{colour}"></i><b class="on" style="left:{at(s):.0f}px">{s}</b>'
    for n, v in F.items():
        hue, s = n.split(".")
        if hue != h or n in TRIED or not (full or v["signed"]):
            continue
        kind = "on" if v["signed"] else "off"
        cells += f'<i class="{kind}" style="left:{at(s):.0f}px;background:{v["hex"]}"></i><b class="{kind}" style="left:{at(s):.0f}px">{s}</b>'
    return f'<div class="row"><span class="h">{label}</span>{cells}</div>'


def families(theme):
    part = lambda title, full: (
        f'<h2 class="heading">{title}</h2>'
        + "".join(row(h, full, label) for h, label in ROWS)
    )
    return (
        f'<div class="fam" data-theme="{theme}">{part("A. Today: three brand colours, and 8 steps that a role takes", False)}'
        f"{part('C. Full families from a rule: the same, and 28 steps that no role asks for', True)}"
        '<p class="label">The number is the lightness. A ring: a role takes the step. A disc: a colour of the brand.</p></div>'
    )


FAM = """
.page{padding:0!important}.fam{width:1390px;padding:28px;display:grid;row-gap:10px}.fam .heading{margin-top:14px}
.row{position:relative;height:74px}.h{position:absolute;top:10px;font:var(--label)}
.row i{position:absolute;top:4px;width:40px;height:40px;box-sizing:border-box}.row i.on{outline:2px solid var(--color-text-primary);outline-offset:2px}.row i.brand{border-radius:50%}
.row b{position:absolute;top:48px;width:40px;text-align:center;font:var(--label)}.row b.off{color:var(--color-text-secondary);font-weight:400}
"""
page("families", "The families", families("light") + families("dark"), FAM)

# What a family of the violet and of the ember would be, over the two hues they come near.
OWN = json.load(open(T / "rule/brand.json"))
NEAR = (
    ("299", "Violet, 299"),
    ("274", "Flux Blue, 274"),
    ("59", "Ember, 59"),
    ("80", "Warning, 80"),
    ("27", "Error, 27"),
)
GRID = ("20", "30", "38", "47", "56", "65", "74", "84", "92")


def near(theme):
    at = lambda s: 150 + (int(s) - 18) * 15.2
    body = ""
    for h, label in NEAR:
        cells = "".join(
            f'<i style="left:{at(s):.0f}px;background:{v["hex"]}"></i>'
            for n, v in (OWN | F).items()
            for hue, s in [n.split(".")]
            if hue == h and n not in TRIED
        )
        if h in BRAND:
            s, colour, name = BRAND[h]
            cells += f'<i class="brand" title="{name}" style="left:{at(s):.0f}px;background:{colour}"></i>'
        body += (
            f'<div class="row near"><span class="h">{label}</span>{cells}</div>'
        )
    marks = "".join(
        f'<b class="off" style="left:{at(s):.0f}px">{s}</b>' for s in GRID
    )
    return (
        f'<div class="fam" data-theme="{theme}"><h2 class="heading">If the violet and the ember had a family too</h2>{body}'
        f'<div class="row marks">{marks}</div></div>'
    )


page(
    "brand",
    "The violet and the ember",
    near("light") + near("dark"),
    FAM
    + ".row.near{height:52px}.row.near i.brand{top:10px;width:28px;height:28px;margin-left:6px;outline:4px solid var(--color-surface-page)}.row.marks{height:28px}.row.marks b{top:0}",
)
