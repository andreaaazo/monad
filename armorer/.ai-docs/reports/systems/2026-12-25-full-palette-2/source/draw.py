# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Writes the pages of the plates: the palette, four series in greys and in categories, and the roles that wait."""

import html
import itertools
import json
import pathlib
import sys

T = pathlib.Path(__file__).parent
sys.path.insert(0, str(T / "rule"))
from apart import CATEGORY, MADE
from colour import bytes_of, hexed, lab, np, shown
from compare import ROOT, leaves
from joint import GREYS

OUT = T / "space/out"
CASES = json.load(open(T / "cases.json"))
SIGNS = json.load(open(T / "signs/versions.json"))["now"]


def tokens(path, prefix):
    return {
        k.removeprefix(prefix): v
        for k, v in leaves(json.loads(pathlib.Path(path).read_text()))
        if k.startswith(prefix)
    }


STEPS = tokens(MADE, "primitive.chromatic.")
NEUTRAL = tokens(
    ROOT / "armorer/tokens/generated/neutral.tokens.json", "primitive.neutral."
)
BRAND = tokens(
    ROOT / "armorer/tokens/primitive.tokens.json", "primitive.brand."
)
HEX = {
    k: hexed(v)[0]
    for k, v in {
        **STEPS,
        **{f"n.{k}": v for k, v in NEUTRAL.items()},
        **{f"b.{k}": v for k, v in BRAND.items()},
    }.items()
}
SIGNED = {
    "27.42": "#773731",
    "27.47": "#8A423B",
    "27.84": "#EABFB9",
    "80.45": "#67522D",
    "80.84": "#DCC8A6",
    "150.45": "#376040",
    "150.84": "#ADD7B5",
    "274.72": "#9AA3C5",
}
for name, said in {
    **SIGNED,
    "b.primary": "#B184FF",
    "b.secondary": "#7883B2",
    "n.96": "#F3F1F4",
    "n.19": "#121319",
}.items():
    if HEX[name] != said:
        raise SystemExit(f"{name} is drawn {HEX[name]}, signed {said}")
TAKEN = {n for names in CATEGORY.values() for n in names}
GRID = (24, 31, 38, 45, 52, 59, 64, 69, 74, 79, 84, 89, 94)
ROWS = (
    ("27", "Red", "error, Delete"),
    ("59", "Copper", "Ember's hue: artwork"),
    ("80", "Amber", "warning"),
    ("110", "Olive", ""),
    ("150", "Green", "success"),
    ("195", "Teal", ""),
    ("245", "Azure", ""),
    ("274", "Slate", "Flux Blue's hue: structure"),
    ("299", "Violet", "Signal Violet's hue: artwork"),
    ("340", "Rose", ""),
)
ARTWORK = ("59", "299")
OFF = {"27.42", "27.47", "274.72"}
CARDS = (
    ("primary", "Signal Violet", "the one mark of a result"),
    ("secondary", "Flux Blue", "structure, in light"),
    ("accent", "Resonance Ember", "artwork"),
    ("void", "Void Black", "the dark end"),
    ("paper", "Paper White", "the light end"),
)
LINKS = "".join(
    f'<link rel="stylesheet" href="{c}.css">'
    for c in ("fonts", "after", "roles", "space", "page")
)


def page(name, title, body, css=""):
    (OUT / f"{name}.html").write_text(
        "<!doctype html>\n"
        '<html lang="en" data-theme="light" data-context="product"><head><meta charset="utf-8">'
        f'<title>{title}</title>{LINKS}<style>{css}</style></head><body><div class="page">{body}</div></body></html>\n'
    )


LEFT, EACH = 414, 11


def at(step):
    return LEFT + (step - 24) * EACH


def cell(left, colour, kind, words=""):
    return (
        f'<i class="{kind}" style="left:{left}px;background:{colour}"></i>'
        + (f'<b style="left:{left + 48}px">{words}</b>' if words else "")
    )


def kind_of(key):
    if key in SIGNED:
        return "signed"
    if key in TAKEN:
        return "taken"
    return "free"


