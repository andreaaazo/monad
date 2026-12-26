# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the sentence adds to the reader, one thing at a time, and name what sees it.

faults.py <armorer> <an empty folder> <go> <a commit> [<a file of names>]

The faults of each line are those of the script of the verdicts, two pieces before, with the names
that a hand can cross in a sentence. First come the faults planted by hand. What the listed cases
do not see meets the general test, on the 8,000 results of one start, always the same. Nothing is
written in <armorer>. Each run of the tests has a ceiling of memory and of time. With a file of
names, it tries those alone.
"""

import concurrent.futures
import importlib.util
import pathlib
import shutil
import sys

VERDICT = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-verdict/source/faults.py"
)
NAMED = 5
GENERAL = (
    '"$0" test -c -ldflags="-s -w" -o broken.test ./results || exit 90; '
    "cd results && RESULTS_START=1 exec ../broken.test -test.timeout=30s "
    '-test.run="EveryWord"'
)
CROSSED = (
    ("stop", "comma"),
    ("andThen", "comma"),
    ("Many", "One"),
    ("Long", "Short"),
    ("Name", "Said"),
    ("ErrPhrase", "ErrSentence"),
    ("amount", "pointed"),
    ("needs", "asks"),
    ("Outcomes", "Pairs"),
)
PLANTED = (
    (
        "page",
        "the runs of the other are always runs",
        '" of one reaches a "+one+" of the other"',
        '" of one reaches a run of the other"',
    ),
    (
        "digits",
        "a miss in points is not held to what was measured",
        "\tcase verdict.Why == TooLittle:\n\t\treturn alike(gap, ",
        "\tcase verdict.Why == TooLittle && reading.Result.Unit != percent:\n"
        "\t\treturn alike(gap, ",
    ),
    (
        "digits",
        "the levels go down to none",
        "for reading.digits > start &&",
        "for reading.digits > 0 &&",
    ),
    (
        "page",
        "a capital is one byte",
        "\tfirst, size := utf8.DecodeRuneInString(text)\n\n"
        "\treturn string(unicode.ToUpper(first)) + text[size:]\n",
        "\treturn strings.ToUpper(text[:1]) + text[1:]\n",
        '\t"unicode"\n\t"unicode/utf8"\n',
        "",
    ),
    (
        "page",
        "the unit that left the first claim opens every sentence",
        'if verdict.left != "" {\n\t\tstart = verdict.left',
        'if left := reading.Verdicts[0].left; left != "" {\n\t\tstart = left',
    ),
    (
        "page",
        "the percent is asked before the least",
        "\tcase !verdict.byShare:\n\t\treturn reading.pointed(inFull(verdict.needs))\n"
        "\tcase strings.HasSuffix(miss, percent):\n"
        "\t\treturn inFull(verdict.asks) + percent\n"
        "\tdefault:\n\t\treturn reading.asksPart()\n",
        "\tcase strings.HasSuffix(miss, percent):\n"
        "\t\treturn inFull(verdict.asks) + percent\n"
        "\tcase verdict.asks != nil:\n\t\treturn reading.asksPart()\n"
        "\tdefault:\n\t\treturn reading.pointed(inFull(verdict.needs))\n",
    ),
    (
        "page",
        "the numbers of runs go the other way round",
        "result.taken(len(second.Runs), len(first.Runs))",
        "result.taken(len(first.Runs), len(second.Runs))",
    ),
    (
        "page",
        "three things of 1, 1 and 3 runs have one each",
        "if len(names) == len(reading.Groups) {",
        "if len(names) > 1 {",
    ),
    (
        "page",
        "the difference of a pair of shares is a share",
        "reading.pointed(reading.gap(group.Level))",
        "reading.amount(reading.gap(group.Level))",
    ),
)


def loaded(path: pathlib.Path) -> object:
    """Give the script of the verdicts, as a module."""
    about = importlib.util.spec_from_file_location("verdicts", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


verdicts = loaded(VERDICT)
verdicts.CROSSED += CROSSED
verdicts.PLANTED = PLANTED


def met(fault: tuple, folder: pathlib.Path, go: str) -> str:
    """Run the general test on one fault that no listed case sees."""
    name, words, source = fault
    path = folder / name
    right = path.read_text()
    try:
        path.write_text(source)
        run = verdicts.one.under_ceiling(["sh", "-c", GENERAL, go], folder)
    finally:
        path.write_text(right)
    return f"{words}: {'the general test' if run.returncode else 'MISSED'}"


def main() -> None:
    """Try each fault, after the code as it is."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, commit = sys.argv[3:NAMED]
    copies = verdicts.placed(armorer, trial)
    name = f"{verdicts.one.READER}/page.go"
    right = (name, "no fault", (armorer / name).read_text())
    whole = trial / "whole"
    shutil.copytree(armorer, whole, ignore=shutil.ignore_patterns(".*"))
    seen = verdicts.tried(right, copies, go), met(right, whole, go)
    if not all(said.endswith("MISSED") for said in seen):
        sys.exit("The tests fail with no fault: nothing here would prove one.")
    every = verdicts.planted(armorer) + verdicts.faults_of(armorer, commit)
    if len(sys.argv) > NAMED:
        names = pathlib.Path(sys.argv[NAMED]).read_text().splitlines()
        every = [fault for fault in every if fault[1] in names]
    print(f"{len(every)} faults", flush=True)
    with concurrent.futures.ThreadPoolExecutor(verdicts.one.WORKERS) as pool:
        unseen = []
        answers = pool.map(
            lambda fault: verdicts.tried(fault, copies, go), every
        )
        for fault, said in zip(every, answers, strict=True):
            print(said, flush=True)
            if said.endswith("MISSED"):
                unseen.append(fault)
    print(f"then {len(unseen)} on the general test", flush=True)
    for fault in unseen:
        print(met(fault, whole, go), flush=True)


if __name__ == "__main__":
    main()
