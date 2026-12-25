# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What a family of Signal Violet and of Resonance Ember would be: a tent with its peak at the brand colour, as for the others."""

import contextlib, io, json, math, pathlib, sys

HERE = pathlib.Path(__file__).parent
sys.path[:0] = [str(HERE), str(HERE.parent)]
with contextlib.redirect_stdout(io.StringIO()):
    from rules import probe, rnd, tent

GRID = (20, 30, 38, 47, 56, 65, 74, 84, 92)
ANCHOR = {
    "299": (0.709587963, 0.176901996, 298.81),
    "59": (0.664587963, 0.094639557, 58.81),
}
limits = probe(limits=[(s / 100, a[2]) for a in ANCHOR.values() for s in GRID])[
    "limits"
]
steps = {}
for (h, s), top in zip([(h, s) for h in ANCHOR for s in GRID], limits):
    light, chroma, hue = ANCHOR[h]
    asked = rnd(tent(s / 100, light, chroma), 0.005)
    steps[f"{h}.{s}"] = (s / 100, min(asked, math.floor(top * 200) / 200), hue)
    if asked > top:
        print(f"{h}.{s}: the rule asks C {asked:.3f}, sRGB holds {top:.3f}")
families = {
    k: v["lch"] for k, v in json.load(open(HERE / "families.json")).items()
}
shown = probe(steps)
assert not shown["outside"], shown["outside"]
json.dump(
    {n: {"lch": v, "hex": shown["hex"][n]} for n, v in steps.items()},
    open(HERE / "brand.json", "w"),
    indent=1,
)


def apart(one, other):
    (l, c, h), (m, d, i) = one, other
    turn = math.radians(h - i)
    return math.sqrt((l - m) ** 2 + c * c + d * d - 2 * c * d * math.cos(turn))


print("OKLab distance, step by step, at one lightness:")
for name, pairs in {
    "59 from 80": ("59", "80"),
    "59 from 27": ("59", "27"),
    "27 from 80": ("27", "80"),
    "299 from 274": ("299", "274"),
}.items():
    one, other = ({**steps, **families}, pairs)
    found = {
        s: apart(one[f"{other[0]}.{s}"], one[f"{other[1]}.{s}"])
        for s in GRID
        if f"{other[0]}.{s}" in one and f"{other[1]}.{s}" in one
    }
    print(f"{name:13}", "  ".join(f"{s} {d:.3f}" for s, d in found.items()))
for name, one, other in (
    ("Resonance Ember from 80.65", ANCHOR["59"], families["80.65"]),
    ("Resonance Ember from 27.65", ANCHOR["59"], families["27.65"]),
):
    print(f"{name}: {apart(one, other):.3f}")
