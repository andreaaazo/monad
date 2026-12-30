# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in the lines that a change added to a file, and name the tests that fail.

python3 -I faults.py FILE DIFF COPY...: FILE from armorer/, DIFF the change with no context lines,
each COPY a scratch copy of armorer/ with the change in it, for one worker. Each run of the tests
has 4 GB and 60 s at the most. Two tests that read files outside armorer/ are left out.
"""

import concurrent.futures
import pathlib
import queue
import re
import subprocess
import sys

CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 60 nice"
PACKAGES = (("./internal/browser",), ("./tokens", "./fonts", "./docs"))
RUN = "Browser|Page|Slide|Sheet|Cover"
OUTSIDE = "TestPagesLinkToWhatIsThere|TestTheSlideGivesTheAddressOfItsStudy"
NEAR = {
    "browser.given": ("browser.first", "browser.tab"),
    "given: ctx": ("given: started", "given: context.Background()"),
    "context.Canceled": ("context.DeadlineExceeded", "errPage"),
    "ended != nil": ("ended == nil",),
    " && ": (" || ",),
    "err = ended": (
        "err = context.Canceled",
        "err = errors.Join(err, ended)",
        "_ = ended",
    ),
    "errors.Is(err, context.Canceled)": (
        "!errors.Is(err, context.Canceled)",
        "err == context.Canceled",
        "err != nil",
        "func() bool { _, died := errors.AsType[*exec.ExitError](err); "
        "return errors.Is(err, context.Canceled) && !died }()",
        "(errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded))",
    ),
}


def added(diff):
    number = 0
    for line in diff.splitlines():
        if found := re.match(r"@@ -\S+ \+(\d+)", line):
            number = int(found[1])
        elif line.startswith("+") and not line.startswith("+++"):
            yield number
            number += 1


def faults(lines, numbers):
    for number in numbers:
        line = lines[number - 1]
        for old, news in NEAR.items():
            for found in re.finditer(re.escape(old), line):
                for new in news:
                    yield (
                        number,
                        line[: found.start()] + new + line[found.end() :],
                    )
        if found := re.fullmatch(r"(\s*)if (.*; )(.*) \{\n", line):
            space, first, condition = found.groups()
            yield number, f"{space}if {first}false && ({condition}) {{\n"
            yield number, f"{space}if {first}true || ({condition}) {{\n"
            for part in condition.split(" && "):
                rest = " && ".join(
                    p for p in condition.split(" && ") if p != part
                )
                yield number, f"{space}if {first}{rest} {{\n"


def run(tree):
    for packages in PACKAGES:
        ran = subprocess.run(
            [
                *CAP.split(),
                *("mise", "exec", "--", "go", "test", "-vet=off", "-count=1"),
                *("-timeout=50s", "-run", RUN, "-skip", OUTSIDE, *packages),
            ],
            cwd=tree,
            capture_output=True,
            text=True,
            check=False,
        )
        said = ran.stdout + ran.stderr
        if "[build failed]" in said:
            return "does not build"
        if ran.returncode:
            names = sorted(set(re.findall(r"(?m)^--- FAIL: (\S+)", said)))
            return ", ".join(names) or sys.exit(f"no test ran: {said}")
    return "survives"


def main():
    file, diff, *copies = sys.argv[1:]
    trees = queue.SimpleQueue()
    for name in copies:
        trees.put(pathlib.Path(name).resolve())
    whole = (pathlib.Path(copies[0]) / file).read_text(encoding="utf-8")
    lines = whole.splitlines(True)

    def one(changed):
        tree = trees.get()
        try:
            (tree / file).write_text(changed, encoding="utf-8")
            return run(tree)
        finally:
            (tree / file).write_text(whole, encoding="utf-8")
            trees.put(tree)

    if (said := one(whole)) != "survives":
        sys.exit(f"the tests fail with no fault: {said}")
    numbers = list(added(pathlib.Path(diff).read_text(encoding="utf-8")))
    seeds = list(dict.fromkeys(faults(lines, numbers)))
    print(len(seeds), "faults in lines", numbers, flush=True)
    changed = [
        "".join([*lines[: n - 1], new, *lines[n:]]) for n, new in seeds
    ]
    with concurrent.futures.ThreadPoolExecutor(len(copies)) as pool:
        for (number, new), said in zip(seeds, pool.map(one, changed)):
            print(f"{number}: {new.strip()} | {said}", flush=True)


main()
