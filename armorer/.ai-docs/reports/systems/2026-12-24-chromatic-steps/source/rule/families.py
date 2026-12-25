# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The families that a tent for each hue gives: their steps, HEX, use of the gamut and contrast."""

import json, pathlib, sys

sys.path[:0] = [
    str(pathlib.Path(__file__).parent),
    str(pathlib.Path(__file__).parent.parent),
]
import io, contextlib

with contextlib.redirect_stdout(io.StringIO()):
    from rules import SIGNED, HUES, rnd, tent, frange, VOID, PAPER, probe
Q = 0.005


def holds(h):
    ks = [k for k in SIGNED if k[0] == h]
    return [
        (l, c)
        for l in frange(0.2, 0.95, 0.01)
        for c in frange(0.04, 0.177, 0.001)
        if all(
            abs(rnd(tent(k[1] / 100, l, c), Q) - SIGNED[k]) < 1e-9 for k in ks
        )
    ]


flux = (0.619587963, 0.072021312)
through = [
    p for p in holds(273.81) if abs(tent(flux[0], *p) - flux[1]) <= Q / 2
]
print(
    "tents of H 273.81 that hold 274.72:",
    len(holds(273.81)),
    "; that pass by Flux Blue too, within half a step:",
    len(through),
    through[:4],
)
print(
    "Flux Blue as the peak gives 274.72 C",
    round(tent(0.72, *flux), 4),
    "signed",
    SIGNED[(273.81, 72)],
)
PEAK = {
    h: sorted(holds(h), key=lambda p: p[1])[len(holds(h)) // 2]
    for h in HUES
    if h != 273.81
}
PEAK[273.81] = min(
    holds(273.81),
    key=lambda p: abs(p[0] - 0.62) + abs(tent(flux[0], *p) - flux[1]) * 10,
)
print("peaks", PEAK)
GRID = [20, 30, 38, 47, 56, 65, 74, 84, 92]
swap = {27: {38: 42}, 80: {47: 45}, 150: {47: 45}, 273.81: {74: 72}}
fam = {}
for h in HUES:
    for s in sorted(
        {swap[h].get(s, s) for s in GRID} | {k[1] for k in SIGNED if k[0] == h}
    ):
        fam[f"{round(h)}.{s}"] = (s / 100, rnd(tent(s / 100, *PEAK[h]), Q), h)
fam["27.88"] = (0.88, rnd(tent(0.88, *PEAK[27]), Q), 27)
r = probe(fam)
assert not r["outside"], r["outside"]
signed = {f"{round(h)}.{s}" for h, s in SIGNED}
out = {
    n: {"lch": v, "hex": r["hex"][n], "signed": n in signed}
    for n, v in fam.items()
}
assert all(
    out[f"{round(h)}.{s}"]["lch"][1] == c for (h, s), c in SIGNED.items()
)
json.dump(
    out, open(pathlib.Path(__file__).parent / "families.json", "w"), indent=1
)
for n, v in out.items():
    print(n, v["lch"][1], v["hex"], *["signed"] * v["signed"])
print("27.88 is tried for the pressed Delete alone, and is not counted")
print(
    len(out) - 1,
    "steps,",
    len(signed),
    "signed and with a role,",
    len(out) - 1 - len(signed),
    "with none",
)
