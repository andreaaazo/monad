# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""How far apart two families are at the same step, in typical sight."""

import itertools

from colour import KINDS, lab, np
from uses import S

NAMES = {
    "27": "red",
    "59": "copper",
    "80": "amber",
    "110": "olive",
    "150": "green",
    "195": "teal",
    "245": "azure",
    "274": "slate",
    "299": "violet",
    "340": "rose",
}
GRID = (24, 31, 38, 45, 52, 59, 64, 69, 74, 79, 84, 89, 94)
TYPICAL = next(iter(KINDS))


def apart(a, b, step):
    one, two = (lab(S[f"{hue}.{step}"], TYPICAL) for hue in (a, b))
    return float(np.linalg.norm(one - two))


hues = tuple(NAMES)
print("neighbours", *GRID, "under 0.04")
for a, b in zip(hues, (*hues[1:], hues[0])):
    row = [apart(a, b, step) for step in GRID]
    print(
        f"{NAMES[a]}-{NAMES[b]}",
        *(f"{d:.3f}" for d in row),
        f"{sum(d < 0.04 for d in row)} of {len(GRID)}",
    )
print("step", "pairs under 0.02", "pairs under 0.04", "the nearest")
low = near = 0
for step in GRID:
    rows = sorted(
        (apart(a, b, step), NAMES[a], NAMES[b])
        for a, b in itertools.combinations(hues, 2)
    )
    under = [sum(d < least for d, _, _ in rows) for least in (0.02, 0.04)]
    low, near = low + under[0], near + under[1]
    print(step, *under, f"{rows[0][1]}-{rows[0][2]} {rows[0][0]:.4f}")
print("all", low, near, "of", 45 * len(GRID))
