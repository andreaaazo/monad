# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed the faults of the design in a copy of its corrected form, and those of the least gap.

faults.py <a copy with step.diff> <an empty folder> <a program that runs a command with the pinned Go and browser>
"""

import importlib.util
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

sys.dont_write_bytecode = True
DESIGN = (
    Path(__file__).resolve().parents[3]
    / "designs/2026-12-24-data-step-role/source/faults.py"
)
spec = importlib.util.spec_from_file_location("design", DESIGN)
design = importlib.util.module_from_spec(spec)
spec.loader.exec_module(design)

GAPS, SIGNED = "tokens/constraints.json", "tokens/constraints_test.go"
ROW = '\t\t{"data.step", "data.series.$root", page, 14, 14.5, 46.9},\n'
SEED = """\t\t{
\t\t\tname:  "the step nearer to its runs",
\t\t\ttheme: "light",
\t\t\trole:  "color.data.step",
\t\t\tcolor: dtcg.Color{Lightness: 0.22, Chroma: 0.0128, Hue: 279.26},
\t\t\twant:  []string{"color.data.step to color.data.series.$root"},
\t\t},
"""


def group(change):
    return design.data(GAPS, lambda held: change(held["fainter"]))


def signed(old, new):
    return design.text(SIGNED, ROW, ROW.replace(old, new))


NO_GROUP = group(lambda all_: all_.pop(1))
NO_ROW = design.text(SIGNED, ROW, "")
NO_SEED = design.text(design.ROWS, SEED, "")
LESS = group(lambda all_: all_[1].update(least=3))

FAULTS = {
    name: edits
    for name, edits in design.FAULTS.items()
    if not name.startswith(("as weak", "just stronger"))
} | {
    "as weak as a run in light, signed everywhere": (
        *design.WEAK_LIGHT,
        signed("14.5", "0"),
        "generate",
    ),
    "as weak as a run in dark, signed everywhere": (
        *design.WEAK_DARK,
        signed("46.9", "0"),
        "generate",
    ),
    "just stronger than a run in light, signed everywhere": (
        *design.NEAR,
        signed("14.5", "3.1"),
        "generate",
    ),
    "gap: group missing": (NO_GROUP,),
    "gap: group and row missing": (NO_GROUP, NO_ROW),
    "gap: group, row and seeded fault missing": (NO_GROUP, NO_ROW, NO_SEED),
    "gap: group turned round": (
        group(lambda all_: all_[1]["tokens"].reverse()),
    ),
    "gap: least of 3": (LESS,),
    "gap: least of 3, and its row": (LESS, signed("page, 14,", "page, 3,")),
    "gap: least of 14.6": (group(lambda all_: all_[1].update(least=14.6)),),
    "gap: on the raised surface": (
        group(lambda all_: all_[1].update(on="color.surface.raised")),
    ),
    "gap: no reason": (group(lambda all_: all_[1].pop("why")),),
    "gap: a reason that says nothing": (
        group(lambda all_: all_[1].update(why="A gap.")),
    ),
    "gap: signed row off by 0.1": (signed("14.5", "14.4"),),
    "words of the design, true on a page alone": tuple(
        design.words(
            theme,
            "The step from one level to another where the difference holds, the short one that stops at what the rule asks, and the line of a level that no run holds. A level is the median or the mean of a group.",
        )
        for theme in (design.LIGHT, design.DARK)
    ),
}

if __name__ == "__main__":
    with ThreadPoolExecutor(6) as pool:
        for name, said in pool.map(design.trial, enumerate(FAULTS.items())):
            print(
                f"{'passes' if not said else 'caught'} | {name} | {'; '.join(said) or 'every test passes'}"
            )
