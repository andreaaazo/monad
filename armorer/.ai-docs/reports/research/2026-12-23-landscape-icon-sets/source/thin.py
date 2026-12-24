# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import os, sys, glob, json, numpy as np

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from measure import ras
from skimage.morphology import skeletonize
from scipy.ndimage import maximum_filter
from concurrent.futures import ProcessPoolExecutor

J = os.environ["WORK"] + "/"
L = json.load(open(J + "out/lut.json"))
SZ = (16, 18, 20, 24)


def f(p):
    s = open(p).read()
    a, w = ras(s, 1152)
    sk = skeletonize(a > 0.5)
    ys, xs = np.where(sk)
    r = {}
    for px in SZ:
        for dpr in (1, 2):
            b, _ = ras(s, px * dpr)
            k = px * dpr / 1152
            m = maximum_filter(b, 3)
            r[f"{px}@{dpr}"] = m[(ys * k).astype(int), (xs * k).astype(int)]
    return os.path.basename(os.path.dirname(p)), {
        k: np.percentile(v, [10, 25, 50]).tolist()
        + [
            float((v < 0.75).mean()),
            float(v.mean()),
            float((v < 0.54).mean()),
            float((v < 0.60).mean()),
            float((v < 0.72).mean()),
            float((v < 0.94).mean()),
        ]
        for k, v in r.items()
    }


if __name__ == "__main__":
    o = {}
    with ProcessPoolExecutor(12) as ex:
        for s, r in ex.map(
            f, sorted(glob.glob(J + "norm/*/*.svg")), chunksize=6
        ):
            o.setdefault(s, []).append(r)
    R = {}
    for s, v in sorted(o.items()):
        R[s] = {
            k: np.mean([x[k] for x in v], 0).round(3).tolist() for k in v[0]
        }
        print(
            s,
            " ".join(
                f"{k}:p10={R[s][k][0]:.2f},mean={R[s][k][4]:.2f},errL={L['light/error'][int(R[s][k][4] * 100)]:.0f},ctlL={L['light/control'][int(R[s][k][4] * 100)]:.0f}"
                for k in ("16@1", "18@1", "20@1", "24@1")
            ),
        )
    json.dump(R, open(J + "out/thin.json", "w"), indent=1)