def family(hue, name, use, full, only=SIGNED):
    out = ""
    off = at(94) + 72
    for key in STEPS:
        h, step = key.split(".")
        if h != hue or not (full or key in only):
            continue
        if key in OFF:
            out += cell(off, HEX[key], kind_of(key), step)
            off += 82
        else:
            out += cell(at(int(step)), HEX[key], kind_of(key))
    return (
        f'<div class="row"><span class="h">{name} <em>{hue}</em></span><span class="u">{use}</span>{out}</div>'
        if out
        else ""
    )


# What each step can do, from the table of the report, by the contrast of its ten hues.
JOBS = {
    "In light": (
        (24, 31, "words"),
        (38, 45, "words, weight 500"),
        (52, 52, "large words"),
        (59, 64, "line, mark"),
        (94, 94, "ground"),
    ),
    "In dark": (
        (24, 31, "ground"),
        (74, 79, "line, mark"),
        (84, 89, "words, weight 500"),
        (94, 94, "words"),
    ),
}


def jobs():
    return "".join(
        f'<div class="row job"><span class="u axis">{when}, on the page</span>'
        + "".join(
            f'<span class="can" style="left:{at(a) - 6}px;width:{(b - a) * EACH + 52}px">{words}</span>'
            for a, b, words in spans
        )
        + "</div>"
        for when, spans in JOBS.items()
    )


FAM = """
.page{padding:0!important;max-inline-size:none!important}.fam{width:1456px;box-sizing:border-box;padding:28px;display:grid;row-gap:8px;background:var(--color-surface-page);color:var(--color-text-primary)}.fam .heading{margin:22px 0 6px}.fam .heading:first-child{margin-top:0}.fam p{font:var(--body);margin:0;max-inline-size:100ch}
.row{position:relative;height:44px}.h,.u{position:absolute;top:10px;font:var(--label)}.h em{font:var(--body);color:var(--color-text-secondary)}.u{left:168px;font:var(--body);color:var(--color-text-secondary)}
.row i{position:absolute;top:2px;width:40px;height:40px;box-sizing:border-box;border:1px solid var(--color-border-control)}.row b{position:absolute;top:10px;font:var(--body)}
.row i.signed{border:0;outline:2px solid var(--color-text-primary);outline-offset:1px;z-index:1}.row i.taken{border:0;outline:2px dotted var(--color-text-primary);outline-offset:1px;z-index:1}
.row i.grey{width:34px;border-color:var(--color-border-control)}
.marks{height:26px}.job{height:54px}.axis{left:0!important;top:2px!important}.marks b{top:2px;width:40px;text-align:center}.can{position:absolute;top:0;font:var(--body);text-align:center;border-top:2px solid var(--color-text-secondary);line-height:22px}
.cards{display:flex;gap:44px;font:var(--body);margin:0;padding:0;list-style:none}.cards i{width:22px;height:22px;border-radius:50%;box-sizing:border-box;border:1px solid var(--color-border-control);margin-right:8px;flex:none}.cards li{display:flex;align-items:center}.cards em{display:block;font-style:normal;color:var(--color-text-secondary)}
.key{display:flex;gap:10px;align-items:center;margin-top:10px!important;max-inline-size:none!important}.key i{width:18px;height:18px;box-sizing:border-box;background:var(--color-data-series-3);margin-left:22px}.key i:first-child{margin-left:0}.key .signed{outline:2px solid;outline-offset:1px}.key .taken{outline:2px dotted;outline-offset:1px}
"""


