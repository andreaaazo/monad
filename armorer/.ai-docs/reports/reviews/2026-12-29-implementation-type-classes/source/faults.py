# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <an empty folder> <results> <base commit> [seconds] [files]

Lists the faults of the code of the classes from what changed since the base commit, seeds each
alone in a copy, and writes the tests that fail, one line for each fault: file, what, tests. The
tests are those of internal/css and cmd/generate. A fault already in the results is not run again,
so a run cut by its limit of seconds goes on where it was.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys
import time

SOURCE, SCRATCH, RESULTS = (pathlib.Path(a).resolve() for a in sys.argv[1:4])
BASE, LIMIT = sys.argv[4], float(sys.argv[5]) if len(sys.argv) > 5 else 100
CODE = (
    "internal/css/styles.go",
    "internal/css/values.go",
    "internal/css/css.go",
    "internal/css/sheet.css.tmpl",
    "cmd/generate/main.go",
)
CODE = tuple(
    name for name in CODE if len(sys.argv) < 7 or name in sys.argv[6].split(",")
)
SWAPS = (
    (" == ", " != "),
    (" != ", " == "),
    (" && ", " || "),
    (" || ", " && "),
    (" <= 0", " < 0"),
    (" <= 0", " <= 0.5"),
    ("!is", "is"),
    ("!own", "own"),
    ("!plain", "plain"),
    ("!slices", "slices"),
    ("- 1", "- 2"),
    ("continue", "break"),
    ("shared.Selector", "selector"),
    ("spacing.Unit", "size.Unit"),
)


def added_lines(name):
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
    if re.fullmatch(r"-?\d+", text):
        return [str(int(text) + 1)]
    if text.startswith("`json:"):
        return [re.sub(r'"(\w+)', r'"\1x', text)]
    body = text[1:-1]
    return [f"{text[0]}{body}x{text[-1]}"] if body else ['"x"']


def faults():
    for name in CODE:
        lines = (SOURCE / name).read_text().splitlines(keepends=True)
        for number in added_lines(name):
            line = lines[number - 1]
            bare = line.strip()
            if (
                not bare
                or bare.startswith("//")
                or bare in ("}", ")", "{", "},")
            ):
                continue

            def with_line(new):
                return "".join([*lines[: number - 1], new, *lines[number:]])

            opens = bare.endswith(("{", "(", ",")) or bare.startswith(
                ("}", "func")
            )
            if name.endswith(".tmpl") or not opens or bare.endswith(","):
                yield name, f"{number}: without `{bare}`", with_line("")
            for found in re.finditer(
                r'"(?:[^"\\]|\\.)*"|`[^`]*`|(?<![\w.%])\d+(?![\w.])', line
            ):
                for new in near(found[0]):
                    changed = line[: found.start()] + new + line[found.end() :]
                    yield (
                        name,
                        f"{number}: `{bare}`: {found[0]} -> {new}, at {found.start()}",
                        with_line(changed),
                    )
            for old, new in SWAPS:
                for found in re.finditer(re.escape(old), line):
                    changed = line[: found.start()] + new + line[found.end() :]
                    yield (
                        name,
                        f"{number}: `{bare}`: {old} -> {new}, at {found.start()}",
                        with_line(changed),
                    )
            condition = re.fullmatch(r"(\s*if (?:.*; )?)(.+)( \{\n)", line)
            if condition and not name.endswith(".tmpl"):
                for joined in ("|| true", "&& false"):
                    changed = (
                        f"{condition[1]}({condition[2]}) {joined}{condition[3]}"
                    )
                    yield (
                        name,
                        f"{number}: `{bare}`: {joined}",
                        with_line(changed),
                    )


def judge(copied, name, new):
    path = copied / name
    kept = path.read_text()
    path.write_text(new)
    shown = subprocess.run(
        [
            "mise",
            "exec",
            "--",
            "go",
            "test",
            "-timeout",
            "20s",
            "./internal/css",
            "./cmd/generate",
        ],
        cwd=copied,
        capture_output=True,
        text=True,
        check=False,
    )
    path.write_text(kept)
    output = shown.stdout + shown.stderr
    if "[build failed]" in output or "[setup failed]" in output:
        return "does not build"
    tests = sorted(set(re.findall(r"^--- FAIL: (\w+)", output, re.MULTILINE)))
    if "panic:" in output or "test timed out" in output:
        tests.append("panic")
    return ", ".join(tests) if tests or shown.returncode else "NONE"


def worker(number, wanted, deadline):
    copied = SCRATCH / str(number)
    if not copied.exists():
        shutil.copytree(
            SOURCE,
            copied,
            ignore=shutil.ignore_patterns(".ai-docs", ".claude", ".git"),
        )
        subprocess.run(["mise", "trust", "-q", str(copied)], check=False)
    for name, what, new in wanted[number::2]:
        if time.monotonic() > deadline:
            return
        with RESULTS.open("a") as results:
            results.write(f"{name}\t{what}\t{judge(copied, name, new)}\n")


def main():
    RESULTS.touch()
    done = {
        tuple(line.split("\t")[:2]) for line in RESULTS.read_text().splitlines()
    }
    listed = list(
        {
            (name, what): (name, what, new) for name, what, new in faults()
        }.values()
    )
    wanted = [fault for fault in listed if fault[:2] not in done]
    deadline = time.monotonic() + LIMIT
    with concurrent.futures.ThreadPoolExecutor(2) as pool:
        for each in [
            pool.submit(worker, number, wanted, deadline) for number in (0, 1)
        ]:
            each.result()
    left = len(listed) - len(RESULTS.read_text().splitlines())
    print(f"{len(listed)} faults, {left} left to run")


main()
