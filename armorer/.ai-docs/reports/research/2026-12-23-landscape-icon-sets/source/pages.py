# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, re

J = os.environ["WORK"] + "/"
C = "search settings close check chevron-down arrow-right download copy trash info warning file external calendar code lock".split()
SETS = [
    ("lucide", "Lucide"),
    ("tabler", "Tabler"),
    ("material", "Material Symbols, outlined"),
    ("material-sharp", "Material Symbols, sharp"),
    ("remix", "Remix Icon"),
    ("carbon", "Carbon"),
    ("cloudscape", "Cloudscape"),
    ("codex", "Codex"),
    ("phosphor", "Phosphor"),
    ("heroicons", "Heroicons"),
    ("iconoir", "Iconoir"),
    ("spectrum2", "Spectrum 2"),
    ("polaris", "Polaris"),
    ("atlassian", "Atlassian"),
    ("octicons", "Octicons"),
    ("bootstrap", "Bootstrap Icons"),
    ("fluent", "Fluent"),
    ("radix", "Radix"),
]
HEAD = """<!doctype html><html lang="en" data-theme="%s"><meta charset="utf-8"><link rel="stylesheet" href="../out/colour.css"><style>
@font-face{font-family:Inter;src:url(../fonts/Inter.ttf);font-weight:100 900}@font-face{font-family:"JetBrains Mono";src:url(../fonts/JetBrainsMono.ttf);font-weight:100 800}
@font-face{font-family:Literata;src:url(../fonts/Literata.ttf);font-weight:200 900}@font-face{font-family:Barlow;src:url(../fonts/Barlow-Medium.ttf);font-weight:500}
*{box-sizing:border-box}html{background:var(--color-surface-page)}body{margin:0;padding:24px 32px;width:1440px;font:400 18px/28px Inter;color:var(--color-text-primary);background:var(--color-surface-page)}
svg{display:block;flex:none}.r{display:flex;align-items:center}.s{color:var(--color-text-secondary)}h1{font:500 28px/36px Barlow;margin:0 0 16px}</style><body>"""


def ic(s, c, px, sw=None, cls=""):
    p = f"{J}norm/{s}/{c}.svg"
    if not os.path.exists(p):
        return f'<span style="width:{px}px;height:{px}px;flex:none"></span>'
    t = open(p).read().replace("#000", "currentColor")
    if sw:
        t = re.sub(r'stroke-width="[^"]*"', f'stroke-width="{sw}"', t)
    if "fill=" not in t[: t.index(">")]:
        t = t.replace("<svg ", '<svg fill="currentColor" ', 1)
    return t.replace(
        "<svg ", f'<svg width="{px}" height="{px}" class="{cls}" ', 1
    )


def w(n, th, b):
    open(f"{J}pages/{n}.html", "w").write(HEAD % th + b)


def forms(part, k):
    b = ""
    for s, n in part:
        b += (
            f'<div class="r" style="height:76px;border-bottom:1px solid var(--color-border-structure)"><span style="width:250px">{n}</span><div class="r" style="gap:24px">'
            + "".join(ic(s, c, 48) for c in C)
            + "</div></div>"
        )
    w(f"forms-{k}", "light", b)


forms(SETS[:9], 1)
forms(SETS[9:], 2)


def text(th):
    b = '<div class="r s" style="height:40px"><span style="width:250px">Set</span><span style="width:560px">Text 18 on 28: icons at 18, 20, 24</span><span>Control 16, weight 500: icons at 16, 20</span></div>'
    for s, n in SETS:
        b += f'<div class="r" style="height:52px;border-bottom:1px solid var(--color-border-structure)"><span style="width:250px">{n}</span><div class="r" style="width:560px;gap:28px">'
        for px, c, l in (
            (18, "search", "Search"),
            (20, "file", "Method"),
            (24, "warning", "Limits"),
        ):
            b += f'<span class="r" style="gap:8px">{ic(s, c, px)}{l}</span>'
        b += '</div><div class="r" style="gap:28px;font-size:16px;font-weight:500">'
        for px, c, l in (
            (16, "download", "Download"),
            (16, "settings", "Settings"),
            (20, "calendar", "Date"),
            (20, "copy", "Copy"),
        ):
            b += f'<span class="r" style="gap:8px">{ic(s, c, px)}{l}</span>'
        b += "</div></div>"
    w(f"text-{th}", th, b)


text("light")
text("dark")


def weights(th):
    b = "<h1>One drawing (Lucide), at 20 px, with strokes of 1 to 2.25 px</h1>"
    rows = [
        ("font:400 18px/28px Inter", "Inter 400, 18 px"),
        ("font:500 16px/24px Inter", "Inter 500, 16 px"),
        ("font:400 18px/28px &quot;JetBrains Mono&quot;", "JetBrains Mono 400"),
        ("font:400 18px/28px Literata", "Literata 400, 18 px"),
    ]
    for st in (1, 1.25, 1.5, 1.75, 2, 2.25):
        b += f'<div class="r" style="height:56px;border-bottom:1px solid var(--color-border-structure)"><span style="width:120px" class="s">{st} px</span>'
        for f, l in rows:
            b += (
                f'<span class="r" style="gap:8px;width:310px;{f}">'
                + ic("lucide", "file", 20, st * 24 / 20)
                + ic("lucide", "lock", 20, st * 24 / 20)
                + l
                + "</span>"
            )
        b += "</div>"
    w(f"weights-{th}", th, b)


weights("light")
weights("dark")
b = ""
for st, l, lh in (
    ("font:400 18px/28px Inter", "Inter Hx", 20),
    ("font:400 18px/28px &quot;JetBrains Mono&quot;", "Mono Hx", 20),
    ("font:400 18px/28px Literata", "Literata Hx", 20),
    ("font:500 59px/72px Barlow", "Barlow Hx", 59),
):
    z = 6 if lh == 20 else 2
    b += f'<div style="height:{190 if z == 6 else 170}px"><div class="r" style="transform:scale({z});transform-origin:0 0;gap:6px;{st};width:max-content">{ic("lucide", "info", lh)}<span style="background:linear-gradient(var(--color-border-structure),var(--color-border-structure)) 0 50%/100% .35px no-repeat">{l}</span></div></div>'
w("align", "light", b)
b = '<div style="display:grid;grid-template-columns:repeat(6,1fr);gap:20px 16px">'
for s, n in SETS:
    b += f'<div><div class="r" style="gap:10px;height:104px">{ic(s, "arrow-right", 96)}{ic(s, "calendar", 96)}</div><div style="font-size:16px;line-height:24px">{n}</div></div>'
w("details", "light", b + "</div>")
