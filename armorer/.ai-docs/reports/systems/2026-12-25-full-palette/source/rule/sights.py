# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Whether four hues exist that keep every limit of joint.py and stay further from the states in every kind of sight than the chosen ones."""

import itertools

from colour import KINDS, contrast, inside, lab, np, shown
from joint import limits
from search import GROUND, SPECIAL, STATE, tent

LEVELS = {"light": (45, 52, 59, 64), "dark": (69, 74, 79, 84)}
FOUR = list(KINDS)[:4]
SETS = [
    s
    for s in itertools.product(
        range(95, 131, 5),
        range(170, 221, 5),
        range(225, 266, 5),
        range(325, 356, 5),
    )
]
for peak, chroma in ((0.62, 0.09), (0.62, 0.10), (0.66, 0.10)):
    worst = {}
    for theme, levels in LEVELS.items():
        held = limits(theme)
        hues = sorted({h for s in SETS for h in s})
        look = np.array(
            [
                [(l / 100, tent(l / 100, peak, chroma), h) for l in levels]
                for h in hues
            ]
        )
        seen = shown(look)
        good = inside(look)
        lc = np.min([abs(contrast(seen, shown(g))) for g in GROUND[theme]], 0)
        labs = np.stack([lab(seen, k) for k in KINDS])
        d = np.linalg.norm(
            labs[:, :, :, None, None] - labs[:, None, None], axis=-1
        )
        vision, grey = d[:4].min(0), d[4]
        special = np.stack(
            [
                lab(shown(v))
                for v in (*STATE[theme].values(), *SPECIAL[theme].values())
            ]
        )
        away = np.linalg.norm(labs[0][:, :, None] - special, axis=-1).min(-1)
        near = np.min(
            [
                np.linalg.norm(
                    labs[i][:, :, None]
                    - np.stack(
                        [lab(shown(v), k) for v in STATE[theme].values()]
                    ),
                    axis=-1,
                ).min(-1)
                for i, k in enumerate(FOUR)
            ],
            0,
        )
        at = {h: i for i, h in enumerate(hues)}
        for s in SETS:
            i = [at[h] for h in s]
            best = (-1, None)
            for p in itertools.permutations(range(4)):
                pairs = [
                    (i[a], p[a], i[b], p[b])
                    for a, b in itertools.combinations(range(4), 2)
                ]
                if (
                    all(
                        good[i[a], p[a]]
                        and lc[i[a], p[a]] >= 45
                        and away[i[a], p[a]] >= held["taken"] - 0.0005
                        for a in range(4)
                    )
                    and min(vision[c] for c in pairs) >= held["vision"] - 0.0005
                    and min(grey[c] for c in pairs) >= 0.04
                ):
                    best = max(
                        best,
                        (
                            min(near[i[a], p[a]] for a in range(4)),
                            tuple(levels[q] for q in p),
                        ),
                    )
            worst.setdefault(s, []).append(best)
    kept = sorted(
        (
            (min(w[0][0], w[1][0]), s, w)
            for s, w in worst.items()
            if min(w[0][0], w[1][0]) >= 0
        ),
        reverse=True,
    )
    print(
        f"peak {peak} {chroma}: {len(kept)} of {len(SETS)} sets keep every limit"
    )
    for score, s, w in kept[:3]:
        print(
            f"  from a state, in the worst sight, {score:.3f} {s}",
            *[f"{steps} {far:.3f}" for far, steps in w],
        )
