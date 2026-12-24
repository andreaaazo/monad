# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, glob, importlib.util, json, re, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from names import S

J = os.environ["WORK"] + "/"
sp = importlib.util.spec_from_file_location(
    "pages",
    os.path.join(os.path.dirname(os.path.abspath(__file__)), "pages.py"),
)
p = importlib.util.module_from_spec(sp)
sp.loader.exec_module(p)
live = {}
for s, f in S.items():
    g = (
        sorted(glob.glob(f.replace("%s", "*")))
        if s != "remix"
        else sorted(glob.glob(J + "pkg/remixicon/package/icons/*/*-line.svg"))
    )
    t = [open(q).read() for q in g]
    live[s] = [
        len(t),
        sum("stroke-width" in x or "stroke-linejoin" in x for x in t),
    ]
t = [open(q).read() for q in glob.glob(S["lucide"].replace("%s", "*"))]
live["lucide dots drawn as strokes of 0.01"] = [
    len(t),
    sum(
        bool(re.search(r'[hv]\.01|[hv]0\.01|x2="(\d+)\.01"|h\.0|v\.0', x))
        for x in t
    ),
]
json.dump(live, open(J + "out/live.json", "w"), indent=1)
print(live)


def cap(s, c, px, a, j):
    return re.sub(
        'stroke-linejoin="[^"]*"',
        f'stroke-linejoin="{j}"',
        re.sub(
            'stroke-linecap="[^"]*"', f'stroke-linecap="{a}"', p.ic(s, c, px)
        ),
    )


b = ""
for n, a, j in (
    ("As it ships: round, round", "round", "round"),
    ("Square ends, mitred joins", "square", "miter"),
    ("Butt ends, mitred joins", "butt", "miter"),
):
    b += (
        f'<div class="r" style="height:104px;border-bottom:1px solid var(--color-border-structure)"><span style="width:260px">{n}</span><div class="r" style="gap:20px">'
        + "".join(cap("lucide", c, 56, a, j) for c in p.C[:12])
        + '</div><span class="r" style="gap:8px;margin-left:32px">'
        + cap("lucide", "warning", 20, a, j)
        + "Limits</span></div>"
    )
p.w("trial", "light", b)
