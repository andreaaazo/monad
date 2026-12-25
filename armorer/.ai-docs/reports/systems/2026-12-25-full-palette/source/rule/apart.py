# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""How far apart the four categories are, pair by pair and by kind of colour vision, beside the four signed greys."""

import itertools
import json
import pathlib
import sys

from colour import KINDS, contrast, lab, np, shown
from compare import ROOT, leaves
from joint import GREYS
from search import GROUND, SPECIAL, STATE

MADE = ROOT / "armorer/tokens/generated/chromatic.tokens.json"
CATEGORY = {
    "light": ("245.52", "110.59", "340.45", "195.64"),
    "dark": ("245.84", "110.74", "340.79", "195.69"),
}


def main(made=MADE):
    from colour import bytes_of

    steps = {
        k.removeprefix("primitive.chromatic."): v
        for k, v in leaves(json.loads(pathlib.Path(made).read_text()))
    }
    bad = 0
    for theme, names in CATEGORY.items():
        ours = np.array([shown(steps[n]) for n in names])
        greys = np.array([bytes_of(g) for g in GREYS[theme]])
        taken = {
            **{k: shown(v) for k, v in STATE[theme].items()},
            **{k: shown(v) for k, v in SPECIAL[theme].items()},
        }
        for kind in KINDS:
            o, g = lab(ours, kind), lab(greys, kind)
            pairs = {
                f"{a + 1}{b + 1}": float(np.linalg.norm(o[a] - o[b]))
                for a, b in itertools.combinations(range(4), 2)
            }
            held = min(
                float(np.linalg.norm(g[a] - g[b]))
                for a, b in itertools.combinations(range(4), 2)
            )
            low = min(pairs.values())
            holds = low >= held - 5e-4
            bad += not holds and kind != "no colour"
            print(
                f"{theme:5} {kind:13} least {low:.3f}  greys {held:.3f} {'holds' if holds else 'UNDER'}  ",
                " ".join(f"{k} {v:.3f}" for k, v in pairs.items()),
            )
        states = [lab(shown(v)) for v in STATE[theme].values()]
        kept = min(
            float(np.linalg.norm(a - b))
            for a, b in itertools.combinations(states, 2)
        )
        for i, n in enumerate(names):
            d = {
                k: float(np.linalg.norm(lab(ours[i]) - lab(v)))
                for k, v in taken.items()
            }
            near = min(d, key=d.get)
            bad += d[near] < kept - 5e-4
            print(
                f"      category {i + 1} {n:7} nearest to {near} {d[near]:.3f}, the states keep {kept:.3f}; Lc on page and raised",
                " ".join(
                    f"{contrast(ours[i], shown(q)):.1f}" for q in GROUND[theme]
                ),
            )
    return bad


if __name__ == "__main__":
    sys.exit(main(*sys.argv[1:]))
