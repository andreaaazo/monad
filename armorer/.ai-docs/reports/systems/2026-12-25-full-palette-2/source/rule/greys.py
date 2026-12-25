# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""How near two greys of a chart can come in the worst sight, over every four that the order of the roles (Lc 8 between neighbours) and the least of a mark (Lc 45) let pass."""

import itertools
import json
import pathlib

from colour import KINDS, contrast, lab, np, shown
from compare import leaves
from search import GROUND

FILE = pathlib.Path("repo/armorer/tokens/generated/neutral.tokens.json")
GREYS = {
    name.removeprefix("primitive.neutral."): shown(value)
    for name, value in leaves(json.loads(FILE.read_text()))
}


def least(a, b):
    return min(
        float(np.linalg.norm(lab(GREYS[a], kind) - lab(GREYS[b], kind)))
        for kind in KINDS
    )


for theme, grounds in GROUND.items():
    lc = {
        name: [abs(float(contrast(grey, shown(g)))) for g in grounds]
        for name, grey in GREYS.items()
    }
    marks = sorted(
        (n for n in GREYS if min(lc[n]) >= 45), key=lambda n: -lc[n][0]
    )
    fours = [
        four
        for four in itertools.combinations(marks, 4)
        if all(lc[a][0] - lc[b][0] >= 8 for a, b in itertools.pairwise(four))
    ]
    rows = sorted(
        (min(least(a, b) for a, b in itertools.combinations(four, 2)), four)
        for four in fours
    )
    print(
        theme,
        f"{len(fours)} sets of four,",
        sum(d < 0.04 for d, _ in rows),
        "under 0.04; the nearest",
        f"{rows[0][0]:.4f}",
        *rows[0][1],
    )
