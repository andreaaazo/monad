# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: bar.py <the folder armorer> <the picture to write>

A progress bar at 62 of 100 as README.md says to draw one, in light, in dark and in Brand: alone, then
with the two rules that keep its ground. One above the other: in a window, in forced colours, on paper.
The colours are those of the generated style sheet. It wants the Node and the browser of the machine in
PATH, pdftoppm and Pillow; bar.mjs, beside it, opens the page with the shoot.mjs of the space and shape
design of 2026-12-26.
"""

import pathlib
import subprocess
import sys
import tempfile

from PIL import Image

ROOT, OUT = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
SHOOT = (
    ROOT
    / ".ai-docs/reports/systems/2026-12-26-space-and-shape-rules-3/source/shoot.mjs"
)
SHEET = (ROOT / "tokens/generated/armorer.css").as_uri()
FONT = next((ROOT / "fonts").rglob("Inter*.woff2")).as_uri()
VIEWS = {
    "light": 'data-theme="light"',
    "dark": 'data-theme="dark"',
    "Brand": 'data-context="brand"',
}
rows = "".join(
    f"<section {attribute}>"
    + "".join(
        f'<div><small>{view}, {said}</small><i><u class="{kept}"></u></i></div>'
        for said, kept in (("alone", ""), ("with the two rules", "kept"))
    )
    + "</section>"
    for view, attribute in VIEWS.items()
)
PAGE = f"""<!doctype html><meta charset="utf-8"><link rel="stylesheet" href="{SHEET}"><style>
@font-face {{ font-family: Inter; src: url("{FONT}"); font-weight: 100 900; }}
body {{ margin: 0; width: 640px; font: 13px/20px Inter; }}
section {{ background: var(--color-surface-page); color: var(--color-text-primary); padding: 8px 0; }}
div {{ display: flex; align-items: center; gap: 16px; padding: 6px 14px; }}
small {{ width: 160px; font: inherit; }}
i {{ box-sizing: border-box; width: 420px; height: 12px; border-bottom: var(--edge-rest) solid var(--color-border-structure); }}
u {{ display: block; width: 62%; height: 100%; background: var(--color-action-primary); }}
.kept {{ print-color-adjust: exact; }}
@media screen and (forced-colors: active) {{ .kept {{ background-color: CanvasText; }} }}
</style>{rows}"""
with tempfile.TemporaryDirectory() as folder:
    made = pathlib.Path(folder)
    (made / "bar.html").write_text(PAGE)
    drawer = pathlib.Path(__file__).with_name("bar.mjs")
    subprocess.run(["node", drawer, SHOOT, made / "bar.html", made], check=True)
    subprocess.run(
        [
            "pdftoppm",
            "-r",
            "96",
            "-png",
            "-singlefile",
            made / "paper.pdf",
            made / "paper",
        ],
        check=True,
    )
    parts = [
        Image.open(made / f"{name}.png").convert("RGB")
        for name in ("window", "forced", "paper")
    ]
    joined = Image.new(
        "RGB", (640, sum(part.height + 12 for part in parts) - 12), "#808080"
    )
    top = 0
    for part in parts:
        joined.paste(part, (0, top))
        top += part.height + 12
    joined.save(OUT)
