# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import sys, os, json

sys.path = [p for p in sys.path if p not in ("", os.getcwd())]
from fontTools.ttLib import TTFont
from fontTools.varLib.instancer import instantiateVariableFont
from fontTools.pens.boundsPen import BoundsPen

D = sys.argv[1]


def load(f, **ax):
    t = TTFont(os.path.join(D, f))
    return instantiateVariableFont(t, ax, inplace=False) if ax else t


S = {}


def sub(t, tag):
    m = {}
    g = t["GSUB"].table
    for fr in g.FeatureList.FeatureRecord:
        if fr.FeatureTag != tag:
            continue
        for i in fr.Feature.LookupListIndex:
            for st in g.LookupList.Lookup[i].SubTable:
                st = getattr(st, "ExtSubTable", st)
                if hasattr(st, "mapping"):
                    m.update(st.mapping)
    return m


def measure(name, t):
    u = t["head"].unitsPerEm
    gs = t.getGlyphSet()
    cm = t.getBestCmap()
    h = t["hmtx"]
    o = t["OS/2"]

    def b(g):
        p = BoundsPen(gs)
        gs[g].draw(p)
        return p.bounds

    adv = lambda gl: [round(h[g][0] / u, 4) for g in gl]
    dg = [cm[ord(c)] for c in "0123456789"]
    tn = sub(t, "tnum")
    pn = sub(t, "pnum")
    tg = [tn.get(g, g) for g in dg]
    lc = [cm[c] for c in range(97, 123)]
    feats = sorted(
        {f.FeatureTag for f in t["GSUB"].table.FeatureList.FeatureRecord}
    )
    r = dict(
        cap=round(b(cm[ord("H")])[3] / u, 4),
        x=round(b(cm[ord("x")])[3] / u, 4),
        fig1=round(b(cm[ord("1")])[3] / u, 4),
        fig7=round(b(cm[ord("7")])[3] / u, 4),
        fig0=[
            round(v / u, 4) for v in (b(cm[ord("0")])[1], b(cm[ord("0")])[3])
        ],
        defw=[min(adv(dg)), max(adv(dg))],
        tnumw=[min(adv(tg)), max(adv(tg))],
        tnum_maps=len(tn),
        pnum="pnum" in feats,
        space=adv([cm[32]])[0],
        period=adv([cm[46]])[0],
        periodtn=adv([tn.get(cm[46], cm[46])])[0],
        lcavg=round(sum(adv(lc)) / 26, 4),
        asc=t["hhea"].ascent / u,
        desc=t["hhea"].descent / u,
        gap=t["hhea"].lineGap / u,
        feats=[
            f
            for f in feats
            if f
            in (
                "tnum",
                "pnum",
                "lnum",
                "onum",
                "zero",
                "frac",
                "sups",
                "subs",
                "ordn",
                "case",
                "calt",
                "ss01",
                "ss02",
                "cv05",
                "cv08",
                "opsz",
                "kern",
                "salt",
                "cpsp",
                "afrc",
                "numr",
            )
        ],
    )
    tb = [b(g) for g in tg]
    r["sb1"] = [round(tb[1][0] / u, 4), round((h[tg[1]][0] - tb[1][2]) / u, 4)]
    S[name] = r


for w, n in (
    (400, "Regular"),
    (500, "Medium"),
    (600, "SemiBold"),
    (700, "Bold"),
):
    measure(f"Barlow {w}", load(f"barlow-Barlow-{n}.ttf"))
for w in (400, 500, 600):
    for o in (14, 18, 32):
        measure(
            f"Inter {w} opsz{o}", load("inter-Inter-var.ttf", wght=w, opsz=o)
        )
for o in (12, 18, 24):
    measure(
        f"Literata 400 opsz{o}",
        load("literata-Literata-var.ttf", wght=400, opsz=o),
    )
measure(
    "Literata 600 opsz18", load("literata-Literata-var.ttf", wght=600, opsz=18)
)
for w in (400, 600):
    measure(
        f"JetBrains Mono {w}",
        load("jetbrainsmono-JetBrainsMono-var.ttf", wght=w),
    )
for f in (
    "inter-Inter-var.ttf",
    "literata-Literata-var.ttf",
    "jetbrainsmono-JetBrainsMono-var.ttf",
):
    t = TTFont(os.path.join(D, f))
    S[f] = {
        a.axisTag: [a.minValue, a.defaultValue, a.maxValue]
        for a in t["fvar"].axes
    } | {"version": t["name"].getDebugName(5)}
S["barlow"] = TTFont(os.path.join(D, "barlow-Barlow-Regular.ttf"))[
    "name"
].getDebugName(5)
json.dump(S, open(sys.argv[2], "w"), indent=1)
for k, v in S.items():
    print(k, json.dumps(v))