# The proposal beside its runner-up, which writes a step only when a role takes it.
def options(theme):
    now = "".join(family(*r, False) for r in ROWS)
    first = "".join(family(*r, True) for r in ROWS)
    second = "".join(family(*r, False, {*SIGNED, *TAKEN}) for r in ROWS)
    marks = "".join(f'<b style="left:{at(s)}px">{s}</b>' for s in GRID)
    axis = f'<div class="row marks"><span class="u axis">darker to lighter</span>{marks}<b style="left:{at(94) + 72}px;width:150px;text-align:left">signed before</b></div>'
    greys = "".join(
        cell(LEFT + i * 37, HEX[f"n.{k}"], "grey")
        for i, k in enumerate(sorted(NEUTRAL, key=int))
    )
    neutral = f'<div class="row"><span class="h">Neutral</span><span class="u">ground, ink, lines, data</span>{greys}</div>'
    cards = "".join(
        f'<li><i style="background:{HEX[f"b.{k}"]}"></i><span>{name}<em>{use}</em></span></li>'
        for k, name, use in CARDS
    )
    waiting = len(STEPS) - len(SIGNED) - len(TAKEN)
    artwork = sum(k.split(".")[0] in ARTWORK for k in STEPS)
    assert (len(STEPS), len(SIGNED), len(TAKEN), waiting, artwork) == (
        133,
        8,
        8,
        117,
        26,
    )
    return (
        f'<div class="fam" data-theme="{theme}"><h2 class="heading">Today: 8 coloured steps, {len(NEUTRAL)} neutrals and the 5 colours of the brand</h2><ul class="cards">{cards}</ul>{neutral}{now}'
        f'<h2 class="heading">Chosen: ten whole families, 133 coloured steps, beside the same neutrals and brand</h2><p>What ships now: the steps, in the source of the tokens. No page, chart or style sheet changes: a colour reaches a page when a role takes its step.</p>{first}{axis}{jobs()}'
        "<p>Two families one above the other never tell two things by colour alone: copper and amber, azure and slate are the nearest. At step 94 almost no two families are told apart safely; at 24 and 89, one pair in three is not.</p>"
        f'<h2 class="heading">Not chosen: the same rule, only the steps that a role takes</h2>{second}{axis}'
        f'<p class="key"><i class="signed"></i>a role takes it today: 8<i class="taken"></i>kept for equal series in one chart, no role yet: 8<i class="free"></i>no role yet: {waiting - artwork}, and for artwork, never a role: {artwork}</p></div>'
    )


for theme in ("light", "dark"):
    page(f"options-{theme}", "The palette", options(theme), FAM)

# Four series that are peers, each with its name at its end and its marker.
W, H, X, Y = 700, 440, 52, 60
MARKS = (
    lambda a, b: f'<circle cx="{a}" cy="{b}" r="4.5"/>',
    lambda a, b: f'<rect x="{a - 4.5}" y="{b - 4.5}" width="9" height="9"/>',
    lambda a, b: (
        f'<path d="M{a} {b - 5.5}L{a + 5.5} {b + 4.5}L{a - 5.5} {b + 4.5}z"/>'
    ),
    lambda a, b: (
        f'<path d="M{a} {b - 6}L{a + 6} {b}L{a} {b + 6}L{a - 6} {b}z"/>'
    ),
)


SHAPES = ("circle", "square", "triangle", "diamond")


def chart(case, words, top, ticks, every, role, lacks=None, wide=430, high=340):
    data = CASES[case]["series"]
    last = max(len(s["runs"]) for s in data) - 1
    x = lambda i: X + i / last * wide
    y = lambda v: Y + high - v / top * high
    out = "".join(
        f'<line x1="{X}" x2="{X + wide}" y1="{round(y(v)) + 0.5}" y2="{round(y(v)) + 0.5}" stroke="var(--color-border-structure)"/>'
        f'<text class="n" x="{X - 10}" y="{y(v) + 6}" text-anchor="end">{v}</text>'
        for v in ticks
    )
    years = [m["full"] for m in CASES[case]["marks"]]
    out += f'<text class="n" x="{X}" y="{Y + high + 26}">{years[0]}</text><text class="n" x="{X + wide}" y="{Y + high + 26}" text-anchor="end">{years[-1]}</text>'
    ends = {}
    end = lambda s: [v for v in s["runs"] if v is not None][-1]
    for s in sorted(data, key=lambda s: -end(s)):
        ends[s["name"]] = max(y(end(s)), max(ends.values(), default=0) + 26)
    for i, s in enumerate(data):
        ink = (
            "var(--color-data-category)"
            if role == "category"
            else f"var(--color-data-series-{i + 1})"
        )
        lack = (lacks or {}).get(i)
        dots = [
            (round(x(j), 1), round(y(v), 1))
            for j, v in enumerate(s["runs"])
            if v is not None
        ]
        out += f'<g data-category="{i + 1}">' if role == "category" else "<g>"
        out += f'<polyline fill="none" stroke="{ink}" stroke-width="2" points="{" ".join(f"{a},{b}" for a, b in dots)}"/>'
        if lack != "marker":
            out += f'<g data-marker="{SHAPES[i]}" fill="{ink}"><g stroke="var(--color-surface-page)" stroke-width="2" paint-order="stroke">{"".join(MARKS[i](*p) for p in dots[every // 2 :: every])}</g>{MARKS[i](x(last) + 14, ends[s["name"]])}</g>'
        if lack != "name":
            out += f'<text data-name class="w" x="{x(last) + 28}" y="{ends[s["name"]] + 6}">{html.escape(s["name"])}</text>'
        out += "</g>"
    head = f'<text class="w" x="0" y="24">{words}</text>' if words else ""
    return f'<svg width="{X + wide + 218 if words else X + wide + 126}" height="{H if words else high + 48}"{"" if words else f' viewBox="0 {Y - 16} {X + wide + 126} {high + 48}"'}>{head}{out}</svg>'


