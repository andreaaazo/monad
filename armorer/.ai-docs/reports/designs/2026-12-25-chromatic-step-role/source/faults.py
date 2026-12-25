# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Plants each fault of the design in a scratch copy, says what it changed, runs the tests, and takes it back.

python3 faults.py <armorer of the scratch copy, committed with git>
The pinned Go and the pinned browser are found first in PATH.
"""

import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(sys.argv[1]).resolve()
HERE = pathlib.Path(__file__).resolve().parent
RED = """"60": {
          "$description": "Red that nobody uses.",
          "$value": {"colorSpace": "oklch", "components": [0.6, 0.12, 27]}
        },
        """
TAKES = '"wrongly": {"$value": "{primitive.chromatic.27.60}", "$description": "A primitive that takes it."},\n      '
WORDS = "one under the pointer, two while pressed"


def swap(name, old, new):
    path = ROOT / name
    text = path.read_text()
    if text.count(old) != 1:
        sys.exit(f"{name}: {old!r} is there {text.count(old)} times")
    path.write_text(text.replace(old, new))


def red():
    path = ROOT / "tokens/primitive.tokens.json"
    text = path.read_text()
    at = text.index('"84": {', text.index('"27": {'))
    path.write_text(text[:at] + RED + text[at:])


def rows():
    swap(
        "tokens/tokens_test.go",
        '\t\t"primitive.chromatic.27.84":',
        '\t\t"primitive.chromatic.27.60":  {Lightness: 0.6, Chroma: 0.12, Hue: 27},\n\t\t"primitive.chromatic.27.84":',
    )
    swap(
        "tokens/views_test.go",
        '\t\t{"primitive.chromatic.27.84",',
        '\t\t{"primitive.chromatic.27.60", "#BD6158"},\n\t\t{"primitive.chromatic.27.84",',
    )


def primitive_takes():
    red()
    swap(
        "tokens/primitive.tokens.json",
        '"brand": {',
        '"brand": {\n      ' + TAKES,
    )


def without_is_role():
    primitive_takes()
    swap(
        "tokens/tokens_test.go",
        "taken[token.Alias] || isRole(token.Path)",
        "true",
    )


def accent():
    swap(
        "tokens/primitive.tokens.json",
        '"chromatic": {',
        '"accent": {"60": {"$description": "Red that nobody uses.", "$value": {"colorSpace": "oklch", "components": [0.6, 0.12, 27]}}},\n    "chromatic": {',
    )
    swap(
        "tokens/tokens_test.go",
        '\t\t"primitive.chromatic.27.84":',
        '\t\t"primitive.accent.60": {Lightness: 0.6, Chroma: 0.12, Hue: 27},\n\t\t"primitive.chromatic.27.84":',
    )
    swap(
        "tokens/views_test.go",
        '\t\t{"primitive.chromatic.27.84",',
        '\t\t{"primitive.accent.60", "#BD6158"},\n\t\t{"primitive.chromatic.27.84",',
    )


def neutral():
    swap(
        "tokens/generated/neutral.tokens.json",
        '"neutral": {',
        '"neutral": {"55": {"$description": "A grey that nobody uses.", "$value": {"colorSpace": "oklch", "components": [0.55, 0.015, 294]}},',
    )


def orphan():
    swap(
        "tokens/theme/light.tokens.json",
        "{primitive.chromatic.27.42}",
        "{primitive.chromatic.27.47}",
    )


def light_alone():
    swap(
        "tokens/tokens_test.go",
        "taken := make(map[string]bool)\n\n\tfor _, shown := range views() {",
        'taken := make(map[string]bool)\n\n\tfor _, shown := range []view{{theme: "light", context: "evidence", medium: "wide"}} {',
    )


def sheet_takes():
    red()
    path = ROOT / "tokens/medium/sheet.tokens.json"
    text = path.read_text()
    path.write_text(
        text.replace("{color.text.primary}", "{primitive.chromatic.27.60}", 1)
    )


NEW = "TestEachColorStepHasARole"
INCREMENT = HERE / "increment.diff"
CASES = (
    (
        "today, and a red that no role takes, with its rows",
        False,
        lambda: (red(), rows()),
        ".",
    ),
    ("the increment", True, lambda: None, "."),
    ("the increment, and the same red", True, lambda: (red(), rows()), "."),
    (
        "the increment, and the same red in a group of another name, with its rows",
        True,
        accent,
        ".",
    ),
    ("a grey written by hand among the generated steps", True, neutral, NEW),
    ("a role leaves its step behind", True, orphan, NEW),
    ("a primitive alone takes the red", True, primitive_takes, NEW),
    (
        "the same, and the test takes any token for a role",
        True,
        without_is_role,
        NEW,
    ),
    ("the test reads one light view alone", True, light_alone, NEW),
    (
        "accepted: a role takes the red on a sheet alone",
        True,
        sheet_takes,
        NEW,
    ),
    (
        "the words change in dark alone",
        True,
        lambda: swap(
            "tokens/theme/dark.tokens.json",
            WORDS,
            "two under the pointer, one while pressed",
        ),
        ".",
    ),
    (
        "the words change in both themes",
        True,
        lambda: [
            swap(
                f"tokens/theme/{t}.tokens.json",
                WORDS,
                "two under the pointer, one while pressed",
            )
            for t in ("light", "dark")
        ],
        ".",
    ),
    (
        "the new line of the changelog names no role",
        True,
        lambda: swap(
            "CHANGELOG.md",
            "- `color.action.destructive.pressed` says how",
            "- `color.action.destructive.presed` says how",
        ),
        ".",
    ),
    (
        "the role leaves Added, and the new line still names it",
        True,
        lambda: swap(
            "CHANGELOG.md",
            "    `color.action.primary.pressed`, `color.action.destructive.pressed`;",
            "    `color.action.primary.pressed`;",
        ),
        ".",
    ),
)

git = lambda *a: (
    subprocess.run(
        ["git", "-C", str(ROOT), *a], capture_output=True, text=True, check=True
    ).stdout
)
for name, increment, plant, tests in CASES:
    git("checkout", "-q", "--", ".")
    if increment:
        subprocess.run(
            [
                "git",
                "-C",
                str(ROOT.parent),
                "apply",
                "--unidiff-zero",
                str(INCREMENT),
            ],
            check=True,
        )
    git("add", "-A")
    print(f"# {name}")
    plant()
    print(
        "  changed:",
        git("diff", "--numstat").replace("\n", "; ").replace("\t", " ")
        or "nothing",
    )
    run = subprocess.run(
        ["go", "test", "-count=1", "-run", tests, "./tokens"],
        cwd=ROOT,
        check=False,
        capture_output=True,
        text=True,
    )
    lines = [
        l.strip()
        for l in run.stdout.splitlines()
        if re.search(
            r"^(ok|FAIL\t)|^--- FAIL|_test\.go:\d+:|no tests to run", l.strip()
        )
    ]
    for line in lines[:6]:
        print("  " + re.sub(r"\s*[\d.]+s$|\(\d.*?s\)", "", line)[:210].rstrip())
    git("reset", "-q")
git("checkout", "-q", "--", ".")
