# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change alone each thing that a change adds to the contract of a result, and name what sees it.

faults.py <armorer> <an empty folder> <go> <a commit> [<a file of names>]

The list is made from the difference between the commit and <armorer>, in the schema and in the
reader: each line, value, condition and message, each way out of a pattern, each range of its
letters. Nothing is written in <armorer>. Each run of the tests has a ceiling of memory and of
time, so that a fault that never ends stops alone. With a file of names, it tries those alone.
"""

import concurrent.futures
import copy
import json
import os
import pathlib
import queue
import re
import shutil
import subprocess
import sys

WORKERS = 2
NAMED = 5
STEP = 8
CASES = (
    "TestReader|TestRefusal|TestContract|TestSchemaRefusesWhat|TestSchemaTakes"
)
SLOW = "TestEachTextRefusesTheWordsThatTheDataSays"
STAGES = (
    ("-test.run", CASES),
    ("-test.skip", f"{CASES}|{SLOW}"),
    ("-test.run", SLOW),
)
CEILING = (
    "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 "
    "timeout 120 nice"
).split()
SCHEMA = "results/result.schema.json"
READER = "internal/result"
NAMES = {"properties", "definitions", "patternProperties"}
NEIGHBOUR = {
    "claims": "judges",
    "judges": "claims",
    "lasting": "speeds",
    "speeds": "lasting",
    "time": "rate",
    "rate": "time",
    "shares": "speeds",
}
TOKEN = re.compile(
    r"//[^\n]*|`[^`]*`|\"(?:\\.|[^\"\\\n])*\"|[A-Za-z_]\w*|\d+|&&|\|\||[=!<>]=|:=|\S"
)
NEAR = {
    "==": "!=",
    "!=": "==",
    "&&": "||",
    "||": "&&",
    ">": ">=",
    "claimed": "compared",
    "compared": "claimed",
    "less": "more",
    "more": "less",
    "times": "rates",
    "rates": "times",
    "ofTime": "ofSpeed",
    "ofSpeed": "ofTime",
    "outside": "comparing",
    "extreme": "counting",
    "wordAlone": "wordThenUnit",
    "wordThenUnit": "wordAlone",
    "inWord": '"\\\\w-"',
    "edge": '"(^| )((?i)"',
    "edgeEnd": '")( |$)"',
}


def ways_out(pattern: str) -> list:
    """Give a pattern without each of its choices, and with each optional part always there."""
    opened, choices, less = [[0]], [], []
    place, in_set = 0, False
    while place < len(pattern):
        sign = pattern[place]
        if sign == "\\":
            place += 2
            continue
        if in_set:
            in_set = sign != "]"
        elif sign == "[":
            in_set = True
        elif sign == "(":
            opened.append([place + 1])
        elif sign == "|":
            opened[-1].append(place + 1)
        elif sign == ")" and len(opened) > 1:
            choices.append((opened.pop(), place))
        elif sign == "?" and pattern[place - 1] != "(":
            less.append(("always there", place, place + 1))
        place += 1
    choices.append((opened[0], len(pattern)))
    for starts, end in choices:
        if len(starts) == 1:
            continue
        for start, after in zip(starts, [*starts[1:], None]):
            last = end if after is None else after - 1
            cut = (start - 1, last) if after is None else (start, after)
            less.append(("out", *cut))
    return [
        (f"{plain(pattern[start:end])} {what}", pattern[:start] + pattern[end:])
        for what, start, end in less
    ]


def plain(piece: str) -> str:
    """Write a piece of a pattern for a person."""
    return ascii(re.sub(r"\[([A-Z])([a-z])\]", r"\2", piece))[:70]


def pieces(pattern: str) -> list:
    """Give a pattern with one piece less: a choice, a letter of a set, an end."""
    less = ways_out(pattern)
    for place, group in enumerate(
        re.finditer(r"\[\^((?:\\.|[^\]\\])*)\]", pattern), 1
    ):
        for one in re.finditer(r"\\.|.-[^\]]|.", group[1], re.DOTALL):
            start = group.start(1) + one.start()
            without = pattern[:start] + pattern[start + len(one[0]) :]
            less.append((f"{ascii(one[0])} of set {place}", without))
    if pattern.startswith("^"):
        less.append(("no start", pattern[1:]))
    if pattern.endswith("$"):
        less.append(("no end", pattern[:-1]))
    return less


def spots(node: object, path: tuple = (), *, names: bool = False) -> list:
    """Give each place of the schema, with whether it is a list of names."""
    found = [(path, node, names)]
    if isinstance(node, dict):
        for key, inner in node.items():
            found += spots(
                inner, (*path, key), names=not names and key in NAMES
            )
    elif isinstance(node, list):
        for place, inner in enumerate(node):
            found += spots(inner, (*path, place))
    return found


def laid(schema: dict, path: tuple, value: object) -> str:
    """Give the schema with one place changed, or taken out."""
    whole = copy.deepcopy(schema)
    node = whole
    for key in path[:-1]:
        node = node[key]
    if value is None:
        del node[path[-1]]
    else:
        node[path[-1]] = value
    return json.dumps(whole)


def near(path: tuple, value: object) -> list:
    """Give the near values of one value of the schema, each with its words."""
    last = path[-1]
    if isinstance(value, bool):
        return [(str(not value).lower(), not value)]
    if last == "pattern":
        return pieces(value)
    if last == "$ref" and value.split("/")[-1] in NEIGHBOUR:
        beside = NEIGHBOUR[value.split("/")[-1]]
        return [(f"is {beside}", "#/definitions/" + beside)]
    if last == "description":
        return [("other words", "zz")]
    if last == "enum":
        return [("one more value", [*value, "zzz"])]
    if last == "const" or "enum" in path:
        return [("zz", "zz")]
    if last == "properties" and len(path) > 1:
        more = {"description": "zz", "type": "string"}
        return [("one more member", {**value, "zzz": more})]
    return []


def of_schema(old: dict, new: dict) -> list:
    """Give each fault of what the schema gained: its file, its name and its source."""
    before = {path: json.dumps(value) for path, value, _ in spots(old)}
    found = []
    for path, value, names in spots(new):
        if not path or before.get(path) == json.dumps(value):
            continue
        name = "/".join(str(key).replace("$", "") for key in path)
        if path not in before:
            found.append((SCHEMA, f"{name}: taken out", laid(new, path, None)))
        found += [
            (SCHEMA, f"{name}: {words}", laid(new, path, one))
            for words, one in ([] if names else near(path, value))
        ]
    return found


def of_reader(name: str, source: str, added: set) -> list:
    """Give each fault of the lines that one file of the reader gained."""
    found, lines = [], source.splitlines(keepends=True)
    start = source.index("\n)\n")

    def fault(first: int, last: int, text: str, words: str) -> None:
        line = source.count("\n", 0, first) + 1
        if line in added and first > start:
            found.append(
                (
                    name,
                    f"{name}:{line}: {words}",
                    source[:first] + text + source[last:],
                )
            )

    place = 0
    for line in lines:
        code = line.strip()
        if code.strip("{}(), ") and code[-1] != "{" and code[:2] != "//":
            fault(place, place + len(line), "", f"without {line.strip()[:60]}")
        place += len(line)

    for token in TOKEN.finditer(source):
        first, last, word = token.start(), token.end(), token[0]
        if word[0] in '"`' and "json:" not in word and len(word) > len('""'):
            fault(
                first, last, f"{word[:-1]}zz{word[-1]}", f"{word[:60]} with zz"
            )
            for words, less in ways_out(word[1:-1]) if "|" in word else []:
                fault(
                    first,
                    last,
                    word[0] + less + word[0],
                    f"{words} of {word[:20]}",
                )
            for one in re.finditer(
                r"\\(?:U\w{8}|u\w{4})(?:-\\(?:U\w{8}|u\w{4}))?|\\\\w|-(?=\"$)",
                word,
            ):
                fault(
                    first + one.start(), first + one.end(), "", f"{one[0]} out"
                )
        elif word.isdigit():
            for close in (int(word) + 1, int(word) - 1):
                fault(first, last, str(close), f"{word} is {close}")
        elif word in NEAR:
            fault(first, last, NEAR[word], f"{word} is {NEAR[word]}")
        elif word == "!":
            fault(first, last, "", "! left out")
        elif word == "if" and "{" in source[last : source.index("\n", last)]:
            end = source.index("\n", last)
            cut = (
                last + source[last:end].rfind(";") + 1
                if ";" in source[last:end]
                else last
            )
            condition = source[cut:end].rstrip().removesuffix("{").strip()
            for value, joined in (("false", "&&"), ("true", "||")):
                text = f" {value} {joined} ({condition}) {{"
                fault(cut, end, text, f"if {condition[:60]}: {value}")
        elif word == "case":
            stop = source.index(":\n", last)
            condition = source[last:stop].strip()
            if re.search(r"[=(!]", condition):
                fault(
                    last,
                    stop,
                    f" false && ({condition})",
                    f"case {condition[:60]}: false",
                )
        elif re.fullmatch(r"Err[A-Z]\w+", word) and source[last] == ",":
            other = "ErrKind" if word == "ErrRead" else "ErrRead"
            fault(first, last, other, f"{word} is {other}")
    return found


def added_lines(armorer: pathlib.Path, commit: str, name: str) -> set:
    """Give the number of each line of a file that the commit does not hold."""
    said = subprocess.run(
        ["git", "diff", "--unified=0", commit, "--", name],
        cwd=armorer,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    found = set()
    for start, size in re.findall(r"^@@ \S+ \+(\d+)(?:,(\d+))? @@", said, re.M):
        found |= set(range(int(start), int(start) + int(size or 1)))
    return found


def under_ceiling(
    command: list, folder: pathlib.Path
) -> subprocess.CompletedProcess:
    """Run one command with its ceiling of memory and of time."""
    return subprocess.run(
        [*CEILING, *command],
        cwd=folder,
        env=dict(os.environ, GOMAXPROCS="3", GOGC="400"),
        capture_output=True,
        text=True,
        check=False,
    )


def tried(fault: tuple, copies: queue.Queue, go: str) -> str:
    """Run the tests on one fault, the quickest first, and name those that see it.

    The tests read the schema as they run, so only a fault of the reader is compiled.
    """
    name, words, source = fault
    folder = copies.get()
    path = folder / name
    right = path.read_text()
    tests = "../as-it-is.test"
    try:
        path.write_text(source)
        if name != SCHEMA:
            tests = "../broken.test"
            built = under_ceiling(
                [go, "test", "-c", "-o", "broken.test", "./results"], folder
            )
            if built.returncode:
                return f"{words}: does not build"
        for stage in STAGES:
            run = under_ceiling(
                [tests, "-test.timeout=60s", *stage], folder / "results"
            )
            if run.returncode:
                break
    finally:
        path.write_text(right)
        copies.put(folder)
    said = run.stdout + run.stderr
    seen = sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.M)))
    for sign, meaning in (
        ("test timed out", "never ends"),
        ("panic: runtime error", "panics"),
        ("error parsing regexp", "no pattern"),
    ):
        seen += [meaning] if sign in said else []
    if run.returncode in (124, 137):
        seen.append("stopped at the ceiling")
    return f"{words}: {', '.join(seen) or ('fails' if run.returncode else 'MISSED')}"


def main() -> None:
    """Try each fault, after the code as it is."""
    armorer, trial = (pathlib.Path(one).resolve() for one in sys.argv[1:3])
    go, commit = sys.argv[3:NAMED]
    copies = queue.Queue()
    for worker in range(WORKERS):
        folder = trial / str(worker)
        folder.mkdir()
        for name in ("go.mod", "go.sum", "README.md", "CHANGELOG.md"):
            shutil.copy(armorer / name, folder)
        for name in (READER, "results"):
            shutil.copytree(armorer / name, folder / name)
        subprocess.run(
            [go, "test", "-c", "-o", "as-it-is.test", "./results"],
            cwd=folder,
            check=True,
        )
        copies.put(folder)
    old = subprocess.run(
        ["git", "show", f"{commit}:./{SCHEMA}"],
        cwd=armorer,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    new = (armorer / SCHEMA).read_text()
    if not tried((SCHEMA, "no fault", new), copies, go).endswith("MISSED"):
        sys.exit("The tests fail with no fault: nothing here would prove one.")
    every = of_schema(json.loads(old), json.loads(new))
    for path in sorted((armorer / READER).glob("*.go")):
        name = f"{READER}/{path.name}"
        every += of_reader(
            name, path.read_text(), added_lines(armorer, commit, name)
        )
    if len(sys.argv) > NAMED:
        names = pathlib.Path(sys.argv[NAMED]).read_text().splitlines()
        every = [one for one in every if one[1] in names]
    with concurrent.futures.ThreadPoolExecutor(WORKERS) as pool:
        for said in pool.map(lambda one: tried(one, copies, go), every):
            print(said, flush=True)


if __name__ == "__main__":
    main()
