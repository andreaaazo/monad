# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import re, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

WORK, S = Path(sys.argv[1]), Path(sys.argv[2])
L, D = "tokens/theme/light.tokens.json", "tokens/theme/dark.tokens.json"
P, PT, TT, CH = (
    "tokens/contrast.json",
    "tokens/contrast_test.go",
    "tokens/tokens_test.go",
    "CHANGELOG.md",
)
BR = "tokens/context/brand.tokens.json"
WORDS = "The line that shows where something has just changed: it passes, and is gone."
WIDE = "Structure: section rules, chart grids and axes, the frame of a cover, and the lines that stay beside an open answer or round a dialog."
NARROW = "Evidence structure only: section rules, chart grids and axes, the frame of a cover."


def role(step):
    return (
        '      "change": {\n        "$description": "'
        + WORDS
        + '",\n        "$value": "{primitive.neutral.'
        + step
        + '}"\n      },\n'
    )


RULE = '    {\n      "on": [\n        "color.surface.page",\n        "color.surface.raised",\n        "color.surface.pressed"\n      ],\n      "token": "color.mark.change",\n      "use": "nontext",\n      "why": "The line that marks a change, beside what is new or where something is gone."\n    },\n'
ROWS = [
    '\t\t{"mark.change", "surface.page", shape, 0, 0, 45, 96.8, -96, -96.7},\n',
    '\t\t{"mark.change", "surface.raised", shape, 0, 0, 45, 102.8, -94.7, -94.7},\n',
    '\t\t{"mark.change", "surface.pressed", shape, 0, 0, 45, 91, -96.4, -96.4},\n',
]
SPRESS = '\t\t{"border.structure", "surface.pressed", shape, 0, 0, 45, 50.7, -52.7, -52.7},\n'
SRULE = '        "color.surface.raised",\n        "color.surface.pressed"\n      ],\n      "token": "color.border.structure"'
SIGN = '\t\t"color.mark.change":                {light: "neutral.20", dark: "neutral.95"},\n'
norule = [(P, RULE, "")]
norows = [(PT, r, "") for r in ROWS]
faults = {
    "CONTROL, no fault": [],
    "CONTROL again, no fault": [],
    "role missing in dark": [(D, role("95"), "")],
    "role missing in light": [(L, role("20"), "")],
    "role missing in both": [(L, role("20"), ""), (D, role("95"), "")],
    "role in light one step off": [(L, role("20"), role("30"))],
    "role in dark one step off": [(D, role("95"), role("90"))],
    "role in light as an alias of the ink of the text": [
        (
            L,
            role("20"),
            role("20").replace("primitive.neutral.20", "color.text.primary"),
        )
    ],
    "role with no words in both": [
        (L, '        "$description": "' + WORDS + '",\n', ""),
        (D, '        "$description": "' + WORDS + '",\n', ""),
    ],
    "words of the role changed in dark alone": [(D, WORDS, "The line.")],
    "words of the role changed in both": [
        (L, WORDS, "The line."),
        (D, WORDS, "The line."),
    ],
    "words of structure narrow again in dark alone": [(D, WIDE, NARROW)],
    "words of structure narrow again in both": [
        (L, WIDE, NARROW),
        (D, WIDE, NARROW),
    ],
    "rule of the role missing": norule,
    "rule and rows of the role missing": norule + norows,
    "rule of the role without pressed": [
        (P, RULE, RULE.replace(',\n        "color.surface.pressed"', ""))
    ],
    "rule and row of the role without pressed": [
        (P, RULE, RULE.replace(',\n        "color.surface.pressed"', "")),
        (PT, ROWS[2], ""),
    ],
    "rule of the role for light alone": [
        (
            P,
            RULE,
            RULE.replace(
                '      "why"',
                '      "when": [\n        {\n          "theme": "light"\n        }\n      ],\n      "why"',
            ),
        )
    ],
    "rule of the role as text": [
        (P, RULE, RULE.replace('"nontext"', '"text"'))
    ],
    "reason of the role empty": [
        (
            P,
            "The line that marks a change, beside what is new or where something is gone.",
            "",
        )
    ],
    "reason of the role says nothing": [
        (
            P,
            "The line that marks a change, beside what is new or where something is gone.",
            "A line.",
        )
    ],
    "structure without pressed in the rule": [
        (P, SRULE, SRULE.replace(',\n        "color.surface.pressed"', ""))
    ],
    "structure without pressed in rule and row": [
        (P, SRULE, SRULE.replace(',\n        "color.surface.pressed"', "")),
        (PT, SPRESS, ""),
    ],
    "row of structure on pressed off by 0.1": [
        (PT, "45, 50.7, -52.7, -52.7", "45, 50.8, -52.7, -52.7")
    ],
    "row of the role off by 0.1": [
        (PT, ROWS[2], ROWS[2].replace("91,", "91.1,"))
    ],
    "least of the role 44": [(PT, ROWS[0], ROWS[0].replace("45,", "44,"))],
    "row of the role missing in the colour table": [(TT, SIGN, "")],
    "Brand gives the role another value": [
        (
            BR,
            '    "mark": {\n',
            '    "mark": {\n      "change": {\n        "$description": "'
            + WORDS
            + '",\n        "$value": "{primitive.neutral.90}"\n      },\n',
        )
    ],
    "no name in the changelog": [(CH, "`color.mark.change`, ", "")],
    "the name removed in the changelog": [
        (CH, "`color.mark.change`, ", ""),
        (
            CH,
            "### Changed\n",
            "### Removed\n\n- `color.mark.change`.\n\n### Changed\n",
        ),
    ],
    "the sheet not generated again": [
        (
            "tokens/generated/armorer.css",
            "    --color-mark-change: light-dark(oklch(0.2 0.0121 278.34), oklch(0.95 0.0055 312.81));\n",
            "",
        ),
        (
            "tokens/generated/armorer.css",
            "    --color-mark-change: oklch(0.95 0.0055 312.81);\n",
            "",
        ),
    ],
    "the sheet edited by hand": [
        (
            "tokens/generated/armorer.css",
            "--color-mark-change: oklch(0.95 ",
            "--color-mark-change: oklch(0.9 ",
        )
    ],
    "structure taken out of the list of Added": [
        (
            CH,
            "`color.border.structure`, `color.border.control`,",
            "`color.border.control`,",
        )
    ],
    "rule of the role as a text of 18 px": [
        (
            P,
            RULE,
            RULE.replace(
                '"nontext"', '"text",\n      "size": 18,\n      "weight": 400'
            ),
        )
    ],
    "no line for the wider meaning": [
        (
            CH,
            "\n### Changed\n\n- `color.border.structure` is no longer for Evidence alone: it also draws the lines that stay\n  beside an open answer or round a dialog. Its values are the same.\n",
            "",
        )
    ],
}


def run(item):
    number, (name, edits) = item
    copy = S / f"fault-{number}"
    shutil.copytree(WORK, copy, symlinks=True)
    for file, old, new in edits:
        text = (copy / file).read_text()
        assert text.count(old) == 1, (name, file)
        (copy / file).write_text(text.replace(old, new))
    refused = ""
    if not any(file.endswith(".css") for file, _, _ in edits):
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
    panicked = "; panic" if "\npanic: " in tests.stdout else ""
    shutil.rmtree(copy)
    return f"{name}: {refused}{', '.join(failed) or ('no test fails' if tests.returncode == 0 else 'no build')}{panicked}"


with ThreadPoolExecutor(3) as pool:
    for line in pool.map(run, enumerate(faults.items())):
        print(line, flush=True)
