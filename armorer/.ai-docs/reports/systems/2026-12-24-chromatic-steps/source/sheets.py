# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Writes the labelled sheets from the shots, and the list that renders them."""

import json, pathlib

T = pathlib.Path(__file__).parent
OUT = T / "space/out"
CSS = (
    "body{margin:0;background:#fff;color:#15161c}.sheet{display:inline-grid;gap:12px;padding:24px;align-items:start}"
    ".sheet h2{font:500 26px/32px Inter;margin:16px 0 0;grid-column:1/-1}.sheet b{font:500 20px/26px Inter}"
    ".sheet img{display:block}.sheet .r{align-self:center;padding-right:12px}"
)


def sheet(name, columns, blocks, theme="light"):
    dark = "body{background:#121319;color:#f0edf1}" if theme == "dark" else ""
    body = ""
    for title, rows in blocks:
        body += f"<h2>{title}</h2><b></b>" + "".join(
            f"<b>{c}</b>" for c in columns
        )
        for label, shots in rows:
            body += f'<b class="r">{label}</b>' + "".join(
                f'<img src="../v/{s}.png">' for s in shots
            )
    (OUT / f"sheet-{name}.html").write_text(
        f'<!doctype html><html lang="en"><meta charset="utf-8"><title>{name}</title><link rel="stylesheet" href="fonts.css">'
        f"<style>{CSS}{dark}.sheet{{grid-template-columns:auto repeat({len(columns)},auto)}}</style>"
        f'<div class="sheet" id="sheet">{body}</div></html>'
    )
    return {
        "h": 2600,
        "name": f"_{name}",
        "page": f"out/sheet-{name}.html",
        "series": [{"clip": "#sheet", "name": name, "steps": []}],
        "shot": False,
        "w": 3200,
        "wait": 400,
    }


STATES = {
    "rest": "At rest",
    "hover": "Under the pointer",
    "pressed": "Pressed",
    "focus": "Focused",
    "focus-hover": "Focused, pointer",
    "focus-pressed": "Focused, pressed",
    "disabled": "Disabled",
}
MODES = (
    ("Light", "light"),
    ("Dark", "dark"),
    ("Forced colours, light", "forced"),
    ("Forced colours, dark", "forced-dark"),
)
rows = lambda kind: [
    (label, [f"delete/{kind}-{mode}-{s}" for s in STATES])
    for label, mode in MODES
]
jobs = [
    sheet(
        "delete",
        list(STATES.values()),
        [
            ("A. Today: one red, and the lines tell the state", rows("lines")),
            (
                "C. With full families: three reds, and the same lines",
                rows("reds"),
            ),
        ],
    )
]
for t in ("light", "dark"):
    jobs.append(
        sheet(
            f"states-{t}",
            ["A. Today", "C. What a tint behind each state adds"],
            [
                (
                    f"The same words in the same places, {t}",
                    [("", [f"use/now-{t}", f"use/more-{t}"])],
                )
            ],
            t,
        )
    )
    three = lambda kind: [
        (
            "",
            [
                f"chart/{kind}-{t}-{v}"
                for v in ("typical", "deuteranopia", "achromatopsia")
            ],
        )
    ]
    jobs.append(
        sheet(
            f"series-{t}",
            [
                "Typical colour vision",
                "Deuteranopia, simulated",
                "No colour, simulated",
            ],
            [
                ("A. Today: four greys", three("now")),
                (
                    "C. With full families: four hues, spread in lightness",
                    three("hues"),
                ),
            ],
            t,
        )
    )
(T / "space/trials/sheets.json").write_text(json.dumps(jobs, indent=2))
