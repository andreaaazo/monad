# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what a change adds to the reader, one thing at a time, and run its own tests.

faults.py <armorer> <an empty folder> <go> <a commit> [<a file of names>]

The faults of each line are those of the script of the words, two pieces before. This one adds
those of arithmetic: each comparison with its limit moved, each sign and each operation turned
round, each pair of names that a hand can cross, each verdict taken for the next, each loop cut
short, and each kind taken out of the lists that name it, or let into a branch of another. Then
each two that no test has seen, both at once, where they stand in one file on two lines. First of
all come the eight of the mutation trial, each a rule asked in the wrong order or of the wrong thing. Nothing
is written in <armorer>. Each run of the tests has a ceiling of memory and of time. With a file of
names, it tries those alone.
"""

import concurrent.futures
import importlib.util
import itertools
import pathlib
import queue
import re
import shutil
import sys

WORDS = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-words/source/faults.py"
)
NAMED = 5
READER = "./internal/result"
UNBUILT = 90
TRIAL = (
    '"$0" test -c -ldflags="-s -w" -o broken.test "$1" || exit 90; '
    'cd "$1" && exec ../../broken.test -test.timeout=5s'
)
KINDS = ("Answers", "Outcomes", "Pairs", "Things", "Trend")
TURNED = {
    "<": ("<=", ">"),
    "<=": ("<", ">="),
    ">": ("<",),
    ">=": (">", "<="),
    "+": ("-",),
    "-": ("+",),
    "/": ("*",),
    "%": ("/",),
    "++": ("--",),
}
CROSSED = (
    ("first", "second"),
    ("low", "high"),
    ("from", "level"),
    ("from", "change"),
    ("change", "part"),
    ("levels", "runs"),
    ("min", "max"),
    ("MinFunc", "MaxFunc"),
    ("Least", "Percent"),
    ("Claim", "Short"),
    ("mean", "median"),
    ("minus", "plus"),
    ("Holds", "TooLittle"),
    ("Mixed", "OneRun"),
    ("TooLittle", "Mixed"),
    ("OneRun", "Missing"),
    ("Missing", "Holds"),
    ("Groups", "Verdicts"),
    ("noBreak", '" "'),
    ("points", "percent"),
    ("Sub", "Add"),
    ("Mul", "Quo"),
    ("Quo", "Mul"),
    ("oneMore", "0"),
    ("oneMore", "2"),
    ("mostDigits", "3"),
    ("mostDigits", "5"),
)
LEAD = "\t\t\t\treading.Lead = index\n"
ONE_RUN = """\tcase len(first.Runs) == 1 || len(second.Runs) == 1:
\t\tverdict.Why = OneRun
"""
MIXES = """\tcase *result.Rule.Apart && !apart(first.Runs, second.Runs):
\t\tverdict.Why = Mixed
"""
LARGEST = "slices.MaxFunc({}, (*big.Rat).Cmp)"
LEAST = "slices.MinFunc({}, (*big.Rat).Cmp)"
PLANTED = (
    (
        "judge",
        "a pair is the difference of its middles",
        "\t\treturn []Group{result.group(&result.Things[1], result.differences())}, nil\n",
        "\t\tpair := result.group(&result.Things[1], result.differences())\n"
        "\t\tpair.Level = between(level(result.Statistic, exact(result.Things[0].Runs)),\n"
        "\t\t\tlevel(result.Statistic, exact(result.Things[1].Runs)))\n\n"
        "\t\treturn []Group{pair}, nil\n",
    ),
    (
        "judge",
        "runs that mix are asked before a single one",
        ONE_RUN + MIXES,
        MIXES + ONE_RUN,
    ),
    (
        "judge",
        "an outcome is cut in the order of its runs",
        "sorted(exact(result.Thing.Runs))",
        "exact(result.Thing.Runs)",
    ),
    (
        "judge",
        "the last of the strongest verdicts leads",
        f"{LEAD}\n\t\t\t\treturn\n\t\t\t}}\n\t\t}}\n",
        f"{LEAD}\t\t\t}}\n\t\t}}\n\n\t\tif reading.Lead != noVerdict {{\n\t\t\treturn\n\t\t}}\n",
    ),
    (
        "digits",
        "a miss in points stays under the percent",
        "shortest(verdict.change, verdict.needs)",
        "shortest(verdict.change, map[bool]*big.Rat{true: percentOf(reading), false: "
        "verdict.needs}[verdict.byShare])",
        "// DigitsOf",
        "func percentOf(reading *Reading) *big.Rat {\n"
        "\tif reading.Result.Rule.Percent == nil {\n\t\treturn nil\n\t}\n\n"
        "\treturn &reading.Result.Rule.Percent.Rat\n}\n\n// DigitsOf",
    ),
    (
        "digits",
        "the first verdict alone is checked",
        "slices.ContainsFunc(reading.Verdicts, ",
        "slices.ContainsFunc(reading.Verdicts[:min(len(reading.Verdicts), 1)], ",
    ),
    (
        "number",
        "runs around the others are apart",
        f"{LARGEST.format('first')}.Cmp({LEAST.format('second')}) < 0 ||\n\t\t"
        f"{LARGEST.format('second')}.Cmp({LEAST.format('first')}) < 0",
        "!slices.ContainsFunc(second, func(run *big.Rat) bool {\n\t\treturn "
        f"run.Cmp({LEAST.format('first')}) >= 0 && run.Cmp({LARGEST.format('first')}) <= 0"
        "\n\t})",
    ),
    (
        "claim",
        "the letters of a unit are bytes",
        "utf8.RuneCountInString(unit)",
        "len(unit)",
        '\t"math/big"\n\t"unicode/utf8"\n',
        '\t"math/big"\n',
    ),
)
TOKEN = re.compile(
    r"//[^\n]*|`[^`]*`|\"(?:\\.|[^\"\\\n])*\"|[A-Za-z_]\w*|\d+|\+\+|&&|\|\||[=!<>:+-]=|\S"
)
LOOP = re.compile(
    r"^(\t+)for (?:(\w+)(?:, (\w+))? := )?range ([^\n]+) \{\n", re.M
)
LISTED = re.compile(r"^\tcase ((?:\w+, )*\w+):\n", re.M)
ONLY = re.compile(r"result\.Kind == (\w+)")


def loaded(path: pathlib.Path) -> object:
    """Give the script of the words, as a module."""
    about = importlib.util.spec_from_file_location("words", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


one = loaded(WORDS)


class Faults:
    """The faults of one file of the reader."""

    def __init__(self, name: str, source: str, added: set) -> None:
        """Keep the file as it is, and the lines to change."""
        self.name, self.source, self.added = name, source, added
        self.start = source.index("\n)\n")
        self.found = [
            (words, text)
            for _, words, text in one.of_reader(name, source, added)
        ]

    def add(self, first: int, last: int, text: str, words: str) -> None:
        """Keep one fault, when its line is one of those to change."""
        line = self.source.count("\n", 0, first) + 1
        if line in self.added and first > self.start:
            self.found.append(
                (
                    f"{self.name}:{line}: {words}",
                    self.source[:first] + text + self.source[last:],
                )
            )

    def of_tokens(self) -> None:
        """Turn each operation, and cross each pair of names."""
        for token in TOKEN.finditer(self.source):
            first, last, word = token.start(), token.end(), token[0]
            for other in TURNED.get(word, ()):
                self.add(first, last, other, f"{word} is {other}, at {first}")
            for left, right in CROSSED:
                for here, there in ((left, right), (right, left)):
                    if word == here:
                        self.add(
                            first, last, there, f"{here} is {there}, at {first}"
                        )

    def of_loops(self) -> None:
        """Read each loop to its first item, to its first two, and past its first."""
        for loop in LOOP.finditer(self.source):
            tabs, first, second, over = loop.groups()
            head = f"{tabs}turn := -1\n{loop[0]}{tabs}\tturn++\n\n"
            for words, leaves in (
                ("its first item", "turn > 0"),
                ("its first two", "turn > 1"),
                ("all but its first", "turn == 0"),
            ):
                stop = f"{tabs}\tif {leaves} {{\n{tabs}\t\tcontinue\n{tabs}\t}}\n\n"
                self.add(
                    loop.start(),
                    loop.end(),
                    head + stop,
                    f"{over[:40]} read to {words}",
                )

    def of_kinds(self) -> None:
        """Take each kind out of the lists that name it, and let each into another's branch."""
        for case in LISTED.finditer(self.source):
            names = case[1].split(", ")
            if not set(names) <= set(KINDS):
                continue
            for name in names:
                left = [other for other in names if other != name]
                text = (
                    f"\tcase {', '.join(left)}:\n" if left else '\tcase "":\n'
                )
                self.add(*case.span(), text, f"{case[1]} without {name}")
        for only in ONLY.finditer(self.source):
            for kind in KINDS:
                if kind != only[1]:
                    self.add(
                        *only.span(),
                        f"({only[0]} || result.Kind == {kind})",
                        f"{only[1]} and {kind} too",
                    )

    def every(self) -> list:
        """Give all the faults of the file."""
        self.of_tokens()
        self.of_loops()
        self.of_kinds()
        return [(self.name, words, text) for words, text in self.found]


