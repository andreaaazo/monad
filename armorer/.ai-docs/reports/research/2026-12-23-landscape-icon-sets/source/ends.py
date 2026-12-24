# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, importlib.util

J = os.environ["WORK"] + "/"
sp = importlib.util.spec_from_file_location(
    "pages",
    os.path.join(os.path.dirname(os.path.abspath(__file__)), "pages.py"),
)
p = importlib.util.module_from_spec(sp)
sp.loader.exec_module(p)
b = '<div style="display:grid;grid-template-columns:repeat(9,1fr);gap:12px 8px">'
for s, n in p.SETS:
    b += f'<div><div style="width:140px;height:130px;overflow:hidden">{p.ic(s, "check" if s == "spectrum2" else "arrow-right", 300).replace("<svg ", "<svg style=margin-top:-85px ", 1)}</div><div style="font-size:16px;line-height:24px;height:48px">{n}</div></div>'
p.w(
    "ends",
    "light",
    b
    + '</div><div style="font:400 150px/170px Inter">iHr <span style="font-family:JetBrains Mono">iHr</span> <span style="font-family:Literata">iHr</span> <span style="font-family:Barlow;font-weight:500">iHr</span></div>',
)
