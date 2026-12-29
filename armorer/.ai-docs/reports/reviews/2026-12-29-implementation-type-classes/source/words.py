# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: words.py <the folder armorer> <an empty folder> <results> <base commit>

Changes alone each name, link and number that the change wrote in README.md and CHANGELOG.md, in a
copy, and writes the tests of tokens/ that fail. The slow tests, which read neither, are left out.
The tests are built once: they read both files as they run. A run cut by its limit goes on where it
was.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys
import time

SOURCE, SCRATCH, RESULTS = (pathlib.Path(a).resolve() for a in sys.argv[1:4])
TESTS = "Readme|Reader|Changelog|EachStyleOf|WordsSay|Texts"
SLOW = "WhereATitleIsLarger|ChangelogNamesTheRoles|NeverTaller|InForcedColors"
FORMS = (
    (r"`[^`\n]+`", lambda t: f"`{t[1:-1]}x`"),
    (r"\]\([^)\n]+\)", lambda t: f"]({t[2:-1]}x)"),
    (r'class="[^"]+"', lambda t: t[:-1] + 'x"'),
    (
        r"(?<![\w.`#-])\d+(?:\.\d+)?(?![\w`-])",
        lambda t: str(float(t) + 1).removesuffix(".0"),
    ),
)


def added(name):
    diff = subprocess.run(
        ["git", "diff", "-U0", sys.argv[4], "--", name],
        cwd=SOURCE,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    for hunk in re.finditer(
        r"^@@ -\S+ \+(\d+)(?:,(\d+))? @@", diff, re.MULTILINE
    ):
        yield from range(int(hunk[1]), int(hunk[1]) + int(hunk[2] or 1))


def faults():
    for name in ("README.md", "CHANGELOG.md"):
        lines = (SOURCE / name).read_text().splitlines(keepends=True)
        for number in added(name):
            line = lines[number - 1]
            for form, change in FORMS:
                for found in re.finditer(form, line):
                    new = (
                        line[: found.start()]
                        + change(found[0])
                        + line[found.end() :]
                    )
                    what = f"{number}: {found[0]} -> {change(found[0])}, at {found.start()}"
                    yield (
                        name,
                        what,
                        "".join([*lines[: number - 1], new, *lines[number:]]),
                    )


def judge(copied, name, new):
    kept = (copied / name).read_text()
    (copied / name).write_text(new)
    shown = subprocess.run(
        ["../words.test", "-test.run", TESTS, "-test.skip", SLOW],
        cwd=copied / "tokens",
        capture_output=True,
        text=True,
        check=False,
    )
    (copied / name).write_text(kept)
    tests = sorted(
        set(re.findall(r"^--- FAIL: (\w+)", shown.stdout, re.MULTILINE))
    )
    return ", ".join(tests) or ("NONE" if shown.returncode == 0 else "panic")


def worker(number, wanted, deadline):
    copied = SCRATCH / str(number)
    if not copied.exists():
        shutil.copytree(
            SOURCE,
            copied,
            ignore=shutil.ignore_patterns(".ai-docs", ".claude", ".git"),
        )
        subprocess.run(["mise", "trust", "-q", str(copied)], check=False)
        subprocess.run(
            [
                "mise",
                "exec",
                "--",
                "go",
                "test",
                "-c",
                "-o",
                "words.test",
                "./tokens",
            ],
            cwd=copied,
            check=True,
        )
    kept = (copied / "README.md").read_text()
    if judge(copied, "README.md", kept) != "NONE":
        sys.exit("the copy is red with no fault")
    for name, what, new in wanted[number::2]:
        if time.monotonic() > deadline:
            return
        with RESULTS.open("a") as results:
            results.write(f"{name}\t{what}\t{judge(copied, name, new)}\n")


docs = pathlib.Path("monados/docs")
if not (SCRATCH / docs).exists():
    shutil.copytree(SOURCE.parent / docs, SCRATCH / docs)
RESULTS.touch()
done = {
    tuple(line.split("\t")[:2]) for line in RESULTS.read_text().splitlines()
}
listed = list(faults())
left = [fault for fault in listed if fault[:2] not in done]
limit = time.monotonic() + 80
with concurrent.futures.ThreadPoolExecutor(2) as pool:
    for each in [pool.submit(worker, number, left, limit) for number in (0, 1)]:
        each.result()
print(
    f"{len(listed)} faults, {len(listed) - len(RESULTS.read_text().splitlines())} left to run"
)