def both(right: str, one_way: str, other: str) -> str | None:
    """Lay two changes over one source, when they do not touch the same place."""
    spots = []
    for text in (one_way, other):
        first = 0
        while text[first : first + 1] == right[first : first + 1] != "":
            first += 1
        last = 0
        room = min(len(text), len(right)) - first
        while last < room and text[-1 - last] == right[-1 - last]:
            last += 1
        spots.append((first, len(right) - last, text[first : len(text) - last]))
    spots.sort()
    (first, end, text), (start, last, after) = spots
    if end > start or right.count("\n", 0, first) == right.count(
        "\n", 0, start
    ):
        return None
    return right[:first] + text + right[end:start] + after + right[last:]


def pairs_of(armorer: pathlib.Path, unseen: list) -> list:
    """Give each two faults of one file that no test has seen alone."""
    found = []
    for (name, first, text), (other, second, after) in itertools.combinations(
        unseen, 2
    ):
        laid = name == other and both((armorer / name).read_text(), text, after)
        if laid:
            found.append((name, f"{first} + {second}", laid))
    return found


def planted(armorer: pathlib.Path) -> list:
    """Give the faults of the mutation trial, that no change of a single word makes."""
    found = []
    for name, words, *edits in PLANTED:
        path = f"{one.READER}/{name}.go"
        text = (armorer / path).read_text()
        for before, after in itertools.batched(edits, 2):
            if text.count(before) != 1:
                sys.exit(f"{words}: {before!r} does not stand once")
            text = text.replace(before, after)
        found.append((path, f"trial, {words}", text))
    return found


