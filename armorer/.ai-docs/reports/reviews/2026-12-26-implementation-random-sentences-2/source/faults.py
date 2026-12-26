# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Try again each fault that random results were tried on, after their generator changed.

faults.py <armorer> <an empty folder> <go> <the commit of the limits> [planted]

First the faults of the mutation trial, U1 to U6, and those of what answers it, on every test of
the two packages. Then each of the 997 of the script of the random results that builds, on the
8,000 random results of the start 1 alone. Where these miss it, it names the first that sees it:
the results found before, the listed cases, random results of seven starts more, or the other tests
of results/. Nothing is written in <armorer>. Each run of the tests has a ceiling of memory and of time.
"""

import concurrent.futures
import importlib.util
import pathlib
import queue
import re
import shutil
import sys

BEFORE = pathlib.Path(__file__).resolve().parents[2] / (
    "2026-12-25-implementation-random-sentences/source"
)
PAGE, READER = "internal/result/page.go", "results/page_test.go"
GENERATOR = "results/random_test.go"
STARTS = 8
RANDOM = (
    "cd results && RESULTS_START={} exec ../broken.test -test.timeout=LIMIT "
    '-test.run="^FuzzEveryWordIsTrue$"'
)
WHOLE = (
    (
        PAGE,
        "\t\tvalue := reading.written(group)\n",
        "\t\tvalue := reading.written(group)\n"
        "\t\tif reading.Lead != noVerdict && "
        "reading.Verdicts[reading.Lead].Why == Mixed {\n"
        "\t\t\tvalue = written(group.Level, 0)\n\t\t}\n",
    ),
)
NO_LISTED = "with levels whole where the runs mix, and no listed case"
SHORTER = (
    GENERATOR,
    "for seed := range uint64(randomResults) {",
    "for seed := uint64(1); seed < randomResults; seed++ {",
)
SWAPPED = (
    READER,
    "\ttally.add(text.form(reading))\n\ttext.decimals()\n",
    "\ttext.decimals()\n\ttally.add(text.form(reading))\n",
)
CLASS = r"[^\pL\pN_\x{2010}\x{2011}-])"
PLANTED = (
    ("no fault", ()),
    (
        "U1, a least of five decimals is written with four",
        (
            (
                "internal/result/number.go",
                "written(number, places(number))",
                "written(number, min(places(number), mostDigits))",
            ),
        ),
    ),
    (
        "U2, ten pairs are a colon",
        (
            (
                PAGE,
                "strconv.Itoa(len(runs)) + noBreak",
                "string(rune('0'+len(runs))) + noBreak",
            ),
        ),
    ),
    (
        "U3, before rounding is said of the least",
        (
            (PAGE, '" or more"+reading.rounding())', '" or more")'),
            (
                PAGE,
                "\treturn rules\n",
                "\tif rule.Percent != nil {\n"
                "\t\trules[len(rules)-1] += reading.rounding()\n\t}\n\n"
                "\treturn rules\n",
            ),
        ),
    ),
    ("U4, the decimals are read before the sentence", (SWAPPED,)),
    ("U4, " + NO_LISTED, (SWAPPED, *WHOLE)),
    (
        "U5, another difference is said to a text that nobody keeps",
        (
            (
                READER,
                'value := text.reads(nil, strings.TrimLeft(said, "+−")).number()',
                'read := text.reads(nil, strings.TrimLeft(said, "+−"))\n'
                "\tvalue := read.number()",
            ),
            (
                READER,
                "\ttext.says(value.Cmp(gap) == 0",
                "\tread.says(value.Cmp(gap) == 0",
            ),
        ),
    ),
    (
        "U6, a result less, and no condition in the generator",
        (
            SHORTER,
            (
                GENERATOR,
                '"conditions": from.conditions()',
                '"conditions": []any{}',
            ),
        ),
    ),
    (
        "one result alone, by a loop cut short",
        (
            (
                GENERATOR,
                "for seed := range uint64(randomResults) {",
                "for seed := range uint64(1) {",
            ),
        ),
    ),
    (
        "the check of the decimals asks the lead alone, as tried",
        (
            (
                READER,
                "\ttold := slices.ContainsFunc(text.facts, "
                "func(one fact) bool {\n"
                "\t\treturn one.why == result.Holds || "
                "one.why == result.TooLittle\n\t})\n",
                "\twhy := text.facts[lead(text.facts)].why\n"
                "\ttold := why == result.Holds || why == result.TooLittle\n",
            ),
        ),
    ),
    *(
        (
            f"{name} parts two words, at {side} of the second",
            ((READER, end + CLASS, end + left),),
        )
        for side, end in (("the start", "(^|"), ("the end", "($|"))
        for name, left in (
            ("a hyphen", r"[^\pL\pN_\x{2010}\x{2011}])"),
            ("a hyphen of print", r"[^\pL\pN_-])"),
            ("an underscore", r"[^\pL\pN\x{2010}\x{2011}-])"),
        )
    ),
    (
        "a claim that ends in its unit wants the unit",
        ((READER, " && !strings.HasSuffix(claim, text.Unit)", ""),),
    ),
)


def loaded(path: pathlib.Path) -> object:
    """Give a script as a module."""
    about = importlib.util.spec_from_file_location("random", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


ONE = loaded(BEFORE / "faults.py")


def fails(folder: pathlib.Path, command: list) -> tuple[bool, str]:
    """Say whether the tests are red, and all that they said."""
    run = ONE.verdicts.one.under_ceiling(command, folder)
    return bool(run.returncode), run.stdout + run.stderr


def planted(copies: queue.Queue, go: str, name: str, edits: tuple) -> str:
    """Plant one fault, which may be in two places, and name the tests that see it."""
    folder, right = copies.get(), {}
    try:
        for file, old, new in edits:
            path = folder / file
            text = path.read_text()
            right.setdefault(path, text)
            if text.count(old) != 1:
                return f"{name}: its lines stand {text.count(old)} times"
            path.write_text(text.replace(old, new))
        packages = ["./results"]
        if NO_LISTED not in name:
            packages.append("./internal/result")
        red, said = fails(
            folder, [go, "test", "-count=1", "-timeout=60s", *packages]
        )
        if "[build failed]" in said:
            return f"{name}: does not build"
        tests = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.MULTILINE)))
        return f"{name}: {', '.join(tests) if red else 'green'}"
    finally:
        for path, text in right.items():
            path.write_text(text)
        copies.put(folder)


def why(folder: pathlib.Path, command: str) -> str | None:
    """Say why the tests are red, or nothing when they are green.

    A machine at work can stop a right test at its limit, so what stops there runs again with a wide
    one.
    """
    for limit in (10, 60):
        red, said = fails(
            folder, ["sh", "-c", command.replace("LIMIT", f"{limit}s")]
        )
        if not red:
            return None
        if "test timed out" not in said:
            break
    else:
        return "never ends"
    if re.search(r"^panic: ", said, re.MULTILINE):
        return "panics"
    first = ONE.SAID.search(said) or re.search(r"--- FAIL: (\w+/\S+)", said)
    return first[1] if first else "fails"


def met(copies: queue.Queue, go: str, fault: tuple) -> str:
    """Give one fault to the random results, then to the others until one sees it."""
    name, words, source = fault
    folder = copies.get()
    path = folder / name
    right = path.read_text()
    build = [go, "test", "-c", "-ldflags=-s -w", "-o", "broken.test"]
    fixed = f"{go} test -vet=off -count=1 -timeout=LIMIT "
    starts = [
        (f"random results of the start {start}", RANDOM.format(start))
        for start in range(1, 1 + ONE_RUN * STARTS, ONE_RUN)
    ]
    others = [
        ("those found", fixed + "-run=WhatWasFound ./results"),
        ("the listed cases", fixed + "./internal/result"),
    ]
    last = ("the other tests", fixed + "-skip=FuzzEveryWordIsTrue ./results")
    try:
        path.write_text(source)
        if fails(folder, [*build, "./results"])[0]:
            return f"{words}: does not build"
        for tests, command in (starts[0], *others, *starts[1:], last):
            reason = why(folder, command)
            if reason:
                return f"{words}: {tests}: {reason}"
        return f"{words}: MISSED"
    finally:
        path.write_text(right)
        copies.put(folder)


ONE_RUN = 8000


def main() -> None:
    """Try the planted faults, then those of before that build."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, limits = sys.argv[3:5]
    workers, copies = ONE.verdicts.one.WORKERS, queue.Queue()
    for worker in range(workers):
        folder = trial / f"now{worker}"
        shutil.copytree(armorer, folder, ignore=shutil.ignore_patterns(".*"))
        copies.put(folder)
    with concurrent.futures.ThreadPoolExecutor(workers) as pool:
        for said in pool.map(
            lambda fault: planted(copies, go, *fault), PLANTED
        ):
            print(said, flush=True)
        if "planted" in sys.argv:
            return
        every = ONE.verdicts.planted(armorer)
        every += ONE.verdicts.faults_of(armorer, limits)
        then = (BEFORE / "faults.txt").read_text().splitlines()[1:]
        built = [
            (fault, said)
            for fault, said in zip(every, then, strict=True)
            if not said.endswith(": does not build")
        ]
        print(f"\n{len(built)} faults of before that build", flush=True)
        said_now = pool.map(lambda pair: met(copies, go, pair[0]), built)
        for (_, before), said in zip(built, said_now, strict=True):
            seen = "missed" if before.endswith(": MISSED") else "seen"
            print(f"{said} ({seen} before)", flush=True)


if __name__ == "__main__":
    main()
