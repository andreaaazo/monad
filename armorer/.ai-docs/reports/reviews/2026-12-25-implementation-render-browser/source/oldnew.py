# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed the same fault in the style sheet, in README.md or in the page of the test, and run the test
of the style sheet before and after this change: each must refuse what the other refuses.

python3 -I oldnew.py BEFORE AFTER: two copies of armorer/, with tokens.test built in each folder
tokens/ by `go test -c -o tokens.test ./tokens`.
"""

import concurrent.futures
import pathlib
import re
import subprocess
import sys

CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice"
SHEET, README, PAGE = (
    "tokens/generated/armorer.css",
    "README.md",
    "tokens/testdata/browser/page.js",
)


def seeds(tree: pathlib.Path):
    """Give a file, a name and the changed text, for one declaration in twelve and some by hand."""
    sheet = (tree / SHEET).read_text(encoding="utf-8")
    lines = sheet.splitlines(True)
    declared = [
        n for n, line in enumerate(lines) if re.match(r"\s+[\w-]+: .*;\n", line)
    ]
    for number in declared[:: max(1, len(declared) // 12)]:
        yield (
            SHEET,
            f"{number + 1}: {lines[number].strip()} -> nothing",
            "".join([*lines[:number], *lines[number + 1 :]]),
        )
    yield (
        SHEET,
        "@media print -> @media screen",
        sheet.replace("@media print", "@media screen"),
    )
    yield SHEET, "the whole sheet -> nothing", ""
    readme = (tree / README).read_text(encoding="utf-8")
    yield README, "dashed -> dotted", readme.replace("dashed", "dotted")
    yield (
        README,
        ":focus-visible -> :hover",
        readme.replace(":focus-visible", ":hover"),
    )
    page = (tree / PAGE).read_text(encoding="utf-8")
    yield PAGE, "a script that throws at once", "throw 0;\n" + page
    yield (
        PAGE,
        "a script that throws while it prints",
        page.replace("    const printed = lookEverywhere();", "    throw 0;"),
    )
    yield PAGE, "a script that throws at its end", page + "throw 0;\n"
    yield (
        PAGE,
        "a picture that is missing",
        page + 'new Image().src = "gone.png";\n',
    )


def run(tree: pathlib.Path, name: str, label: str, changed: str) -> str:
    """Say whether the tests of the sheet in the browser pass with one text changed."""
    whole = (tree / name).read_text(encoding="utf-8")
    if changed == whole and label != "no fault":
        sys.exit(f"{name} is not changed")
    (tree / name).write_text(changed, encoding="utf-8")
    try:
        ran = subprocess.run(
            [
                *CAP.split(),
                tree / "tokens/tokens.test",
                "-test.run",
                "Browser",
                "-test.timeout",
                "60s",
            ],
            cwd=tree / "tokens",
            capture_output=True,
            text=True,
            check=False,
        )
    finally:
        (tree / name).write_text(whole, encoding="utf-8")
    if ran.returncode not in {0, 1, 2}:
        sys.exit(f"the tests do not run: {ran.returncode}: {ran.stderr}")
    return "red" if ran.returncode else "green"


before, after = (pathlib.Path(name).resolve() for name in sys.argv[1:])
whole = (before / SHEET).read_text(encoding="utf-8")
for name, label, changed in [(SHEET, "no fault", whole), *seeds(before)]:
    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        old = pool.submit(run, before, name, label, changed)
        mine = changed
        if name == PAGE:
            mine = next(t for n, l, t in seeds(after) if l == label)
        new = pool.submit(run, after, name, label, mine)
    print(
        name,
        label,
        f"before {old.result()}",
        f"after {new.result()}",
        sep=" | ",
        flush=True,
    )
