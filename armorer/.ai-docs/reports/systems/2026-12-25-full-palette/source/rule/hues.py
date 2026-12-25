# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The hues for four equal series: every set of hues, each series on a step of its own, judged on its worst pair."""

import itertools
import sys

from colour import KINDS, contrast, inside, lab, np, shown
from search import GROUND, SPECIAL, STATE, tent

LEVELS = {"light": (45, 52, 59, 64), "dark": (69, 74, 79, 84)}


def judged(sets, peak, chroma, theme):
    """For each set of hues the best order of the steps, its least distance over every kind, and that from the taken colours."""
    levels = LEVELS[theme]
    hues = sorted({h for s in sets for h in s})
    look = np.array(
        [
            [
                (
                    l / 100,
                    tent(l / 100, peak, chroma) if h >= 0 else 0.012,
                    h if h >= 0 else 295,
                )
                for l in levels
            ]
            for h in hues
        ]
    )
    ok = inside(look).all()
    seen = shown(look)
    low = min(abs(contrast(seen, shown(g))).min() for g in GROUND[theme])
    labs = np.stack([lab(seen, k) for k in KINDS])
    d = np.linalg.norm(labs[:, :, :, None, None] - labs[:, None, None], axis=-1)
    kinds = d[:4].min(0)
    taken = np.stack(
        [
            lab(shown(v))
            for v in (*STATE[theme].values(), *SPECIAL[theme].values())
        ]
    )
    away = np.linalg.norm(labs[0][:, :, None] - taken, axis=-1).min(-1)
    at = {h: i for i, h in enumerate(hues)}
    result = {}
    for s in sets:
        i = [at[h] for h in s]
        best = (0,)
        for p in itertools.permutations(range(4)):
            w = min(
                kinds[i[a], p[a], i[b], p[b]]
                for a, b in itertools.combinations(range(4), 2)
            )
            n = min(away[i[a], p[a]] for a in range(4))
            best = max(
                best,
                (round(min(w, n * 1.0), 4), w, n, tuple(levels[q] for q in p)),
            )
        result[s] = best
    return result, ok, low


def main(peak=0.64, chroma=0.10):
    gaps = {
        "olive": range(105, 121, 5),
        "teal": range(185, 211, 5),
        "blue": range(230, 256, 5),
        "pink": range(335, 356, 5),
    }
    kindsets = {
        "olive, teal, blue, pink": list(itertools.product(*gaps.values())),
        "grey, teal, blue, pink": [
            (-1, *s) for s in itertools.product(*list(gaps.values())[1:])
        ],
    }
    for name, sets in kindsets.items():
        found = {t: judged(sets, peak, chroma, t) for t in LEVELS}
        print(
            name,
            f"peak {peak} {chroma}",
            {
                t: f"in sRGB {bool(v[1])}, least Lc {v[2]:.1f}"
                for t, v in found.items()
            },
        )
        order = sorted(
            sets,
            key=lambda s: (
                -min(
                    found["light"][0][s][0] / 0.08,
                    found["dark"][0][s][0] / 0.05,
                )
            ),
        )
        for s in order[:4]:
            print(
                "  ",
                s,
                *[
                    f"{t}: apart {found[t][0][s][1]:.3f} from taken {found[t][0][s][2]:.3f} {found[t][0][s][3]}"
                    for t in LEVELS
                ],
            )


if __name__ == "__main__":
    main(*map(float, sys.argv[1:]))
