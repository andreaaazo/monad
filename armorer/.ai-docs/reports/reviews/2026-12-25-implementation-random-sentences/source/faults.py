# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Try each fault of the sentence on random results alone, before this change and after it.

faults.py <armorer> <an empty folder> <go> <the commit of the fix> <the commit of the sentence>

The faults are those of the script of the sentence and of its fixes. No listed case runs here:
each fault meets the 8,000 random results of one start, always the same, read by the general
test as it stands at the commit of the sentence, and then as it stands now. It prints what the
second says first. Nothing is written in <armorer>. Each run of the tests has a ceiling of
memory and of time.
"""

import concurrent.futures
import importlib.util
import pathlib
import queue
import re
import shutil
import subprocess
import sys

SENTENCE = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-sentence/source/faults.py"
)
FIXES = SENTENCE.parents[2] / (
    "2026-12-25-implementation-result-sentence-2/source/faults.py"
)
# The fixes wrote the lines of these again.
AGAIN = (
    (
        "digits",
        "the levels go down to none",
        "!reading.fewer(start)",
        "!reading.fewer(0)",
    ),
    (
        "page",
        "three things of 1, 1 and 3 runs have one each",
        "switch len(names) {",
        "switch {",
        "case len(reading.Groups):",
        "case len(names) > 1:",
        "case 1:",
        "case len(names) == 1:",
    ),
)
UNBUILT = 90
RANDOM = (
    '"$0" test -c -ldflags="-s -w" -o broken.test ./results || exit 90; '
    "cd results && RESULTS_START=1 exec ../broken.test -test.timeout=30s "
    '-test.run="^FuzzEveryWordIsTrue$"'
)
SAID = re.compile(r"truth_test\.go:\d+: ([^{m].*)")


def loaded(path: pathlib.Path) -> object:
    """Give the script of the sentence, as a module."""
    about = importlib.util.spec_from_file_location("sentence", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


verdicts = loaded(SENTENCE).verdicts
verdicts.PLANTED = (
    *(
        fault
        for fault in verdicts.PLANTED
        if fault[1] not in {again[1] for again in AGAIN}
    ),
    *AGAIN,
    *loaded(FIXES).PLANTED,
)


def before(armorer: pathlib.Path, commit: str, folder: pathlib.Path) -> None:
    """Put back the tests of the results as they were at a commit."""
    results = folder / "results"
    for path in results.glob("*_test.go"):
        path.unlink()
    listed = ["git", "ls-tree", "--name-only", commit, "results/"]
    names = subprocess.run(
        listed, cwd=armorer, check=True, capture_output=True, text=True
    ).stdout.split()
    for name in names:
        if name.endswith("_test.go"):
            shown = ["git", "show", f"{commit}:./{name}"]
            (folder / name).write_bytes(
                subprocess.run(
                    shown, cwd=armorer, check=True, capture_output=True
                ).stdout
            )


def says(folder: pathlib.Path, go: str) -> str | None:
    """Run the random results, and give what they say first, or nothing when they are green."""
    run = verdicts.one.under_ceiling(["sh", "-c", RANDOM, go], folder)
    if run.returncode == UNBUILT:
        return "does not build"
    said = run.stdout + run.stderr
    for sign, meaning in (
        ("test timed out", "never ends"),
        ("panic: runtime error", "panics"),
    ):
        if sign in said:
            return meaning
    if not run.returncode:
        return None
    first = SAID.search(said)
    return first[1] if first else "fails"


def met(fault: tuple, copies: queue.Queue, go: str) -> str:
    """Give one fault to the tests of before and to those of now."""
    name, words, source = fault
    folders = copies.get()
    try:
        answers = []
        for folder in folders:
            path = folder / name
            right = path.read_text()
            path.write_text(source)
            try:
                answers.append(says(folder, go))
            finally:
                path.write_text(right)
    finally:
        copies.put(folders)
    then, now = answers
    if now == "does not build":
        return f"{words}: does not build"
    seen = "seen before, " if then else ""
    return f"{words}: {seen}{now or 'MISSED'}"


def main() -> None:
    """Try each fault, after the code as it is."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, fix, sentence = sys.argv[3:]
    copies = queue.Queue()
    for worker in range(verdicts.one.WORKERS):
        folders = trial / f"then{worker}", trial / f"now{worker}"
        for folder in folders:
            shutil.copytree(
                armorer, folder, ignore=shutil.ignore_patterns(".*")
            )
        before(armorer, sentence, folders[0])
        if any(says(folder, go) for folder in folders):
            sys.exit("Red with no fault: nothing here would prove one.")
        copies.put(folders)
    every = verdicts.planted(armorer) + verdicts.faults_of(armorer, fix)
    print(f"{len(every)} faults", flush=True)
    with concurrent.futures.ThreadPoolExecutor(verdicts.one.WORKERS) as pool:
        for said in pool.map(lambda fault: met(fault, copies, go), every):
            print(said, flush=True)


if __name__ == "__main__":
    main()
