# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import re
import subprocess
import sys
from pathlib import Path

CSS = (Path(__file__).parent / "colour.css").read_text()
PAIRS = [
    (p["ink"], p["ground"], p["least"], p["use"])
    for p in json.loads((Path(__file__).parent / "pairs.json").read_text())
]


def block(selector):
    at = CSS.index(selector)
    body = CSS[at : CSS.index("}", at)]
    return dict(re.findall(r"--color-([\w-]+):\s*(#\w{6})", body))


light = block('[data-theme="light"]')
dark = {**light, **block('[data-theme="dark"]')}
themes = {
    "light": light,
    "dark": dark,
    "brand": {**dark, **block('[data-context="brand"]')},
}
rows = [(t, c, *p) for t, c in themes.items() for p in PAIRS]
asked = "".join(f"{t} {a} {c[a]} {b} {c[b]}\n" for t, c, a, b, _, _ in rows)
got = subprocess.run(
    sys.argv[1:], input=asked, capture_output=True, text=True, check=True
)
bad = 0
for (theme, _, a, b, least, use), line in zip(
    rows, got.stdout.splitlines(), strict=True
):
    lc = float(line.split()[-1])
    bad += abs(lc) < least
    verdict = "ok  " if abs(lc) >= least else "FAIL"
    print(
        f"{verdict} {theme:5} {a:22} on {b:15} {lc:7.1f}  least {least}: {use}"
    )
print(f"{bad} failed of {len(rows)}")
