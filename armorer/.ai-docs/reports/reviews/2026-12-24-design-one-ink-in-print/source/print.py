# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import base64
import fcntl
import json
import os
import pathlib
import subprocess
import sys
import time

from PIL import Image, ImageOps

browser, signs, before, after, out = sys.argv[1:]
out = pathlib.Path(out).resolve()
out.mkdir(parents=True, exist_ok=True)
WORDS = {
    "error": "Not loaded: the file was not found.",
    "warning": "Not compared: 3 runs of 30 have no time.",
    "success": "Loaded: 30 runs of 30.",
    "info": "Shown: runs made on the same day.",
}
EDGES = {
    "at rest": "border-control",
    "pressed": "border-control-pressed",
    "in error": "state-error",
    "with a warning": "state-warning",
    "right": "state-success",
}


def state(name, words):
    sign = pathlib.Path(signs, f"{name}.svg").read_text()
    return f'<p style="color: var(--color-state-{name}); font-weight: 600">{sign}{words}</p>'


states = "".join(state(name, words) for name, words in WORDS.items())
edges = "".join(
    f'<p class="field" id="{role}" style="border-color: var(--color-{role})">A field {title}</p>'
    for title, role in EDGES.items()
)
PAGE = f"""<p>The words of the page.</p>{states}{edges}
<div id="part" style="color: #1a4fa0"><p>A part whose words have an ink of their own.</p>
{state("error", WORDS["error"])}</div>"""
SLIDE = f"<p>A slide, exported as a PDF.</p>{states}"
STYLE = """body { margin: 0; font: 400 18px/28px Inter }
p { margin: 0 0 6px }
svg { inline-size: 1em; block-size: 1em; margin-inline-end: 0.4444em; vertical-align: -0.125em }
.field { border: 1px solid; padding: 2px 8px }
"""
ASK = """JSON.stringify(Object.fromEntries([
  ...[...document.querySelectorAll(".field")].map((e) => [e.id, getComputedStyle(e).borderTopColor]),
  ...[...document.querySelectorAll("#part p")].map((e, i) => [["part, its words", "part, its error"][i], getComputedStyle(e).color]),
]))"""


class Pipe:
    def __init__(self):
        theirs, ours = os.pipe()
        reply, answer = os.pipe()
        theirs, answer = (
            fcntl.fcntl(end, fcntl.F_DUPFD, 50) for end in (theirs, answer)
        )
        self.program = subprocess.Popen(
            [
                browser,
                "--no-sandbox",
                "--remote-debugging-pipe",
                f"--user-data-dir={out}/profile",
                "about:blank",
            ],
            preexec_fn=lambda: (os.dup2(theirs, 3), os.dup2(answer, 4)),
            close_fds=False,
            stderr=subprocess.DEVNULL,
        )
        self.ours, self.reply, self.count = ours, os.fdopen(reply, "rb"), 0

    def call(self, method, session=None, **given):
        self.count += 1
        message = {"id": self.count, "method": method, "params": given}
        if session:
            message["sessionId"] = session
        os.write(self.ours, json.dumps(message).encode() + b"\0")
        while True:
            said = b""
            while not said.endswith(b"\0"):
                said += self.reply.read(1)
            said = json.loads(said[:-1])
            if said.get("id") == self.count:
                return said["result"]


def draw(pipe, name, sheet, body, extra, **paper):
    page = out / f"{name}.html"
    page.write_text(
        f'<!doctype html><html lang="en"><meta charset="utf-8"><title>{name}</title>'
        f"<style>{sheet}{STYLE}{extra}</style><body>{body}</body></html>"
    )
    target = pipe.call("Target.createTarget", url=page.as_uri())["targetId"]
    session = pipe.call("Target.attachToTarget", targetId=target, flatten=True)[
        "sessionId"
    ]
    ready = "document.title === " + json.dumps(name) + " && document.readyState"
    while (
        pipe.call("Runtime.evaluate", session, expression=ready)["result"].get(
            "value"
        )
        != "complete"
    ):
        time.sleep(0.05)
    pipe.call("Emulation.setEmulatedMedia", session, media="print")
    seen = pipe.call(
        "Runtime.evaluate", session, expression=ASK, returnByValue=True
    )
    pdf = pipe.call("Page.printToPDF", session, **paper)["data"]
    (out / f"{name}.pdf").write_bytes(base64.b64decode(pdf))
    subprocess.run(
        [
            "pdftoppm",
            "-r",
            "96",
            "-png",
            "-singlefile",
            out / f"{name}.pdf",
            out / name,
        ],
        check=True,
    )
    return json.loads(seen["result"]["value"]), Image.open(
        out / f"{name}.png"
    ).convert("RGB")


def join(pictures, name):
    width = sum(picture.width for picture in pictures) + 16 * (
        len(pictures) - 1
    )
    joined = Image.new("RGB", (width, pictures[0].height), "#8a8890")
    left = 0
    for picture in pictures:
        joined.paste(picture, (left, 0))
        left += picture.width + 16
    joined.save(out / name, optimize=True)


def grey(picture):
    return ImageOps.grayscale(picture).convert("RGB")


old, new = (pathlib.Path(path).read_text() for path in (before, after))
sheets = {
    "before": old,
    "after": new,
    "after, the part sets its state": new
    + "@media print { #part { --color-state-error: #1a4fa0 } }",
    "currentcolor": new.replace(
        "--color-state-error: var(--color-text-primary)",
        "--color-state-error: currentcolor",
    ),
}
pipe = Pipe()
inch = 25.4
sizes = {"paperWidth": 118 / inch, "paperHeight": 140 / inch}
margins = {
    f"margin{side}": 6 / inch for side in ("Top", "Left", "Right", "Bottom")
}
pages, values = {}, {}
for name, sheet in sheets.items():
    values[name], pages[name] = draw(
        pipe, name, sheet, PAGE, "", printBackground=False, **sizes, **margins
    )
slides = [
    draw(
        pipe,
        f"slide-{name}",
        sheets[name],
        SLIDE,
        "@page { size: 480px 270px; margin: 0 } body { padding: 24px }",
        printBackground=True,
        preferCSSPageSize=True,
    )[1]
    for name in ("before", "after")
]
pipe.program.terminate()
pipe.program.wait()
join(
    [
        pages["before"],
        pages["after"],
        grey(pages["before"]),
        grey(pages["after"]),
    ],
    "paper.png",
)
join(slides, "slide.png")
(out / "values.json").write_text(json.dumps(values, indent=2) + "\n")
