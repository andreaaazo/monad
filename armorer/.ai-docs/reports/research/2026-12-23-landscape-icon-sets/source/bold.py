# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, json, numpy as np

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from native import V
from names import M
from norm import norm
from thin import f
from measure import crisp, bbox, stroke

J = os.environ["WORK"] + "/"
p, s = V["phosphor-bold"]
d = J + "norm-bold/phosphor-bold/"
os.makedirs(d, exist_ok=True)
r = []
c = {16: [], 18: [], 20: []}
w = []
for n in M[s].split():
    q = d + n + ".svg"
    t = norm(s, p % n)
    open(q, "w").write(t)
    r.append(f(q)[1])
    w.append(stroke(t)[0] / 256)
    for z in c:
        c[z].append(crisp(t, z)[0])
    if n == "info":
        b = bbox(t)
o = {
    "n": len(r),
    "stroke": round(float(np.median(w)), 4),
    "circle": round((b[2] - b[0]) / 256, 3),
    "crisp": {str(z): round(float(np.mean(v)), 3) for z, v in c.items()},
    "lost": {
        k: [round(float(np.mean([x[k][i] for x in r])), 3) for i in (5, 7)]
        for k in ("16@1", "18@1", "20@1")
    },
}
json.dump(o, open(J + "out/bold.json", "w"), indent=1)
print(o)
