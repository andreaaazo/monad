# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <a scratch folder> [a word of a name]...

Plants each fault alone in a copy of armorer, the signed rows with the value where the name says so,
runs the tests that can see it, the fastest first, and prints the ones that fail in the first group
that sees it. It wants the Go and the browser of mise.toml in PATH, and the generated files in line:
after a fault of a token they are made again.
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
WEB, LOG, PAGE = "docs/web.md", "CHANGELOG.md", "docs/colour.md"
SPACE, SPACE_TEST = "docs/space.md", "tokens/space_page_test.go"
DIM_PAIR = '"color.border.control.disabled",\n      "use": "dim"'
DIM = 'disabled": {\n          "$description": "The edge of what does not answer: dashed, and dimmer '
DIM += 'than any that does.",\n          "$value": "{primitive.neutral.'
STEPS = '"color.border.control.disabled":    {light: "neutral.77"'

FAULTS = {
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
    "data: least 29": [(DATA, '"least": 30', '"least": 29')],
    "data: least 31": [(DATA, '"least": 30', '"least": 31')],
    "data: most 39": [(DATA, '"most": 40', '"most": 39')],
    "data: no dim": [
        (DATA, '  "dim": {\n    "least": 30,\n    "most": 40\n  },\n', "")
    ],
    "data: disabled as nontext": [
        (DATA, DIM_PAIR, DIM_PAIR.replace("dim", "nontext"))
    ],
    "data: disabled as a live edge": [(LIGHT, DIM + "77", DIM + "60")],
    "data: disabled as it was approved": [(DARK, DIM + "60", DIM + "58")],
    "data: disabled in dark one step louder": [(DARK, DIM + "60", DIM + "66")],
    "row: disabled one step louder": [
        (LIGHT, DIM + "77", DIM + "76"),
        (ROLES, STEPS, STEPS.replace("77", "76")),
    ],
    "row: disabled louder": [
        (LIGHT, DIM + "77", DIM + "66"),
        (ROLES, STEPS, STEPS.replace("77", "66")),
        (
            ROWS,
            '"surface.page", dim, 0, 0, 30, 32.6',
            '"surface.page", dim, 0, 0, 30, 50.0',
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
    "web: the live edge": [
        (
            WEB,
            "var(--edge-disabled) var(--color-border-control-disabled)",
            "var(--edge-disabled) var(--color-border-control)",
        )
    ],
    "web: another most on paper": [
        (WEB, "where 40 is its most", "where 45 is its most")
    ],
    "page: most 41": [(PAGE, "Lc 40", "Lc 41")],
    "page: least 29": [(PAGE, "from Lc 30", "from Lc 29")],
    "page: no least": [(PAGE, "from Lc 30 to\nLc 40", "to\nLc 40")],
    "page: 45 on one side as 44": [(PAGE, "Lc 45 or", "Lc 44 or")],
    "page: another edge is dim": [
        (PAGE, "**Only `color.border.control.disabled` may", "**Only `color.border.control.hover` may")
    ],
    "page: a rule for other lines": [(PAGE, ", and that is no rule to draw others by:", ":")],
    "space: the live edge": [
        (SPACE, "`color.border.control.disabled`", "`color.border.control`")
    ],
    "space test: the edge not asked": [
        (SPACE_TEST, '"^The edge of what does not answer", ', "")
    ],
    "changelog: no disabled": [(LOG, "`color.border.control`, `color.border.control.disabled`,", "`color.border.control`,")],
}
FILES = ["armorer.css", "armorer.views.json", "roles.md"]
STAGES = [
    ["./internal/contrast/", "./docs/"],
    [
        "-run=SignedOnes|Pair|Gaps|ContrastSchema|Seeded|Grammar|Changelog|Rules|InBothThemes|PageOfSpace",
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


for name, changes in FAULTS.items():
    if len(sys.argv) == 3 or any(name.startswith(word) for word in sys.argv[3:]):
        print(judge(name, changes), flush=True)
