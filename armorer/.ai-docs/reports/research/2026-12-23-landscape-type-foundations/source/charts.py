# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import math
import os
import sys

data, compare, apple, out = sys.argv[1:5]
rows = json.load(open(data))
table = json.load(open(compare))
sf = json.load(open(apple))
INK, SOFT, LINE, PAGE, DOT = (
    "#15161C",
    "#41414C",
    "#7883B2",
    "#F3F1F4",
    "#939199",
)
CSS = f"""*{{box-sizing:border-box}}body{{margin:0;padding:40px 48px;background:{PAGE};color:{INK};font:400 18px/28px "Inter T";width:1600px}}
h1{{font:500 30px/36px "Barlow T";margin:0 0 8px}}p{{margin:0 0 24px;max-width:46em}}svg{{display:block}}
text{{font:400 16px "Inter T";fill:{INK};font-variant-numeric:tabular-nums}}.s{{fill:{SOFT}}}.b{{font-weight:600}}"""
hide = ("mobile", "small", "print", "AX5")
web = [r for r in rows if not any(h in r["set"] for h in hide)]
ROUTE = [12, 16, 18, 24, 30, 59, 99, 139]


def page(name, title, note, body, extra=""):
    html = f'<!doctype html><meta charset="utf-8"><link rel="stylesheet" href="fonts.css"><style>{CSS}{extra}</style><h1>{title}</h1><p>{note}</p>{body}'
    open(os.path.join(out, name + ".html"), "w").write(html)


def sizes():
    x0, x1 = 230, 1410
    lo, hi = math.log(9), math.log(160)
    px = lambda v: x0 + (math.log(v) - lo) / (hi - lo) * (x1 - x0)
    order = sorted(table, key=lambda t: t["jump"])
    h = 44 * (len(order) + 1) + 70
    s = [f'<svg width="1504" height="{h}" role="img">']
    for v in (9, 12, 18, 24, 36, 48, 72, 96, 144):
        s.append(
            f'<line x1="{px(v)}" x2="{px(v)}" y1="30" y2="{h - 30}" stroke="{INK if v == 18 else LINE}" stroke-width="{2 if v == 18 else 1}" opacity="{1 if v == 18 else 0.35}"/><text x="{px(v)}" y="18" text-anchor="middle" class="{"b" if v == 18 else "s"}">{v}</text>'
        )
    lines = [
        (
            t["system"],
            sorted({r["size"] for r in web if r["system"] == t["system"]}),
            t["base"],
            t["jump"],
        )
        for t in order
    ]
    lines.append(("Route C, ADR 0032", ROUTE, 18, round(139 / 18, 2)))
    for i, (n, vals, base, jump) in enumerate(lines):
        y = 58 + 44 * i
        ours = i == len(lines) - 1
        s.append(
            f'<text x="0" y="{y + 6}" class="{"b" if ours else ""}">{n}</text><line x1="{px(vals[0])}" x2="{px(vals[-1])}" y1="{y}" y2="{y}" stroke="{DOT}" stroke-width="2"/>'
        )
        for v in vals:
            if v == base:
                continue
            s.append(
                f'<circle cx="{px(v)}" cy="{y}" r="6" fill="{PAGE}" stroke="{INK if ours else SOFT}" stroke-width="2"/>'
            )
        s.append(
            f'<circle cx="{px(base)}" cy="{y}" r="9" fill="{INK}" stroke="{PAGE}" stroke-width="2"/><text x="1504" y="{y + 6}" text-anchor="end" class="{"b" if ours else "s"}">{jump:.1f}×</text>'
        )
    s.append("</svg>")
    page(
        "sizes",
        "Every size each system publishes, and how far it climbs over its text",
        "Pixels on a log scale, desktop values; points for Apple. The full dot is the text the system reads by default; the last column is the largest size over it. Sorted by that number.",
        "".join(s),
    )


