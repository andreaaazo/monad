# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import json

D = json.load(open("../kit/data.json"))
beds = D["beds"]
LIC = "<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->\n<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->\n"


def srt(w, k):
    return sorted([b[w][k] for b in beds], reverse=True)


def path(vals, top, w, row, cls):
    d = "M0 0"
    for i, v in enumerate([v for v in vals if v]):
        x = round(w * v / top, 2)
        d += f"H{x:g}V{(i + 1) * row:g}"
    if cls == "other":
        i = f"o{sum(map(ord, d))}-{len(d)}"
        return f'<clipPath id="{i}"><path d="{d}H0Z"/></clipPath><path class="other" clip-path="url(#{i})" d="{d}H0"/>'
    return f'<path class="{cls}" d="{d}H0Z"/>'


def garden(k, top, w, row, y, label):
    c, t = srt("soil", k), srt("timer", k)
    return f'<svg class="mass" data-part="shape" style="--y:{y}px" viewBox="0 0 {w} {24 * row}" width="{w}" height="{24 * row}" role="img" aria-label="{label}">{path(c, top, w, row, "first")}<g transform="translate(0 {12 * row})">{path(t, top, w, row, "other")}</g></svg>'


def cross(k, top, w, row, y, mean):
    c = srt("soil", k)
    n = sum(v >= mean for v in c)
    return round(w * mean / top, 1), y + n * row


def vals(k):
    return ", ".join(map(str, srt("soil", k))), ", ".join(
        map(str, srt("timer", k))
    )


def page(title, css, body, attrs='data-theme="light"'):
    return f'<!doctype html>\n{LIC}<html lang="en" {attrs}>\n<head><meta charset="utf-8"><title>{title}</title>\n<link rel="stylesheet" href="route.css">\n<style>{css}</style></head>\n<body><main class="piece">\n{body}\n</main></body></html>\n'


SL = ":root { --w: 1920px; --h: 1080px; } .node { --d: 44px; --ring: 4px; }"


def slide(o):
    row = 45
    k = o["k"]
    x, y = cross(k, o["top"], 1920, row, 0, o["mean"])
    c, t = vals(k)
    u = o["unit"]
    foot = "secondary"
    alt = f"Two masses that start at the left edge, twelve steps each, one step for each bed, longest first. The slide is {o['top']} {u} wide. Controller, {u} a bed: {c}; mean {o['cm']}. Timer: {t}; mean {o['tm']}."
    b = [
        garden(k, o["top"], 1920, row, 0, alt),
        f'<h1 class="claim" data-part="claim" data-one style="--y:90px">{o["claim"]}</h1>',
        f'<p class="words" data-part="proof" style="--y:90px">{"<br>".join(o["proof"])}</p>',
        f'<i class="node" style="--x:{x}px;--y:{y}px"></i>',
        f'<p class="words secondary" style="--y:279px">{"<br>".join(o["more"])}</p>',
        f'<p class="label on-first" style="--y:482px">Controller: {o["cm"]} {u}</p>',
        f'<p class="label" style="--y:572px">Timer: {o["tm"]} {u}</p>',
        f'<p class="words side {foot}" style="--y:928px">This slide is {o["top"]} {u} wide.<br>Each step is one bed, longest first; the dot marks {o["cm"]}, the mean.</p>',
        f'<p class="words {foot}" style="--y:766px">One garden, one summer,<br>sandy soil.</p>',
        f'<p class="words {foot}" data-part="sample" style="--y:874px">Sample: invented data</p>',
        f'<p class="words {foot}" data-part="method" style="--y:928px"><code>monad.example/garden</code></p>',
        f'<p class="words name " data-part="name" style="--y:982px">Monad, Andrea Zorzi</p>',
    ]
    return page(o["title"], SL, "\n".join(b))


