# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in a scratch copy of Armorer, and name the tests that fail.

faults.py WORKTREE COPY BASE PART PARTS: each value, condition and message of the two Go files that
the difference with the commit BASE added, then each fault of faults.json. It takes one of PARTS equal
parts, the first with PART 0, so that two copies run at once. Go comes from PATH.
"""

import json
import re
import subprocess
import sys
from pathlib import Path

CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice"
CODE = ("internal/roles/roles.go", "cmd/generate/main.go")
SKIPPED = "TestReadmeLinksToWhatIsThere"
SWAPS = (
    (r"==", "!="),
    (r"!=", "=="),
    (r"&&", "||"),
    (r"\|\|", "&&"),
    (r"(?<![<=>:-])>(?![=>])", ">="),
    (r"(?<![<=>])<(?![=<-])", "<="),
    (r"!(?=[a-z])", ""),
    (r"\btrue\b", "false"),
    (r"\bfalse\b", "true"),
)
TEXT = re.compile(r'"((?:[^"\\]|\\.)*)"')
VIEWS = "Readme|README|Views|Program|Words|Readers|Attributes"


def added(work, base, name):
    command = ["git", "diff", "-U0", base, "--", name]
    diff = subprocess.run(
        command, cwd=work, capture_output=True, text=True, check=True
    )
    for first, count in re.findall(
        r"^@@ -\S+ \+(\d+)(?:,(\d+))? @@", diff.stdout, re.MULTILINE
    ):
        yield from range(int(first), int(first) + int(count or 1))


def faults_of(line):
    for text in TEXT.finditer(line):
        start, end = text.span(1)
        yield start, end, text[1] + "x", "longer text"
        if text[1]:
            shorter = text[1][: -2 if text[1].endswith("\\n") else -1]
            yield start, end, shorter, "shorter text"
    bare = TEXT.sub(lambda text: '"' + "_" * len(text[1]) + '"', line)
    for number in re.finditer(r"(?<![\w.])\d+(?![\w.])", bare):
        for step in (1, -1):
            yield *number.span(), str(int(number[0]) + step), f"number {step:+}"
    for pattern, other in SWAPS:
        for sign in re.finditer(pattern, bare):
            yield *sign.span(), other, f"{sign[0]} to {other or 'nothing'}"
    if re.match(
        r'\s*(return nil, (nil, )?(err|fmt)|return "", fmt|\w+ \+?= )', line
    ):
        yield 0, len(line), "", "no line"


def run(copy, *arguments):
    command = [*CAP.split(), "go", "test", "-timeout", "60s", *arguments]
    return subprocess.run(
        command, cwd=copy, capture_output=True, text=True, check=False
    )


def verdict(copy, *, words):
    runs = [run(copy, "./docs", "./internal/roles", "./cmd/generate")]
    if words:
        runs.append(run(copy, "./tokens", "-run", VIEWS, "-skip", SKIPPED))
    said = "".join(one.stdout + one.stderr for one in runs)
    if "build failed" in said or "setup failed" in said:
        return "does not build"
    if not any(one.returncode for one in runs):
        return "NOT SEEN"
    return "seen: " + ", ".join(
        sorted(set(re.findall(r"--- FAIL: (\w+)", said)))
    )


def faults_of_code(work, copy, base):
    for name in CODE:
        kept = (copy / name).read_text()
        for number in sorted(added(work, base, name)):
            lines = kept.split("\n")
            line = lines[number - 1]
            if not line.strip() or line.strip().startswith(("//", '"github')):
                continue
            for start, end, new, what in faults_of(line):
                lines[number - 1] = line[:start] + new + line[end:]
                yield (
                    f"{name}:{number} | {what} | {line.strip()}",
                    name,
                    "\n".join(lines),
                )


def faults_of_texts(copy):
    faults = Path(__file__).with_name("faults.json").read_text()
    for what, name, old, new in json.loads(faults):
        kept = (copy / name).read_text()
        if old not in kept:
            sys.exit(f"not seeded: {what}")
        yield f"{name} | {what}", name, kept.replace(old, new, 1)


def main():
    work, copy, base = (
        Path(sys.argv[1]),
        Path(sys.argv[2]).resolve(),
        sys.argv[3],
    )
    part, parts = int(sys.argv[4]), int(sys.argv[5])
    if "worktrees" in copy.parts:
        sys.exit("give a scratch copy, never a worktree")
    code, texts = (
        list(faults_of_code(work, copy, base)),
        list(faults_of_texts(copy)),
    )
    for index, (what, name, content) in enumerate(code + texts):
        if index % parts != part:
            continue
        kept = (copy / name).read_text()
        (copy / name).write_text(content)
        print(f"{what} | {verdict(copy, words=index >= len(code))}", flush=True)
        (copy / name).write_text(kept)


if __name__ == "__main__":
    main()
