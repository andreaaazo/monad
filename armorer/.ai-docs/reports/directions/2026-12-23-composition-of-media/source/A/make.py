# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The pages of route A, with their shapes drawn from the invented data."""

import json
from pathlib import Path

D = json.loads(Path("../kit/data.json").read_text())
HEAD = """<!doctype html>
<!-- SPDX-FileCopyrightText: 2026 Andrea Zorzi -->
<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<html lang="en" {attrs}>
<head><meta charset="utf-8"><title>{title}</title>
<link rel="stylesheet" href="route.css">
<style>
{css}
</style></head>
<body><main>
{body}
</main></body></html>
"""


def page(name, title, css, body, attrs='data-theme="light"'):
    Path(name).write_text(
        HEAD.format(
            attrs=attrs, title=title, css=css.strip(), body=body.strip()
        )
    )


def beds(
    measure,
    line,
    high,
    left,
    right,
    size,
    wide=0.42,
    slim=0.16,
    gap=4,
    label="",
):
    """12 pairs from zero, ours wide and theirs slim; their mean stands at `line`."""
    mean = D["water" if measure == "litres" else "dry"]["timer"]
    zero = line + high
    step = (right - left - gap) / (11 + wide + slim)
    out = ""
    for i, b in enumerate(D["beds"]):
        x = left + i * step
        h = b["soil"][measure] / mean * high
        out += f'<rect class="bed" x="{x:.1f}" y="{zero - h:.1f}" width="{step * wide:.1f}" height="{h:.1f}"/>'
        h = b["timer"][measure] / mean * high
        if h:
            out += f'<rect class="mark" x="{x + step * wide + gap:.1f}" y="{zero - h:.1f}" width="{step * slim:.1f}" height="{h:.1f}"/>'
    w, h = size
    return f'<svg class="shape" data-part="shape" role="img" aria-label="{label}" width="{w}" height="{h}" viewBox="0 0 {w} {h}">{out}</svg>'


SLIDE = """
html, body { width: 1920px; height: 1080px; }
:root { --t: 36px; --lh: 54px; --hair: 2px; --node: 36px; --n: 4; }
.claim { left: 88px; top: 88px; }
.proof { left: 1136px; top: 88px; }
.node { left: 1066px; top: 244px; }
.line { top: 600px; }
.on, .under { left: 88px; }
.name { left: 88px; top: 966px; }
.key, .foot { left: 470px; white-space: nowrap; }
.key { top: 912px; }
.foot { top: 966px; }
"""


def slide(name, title, claim, proof, labels, key, shape):
    page(
        name,
        title,
        SLIDE,
        f"""
<h1 class="rise claim" data-part="claim" data-one>{claim}</h1><i class="node" data-part="node"></i>
<p class="proof" data-part="proof">{proof}</p>
<i class="line" data-part="line"></i>
{shape}
{labels}
<p class="key">{key}</p>
<p class="name" data-part="name">Monad, Andrea Zorzi</p>
<p class="foot" data-part="method">monad.example/garden. <span data-part="sample">Sample: invented data</span></p>
""",
    )


