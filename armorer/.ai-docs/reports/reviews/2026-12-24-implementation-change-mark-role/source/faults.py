# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

WORK, SCRATCH = Path(sys.argv[1]), Path(sys.argv[2])
LIGHT, DARK = "tokens/theme/light.tokens.json", "tokens/theme/dark.tokens.json"
PRIMITIVES = "tokens/primitive.tokens.json"
RULES, CHANGELOG = "tokens/contrast.json", "CHANGELOG.md"
COLOURS, PAIRS = "tokens/tokens_test.go", "tokens/contrast_test.go"

SKIP = '\t\tif kind == "### Changed" {\n\t\t\tcontinue\n\t\t}\n\n'
NAME = 'regexp.MustCompile("`(color\\\\.[^`]+)`")'
CHANGED = "- `color.border.structure` is no longer"
ADDED = "`color.border.structure`, `color.border.control`,"
KNOWN = "stands[name[1]]; !known {"
CHANGE = "The line that shows where something has just changed: it passes, and is gone."
NODE = "The one node: the result, the selection or the origin; one meaning per view. Drawn with its ring as an edge, so that it keeps a form under forced colours."
FIRST = """      "destructive": {
        "pressed": {
          "$description": "The only destructive fill: while pressed, or inside its confirmation; at rest a destructive action is ink with an error edge and icon.",
          "$value": "{primitive.chromatic.27.%s}"
        }
      },
"""
RULE = """      "on": [
        "color.surface.page",
        "color.surface.raised",
        "color.surface.pressed"
      ],
      "token": "color.%s",
"""
STRUCTURE = '{"border.structure", "surface.pressed", shape, 0, 0, 45, 50.7, -52.7, -52.7}'
FOR_DARK = '      "when": [\n        {\n          "theme": "dark"\n        }\n      ],\n'

wrong_name = (CHANGELOG, CHANGED, CHANGED.replace("structure", "structur"))
no_skip = (COLOURS, SKIP, "")
lighter_flux = [
    (PRIMITIVES, "0.619587963", "0.67"),
    (
        COLOURS,
        '"primitive.brand.secondary":  {Lightness: 0.619587963',
        '"primitive.brand.secondary":  {Lightness: 0.67',
    ),
    (PAIRS, "45, 56.5, -52.3, -53}", "45, 49.2, -52.3, -53}"),
    (PAIRS, "45, 62.5, -50.9, -50.9}", "45, 55.1, -50.9, -50.9}"),
]


def without(rule, ground):
    whole = RULE % rule
    lines = [line for line in whole.splitlines() if ground not in line]
    text = "\n".join(lines) + "\n"
    return (RULES, whole, text.replace('",\n      ]', '"\n      ]'))


