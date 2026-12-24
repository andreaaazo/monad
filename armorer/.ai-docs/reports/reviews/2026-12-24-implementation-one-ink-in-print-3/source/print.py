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

browser, pipe_folder, sheet, readme, out = sys.argv[1:]
sys.path.insert(0, pipe_folder)
from pipe import Pipe  # noqa: E402  the folder of the script comes from its arguments

out = pathlib.Path(out).resolve()
out.mkdir(parents=True, exist_ok=True)
css = pathlib.Path(sheet).read_text()
STATES = ("error", "warning", "success", "info")
LINES = " ".join(re.findall(r"--color-state-.*light-dark\(.*;", css))
KEPT = (
    '@layer armorer.paper { @media print { :root, [data-context="brand"] {'
    f" {LINES} }} }} }}"
)
RULE = next(
    block
    for block in re.findall(
        r"```css\n(.*?)```", pathlib.Path(readme).read_text(), re.S
    )
    if ".part {" in block
)
BASE = (
    "@page { size: 400px 540px; margin: 0 } body { margin: 0; font: 700 20px/30px sans-serif }"
    " p { margin: 0; height: 30px }"
    " .part { --color-text-primary: #fff; background: #102a6b }"
)
COLOR = ".part { color: var(--color-text-primary) }"
OWN = (
    ".part { --color-state-error: #ffc9c2; --color-state-warning: #f3dca0;"
    " --color-state-success: #b5e3c0; --color-state-info: #d0d8ff }"
)
ON_SCREEN = f"@media screen {{ {OWN} }}"


def words():
    shown = [(state, f"color: var(--color-state-{state})") for state in STATES]
    shown += [("text", "color: var(--color-text-primary)"), ("words", "")]
    return "".join(
        f'<p style="{style}">███ {word}</p>' for word, style in shown
    )


def page(after, before=""):
    parts = "".join(
        f"<div{place}>{words()}</div>"
        for place in ("", ' class="part"', ' data-context="brand"')
    )
    return (
        '<!doctype html><html lang="en"><meta charset="utf-8"><title>Print</title>'
        f"<style>{before}</style><style>{css}</style><style>{BASE}{after}</style>{parts}</html>"
    )


CASES = {
    "page, the text agreed": page(COLOR + OWN + RULE),
    "page, the text now": page(COLOR + ON_SCREEN + RULE),
    "slides, the text agreed, the rule before the link": page(
        COLOR + OWN + KEPT, RULE
    ),
    "slides, the text now, the rule first": page(COLOR + OWN + RULE + KEPT),
    "slides, the text now, the rule last": page(COLOR + OWN + KEPT + RULE),
    "page, the text agreed, no color": page(OWN + RULE),
}


def printed(pipe, number, text, grounds):
    file = out / f"{number}-{grounds}.html"
    file.write_text(text)
    target = pipe.call("Target.createTarget", url="about:blank")["targetId"]
    session = pipe.call("Target.attachToTarget", targetId=target, flatten=True)[
        "sessionId"
    ]
    pipe.call("Page.navigate", session, url=file.as_uri())
    ready = f"location.pathname.endsWith('/{file.name}') && document.readyState === 'complete'"
    while not pipe.call("Runtime.evaluate", session, expression=ready)[
        "result"
    ]["value"]:
        time.sleep(0.02)
    paper = file.with_suffix(".pdf")
    made = pipe.call(
        "Page.printToPDF",
        session,
        printBackground=grounds,
        preferCSSPageSize=True,
    )
    paper.write_bytes(base64.b64decode(made["data"]))
    seen = file.with_suffix("")
    subprocess.run(
        ["pdftoppm", "-q", "-r", "96", "-png", "-singlefile", paper, seen],
        check=True,
    )
    return Image.open(f"{seen}.png").convert("RGB")


pipe = Pipe(browser, out / "profile")
pictures = []
try:
    for number, (name, text) in enumerate(CASES.items()):
        bare, whole = (
            printed(pipe, number, text, grounds) for grounds in (False, True)
        )
        pictures.append(bare)
        print(f"{name}; with the grounds asked, the same part:", end=" ")
        part = (0, 180, 400, 360)
        print(bare.crop(part).tobytes() == whole.crop(part).tobytes())
        for place, top in (("page", 0), ("part", 180), ("brand", 360)):
            inks = [
                bare.getpixel((20, top + 16 + 30 * row)) for row in range(6)
            ]
            print(f"  {place}: ground {bare.getpixel((390, top + 20))}, {inks}")
finally:
    pipe.close()
joined = Image.new("RGB", (4 * 424 - 24, 540), "#8a8890")
for place, picture in enumerate(pictures[:4]):
    joined.paste(picture, (424 * place, 0))
joined.save(out / "printed.png", optimize=True)