slide(
    "slide-2.html",
    "Water, the controller against the timer",
    "36% less",
    "water a bed than with the timer,<br>over 60 days. All 12 pairs used less.<br>95% interval: 33 to 40%.<br>One garden, one summer, sandy soil.",
    '<p class="on" style="top:540px">Timer: 478 litres</p><p class="under" style="top:696px">Controller: 304 litres</p>',
    "Each pair of bars is a pair of beds: wide the controller, slim the timer.",
    beds(
        "litres",
        600,
        300,
        470,
        1832,
        (1920, 1080),
        label="Twelve beds with the controller, each from 269 to 367 litres, all under the line of the timer at 478 litres.",
    ),
)
slide(
    "slide-3.html",
    "Dry days, the controller against the timer",
    "4.3 days",
    "more a bed with the soil too dry, of 60.<br>Worse in 10 of the 12 pairs.<br>95% interval: 0.8 to 7.4 days more.<br>One garden, one summer, sandy soil.",
    '<p class="on" style="top:513px">Controller: 9.6 days</p><p class="under" style="top:606px">Timer: 5.3 days</p>',
    "Wide the controller, slim the timer, none at 0 days. Too dry: under 14% of water.",
    beds(
        "dryDays",
        600,
        90,
        470,
        1832,
        (1920, 1080),
        label="Twelve beds with the controller, dry from 5 to 16 days; eleven stand over the line of the timer at 5.3 days.",
    ),
)
page(
    "slide-1.html",
    "Watering by the soil",
    SLIDE
    + """
[data-art] { left: 0; top: 0; width: 1920px; height: 600px; }
[data-art] img { width: 1920px; left: 0; top: -40px; }
.title { left: 88px; top: 650px; font-size: 72px; line-height: 90px; color: var(--color-text-display); }
.what { left: 88px; top: 752px; }
""",
    """
<div data-art><img src="../kit/artwork/wallpaper-openfield.png" alt=""></div>
<i class="line"></i>
<h1 class="title">A garden watered by its soil</h1>
<p class="what">A controller against a timer, on 24 beds for 60 days</p>
<p class="name" data-part="name">Monad, Andrea Zorzi</p>
<p class="foot" style="left:1136px" data-part="sample">Sample: invented data</p>
""",
    'data-theme="dark" data-context="brand"',
)
page(
    "cover.html",
    "36% less water than a timer",
    """
html, body { width: 1200px; height: 630px; }
:root { --t: 56px; --lh: 70px; --hair: 3px; --node: 44px; --n: 2; }
.claim { left: 48px; top: 48px; }
.proof { left: 48px; top: 48px; }
""",
    f"""
<h1 class="rise claim" data-part="claim">36%</h1><i class="node" style="left:355px;top:117px"></i>
<p class="proof" data-part="proof" style="left:424px">less water than a timer:<br>24 beds, 60 days, 1 garden</p>
<i class="line" style="top:288px"></i>
{beds("litres", 288, 130, 577, 1152, (1200, 630), gap=3, label="Twelve beds with the controller, all under the line of the timer.")}
<p style="left:48px;top:214px">Timer: 478 litres</p>
<p style="left:48px;top:319px">Controller:<br>304 litres</p>
<p class="name" style="left:48px;top:524px" data-part="name">Monad</p>
<p style="left:577px;top:454px;white-space:nowrap" data-part="method">monad.example/garden<br><span data-part="sample">Sample: invented data</span></p>
""",
    'data-theme="dark" data-context="brand"',
)
page(
    "page.html",
    "Watering by the soil, against a timer",
    """
@page { size: A4; margin: 0; }
html, body { width: 794px; height: 1123px; }
:root { --t: 16px; --lh: 24px; --hair: 1px; --node: 16px; --n: 4; }
.title { left: 64px; top: 56px; }
.claim { left: 64px; top: 130px; }
.node { left: 503px; top: 200px; }
.proof { left: 541px; top: 130px; }
.line { top: 330px; }
.lab { left: 64px; }
.key { left: 232px; width: 498px; top: 500px; }
dl { left: 64px; top: 576px; width: 666px; display: grid; grid-template-columns: 144px 498px; column-gap: 24px; row-gap: 24px; }
dt { font-weight: 600; }
dd p + p { margin-top: 12px; }
.name, .foot { top: 1040px; }
.name { left: 64px; }
.foot { left: 232px; white-space: nowrap; }
""",
    f"""
<h1 class="title">Watering by the soil, against a timer</h1>
<p class="rise claim" data-part="claim">36% less</p><i class="node"></i>
<p class="proof" data-part="proof">water than the timer:<br>304 litres a bed, not 478.<br>95% interval: 33 to 40%.<br>12 beds each, 60 days.</p>
<i class="line"></i>
{beds("litres", 330, 160, 232, 730, (794, 1123), gap=2, label="Twelve beds with the controller, each from 269 to 367 litres, all under the line of the timer at 478 litres.")}
<p class="lab" style="top:302px">Timer: 478 litres</p><p class="lab" style="top:380px">Controller:<br>304 litres</p>
<p class="key">Each pair of bars is a pair of beds: wide the controller, slim the timer. All 12 pairs used less.</p>
<dl>
<dt>Method</dt><dd data-part="method"><p>24 beds of 2 square metres, in 12 pairs of neighbours with the same plants. A coin chose which bed of each pair got the controller.</p>
<p>The timer gives 8 litres every morning at six. The controller measures the soil at six, and gives 11 litres when it holds under 17% of water. A meter on each bed counted the litres, from 1 June to 30 July 2026, with eight hot days from 7 to 14 July. The interval comes from 10,000 draws of the 12 pairs.</p></dd>
<dt>Where it is worse</dt><dd><p>The soil was too dry, under 14% of water at the end of the day, on 9.6 days a bed against 5.3 with the timer: 4.3 days more. 95% interval: 0.8 to 7.4.</p></dd>
<dt>Limits</dt><dd><p>One garden, one summer, sandy soil. It says nothing of other soils, nor of the harvest.</p></dd>
</dl>
<p class="name" data-part="name">Monad</p>
<p class="foot">Andrea Zorzi. <span data-part="sample">Sample: invented data</span>. monad.example/garden</p>
""",
)
page(
    "brand.html",
    "Monad",
    """
html, body { width: 2048px; height: 1152px; }
:root { --t: 48px; --lh: 60px; --hair: 2px; --node: 40px; --n: 2; }
[data-art] { left: 0; top: 0; width: 2048px; height: 900px; }
[data-art] img { width: 2048px; left: 0; top: -252px; }
.line { top: 900px; }
.name { left: 96px; top: 996px; }
""",
    """
<div data-art><img src="../kit/artwork/wallpaper-monogram.png" alt=""></div>
<i class="line"></i>
<p class="name" data-part="name">Monad</p>
""",
    'data-theme="dark" data-context="brand"',
)


