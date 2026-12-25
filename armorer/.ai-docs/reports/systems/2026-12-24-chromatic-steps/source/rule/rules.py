# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Which rule gives back the eight signed chromatic steps exactly, and what it leaves undecided."""

import sys, pathlib, itertools, math

sys.path.insert(0, str(pathlib.Path(__file__).parent.parent))
from probe import probe

SIGNED = {
    (27, 42): 0.09,
    (27, 47): 0.10,
    (27, 84): 0.05,
    (80, 45): 0.06,
    (80, 84): 0.05,
    (150, 45): 0.07,
    (150, 84): 0.065,
    (273.81, 72): 0.05,
}
HUES = [27, 80, 150, 273.81]
VOID = (0.1015, 0.0087)
PAPER = (0.9934, 0.00448)


def rnd(x, q):
    return round(math.floor(x / q + 0.5 + 1e-9) * q, 6)


def tent(l, lp, cp):
    a, b = (VOID, (lp, cp)) if l <= lp else ((lp, cp), PAPER)
    return b[1] * (l - a[0]) / (b[0] - a[0]) + a[1] * (b[0] - l) / (b[0] - a[0])


def frange(a, b, s):
    return [round(a + i * s, 6) for i in range(int(round((b - a) / s)) + 1)]


cm = dict(
    zip(SIGNED, probe(limits=[(s / 100, h) for h, s in SIGNED])["limits"])
)


def report(name, params, fit):
    exact = [k for k in SIGNED if abs(fit[k] - SIGNED[k]) < 1e-9]
    cols = {}
    for (h, s), c in SIGNED.items():
        cols[f"a{h}.{s}"] = (s / 100, c, h)
        cols[f"b{h}.{s}"] = (s / 100, fit[(h, s)], h)
    r = probe(cols)
    moved = [
        f"{h}.{s} {SIGNED[(h, s)]}>{fit[(h, s)]:.4g}"
        for (h, s) in SIGNED
        if r["hex"].get(f"a{h}.{s}") != r["hex"].get(f"b{h}.{s}")
    ]
    print(
        f"{name}: {params} numbers, {len(exact)} of 8 exact, HEX moved {len(moved)}: {'; '.join(moved)}"
    )


def score(fit):
    return (
        sum(abs(fit[k] - SIGNED[k]) > 1e-9 for k in fit),
        sum(abs(fit[k] - SIGNED[k]) for k in fit),
    )


print(
    "share of the most vivid colour sRGB holds:",
    {f"{h}.{s}": round(c / cm[(h, s)], 3) for (h, s), c in SIGNED.items()},
)
for q in (0.005, 0.001):
    fit = {}
    for h in HUES:
        ks = [k for k in SIGNED if k[0] == h]
        best = min(
            (
                {k: rnd(cm[k] * sh, q) for k in ks}
                for sh in frange(0.1, 1, 0.001)
            ),
            key=score,
        )
        fit |= best
    report(f"one share of the gamut for each hue, steps of {q}", 4, fit)
    best = None
    for lp in frange(0.3, 0.9, 0.01):
        f = {}
        for h in HUES:
            ks = [k for k in SIGNED if k[0] == h]
            f |= min(
                (
                    {k: rnd(tent(k[1] / 100, lp, cp), q) for k in ks}
                    for cp in frange(0.04, 0.17, 0.001)
                ),
                key=score,
            )
        if best is None or score(f) < score(best[0]):
            best = (f, lp)
    report(
        f"one tent for all, its peak at L {best[1]}, a strength for each hue, steps of {q}",
        5,
        best[0],
    )
    fit = {}
    free = {}
    for h in HUES:
        ks = [k for k in SIGNED if k[0] == h]
        ok = []
        for lp in frange(0.2, 0.95, 0.01):
            for cp in frange(0.04, 0.177, 0.001):
                f = {k: rnd(tent(k[1] / 100, lp, cp), q) for k in ks}
                if score(f)[0] == 0:
                    ok.append((lp, cp))
                if h not in fit or score(f) < score(fit[h]):
                    fit[h] = f
        free[h] = ok
    report(
        f"a tent for each hue, steps of {q}",
        8,
        {k: v for f in fit.values() for k, v in f.items()},
    )
    for h in HUES:
        ok = free[h]
        if not ok:
            print(f"   H {h}: no tent holds its signed steps")
            continue
        print(
            f"   H {h}: {len(ok)} tents hold its signed steps; they give "
            + ", ".join(
                f"step {s} C {min(rnd(tent(s / 100, *p), q) for p in ok)} to {max(rnd(tent(s / 100, *p), q) for p in ok)}"
                for s in (25, 35, 55, 60, 65, 75, 95)
            )
        )
