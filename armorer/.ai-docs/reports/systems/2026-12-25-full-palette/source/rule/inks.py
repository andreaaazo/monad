# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What the families would give to coloured code: at each step, the least contrast of three hues on the page and on the raised surface, and the least distance between any two of them in each kind of sight."""

import itertools

from colour import KINDS, contrast, lab, np, shown
from search import GROUND
from uses import S

HUES = ("245", "195", "340")
for theme, steps in (
    ("light", (24, 31, 38, 45, 52)),
    ("dark", (74, 79, 84, 89, 94)),
):
    for s in steps:
        words = [S[f"{h}.{s}"] for h in HUES]
        least = min(
            abs(float(contrast(w, shown(g))))
            for w in words
            for g in GROUND[theme]
        )
        apart = {
            k: min(
                float(np.linalg.norm(lab(a, k) - lab(b, k)))
                for a, b in itertools.combinations(words, 2)
            )
            for k in KINDS
        }
        print(
            f"{theme:5} step {s}: Lc {least:.1f}, two hues apart by",
            ", ".join(f"{k} {v:.3f}" for k, v in apart.items()),
        )
