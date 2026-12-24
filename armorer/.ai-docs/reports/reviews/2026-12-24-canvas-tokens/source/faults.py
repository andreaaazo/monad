# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed the faults of the review, one at a time, in a copy of armorer/, and say which tests fail.

mise exec -- /usr/bin/python3 -I <this file> FOLDER, from armorer/, FOLDER an armorer folder.
On fe93b72e the last two of the seven faults of the changelog are refused; with fixes.diff, all seven.
The last four add a name to the ones the grammar must refuse: red means that it takes the name.
"""

import os
import shutil
import subprocess
import sys
import tempfile

SOURCE = sys.argv[1]
CHANGELOG = "CHANGELOG.md"
TESTS = "tokens/tokens_test.go"


def replace(name, *pairs):
    def change(text):
        for old, new in pairs:
            assert old in text, (name, old)
            text = text.replace(old, new, 1)
        return text

    return name, change


def under_removed(text):
    start = text.index("- The choice `medium`:")
    end = text.index("- The measures of a canvas")
    entry = text[start:end].replace("`color.text.primary`", "the ink")
    text = text[:start] + text[end:]
    return text.replace(
        "\n### Changed\n", f"\n### Removed\n\n{entry}\n### Changed\n", 1
    )


FAULTS = {
    "control": replace(CHANGELOG),
    "a value more": replace(
        CHANGELOG,
        ("one of 1200 by 630.", "one of 1200 by 630; `narrow`, a phone."),
    ),
    "a value of another choice": replace(
        CHANGELOG, ("`theme`: `light` or", "`theme`: `light`, `slide` or")
    ),
    "a choice under Removed": (CHANGELOG, under_removed),
    "a later line that removes a value": replace(
        CHANGELOG,
        (
            "### Changed",
            "### Removed\n\n- The choice `medium`: `slide`.\n\n### Changed",
        ),
    ),
    "a choice that is none": replace(
        CHANGELOG,
        (
            "- The choice `medium`:",
            "- The choice `density`: `high`.\n- The choice `medium`:",
        ),
    ),
    "a value less": replace(
        CHANGELOG, ("`theme`: `light` or `dark`", "`theme`: `light`")
    ),
    "the values of two choices swapped": replace(
        CHANGELOG,
        (
            "`theme`: `light` or `dark`",
            "`theme`: `evidence`, `product` or `brand`",
        ),
        (
            "`context`: `evidence`, `product` or `brand`",
            "`context`: `light` or `dark`",
        ),
    ),
}
for refused in (
    "mark.node.width",
    "mark.node.hover",
    "layout.brand",
    "layout.canvas.depth",
):
    FAULTS[f"the grammar refuses {refused}"] = replace(
        TESTS, ('"layout.margin.84",', f'"layout.margin.84", "{refused}",')
    )

for title, (name, change) in FAULTS.items():
    with tempfile.TemporaryDirectory() as parent:
        copy = os.path.join(parent, "armorer")
        shutil.copytree(
            SOURCE,
            copy,
            ignore=shutil.ignore_patterns(
                ".ai-docs", ".claude", ".agents", ".codex", "fonts"
            ),
        )
        path = os.path.join(copy, name)
        with open(path, encoding="utf-8") as file:
            text = file.read()
        with open(path, "w", encoding="utf-8") as file:
            file.write(change(text))
        output = subprocess.run(
            ["go", "test", "./tokens"],
            cwd=copy,
            capture_output=True,
            text=True,
            check=False,
        )
    if title == "control" and output.returncode:
        sys.exit(
            f"the tests fail with no fault:\n{output.stdout}{output.stderr}"
        )
    failed = sorted(
        line.split()[2]
        for line in output.stdout.splitlines()
        if line.startswith("--- FAIL")
    )
    print(
        "red  " if output.returncode else "green",
        title,
        "->",
        ", ".join(failed) or "no test",
    )
