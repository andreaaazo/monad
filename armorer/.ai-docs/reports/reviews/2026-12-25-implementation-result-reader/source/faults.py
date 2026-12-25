# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change each value, condition and message of the reader alone, and say which tests see it.

faults.py <armorer> <an empty folder> <go> [<a file of names>]

The list is made from the code itself. Nothing is written in <armorer>: each fault is compiled
in a copy. With a file of names, it tries those alone.
"""

import concurrent.futures
import os
import pathlib
import queue
import re
import shutil
import subprocess
import sys

WORKERS = 3
QUICK = "TestReader|TestRefusal"
TOKEN = re.compile(
    r"//[^\n]*|`[^`]*`|\"(?:\\.|[^\"\\\n])*\"|'(?:\\.|[^'\\\n])*'|[A-Za-z_]\w*(?:\.\w+)*"
    r"|\d+(?:\.\d+)?(?:e-?\d+)?|&&|\|\||[=!<>]=|:=|\S"
)
NEAR = {
    "==": ["!="],
    "!=": ["=="],
    "&&": ["||"],
    "||": ["&&"],
    "<": ["<=", ">"],
    ">": [">=", "<"],
    "<=": ["<"],
    ">=": [">"],
    "!": [""],
    "true": ["false"],
    "false": ["true"],
    "claimed": ["compared"],
    "compared": ["claimed"],
    "less": ["more"],
    "more": ["less"],
    "mean": ["median"],
    "median": ["mean"],
    "comparing": ["outside"],
    "inWord": ['"\\\\w-"'],
    "spaces": ['""'],
    "unseen": ['""'],
    "counting": ['""'],
}


def faults_of(source):
    """Give each fault as its line, its words and the source that holds it."""
    tokens = [m for m in TOKEN.finditer(source) if not m[0].startswith("//")]
    start = source.index("\n)\n") if "import (" in source else 0

    def fault(first, last, text, words):
        line = source.count("\n", 0, first) + 1
        return line, words, source[:first] + text + source[last:]

    for index, token in enumerate(tokens):
        first, last, word = token.start(), token.end(), token[0]
        if first < start:
            continue
        if word[0] in '"`' and "json:" not in word and len(word) > 2:
            yield fault(
                first, last, word[:-1] + "zz" + word[-1], f"{word[:60]} with zz"
            )
            yield from in_pattern(source, first, word, fault)
        elif word[0] == "'":
            yield fault(first, last, "'z'", f"{word} is 'z'")
        elif re.match(r"\d", word):
            size = float(word)
            for near in (
                [size + 1, size - 1]
                if size < 100 and size >= 1 or size == 0
                else [size * 10, size / 10]
            ):
                yield fault(first, last, f"{near:g}", f"{word} is {near:g}")
        elif word in NEAR:
            for near in NEAR[word]:
                yield fault(
                    first, last, near, f"{word} is {near or 'left out'}"
                )
        elif word in ("if", "case"):
            end = source.index("\n", first)
            if word == "if":
                inner = source[last:end]
                cut = inner.rfind(";") + 1
                condition = inner[cut:].rstrip().removesuffix("{").strip()
                for value in ("false", "true"):
                    used = (
                        f" {value} && ({condition}) {{"
                        if value == "false"
                        else f" true || ({condition}) {{"
                    )
                    yield fault(
                        last + cut, end, used, f"if {condition[:60]}: {value}"
                    )
            else:
                stop = source.index(":\n", first)
                condition = source[last:stop].strip()
                yield fault(
                    last,
                    stop,
                    f" false && ({condition})",
                    f"case {condition[:60]}: false",
                )
        elif (
            word.startswith(("member", "Err", "field"))
            and tokens[index - 1][0] in "{,("
        ):
            after = tokens[index + 1][0]
            if (
                after == ","
                and tokens[index - 1][0] in "{,"
                and "refuse("
                not in source[source.rfind("\n", 0, first) : first]
            ):
                yield fault(
                    first,
                    source.index(",", last) + 1,
                    "",
                    f"{word} left out of a list",
                )
            if word.startswith(("member", "Err")):
                other = {"m": "memberMeasure", "E": "ErrRead"}[word[0]]
                other = (
                    other
                    if other != word
                    else {"m": "memberUnit", "E": "ErrNames"}[word[0]]
                )
                yield fault(first, last, other, f"{word} is {other}")
        elif word.endswith(
            (
                ".checkUnit",
                ".checkChoices",
                ".checkWords",
                ".checkThings",
                ".Rule.check",
            )
        ):
            if source[last : last + 2] in (", ", ",\n"):
                yield fault(first, last + 1, "", f"{word} is not run")
            elif source[last : last + 3] == "(),":
                yield fault(first, last + 3, "", f"{word} is not run")
        elif (
            word in ("refuseEmpty", "refuseMembers")
            and tokens[index - 1][0] in "{,"
        ):
            yield fault(
                first, last + (source[last] == ","), "", f"{word} is not run"
            )
        elif word in (
            "strings.ToLower",
            "strings.Fields",
            "strings.TrimPrefix",
        ):
            if word == "strings.ToLower":
                yield fault(first, last, "", f"{word} is not called")


def in_pattern(source, first, word, fault):
    """Give each word and each row of characters of a pattern, taken out."""
    if word.count("|") > 1:
        for part in re.finditer(
            r"(?<=\|)[\w ?()|]*?\w[\w ?]*(?=\|)|(?<=`)\w+(?=\|)|(?<=\|)\w+(?=`)",
            word,
        ):
            at = first + part.start()
            yield fault(
                at, at + len(part[0]), "zzz", f"{part[0]} out of {word[:24]}"
            )
    if re.search(r"\\[uU]\w{4}", word):
        for part in re.finditer(
            r"\\(?:U\w{8}|u\w{4})(?:-\\(?:U\w{8}|u\w{4}))?|(?<=\")\s", word
        ):
            at = first + part.start()
            yield fault(at, at + len(part[0]), "", f"{part[0]!r} out")


def main():
    root, trial, go = (
        pathlib.Path(sys.argv[1]).resolve(),
        pathlib.Path(sys.argv[2]).resolve(),
        sys.argv[3],
    )
    names = sorted(p.name for p in (root / "internal/result").glob("*.go"))
    alone = (
        pathlib.Path(sys.argv[4]).read_text().splitlines()
        if sys.argv[4:]
        else []
    )
    copies = queue.Queue()
    for worker in range(WORKERS):
        copy = trial / str(worker)
        copy.mkdir()
        for name in ("go.mod", "go.sum", "README.md", "CHANGELOG.md"):
            shutil.copy(root / name, copy)
        for name in ("internal/result", "results"):
            shutil.copytree(root / name, copy / name)
        copies.put(copy)
    environment = dict(os.environ, GOMAXPROCS="2")

    def tried(one):
        name, (line, words, source) = one
        copy = copies.get()
        path = copy / "internal/result" / name
        right = path.read_text()
        try:
            path.write_text(source)
            for some in (QUICK, "."):
                run = subprocess.run(
                    [
                        go,
                        "test",
                        "-p=2",
                        "-vet=off",
                        "-count=1",
                        "-failfast",
                        "-timeout=30s",
                        "-run",
                        some,
                        "./results",
                    ],
                    cwd=copy,
                    env=environment,
                    capture_output=True,
                    text=True,
                    timeout=120,
                    check=False,
                )
                if run.returncode:
                    break
        finally:
            path.write_text(right)
            copies.put(copy)
        said = run.stdout + run.stderr
        if "build failed" in said:
            return f"{name}:{line}: {words}: does not build"
        failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.M)))
        crashed = (
            ["never ends"]
            if "test timed out" in said
            else ["panics"]
            if "panic:" in said
            else []
        )
        return f"{name}:{line}: {words}: {', '.join(failed + crashed) or ('MISSED' if run.returncode == 0 else 'fails')}"

    every = [
        (name, one)
        for name in names
        for one in faults_of((root / "internal/result" / name).read_text())
    ]
    if alone:
        every = [
            one
            for one in every
            if f"{one[0]}:{one[1][0]}: {one[1][1]}" in alone
        ]
    with concurrent.futures.ThreadPoolExecutor(WORKERS) as pool:
        for line in pool.map(tried, every):
            print(line, flush=True)


main()
