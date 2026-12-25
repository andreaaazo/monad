# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""The four hues for equal series, judged in both themes at once against what is already signed.

A set is as good as its weakest ratio: how far apart its series are against the four signed greys, and how far each is
from a state, the node and the structure against the least distance the signed states keep from each other.
"""

import itertools
import sys

from colour import KINDS, contrast, lab, np, shown
from hues import LEVELS
from search import GROUND, SPECIAL, STATE, tent

GREYS = {
    "light": ("#4A4954", "#63626C", "#7B7982", "#939199"),
    "dark": ("#D2D0D5", "#C2BFC6", "#B2B0B6", "#9F9DA5"),
}


def least(labs):
    return min(
        np.linalg.norm(a - b) for a, b in itertools.combinations(labs, 2)
    )


def limits(theme):
    from colour import bytes_of

    greys = np.array([bytes_of(g) for g in GREYS[theme]])
    states = np.array([shown(v) for v in STATE[theme].values()])
    seen = [least(lab(greys, k)) for k in list(KINDS)[:4]]
    return {
        "vision": min(seen),
        "grey": least(lab(greys, "no colour")),
        "taken": least(lab(states)),
    }


def orders(sets, peak, chroma, theme, levels):
    hues = sorted({h for s in sets for h in s})
    seen = shown(
        np.array(
            [
                [(l / 100, tent(l / 100, peak, chroma), h) for l in levels]
                for h in hues
            ]
        )
    )
    lc = np.min([abs(contrast(seen, shown(g))) for g in GROUND[theme]], 0)
    labs = np.stack([lab(seen, k) for k in KINDS])
    d = np.linalg.norm(labs[:, :, :, None, None] - labs[:, None, None], axis=-1)
    vision, grey = d[:4].min(0), d[4]
    taken = np.stack(
        [
            lab(shown(v))
            for v in (*STATE[theme].values(), *SPECIAL[theme].values())
        ]
    )
    away = np.linalg.norm(labs[0][:, :, None] - taken, axis=-1).min(-1)
    at = {h: i for i, h in enumerate(hues)}
    for s in sets:
        i = [at[h] for h in s]
        for p in itertools.permutations(range(len(levels)), 4):
            pairs = [
                (i[a], p[a], i[b], p[b])
                for a, b in itertools.combinations(range(4), 2)
            ]
            yield (
                s,
                tuple(levels[q] for q in p),
                min(vision[c] for c in pairs),
                min(grey[c] for c in pairs),
                min(away[i[a], p[a]] for a in range(4)),
                min(lc[i[a], p[a]] for a in range(4)),
            )


def main(peak=0.66, chroma=0.10):
    sets = list(
        itertools.product(
            (110, 115, 120),
            (185, 190, 195, 200, 205),
            (225, 230, 235, 240, 245, 250),
            (335, 340, 345, 350),
        )
    )
    found = {}
    for theme, levels in LEVELS.items():
        held = limits(theme)
        print(
            theme, "signed:", {k: round(float(v), 3) for k, v in held.items()}
        )
        for s, steps, vision, grey, away, lc in orders(
            sets, peak, chroma, theme, levels
        ):
            score = min(
                vision / held["vision"],
                away / held["taken"],
                1 if lc >= 45 and grey >= 0.04 else 0,
            )
            found.setdefault(s, {}).setdefault(theme, []).append(
                (score, steps, vision, grey, away, lc)
            )
    for same in (False, True):
        rows = []
        for s, t in found.items():
            pairs = [
                (l, d)
                for l in t["light"]
                for d in t["dark"]
                if not same
                or np.argsort(l[1]).tolist() == np.argsort(d[1]).tolist()
            ]
            l, d = max(
                pairs, key=lambda q: (min(q[0][0], q[1][0]), q[0][0] + q[1][0])
            )
            rows.append((min(l[0], d[0]), s, l, d))
        rows.sort(key=lambda r: (-r[0], -(r[2][0] + r[3][0])))
        print(
            "peak",
            peak,
            chroma,
            "the same order of lightness in both themes"
            if same
            else "any order",
        )
        for r in rows[:4]:
            print(
                f"  {r[0]:.2f} {r[1]}",
                *[
                    f"| {q[1]} vision {q[2]:.3f} grey {q[3]:.3f} taken {q[4]:.3f} Lc {q[5]:.1f}"
                    for q in r[2:]
                ],
            )


if __name__ == "__main__":
    main(*map(float, sys.argv[1:]))