faults = {
    "CONTROL, no fault": [],
    "changelog: a wrong name under Changed": [wrong_name],
    "changelog: a wrong name, the first of two": [
        (CHANGELOG, CHANGED, "- `color.border.structur`, " + CHANGED[2:])
    ],
    "changelog: a wrong name, the last of two": [
        (
            CHANGELOG,
            "Its values are the same.",
            "Its values are the same, as `color.border.structur`.",
        )
    ],
    "changelog: a wrong name one letter longer": [
        (CHANGELOG, CHANGED, CHANGED.replace("structure", "structures"))
    ],
    "changelog: the new role under Changed alone": [
        (CHANGELOG, "`color.mark.change`, ", ""),
        (CHANGELOG, CHANGED, "- `color.mark.change`.\n" + CHANGED),
    ],
    "changelog: structure taken out of Added": [
        (CHANGELOG, ADDED, "`color.border.control`,")
    ],
    "changelog: a name changed, then removed, which is right": [
        (
            CHANGELOG,
            "### Changed\n",
            "### Removed\n\n- `color.gone.role`.\n\n### Changed\n\n- `color.gone.role`.\n",
        )
    ],
    "test: the names under Changed are read as the others": [no_skip],
    "test: the same, with a wrong name": [no_skip, wrong_name],
    "test: Changed misspelled": [
        (COLOURS, 'if kind == "### Changed"', 'if kind == "### Change"')
    ],
    "test: any heading in C is Changed": [
        (
            COLOURS,
            'if kind == "### Changed"',
            'if strings.HasPrefix(kind, "### C")',
        )
    ],
    "test: every heading but Added is Changed": [
        (
            COLOURS,
            'if kind == "### Changed"',
            'if kind != "" && kind != "### Added"',
        )
    ],
    "test: the first Changed ends the release": [
        (COLOURS, SKIP, SKIP.replace("continue", "break"))
    ],
    "test: a release starts as Changed": [
        (COLOURS, 'kind := ""', 'kind := "### Changed"')
    ],
    "test: Removed misspelled": [
        (COLOURS, 'kind != "### Removed"', 'kind != "### Remove"')
    ],
    "test: Removed turned round": [
        (COLOURS, 'kind != "### Removed"', 'kind == "### Removed"')
    ],
    "test: a heading not trimmed": [
        (COLOURS, "kind = strings.TrimSpace(line)", "kind = line")
    ],
    "test: the headings not read": [
        (
            COLOURS,
            'if strings.HasPrefix(line, "### ") {\n\t\t\tkind',
            'if strings.HasPrefix(line, "## ") {\n\t\t\tkind',
        )
    ],
    "test: the new one turned round": [
        (COLOURS, KNOWN, KNOWN.replace("!known", "known"))
    ],
    "test: a name is a mark alone": [
        (COLOURS, NAME, NAME.replace("color", "color\\\\.mark"))
    ],
    "test: a name is any word in code": [
        (COLOURS, NAME, NAME.replace("(color\\\\.[^`]+)", "([^`]+)"))
    ],
    "test: the words of light compared with themselves": [
        (
            COLOURS,
            'words("light"), words("dark")',
            'words("light"), words("light")',
        )
    ],
    "words: the first role missing in light": [(LIGHT, FIRST % "42", "")],
    "words: the first role missing in dark": [(DARK, FIRST % "84", "")],
    "words: the role and the node swapped in dark": [
        (DARK, CHANGE, "@"),
        (DARK, NODE, CHANGE),
        (DARK, '"@"', f'"{NODE}"'),
    ],
    "rule: the role without page": [without("mark.change", "surface.page")],
    "rule: the role without raised": [without("mark.change", "surface.raised")],
    "rule: structure for dark alone": [
        (
            RULES,
            RULE % "border.structure",
            RULE % "border.structure" + FOR_DARK,
        )
    ],
    "rule: structure with an empty reason": [
        (
            RULES,
            "Rules, grids and axes, and the lines that stay beside an open answer or round a dialog.",
            "",
        )
    ],
    "value: Flux Blue at L 0.67, signed in every table": [
        *lighter_flux,
        (PAIRS, STRUCTURE, STRUCTURE.replace("50.7", "43.3")),
    ],
    "value: the same, with pressed in no rule and no row": [
        *lighter_flux,
        (PAIRS, "\t\t" + STRUCTURE + ",\n", ""),
        without("border.structure", "surface.pressed"),
    ],
}


def run(item):
    number, (name, edits) = item
    copy = SCRATCH / f"fault-{number}"
    shutil.copytree(WORK, copy, symlinks=True)
    for file, old, new in edits:
        text = (copy / file).read_text()
        assert text.count(old) == 1, (name, file)
        (copy / file).write_text(text.replace(old, new))
    refused = ""
    for made in ("generated/neutral.tokens.json", "generated/armorer.css"):
        wrote = subprocess.run(
            ["go", "run", "./cmd/generate", "tokens", made],
            cwd=copy,
            capture_output=True,
            text=True,
        )
        if wrote.returncode:
            refused = "task generate refuses; "
            break
        (copy / "tokens" / made).write_text(wrote.stdout)
    tests = subprocess.run(
        ["go", "test", "./tokens", "./cmd/generate"],
        cwd=copy,
        capture_output=True,
        text=True,
    )
    failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", tests.stdout, re.M)))
    shutil.rmtree(copy)
    nothing = "no test fails" if tests.returncode == 0 else "no build"
    return f"{name}: {refused}{', '.join(failed) or nothing}"


with ThreadPoolExecutor(3) as pool:
    for line in pool.map(run, enumerate(faults.items())):
        print(line, flush=True)
