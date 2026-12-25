# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""List every fault of a draft from its diff, seed each alone, say what no test sees.

python3 list.py BEFORE AFTER [KIND ...]: two copies of armorer/, without and with the
draft. For each piece that AFTER adds, one fault or more:

- words (README.md, CHANGELOG.md, a description): a clause left out; where a test sees
  that, each of its new words left out alone too;
- data (a token file, the resolver document): a number one step up and one down, a text
  or a name with a letter more;
- code: a comparison turned to each near one, "and" to "or", a number one step up and one
  down, a text with a letter more, a statement left out;
- tests: the same but the texts, which name a case or a fault.

Words run against the tests that read words; then every clause no test saw goes out at
once, before all the tests. A Go fault that does not build is counted apart.
"""

import difflib
import os
import re
import shutil
import subprocess
import sys
import tempfile
from collections import Counter
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

BEFORE, AFTER = Path(sys.argv[1]), Path(sys.argv[2])
KINDS = sys.argv[3:] or ["words", "data", "code", "tests"]
COPIED = (
    "cmd",
    "internal",
    "scripts",
    "tokens",
    "go.mod",
    "go.sum",
    "CHANGELOG.md",
    "README.md",
)
PACKAGES = ("cmd/generate", "tokens")
READ_WORDS = "Readme|Readers|Changelog|Describ|Release|Name|Told|Word"
NEAR = {
    "==": ["!="],
    "!=": ["=="],
    "<": ["<=", ">"],
    ">": [">=", "<"],
    "<=": ["<", ">="],
    ">=": [">", "<="],
    "&&": ["||"],
    "||": ["&&"],
}
GO = re.compile(
    r'(?P<text>"(?:[^"\\]|\\.)*"|`[^`]*`)|(?P<sign>==|!=|<=|>=|&&|\|\||(?<= )[<>](?= ))'
    r"|(?P<number>(?<![\w.])\d+(?:\.\d+)?(?![\w.]))"
)
STATEMENT = re.compile(r"\t+(return\b.*|[\w., \[\]]+ :?= .*|[\w.]+\(.*\))\n")


def files():
    for path in sorted(AFTER.rglob("*")):
        name = path.relative_to(AFTER).as_posix()
        if (
            path.is_file()
            and name.split("/")[0] in COPIED
            and not re.search(r"generated/|\.license$", name)
        ):
            old = BEFORE / name
            before, after = (
                old.read_text() if old.exists() else "",
                path.read_text(),
            )
            if before != after:
                yield name, before, after


def added(before, after, pattern):
    """Give each piece of AFTER that BEFORE does not hold there."""
    pieces = list(re.finditer(pattern, after))
    match = difflib.SequenceMatcher(
        None,
        re.findall(pattern, before),
        [p[0] for p in pieces],
        autojunk=False,
    )
    for kind, _, _, start, end in match.get_opcodes():
        if kind in ("insert", "replace"):
            yield from pieces[start:end]


def steps(number):
    step = 0.1 if "." in number else 1
    return [f"{float(number) + by:g}" for by in (step, -step)]


def longer(text):
    return text[:-1] + "x" + text[-1]


def without(text, words):
    for start, end in sorted(words, reverse=True):
        text = text[:start] + text[end:]
    return text


def clauses(name, before, after):
    """Give the new words of each clause: of a page, or of each description of a JSON file."""
    if name.endswith(".md"):
        new = [(w.start(), w.end()) for w in added(before, after, r"\S+")]
    else:
        new = [
            (
                line.start() + told.start(1) + w.start(),
                line.start() + told.start(1) + w.end(),
            )
            for line in added(before, after, r"[^\n]*\n")
            for told in re.finditer(r'escription": "([^"]*)"', line[0])
            for w in re.finditer(r"\S+", told[1])
        ]
    edges = [
        0,
        *(m.end() for m in re.finditer(r"[.:;,\"]\s+", after)),
        len(after),
    ]
    for start, end in zip(edges, edges[1:], strict=False):
        if words := [w for w in new if start <= w[0] < end]:
            yield words


def of_data(before, after):
    for line in added(before, after, r"[^\n]*\n"):
        for piece in re.finditer(r'"(?:[^"\\]|\\.)*"|-?\d+(?:\.\d+)?', line[0]):
            if 'escription": ' in line[0] and piece.start() > line[0].index(
                ":"
            ):
                continue
            for near in (
                [longer(piece[0])] if piece[0][0] == '"' else steps(piece[0])
            ):
                yield (
                    line.start() + piece.start(),
                    line.start() + piece.end(),
                    near,
                )


def of_go(before, after, *, texts):
    for line in added(before, after, r"[^\n]*\n"):
        for piece in GO.finditer(line[0]):
            if piece.lastgroup == "text" and not texts:
                continue
            for near in {
                "text": lambda p: [longer(p)],
                "sign": NEAR.get,
                "number": steps,
            }[piece.lastgroup](piece[0]):
                yield (
                    line.start() + piece.start(),
                    line.start() + piece.end(),
                    near,
                )
        if STATEMENT.fullmatch(line[0]):
            yield line.start(), line.end(), "\n"


def fails(edits, packages=PACKAGES, only=""):
    """Say if a test fails with EDITS, a text for each file, or None if Go does not build."""
    with tempfile.TemporaryDirectory() as folder:
        root = Path(folder)
        for each in COPIED:
            (shutil.copytree if (AFTER / each).is_dir() else shutil.copy)(
                AFTER / each, root / each
            )
        for name, text in edits.items():
            (root / name).write_text(text)
        built = not any(name.endswith(".go") for name in edits)
        for package in packages:
            command = (
                [f"{BUILT}/{package.replace('/', '-')}", f"-test.run={only}"]
                if built
                else ["go", "test", "."]
            )
            done = subprocess.run(
                command,
                cwd=root / package,
                capture_output=True,
                text=True,
                check=False,
            )
            if (
                "[build failed]" in done.stdout
                or "[setup failed]" in done.stdout
            ):
                return None
            if done.returncode:
                return True
    return False


def report(kind, name, text, start, what, seen):
    COUNT[
        kind, {True: "seen", False: "not seen", None: "does not build"}[seen]
    ] += 1
    if seen is False:
        print(
            f"{kind}: {name}:{text.count(chr(10), 0, start) + 1}: {what}",
            flush=True,
        )


def words(pool):
    todo = [
        (name, after, clause)
        for name, before, after in FILES
        if not name.endswith(".go")
        for clause in clauses(name, before, after)
    ]
    seen = list(
        pool.map(
            lambda one: fails(
                {one[0]: without(one[1], one[2])}, ("tokens",), READ_WORDS
            ),
            todo,
        )
    )
    single, cut = [], {}
    for (name, after, clause), found in zip(todo, seen, strict=True):
        what = " ".join(after[a:b] for a, b in clause)
        report("a clause", name, after, clause[0][0], what, found)
        if found:
            single += [(name, after, word) for word in clause]
        else:
            cut.setdefault(name, (after, []))[1].extend(clause)
    found = pool.map(
        lambda one: fails(
            {one[0]: without(one[1], [one[2]])}, ("tokens",), READ_WORDS
        ),
        single,
    )
    for (name, after, word), one in zip(single, found, strict=True):
        report("a word", name, after, word[0], after[slice(*word)], one)
    together = fails(
        {name: without(after, gone) for name, (after, gone) in cut.items()}
    )
    print(
        "every clause not seen, out at once, before all the tests:",
        "seen" if together else "not seen",
    )


def values(pool):
    todo = []
    for name, before, after in FILES:
        kind = (
            "tests"
            if name.endswith("_test.go")
            else "code"
            if name.endswith(".go")
            else "data"
        )
        if kind in KINDS and not name.endswith(".md"):
            found = (
                of_data(before, after)
                if kind == "data"
                else of_go(before, after, texts=kind == "code")
            )
            todo += [(kind, name, after, *one) for one in found]

    def run(one):
        kind, name, after, start, end, near = one
        packages = (str(Path(name).parent),) if kind == "tests" else PACKAGES
        return fails({name: after[:start] + near + after[end:]}, packages)

    for (kind, name, after, start, end, near), seen in zip(
        todo, pool.map(run, todo), strict=False
    ):
        report(
            kind,
            name,
            after,
            start,
            f"{after[start:end].strip()[:90]} -> {near.strip()[:90] or 'left out'}",
            seen,
        )


FILES, COUNT = list(files()), Counter()
with (
    tempfile.TemporaryDirectory() as BUILT,
    ThreadPoolExecutor(int(os.environ.get("AT_ONCE", "4"))) as at_once,
):
    for each_package in PACKAGES:
        command = [
            "go",
            "test",
            "-c",
            "-o",
            f"{BUILT}/{each_package.replace('/', '-')}",
            f"./{each_package}",
        ]
        subprocess.run(command, cwd=AFTER, check=True)
    if fails({}) is not False:
        sys.exit("the draft itself fails a test")
    if "words" in KINDS:
        words(at_once)
    values(at_once)
for (kind, result), many in sorted(COUNT.items()):
    print(f"= {kind}, {result}: {many}")
