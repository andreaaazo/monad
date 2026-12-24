# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, importlib.util

J = os.environ["WORK"] + "/"
H = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, H)
sp = importlib.util.spec_from_file_location(
    "pages", os.path.join(H, "pages.py")
)
p = importlib.util.module_from_spec(sp)
sp.loader.exec_module(p)
R = [
    ("lucide", "Lucide", 20),
    ("tabler", "Tabler", 20),
    ("material", "Material Symbols, 24", 20),
    ("material-20", "Material Symbols, 20", 20),
    ("atlassian", "Atlassian", 16),
    ("octicons", "Octicons", 16),
    ("codex", "Codex", 16),
    ("spectrum2", "Spectrum 2", 20),
    ("phosphor", "Phosphor", 24),
]
b = '<div class="r s" style="height:36px"><span style="width:250px">Set, at its size</span><span style="width:560px">Text, 18 px at 400</span><span>Control, 16 px at 500</span></div>'
for s, n, z in R:
    b += (
        f'<div class="r" style="height:48px;border-bottom:1px solid var(--color-border-structure)"><span style="width:250px">{n}, {z}</span><div class="r" style="width:560px;gap:28px">'
        + "".join(
            f'<span class="r" style="gap:8px">{p.ic(s, c, z)}{l}</span>'
            for c, l in (
                ("search", "search"),
                ("file", "method"),
                ("warning", "limits"),
                ("lock", "locked"),
            )
        )
        + '</div><div class="r" style="gap:28px;font-size:16px;font-weight:500">'
        + "".join(
            f'<span class="r" style="gap:8px">{p.ic(s, c, z)}{l}</span>'
            for c, l in (
                ("download", "Download"),
                ("settings", "Settings"),
                ("calendar", "Date"),
            )
        )
        + "</div></div>"
    )
p.w("accord", "light", b)