SOURCE = '<p class="src">Data: Fetterer, F. and others (2025), Sea Ice Index, version 4, NSIDC, doi.org/10.7265/a98x-0f50</p>'
ICE = (
    "ice",
    "Sea ice of the Arctic, million km², 1979 to 2026",
    17,
    (0, 4, 8, 12, 16),
    11,
)
SVG = "svg text{font:var(--label);fill:var(--color-text-primary)}svg .n{fill:var(--color-text-secondary)}.src{font:var(--body);color:var(--color-text-secondary);margin:0}@media (forced-colors: active){svg text,svg .n{fill:CanvasText}svg line{stroke:CanvasText}}"
category = lambda theme: (
    ':root[data-theme="%s"]{%s}'
    % (
        theme,
        "".join(
            f"--color-data-category-{i + 1}:{HEX[n]};"
            for i, n in enumerate(CATEGORY[theme])
        ),
    )
)
CATS = "".join(category(t) for t in CATEGORY)
for role, words in (
    ("series", "Greys, as signed: the first series is the subject"),
    ("category", "Four equal series, chosen for later"),
):
    page(
        f"ice-{role}",
        "Four series",
        f'<div class="ice"><h2 class="heading">{words}</h2>{chart(*ICE, role)}{SOURCE}</div>',
        SVG
        + ".page{padding:0!important}.ice{padding:24px;width:700px;display:grid;row-gap:12px}",
    )

GUARD = (
    SVG
    + ".page{padding:0!important}.ice{padding:24px;width:700px;display:grid;row-gap:12px}"
)
for name, words, lacks in (
    (
        "unmarked",
        "June has no marker: it takes no hue, and keeps the grey of its place",
        {1: "marker"},
    ),
    ("unnamed", "June has no name: the same", {1: "name"}),
):
    page(
        f"ice-{name}",
        "A series that lacks a part",
        f'<div class="ice"><h2 class="heading">{words}</h2>{chart(*ICE, "category", lacks)}{SOURCE}</div>',
        GUARD,
    )

SEEN = {
    "deuteranopia": "As seen with no green cones",
    "protanopia": "As seen with no red cones",
    "tritanopia": "As seen with no blue cones",
    "no colour": "With no colour",
}
MONTHS = [s["name"] for s in CASES["ice"]["series"]]
for theme, names in CATEGORY.items():
    for kind, words in {"typical": "As most people see it", **SEEN}.items():
        for role in (
            ("category", "series") if kind == "no colour" else ("category",)
        ):
            labs = lab(
                np.array([shown(STEPS[n]) for n in names])
                if role == "category"
                else np.array([bytes_of(g) for g in GREYS[theme]]),
                kind,
            )
            near, a, b = min(
                (float(np.linalg.norm(labs[a] - labs[b])), a, b)
                for a, b in itertools.combinations(range(4), 2)
            )
            title = words + (
                ": the greys of today"
                if role == "series"
                else ": the four hues"
                if kind == "no colour"
                else ""
            )
            page(
                f"sight-{kind.replace(' ', '-')}-{role}-{theme}",
                title,
                f'<div class="ice"><h2 class="heading">{title}</h2><p class="src">Nearest two: {MONTHS[a]} and {MONTHS[b]}, {near:.3f} apart</p>{chart(*ICE, role)}</div>',
                GUARD,
            )

