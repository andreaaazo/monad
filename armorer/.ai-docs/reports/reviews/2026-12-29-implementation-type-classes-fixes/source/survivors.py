# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: survivors.py <the folder armorer> <an empty folder>: the four survivors of the trial, again.

Each is made alone in the copy, with what its author would have updated beside it, and undone.
"""

import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, COPY = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
LETTERS = """  const letters = new Range();
  letters.selectNodeContents(claim);
  const { left, right } = letters.getBoundingClientRect();
"""
FAULTS = {
    "M1, the page folds on paper": [
        (
            "README.md",
            "@media screen and (width < 56rem)",
            "@media (width < 56rem)",
        )
    ],
    "M3, no claim holds the two classes": [
        (
            "tokens/generated/armorer.css",
            ".type-claim-2, .type-claim-3, .type-claim-4, .type-data, ",
            ".type-data, ",
        ),
        (
            "tokens/generated/armorer.css",
            ".type-claim-2, .type-claim-3, .type-claim-4, .type-code, ",
            ".type-code, ",
        ),
    ],
    "M5, the box and not the letters, with the claim on the wrong side": [
        (
            "tokens/testdata/browser/example.js",
            LETTERS,
            "  const { left, right } = value;\n",
        ),
        (
            "README.md",
            "      .result > :first-child { justify-self: end; }\n",
            "",
        ),
    ],
    "M6, the seam at 60 rem, its row and its sentence with it": [
        ("tokens/space.tokens.json", '"value": 56', '"value": 60'),
        ("tokens/space_test.go", '"56rem"', '"60rem"'),
        ("README.md", "56 rem, `window.seam`", "60 rem, `window.seam`"),
    ],
}

shutil.copytree(
    SOURCE,
    COPY / "armorer",
    ignore=shutil.ignore_patterns(".ai-docs", ".claude", ".git"),
)
shutil.copytree(SOURCE.parent / "monados/docs", COPY / "monados/docs")
copied = COPY / "armorer"
subprocess.run(["mise", "trust", "-q", str(copied)], check=False)


def judge(what):
    shown = subprocess.run(
        [
            "mise",
            "exec",
            "--",
            "go",
            "test",
            "-count=1",
            "-timeout",
            "60s",
            "./tokens",
        ],
        cwd=copied,
        capture_output=True,
        text=True,
        check=False,
    )
    failed = re.findall(r"^--- FAIL: (\w+)", shown.stdout, re.MULTILINE)
    said = re.findall(
        r"^ +\w+_test\.go:\d+: (.{0,110})", shown.stdout, re.MULTILINE
    )
    state = "NONE" if shown.returncode == 0 else shown.stderr[-300:]
    print(f"{what}\t{', '.join(failed) or state}\t{said[:1]}", flush=True)


judge("no fault")
for what, changes in FAULTS.items():
    kept = {name: (copied / name).read_text() for name, _, _ in changes}
    for name, old, new in changes:
        text = (copied / name).read_text()
        if text.count(old) != 1:
            sys.exit(f"{what}: {name} holds {text.count(old)} times {old!r}")
        (copied / name).write_text(text.replace(old, new))
    judge(what)
    for name, text in kept.items():
        (copied / name).write_text(text)
