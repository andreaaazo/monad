# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: reverts.py <the folder armorer> <a scratch copy of it> <base commit>

Puts each file of the change back alone, as it was before, then breaks alone each rule of the sheet
that chooses a style by its place, and prints the tests of tokens/ that fail.
"""

import pathlib
import re
import subprocess
import sys

SOURCE, COPY = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
SHEET = "tokens/generated/armorer.css"
PRODUCT = '@scope ([data-context="product"]) { .type-title {'
ANY = "@scope ([data-context]) { .type-title {"


def before(name):
    return subprocess.run(
        ["git", "show", f"{sys.argv[3]}:./{name}"],
        cwd=SOURCE,
        capture_output=True,
        text=True,
        check=True,
    ).stdout


def judge(what, name, new):
    path = COPY / name
    kept = path.read_text()
    assert new != kept, what
    path.write_text(new)
    shown = subprocess.run(
        [
            "../rev.test",
            "-test.run",
            "Browser|Sheet|EachStyleOf|ReadersOfTheStyles|ReadmeLinksBoth",
        ],
        cwd=COPY / "tokens",
        capture_output=True,
        text=True,
        check=False,
    )
    path.write_text(kept)
    tests = sorted(
        set(re.findall(r"^--- FAIL: (\w+)", shown.stdout, re.MULTILINE))
    )
    print(f"{what}\t{', '.join(tests) or 'NONE'}", flush=True)


subprocess.run(["mise", "trust", "-q", str(COPY)], check=False)
subprocess.run(
    ["mise", "exec", "--", "go", "test", "-c", "-o", "rev.test", "./tokens"],
    cwd=COPY,
    check=True,
)
for name in ("README.md", "CHANGELOG.md", SHEET):
    judge(f"{name} as it was", name, before(name))
sheet = (COPY / SHEET).read_text()
judge(
    "the title of a product with no scope",
    SHEET,
    sheet.replace(PRODUCT, '[data-context="product"] .type-title { & {', 1),
)
head, screen, rest = sheet.partition("@media screen")
narrow, paper, last = rest.rpartition("@media print")
judge(
    "no scope of every context on the screen",
    SHEET,
    head.replace(ANY, "@scope (.none) { .type-title {") + screen + rest,
)
judge(
    "no scope of every context in a narrow window",
    SHEET,
    head
    + screen
    + narrow.replace(ANY, "@scope (.none) { .type-title {")
    + paper
    + last,
)
judge(
    "no scope of every context on paper",
    SHEET,
    head
    + screen
    + narrow
    + paper
    + last.replace(ANY, "@scope (.none) { .type-title {"),
)
judge(
    "a code that takes nothing inside a class",
    SHEET,
    re.sub(r":is\((.*)\) \.type-code", r":is(\1) .none", sheet),
)
judge(
    "a strong word that takes nothing inside a class",
    SHEET,
    re.sub(r":is\((.*)\) \.type-strong", r":is(\1) .none", sheet),
)
judge(
    "an ink of its own for a label",
    SHEET,
    sheet.replace(
        "  .type-label {\n",
        "  .type-label {\n    color: var(--color-text-primary);\n",
        1,
    ),
)
