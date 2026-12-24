# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, re
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen

J = os.environ["WORK"] + "/"
P = J + "pkg/"
WANT = {
    "check": ("check", "check", "check-mark"),
    "copy": ("copy", "content_copy", "copy"),
    "retry": ("rotate-cw", "refresh", "retry"),
    "delete": ("trash-2", "delete", "delete"),
    "external": ("external-link", "open_in_new", "link-external"),
    "download": ("download", "download", "download"),
    "previous": ("arrow-left", "arrow_back", "arrow-left"),
    "next": ("arrow-right", "arrow_forward", "arrow-right"),
    "ascending": ("arrow-up", "arrow_upward", "arrow-up"),
    "descending": ("arrow-down", "arrow_downward", "arrow-down"),
    "open": ("chevron-down", "keyboard_arrow_down", "chevron-down"),
    "search": ("search", "search", "search"),
    "close": ("x", "close", "cross"),
    "menu": ("menu", "menu", "menu"),
}
SIGNS = {
    "error": '<path d="M7 2.5h6l4.5 4.5v6L13 17.5H7L2.5 13V7z"/><path d="M10 6v5M10 12.6v1.7"/>',
    "warning": '<path d="M10 2.8l7.6 13.7H2.4z"/><path d="M10 7.5v4M10 12.8v1.7"/>',
    "success": '<circle cx="10" cy="10" r="7.6"/><path d="M6.6 10.2l2.3 2.3 4.6-4.8"/>',
    "information": '<rect x="2.6" y="2.6" width="14.8" height="14.8" rx="1"/><path d="M10 9v5M10 5.7v1.7"/>',
}


def lucide(n):
    t = open(P + f"lucide-static/package/icons/{n}.svg").read()
    b = re.sub(r"<!--.*?-->", "", t, flags=re.S)
    b = b[b.index(">", b.index("<svg")) + 1 : b.rindex("</svg>")]
    return (
        '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square" stroke-linejoin="miter">'
        + b
        + "</svg>"
    )


def atlassian(n):
    t = open(P + f"_atlaskit_icon/package/svgs/core/{n}.svg").read()
    b = t[t.index(">", t.index("<svg")) + 1 : t.rindex("</svg>")]
    return '<svg viewBox="0 0 16 16" fill="currentColor">' + b + "</svg>"


cp = dict(x.split() for x in open(J + "material/codepoints"))
F = instancer.instantiateVariableFont(
    TTFont(J + "material/Outlined.ttf"),
    {"FILL": 0, "GRAD": 0, "opsz": 24, "wght": 400},
)
CM, GS, UP = F.getBestCmap(), F.getGlyphSet(), F["head"].unitsPerEm


def material(n):
    p = SVGPathPen(GS)
    GS[CM[int(cp[n], 16)]].draw(TransformPen(p, (1, 0, 0, -1, 0, UP)))
    return f'<svg viewBox="0 0 {UP} {UP}" fill="currentColor"><path d="{p.getCommands()}"/></svg>'


SETS = [
    ("Lucide, square ends, 20 px", 0, lucide, 20),
    ("Material Symbols, 20 px", 1, material, 20),
    ("Atlassian, 16 px", 2, atlassian, 16),
    ("Atlassian, 18 px", 2, atlassian, 18),
]


def size(svg, px):
    return svg.replace(
        "<svg ", f'<svg width="{px}" height="{px}" aria-hidden="true" ', 1
    )


HEAD = """<!doctype html><html lang="en" data-theme="%s"><meta charset="utf-8"><link rel="stylesheet" href="../out/colour.css"><style>
@font-face{font-family:Inter;src:url(../fonts/Inter.ttf);font-weight:100 900}@font-face{font-family:Barlow;src:url(../fonts/Barlow-Medium.ttf);font-weight:500}
*{box-sizing:border-box}.r{white-space:nowrap}html{background:var(--color-surface-page)}body{margin:0;padding:20px 32px;width:1440px;font:400 18px/28px Inter;color:var(--color-text-primary);background:var(--color-surface-page)}
svg{display:block;flex:none}.r{display:flex;align-items:center;gap:8px}.w{gap:22px;min-height:52px}.s{color:var(--color-text-secondary)}h2{font:500 24px/36px Barlow;margin:0}
section{border-top:1px solid var(--color-border-structure);padding:12px 0 14px}
.b{font:500 16px/28px Inter;flex:none;border:1px solid var(--color-border-control);background:var(--color-surface-raised);border-radius:2px;padding:7px 14px}
.k{width:20px;height:20px;border:1px solid var(--color-border-control);background:var(--color-surface-raised);justify-content:center;gap:0}
.e{color:var(--color-state-error);font-weight:500}.a{color:var(--color-state-warning);font-weight:500}.g{color:var(--color-state-success);font-weight:500}.i{font-weight:500}
u{text-underline-offset:.2em;text-decoration-thickness:1px}.t{border-bottom:1px solid var(--color-border-structure);font-weight:600}</style><body>"""


def write(name, theme, body):
    open(f"{J}pages/{name}.html", "w").write(HEAD % theme + body)


def use(theme, sets, name):
    b = ""
    for title, k, f, px in sets:
        g = lambda c: size(f(WANT[c][k]), px)
        sw = round({0: 2 / 24, 1: 2 / 24, 2: 1.5 / 16}[k] * px, 2)
        z = lambda s: (
            f'<svg width="{px}" height="{px}" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="{sw * 20 / px:.3f}" stroke-linejoin="miter">{SIGNS[s]}</svg>'
        )
        b += f"""<section><h2>{title}</h2>
<div class="r w"><span class="r b">{g("copy")}Copy the result</span><span class="r b">{g("retry")}Try again</span><span class="r b">{g("delete")}Delete the run</span><span class="r b">Compare the run</span><span class="r b">NixOS default{g("open")}</span><span class="r"><span class="r k">{size(f(WANT["check"][k]), 16)}</span>Every measure</span></div>
<div class="r w"><span class="r e">{z("error")}Not loaded: the file of this run was not found.</span><span class="r a">{z("warning")}Only 3 boots.</span><span class="r g">{z("success")}Result copied.</span><span class="r i">{z("information")}Boot has only seconds.</span></div>
<div class="r w"><span class="r"><u>Read the script of the benchmark</u>{g("external")}</span><span class="r">{g("download")}<u>Download the CV, PDF, 2 pages</u></span><span class="r t">Median{g("descending")}</span><span class="r t">Date{g("ascending")}</span><span class="r">{g("previous")}<u>Disks</u></span><span class="r"><u>Network</u>{g("next")}</span></div>
<div class="r w"><span class="r">{g("search")}Search</span><span class="r">{g("menu")}Menu</span><span class="r">{g("close")}Close</span><span>alone: </span>{g("search")}{g("close")}{g("previous")}{g("next")}{g("copy")}</div></section>"""
    write(name, theme, b)


def large():
    b = ""
    for title, k, f, _ in SETS[:3]:
        b += (
            f'<section><h2>{title.split(",")[0]}</h2><div class="r" style="gap:46px;padding:10px 0">'
            + "".join(size(f(WANT[c][k]), 48) for c in WANT)
            + "</div></section>"
        )
    write("large", "light", b)


use("light", SETS, "use-light")
use("dark", SETS, "use-dark")
use("light", SETS[:2], "use-light-a")
use("light", SETS[2:], "use-light-b")
large()
print(len(WANT), "from the set,", len(SIGNS), "signs")
