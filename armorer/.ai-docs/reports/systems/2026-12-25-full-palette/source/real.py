# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The signed pages with the style sheet of today and with the one of the draft, and the signed page of the series drawn as four peers."""

import json
import pathlib
import subprocess
import sys

from PIL import Image, ImageChops

OUT = pathlib.Path(__file__).parent / "space/out"
V = OUT.parent / "v/real2"
PAGES = {
    "chart/data": "armorer.css",
    **dict.fromkeys(
        (
            "network",
            "product",
            "settings",
            "contributing",
            "cv",
            "slide",
            "slide-network",
        ),
        "colour.css",
    ),
}
if sys.argv[1] == "draw":
    (OUT / "chart/after.css").write_bytes((OUT / "after.css").read_bytes())
    today = subprocess.run(
        [
            "git",
            "-C",
            "repo",
            "show",
            "a1f75564:armorer/tokens/generated/armorer.css",
        ],
        capture_output=True,
        check=True,
    ).stdout
    (OUT / "before.css").write_bytes(today)
    (OUT / "chart/before.css").write_bytes(today)
    jobs = []
    for page, sheet in PAGES.items():
        text = (OUT / f"{page}.html").read_text()
        assert text.count(f'href="{sheet}"') == 1, page
        name = page.split("/")[-1]
        kinds = {
            "before": text.replace(sheet, "before.css"),
            "after": text.replace(sheet, "after.css"),
        }
        if name == "data":
            start, end = (
                text.index("SYS.chroma.forEach"),
                text.index(
                    "nodeAt(lines, px(0.7096), py(0.1769));\n    const nx"
                ),
            )
            loop = (
                text[start:end]
                .replace("el(lines, ", "el(o, ")
                .replace(
                    "=> {\n",
                    "=> {\n      const o = el(lines, 'g', { 'data-category': i + 1 });\n",
                    1,
                )
            )
            loop = (
                loop.replace("${ser(i + 1)}", "var(--color-data-category)")
                .replace(
                    "el(o, 'g', { style",
                    "el(o, 'g', { 'data-marker': ['circle', 'square', 'triangle', 'diamond'][i], style",
                )
                .replace("class: 'lab' }", "class: 'lab', 'data-name': '' }")
            )
            kinds["peers"] = (text[:start] + loop + text[end:]).replace(
                sheet, "after.css"
            )
        for kind, content in kinds.items():
            path = OUT / f"{page}-{kind}.html"
            path.write_text(content)
            for theme in ("light", "dark"):
                jobs.append(
                    dict(
                        name=f"{name}-{theme}-{kind}",
                        page=f"out/{page}-{kind}.html"
                        + (f"#{theme}" if name == "data" else ""),
                        theme=theme,
                        w=1440,
                        h=900,
                        full=name != "data",
                        wait=400,
                    )
                )
    V.mkdir(parents=True, exist_ok=True)
    json.dump(jobs, open(OUT.parent / "trials/real2.json", "w"), indent=1)
    print(len(jobs), "renders")
else:
    for page in PAGES:
        name = page.split("/")[-1]
        for theme in ("light", "dark"):
            one, two = (
                Image.open(V / f"{name}-{theme}-{k}.png").convert("RGB")
                for k in ("before", "after")
            )
            print(
                f"{name} {theme}: {'the same, pixel by pixel' if one.size == two.size and ImageChops.difference(one, two).getbbox() is None else 'DIFFERENT'}"
            )
    one, two = (
        Image.open(V / f"data-light-{k}.png").convert("RGB")
        for k in ("after", "peers")
    )
    print(
        "control, the series as peers:",
        "the same"
        if ImageChops.difference(one, two).getbbox() is None
        else "different, as it must be",
    )
