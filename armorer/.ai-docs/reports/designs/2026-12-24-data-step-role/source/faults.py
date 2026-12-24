# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in a copy of the design, and say which tests see it.

faults.py <a copy with the design> <an empty folder> <a program that runs a command with the pinned Go and browser>
"""

import json
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

SOURCE, WORK, RUN = (Path(one).resolve() for one in sys.argv[1:4])
LIGHT, DARK = (f"tokens/theme/{one}.tokens.json" for one in ("light", "dark"))
BRAND, PAIRS, LOG = (
    "tokens/context/brand.tokens.json",
    "tokens/contrast.json",
    "CHANGELOG.md",
)
SHEET, TABLE, ROWS = (
    "tokens/generated/armorer.css",
    "tokens/tokens_test.go",
    "tokens/contrast_test.go",
)
STEP = "color.data.step"


def data(name, change):
    def edit(root):
        path = root / name
        held = json.loads(path.read_text())
        change(held)
        path.write_text(json.dumps(held, indent=2, ensure_ascii=False) + "\n")

    return edit


def text(name, old, new, count=1):
    def edit(root):
        path = root / name
        held = path.read_text()
        if held.count(old) != count:
            raise ValueError(f"{name}: {held.count(old)} times {old!r}")
        path.write_text(held.replace(old, new))

    return edit


def member(theme, change):
    return data(theme, lambda held: change(held["color"]["data"]))


def value(theme, step):
    return member(theme, lambda held: held["step"].update({"$value": step}))


def words(theme, said):
    return member(
        theme, lambda held: held["step"].update({"$description": said})
    )


def drop(theme):
    return member(theme, lambda held: held.pop("step"))


def rule(change):
    def edit(held):
        change(
            next(one for one in held["rules"] if one["token"] == STEP),
            held["rules"],
        )

    return data(PAIRS, edit)


def row(old, new):
    return text(ROWS, old, new)


PAGE_ROW = (
    '\t\t{"data.step", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},\n'
)
RAISED_ROW = '\t\t{"data.step", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},\n'
PINS = '{light: "neutral.20", dark: "neutral.95"},'
SIGNED = f'"{STEP}":                  {PINS}'
ORDER = '\t\t\t{"data.step", "data.series.$root"},\n'
IN_LOG = "`color.data.series.4`, `color.data.step`."
WEAK_LIGHT = (
    value(LIGHT, "{primitive.neutral.41}"),
    text(TABLE, SIGNED, SIGNED.replace("neutral.20", "neutral.41")),
    row(PAGE_ROW, PAGE_ROW.replace("96.8", "82.3")),
    row(RAISED_ROW, RAISED_ROW.replace("102.8", "88.3")),
)
WEAK_DARK = (
    value(DARK, "{primitive.neutral.70}"),
    text(TABLE, SIGNED, SIGNED.replace("neutral.95", "neutral.70")),
    row(PAGE_ROW, PAGE_ROW.replace("-96, -96.7", "-49.1, -49.8")),
    row(RAISED_ROW, RAISED_ROW.replace("-94.7, -94.7", "-47.8, -47.8")),
)
NEAR = (
    value(LIGHT, "{primitive.neutral.38}"),
    text(TABLE, SIGNED, SIGNED.replace("neutral.20", "neutral.38")),
    row(PAGE_ROW, PAGE_ROW.replace("96.8", "85.4")),
    row(RAISED_ROW, RAISED_ROW.replace("102.8", "91.4")),
)
FAULTS = {
    "control: no fault": (),
    "role missing in dark": (drop(DARK), "generate"),
    "role missing in light": (drop(LIGHT), "generate"),
    "role missing in both": (drop(LIGHT), drop(DARK), "generate"),
    "light on another step": (
        value(LIGHT, "{primitive.neutral.30}"),
        "generate",
    ),
    "dark on another step": (value(DARK, "{primitive.neutral.90}"), "generate"),
    "light and dark swapped": (
        value(LIGHT, "{primitive.neutral.95}"),
        value(DARK, "{primitive.neutral.20}"),
        "generate",
    ),
    "a value of its own in Brand": (
        data(
            BRAND,
            lambda held: held["color"].update(
                {
                    "data": {
                        "step": {
                            "$description": "In Brand.",
                            "$value": "{primitive.neutral.90}",
                        }
                    }
                }
            ),
        ),
        "generate",
    ),
    "alias of the ink of the text": (
        value(LIGHT, "{color.text.primary}"),
        value(DARK, "{color.text.primary}"),
        "generate",
    ),
    "alias of the line that marks a change": (
        value(LIGHT, "{color.mark.change}"),
        value(DARK, "{color.mark.change}"),
        "generate",
    ),
    "violet": (
        value(LIGHT, "{primitive.brand.primary}"),
        value(DARK, "{primitive.brand.primary}"),
        "generate",
    ),
    "no words": (words(LIGHT, ""), words(DARK, "")),
    "other words in one theme": (words(DARK, "The step."),),
    "other words in both themes": (
        words(LIGHT, "The step."),
        words(DARK, "The step."),
    ),
    "rule missing": (rule(lambda one, all_: all_.remove(one)),),
    "rule for light alone": (
        rule(lambda one, _: one.update(when=[{"theme": "light"}])),
    ),
    "rule without raised": (
        rule(lambda one, _: one["on"].remove("color.surface.raised")),
    ),
    "rule without raised, and its row": (
        rule(lambda one, _: one["on"].remove("color.surface.raised")),
        row(RAISED_ROW, ""),
    ),
    "rule with pressed, and no row": (
        rule(lambda one, _: one["on"].append("color.surface.pressed")),
    ),
    "rule as a text": (rule(lambda one, _: one.update(use="text")),),
    "rule with an empty reason": (rule(lambda one, _: one.update(why="")),),
    "rule with a reason that says nothing": (
        rule(lambda one, _: one.update(why="A step.")),
    ),
    "rule twice": (
        rule(lambda one, all_: all_.append(dict(one, why="Again."))),
    ),
    "rule and rows missing": (
        rule(lambda one, all_: all_.remove(one)),
        row(PAGE_ROW + RAISED_ROW, ""),
    ),
    "a signed row off by 0.1": (
        row(PAGE_ROW, PAGE_ROW.replace("96.8", "96.9")),
    ),
    "a least of 44 in a signed row": (
        row(PAGE_ROW, PAGE_ROW.replace("45", "44")),
    ),
    "no row in the table of the colours": (
        text(TABLE, "\t\t" + SIGNED + "\n", ""),
    ),
    "name not in the changelog": (text(LOG, IN_LOG, "`color.data.series.4`."),),
    "name under Removed": (
        text(LOG, IN_LOG, "`color.data.series.4`."),
        text(
            LOG,
            "### Changed\n",
            "### Removed\n\n- `color.data.step`.\n\n### Changed\n",
        ),
    ),
    "another name in the changelog": (
        text(LOG, IN_LOG, "`color.data.series.4`, `color.data.steps`."),
    ),
    "sheet not generated again": (
        text(
            SHEET,
            "    --color-data-step: light-dark(oklch(0.2 0.0121 278.34), oklch(0.95 0.0055 312.81));\n",
            "",
        ),
    ),
    "sheet edited by hand": (
        text(
            SHEET,
            "--color-data-step: oklch(0.95 0.0055 312.81)",
            "--color-data-step: oklch(0.96 0.0055 312.81)",
        ),
    ),
    "as weak as a run in light, signed everywhere": (*WEAK_LIGHT, "generate"),
    "as weak as a run in dark, signed everywhere": (*WEAK_DARK, "generate"),
    "as weak as a run in light, signed, with no order in the test": (
        *WEAK_LIGHT,
        text(TABLE, ORDER, ""),
        "generate",
    ),
    "just stronger than a run in light, signed everywhere": (*NEAR, "generate"),
    "a rule with its reason left out": (rule(lambda one, _: one.pop("why")),),
    "a rule on no ground": (rule(lambda one, _: one.update(on=[])),),
}


def trial(numbered):
    number, (name, edits) = numbered
    root = WORK / f"{number:02}"
    shutil.copytree(SOURCE, root, symlinks=True)
    module = root / "armorer"
    said = []
    for edit in edits:
        if edit != "generate":
            edit(module)
            continue
        for made in ("generated/neutral.tokens.json", "generated/armorer.css"):
            run = subprocess.run(
                [RUN, "go", "run", "./cmd/generate", "tokens", made],
                cwd=module,
                capture_output=True,
                text=True,
                check=False,
            )
            if run.returncode:
                said.append(
                    "task generate refuses: "
                    + run.stderr.strip().splitlines()[0]
                )
                break
            (module / "tokens" / made).write_text(run.stdout)
    run = subprocess.run(
        [
            RUN,
            "go",
            "test",
            "-count=1",
            "./cmd/...",
            "./internal/...",
            "./tokens/...",
        ],
        cwd=module,
        capture_output=True,
        text=True,
        check=False,
    )
    failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", run.stdout, re.M)))
    if run.returncode and not failed:
        said.append(
            "the build stops: "
            + (run.stdout + run.stderr).strip().splitlines()[-1]
        )
    shutil.rmtree(root)
    return name, said + failed


if __name__ == "__main__":
    with ThreadPoolExecutor(6) as pool:
        for name, said in pool.map(trial, enumerate(FAULTS.items())):
            print(
                f"{'passes' if not said else 'caught'} | {name} | {'; '.join(said) or 'every test passes'}"
            )