def line_height():
    x0, x1, y0, y1 = 70, 1480, 40, 640
    lo, hi = math.log(9), math.log(160)
    px = lambda v: x0 + (math.log(v) - lo) / (hi - lo) * (x1 - x0)
    py = lambda v: y1 - (v - 0.95) / (1.85 - 0.95) * (y1 - y0)
    s = ['<svg width="1504" height="700" role="img">']
    for v in (1, 1.25, 1.5, 1.75):
        s.append(
            f'<line x1="{x0}" x2="{x1}" y1="{py(v)}" y2="{py(v)}" stroke="{INK if v == 1.5 else LINE}" stroke-width="{2 if v == 1.5 else 1}" opacity="{1 if v == 1.5 else 0.35}"/><text x="{x0 - 12}" y="{py(v) + 6}" text-anchor="end" class="{"b" if v == 1.5 else "s"}">{v:g}</text>'
        )
    for v in (9, 12, 18, 24, 36, 48, 72, 96, 144):
        s.append(
            f'<text x="{px(v)}" y="{y1 + 34}" text-anchor="middle" class="s">{v}</text>'
        )
    seen = {}
    for r in web:
        if r["ratio"]:
            seen.setdefault((r["size"], round(r["ratio"], 2)), set()).add(
                r["system"]
            )
    for (v, q), who in seen.items():
        s.append(
            f'<circle cx="{px(v)}" cy="{py(q)}" r="{4 + 2 * len(who) ** 0.5:.1f}" fill="{DOT}" fill-opacity=".55" stroke="{SOFT}" stroke-width="1"/>'
        )
    for v, q, n, dx, dy in (
        (18, 28 / 18, "text 18 on 28", -54, -18),
        (30, 36 / 30, "title 30 on 36", -52, 30),
        (24, 36 / 24, "heads 24 on 36", 14, -14),
        (59, 1, "", 0, 0),
        (99, 1, "claims 59, 99 and 139 on 1", -90, -18),
        (139, 1, "", 0, 0),
    ):
        s.append(
            f'<rect x="{px(v) - 7}" y="{py(q) - 7}" width="14" height="14" fill="{INK}" stroke="{PAGE}" stroke-width="2"/><text x="{px(v) + dx}" y="{py(q) + dy}" class="b" stroke="{PAGE}" stroke-width="5" paint-order="stroke">{n}</text>'
        )
    s.append("</svg>")
    page(
        "line-height",
        "Line height falls as the size grows",
        "Line height over size, for each style that publishes one. A larger dot is a value that more systems share. The squares are the route of ADR 0032.",
        "".join(s),
    )


def tracking():
    names = [
        "Material 3",
        "Carbon",
        "Polaris",
        "Cloudscape",
        "Radix Themes",
        "Geist",
    ]
    series = {
        n: sorted(
            {
                (r["size"], r["tracking"])
                for r in web
                if r["system"] == n and r["tracking"] is not None
            }
        )
        for n in names
    }
    series["Apple, SF Pro"] = [tuple(p) for p in sf if p[0] >= 9]
    zero = ("Spectrum 2", "Atlassian", "Guardian Source")
    series["Spectrum 2, Atlassian, Guardian"] = sorted(
        {(r["size"], 0) for r in web if r["system"] in zero}
    )
    w, h = 352, 290
    lo, hi = math.log(9), math.log(160)
    px = lambda v: 68 + (math.log(v) - lo) / (hi - lo) * (w - 84)
    py = lambda v: 40 + (0.05 - v) / 0.115 * (h - 80)
    cells = []
    for n, pts in series.items():
        s = [
            f'<svg width="{w}" height="{h}" role="img"><text x="0" y="18" class="b">{n}</text>'
        ]
        for v in (0.04, 0, -0.04):
            s.append(
                f'<line x1="60" x2="{w - 8}" y1="{py(v)}" y2="{py(v)}" stroke="{INK if v == 0 else LINE}" stroke-width="{2 if v == 0 else 1}" opacity="{1 if v == 0 else 0.35}"/><text x="52" y="{py(v) + 6}" text-anchor="end" class="s">{v:g}</text>'
            )
        for v in (12, 24, 48, 96):
            s.append(
                f'<text x="{px(v)}" y="{h - 8}" text-anchor="middle" class="s">{v}</text>'
            )
        for v, t in pts:
            s.append(
                f'<circle cx="{px(v)}" cy="{py(t)}" r="{3.5 if n.startswith("Apple") else 6}" fill="{SOFT}" stroke="{PAGE}" stroke-width="1.5"/>'
            )
        cells.append("".join(s) + "</svg>")
    page(
        "tracking",
        "Seven systems change the tracking with the size, and no two are alike",
        "Letter spacing in ems, by size in pixels (points for Apple, from 9 up). Same scales in every panel. The last panel holds the three that set 0 for every style. Tailwind and USWDS offer values apart from their sizes; EUI sets −0.2 px on titles; Fluent, Primer and GOV.UK publish none for their styles.",
        f'<div class="g">{"".join(cells)}</div>',
        ".g{display:grid;grid-template-columns:repeat(4,352px);gap:32px 32px}",
    )