def still(step):
    """Three moments: the line, the beds that stop short of it, the claim."""
    out = '<rect class="rule" x="0" y="90" width="{}" height="2"/>'.format(
        190 if step == 0 else 420
    )
    grow = [0, 0.55, 1][step]
    for i, b in enumerate(D["beds"]):
        h = b["soil"]["litres"] / D["water"]["timer"] * 100 * grow
        out += f'<rect class="bed" x="{180 + i * 19}" y="{190 - h:.1f}" width="11" height="{h:.1f}"/>'
    if step == 2:
        out += '<text class="big" x="20" y="66">36%</text><circle class="dot" cx="144" cy="58" r="8"/>'
    return f'<svg width="420" height="200" viewBox="0 0 420 200" aria-hidden="true">{out}</svg>'


page(
    "stylescape.html",
    "Route A, stylescape",
    """
html, body { width: 1920px; height: 1080px; }
:root { --t: 30px; --lh: 45px; --hair: 2px; --node: 30px; --n: 4; }
.claim { left: 64px; top: 64px; }
.node { left: 872px; top: 190px; }
.proof { left: 930px; top: 64px; }
.line { top: 420px; }
.field { right: 0; top: 0; width: 520px; height: 1080px; }
.field img { width: 520px; left: 0; top: -40px; }
.voice { left: 64px; top: 712px; width: 560px; font: 400 36px/54px "Literata", serif; }
.stills { left: 700px; top: 712px; display: flex; gap: 0; }
.stills svg { width: 210px; height: 100px; background: var(--color-surface-raised); }
.stills svg + svg { margin-left: 16px; }
.rule { fill: var(--color-border-structure); }
.big { font: 500 60px "Barlow"; fill: var(--color-text-display); }
.dot { fill: var(--color-mark-node); stroke: var(--color-mark-ring); stroke-width: 3; }
.roles { left: 700px; top: 850px; width: 680px; }
code { font: 400 30px/45px "JetBrains Mono", monospace; }
""",
    f"""
<div class="field" data-art><img src="out/field-phone.png" alt=""></div>
<h1 class="rise claim" data-part="claim" data-one>36% less</h1><i class="node"></i>
<p class="proof" data-part="proof">water than the timer.<br>All 12 pairs used less.<br>95% interval: 33 to 40%.<br>One garden, one summer.</p>
<i class="line" style="right:520px"></i>
<p style="left:64px;top:370px">Timer: 478 litres</p><p style="left:64px;top:500px">Controller: 304 litres</p>
{beds("litres", 420, 220, 420, 1336, (1400, 1080), label="Twelve beds with the controller, all under the line of the timer.")}
<p class="voice" data-voice="thesis">The line is what you have today. We draw ourselves against it, over or under.</p>
<div class="stills">{still(0)}{still(1)}{still(2)}</div>
<p class="roles">The line is drawn first, the beds stop where they stop, and the claim comes last. The method is at <code>monad.example/garden</code></p>
<p class="name" style="left:64px;top:990px" data-part="name">Monad</p>
<p style="left:700px;top:990px" data-part="sample">Sample: invented data</p>
""",
)
