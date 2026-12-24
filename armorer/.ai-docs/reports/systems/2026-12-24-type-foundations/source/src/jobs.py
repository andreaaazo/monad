# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
from pathlib import Path

OUT = Path(__file__).resolve().parent.parent / "jobs"
OUT.mkdir(exist_ok=True)
TALL = {1440: 900, 1200: 900, 1199: 900, 1024: 768, 390: 844, 320: 640}
PAGES = ("network", "contributing", "boot", "product", "brand", "short")
CANVASES = {
    "cv": (794, 1123),
    "slide": (1920, 1080),
    "slide-network": (1920, 1080),
    "slide-limits": (1920, 1080),
    "slide-open": (1920, 1080),
    "cover": (1200, 630),
    "cover-quiet": (1200, 630),
}
SPECIMENS = {
    "specimen-window": 1440,
    "specimen-narrow": 390,
    "specimen-sheet": 794,
    "specimen-slide": 1920,
    "specimen-cover": 1200,
}


def audit(name, page, width, height, **more):
    return {
        "eval": "src/audit.js",
        "h": height,
        "name": name,
        "page": f"out/{page}.html",
        "shot": False,
        "w": width,
        **more,
    }


def windows(kind, widths, pages=PAGES, **more):
    return [
        audit(f"{page}-{width}{kind}", page, width, TALL[width], **more)
        for page in pages
        for width in widths
    ]


jobs = {
    "audit-light": windows("", TALL)
    + [audit(n, n, w, h) for n, (w, h) in CANVASES.items()]
    + [audit(n, n, w, 900) for n, w in SPECIMENS.items()],
    "audit-dark": windows(
        "-dark",
        (1440, 1200, 1199, 390, 320),
        [p for p in PAGES if p != "brand"],
        theme="dark",
    ),
    "audit-200": windows("-200", (1440, 1024, 390, 320), zoomtext=200),
    "audit-reader": windows("-reader", (1440, 1024, 390, 320), spacing=True),
    "audit-substitute": windows(
        "-substitute", (1440, 1024, 390, 320), nofonts=True
    )
    + [
        audit(f"{n}-substitute", n, w, h, nofonts=True)
        for n, (w, h) in CANVASES.items()
        if n.startswith("slide")
    ],
}
SEEDS = {
    "size": ("network", ".text p{font-size:17px}"),
    "line": ("network", ".text p{line-height:24px}"),
    "weight": ("network", ".text p{font-weight:500}"),
    "tracking": ("network", ".text p{letter-spacing:-.02em}"),
    "face": ("network", ".text p{font-family:Barlow}"),
    "ink": ("slide", ".title{color:var(--color-text-primary)}"),
    "no-role": ("network", "p{--role:initial}"),
    "claim": ("network", ".claim-4{font-size:170px!important}"),
    "claim-narrow": ("short", ".proof{max-width:none}", 1024),
    "one-line": ("short", ".proof{white-space:nowrap}"),
    "rows": ("network", ".claim{white-space:normal;width:3em}"),
    "pair": ("network", ".unit:last-child .claim{font-size:98px}"),
    "node": ("network", ".page{--gap:1.75rem}"),
    "overflow": ("network", ".figures{width:1500px}"),
    "long": ("network", ".text{max-width:60rem;width:60rem}"),
    "digits": (
        "network",
        ".figures td{font-variant-numeric:proportional-nums}",
    ),
    "sheet": ("cv", ".job{margin-top:26pt}"),
}
jobs["seeds"] = [
    audit(
        f"seed-{name}",
        page,
        *(
            CANVASES[page]
            if page in CANVASES
            else ((width or [1440])[0], TALL[(width or [1440])[0]])
        ),
        css=css,
    )
    for name, (page, css, *width) in SEEDS.items()
]
for name, each in jobs.items():
    (OUT / f"{name}.json").write_text(json.dumps(each) + "\n")
