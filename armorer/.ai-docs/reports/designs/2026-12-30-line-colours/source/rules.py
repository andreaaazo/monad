# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: rules.py <the folder armorer before> <the folder armorer after> <the picture to write>

Draws the rules that README.md gives a button and a field, live and disabled, on the page and on
a raised ground, in light, in dark and in Brand: before, then after. It wants the browser of
mise.toml in PATH.
"""

import re
import subprocess
import sys
import tempfile
from pathlib import Path

BEFORE, AFTER, OUT = (Path(a).resolve() for a in sys.argv[1:4])
CONTROLS = """
<button class="button">Export</button> <button class="button" disabled>Export</button>
<input class="field" value="Barlow" size="6"> <input class="field" value="Barlow" size="6" disabled>
"""
VIEWS = ['data-theme="light"', 'data-theme="dark"', 'data-context="brand"']


def page(armorer, said):
    rules = re.findall(
        r"```css\n(.*?)```", (armorer / "README.md").read_text(), re.DOTALL
    )
    parts = "".join(
        f'<section {view}><p>{said}</p><div>{CONTROLS}</div><div class="plate">{CONTROLS}</div>'
        "</section>"
        for view in VIEWS
    )
    return f"""<!doctype html><meta charset="utf-8">
<link rel="stylesheet" href="file://{armorer}/fonts/fonts.css">
<link rel="stylesheet" href="file://{armorer}/tokens/generated/armorer.css">
<style>{rules[0]}
body {{ margin: 0; font: 500 18px/28px Inter; }}
section {{ display: flex; align-items: center; gap: 14px; padding: 10px 16px; }}
p {{ flex: none; margin: 0; width: 76px; }}
.plate {{ background: var(--color-surface-raised); }}
div {{ padding: 14px; white-space: nowrap; }}
.button, .field {{ font: inherit; padding: 7px 13px; margin: 0; vertical-align: middle; }}
</style>{parts}"""


with tempfile.TemporaryDirectory() as folder:
    shots = []
    for armorer, said in ((BEFORE, "before"), (AFTER, "after")):
        source, shot = (
            Path(folder) / f"{said}.html",
            Path(folder) / f"{said}.png",
        )
        source.write_text(page(armorer, said))
        subprocess.run(
            [
                "chrome-headless-shell",
                "--no-sandbox",
                "--hide-scrollbars",
                "--allow-file-access-from-files",
                "--host-resolver-rules=MAP * ~NOTFOUND",
                "--window-size=1130,276",
                "--virtual-time-budget=2000",
                f"--screenshot={shot}",
                f"file://{source}",
            ],
            check=True,
            capture_output=True,
        )
        shots.append(shot)
    from PIL import Image

    drawn = [Image.open(shot).convert("RGB") for shot in shots]
    board = Image.new(
        "RGB", (drawn[0].width, sum(one.height for one in drawn)), "white"
    )
    for at, one in enumerate(drawn):
        board.paste(one, (0, at * one.height))
    board.save(OUT, optimize=True)
