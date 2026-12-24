# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The two rivals of the slide of words: names in ruled rows, and names that end at the axis."""

import json
import sys
from pathlib import Path

HERE = Path(__file__).parent
sys.path.insert(0, str(HERE.parent))

import build  # noqa: E402

piece = json.loads((build.HERE / "pieces.json").read_text())["slide-method"]
SHARED = """
.label section { position: absolute; left: var(--layout-margin); right: var(--layout-margin); display: grid; column-gap: var(--layout-gutter);
  grid-template-columns: var(--layout-thing) 1fr; }
.label section:nth-child(1) { top: 216px } .label section:nth-child(2) { top: 384px } .label section:nth-child(3) { top: 552px }
.label section + section, .label section p { margin: 0 }
"""
RIVALS = {
    "rows": ".label section { border-top: var(--mark-tie) solid var(--color-border-structure); padding-top: 28px }",
    "seam": ".label section h2 { text-align: right }",
}
for name, rule in RIVALS.items():
    page = build.page("slide-method", piece).replace(
        "</head>", f"<style>{SHARED}{rule}</style></head>"
    )
    (build.HERE / f"trial-words-{name}.html").write_text(page)
