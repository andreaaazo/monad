# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import base64
import json
import pathlib
import shutil
import subprocess
import sys
import tempfile
import time
from concurrent.futures import ThreadPoolExecutor

from PIL import Image, ImageChops, ImageOps

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from pipe import Pipe

browser, bench, readme, before, after = sys.argv[1:]
bench = pathlib.Path(bench).resolve()
out = bench / "crit"
shutil.rmtree(out, ignore_errors=True)
out.mkdir()
INCH = 25.4
STATES = {
    "error": "Not loaded: the file was not found.",
    "warning": "Not compared: 3 runs of 30 have no time.",
    "success": "Loaded: 30 runs of 30.",
    "info": "Shown: runs made on the same day.",
}


def rules():
    text = pathlib.Path(readme).read_text()
    return "\n".join(
        part.split("```")[0] for part in text.split("```css\n")[1:]
    )


def rows(signed):
    made = []
    for name, words in STATES.items():
        sign = (bench / "out" / f"{name}.svg").read_text().split("-->")[-1]
        said = words
        if signed:
            said = f'<span class="icon-hang"><span class="icon icon-before">{sign.strip()}</span>{words}</span>'
        made.append(
            f'<p class="state" data-kind="{name}">{said}</p>'
            f'<input class="field" style="border-color: var(--color-state-{name})" value="{name}, by its edge">'
            f'<b class="tag" style="background: var(--color-state-{name})">{name}</b>'
        )
    return f'<div class="rows">{"".join(made)}</div>'


STATES_PAGE = f"""<!doctype html><html lang="en"><meta charset="utf-8"><title>states</title>
<link rel="stylesheet" href="../src/page.css"><style>{rules()}
.state {{ font-weight: 600 }} .field {{ font: inherit; padding: .25rem .5rem; width: 100% }} .rest {{ width: 13rem }} .part {{ padding: 1rem 1.5rem }} h2 {{ margin-bottom: .5rem }}
.rows {{ display: grid; grid-template-columns: minmax(0, 1fr) 13rem 6rem; gap: .5rem 1rem; align-items: center }}
.tag {{ color: var(--color-text-inverse); font-weight: 600; padding: 0 .5rem; print-color-adjust: exact }}
.own {{ color: var(--color-text-secondary) }}</style>
<body><div class="part"><h2>The page</h2><p>The words around, at rest.</p><input class="field rest" value="a field at rest">{rows(True)}</div>
<div class="part" data-theme="dark"><h2>A part in a chosen dark</h2>{rows(True)}</div>
<div class="part" data-context="brand"><h2>A part of Brand</h2>{rows(False)}</div></body></html>"""


def lay():
    for name, sheet in {"before": before, "after": after}.items():
        folder = out / name
        folder.mkdir()
        shutil.copytree(bench / "src", folder / "src")
        shutil.copytree(bench / "fonts", folder / "fonts")
        shutil.copytree(bench / "out", folder / "out")
        shutil.copy(sheet, folder / "armorer.css")
        (folder / "src/print.css").write_text("")
        (folder / "out/states.html").write_text(STATES_PAGE)


def ask(pipe, session, expression):
    said = pipe.call(
        "Runtime.evaluate",
        session,
        expression=expression,
        awaitPromise=True,
        returnByValue=True,
    )
    return said["result"].get("value")


def opened(pipe, path, theme=None, wide=1440):
    target = pipe.call("Target.createTarget", url="about:blank")["targetId"]
    session = pipe.call("Target.attachToTarget", targetId=target, flatten=True)[
        "sessionId"
    ]
    pipe.call(
        "Emulation.setDeviceMetricsOverride",
        session,
        width=wide,
        height=1100,
        deviceScaleFactor=1,
        mobile=False,
    )
    pipe.call("Page.navigate", session, url=path.as_uri())
    while ask(pipe, session, "location.href + document.readyState") != (
        path.as_uri() + "complete"
    ):
        time.sleep(0.03)
    if theme:
        ask(
            pipe,
            session,
            f"document.documentElement.dataset.theme = {json.dumps(theme)}",
        )
    ask(pipe, session, "document.fonts.ready.then(() => 1)")
    return session