W = dict(
    k="litres",
    win=1,
    unit="litres",
    top=502,
    mean=D["water"]["soil"],
    cm="304",
    tm="478",
    claim="36% less",
    title="Better: less water",
    proof=[
        "water a bed when the soil",
        "decides: 304 litres, against",
        "478 with the timer.",
    ],
    more=[
        "Over 60 days, all 12 pairs",
        "used less. 95% interval",
        "of the saving: 33 to 40%.",
    ],
)
L = dict(
    k="dryDays",
    win=0,
    unit="days",
    top=20,
    mean=D["dry"]["soil"],
    cm="9.6",
    tm="5.3",
    claim="4.3 days",
    title="Worse: more days with the soil too dry",
    proof=[
        "more with the soil too dry:",
        "9.6 a bed, against 5.3 with",
        "the timer, of 60.",
    ],
    more=[
        "Worse in 10 of the 12 pairs.",
        "95% interval: 0.8 to 7.4 more.",
        "Too dry: under 14% of water.",
    ],
)
open("slide-2.html", "w").write(slide(W))
open("slide-3.html", "w").write(slide(L))
cut = 1200 * D["water"]["soil"] / 478
cov = page(
    "36% less water than a timer, in one garden",
    ":root { --w: 1200px; --h: 630px; --t: 56px; --lh: 84px; --side: 48px; --axis: 810px; --n: 2; } .words { font-weight: 500; } .label { font-weight: 600; } .label.two { left: 404px; line-height: 84px; } .node { --d: 44px; --ring: 5px; }",
    f"""<svg class="mass" data-part="shape" viewBox="0 0 1200 420" width="1200" height="420" role="img" aria-label="Two lengths that start at the left edge. The cover is 478 litres wide: the timer gives a bed 478 litres, and is as wide as the cover. The controller gives 304, and stops at 64% of the width."><path class="first" d="M0 0H{cut:.2f}V210H0Z"/><clipPath id="o"><path d="M0 210H1200V420H0Z"/></clipPath><path class="other" clip-path="url(#o)" d="M0 210H1200V420H0"/></svg>
<h1 class="claim" data-part="claim" data-one style="--y:42px">36%</h1>
<p class="label two on-first" style="--y:42px">Controller<br>304 litres</p>
<p class="words" data-part="proof" style="--y:42px">less water<br>than a timer</p>
<i class="node" style="--x:{cut:.1f}px;--y:146px"></i>
<p class="label two" style="--y:252px">Timer<br>478 litres</p>
<p class="words" style="--y:252px">60 days,<br>one garden</p>
<p class="words side" data-part="sample" style="--y:462px">24 beds. Sample: invented data</p>
<p class="words side" data-part="method" style="--y:546px"><code>monad.example/garden</code></p>
<p class="words name" data-part="name" style="--y:546px;left:auto;right:48px">Monad</p>""",
    'data-theme="dark" data-context="brand"',
)
open("cover.html", "w").write(cov)
s1 = page(
    "A controller that waters a garden by what the soil measures",
    SL + " .art { width: 1216px; } .art img { height: 1080px; left: -330px; }",
    """<div class="art" data-art><img src="../kit/artwork/wallpaper-monogram.png" alt=""></div>
<h1 class="title" data-part="claim" data-one style="--y:90px">A controller that<br>waters a garden<br>by what the soil<br>measures</h1>
<p class="words secondary" style="--y:392px">Against a timer, in 24 beds</p>
<p class="words secondary" data-part="sample" style="--y:928px">Sample: invented data</p>
<p class="words name" data-part="name" style="--y:982px">Monad, Andrea Zorzi</p>""",
    'data-theme="dark" data-context="brand"',
)
open("slide-1.html", "w").write(s1)
R = 20
c, t = vals("litres")
cd, td = vals("dryDays")
wx, wy = cross("litres", 502, 794, R, 0, D["water"]["soil"])
S = 10
Y0 = 528
pg = page(
    "A controller that waters a garden by what the soil measures: 36% less water, and drier soil",
    """@page { size: A4; margin: 0; } :root { --w: 794px; --h: 1123px; --t: 16px; --lh: 24px; --side: 40px; --axis: 536px; --n: 3; --rim: 4px; } .node { --d: 20px; --ring: 2px; } .small { --n: 2; } .on-other { font-weight: 600; } .block { text-box: trim-both cap alphabetic; top: var(--y); left: var(--side); width: 456px; } h2 { font: 500 24px/30px "Barlow", sans-serif; text-box: trim-both cap alphabetic; white-space: nowrap; top: var(--y); left: var(--side); } h2.at { left: var(--axis); }""",
    f"""<figure>{garden("litres", 502, 794, R, 0, f"Two masses that start at the left edge, twelve steps each, one step for each bed, longest first. The page is 502 litres wide. Controller, litres a bed: {c}; mean 304. Timer: {t}; mean 478.")}</figure>
<h1 class="claim" data-part="claim" data-one style="--y:64px">36% less</h1>
<p class="words" data-part="proof" style="--y:64px">water a bed when the soil<br>decides: 304 litres, against<br>478, over 60 days.</p>
<i class="node" style="--x:{wx}px;--y:{wy}px"></i>
<p class="words" style="--y:154px">All 12 pairs used less.<br>95% interval: 33 to 40%.</p>
<p class="label on-first" style="--y:214px">Controller: 304 litres</p>
<p class="label" style="--y:254px">Timer: 478 litres</p>
<p class="words side" style="--y:424px">This page is 502 litres wide.<br>Each step is one bed, longest first; the dot marks 304.</p>
<figure>{garden("dryDays", 20, 794, S, Y0, f"The same drawing for the days with the soil too dry. Here the page is 20 days wide. Controller, days a bed: {cd}; mean 9.6. Timer: {td}; mean 5.3.")}</figure>
<h2 class="claim small" style="--y:{Y0 + 24}px">4.3 days</h2>
<p class="words" style="--y:{Y0 + 24}px">more with the soil too dry:<br>9.6 a bed, against 5.3.</p>
<p class="label on-first" style="--y:{Y0 + 96}px">Controller: 9.6 days</p>
<p class="label" style="--y:{Y0 + 124}px">Timer: 5.3 days</p>
<p class="words" style="--y:{Y0 + 156}px">Of 60 days. Worse in 10 of<br>the 12 pairs. 95% interval:<br>0.8 to 7.4 days more.</p>
<p class="words side" style="--y:{Y0 + 228}px">Here the page is 20 days wide.</p>
<h2 style="--y:822px">How it was measured</h2>
<p class="block" data-part="method" style="--y:860px">24 beds of 2 square metres, in 12 pairs of neighbours with the same plants. A coin chose which bed of each pair got the controller. The timer gives 8 litres every morning at six. The controller measures the soil at six, and gives 11 litres when it holds under 17% of water. A meter on each bed counted the litres, from 1 June to 30 July 2026, with eight hot days from 7 to 14 July. The interval comes from 10,000 draws of the 12 pairs. Too dry means under 14% of water at the end of the day.</p>
<h2 class="at" style="--y:822px">How far it holds</h2>
<p class="words" style="--y:860px">One garden, one summer,<br>sandy soil. It says nothing<br>of other soils, nor of the<br>harvest.</p>
<p class="words" data-part="sample" style="--y:1004px">Sample: invented data<br><code>monad.example/garden</code></p>
<p class="words name" data-part="name" style="--y:1052px">Monad, Andrea Zorzi</p>""",
)
open("page.html", "w").write(pg)
br = page(
    "Monad, the open field",
    ":root { --w: 2048px; --h: 1152px; --axis: 1090px; } .art { width: 1010px; } .art img { left: 0; top: 0; width: 2048px; height: 1152px; }",
    """<div class="art" data-art><img src="../kit/artwork/wallpaper-openfield.png" alt=""></div>
<h1 class="title" data-part="name" style="--y:1018px">Monad</h1>""",
    'data-theme="dark" data-context="brand"',
)
open("brand.html", "w").write(br)