# A state beside the four, since three pairs come near one in some sight.
ICON = '<svg class="icon" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.75" aria-hidden="true" width="20" height="20">%s</svg>'
SIGN = {
    "error": ICON
    % '<path d="M6.7 2h6.6L18 6.7v6.6L13.3 18H6.7L2 13.3V6.7z"/><path d="M10 5.8v5.2M10 13.2v1.6"/>',
    "warning": ICON
    % '<path d="M10 2.5 18.2 17H1.8z"/><path d="M10 7.6v4.6M10 13.8v1.4"/>',
    "success": ICON
    % '<circle cx="10" cy="10" r="8"/><path d="m6.4 10.3 2.5 2.5 4.8-5.2"/>',
}
SAID = {
    "error": "Not loaded: the file was not found.",
    "warning": "December 2026 is not in the data yet.",
    "success": "The figure is saved.",
}
STATES = "".join(
    f'<p style="color:var(--color-state-{k})">{SIGN[k]}{SAID[k]}</p>'
    for k in SIGN
)
for sight, words in {
    "": "Beside the three states",
    **{
        f"-{k}": f"Beside the three states, {w[0].lower()}{w[1:]}"
        for k, w in SEEN.items()
        if k != "no colour"
    },
}.items():
    page(
        f"ice-states{sight}",
        "The four beside the states",
        f'<div class="ice"><h2 class="heading">{words}</h2>{chart(*ICE, "category", high=230)}<div class="said">{STATES}</div></div>',
        GUARD
        + ".said{display:grid;gap:10px;margin-top:-100px}.said .icon{margin:0;width:20px;height:20px}.said p{margin:0;display:flex;gap:10px;align-items:center;font:var(--label)}",
    )

# What each half of the plate of the signed page is.
for name, words in (
    ("same", "A signed page, before and after: the same, pixel by pixel"),
    (
        "wrong",
        "A wrong use, only to compare: one line is the subject here, so all four should be grey",
    ),
):
    page(
        f"strip-{name}",
        words,
        f'<div class="strip"><h2 class="heading">{words}</h2></div>',
        ".page{padding:0!important}.strip{padding:18px 72px;width:1440px;box-sizing:border-box}",
    )

# A page of evidence with four peers, as a product would write it, at each width.
for s in CASES["ice"]["series"]:
    years = [v for v in s["runs"] if v is not None]
    assert (
        np.median(years[-10:]) < np.median(years[:10]) and years[-1] < years[0]
    ), s["name"]
LEAD = "The extent of the ice in March, June, September and December, 1979 to 2026. No month is the subject: in each, the median of the last ten years is below that of the first ten."
figure = lambda wide, high: chart(
    *ICE[:1], "", *ICE[2:], "category", wide=wide, high=high
)
page(
    "peers",
    "Arctic sea ice",
    '<header class="top"><b class="heading">Monad</b></header><main><h1 class="title">Arctic sea ice shrank in every season</h1>'
    f'<p class="lead">{LEAD}</p><figure><figcaption>Extent, million km², each year from 1979</figcaption><div class="at at1">{figure(900, 420)}</div><div class="at at2">{figure(164, 300)}</div><div class="at at3">{figure(94, 300)}</div></figure>'
    '<p class="cite">Fetterer, F., Knowles, K., Meier, W. N., Savoie, M., Windnagel, A. K. and Stafford, T. (2025). Sea Ice Index, version 4 (G02135). National Snow and Ice Data Center. https://doi.org/10.7265/a98x-0f50. Monthly extent, northern hemisphere, read on 24 December 2026. December ends in 2025.</p></main>',
    SVG
    + ".page{padding:28px 24px!important;max-inline-size:1112px!important;margin-inline:auto}main{display:grid;row-gap:28px;margin-top:56px}.lead{font:var(--body);max-inline-size:62ch}figure{display:grid;row-gap:14px}figcaption{font:var(--label)}.cite{font:var(--body);color:var(--color-text-secondary);max-inline-size:62ch;overflow-wrap:anywhere}.at{display:none}.at svg{display:block}@media (width >= 1100px){.at1{display:block}}@media (360px <= width < 1100px){.at2{display:block}}@media (width < 360px){.at3{display:block}}",
)