def printed(pipe, session, path, dots=192, **paper):
    margin = 12 / INCH
    given = {
        "paperWidth": 210 / INCH,
        "paperHeight": 297 / INCH,
        "printBackground": False,
        "marginTop": margin,
        "marginBottom": margin,
        "marginLeft": margin,
        "marginRight": margin,
    } | paper
    data = pipe.call("Page.printToPDF", session, **given)["data"]
    path.with_suffix(".pdf").write_bytes(base64.b64decode(data))
    subprocess.run(
        [
            "pdftoppm",
            "-q",
            "-r",
            str(dots),
            "-png",
            path.with_suffix(".pdf"),
            path,
        ],
        check=True,
    )
    return [
        Image.open(page).convert("RGB")
        for page in sorted(path.parent.glob(f"{path.name}-*.png"))
    ]


def shot(pipe, session, path):
    data = pipe.call(
        "Page.captureScreenshot", session, captureBeyondViewport=True
    )["data"]
    path.write_bytes(base64.b64decode(data))
    return Image.open(path).convert("RGB")


def grey(picture):
    return ImageOps.grayscale(picture).convert("RGB")


def coloured(pictures):
    return sum(
        count
        for picture in pictures
        for count, pixel in picture.getcolors(1 << 24)
        if max(pixel) - min(pixel) > 40
    )


def beside(pictures, name, gap=24):
    joined = Image.new(
        "RGB",
        (
            sum(p.width for p in pictures) + gap * (len(pictures) - 1),
            max(p.height for p in pictures),
        ),
        "#8a8890",
    )
    left = 0
    for picture in pictures:
        joined.paste(picture, (left, 0))
        left += picture.width + gap
    joined.save(out / f"{name}.png", optimize=True)


def drawn(name):
    seen = {}
    pages = out / name / "out"
    pipe = Pipe(browser, tempfile.mkdtemp(dir=bench))
    for page in ("product", "evidence", "states", "a4", "a4-ink"):
        for theme in ("light", "dark"):
            path = out / f"{name}-{page}-{theme}"
            session = opened(pipe, pages / f"{page}.html", theme)
            seen[page, theme, "screen"] = [
                shot(pipe, session, path.with_suffix(".png"))
            ]
            seen[page, theme, "paper"] = printed(pipe, session, path)
    session = opened(pipe, pages / "slide.html", None, 1920)
    seen["slide", "", "PDF"] = printed(
        pipe,
        session,
        out / f"{name}-slide",
        64,
        paperWidth=20,
        paperHeight=11.25,
        printBackground=True,
        marginTop=0,
        marginBottom=0,
        marginLeft=0,
        marginRight=0,
    )
    pipe.close()
    forced = "--blink-settings=inForcedColors=true"
    pipe = Pipe(browser, tempfile.mkdtemp(dir=bench), forced)
    session = opened(pipe, pages / "states.html", "light")
    path = out / f"{name}-forced"
    seen["states", "forced", "screen"] = [
        shot(pipe, session, path.with_suffix(".png"))
    ]
    seen["states", "forced", "paper"] = printed(pipe, session, path)
    pipe.close()
    return seen


def small(picture):
    return picture.resize(
        (picture.width // 2, picture.height // 2), Image.LANCZOS
    )


lay()
with ThreadPoolExecutor() as pool:
    before, after = pool.map(drawn, ("before", "after"))
for key, old in before.items():
    new = after[key]
    same = len(old) == len(new) and all(
        a.size == b.size and ImageChops.difference(a, b).getbbox() is None
        for a, b in zip(old, new)
    )
    print(
        "{:9} {:7} {:7}".format(*key),
        f"{len(old)} and {len(new)} sheets,",
        "the same pixels," if same else "another picture,",
        f"coloured pixels {coloured(old)} and {coloured(new)}",
    )
signed, built = (after[page, "light", "paper"][0] for page in ("a4-ink", "a4"))
apart = ImageChops.difference(signed, built).getbbox()
print("the signed A4 in one ink and the built one:", apart or "the same pixels")
beside([small(signed), small(built)], "a4-signed-and-built")
for page in ("product", "evidence", "states"):
    pair = [seen[page, "light", "paper"][0] for seen in (before, after)]
    beside([small(picture) for picture in pair], page)
    beside([small(grey(picture)) for picture in pair], f"{page}-grey")
beside(
    [
        after["states", "forced", "screen"][0],
        small(after["states", "forced", "paper"][0]),
    ],
    "forced",
)
