# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The contrast of what the trial draws, by the formula of the project."""

import json, pathlib, sys

sys.path.insert(0, str(pathlib.Path(__file__).parent.parent))
from probe import probe

F = {
    k: v["lch"]
    for k, v in json.load(
        open(pathlib.Path(__file__).parent / "families.json")
    ).items()
}
ROOT = (
    pathlib.Path(__file__).parent.parent
    / "repo/armorer/tokens/generated/neutral.tokens.json"
)
N = {}


def walk(o, p=()):
    if isinstance(o, dict):
        if "$value" in o:
            N["n" + p[-1]] = o["$value"]["components"]
        for k, v in o.items():
            if isinstance(v, dict) and k != "$value":
                walk(v, p + (k,))


walk(json.load(open(ROOT)))
rows = [
    ("light", "A, Delete: words, in every state", "n99", "27.42", 70),
    ("dark", "A, Delete: words, in every state", "n19", "27.84", 70),
    ("light", "C, Delete: words under the pointer", "n99", "27.47", 70),
    ("light", "C, Delete: words pressed", "n99", "27.56", 70),
    ("dark", "C, Delete: words under the pointer", "n19", "27.88", 70),
    ("dark", "C, Delete: words pressed", "n19", "27.92", 70),
    ("dark", "a pressed fill nearer the page", "n19", "27.74", 70),
]
for h, k, l, d in (
    ("27", "error", "42", "92"),
    ("80", "warning", "38", "84"),
    ("150", "success", "45", "84"),
):
    today = "47" if h == "27" else "45"
    rows += [
        ("light", f"A, {k}: words on the page", f"{h}.{today}", "n96", 70),
        (
            "light",
            f"C, {k}: the same words on a tint",
            f"{h}.{today}",
            f"{h}.92",
            70,
        ),
        (
            "light",
            f"C, {k}: words with a step of their own",
            f"{h}.{l}",
            f"{h}.92",
            70,
        ),
        ("dark", f"A, {k}: words on the page", f"{h}.84", "n19", 70),
        ("dark", f"C, {k}: the same words on a tint", f"{h}.84", f"{h}.30", 70),
        (
            "dark",
            f"C, {k}: words with a step of their own",
            f"{h}.{d}",
            f"{h}.30",
            70,
        ),
    ]
for t, g, now, hues in (
    (
        "light",
        "n96",
        ("n41", "n50", "n58", "n66"),
        ("274.56", "27.56", "150.38", "80.65"),
    ),
    (
        "dark",
        "n19",
        ("n86", "n81", "n76", "n70"),
        ("274.72", "27.84", "150.92", "80.74"),
    ),
):
    rows += [(t, f"A, series {i + 1}", x, g, 45) for i, x in enumerate(now)] + [
        (t, f"C, series {i + 1}", x, g, 45) for i, x in enumerate(hues)
    ]
used = {c for r in rows for c in r[2:4]}
colors = {**F, **N}
r = probe({k: colors[k] for k in used}, [[x[2], x[3]] for x in rows])
for x, p in zip(rows, r["pairs"]):
    print(
        f"{x[0]:5} {x[1]:46} {x[2]:>7} on {x[3]:7} Lc {p['lc']:6.1f} least {x[4]} {'holds' if abs(p['lc']) >= x[4] else 'FAILS'}"
    )