# The families of the artwork beside the one strong signal.
ART = {theme: (38, 52, 64, 79) for theme in ("light", "dark")}
for theme in ART:
    cells = "".join(
        f'<li><i style="background:{HEX[f"{hue}.{s}"]}"></i>{name} {s}</li>'
        for hue, name in (("299", "Violet"), ("59", "Copper"))
        for s in ART[theme]
    )
    page(
        f"artwork-{theme}",
        "Violet and copper",
        f'<div class="ice"><h2 class="heading">Violet and copper, beside the one signal</h2><p class="src">For artwork, never for a page: a test refuses a role that takes a step of these two families. No artwork uses them yet.</p><ul class="art"><li><i class="sig"></i>The result, Signal Violet</li>{cells}</ul></div>',
        GUARD
        + ".art{display:grid;grid-template-columns:repeat(4,1fr);gap:18px;list-style:none;margin:0;padding:0;font:var(--label)}.art li:first-child{grid-column:1/-1;display:flex;gap:14px;align-items:center}.art i{display:block;height:72px;margin-bottom:8px}.art .sig{width:24px;height:24px;margin:4px;border-radius:50%;background:var(--color-mark-node);outline:3px solid var(--color-mark-ring)}",
    )

page(
    "ice-brand",
    "The same in Brand",
    f'<div class="ice" data-context="brand" style="background:var(--color-surface-page);color:var(--color-text-primary);width:748px;height:600px;box-sizing:border-box"><h2 class="heading">Brand</h2>{chart(*ICE, "category")}{SOURCE}</div>',
    GUARD,
)
page(
    "ice-paper",
    "The same on paper",
    f'<div class="ice"><h2 class="heading">On paper: the four greys, each with its marker</h2>{chart(*ICE, "category")}{SOURCE}</div>',
    GUARD + "@page{size:748px 600px;margin:0}",
)
page(
    "ice-other",
    "A dark part under a light palette",
    f'<div class="ice" data-theme="dark"><h2 class="heading">A dark part, where the system forces light colours</h2>{chart(*ICE, "category")}{SOURCE}</div>',
    GUARD,
)

# The roles that a full system has and Armorer lacks: what the families would give them, on real content.
PAINT = {
    "light": {
        "kw": "245.45",
        "str": "195.45",
        "num": "340.45",
        "add": "150.59",
        "del": "27.59",
        "addg": "150.94",
        "delg": "27.94",
        "heat": (94, 84, 74, 64, 52, 38, 24),
    },
    "dark": {
        "kw": "245.84",
        "str": "195.84",
        "num": "340.84",
        "add": "150.74",
        "del": "27.74",
        "addg": "150.24",
        "delg": "27.24",
        "heat": (24, 38, 52, 64, 74, 84, 94),
    },
}
CODE = """<b class="kw">func</b> between(at <b class="kw">float64</b>, start, end point) <b class="kw">float64</b> {
	share := (at - start.at) / (end.at - start.at)

	<b class="kw">return</b> math.FMA(end.value-start.value, share, start.value)
}

<b class="kw">const</b> stepsPerOne = <b class="num">100</b>

<b class="kw">var</b> ErrGamut = errors.New(<b class="str">"ramp: step outside sRGB"</b>)"""
DIFF = (
    (" ", "  &quot;round&quot;: {"),
    ("−", "    &quot;chroma&quot;: 4,"),
    ("−", "    &quot;hue&quot;: 2"),
    ("+", "    &quot;chroma&quot;: 0.0001,"),
    ("+", "    &quot;hue&quot;: 0.01"),
    (" ", "  },"),
)


def diff(kind):
    name = {" ": "", "+": "add", "−": "del"}
    return (
        f'<pre class="code diff {kind}">'
        + "".join(
            f'<span class="{name[s]}"><i>{s}</i>{t}</span>' for s, t in DIFF
        )
        + "</pre>"
    )


