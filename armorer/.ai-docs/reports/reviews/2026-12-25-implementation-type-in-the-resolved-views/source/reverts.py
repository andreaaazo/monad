# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: reverts.py <the folder armorer> <an empty folder> <results> <base commit> <faults.txt>.

Puts back alone, in a copy, each file that the change touched and no test wrote, runs the tests of
the packages that build or read it, but those of the browser, and writes the ones that fail, one
line for each file. A file already in the results is not run again. Then it prints each test that
the change added and that neither these nor the seeded faults made fail.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

SOURCE, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
RESULTS, BASE, FAULTS = (
    pathlib.Path(sys.argv[3]),
    sys.argv[4],
    pathlib.Path(sys.argv[5]),
)


def git(*words):
    return subprocess.run(
        ["git", *words], cwd=SOURCE, capture_output=True, text=True, check=True
    ).stdout


def copy(number):
    copied = SCRATCH / f"revert-{number}" / "armorer"
    shutil.copytree(
        SOURCE,
        copied,
        ignore=shutil.ignore_patterns(".ai-docs", ".claude", ".git"),
    )
    shutil.copytree(
        SOURCE.parent / "monados/docs", copied.parent / "monados/docs"
    )
    return copied


def failing(copied, name):
    packages = (
        ("./internal/views", "./cmd/generate")
        if name.endswith(".go")
        else ("./cmd/generate", "./tokens")
    )
    done = subprocess.run(
        ["go", "test", "-count=1", "-timeout=60s", "-skip=Browser", *packages],
        cwd=copied,
        capture_output=True,
        text=True,
    )
    tests = sorted(
        set(re.findall(r"^--- FAIL: (Test\w+)", done.stdout, re.MULTILINE))
    )
    unbuilt = re.findall(
        r"^FAIL\s+\S+/(\w+) \[build failed\]", done.stdout, re.MULTILINE
    )
    return tests + [f"[{one} does not build]" for one in unbuilt]


def reverted(numbered):
    number, name = numbered
    copied = copy(number)
    (copied / name).write_text(git("show", f"{BASE}:./{name}"))
    with RESULTS.open("a") as results:
        results.write(f"{name}: {' '.join(failing(copied, name))}\n")


def main():
    changed = [
        name
        for name in git(
            "diff", "--name-only", "--relative", BASE, "--", "."
        ).splitlines()
        if not name.startswith(".ai-docs/") and not name.endswith("_test.go")
    ]
    RESULTS.touch()
    done = {line.split(":")[0] for line in RESULTS.read_text().splitlines()}
    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        list(
            pool.map(
                reverted,
                [one for one in enumerate(changed) if one[1] not in done],
            )
        )
    seen = set(re.findall(r"Test\w+", FAULTS.read_text() + RESULTS.read_text()))
    added = re.findall(
        r"^\+func (Test\w+)", git("diff", BASE, "--", "*_test.go"), re.MULTILINE
    )
    print(
        "added:",
        len(added),
        "never seen to fail:",
        " ".join(t for t in added if t not in seen) or "none",
    )


main()