def tried(fault: tuple, copies: queue.Queue, go: str) -> str:
    """Run the tests of the reader on one fault, and name those that see it."""
    name, words, source = fault
    folder = copies.get()
    path = folder / name
    right = path.read_text()
    try:
        path.write_text(source)
        run = one.under_ceiling(["sh", "-c", TRIAL, go, READER], folder)
        if run.returncode == UNBUILT:
            return f"{words}: does not build"
    finally:
        path.write_text(right)
        copies.put(folder)
    said = run.stdout + run.stderr
    seen = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.M)))
    for sign, meaning in (
        ("test timed out", "never ends"),
        ("panic: runtime error", "panics"),
    ):
        seen += [meaning] if sign in said else []
    if run.returncode in (124, 137):
        seen.append("stopped at the ceiling")
    return f"{words}: {', '.join(seen) or ('fails' if run.returncode else 'MISSED')}"


def placed(armorer: pathlib.Path, trial: pathlib.Path) -> queue.Queue:
    """Lay one copy of the reader for each process."""
    copies = queue.Queue()
    for worker in range(one.WORKERS):
        folder = trial / str(worker)
        folder.mkdir()
        for name in ("go.mod", "go.sum"):
            shutil.copy(armorer / name, folder)
        shutil.copytree(armorer / one.READER, folder / one.READER)
        copies.put(folder)
    return copies


def faults_of(armorer: pathlib.Path, commit: str) -> list:
    """Give each fault of what the reader gained since a commit."""
    found = []
    for path in sorted((armorer / one.READER).glob("*.go")):
        if path.name.endswith("_test.go"):
            continue
        name = f"{one.READER}/{path.name}"
        added = one.added_lines(armorer, commit, name)
        if added:
            found += Faults(name, path.read_text(), added).every()
    return found


def main() -> None:
    """Try each fault, after the code as it is."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, commit = sys.argv[3:NAMED]
    copies = placed(armorer, trial)
    name = f"{one.READER}/judge.go"
    right = (name, "no fault", (armorer / name).read_text())
    if not tried(right, copies, go).endswith("MISSED"):
        sys.exit("The tests fail with no fault: nothing here would prove one.")
    every = planted(armorer) + faults_of(armorer, commit)
    if len(sys.argv) > NAMED:
        names = pathlib.Path(sys.argv[NAMED]).read_text().splitlines()
        every = [fault for fault in every if fault[1] in names]
    print(f"{len(every)} faults", flush=True)
    with concurrent.futures.ThreadPoolExecutor(one.WORKERS) as pool:
        unseen = []
        answers = pool.map(lambda fault: tried(fault, copies, go), every)
        for fault, said in zip(every, answers, strict=True):
            print(said, flush=True)
            if said.endswith("MISSED"):
                unseen.append(fault)
        pairs = pairs_of(armorer, unseen)
        print(f"then {len(pairs)} pairs", flush=True)
        for said in pool.map(lambda fault: tried(fault, copies, go), pairs):
            print(said, flush=True)


if __name__ == "__main__":
    main()
