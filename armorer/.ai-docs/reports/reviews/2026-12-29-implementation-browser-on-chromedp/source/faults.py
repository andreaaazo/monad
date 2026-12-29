# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change one value, condition, message or statement at a time, and name the first test that fails.

python3 -I faults.py FILE CHANGED COPY...: FILE from armorer/, CHANGED the numbers of its changed
lines in JSON, or the output of an earlier run, whose survivors alone are seeded again. Each COPY is
a scratch copy of armorer/, with one worker. Each run of the tests has 4 GB and 100 s at the most.
"""

import concurrent.futures
import json
import os
import pathlib
import queue
import re
import subprocess
import sys
import uuid

CAP = "systemd-run --user --scope -q --unit={} -p MemoryMax=4G -p MemorySwapMax=0 timeout 100 nice"
TESTS = {
    "internal/browser/browser.go": (
        ("internal/browser", ("-test.parallel=2", "-test.timeout=30s")),
        (
            "tokens",
            ("-test.run=Browser", "-test.parallel=2", "-test.timeout=60s"),
        ),
        ("fonts", ("-test.run=Page", "-test.parallel=2", "-test.timeout=60s")),
    ),
}
SWAPS = {
    " == ": " != ",
    " === ": " !== ",
    " != ": " == ",
    " && ": " || ",
    " > ": " >= ",
    " < ": " <= ",
    "true": "false",
    "!drawn": "drawn",
    "!slices": "slices",
    "!browser": "browser",
    "|": "&",
    "return err\n": "return nil\n",
    "return nil, err\n": "return nil, nil\n",
}


def faults(lines):
    start = next(n for n, line in enumerate(lines) if line.startswith("const "))
    for number, line in enumerate(lines):
        if number < start or line.strip().startswith("//"):
            continue
        for found in re.finditer(r'"([^"\\]*)"', line):
            for other in {"", found[1] + "x"} - {found[1]}:
                yield (
                    number,
                    line[: found.start(1)] + other + line[found.end(1) :],
                )
        for found in re.finditer(r"(?<![\w.%\"-])\d[\d_]*(?![\w\"])", line):
            for near in (-1, 1):
                changed = str(int(found[0].replace("_", "")) + near)
                yield (
                    number,
                    line[: found.start()] + changed + line[found.end() :],
                )
        for old, new in SWAPS.items():
            for found in re.finditer(re.escape(old), line):
                yield number, line[: found.start()] + new + line[found.end() :]
        text = line.strip()
        if text.startswith(("case ", "if ")) and text.endswith((":", "{")):
            word = text.split(" ", 1)[0]
            condition = text[len(word) + 1 : -1].strip()
            yield number, f"{word} false && ({condition}) {text[-1]}\n"
            yield number, f"{word} true || ({condition}) {text[-1]}\n"
        if re.fullmatch(r"\t+.*[^{(\s]\n", line) and not re.fullmatch(
            r"\W*", text
        ):
            yield number, "\n"


def run(tree, tests):
    for package, limits in tests:
        binary = tree / f"{uuid.uuid4().hex}.test"
        built = subprocess.run(
            ["go", "test", "-vet=off", "-c", "-o", binary, f"./{package}"],
            cwd=tree,
            capture_output=True,
            text=True,
            check=False,
        )
        if built.returncode and ".go:" not in built.stderr:
            sys.exit(f"the build fails by itself: {built.stderr}")
        if built.returncode:
            return "does not build"
        unit = f"fault-{uuid.uuid4().hex}.scope"
        ran = subprocess.run(
            [*CAP.format(unit).split(), binary, "-test.failfast", *limits],
            cwd=tree / package,
            capture_output=True,
            text=True,
            check=False,
        )
        subprocess.run(
            ["systemctl", "--user", "stop", unit],
            capture_output=True,
            check=False,
        )
        binary.unlink()
        if ran.returncode not in {0, 1, 2, 124}:
            sys.exit(f"the tests do not run: {ran.returncode}: {ran.stderr}")
        if ran.returncode:
            said = r"test timed out|(?<=--- FAIL: )\S+"
            names = re.findall(said, ran.stdout + ran.stderr)
            return names[-1] if names else f"exit {ran.returncode}"
    return "survives"


def main():
    file, chosen, *copies = sys.argv[1:]
    trees = queue.SimpleQueue()
    for name in copies:
        trees.put(pathlib.Path(name).resolve())
    whole = (pathlib.Path(copies[0]) / file).read_text(encoding="utf-8")

    def one(changed):
        tree = trees.get()
        try:
            (tree / file).write_text(changed, encoding="utf-8")
            return run(tree, TESTS[file])
        finally:
            (tree / file).write_text(whole, encoding="utf-8")
            trees.put(tree)

    if (said := one(whole)) != "survives":
        sys.exit(f"the tests fail with no fault: {said}")
    lines = whole.splitlines(True)
    seeds = [
        (
            f"{number + 1}: {lines[number].strip()} -> {new.strip() or 'nothing'}",
            number,
            new,
        )
        for number, new in dict.fromkeys(faults(lines))
    ]
    if pathlib.Path(chosen).exists():
        earlier = pathlib.Path(chosen).read_text(encoding="utf-8").splitlines()
        unseen = {
            line.split(": ", 1)[-1]
            for line in earlier
            if line.endswith(" | survives")
        }
        seeds = [
            s
            for s in seeds
            if s[0].split(": ", 1)[-1] + " | survives" in unseen
        ]
    else:
        seeds = [s for s in seeds if s[1] + 1 in set(json.loads(chosen))]
    print(len(seeds), "faults", flush=True)
    changed = [
        "".join([*lines[:n], new, *lines[n + 1 :]]) for _, n, new in seeds
    ]
    with concurrent.futures.ThreadPoolExecutor(len(copies)) as pool:
        for (label, _, _), said in zip(seeds, pool.map(one, changed)):
            print(label, said, sep=" | ", flush=True)


main()
