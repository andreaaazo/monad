# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the fix of the limits adds, one thing at a time, and name the tests that see it.

faults.py <armorer> <an empty folder> <go> <a commit>

The faults of each line of the reader are those of the script of the verdicts. Others are planted by
hand: the rule of the full stop taken from each of its three texts of the schema, and its pattern
made wider and narrower; the search of fewer decimals left out, or with another limit; and the two
rules of the general test, its tolerance and the figures of a level, made wider and narrower. Each
meets the tests of the reader and those of the contract, with the
random results of one start, always the same. Nothing is written in <armorer>. Each run of the
tests has a ceiling of memory and of time.
"""

import concurrent.futures
import importlib.util
import pathlib
import queue
import re
import shutil
import sys

VERDICT = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-verdict/source/faults.py"
)
SCHEMA = "results/result.schema.json"
RULE = re.compile(r',\n *\{\n *"\$ref": "#/definitions/unstopped"\n *\}', re.M)
PATTERN = '"pattern": "[^.]$"'
PATTERNS = ("[^.]", "[^.!]$", "[^.]?$", "[^.,]$", "^[^.]*$", "[^.]..$")
READER = "internal/result/digits.go"
GENERAL = "results/levels_test.go"
PLANTED = (
    (
        READER,
        "no fewer decimals are looked for",
        "\n\treading.goBack()\n",
        "",
    ),
    (
        READER,
        "the share is held with a decimal more, as in the first draft",
        "max(places(verdict.asks), oneMore)",
        "places(verdict.asks) + oneMore",
    ),
    (
        READER,
        "the share is held with one decimal, whatever the percent",
        "max(places(verdict.asks), oneMore)",
        "oneMore",
    ),
    (
        READER,
        "the last decimal goes where a level shows one figure with it",
        "\n\treading.goBack()\n",
        "\n\treading.goBack()\n\n"
        "\tif reading.digits > 0 && !reading.figures(reading.digits) {\n"
        "\t\tif reading.digits--; reading.hides() {\n"
        "\t\t\treading.digits++\n\t\t}\n\t}\n",
    ),
    (
        READER,
        "a level may keep one figure",
        " && reading.figures(fewer); fewer--",
        "; fewer--",
    ),
    (
        READER,
        "a level keeps two figures even where it is exact",
        "rounded(level, digits).Cmp(level) != 0 &&",
        "true &&",
    ),
    (
        READER,
        "a level keeps three figures",
        '"0")) < twoShown',
        '"0")) < twoShown+1',
    ),
    (
        READER,
        "the zeros at the start of a level are figures",
        'len(strings.TrimLeft(short, "0"))',
        "len(short)",
    ),
    (
        GENERAL,
        "the test asks a whole share of levels with one figure",
        "digits < last && text.shows(digits)",
        "digits < last",
    ),
    (
        GENERAL,
        "the test asks two figures one decimal past the runs too",
        "(digits == last || digits < last && text.shows(digits))",
        "digits <= last && text.shows(digits)",
    ),
    (
        GENERAL,
        "the test asks two figures of a level that is exact",
        "short.Cmp(level) != 0 && short.Cmp(ten) < 0",
        "short.Cmp(ten) < 0",
    ),
    (
        GENERAL,
        "the test allows half a point at four decimals",
        "\tif digits < digitsMost {\n\t\tplaces = max(places, 1)\n\t}\n",
        "\tif places = max(places, 1); digits >= digitsMost {\n\t\tplaces = 0\n\t}\n",
    ),
    (
        READER,
        "points look for fewer decimals too",
        "reading.Result.Unit == percent || reading.hides() ||",
        "reading.hides() ||",
    ),
    (
        GENERAL,
        "the test allows 0.05 for each percent",
        "places = max(places, 1)",
        "places = 1",
    ),
    (
        GENERAL,
        "the test allows 0.005 for each percent",
        "places = max(places, 1)",
        "places = max(places, 2)",
    ),
)
UNBUILT = 90
TESTS = (
    '"$0" vet ./internal/result ./results || exit 90; '
    'RESULTS_START=1 exec "$0" test -count=1 -timeout=60s ./internal/result ./results'
)


def loaded(path: pathlib.Path) -> object:
    """Give the script of the verdicts, as a module."""
    about = importlib.util.spec_from_file_location("verdicts", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


verdicts = loaded(VERDICT)


def of_schema(armorer: pathlib.Path) -> list:
    """Give the faults of the rule of the full stop."""
    text = (armorer / SCHEMA).read_text()
    found = [
        (
            SCHEMA,
            f"the text {turn} may end with a full stop",
            text[: place.start()] + text[place.end() :],
        )
        for turn, place in enumerate(RULE.finditer(text), 1)
    ]
    return found + [
        (
            SCHEMA,
            f"the pattern is {other}",
            text.replace(PATTERN, f'"pattern": "{other}"'),
        )
        for other in PATTERNS
    ]


def planted(armorer: pathlib.Path) -> list:
    """Give the faults planted by hand in the reader and in the general test."""
    found = []
    for name, words, before, after in PLANTED:
        text = (armorer / name).read_text()
        if text.count(before) != 1:
            sys.exit(f"{words}: {before!r} does not stand once")
        found.append((name, words, text.replace(before, after)))
    return found


def tried(fault: tuple, copies: queue.Queue, go: str) -> str:
    """Run the tests on one fault, and name those that see it."""
    name, words, source = fault
    folder = copies.get()
    path = folder / name
    right = path.read_text()
    try:
        path.write_text(source)
        run = verdicts.one.under_ceiling(["sh", "-c", TESTS, go], folder)
    finally:
        path.write_text(right)
        copies.put(folder)
    if run.returncode == UNBUILT:
        return f"{words}: does not build"
    said = run.stdout + run.stderr
    seen = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.M)))
    return f"{words}: {', '.join(seen) or ('fails' if run.returncode else 'MISSED')}"


def main() -> None:
    """Try each fault, after the code as it is."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, commit = sys.argv[3:]
    copies = queue.Queue()
    for worker in range(verdicts.one.WORKERS):
        folder = trial / str(worker)
        shutil.copytree(armorer, folder, ignore=shutil.ignore_patterns(".*"))
        copies.put(folder)
    right = (SCHEMA, "no fault", (armorer / SCHEMA).read_text())
    if not tried(right, copies, go).endswith("MISSED"):
        sys.exit("The tests fail with no fault: nothing here would prove one.")
    every = planted(armorer) + of_schema(armorer)
    every += verdicts.faults_of(armorer, commit)
    print(f"{len(every)} faults", flush=True)
    with concurrent.futures.ThreadPoolExecutor(verdicts.one.WORKERS) as pool:
        for said in pool.map(lambda fault: tried(fault, copies, go), every):
            print(said, flush=True)


if __name__ == "__main__":
    main()
