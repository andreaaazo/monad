# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import pathlib
import re
import subprocess
import sys

from PIL import Image

browser, font, sheet, old, new, out = sys.argv[1:]
out = pathlib.Path(out).resolve()
out.mkdir(exist_ok=True)
css = pathlib.Path(sheet).read_text()
STATES = {
    "error": "Not loaded: the file was not found.",
    "warning": "Not compared: 3 runs of 30 have no time.",
    "success": "Loaded: 30 runs of 30.",
    "info": "Shown: runs made on the same day.",
}
STYLE = f"""
@font-face {{ font-family: Inter; font-weight: 100 900; src: url("{pathlib.Path(font).resolve().as_uri()}") }}
@page {{ size: 480px 560px; margin: 24px }}
body {{ font: 500 18px/28px Inter; margin: 0 }}
@media screen {{ body {{ margin: 24px }} }}
p {{ margin: 0 }}
.name {{ font-weight: 400; margin-top: 16px }}
.part {{ --color-text-primary: #fff; background: #102a6b; color: var(--color-text-primary);
  padding: 8px 12px; print-color-adjust: exact }}
.bar {{ display: flex; gap: 3px; height: 16px }}
.bar i {{ print-color-adjust: exact }}
"""
OWN = {
    old: '[data-theme="dark"].own { --color-state-error: #ffc9c2 }',
    new: ".own { --color-state-error: light-dark(#8a423b, #ffc9c2) }",
}


def rules(readme):
    text = pathlib.Path(readme).read_text()
    return "\n".join(re.findall(r"```css\n(.*?)```", text, re.S))


def kept(*own):
    root = re.search(r":root \{\n.*?\}", css, re.S)[0]
    lines = [
        line
        for line in re.findall(r"--color-state-.*;", root)
        if not line.startswith(
            tuple(f"--color-state-{state}:" for state in own)
        )
    ]
    return f'@media print {{ :root, [data-context="brand"] {{ {" ".join(lines)} }} }}'


def without(state, text):
    line = f"    --color-state-{state}: var(--color-text-primary);\n"
    assert text.count(line) == 1
    return text.replace(line, "")


def page(readme, more=""):
    said = "".join(
        f'<p style="color: var(--color-state-{state})">{words}</p>'
        for state, words in STATES.items()
    )
    bar = "".join(
        f'<i style="flex: {size}; background: var(--color-state-{state})"></i>'
        for state, size in zip(STATES, (6, 4, 20, 3))
    )
    return f"""<!doctype html><html lang="en"><meta charset="utf-8"><title>Paper</title>
<style>{css}</style><style>{STYLE}{rules(readme)}{OWN[readme]}{more}</style>
<p class="name">The page</p>{said}<div class="bar">{bar}</div>
<p class="name">A part with an ink of its own</p><div class="part">{said}</div>
<p class="name">A colour of the product, in a chosen dark</p>
<div class="own" data-theme="dark"><p style="color: var(--color-state-error)">Not loaded.</p></div></html>"""


def shown(name, text, screen=False):
    path = out / f"{name}.html"
    path.write_text(text)
    way = [f"--print-to-pdf={out / name}.pdf", "--no-pdf-header-footer"]
    if screen:
        way = [
            f"--screenshot={out / name}.png",
            "--window-size=480,560",
            "--force-device-scale-factor=2",
        ]
    subprocess.run(
        [
            browser,
            "--no-sandbox",
            "--blink-settings=preferredColorScheme=1",
            *way,
            path.as_uri(),
        ],
        check=True,
        capture_output=True,
    )
    if not screen:
        subprocess.run(
            [
                "pdftoppm",
                "-q",
                "-r",
                "192",
                "-png",
                "-singlefile",
                out / f"{name}.pdf",
                out / name,
            ],
            check=True,
        )
    return Image.open(out / f"{name}.png").convert("RGB")


def beside(name, *pictures):
    joined = Image.new(
        "RGB",
        (
            sum(p.width + 24 for p in pictures) - 24,
            max(p.height for p in pictures),
        ),
        "#8a8890",
    )
    left = 0
    for picture in pictures:
        joined.paste(picture, (left, 0))
        left += picture.width + 24
    joined.save(out / f"{name}.png", optimize=True)


def product(rules_of_paper):
    own = ":root { --color-state-error: light-dark(#0050ff, #99bbff) } .part { --color-state-error: #ffc9c2 }"
    said = '<p style="color: var(--color-state-error)">Not loaded: the file was not found.</p>'
    good = '<p style="color: var(--color-state-success)">Loaded: 30 runs of 30.</p>'
    return f"""<!doctype html><html lang="en"><meta charset="utf-8"><title>Paper</title>
<style>{css}</style><style>{STYLE}{own}{rules_of_paper}</style>
<p class="name">An error in a colour of the product</p>{said}{good}
<p class="name">A part with an ink and an error of its own</p><div class="part">{said}{good}</div></html>"""


beside(
    "part",
    shown("before", page(old)),
    shown("after", page(new)),
    shown("kept", page(new, kept())),
    shown("screen", page(new), screen=True),
)
part = rules(new)
beside(
    "own",
    shown("page-all", product(part)),
    shown("page-own", product(without("error", part))),
    shown("pdf-all", product(part + kept())),
    shown("pdf-own", product(kept("error"))),
    shown("own-screen", product(part), screen=True),
)
