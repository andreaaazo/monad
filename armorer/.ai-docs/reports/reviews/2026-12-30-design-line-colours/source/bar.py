# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: bar.py <the folder armorer> > bar.html

A progress bar at 62 of 100 in light, in dark and in Brand, beside a button: with its edge in the grey
of a control, with its edge closed in the colour of structure, and as one open line of structure under
the ink of what is done. The colours are those of the generated style sheet.
"""

import pathlib
import sys

ROOT = pathlib.Path(sys.argv[1]).resolve()
SHEET = (ROOT / "tokens/generated/armorer.css").as_uri()
FONT = next((ROOT / "fonts").rglob("Inter*.woff2")).as_uri()
FORMS = {
    "grey edge, as before": "box grey",
    "closed edge of structure": "box blue",
    "open line of structure": "line",
}
VIEWS = {
    "light": 'data-theme="light"',
    "dark": 'data-theme="dark"',
    "Brand": 'data-context="brand"',
}
rows = "".join(
    f"<section {attribute}>"
    + "".join(
        f'<div><small>{view}, {form}</small><i class="{kind}"><u></u></i>'
        f'<span class="button">Export</span></div>'
        for form, kind in FORMS.items()
    )
    + "</section>"
    for view, attribute in VIEWS.items()
)
print(
    f"""<!doctype html><meta charset="utf-8"><link rel="stylesheet" href="{SHEET}"><style>
@font-face {{ font-family: Inter; src: url("{FONT}"); font-weight: 100 900; }}
body {{ margin: 0; width: 1000px; font: 500 16px/28px Inter; }}
section {{ background: var(--color-surface-page); color: var(--color-text-primary); padding: 8px 0; }}
div {{ display: flex; align-items: center; gap: 16px; padding: 6px 14px; }}
small {{ width: 250px; font: 13px/20px Inter; }}
i {{ box-sizing: border-box; width: 420px; height: 12px; display: block; }}
u {{ display: block; width: 62%; height: 100%; background: var(--color-action-primary); }}
.grey {{ border: 1px solid var(--color-border-control); }}
.blue {{ border: 1px solid var(--color-border-structure); }}
.line {{ border-bottom: 1px solid var(--color-border-structure); }}
.button {{ border: 1px solid var(--color-border-control); background: var(--color-surface-raised); padding: 7px 13px; }}
</style>{rows}"""
)
