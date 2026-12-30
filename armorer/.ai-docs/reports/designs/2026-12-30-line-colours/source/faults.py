# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <a scratch folder> one|two [a word of a name]...

Plants each fault of the first or of the second commit alone in a copy of armorer with it, the signed rows with the value where the name says
so, runs the tests that can see it, the fastest first, and prints the ones that fail in the first
group that sees it. It wants the Go and the
browser of mise.toml in PATH, and the generated files in line: after a fault of a
token they are made again.
"""

import os
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
PAIRS, LEAST = "internal/contrast/pairs.go", "internal/contrast/least.go"
DATA, SCHEMA = "tokens/contrast.json", "tokens/contrast.schema.json"
LIGHT, DARK = "tokens/theme/light.tokens.json", "tokens/theme/dark.tokens.json"
ROLES, ROWS = "tokens/tokens_test.go", "tokens/contrast_test.go"
README, LOG, PAGE = "README.md", "CHANGELOG.md", "docs/colour.md"
DIM_PAIR = '"color.border.control.disabled",\n      "use": "dim"'
DIM = 'disabled": {\n          "$description": "The edge of what does not answer: dashed, and dimmer '
DIM += 'than any that does.",\n          "$value": "{primitive.neutral.'
FRONT = '"front": {\n          "$description": "The edge of the layer that answers, and of the one it was '
FRONT += 'opened from, and the line under its title.",\n          "$value": "{primitive.neutral.'
STEPS = '"color.border.control.disabled":    {light: "neutral.77"'

GAPS = "tokens/constraints.json"
INVERSE = '"color.action.primary.hover",\n'

ONE = {
    "none": [],
    "data: front as faint as what does not answer": [
        (LIGHT, FRONT + "20", FRONT + "77")
    ],
    "data: front as a live edge": [(DARK, FRONT + "95", FRONT + "70")],
    "data: front with no pair": [
        (
            DATA,
            '"token": "color.border.layer.front"',
            '"token": "color.focus.ring"',
        )
    ],
    "row: front as a live edge": [
        (LIGHT, FRONT + "20", FRONT + "60"),
        (
            ROLES,
            '"color.border.layer.front":         {light: "neutral.20"',
            '"color.border.layer.front":         {light: "neutral.60"',
        ),
        (
            ROWS,
            '{"border.layer.front", "surface.page", shape, 0, 0, 45, 96.8',
            '{"border.layer.front", "surface.page", shape, 0, 0, 45, 58.9',
        ),
        (
            ROWS,
            '{"border.layer.front", "surface.raised", shape, 0, 0, 45, 102.8',
            '{"border.layer.front", "surface.raised", shape, 0, 0, 45, 64.8',
        ),
        (
            ROWS,
            '{"border.layer.front", "surface.pressed", shape, 0, 0, 45, 91',
            '{"border.layer.front", "surface.pressed", shape, 0, 0, 45, 53.1',
        ),
    ],
    "words: front in dark": [(DARK, "the line under its title", "no line")],
    "words: what parts, in dark": [
        (DARK, "Never what can be pressed", "Also what can be pressed")
    ],
    "words: a name that is not there": [
        (
            LIGHT,
            'of edge.pressed while pressed.",\n          "$value": "{primitive.neutral.38}',
            'of edge.press while pressed.",\n          "$value": "{primitive.neutral.38}',
        ),
        (
            DARK,
            'of edge.pressed while pressed.",\n          "$value": "{primitive.neutral.86}',
            'of edge.press while pressed.",\n          "$value": "{primitive.neutral.86}',
        ),
    ],
    "data: front told from the grey by 38": [
        (GAPS, '"least": 35', '"least": 38')
    ],
    "data: the line of a held fill with no pair": [
        (
            DATA,
            INVERSE + '        "color.action.primary.pressed",\n',
            INVERSE,
        )
    ],
    "readme: a bar as a control": [
        (README, "`--color-border-structure`.", "`--color-border-control`.")
    ],
    "grammar: no front": [(ROLES, "(front|hover|pressed)", "(hover|pressed)")],
    "grammar: any state": [(ROLES, "(front|hover|pressed)", "[a-z]+")],
    "changelog: no front": [
        (
            LOG,
            "`color.border.control.pressed`, `color.border.layer.front`;",
            "`color.border.control.pressed`;",
        )
    ],
    "page: a state that is not there": [
        (PAGE, "`color.border.layer.front`", "`color.border.layer.behind`")
    ],
}
TWO = {
    "none": [],
    "code: least not above 0": [(PAIRS, "dim.Least <= 0", "dim.Least < 0")],
    "code: least equal to most": [
        (PAIRS, "Least >= dim.Most", "Least > dim.Most")
    ],
    "code: most equal to nontext": [
        (PAIRS, "Most >= pairs.Nontext", "Most > pairs.Nontext")
    ],
    "code: no check of dim": [
        (PAIRS, "return nil, ErrDim", "return pairs, nil")
    ],
    "code: dim is no use": [
        (PAIRS, "Body, Dim, Nontext, Spot", "Body, Nontext, Spot")
    ],
    "code: dim has a size": [
        (LEAST, "use != Nontext && use != Dim", "use != Nontext")
    ],
    "code: nontext has a size": [
        (LEAST, "use != Nontext && use != Dim", "use != Dim")
    ],
    "code: dim with no most": [
        (LEAST, "Dim.Least, pairs.Dim.Most", "Dim.Least, most")
    ],
    "code: dim with no least": [(LEAST, "pairs.Dim.Least, pairs", "0, pairs")],
    "code: dim as nontext": [
        (LEAST, "pairs.Dim.Least, pairs.Dim.Most", "pairs.Nontext, most")
    ],
    "code: most left out": [(PAIRS, " && size <= pair.Most", "")],
    "code: another message": [(PAIRS, "no limits of what is dim", "no dim")],
    "data: most as nontext": [(DATA, '"most": 40', '"most": 45')],
    "data: most 41": [(DATA, '"most": 40', '"most": 41')],
    "data: least 24": [(DATA, '"least": 25', '"least": 24')],
    "data: no dim": [
        (DATA, '  "dim": {\n    "least": 25,\n    "most": 40\n  },\n', "")
    ],
    "data: disabled as nontext": [
        (DATA, DIM_PAIR, DIM_PAIR.replace("dim", "nontext"))
    ],
    "data: disabled as a live edge": [(LIGHT, DIM + "77", DIM + "60")],
    "data: disabled lighter": [(DARK, DIM + "58", DIM + "50")],
    "row: disabled one step louder": [
        (LIGHT, DIM + "77", DIM + "76"),
        (ROLES, STEPS, STEPS.replace("77", "76")),
    ],
    "row: disabled louder": [
        (LIGHT, DIM + "77", DIM + "66"),
        (ROLES, STEPS, STEPS.replace("77", "66")),
        (
            ROWS,
            '"surface.page", dim, 0, 0, 25, 32.6',
            '"surface.page", dim, 0, 0, 25, 50.0',
        ),
    ],
    "words: disabled in dark": [
        (DARK, "and dimmer than any", "and louder than any")
    ],
    "words: a name that is not there": [
        (LIGHT, "edge color.border.control.disabled", "color.x.y")
    ],
    "schema: no most": [(SCHEMA, '"least",\n        "most"\n', '"least"\n')],
    "schema: dim not asked": [
        (
            SCHEMA,
            '"dim",\n    "nontext",\n    "rules"',
            '"nontext",\n    "rules"',
        )
    ],
    "schema: dim has a size": [
        (
            SCHEMA,
            '"enum": [\n                "dim",\n                "nontext"\n              ]',
            '"const": "nontext"',
        )
    ],
    "grammar: no disabled": [
        (
            ROLES,
            "(disabled|front|hover|pressed)",
            "(front|hover|pressed)",
        )
    ],
    "readme: the live edge": [
        (
            README,
            "var(--edge-disabled) var(--color-border-control-disabled)",
            "var(--edge-disabled) var(--color-border-control)",
        )
    ],
    "readme: another most on paper": [
        (README, "where 40 is its most", "where 45 is its most")
    ],
    "page: most 41": [(PAGE, "Lc 40", "Lc 41")],
    "page: no least": [(PAGE, "from Lc 25 to\nLc 40", "to Lc 40")],
}
FILES = ["armorer.css", "armorer.views.json", "roles.md"]
STAGES = [
    ["./internal/contrast/", "./docs/"],
    [
        "-run=SignedOnes|Pair|Gaps|ContrastSchema|Seeded|Grammar|Changelog|Readme|InBothThemes",
        "./tokens/",
    ],
    ["-run=RolesThatExist|EachInk|TheirNumbers|Browser", "./tokens/"],
]


def judge(name, changes):
    root = SCRATCH / re.sub(r"[^a-z0-9.]+", "-", name)
    root.mkdir(parents=True)
    for beside in SOURCE.parent.iterdir():
        if beside.name not in (SOURCE.name, ".git"):
            (root / beside.name).symlink_to(beside)
    copy = root / SOURCE.name
    shutil.copytree(SOURCE, copy, ignore=shutil.ignore_patterns(".*"))
    for file, old, new in changes:
        path = copy / file
        kept = path.read_text()
        assert kept.count(old) >= 1, (name, file, old)
        path.write_text(kept.replace(old, new, 1))
    env = dict(os.environ, GOFLAGS="-buildvcs=false")
    for file in FILES if name.split(":")[0] in ("data", "row", "words") else []:
        made = subprocess.run(
            ["go", "run", "./cmd/generate", "tokens", f"generated/{file}"],
            cwd=copy,
            capture_output=True,
            check=True,
            env=env,
        )
        (copy / "tokens/generated" / file).write_bytes(made.stdout)
    for stage in STAGES:
        shown = subprocess.run(
            ["go", "test", "-count=1", "-timeout=100s", *stage],
            cwd=copy,
            capture_output=True,
            text=True,
            env=env,
            check=False,
        )
        failed = sorted(
            set(re.findall(r"^--- FAIL: (\S+)", shown.stdout, re.MULTILINE))
        )
        if shown.returncode:
            break
    said = ", ".join(failed) or (
        "survives"
        if shown.returncode == 0
        else (shown.stdout + shown.stderr)[-400:]
    )
    shutil.rmtree(root)
    return f"{name}: {said}"


FAULTS = {"one": ONE, "two": TWO}[sys.argv[3]]
for name, changes in FAULTS.items():
    if len(sys.argv) == 4 or any(word in name for word in sys.argv[4:]):
        print(judge(name, changes), flush=True)
