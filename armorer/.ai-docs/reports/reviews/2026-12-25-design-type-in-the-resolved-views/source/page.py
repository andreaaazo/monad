# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Prints a page that draws each style of one view in a browser, from the same file.

Arguments: the folder of Armorer, a medium, the scale of the text of the reader.
"""

import json
import sys

folder, medium, scale = sys.argv[1:]
view = {"context": "product", "medium": medium, "theme": "light"}

with open(f"{folder}/tokens/generated/armorer.views.json") as file:
    tokens = next(
        v["tokens"] for v in json.load(file)["views"] if v["input"] == view
    )

faces = (
    ("Inter Variable", "inter/InterVariable.woff2", "100 900"),
    ("Barlow", "barlow/Barlow-Medium.woff2", "500"),
    ("Literata", "literata/Literata[opsz,wght].woff2", "200 900"),
    ("JetBrains Mono", "jetbrains-mono/JetBrainsMono[wght].ttf", "100 800"),
)
print(
    f"<!doctype html><style>html{{font-size:{float(scale) * 100}%}}div{{margin:24px 16px}}"
)
print("span{display:inline-block;white-space:pre}i{display:inline-block}")
for name, path, weight in faces:
    print(
        f"@font-face{{font-family:'{name}';font-weight:{weight};src:url('file://{folder}/fonts/{path}')}}"
    )
print("</style>")

for name, style in tokens.items():
    if not name.startswith("type."):
        continue

    size, space = (
        f"{style[m]['value']}{style[m]['unit']}"
        for m in ("fontSize", "letterSpacing")
    )
    css = f"font:{style['fontWeight']} {size}/{style['lineHeight']} '{style['fontFamily'][0]}';letter-spacing:{space}"
    css += (
        f";font-variant-numeric:{style['figures']}-nums"
        if "figures" in style
        else ""
    )
    css += ";font-variant-ligatures:none" if "ligatures" in style else ""
    css += ";text-box:trim-both cap alphabetic" if "trim" in style else ""
    print(
        f"<div><span id='{name}' style=\"{css}\"><i></i>Hamburg 0123 != 1111\nsecond</span></div>"
    )

print(
    """<script>Promise.all([...document.fonts].map(f => f.load())).then(() => {
  const said = [...document.querySelectorAll("span")].map(e => {
    const box = e.getBoundingClientRect(), base = e.firstChild.getBoundingClientRect().bottom - box.top
    const line = parseFloat(getComputedStyle(e).lineHeight)
    return [MEDIUM, e.id, box.width.toFixed(1), line.toFixed(1), base.toFixed(1)].join(" ")
  })
  document.body.append(Object.assign(document.createElement("pre"), { id: "said", textContent: said.join("|") }))
})</script>""".replace("MEDIUM", json.dumps(medium))
)
