# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The four hues for equal series, as the rule would write them: every set that keeps each limit, and what each keeps beyond it.

The limits are what is already signed: any two series are as far apart as the greys in four kinds of sight, each series is
as far from a state, the node and the lines as two states are from each other, a mark has Lc 45, and two series are 0.04
apart with no colour. Then the sets are ordered by the smallest of their margins, each as a share of its limit.
"""

import itertools

from colour import KINDS, contrast, inside, lab, np, shown
from joint import limits
from search import GROUND, SPECIAL, STATE, tent

LEVELS = {"light": (45, 52, 59, 64), "dark": (69, 74, 79, 84)}
HUES = (
    range(95, 131, 5),
    range(180, 211, 5),
    range(225, 261, 5),
    range(330, 351, 5),
)
CHOSEN = (110, 195, 245, 340)
MEANT = (27, 58.81, 80, 150, 273.81, 298.81)


def clear(hues):
    """How many degrees the nearest hue with a meaning is from any of these."""
    return min(min(abs(h - m), 360 - abs(h - m)) for h in hues for m in MEANT)


def main(peak=0.62, chroma=0.09):
    sets = list(itertools.product(*HUES))
    found = {}
    for theme, levels in LEVELS.items():
        held = limits(theme)
        hues = sorted({h for s in sets for h in s})
        look = np.array(
            [
                [
                    (
                        l / 100,
                        round(tent(l / 100, peak, chroma) / 0.005) * 0.005,
                        h,
                    )
                    for l in levels
                ]
                for h in hues
            ]
        )
        seen = shown(look)
        lc = np.min([abs(contrast(seen, shown(g))) for g in GROUND[theme]], 0)
        labs = np.stack([lab(seen, k) for k in KINDS])
        d = np.linalg.norm(
            labs[:, :, :, None, None] - labs[:, None, None], axis=-1
        )
        special = np.stack(
            [
                lab(shown(v))
                for v in (*STATE[theme].values(), *SPECIAL[theme].values())
            ]
        )
        away = np.linalg.norm(labs[0][:, :, None] - special, axis=-1).min(-1)
        states = [
            np.stack([lab(shown(v), k) for v in STATE[theme].values()])
            for k in list(KINDS)[:4]
        ]
        near = np.min(
            [
                np.linalg.norm(labs[i][:, :, None] - states[i], axis=-1).min(-1)
                for i in range(4)
            ],
            0,
        )
        good = inside(look)
        at = {h: i for i, h in enumerate(hues)}
        for s in sets:
            for p in itertools.permutations(range(4)):
                cells = [(at[h], q) for h, q in zip(s, p)]
                pairs = [(*a, *b) for a, b in itertools.combinations(cells, 2)]
                kept = {
                    "apart": min(d[:4].min(0)[c] for c in pairs)
                    / held["vision"],
                    "no colour": min(d[4][c] for c in pairs) / 0.04,
                    "from what is taken": min(away[c] for c in cells)
                    / held["taken"],
                    "Lc": min(lc[c] for c in cells) / 45,
                }
                if all(good[c] for c in cells) and min(kept.values()) >= 0.9995:
                    found.setdefault(s, {}).setdefault(theme, []).append(
                        (
                            min(kept.values()),
                            tuple(levels[q] for q in p),
                            kept,
                            min(near[c] for c in cells),
                        )
                    )
    rows = [
        (
            min(max(r[0] for r in t["light"]), max(r[0] for r in t["dark"])),
            s,
            max(t["light"], key=lambda r: r[0]),
            max(t["dark"], key=lambda r: r[0]),
        )
        for s, t in found.items()
        if len(t) == 2
    ]
    rows.sort(key=lambda r: -r[0])
    print(
        f"peak {peak} {chroma}: {len(rows)} of {len(sets)} sets keep every limit in both themes"
    )
    if any(r[1] == CHOSEN for r in rows):
        print(
            f"  the chosen set is {clear(CHOSEN):.1f} degrees from a hue with a meaning; {sum(clear(r[1]) > clear(CHOSEN) for r in rows)} sets are further, the furthest {max(clear(r[1]) for r in rows):.1f}"
        )
    place = next((i for i, r in enumerate(rows) if r[1] == CHOSEN), None)
    for i, (score, s, l, dk) in enumerate(rows):
        if i < 6 or i == place:
            print(
                f"  {i + 1:3} {s} margin {score:.3f}",
                *[
                    f"| {q[1]} "
                    + " ".join(f"{k} {v:.2f}" for k, v in q[2].items())
                    + f"; a state in the worst sight {q[3]:.3f}"
                    for q in (l, dk)
                ],
            )


if __name__ == "__main__":
    import sys

    main(*map(float, sys.argv[1:]))
