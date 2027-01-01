# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Names the sentences that a change takes from monadOS while a test waits."""

import ast
import io
import re
import subprocess  # ruff: ignore[S404] # Git is a program.
import sys
import tarfile
from pathlib import Path
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Iterator

    Files = dict[str, str]

LEAST = 3
ONE = r"[A-Za-z](?:[\w'-]*\w)?"
PHRASE = re.compile(rf"{ONE}(?: {ONE}){{{LEAST},}}+(?![./]\w)")
NOTE = re.compile(r"^\s*(//|#(?!!)).*$", re.MULTILINE)
JOINED = re.compile(r'"\s*\+?\s*f?"|\\[nt]|\\\n|\s+')
SAYS = re.compile(r"\.(go|nix|sh|bash|py|exp)$|(^|/)[\w-]+$")
STEPS = re.compile(r"(^|/)vm-test/(?!test_|answers)[^/]*\.(py|exp)$")
TESTS = re.compile(
    r"(^|/)(vm-test|tests|testdata|benchmarks?|claude_docs|docs)/"
    r"|_test\.go$|-test\.nix$|(^|/)(tests\.nix|test_[^/]*\.py)$"
)


def run(*command: str) -> bytes:
    return subprocess.run(  # ruff: ignore[S603] # The script beside gives git, the folder and the commit.
        command, check=True, stdout=subprocess.PIPE
    ).stdout


def of_commit(git: str, module: str, commit: str) -> Files:
    archive = run(git, "-C", module, "archive", "--format=tar", commit)
    with tarfile.open(fileobj=io.BytesIO(archive)) as held:
        return {
            file.name: read.read().decode(errors="replace")
            for file in held
            if SAYS.search(file.name) and (read := held.extractfile(file))
        }


def of_today(git: str, module: str) -> Files:
    every = ("--cached", "--others", "--exclude-standard")
    names = run(git, "-C", module, "ls-files", "-z", *every).decode()
    return {
        name: Path(module, name).read_text("utf-8", "replace")
        for name in names.split("\0")
        if SAYS.search(name) and Path(module, name).is_file()
    }


def product(files: Files) -> str:
    return "\n".join(
        re.sub(
            r" +",
            " ",
            JOINED.sub(lambda it: " " * (it[0][0] != '"'), NOTE.sub("", text)),
        )
        for name, text in files.items()
        if not TESTS.search(name)
    )


def texts(text: str) -> Iterator[tuple[int, str]]:
    code = ast.parse(text)
    own = {
        part
        for it in ast.walk(code)
        if isinstance(it, ast.Assign)
        and getattr(it.targets[0], "id", "") == "message"
        for part in ast.walk(it)
    }
    for it in ast.walk(code):
        match it:
            case ast.Constant(value=str(said)) if it not in own:
                yield it.lineno, re.sub(r"\s+", " ", said)


def phrases(files: Files) -> Iterator[tuple[str, str]]:
    for name in filter(STEPS.search, files):
        read = (
            enumerate(files[name].splitlines(), 1)
            if name.endswith(".exp")
            else texts(files[name])
        )
        for number, text in read:
            for phrase in PHRASE.findall(text):
                yield f"{name}:{number}", phrase


def held(phrase: str, text: str) -> str:
    words = phrase.split(" ")
    for size in range(len(words), max(LEAST - 1, len(words) // 2), -1):
        for at in range(len(words) - size + 1):
            if (part := " ".join(words[at : at + size])) in text:
                return part
    return ""


def taken(before: Files, now: Files) -> list[tuple[str, str]]:
    said, says = product(before), product(now)
    return [
        (place, part)
        for place, phrase in phrases(now)
        if phrase not in says
        and (part := held(phrase, said))
        and part not in says
    ]


if __name__ == "__main__":
    git, module, base = sys.argv[1:]
    today = of_today(git, module)
    if not any(phrases(today)):
        sys.exit("words: error: no test in a machine waits for a sentence here")
    lost = taken(of_commit(git, module, base), today)
    for place, part in lost:
        sys.stderr.write(
            f"words: error: nothing says {part!r} any more, and {place} waits"
            " for it: write there what is said now, or a piece of it that a"
            " file says whole\n"
        )
    sys.exit(bool(lost))
