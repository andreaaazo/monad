# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""How near the categories come to the states, the node and the lines in each kind of sight, beside how near the signed states come to each other."""

import itertools

from apart import CATEGORY
from colour import KINDS, contrast, lab, np, shown
from search import GROUND, SPECIAL, STATE
from uses import S

gap = lambda a, b, k: float(np.linalg.norm(lab(a, k) - lab(b, k)))
for theme, names in CATEGORY.items():
    states = {n: shown(v) for n, v in STATE[theme].items()}
    print(
        theme,
        "Lc on the page:",
        " ".join(
            f"{i + 1} {abs(float(contrast(S[n], shown(GROUND[theme][0])))):.1f}"
            for i, n in enumerate(names)
        ),
    )
    for k in KINDS:
        signed = min(
            (gap(a, b, k), f"{m} {n}")
            for (m, a), (n, b) in itertools.combinations(states.items(), 2)
        )
        near = min(
            (gap(S[c], v, k), f"{i + 1} {n}")
            for i, c in enumerate(names)
            for n, v in states.items()
        )
        line = min(
            (gap(S[c], shown(SPECIAL[theme]["structure"]), k), str(i + 1))
            for i, c in enumerate(names)
        )
        node = min(
            (gap(S[c], shown(SPECIAL[theme]["node"]), k), str(i + 1))
            for i, c in enumerate(names)
        )
        print(
            f"  {k:13} state and state {signed[0]:.3f} ({signed[1]})   series and state {near[0]:.3f} ({near[1]})   series and grid {line[0]:.3f} ({line[1]})   series and node {node[0]:.3f} ({node[1]})"
        )
