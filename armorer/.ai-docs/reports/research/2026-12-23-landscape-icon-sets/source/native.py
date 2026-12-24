# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, glob, json, numpy as np

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from measure import stroke, bbox, corner
from norm import norm
from names import M, C, S
from concurrent.futures import ProcessPoolExecutor

J = os.environ["WORK"] + "/"
P = J + "pkg/"
V = {}
for z in (12, 16, 20, 24, 28, 32, 48):
    V[f"fluent-{z}"] = (
        P + f"_fluentui_svg-icons/package/icons/%s_{z}_regular.svg",
        "fluent",
    )
for z in (16, 20, 24, 32):
    V[f"carbon-{z}"] = (P + f"_carbon_icons/package/svg/{z}/%s.svg", "carbon")
for z in (12, 16, 24):
    V[f"octicons-{z}"] = (
        P + f"_primer_octicons/package/build/svg/%s-{z}.svg",
        "octicons",
    )
for w in ("thin", "light", "bold"):
    V[f"phosphor-{w}"] = (
        P + f"_phosphor-icons_core/package/assets/{w}/%s-{w}.svg",
        "phosphor",
    )


def f(a):
    k, p = a
    if not os.path.exists(p):
        return k, None
    s = norm(k.split("-")[0], p)
    return k, (stroke(s)[0], bbox(s)[4])


if __name__ == "__main__":
    jobs = [(k, p % n) for k, (p, s) in V.items() for n in M[s].split()]
    jobs += [
        (d, p)
        for d in ("material-20", "material", "material-40", "material-48")
        for p in glob.glob(J + f"norm/{d}/*.svg")
    ]
    o = {}
    with ProcessPoolExecutor(12) as ex:
        for k, r in ex.map(f, jobs, chunksize=6):
            if r:
                o.setdefault(k, []).append(r)
    res = {
        k: {
            "n": len(v),
            "canvas": v[0][1],
            "stroke": round(float(np.median([x[0] for x in v])), 3),
            "share": round(float(np.median([x[0] for x in v])) / v[0][1], 4),
        }
        for k, v in o.items()
    }
    json.dump(res, open(J + "out/native.json", "w"), indent=1)
    [print(k, v) for k, v in res.items()]
