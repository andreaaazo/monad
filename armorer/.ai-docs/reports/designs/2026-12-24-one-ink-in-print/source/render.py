# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import pathlib
import subprocess
import sys

from PIL import Image

browser, signs, before, after, out = sys.argv[1:]
out = pathlib.Path(out).resolve()
out.mkdir(parents=True, exist_ok=True)
WORDS = {
    "error": "Not loaded: the file was not found.",
    "warning": "Not compared: 3 runs of 30 have no time.",
    "success": "Loaded: 30 runs of 30.",
    "info": "Shown: runs made on the same day.",
}
SECTIONS = {
    'data-theme="light"': "The page",
    'data-theme="dark"': "A part of a chosen dark",
    'data-context="brand"': "A part of Brand",
}


def state(name, words):
    sign = pathlib.Path(signs, f"{name}.svg").read_text()
    lead, colon, rest = words.partition(":")
    return f'<p class="{name}">{sign}<b>{lead}{colon}</b>{rest}</p>'


states = "".join(state(name, words) for name, words in WORDS.items())
parts = "".join(
    f"<section {choice}><p>{title}, in the ink of the text.</p>{states}</section>"
    for choice, title in SECTIONS.items()
)
style = """@page { size: 105mm 148mm; margin: 6mm }
body { margin: 0; font: 400 13.5px/1.5 Inter }
section { padding: 12px 14px; margin-block-end: 10px }
p { margin: 0 0 4px }
b { font-weight: 500 }
svg { inline-size: 1em; block-size: 1em; margin-inline-end: 0.4444em; vertical-align: -0.125em }
""" + "".join(
    f".{name} {{ color: var(--color-state-{name}) }}\n" for name in WORDS
)

pictures = []
for name, sheet in {"before": before, "after": after}.items():
    page = out / f"{name}.html"
    page.write_text(
        f'<!doctype html><html lang="en"><meta charset="utf-8"><title>{name}</title>'
        f"<style>{pathlib.Path(sheet).read_text()}{style}</style><body>{parts}</body></html>"
    )
    subprocess.run(
        [
            browser,
            "--no-sandbox",
            "--no-pdf-header-footer",
            f"--user-data-dir={out}/profile",
            f"--print-to-pdf={out}/{name}.pdf",
            page.as_uri(),
        ],
        check=True,
        capture_output=True,
        timeout=60,
    )
    subprocess.run(
        [
            "pdftoppm",
            "-r",
            "192",
            "-png",
            "-singlefile",
            out / f"{name}.pdf",
            out / name,
        ],
        check=True,
    )
    pictures.append(Image.open(out / f"{name}.png").convert("RGB"))

joined = Image.new(
    "RGB", (sum(p.width for p in pictures) + 32, pictures[0].height), "#8a8890"
)
joined.paste(pictures[0], (0, 0))
joined.paste(pictures[1], (pictures[0].width + 32, 0))
joined.save(out / "printed-before-and-after.png", optimize=True)