def heat():
    series = CASES["ice"]["series"]
    marks = CASES["ice"]["marks"]
    head = "".join(f"<th>{m['full'][2:]}</th>" for m in marks[-12:])
    body = ""
    for s in series:
        cells = "".join(
            "<td></td>"
            if v is None
            else f'<td><i style="background:var(--heat-{min(6, max(0, int((v - 3) / 2)))})"></i>{v:.1f}</td>'
            for v in s["runs"][-12:]
        )
        body += f"<tr><th>{s['name']}</th>{cells}</tr>"
    key = "".join(
        f'<span><i style="background:var(--heat-{i})"></i>{"under 5" if i == 0 else f"{3 + 2 * i} to {5 + 2 * i}" if i < 6 else "15 and more"}</span>'
        for i in range(7)
    )
    return f'<table><tr><th></th>{head}</tr>{body}</table><p class="bins">{key}</p>'


def wait_page():
    return (
        '<div class="wait"><section><h2 class="heading">Code, its words in three hues</h2>'
        f'<pre class="code">{CODE}</pre></section>'
        f'<section><h2 class="heading">Lines added and removed, by a sign and a bar</h2>{diff("bar")}</section>'
        f'<section><h2 class="heading">The same lines, on two grounds: refused today, since no colour stands behind a state</h2>{diff("ground")}</section>'
        f'<section><h2 class="heading">A heat map: sea ice of the Arctic, million km², 2015 to 2026</h2><p class="src">Not shown to work yet: the faintest band is lost on the page, and bands this wide hide the change from year to year.</p>{heat()}{SOURCE}</section></div>'
    )


paint = lambda theme: (
    ':root[data-theme="%s"]{%s}'
    % (
        theme,
        "".join(
            f"--{k}:{HEX[v]};" for k, v in PAINT[theme].items() if k != "heat"
        )
        + "".join(
            f"--heat-{i}:{HEX[f'245.{s}']};"
            for i, s in enumerate(PAINT[theme]["heat"])
        ),
    )
)
WAIT = """
.page{padding:0!important}.wait{width:760px;padding:28px;display:grid;row-gap:28px}.wait>section{display:grid;row-gap:12px}
pre{margin:0;white-space:pre;tab-size:4}.kw,.str,.num{font-weight:500}.kw{color:var(--kw)}.str{color:var(--str)}.num{color:var(--num)}
.diff span{display:block;padding-left:12px;border-left:4px solid transparent}.diff i{display:inline-block;width:1.4em;font-style:normal;font-weight:500}
.bar .add{border-color:var(--add)}.bar .del{border-color:var(--del)}
.ground .add{background:var(--addg)}.ground .del{background:var(--delg)}
.src{font:var(--body);color:var(--color-text-secondary);margin:0}.bins{display:flex;gap:16px;margin:0;font:var(--body)}.bins i{display:block;width:72px;height:14px;margin-bottom:4px}
table{border-collapse:collapse;font:var(--body);font-variant-numeric:tabular-nums}th{font:var(--label);text-align:left;padding:0 10px 0 0}td,tr:first-child th{width:52px;padding:0 4px 6px 0;text-align:right}td i{display:block;height:22px;margin-bottom:2px}
"""
page(
    "wait",
    "The roles that wait",
    wait_page(),
    WAIT + paint("light") + paint("dark"),
)

# What a person who uses Armorer sees change, and when.
SMALL = (*ICE[:1], "", *ICE[2:])


def steps_of(keys, dotted=()):
    return "".join(
        f'<span><i class="{"taken" if k in dotted else kind_of(k) if k in SIGNED else "free"}" style="background:{HEX[k]}"></i>{k.split(".")[1]}</span>'
        for k in keys
    )


def whole(hue):
    return [f"{hue}.{s}" for s in GRID]


