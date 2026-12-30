# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: trial.py <the folder armorer, with the change> <the commit before it> <a scratch folder>
    faults|before

Plants in a copy, one at a time, the faults of the mutation trial that touch the page to copy, or puts
back each file as it was before the change, and prints the tests that fail with the first line of each.
It wants the Go of mise.toml in PATH: mise exec -- python3 trial.py ...
"""

import pathlib
import re
import shutil
import subprocess
import sys

ARMORER, SCRATCH = (pathlib.Path(sys.argv[n]).resolve() for n in (1, 3))
SEAM = "h1, table, pre { margin-inline-start: calc(var(--page-names) + "
FAULTS = {
    "1, the seam of Evidence in every context": (
        SEAM + "var(--space-within)); }",
        SEAM + "var(--space-within)); }\n      @media screen and "
        "(width >= 75rem) { h1, table, pre { margin-inline-start: "
        "calc(33rem + var(--space-within)); } }",
    ),
    "2, the margin of the page on paper too": (
        "@media screen {\n        body {",
        "@media all {\n        body {",
    ),
    "3, a proof as wide as its longest word": (
        ".result { grid-template-columns: minmax(0, var(--page-measure)); }",
        ".result { grid-template-columns: minmax(auto, var(--page-measure)); }",
    ),
    "5, a figure with no class": (
        '<td class="type-data">15&nbsp;s</td>',
        "<td>15&nbsp;s</td>",
    ),
    "6, another space for the margin": (
        "padding: var(--page-margin);",
        "padding: var(--space-group);",
    ),
}
BEFORE = [
    "tokens/generated/armorer.css",
    "docs/web.md",
    "docs/program.md",
]
TESTS = (
    "TestThePage|TestTheWebPage|TestAClaim|TestAProgram|TestSheet|TestBrowser"
)


def tested(folder, name):
    said = subprocess.run(
        ["go", "test", "-timeout", "60s", "./tokens", "-run", TESTS],
        cwd=folder,
        capture_output=True,
        text=True,
    ).stdout
    print(f"== {name}")
    for found in re.finditer(
        r"^--- FAIL: (\w+).*\n(?:\s+--- FAIL.*\n)?(.*)", said, re.M
    ):
        print(f"{found[1]} | {found[2].strip()[:200]}")
    print(said.splitlines()[-1][:120], flush=True)


def faults(folder):
    page = folder / "docs/web.md"
    kept = page.read_text()
    for name, (own, other) in FAULTS.items():
        if kept.count(own) != 1:
            sys.exit(f"{name}: the page does not hold it once")
        page.write_text(kept.replace(own, other))
        tested(folder, name)


def before(folder):
    for name in BEFORE:
        file = folder / name
        now = file.read_text()
        file.write_text(
            subprocess.run(
                ["git", "-C", ARMORER, "show", f"{sys.argv[2]}:armorer/{name}"],
                capture_output=True,
                check=True,
                text=True,
            ).stdout
        )
        tested(folder, f"{name} of before")
        file.write_text(now)


copy = SCRATCH / f"trial-{sys.argv[4]}"
shutil.rmtree(copy, ignore_errors=True)
shutil.copytree(ARMORER, copy, ignore=shutil.ignore_patterns(".ai-docs"))
{"before": before, "faults": faults}[sys.argv[4]](copy)
shutil.rmtree(copy)
