# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Which hues, and which of the common steps, tell four equal series apart in every kind of vision and stay away from the states."""

import sys

from colour import KINDS, contrast, hexed, inside, lab, np, shown

VOID, PAPER = (0.1015, 0.0087), (0.9934, 0.00448)
STEPS = (24, 31, 38, 45, 52, 59, 66, 72, 78, 84, 90, 94)
GROUND = {
    "light": ([0.96, 0.0053, 313.27], [0.99, 0.0046, 314.65]),
    "dark": ([0.19, 0.0118, 277.88], [0.24, 0.0135, 280.18]),
}
STATE = {
    "light": {
        "error": (0.47, 0.1, 27),
        "warning": (0.45, 0.06, 80),
        "success": (0.45, 0.07, 150),
    },
    "dark": {
        "error": (0.84, 0.05, 27),
        "warning": (0.84, 0.05, 80),
        "success": (0.84, 0.065, 150),
    },
}
SPECIAL = {
    "light": {
        "node": (0.709587963, 0.176901996, 298.81),
        "structure": (0.619587963, 0.072021312, 273.81),
    },
    "dark": {
        "node": (0.709587963, 0.176901996, 298.81),
        "structure": (0.72, 0.05, 273.81),
    },
}


def tent(light, peak, chroma):
    if light <= peak:
        return VOID[1] + (light - VOID[0]) / (peak - VOID[0]) * (
            chroma - VOID[1]
        )
    return chroma + (light - peak) / (PAPER[0] - peak) * (PAPER[1] - chroma)


def rows(hues, peak, chroma):
    return [
        (s / 100, tent(s / 100, peak, chroma), h) for h in hues for s in STEPS
    ]


def four_apart(worst, away, groups, count=6):
    """The sets with one of each group whose least distance is the largest, and among equals the farthest from the taken colours."""
    a, b, c, d = (np.array(g) for g in groups)
    low = np.minimum(
        worst[np.ix_(a, b)][:, :, None, None], worst[np.ix_(c, d)][None, None]
    )
    low = np.minimum(low, worst[np.ix_(a, c)][:, None, :, None])
    low = np.minimum(low, worst[np.ix_(a, d)][:, None, None, :])
    low = np.minimum(low, worst[np.ix_(b, c)][None, :, :, None])
    low = np.minimum(low, worst[np.ix_(b, d)][None, :, None, :])
    near = np.minimum(
        np.minimum(away[a][:, None, None, None], away[b][None, :, None, None]),
        np.minimum(away[c][None, None, :, None], away[d][None, None, None]),
    )
    order = np.argsort(
        -(np.round(low, 3) + np.broadcast_to(near, low.shape) * 1e-3).ravel()
    )[:count]
    return [
        (
            low.ravel()[o],
            near.ravel()[o],
            [g[i] for g, i in zip(groups, np.unravel_index(o, low.shape))],
        )
        for o in order
    ]


def main(peak=0.66, chroma=0.10):
    gaps = {
        "yellow-green": range(100, 131, 5),
        "blue-green": range(175, 216, 5),
        "blue": range(225, 261, 5),
        "pink": range(325, 361, 5),
    }
    for theme in ("light", "dark"):
        ground = [shown(g) for g in GROUND[theme]]
        options = {}
        for gap, hues in gaps.items():
            keep = [r for r in rows(hues, peak, chroma) if inside(r)]
            options[gap] = [
                r
                for r in keep
                if all(abs(contrast(shown(r), g)) >= 45 for g in ground)
            ]
        every = [r for v in options.values() for r in v]
        seen = np.array([shown(r) for r in every])
        labs = np.stack([lab(seen, k) for k in KINDS])
        d = np.linalg.norm(labs[:, :, None] - labs[:, None], axis=-1)
        worst = d.min(0)
        index = {r: i for i, r in enumerate(every)}
        state = np.stack(
            [
                lab(shown(v))
                for v in (*STATE[theme].values(), *SPECIAL[theme].values())
            ]
        )
        away = np.linalg.norm(labs[0][:, None] - state[None], axis=-1).min(1)
        found = four_apart(
            worst, away, [[index[r] for r in v] for v in options.values()]
        )
        best = [(w, a, [every[j] for j in i]) for w, a, i in found]
        print(
            theme,
            "peak",
            peak,
            chroma,
            "options",
            {k: len(v) for k, v in options.items()},
        )
        for w, a, four in best[:6]:
            print(
                f"  apart {w:.3f}  from states, node, structure {a:.3f} ",
                " ".join(f"{r[2]}.{r[0] * 100:.0f}" for r in four),
            )


if __name__ == "__main__":
    main(*map(float, sys.argv[1:]))
