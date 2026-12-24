# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed, in a copy of the change, the faults that the review of its design did not.

faults.py <a folder that holds a copy of armorer/> <an empty folder> <a program that runs a command with the pinned Go and browser>
"""

import importlib.util
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

sys.dont_write_bytecode = True
REVIEW = (
    Path(__file__).resolve().parents[2]
    / "2026-12-24-design-data-step-role/source/faults.py"
)
spec = importlib.util.spec_from_file_location("review", REVIEW)
review = importlib.util.module_from_spec(spec)
spec.loader.exec_module(review)
design, text, group = review.design, review.design.text, review.group

GUARD = '\tif place < 0 {\n\t\tt.Fatalf("%s is no token", role)\n\t}\n\n'
LOGGED = design.IN_LOG
RUNS = "color.data.series.$root"
SHEET_FILE = "tokens/medium/sheet.tokens.json"


def seed(old, new):
    return text(design.ROWS, review.SEED, review.SEED.replace(old, new))


def least(number):
    return group(lambda all_: all_[1].update(least=number))


def tokens(*names):
    return group(lambda all_: all_[1].update(tokens=list(names)))


def moved(place):
    return group(lambda all_: all_.insert(place, all_.pop(1)))


def on_a_sheet(held):
    held["color"]["data"] = {
        "step": {
            "$description": "On a sheet.",
            "$value": "{color.text.primary}",
        }
    }


FAULTS = {
    "control: no fault": (),
    "gap: least of 13.9": (least(13.9),),
    "gap: least of 14.4": (least(14.4),),
    "gap: least of 14.5, as it is rounded": (least(14.5),),
    "gap: least of 13.9, and its row": (
        least(13.9),
        review.signed("page, 14,", "page, 13.9,"),
    ),
    "gap: least of 14.4, and its row": (
        least(14.4),
        review.signed("page, 14,", "page, 14.4,"),
    ),
    "gap: from the first of four series": (
        tokens(design.STEP, "color.data.series.1"),
    ),
    "gap: from the ink of the text": (tokens("color.text.primary", RUNS),),
    "gap: a third token, the faintest series": (
        tokens(design.STEP, RUNS, "color.data.series.4"),
    ),
    "gap: first of the list": (moved(0),),
    "gap: last of the list": (moved(2),),
    "gap: written twice": (group(lambda all_: all_.append(dict(all_[1]))),),
    "gap: a signed row for another view": (review.signed("46.9", "14.5"),),
    "the runs nearer to the step, 0.38 in light": (
        design.member(
            design.LIGHT,
            lambda held: held["series"]["$root"].update(
                {"$value": "{primitive.neutral.38}"}
            ),
        ),
        "generate",
    ),
    "seeded fault: the signed colour": (
        seed(
            "Lightness: 0.22, Chroma: 0.0128, Hue: 279.26",
            "Lightness: 0.2, Chroma: 0.0121, Hue: 278.34",
        ),
    ),
    "seeded fault: in dark": (seed('"light"', '"dark"'),),
    "seeded fault: another role": (seed(design.STEP, "color.mark.change"),),
    "seeded fault: a role that is none": (
        seed(design.STEP, "color.data.steps"),
    ),
    "seeded fault: a role that is none, with no guard": (
        seed(design.STEP, "color.data.steps"),
        text(design.ROWS, GUARD, ""),
    ),
    "role missing in both, with no guard": (
        design.drop(design.LIGHT),
        design.drop(design.DARK),
        text(design.ROWS, GUARD, ""),
        "generate",
    ),
    "guard: one place short": (text(design.ROWS, "place < 0", "place <= 0"),),
    "rule: raised written twice": (
        design.rule(
            lambda one, _: one.update(
                on=["color.surface.page", "color.surface.raised"]
                + ["color.surface.raised"]
            )
        ),
    ),
    "rule: on the ground of a pressed row, in place of raised": (
        design.rule(
            lambda one, _: one.update(
                on=["color.surface.page", "color.surface.pressed"]
            )
        ),
    ),
    "words: on a page, where a page of A4 draws it in structure": tuple(
        text(theme, "and, on a web page, the", "and, on a page, the")
        for theme in (design.LIGHT, design.DARK)
    ),
    "words: on a page, in dark alone": (
        text(design.DARK, "and, on a web page, the", "and, on a page, the"),
    ),
    "a value of its own on a sheet": (
        design.data(SHEET_FILE, on_a_sheet),
        "generate",
    ),
    "changelog: named under Changed alone": (
        text(design.LOG, LOGGED, "`color.data.series.4`."),
        text(
            design.LOG,
            "### Changed\n\n",
            "### Changed\n\n- `color.data.step` is new.\n",
        ),
    ),
    "changelog: under Added and under Removed": (
        text(
            design.LOG,
            "### Changed\n",
            "### Removed\n\n- `color.data.step`.\n\n### Changed\n",
        ),
    ),
    "changelog: under the choices, and not with the roles": (
        text(design.LOG, LOGGED, "`color.data.series.4`."),
        text(
            design.LOG,
            "- The choices: `theme`",
            "- `color.data.step`. The choices: `theme`",
        ),
    ),
}

if __name__ == "__main__":
    with ThreadPoolExecutor(6) as pool:
        for name, said in pool.map(design.trial, enumerate(FAULTS.items())):
            print(
                f"{'passes' if not said else 'caught'} | {name} | {'; '.join(said) or 'every test passes'}"
            )
