# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import base64
import pathlib
import subprocess
import sys
import tempfile
import time

from PIL import Image

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
from pipe import Pipe

browser, bench = sys.argv[1], pathlib.Path(sys.argv[2]).resolve()
sheets = [
    (bench / f"{name}.css").read_text() for name in ("before", "after", "after")
]
kinds = {
    "error": "failed",
    "warning": "warned",
    "success": "passed",
    "info": "new",
}
runs = {"error": 6, "warning": 4, "success": 20, "info": 3}
own = {
    False: '[data-theme="dark"].own { --color-state-error: #ffc9c2 }',
    True: ".own { --color-state-error: light-dark(#8a423b, #ffc9c2) }",
}
STYLE = """
body { font: 18px/28px Inter, sans-serif; margin: 0 }
p { margin: 1rem 0 .25rem }
i { print-color-adjust: exact }
.dot { display: inline-block; width: 12px; height: 12px; border-radius: 6px; margin: 0 6px 0 0 }
.dot + span { margin-right: 16px }
.bar { display: flex; height: 20px }
.told .bar { gap: 3px }
.words { display: flex; font-size: 14px }
.words span { min-width: max-content; padding-right: 8px }
.navy { --color-text-primary: #fff; background: #102a6b; color: #fff; padding: 4px 8px;
  print-color-adjust: exact }
.slow span { transition: color .3s }
.navy span, .own span, .slow span { color: var(--color-state-error); font-weight: 600 }
"""
PART = "@media print { .told .navy { --color-state-error: var(--color-text-primary) } }"


def page(css, told):
    dots = "".join(
        f'<i class="dot" style="background: var(--color-state-{kind})"></i>'
        f"<span>{f'run {n}, {word}' if told else f'run {n}'}</span>"
        for n, (kind, word) in enumerate(kinds.items(), 1)
    )
    bar = "".join(
        f'<i style="flex: {runs[kind]}; background: var(--color-state-{kind})"></i>'
        for kind in kinds
    )
    words = " · ".join(f"{runs[kind]} {word}" for kind, word in kinds.items())
    return f"""<!doctype html><html lang="en" data-theme="light"><meta charset="utf-8">
<title>Marks</title><style>{css}</style><style>{STYLE}{own[told]}{PART}</style>
<body class="{"told" if told else ""}">
<p>Dots</p><div>{dots}</div>
<p>A bar cut by state</p><div class="bar">{bar}</div>{f"<div>{words}</div>" if told else ""}
<p>A part with its own ink</p><div class="navy">Memory: <span>not loaded</span></div>
<p>A state colour of the product, for its dark</p>
<div class="own" data-theme="dark">Memory: <span>not loaded</span></div>
<p>A colour with a transition</p><div class="slow">Memory: <span>not loaded</span></div></body></html>"""


pictures = []
pipe = Pipe(browser, tempfile.mkdtemp(dir=bench))
for number, css in enumerate(sheets):
    path = bench / f"marks-{number}"
    path.with_suffix(".html").write_text(page(css, number == 2))
    target = pipe.call(
        "Target.createTarget", url=path.with_suffix(".html").as_uri()
    )
    session = pipe.call(
        "Target.attachToTarget", targetId=target["targetId"], flatten=True
    )["sessionId"]
    time.sleep(0.5)
    pdf = pipe.call(
        "Page.printToPDF",
        session,
        printBackground=False,
        paperWidth=6.5,
        paperHeight=5.4,
    )
    path.with_suffix(".pdf").write_bytes(base64.b64decode(pdf["data"]))
    subprocess.run(
        [
            "pdftoppm",
            "-q",
            "-r",
            "96",
            "-png",
            "-singlefile",
            path.with_suffix(".pdf"),
            path,
        ],
        check=True,
    )
    pictures.append(Image.open(path.with_suffix(".png")).convert("RGB"))
pipe.close()
width = pictures[0].width
joined = Image.new("RGB", (width * 3 + 48, pictures[0].height), "#8a8890")
for number, picture in enumerate(pictures):
    joined.paste(picture, (number * (width + 24), 0))
joined.save(bench / "crit" / "marks.png", optimize=True)
