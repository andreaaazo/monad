# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""What two grounds and two bars tell of a line added and a line removed, in each kind of sight."""

import numpy as np
from colour import KINDS, contrast, lab
from uses import INK, S

for theme, steps in {
    "light": (("150.94", "27.94"), ("150.59", "27.59"), ("195.94", "340.94")),
    "dark": (("150.24", "27.24"), ("150.74", "27.74"), ("195.24", "340.24")),
}.items():
    for added, removed in steps:
        a, b = S[added], S[removed]
        print(
            theme,
            added,
            removed,
            {
                k: round(float(np.linalg.norm(lab(a, k) - lab(b, k))), 3)
                for k in KINDS
            },
            "ink",
            [round(abs(float(contrast(INK[theme], g))), 1) for g in (a, b)],
        )