def lerp(p):
    o = ""
    for who, cls, y in (("soil", "first", 0), ("timer", "other", 60)):
        a = [v / 502 for v in srt(who, "litres")]
        b = [v / 20 for v in srt(who, "dryDays")]
        m = [round(q + (r - q) * p, 4) for q, r in zip(a, b)]
        o += f'<g transform="translate(0 {y})">{path(m, 1, 213, 5, cls)}</g>'
    ma = D["water"]["soil"] / 502
    mb = D["dry"]["soil"] / 20
    yy = 25 + (30 - 25) * p
    x = 213 * (ma + (mb - ma) * p)
    return f'<svg viewBox="0 0 213 120" width="213" height="120" aria-hidden="true">{o}<circle cx="{x:.1f}" cy="{yy:.1f}" r="4" class="dot"/></svg>'


st = page(
    "Stylescape: the piece is the ruler",
    """:root { --w: 1920px; --h: 1080px; } .tile { left: var(--x); top: var(--y); display: block; } .on-field { left: 1696px; top: 256px; }
.stills { --rim: 3px; left: 640px; top: 960px; display: flex; width: 640px; } .stills svg { flex: none; background: var(--color-surface-page); } .dot { fill: var(--color-data-series-1); stroke: var(--color-surface-page); stroke-width: 1.5; }
.thesis { font: 400 54px/67.5px "Literata", serif; } .claim-role { font: 500 54px/54px "Barlow", sans-serif; } .roles { left: 688px; top: 760px; font-size: 27px; line-height: 40.5px; } .voice { left: 1328px; top: 936px; font-size: 27px; line-height: 40.5px; }""",
    f"""<h1 class="thesis words" data-voice="thesis" data-one style="left:1328px;--y:744px">The piece<br>is the ruler.</h1>
<img class="tile" style="--x:0;--y:0" src="out/slide-2.png" width="1280" height="720" alt="The better result: 36% less water a bed, each bed drawn as its own length from the left edge.">
<img class="tile" style="--x:0;--y:720px" src="out/slide-3.png" width="640" height="360" alt="The worse result, in the same places: 4.3 days more with the soil too dry.">
<img class="tile" style="--x:1280px;--y:0" src="out/field-wide.png" width="640" height="360" alt="The new field: lines that start at the left edge, gather on a stepped front, and stop.">
<img class="tile" style="--x:1280px;--y:360px" src="out/cover.png" width="640" height="336" alt="The cover: 36% less water than a timer in one garden.">
<img class="tile" style="--x:1649px;--y:696px" src="out/page.png" width="271" height="384" alt="The A4 page.">
<p class="roles">Barlow says the claim, on the mass.<br>Inter proves it past the cut, at 67.5%.<br><code>JetBrains Mono, the address.</code><br><span data-voice="thesis" style="font-family:Literata">Literata, the thesis.</span></p>
<div class="stills" role="img" aria-label="Three stills of the motion: the litres of slide 2, halfway, the days of slide 3. Each bed slides along the left edge to its new length; no word moves." data-theme="light">{lerp(0)}{lerp(0.5)}{lerp(1)}</div>
<p class="voice">This slide is<br>20 days wide.</p>""",
    'data-theme="dark" data-context="brand"',
)
open("stylescape.html", "w").write(st)
