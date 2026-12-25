# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Compares the eight signed steps with what the rule gives, rounded to three decimals and to multiples of 0.005.

round.py RULE: RULE is the path of tokens/rules/chromatic.json of the second increment.
"""

import json
import sys

VOID, PAPER = (0.1015, 0.0087), (0.9934, 0.00448)
SIGNED = {
    (27, 42): 0.09,
    (27, 47): 0.1,
    (27, 84): 0.05,
    (80, 45): 0.06,
    (80, 84): 0.05,
    (150, 45): 0.07,
    (150, 84): 0.065,
    (273.81, 72): 0.05,
}

with open(sys.argv[1]) as file:
    peaks = {
        family["hue"]: family["peak"] for family in json.load(file)["families"]
    }

for (hue, step), signed in SIGNED.items():
    peak = peaks[hue]["lightness"], peaks[hue]["chroma"]
    start, end = (VOID, peak) if step / 100 <= peak[0] else (peak, PAPER)
    chroma = start[1] + (end[1] - start[1]) * (step / 100 - start[0]) / (
        end[0] - start[0]
    )
    print(
        f"{hue}.{step}: signed {signed}, three decimals {round(chroma, 3)}, multiple of 0.005 {round(chroma * 200) / 200}"
    )
