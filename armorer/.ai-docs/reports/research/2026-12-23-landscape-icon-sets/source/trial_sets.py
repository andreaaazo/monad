# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, importlib.util

J = os.environ["WORK"] + "/"
H = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, H)
sp = importlib.util.spec_from_file_location(
    "trial", os.path.join(H, "trial.py")
)
t = importlib.util.module_from_spec(sp)
sp.loader.exec_module(t)
p = t.p
b = ""
for s in ("lucide", "tabler", "heroicons", "iconoir"):
    for n, a, j in (
        (s + ", as it ships", None, None),
        (s + ", square and mitred", "square", "miter"),
    ):
        f = (
            (lambda c: p.ic(s, c, 56))
            if not a
            else (lambda c: t.cap(s, c, 56, a, j))
        )
        b += (
            f'<div class="r" style="height:84px;border-bottom:1px solid var(--color-border-structure)"><span style="width:240px">{n}</span><div class="r" style="gap:14px">'
            + "".join(f(c) for c in p.C)
            + "</div></div>"
        )
p.w("trial-sets", "light", b)
