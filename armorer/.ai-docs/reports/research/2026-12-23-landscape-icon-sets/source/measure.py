# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, io, json, random, re, glob
import numpy as np
from concurrent.futures import ProcessPoolExecutor
from PIL import Image
import resvg_py
from scipy.ndimage import distance_transform_edt as edt
from skimage.morphology import skeletonize

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from names import S, C, M
from norm import norm

J = os.environ["WORK"] + "/"


def ras(svg, px):
    m = re.search(r'viewBox="([^"]+)"', svg)
    w = float(m.group(1).split()[2])
    b = bytes(resvg_py.svg_to_bytes(svg_string=svg, width=px, height=px))
    return np.asarray(Image.open(io.BytesIO(b)).convert("RGBA"))[
        ..., 3
    ] / 255.0, w


def stroke(svg):
    a, w = ras(svg, 1024)
    m = a > 0.5
    m = np.pad(m, 4)
    d = edt(m)
    s = skeletonize(m)
    v = 2 * d[s] * w / 1024
    v = v[v > w * 0.02]
    h, e = np.histogram(v, bins=np.arange(0, w * 0.4, w / 480))
    i = h.argmax()
    return float(
        np.median(
            v[
                (v >= e[max(i - 2, 0)])
                & (v <= e[i + 3 if i + 3 < len(e) else -1])
            ]
        )
    ), float((np.abs(v - e[i]) < w / 80).mean())


def bbox(svg, px=512):
    a, w = ras(svg, px)
    ys, xs = np.where(a > 0.5)
    k = w / px
    if len(xs) == 0:
        return None
    return [
        xs.min() * k,
        ys.min() * k,
        (xs.max() + 1) * k,
        (ys.max() + 1) * k,
        w,
        float(a.mean()),
    ]


def corner(svg):
    a, w = ras(svg, 2048)
    m = a > 0.5
    ys, xs = np.where(m)
    k = w / 2048
    x0, y1 = xs.min(), ys.max()
    n = 700
    line = np.array([m[y1 - i, x0 + i] for i in range(n)])
    on = np.where(line)[0]
    o = on[0]
    off = np.where(~line[o:])[0]
    e = o + off[0] if len(off) else None
    ro = o * k / (1 - 1 / np.sqrt(2))
    my = int((ys.min() + ys.max()) / 2)
    row = m[int(ys.min() + (ys.max() - ys.min()) * 0.6)]
    r = np.where(row[x0:])[0][0]
    q = np.where(~row[x0 + r :])[0][0]
    t = q * k
    ri = ((e * k) - t) / (1 - 1 / np.sqrt(2)) if e else None
    return [
        round(float(ro), 2),
        round(float(ri), 2) if ri is not None else None,
        round(float(t), 2),
    ]


def crisp(svg, px):
    a, _ = ras(svg, px)
    return float((4 * a * (1 - a)).sum() / a.sum()), float(a.max())


def one(a):
    s, c, p = a
    svg = open(p).read()
    r = {"stroke": stroke(svg), "bbox": bbox(svg)}
    r["crisp"] = {
        str(px): crisp(svg, px)[0]
        for px in (16, 18, 20, 24, 28, 32, 36, 40, 48)
    }
    if c in ("calendar", "copy", "file"):
        r["corner"] = corner(svg)
    return s, c, r


def bb(a):
    s, p = a
    try:
        return s, bbox(norm(s, p), 256)
    except Exception as e:
        return s, None


if __name__ == "__main__":
    jobs = [
        (os.path.basename(os.path.dirname(p)), os.path.basename(p)[:-4], p)
        for p in sorted(glob.glob(J + "norm/*/*.svg"))
    ]
    random.seed(7)
    allj = []
    n = {}
    for s, f in S.items():
        pat = f.replace("%s", "*")
        g = (
            sorted(glob.glob(pat))
            if s != "remix"
            else sorted(
                glob.glob(J + "pkg/remixicon/package/icons/*/*-line.svg")
            )
        )
        n[s] = len(g)
        allj += [
            (s, p) for p in (g if len(g) <= 400 else random.sample(g, 400))
        ]
    out = {}
    ext = {}
    with ProcessPoolExecutor(12) as ex:
        for s, c, r in ex.map(one, jobs, chunksize=8):
            out.setdefault(s, {})[c] = r
        for s, b in ex.map(bb, allj, chunksize=40):
            if b:
                ext.setdefault(s, []).append(b)
    res = {}
    for s, d in out.items():
        w = d["search"]["bbox"][4]
        st = [x["stroke"][0] for x in d.values()]
        r = {
            "canvas": w,
            "stroke_median": round(float(np.median(st)), 3),
            "stroke_min": round(min(st), 3),
            "stroke_max": round(max(st), 3),
            "circle": round(d["info"]["bbox"][2] - d["info"]["bbox"][0], 2),
            "calendar": [
                round(d["calendar"]["bbox"][2] - d["calendar"]["bbox"][0], 2),
                round(d["calendar"]["bbox"][3] - d["calendar"]["bbox"][1], 2),
            ],
            "corner": {k: d[k]["corner"] for k in ("calendar", "copy", "file")},
            "crisp": {
                px: round(
                    float(np.mean([x["crisp"][px] for x in d.values()])), 3
                )
                for px in d["search"]["crisp"]
            },
        }
        if s in ext:
            e = np.array(ext[s])
            ww = e[:, 4]
            mx = np.maximum(e[:, 2] - e[:, 0], e[:, 3] - e[:, 1]) / ww
            pad = (
                np.minimum.reduce(
                    [e[:, 0], e[:, 1], ww - e[:, 2], ww - e[:, 3]]
                )
                / ww
            )
            r.update(
                count=n[s],
                sample=len(e),
                extent_median=round(float(np.median(mx)), 3),
                extent_p95=round(float(np.percentile(mx, 95)), 3),
                pad_p5=round(float(np.percentile(pad, 5)), 3),
                ink=round(float(np.median(e[:, 5])), 3),
            )
        res[s] = r
    json.dump(res, open(J + "out/measures.json", "w"), indent=1, sort_keys=True)
    for s, r in sorted(res.items()):
        print(s, json.dumps({k: v for k, v in r.items()}))
