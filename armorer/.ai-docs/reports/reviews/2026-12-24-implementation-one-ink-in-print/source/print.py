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

from PIL import Image, ImageChops, ImageOps

browser, signs, font, before, after, out = sys.argv[1:]
out = pathlib.Path(out).resolve()
out.mkdir(parents=True, exist_ok=True)
WORDS = {
    "error": "Not loaded: the file was not found.",
    "warning": "Not compared: 3 runs of 30 have no time.",
    "success": "Loaded: 30 runs of 30.",
    "info": "Shown: runs made on the same day.",
}


def state(name, signed=True):
    sign = (
        pathlib.Path(signs, f"{name}.svg").read_text().strip() if signed else ""
    )
    held = "state hung" if signed else "state"
    return f'<p class="{held}" style="color: var(--color-state-{name})">{sign}{WORDS[name]}</p>'


def states(signed=True):
    return "".join(state(name, signed) for name in WORDS)


PAGE = f"""<section><p>The words of the page.</p>{states()}
<p class="field">A field at rest</p>
<p class="field" style="border-color: var(--color-state-error)">A field in error, by its edge alone</p>
<p class="field" style="border-color: var(--color-state-error)">A field in error, with its words</p>
{state("error")}</section>
<section data-theme="dark"><p>The words of a part in a chosen dark.</p>{states()}</section>
<section data-context="brand"><p>The words of a part of Brand.</p>{states(False)}</section>"""
STYLE = f"""@font-face {{ font-family: Inter; font-weight: 100 900; src: url({pathlib.Path(font).resolve().as_uri()}) }}
body {{ margin: 0; font: 400 18px/28px Inter }}
section {{ padding: 10px 16px }}
p {{ margin: 0 0 4px }}
svg {{ inline-size: 1em; block-size: 1em; margin-inline-end: 0.4444em; vertical-align: round((1cap - 1em) / 2, 1px) }}
.state {{ font-weight: 600 }}
.hung {{ padding-inline-start: 1.4444em; text-indent: -1.4444em }}
.field {{ border: 1px solid var(--color-border-control); padding: 2px 8px; margin: 6px 0 }}
"""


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
                "--allow-file-access-from-files",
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
                if "error" in said:
                    raise RuntimeError(f"{method}: {said['error']['message']}")
                return said["result"]


def opened(pipe, name, sheet):
    page = out / f"{name}.html"
    page.write_text(
        f'<!doctype html><html lang="en"><meta charset="utf-8"><title>{name}</title>'
        f"<style>{sheet}{STYLE}</style><body>{PAGE}</body></html>"
    )
    target = pipe.call("Target.createTarget", url=page.as_uri())["targetId"]
    session = pipe.call("Target.attachToTarget", targetId=target, flatten=True)[
        "sessionId"
    ]
    ready = (
        f"document.title === {json.dumps(name)} && document.readyState === 'complete'"
        " && document.fonts.check('600 18px Inter') && [...document.fonts].some((f) => f.status === 'loaded')"
    )
    while not pipe.call("Runtime.evaluate", session, expression=ready)[
        "result"
    ].get("value"):
        time.sleep(0.05)
    return session


def printed(pipe, session, name, grounds=False):
    inch = 25.4
    pdf = pipe.call(
        "Page.printToPDF",
        session,
        printBackground=grounds,
        paperWidth=116 / inch,
        paperHeight=212 / inch,
        marginTop=4 / inch,
        marginBottom=4 / inch,
        marginLeft=4 / inch,
        marginRight=4 / inch,
    )["data"]
    (out / f"{name}.pdf").write_bytes(base64.b64decode(pdf))
    subprocess.run(
        [
            "pdftoppm",
            "-q",
            "-r",
            "144",
            "-png",
            "-singlefile",
            out / f"{name}.pdf",
            out / name,
        ],
        check=True,
    )
    return Image.open(out / f"{name}.png").convert("RGB")


def on_screen(pipe, session, name, theme):
    pipe.call(
        "Emulation.setEmulatedMedia",
        session,
        features=[{"name": "prefers-color-scheme", "value": theme}],
    )
    shot = pipe.call(
        "Page.captureScreenshot", session, captureBeyondViewport=True
    )
    picture = out / f"{name}-{theme}.png"
    picture.write_bytes(base64.b64decode(shot["data"]))
    return Image.open(picture).convert("RGB")


def coloured(picture):
    return sum(
        count
        for count, pixel in picture.getcolors(1 << 24)
        if max(pixel) - min(pixel) > 40
    )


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


pipe = Pipe()
pages, screens, cases = {}, {}, {}
for name, path in {"before": before, "after": after}.items():
    session = opened(pipe, name, pathlib.Path(path).read_text())
    pages[name] = printed(pipe, session, name)
    screens[name] = [
        on_screen(pipe, session, name, theme) for theme in ("light", "dark")
    ]
    cases[name] = [printed(pipe, session, f"{name}-dark-system", True)]
    pipe.call("Emulation.setAutoDarkModeOverride", session, enabled=True)
    cases[name].append(printed(pipe, session, f"{name}-imposed-dark", True))
    pipe.call("Emulation.setAutoDarkModeOverride", session, enabled=False)
    pipe.call(
        "Emulation.setEmulatedMedia",
        session,
        features=[{"name": "forced-colors", "value": "active"}],
    )
    cases[name].append(printed(pipe, session, f"{name}-forced-colours", True))
pipe.program.terminate()
pipe.program.wait()
colour = [pages["before"], pages["after"]]
join(
    colour + [ImageOps.grayscale(picture).convert("RGB") for picture in colour],
    "paper.png",
)
join(cases["after"], "paper-with-grounds.png")
for name in ("before", "after"):
    print(
        name,
        "coloured pixels, no grounds, then grounds from a dark system, under an imposed dark, in forced colours:",
        *map(coloured, [pages[name], *cases[name]]),
    )
for theme, old, new in zip(
    ("light", "dark"), screens["before"], screens["after"]
):
    changed = ImageChops.difference(old, new).getbbox()
    print(
        f"on screen, {theme}: {'the same pixels' if changed is None else changed}, {old.size}, {len(old.getcolors(1 << 24))} colours"
    )