def specimen():
    cells = []
    order = sorted(table, key=lambda t: t["jump"])
    for t in order:
        pick = lambda v, big=False: [
            r for r in web if r["system"] == t["system"] and r["size"] == v
        ]
        big, base, low = (
            pick(t["max"])[0],
            next(r for r in pick(t["base"]) if r["ratio"] == t["baseLine"]),
            pick(t["min"])[0],
        )
        lh = lambda r: r["ratio"] or 1.35
        ls = lambda r: r["tracking"] or 0
        wt = lambda r, d: min(700, r["weight"] or d)
        cells.append(
            f'<div class="c"><div class="n">{t["system"]}<span>{t["max"]:g} / {t["base"]:g} / {t["min"]:g}</span></div><div class="f" style="font-size:{big["size"]}px;line-height:{lh(big)};letter-spacing:{ls(big)}em;font-weight:{500}">7.34 s</div><div style="font-size:{base["size"]}px;line-height:{lh(base)};letter-spacing:{ls(base)}em">from the power on to the passphrase of the disk on the screen.</div><div style="font-size:{low["size"]}px;line-height:{lh(low)};letter-spacing:{ls(low)}em">Median of 3 boots, in a virtual machine.</div></div>'
        )
    cells.append(
        '<div class="c route"><div class="n">Route C, ADR 0032<span>99 / 18 / 18</span></div><div class="u"><div class="f" style="font-size:98.71px;line-height:1;font-weight:500;text-box:trim-both cap alphabetic">7.34 s</div><div style="font-size:18px;line-height:28px;text-box:trim-both cap alphabetic;width:512px">from the power on to the passphrase of the disk on the screen. Median of 3 boots, in a virtual machine with UEFI and two processors.</div></div></div>'
    )
    page(
        "one-result",
        "One result, at the largest, default and smallest size of each system",
        "A mechanical rule, not how each system would set it: the number takes the largest size published, the sentence the default text, the conditions the smallest. All in Barlow and Inter, so that only size, line height and tracking change. Route C, last, sets the conditions at the size of the text.",
        f'<div class="g">{"".join(cells)}</div>',
        f'.g{{display:grid;grid-template-columns:repeat(4,1fr);gap:0 32px;align-items:end}}.c{{padding:20px 0 24px;border-bottom:1px solid {LINE};align-self:stretch;display:flex;flex-direction:column;justify-content:flex-end}}.n{{font:600 16px/24px "Inter T";margin-bottom:auto;display:flex;justify-content:space-between}}.n span{{font-weight:400;color:{SOFT}}}.f{{font-family:"Barlow T";white-space:nowrap}}.route{{grid-column:1/-1}}.route .n{{justify-content:flex-start;gap:24px;margin-bottom:20px}}.u{{display:flex;gap:40px;align-items:end}}',
    )


def figures():
    faces = [
        ("Barlow T", "Barlow 500", 500),
        ("Inter T", "Inter 400", 400),
        ("Literata T", "Literata 400", 400),
        ("JetBrains T", "JetBrains Mono 400", 400),
    ]
    nums = ["1,111.1", "0.34", "119.0", "8,888.8"]
    cols = []
    for f, n, w in faces:
        both = "".join(
            f'<div class="k"><div class="h">{lab}</div>{"".join(f"<div>{x}</div>" for x in nums)}</div>'.replace(
                'class="k"', f'class="k" style="font-variant-numeric:{v}"'
            )
            for lab, v in (("default", "normal"), ("tabular", "tabular-nums"))
        )
        cols.append(
            f'<div class="c"><div class="t">{n}</div><div class="two" style="font:{w} 30px/42px \'{f}\'">{both}</div><div style="font:{w} 30px/42px \'{f}\'">0O 1lI <span style="font-variant-numeric:slashed-zero">0</span> <span style="font-variant-numeric:slashed-zero tabular-nums">0</span></div></div>'
        )
    big = "".join(
        f'<div><div class="h">{lab}</div><div style="font:500 98.71px/1.1 \'Barlow T\';font-variant-numeric:{v}">11.1 s</div></div>'
        for lab, v in (
            ("Barlow, default figures", "proportional-nums"),
            ("Barlow, tabular figures", "tabular-nums"),
        )
    )
    tr = "".join(
        f'<div class="r"><div class="h">{n}</div><div style="font:500 58.71px/1.2 \'Barlow T\';letter-spacing:{t}em">Half the wait for the disk passphrase</div></div>'
        for n, t in (
            ("0, as Spectrum", 0),
            ("−0.015, as Polaris", -0.015),
            ("−0.03, as Cloudscape", -0.03),
            ("−0.06, as Geist", -0.06),
        )
    )
    page(
        "faces",
        "What the four faces do with figures and with the tracking of others",
        "Files of Google Fonts at commit ba5b6e57. The last two characters of each face are the zero with its slash asked for, in default and in tabular figures. In Literata only the tabular one changes, and in Barlow neither.",
        f'<div class="g">{"".join(cols)}</div><div class="p">{big}</div>{tr}',
        f'.g{{display:grid;grid-template-columns:repeat(4,1fr);gap:32px}}.t{{font:600 18px/28px "Inter T"}}.two{{display:flex;gap:28px}}.k{{text-align:right}}.h{{font:400 16px/28px "Inter T";color:{SOFT}}}.p{{display:flex;gap:120px;margin:32px 0}}.r{{display:grid;grid-template-columns:220px 1fr;align-items:center;border-top:1px solid {LINE};padding:6px 0;white-space:nowrap}}',
    )


sizes()
line_height()
tracking()
specimen()
figures()
