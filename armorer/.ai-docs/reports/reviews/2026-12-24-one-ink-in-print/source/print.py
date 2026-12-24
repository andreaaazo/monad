# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import base64
import pathlib
import re
import subprocess
import sys
import time

from PIL import Image

browser, pipe_folder, sheet, now, fixed, out = sys.argv[1:]
sys.path.insert(0, pipe_folder)
from pipe import Pipe  # noqa: E402  the folder of the script comes from its arguments

out = pathlib.Path(out)
out.mkdir(parents=True, exist_ok=True)
css = pathlib.Path(sheet).read_text()
STATES = ("error", "warning", "success", "info")
LINES = " ".join(re.findall(r"--color-state-.*light-dark\(.*;", css))
KEPT = f'@media print {{ :root, [data-context="brand"] {{ {LINES} }} }}'
BASE = (
    "@page { size: 400px 480px; margin: 0 } body { margin: 0; font: 700 20px/30px sans-serif }"
    " p { margin: 0; height: 30px }"
    " .part { --color-text-primary: #fff; background: #102a6b; color: var(--color-text-primary) }"
)
OWN = (
    ".part { --color-state-error: #ffc9c2; --color-state-warning: #f3dca0;"
    " --color-state-success: #b5e3c0; --color-state-info: #fff }"
)
EXACT = ".part { print-color-adjust: exact }"


def rule(readme):
    blocks = re.findall(
        r"```css\n(.*?)```", pathlib.Path(readme).read_text(), re.S
    )
    return next(block for block in blocks if ".part {" in block)


def within(layer, text):
    return f"@layer {layer} {{ {text} }}"


def words():
    shown = [(state, f"--color-state-{state}") for state in STATES]
    shown.append(("text", "--color-text-primary"))
    return "".join(
        f'<p style="color: var({name})">███ {word}</p>' for word, name in shown
    )


def page(style, before="", attribute=""):
    parts = "".join(
        f"<div{place}>{words()}</div>" for place in ("", ' class="part"', BRAND)
    )
    return (
        f'<!doctype html><html lang="en"{attribute}><meta charset="utf-8"><title>Print</title>'
        f"<style>{before}</style><style>{css}</style><style>{BASE}{style}</style>{parts}</html>"
    )


BRAND = ' data-context="brand"'
CASES = {
    "page, the README now": (page(rule(now)), False),
    "page, the fix": (page(rule(fixed)), False),
    "slide, the README now": (page(EXACT + KEPT), False),
    "slide, the fix": (
        page(OWN + within("armorer.paper", KEPT) + rule(fixed)),
        False,
    ),
    "a state of the part, the README now": (
        page(EXACT + OWN + rule(now)),
        False,
    ),
    "a state of the part, the fix": (page(OWN + rule(fixed)), False),
    "page, no rule for the part": (page(""), False),
    "screen, all Brand, a rule in armorer.context before the link": (
        page("", within("armorer.context", KEPT), BRAND),
        True,
    ),
    "screen, all Brand, a rule in armorer.paper before the link": (
        page("", within("armorer.paper", KEPT), BRAND),
        True,
    ),
    "screen, all Brand, the sheet alone": (page("", attribute=BRAND), True),
}


def image(pipe, number, name, text, on_screen):
    file = out / f"{number}.html"
    file.write_text(text)
    target = pipe.call("Target.createTarget", url="about:blank")["targetId"]
    session = pipe.call("Target.attachToTarget", targetId=target, flatten=True)[
        "sessionId"
    ]
    pipe.call("Page.navigate", session, url=file.resolve().as_uri())
    ready = f"location.pathname.endsWith('/{number}.html') && document.readyState === 'complete'"
    while not pipe.call("Runtime.evaluate", session, expression=ready)[
        "result"
    ]["value"]:
        time.sleep(0.02)
    made = out / f"{number}.png"
    if on_screen:
        clip = {"x": 0, "y": 0, "width": 400, "height": 480, "scale": 1}
        shot = pipe.call("Page.captureScreenshot", session, clip=clip)
        made.write_bytes(base64.b64decode(shot["data"]))
    else:
        printed = pipe.call(
            "Page.printToPDF",
            session,
            printBackground=False,
            preferCSSPageSize=True,
        )
        paper = out / f"{number}.pdf"
        paper.write_bytes(base64.b64decode(printed["data"]))
        subprocess.run(
            [
                "pdftoppm",
                "-q",
                "-r",
                "96",
                "-png",
                "-singlefile",
                paper,
                made.with_suffix(""),
            ],
            check=True,
        )
    seen = Image.open(made).convert("RGB")
    print(name)
    for place, top in (("page", 0), ("part", 150), ("brand", 300)):
        inks = [seen.getpixel((20, top + 16 + 30 * row)) for row in range(5)]
        print(
            f"  {place}: ground {seen.getpixel((390, top + 20))}, inks {inks}"
        )
    return seen


pipe = Pipe(browser, out.resolve() / "profile")
try:
    pictures = [
        image(pipe, number, name, *case)
        for number, (name, case) in enumerate(CASES.items())
    ]
finally:
    pipe.close()
joined = Image.new("RGB", (4 * 424 - 24, 300), "#8a8890")
for place, picture in enumerate(pictures[:4]):
    joined.paste(picture.crop((0, 0, 400, 300)), (424 * place, 0))
joined.save(out / "printed.png", optimize=True)