def now_page():
    grey = chart(*SMALL, "series", wide=200, high=150)
    hues = chart(*SMALL, "category", wide=200, high=150)
    rows = (
        (
            "A page",
            "What its reader sees",
            grey,
            f"{grey}<p>The same, pixel by pixel.</p>",
            f"{hues}<p>Only a chart whose series are equal. Every other page stays as it is.</p>",
        ),
        (
            "What a product reads",
            "The style sheet and the JSON of the views",
            "<p>The roles, in light and in dark.</p>",
            "<p>The same, byte for byte.</p>",
            "<p>The style sheet gains one property, <code>--color-data-category</code>. The JSON stays as it is.</p>",
        ),
        (
            "The source of the tokens",
            "What the makers of Armorer open",
            f'<div class="steps">{steps_of(["150.45", "150.84"])}</div><p>Green has 2 steps, azure none.</p>',
            f'<div class="steps">{steps_of(whole("150"))}</div><div class="steps">{steps_of(whole("245"))}</div><p>Each of ten families has the same 13. No new step has a role yet.</p>',
            f'<div class="steps">{steps_of(whole("245"), ("245.52", "245.84"))}</div><p>8 of the new steps get a role: here azure 52 in light, 84 in dark.</p>',
        ),
    )
    body = "".join(
        f'<section><div><h2 class="name">{name}</h2><p class="who">{who}</p></div>'
        + "".join(f"<div>{part}</div>" for part in parts)
        + "</section>"
        for name, who, *parts in rows
    )
    return (
        '<div class="now"><h1 class="heading">After the two increments that ship now, every page looks as it does today</h1>'
        "<p>The palette enters the source of the tokens. A page changes the day a chart with two to four equal series is signed, and that chart alone.</p>"
        '<section class="moments"><div></div><b>Today</b><b>Now: increments 1 and 2</b><b>With that chart: increments 3 and 4</b></section>'
        f"{body}</div>"
    )


page(
    "now",
    "What changes, and when",
    now_page(),
    SVG
    + """
.page{padding:0!important;max-inline-size:none!important}.now{width:1520px;box-sizing:border-box;padding:28px;display:grid;row-gap:14px}.now p{font:var(--body);margin:0}.now code{font-size:inherit}
section{display:grid;grid-template-columns:210px repeat(3,1fr);column-gap:32px;border-top:1px solid var(--color-border-structure);padding-top:16px;margin-top:8px}.moments{border:0;padding:0}.moments b{font:var(--label)}section>div{display:grid;row-gap:10px;align-content:start}
.name{font:var(--label);margin:0}.who{color:var(--color-text-secondary)}svg{display:block}
.steps{display:flex;gap:3px}.steps span{font:var(--body);font-size:13px;text-align:center;width:26px}.steps i{display:block;height:26px;box-sizing:border-box;margin-bottom:6px;border:1px solid var(--color-border-control)}.steps i.signed,.steps i.taken{border:0;outline:2px solid var(--color-text-primary);outline-offset:0}
""",
)

PART = """ data-theme="dark" style="background:var(--color-surface-page);color:var(--color-text-primary);height:600px;box-sizing:border-box;width:748px\""""

# What a panel is, where its picture alone does not say it.
for name, theme, words in (
    ("light", "light", "Where the system forces its colours, a light set"),
    ("dark", "dark", "The same, a dark set"),
    ("part", "dark", "A dark part of a page, where the set is light"),
):
    page(
        f"ice-forced-{name}",
        words,
        f'<div class="ice"{PART if name == "part" else ""}><h2 class="heading">{words}</h2>{chart(*ICE, "category")}{SOURCE}</div>',
        GUARD,
    )
WAITS = "Not in what ships now. These hues wait for a signed chart that draws two to four equal series together."
for name, wide, words in (
    ("series", 1496, WAITS),
    ("page", 2150, WAITS),
    ("page-2x", 780, WAITS),
    (
        "vision",
        4488,
        WAITS
        + " Distances are in OKLab: 0.02 is one just noticeable difference, and 0.04 the least that two series may have.",
    ),
    ("states", 2244, WAITS),
    ("forced", 2244, WAITS),
    ("guard", 2244, WAITS),
    ("places", 1496, WAITS),
    (
        "later",
        1632,
        "Not in what ships now, and not chosen. What code, changed lines and a heat map could take from the palette, each when a page asks for it.",
    ),
):
    page(
        f"band-{name}",
        words,
        f'<p class="band">{words}</p>',
        ".page{padding:0!important;max-inline-size:none!important}.band{margin:0;padding:14px 24px;font:var(--label);border-bottom:1px solid var(--color-border-structure)}",
    )
