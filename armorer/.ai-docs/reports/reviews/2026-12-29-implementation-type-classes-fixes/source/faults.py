# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <an empty folder>

Takes away alone each line of the page that README.md gives to copy, changes alone each of its values,
and prints the tests of tokens/ that fail. The tests are built once: they read the page as they run.
"""

import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, COPY = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
NEAR = (
    ("reset, armorer", "armorer, reset"),
    ("56rem", "75rem"),
    ("align-items: center", "align-items: end"),
    ("align-items: center", "align-items: start"),
    ("pretty", "balance"),
    ("pre-wrap", "pre"),
    ("type-claim-3", "type-claim-2"),
    ("type-claim-3", "type-claim-4"),
    ("--space-within", "--space-next"),
    (
        "GRUB is not started.",
        "GRUB is not started, and its menu waits for two seconds more, in both.",
    ),
    ("minmax(0, var(--page-measure))", "var(--page-measure)"),
    ("type-body", "type-data"),
    ('td class="type-data"', "td"),
    ("screen and (width < 56rem)", "(width < 56rem)"),
    ("56rem", "57rem"),
    ("border-spacing: 0", "border-spacing: 2px"),
    ("padding: var(--space-read-row)", "padding: var(--space-within)"),
    ('class="type-label" scope="row"', 'scope="row"'),
)

shutil.copytree(
    SOURCE,
    COPY / "armorer",
    ignore=shutil.ignore_patterns(".ai-docs", ".claude", ".git"),
)
shutil.copytree(SOURCE.parent / "monados/docs", COPY / "monados/docs")
copied = COPY / "armorer"
subprocess.run(["mise", "trust", "-q", str(copied)], check=False)
subprocess.run(
    [
        "mise",
        "exec",
        "--",
        "go",
        "test",
        "-c",
        "-o",
        "example.test",
        "./tokens",
    ],
    cwd=copied,
    check=True,
)
readme = copied / "README.md"
kept = readme.read_text()
start = kept.index("<!doctype html>")
end = kept.index("```", start)
page = kept[start:end]


def judge(what, new):
    readme.write_text(kept[:start] + new + kept[end:])
    shown = subprocess.run(
        [
            "mise",
            "exec",
            "--",
            "../example.test",
            "-test.run",
            "Readme|EachStyle|Sheet",
        ],
        cwd=copied / "tokens",
        capture_output=True,
        text=True,
        check=False,
    )
    readme.write_text(kept)
    tests = sorted(
        set(re.findall(r"^--- FAIL: (\w+)", shown.stdout, re.MULTILINE))
    )
    print(
        f"{what}\t{', '.join(tests) or ('NONE' if shown.returncode == 0 else 'stops')}",
        flush=True,
    )


judge("no fault", page)
lines = page.splitlines(keepends=True)
for number, line in enumerate(lines):
    if line.strip() not in (
        "}",
        "</head>",
        "</body>",
        "</html>",
        "</style>",
        "</div>",
        "</table>",
        "<style>",
    ):
        judge(
            f"without {line.strip()[:60]}",
            "".join(lines[:number] + lines[number + 1 :]),
        )
for old, new in NEAR:
    judge(f"{old} -> {new}", page.replace(old, new, 1))
