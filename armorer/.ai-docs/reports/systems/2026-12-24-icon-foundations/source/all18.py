# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json, re, sys
from itertools import combinations
import numpy as np

sys.argv, keep = sys.argv[:1], sys.argv[1:]
from alike import draw, extent

icons = json.load(open("src/icons.json"))["icons"]
v = json.load(open("out/versions.json"))
signs = v[next(k for k in v if k.startswith(keep[0]))]
body = {
    n: signs[n]
    if i["source"] == "armorer"
    else re.sub(
        r"^.*?<svg[^>]*>|</svg>\s*$",
        "",
        open(f"set/{i['file']}.svg").read(),
        flags=re.S,
    )
    for n, i in icons.items()
}
worst = {}
for px in (16, 18, 20, 36):
    d = {k: draw(b, px) for k, b in body.items()}
    for a, b in combinations(body, 2):
        r = float(np.corrcoef(d[a].ravel(), d[b].ravel())[0, 1])
        if r > worst.get((a, b), (-1, 0))[0]:
            worst[a, b] = (r, px)
order = sorted(worst.items(), key=lambda x: -x[1][0])
print(f"{len(order)} pairs; over 0.75: {sum(r > 0.75 for _, (r, _) in order)}")
print("  ".join(f"{a}/{b} {r:.2f} at {px}" for (a, b), (r, px) in order[:10]))
for k, b in body.items():
    x0, y0, x1, y1 = extent(b)
    print(
        f"{k:11} ink {draw(b, 320).sum() / 320**2:.3f}  from {x0},{y0} to {x1},{y1}  middle of the ink off by {(y0 + y1) / 2 - 8:+.2f}/16 em, {((y0 + y1) / 2 - 8) / 16 * 18:+.2f} px at 18"
    )
