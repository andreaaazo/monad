# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import re
import subprocess
import sys
from pathlib import Path

CSS = (Path(__file__).parent / "colour.css").read_text()
PAIRS = [
    ("text-primary", "surface-page", 75, "what is read, 18 px at 400"),
    (
        "text-primary",
        "surface-raised",
        75,
        "a row that is pressed, 18 px at 400",
    ),
    ("text-display", "surface-page", 38, "a claim of 58 px at 500"),
    (
        "text-disabled",
        "surface-page",
        55,
        "behind a dialog, no content now, 18 px at 400",
    ),
    ("state-error", "surface-page", 70, "a message, 18 px at 500"),
    ("state-error", "surface-page", 45, "the edge of a field in error"),
    ("state-error", "surface-raised", 45, "the same edge, on its inside"),
    (
        "border-control",
        "surface-page",
        45,
        "an edge at rest, and of what covers",
    ),
    ("border-control", "surface-raised", 45, "the same edge, on its inside"),
    ("border-control-hover", "surface-page", 45, "an edge that is active"),
    (
        "border-control-hover",
        "surface-raised",
        45,
        "the same edge, on its inside",
    ),
    (
        "border-control-pressed",
        "surface-pressed",
        45,
        "an edge that is pressed, on its inside",
    ),
    ("focus-ring", "surface-page", 45, "the ring of the focus"),
    ("focus-ring", "surface-raised", 45, "the same ring, inside a raised row"),
    ("text-inverse", "action-primary", 70, "the first button, 18 px at 500"),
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
