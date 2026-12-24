# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, json, numpy as np

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from native import V
from names import M
from norm import norm
from thin import f

J = os.environ["WORK"] + "/"
o = {}
for k in ("fluent-16", "fluent-24", "carbon-16", "octicons-24"):
    p, s = V[k]
    z = k.split("-")[1]
    r = []
    for n in M[s].split():
        if os.path.exists(p % n):
            os.makedirs(J + "native/" + k, exist_ok=True)
            q = J + f"native/{k}/" + n.replace("/", "_") + ".svg"
            open(q, "w").write(norm(s, p % n))
            r.append(f(q)[1][z + "@1"])
    v = np.mean(r, 0)
    o[k] = {
        "n": len(r),
        "light/error": round(float(v[5]), 3),
        "dark/error": round(float(v[7]), 3),
    }
json.dump(o, open(J + "out/thin-native.json", "w"), indent=1)
print(o)
