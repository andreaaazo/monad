# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <an empty folder> <results> <base commit> [seconds]

Lists the faults from what changed since the base commit, seeds each alone in a copy, and writes
the tests that fail, one line for each fault: tab, file, what, tests. A fault already in the
results is not run again, so a run cut by its limit of seconds goes on where it was.

A fault in the code meets the tests of its two packages. One in another file meets the tests of
tokens/ that read that file, found by taking the file away and seeing which fail; the slow ones run
last. The tests of the browser are left out: they read none of these files but README.md, and of it
the blocks of CSS alone, which this change does not touch.
"""

import concurrent.futures
import copy
import json
import pathlib
import re
import shutil
import subprocess
import sys
import time

SOURCE, SCRATCH, RESULTS = (pathlib.Path(a).resolve() for a in sys.argv[1:4])
BASE, LIMIT = sys.argv[4], float(sys.argv[5]) if len(sys.argv) > 5 else 100
VIEWS, TOKENS = (
    "tokens/armorer.views.schema.json",
    "tokens/extensions.schema.json",
)
CODE = ("internal/views/views.go", "cmd/generate/main.go")
WORDS = ("README.md", "CHANGELOG.md")
SLOW = "WhereATitleIsLarger|NeverTallerThan|ChangelogNamesTheRoles"


def added_lines(name):
    """The numbers of the lines that the change wrote."""
    diff = subprocess.run(
        ["git", "diff", "-U0", BASE, "--", name],
        cwd=SOURCE,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    for hunk in re.finditer(
        r"^@@ -\S+ \+(\d+)(?:,(\d+))? @@", diff, re.MULTILINE
    ):
        start, count = int(hunk[1]), int(hunk[2] or 1)
        yield from range(start, start + count)


def near(text):
    """A wider and a narrower value in the place of a literal."""
    if re.fullmatch(r"-?\d+", text):
        return [str(int(text) + 1), str(int(text) - 1)]
    if text.startswith('`json:"'):
        return [re.sub(r'"(\w+)', r'"\1x', text), text.replace(",omitzero", "")]
    body = text[1:-1]
    return (
        [f"{text[0]}{body}x{text[-1]}", f"{text[0]}{body[:-1]}{text[-1]}"]
        if body
        else ['"x"']
    )


def faults_of_code(name, text):
    lines = text.splitlines(keepends=True)
    for number in added_lines(name):
        line = lines[number - 1]
        bare = line.strip()
        if not bare or bare.startswith("//") or bare in ("}", ")", "{", "},"):
            continue

        def with_line(new, number=number):
            return "".join(lines[: number - 1]) + new + "".join(lines[number:])

        if not bare.endswith(("{", "(", ",")) and not bare.startswith("}"):
            yield f"{number}: without `{bare}`", with_line("")
        elif bare.endswith(",") and not bare.startswith("}"):
            yield f"{number}: without `{bare}`", with_line("")
        for found in re.finditer(
            r'"(?:[^"\\]|\\.)*"|`[^`]*`|(?<![\w.])\d+(?![\w.])', line
        ):
            for new in near(found[0]):
                yield (
                    f"{number}: `{bare}`: {found[0]} -> {new}",
                    with_line(
                        line[: found.start()] + new + line[found.end() :]
                    ),
                )
        for old, new in (
            (" == ", " != "),
            (" != ", " == "),
            (" && ", " || "),
            (" > ", " >= "),
            (" > ", " < "),
            ("!strings", "strings"),
            ("true", "false"),
            ("!held", "held"),
            ("!isColor", "isColor"),
            ("isStyle &&", "!isStyle &&"),
        ):
            for found in re.finditer(re.escape(old), line):
                yield (
                    f"{number}: `{bare}`: {old.strip()} -> {new.strip()}",
                    with_line(
                        line[: found.start()] + new + line[found.end() :]
                    ),
                )
        condition = re.fullmatch(r"(\s*if (?:.*; )?)(.+)( \{\n)", line)
        if condition:
            for always, joined in (("true", "|| true"), ("false", "&& false")):
                yield (
                    f"{number}: `{bare}`: always {always}",
                    with_line(
                        f"{condition[1]}({condition[2]}) {joined}{condition[3]}"
                    ),
                )


def places(node, path=()):
    """Each member of a schema, by its path."""
    if isinstance(node, dict):
        for key, value in node.items():
            yield (*path, key), value
            yield from places(value, (*path, key))
    elif isinstance(node, list):
        for index, value in enumerate(node):
            yield (*path, index), value
            yield from places(value, (*path, index))


def at(root, path):
    for step in path:
        root = root[step]
    return root


def faults_of_schema(name, text):
    schema = json.loads(text)
    old = json.loads(
        subprocess.run(
            ["git", "show", f"{BASE}:./{name}"],
            cwd=SOURCE,
            capture_output=True,
            text=True,
            check=True,
        ).stdout
    )

    def is_changed(path):
        try:
            return at(old, path) != at(schema, path)
        except KeyError, IndexError, TypeError:
            return True

    def edited(path, change):
        whole = copy.deepcopy(schema)
        change(at(whole, path[:-1]), path[-1])
        return json.dumps(whole, indent=2, ensure_ascii=False) + "\n"

    def put(new):
        def change(parent, key):
            parent[key] = new

        return change

    def rename(new):
        def change(parent, key):
            parent[new] = parent.pop(key)

        return change

    for path, value in places(schema):
        if not is_changed(path):
            continue
        shown = "/".join(map(str, path))
        yield (
            f"without {shown}",
            edited(path, lambda parent, key: parent.pop(key)),
        )
        if path[-1] == "description" and isinstance(value, str):
            for found in re.finditer(
                r"\d[\d.]*\d|\d|\b(?:rem|px|tnum|pnum|opsz|wght|liga|calt|ascent|descent|"
                r"tabular|proportional|none|cap alphabetic|balance|never|half|not)\b",
                value,
            ):
                for new in (
                    near(found[0]) if found[0].isdigit() else [found[0] + "x"]
                ):
                    yield (
                        f"{shown}: ...{value[max(0, found.start() - 20) : found.end()]} -> {new}",
                        edited(
                            path,
                            put(
                                value[: found.start()]
                                + new
                                + value[found.end() :]
                            ),
                        ),
                    )
        elif path[-1] == "$ref":
            other = (
                "color" if "length" in value or "style" in value else "style"
            )
            yield (
                f"{shown}: -> {other}",
                edited(path, put(f"#/definitions/{other}")),
            )
        elif path[-1] == "pattern" or path[-2:-1] == ("patternProperties",):
            pattern = value if path[-1] == "pattern" else path[-1]
            for new in (
                pattern[1:],
                pattern[:-1],
                pattern.replace("a-z0-9", "a-z"),
                pattern.replace("a-z0-9", "a-zA-Z0-9"),
                pattern.replace("a-z0-9", "a-z0-9-"),
                pattern.replace(")+$", ")$"),
                pattern.replace(")+$", ")*$"),
                pattern.replace(r"(\.", r"s?(\."),
                pattern.replace("]+)", "]*)"),
                pattern.replace(r"\.", "."),
            ):
                yield (
                    f"{shown}: {pattern} -> {new}",
                    edited(
                        path, put(new) if path[-1] == "pattern" else rename(new)
                    ),
                )
        elif isinstance(value, bool):
            yield f"{shown}: -> {not value}", edited(path, put(not value))
        elif isinstance(value, (int, float)):
            for new in (value + 1, value - 1, value + 0.05, value - 0.05):
                yield f"{shown}: {value} -> {new}", edited(path, put(new))
        elif isinstance(value, str):
            yield (
                f"{shown}: {value} -> {value}x",
                edited(path, put(value + "x")),
            )
            if path[-1] == "type":
                for new in ("object", "array", "string", "number", "integer"):
                    if new != value:
                        yield (
                            f"{shown}: {value} -> {new}",
                            edited(path, put(new)),
                        )
        elif path[-1] in ("enum", "required", "items") and isinstance(
            value, list
        ):
            yield (
                f"{shown}: one more",
                edited(
                    path,
                    put(
                        [
                            *value,
                            copy.deepcopy(value[-1])
                            if path[-1] == "items"
                            else "x",
                        ]
                    ),
                ),
            )


def faults_of_words(name, text):
    lines = text.splitlines(keepends=True)
    for number in added_lines(name):
        line = lines[number - 1]
        for found in re.finditer(
            r"`[^`]+`|\]\([^)]+\)|(?<![\w.`#-])\d[\d.]*(?![\w-])", line
        ):
            news = (
                near(found[0])
                if found[0].isdigit()
                else [found[0][:-1] + "x" + found[0][-1], ""]
            )
            for new in news:
                yield (
                    f"{number}: ...{line[max(0, found.start() - 30) : found.end()].strip()} -> {new or 'nothing'}",
                    "".join(lines[: number - 1])
                    + line[: found.start()]
                    + new
                    + line[found.end() :]
                    + "".join(lines[number:]),
                )
        if line.startswith("| "):
            yield (
                f"{number}: without the row {line[:24]}",
                "".join(lines[: number - 1] + lines[number:]),
            )


def faults():
    for name, make in (
        *((name, faults_of_code) for name in CODE),
        *((name, faults_of_schema) for name in (VIEWS, TOKENS)),
        *((name, faults_of_words) for name in WORDS),
    ):
        text = (SOURCE / name).read_text()
        for what, new in make(name, text):
            if new != text:
                yield name, " ".join(what.split()), new


def failed(output):
    return sorted(
        set(re.findall(r"^\s*--- FAIL: (Test\w+)", output, re.MULTILINE))
    )


def run(command, folder):
    done = subprocess.run(
        command, cwd=folder, capture_output=True, text=True, timeout=60
    )
    return done.returncode, done.stdout + done.stderr


def run_tokens(copied, wanted, skipped):
    return run(
        [
            "./tokens.test",
            "-test.count=1",
            "-test.timeout=60s",
            f"-test.run={wanted}",
            f"-test.skip={skipped}",
        ],
        copied / "tokens",
    )


def readers(copied, name):
    """The tests of tokens/ that fail when the file is not there."""
    (copied / name).rename(copied / "away")
    try:
        return failed(run_tokens(copied, ".", "Browser")[1])
    finally:
        (copied / "away").rename(copied / name)


def judge(copied, name, new, reading):
    file = copied / name
    before = file.read_text()
    file.write_text(new)
    try:
        if name in CODE:
            code, output = run(
                [
                    "go",
                    "test",
                    "-count=1",
                    "-timeout=60s",
                    "./internal/views",
                    "./cmd/generate",
                ],
                copied,
            )
            return failed(output) or (
                ["does not build"] if code else ["SURVIVED"]
            )
        slow = [test for test in reading[name] if re.search(SLOW, test)]
        for group in (sorted(set(reading[name]) - set(slow)), slow):
            if not group:
                continue
            code, output = run_tokens(copied, f"^({'|'.join(group)})$", "^$")
            if code:
                return failed(output) or [
                    "stops: " + " ".join(output.split())[:120]
                ]
        return ["SURVIVED"]
    finally:
        file.write_text(before)


def worker(number, all_faults, done, deadline, reading):
    copied = SCRATCH / f"copy-{number}" / "armorer"
    for index, (name, what, new) in enumerate(all_faults):
        if index % 2 != number or (name, what) in done:
            continue
        if time.monotonic() > deadline:
            return
        said = " ".join(judge(copied, name, new, reading))
        with RESULTS.open("a") as results:
            results.write(f"{name}\t{what}\t{said}\n")


def main():
    deadline = time.monotonic() + LIMIT
    for number in range(2):
        copied = SCRATCH / f"copy-{number}" / "armorer"
        if not copied.exists():
            shutil.copytree(
                SOURCE,
                copied,
                ignore=shutil.ignore_patterns(".ai-docs", ".claude", ".git"),
            )
            shutil.copytree(
                SOURCE.parent / "monados/docs", copied.parent / "monados/docs"
            )
            subprocess.run(
                ["go", "test", "-c", "-o", "tokens/tokens.test", "./tokens"],
                cwd=copied,
                check=True,
            )
        for name in (*CODE, VIEWS, TOKENS, *WORDS):
            shutil.copy(SOURCE / name, copied / name)
    held = SCRATCH / "readers.json"
    copied = SCRATCH / "copy-0" / "armorer"
    found = json.loads(held.read_text()) if held.exists() else {CODE[0]: []}
    if judge(copied, CODE[0], (copied / CODE[0]).read_text(), found) != [
        "SURVIVED"
    ]:
        sys.exit("a test of the code fails with no fault seeded")
    for name in (VIEWS, TOKENS, *WORDS):
        if name not in found:
            found[name] = readers(copied, name)
            text = (copied / name).read_text()
            if judge(copied, name, text, found) != ["SURVIVED"]:
                sys.exit(f"a test fails with no fault seeded in {name}")
            held.write_text(json.dumps(found, indent=2))
    reading = json.loads(held.read_text())
    all_faults = list(faults())
    RESULTS.touch()
    done = {
        tuple(line.split("\t")[:2]) for line in RESULTS.read_text().splitlines()
    }
    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        for one in [
            pool.submit(worker, number, all_faults, done, deadline, reading)
            for number in range(2)
        ]:
            one.result()
    done = RESULTS.read_text().splitlines()
    print(
        len({(n, w) for n, w, _ in all_faults}),
        "faults,",
        len(done),
        "run,",
        sum(l.endswith("SURVIVED") for l in done),
        "survived",
    )


main()
