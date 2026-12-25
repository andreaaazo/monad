# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Writes two pages: Delete outside its confirmation, and the violet and the ember beside the states.

Copy it as draw_step.py beside draw.py of the report of the chromatic steps, in the folder that its README.md prepares.
"""

import json
import pathlib

from draw import DELETE, OWN, F, page, sign

T = pathlib.Path(__file__).parent
CSS = """
.elsewhere{width:max-content;padding:12px;background:var(--color-surface-page)}
.btn.away:enabled{border-color:var(--color-state-error)}
.btn.away:enabled:hover{border-color:var(--color-state-error)}
.btn.away:enabled:active{padding:0 calc(var(--space-within) - var(--edge-active));border:var(--edge-active) solid var(--color-action-destructive-pressed);background:var(--color-action-destructive-pressed);color:var(--color-text-inverse);outline:var(--pressed) double var(--color-text-inverse);outline-offset:calc(-1*(var(--pressed) + var(--edge-gap)))}
@media (forced-colors:active){.btn.away:enabled:active{forced-color-adjust:none;border-color:Highlight;background:Highlight;color:HighlightText;outline-color:HighlightText}}
"""
page(
    "elsewhere",
    "Delete outside its confirmation",
    '<div class="elsewhere" id="acts"><button class="btn away" id="gone" type="button">Delete these results</button></div>',
    DELETE + CSS,
)
STATES = {
    "rest": [],
    "hover": [{"hover": "#gone"}],
    "pressed": [{"press": "#gone"}],
}
jobs = []
for mode in ("light", "dark", "forced", "forced-dark"):
    job = {
        "h": 300,
        "name": f"_{mode}",
        "page": "out/elsewhere.html",
        "series": [
            {"clip": "#acts", "name": f"{mode}-{s}", "steps": steps}
            for s, steps in STATES.items()
        ],
        "shot": False,
        "theme": "dark" if "dark" in mode else "light",
        "w": 620,
        "wait": 300,
    }
    if "forced" in mode:
        job["forced"] = True
    jobs.append(job)

HUES = (
    ("299", "Violet, 299", ("71", "#B184FF")),
    ("274", "Flux Blue, 274", ("62", "#7883B2")),
    ("59", "Ember, 59", ("66", "#BF8557")),
    ("80", "Warning, 80", None),
    ("27", "Error, 27", None),
)
LOOK = """
.page{padding:0!important}.fam{width:1390px;padding:28px;display:grid;row-gap:6px}
.row{position:relative;height:72px}.h{position:absolute;top:10px;font:var(--label)}
.row i{position:absolute;top:2px;width:40px;height:40px}.row i.on{outline:2px solid var(--color-text-primary);outline-offset:2px}
.row i.brand{top:8px;width:28px;height:28px;margin-left:6px;border-radius:50%;outline:4px solid var(--color-surface-page)}
.row b{position:absolute;top:47px;width:40px;text-align:center;font:var(--label);color:var(--color-text-secondary);font-weight:400}.row b.on{color:var(--color-text-primary);font-weight:500}
.words{display:grid;grid-template-columns:repeat(3,max-content);column-gap:56px;margin-top:10px}.words p{margin:0;font:var(--label);font-size:18px;line-height:28px}
"""
ALL = {
    **OWN,
    **{k: v for k, v in F.items() if k != "27.88"},
}
at = lambda s: 150 + (int(s) - 18) * 15.2


def hues(theme):
    body = ""
    for h, label, brand in HUES:
        cells = ""
        for name, step in ALL.items():
            hue, s = name.split(".")
            if hue != h:
                continue
            kind = ' class="on"' if step.get("signed") else ""
            cells += f'<i{kind} style="left:{at(s):.0f}px;background:{step["hex"]}"></i><b{kind} style="left:{at(s):.0f}px">{s}</b>'
        if brand:
            s, colour = brand
            cells += f'<i class="brand" style="left:{at(s):.0f}px;background:{colour}"></i>'
        body += f'<div class="row"><span class="h">{label}</span>{cells}</div>'
    light = theme == "light"
    said = (
        ("Warning, as signed", ALL["80.45" if light else "80.84"]["hex"]),
        (
            "The ember nearest to it",
            ALL["59.47" if light else "59.84"]["hex"],
        ),
        ("Error, as signed", ALL["27.47" if light else "27.84"]["hex"]),
    )
    words = "".join(
        f'<p style="color:{colour}">{sign("error" if what.startswith("Error") else "warning")} {what}</p>'
        for what, colour in said
    )
    return (
        f'<div class="fam" data-theme="{theme}"><h2 class="heading">If the violet and the ember had a family too</h2>{body}'
        '<p class="label">The number is the lightness. A ring: a role takes the step. A disc: a colour of the brand. Violet 74, 84 and 92 are a little duller than the rule asks, or sRGB would not hold them.</p>'
        f'<div class="words">{words}</div></div>'
    )


page(
    "violet-ember",
    "The violet and the ember",
    hues("light") + hues("dark"),
    LOOK,
)
jobs.append(
    {
        "full": True,
        "h": 900,
        "name": "violet-and-ember",
        "page": "out/violet-ember.html",
        "theme": "light",
        "w": 1390,
        "wait": 300,
    }
)
(T / "space/trials/step.json").write_text(json.dumps(jobs, indent=2))
