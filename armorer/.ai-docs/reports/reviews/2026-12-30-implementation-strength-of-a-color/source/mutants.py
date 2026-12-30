# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: mutants.py <the folder armorer, with the change> <the patch> <a scratch folder> [part/parts]

Lists the faults from the patch itself: each line that it adds to the Go code and to the schema is
taken away, and each operator, number, text and truth in it is changed alone. Plants one at a time,
two copies at once, and prints the tests that fail; "none" means that nothing sees the fault. It
wants the Go of mise.toml in PATH: mise exec -- python3 mutants.py ...
"""

import pathlib
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

ARMORER, PATCH, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:4])
PART, PARTS = (int(n) for n in (sys.argv[4:] or ["1/1"])[0].split("/"))
WORDS = "TestViews|TestThePage|TestChangelog|TestTheSchema"
CHANGES = [
    (r"(?<![<>=!:])==", ["!="]),
    (r"!=", ["=="]),
    (r"(?<![<\-])<(?![=\-])", ["<=", ">"]),
    (r"(?<![\->])>(?![=])", [">=", "<"]),
    (r"&&", ["||"]),
    (r"\|\|", ["&&"]),
    (r"(?<![\w!])!(?=[\w(])", [""]),
    (r"\btrue\b", ["false"]),
    (r"\bfalse\b", ["true"]),
    (r"(?<![\w.\"])-1\b", ["1", "2"]),
    (r"(?<![\w.\-\"])\d+(?![\w.])", ["0", "2", "7"]),
    (r"'f'", ["'e'"]),
    (r'"(?:[^"\\]|\\.)*"', ['"changed"', '""']),
]


def added():
    path, line = "", 0
    for row in PATCH.read_text().splitlines():
        if row.startswith("+++ "):
            path = row[4:].removeprefix("b/")
        elif row.startswith("@@"):
            line = int(re.search(r"\+(\d+)", row)[1])
        elif row.startswith("+"):
            yield path, line, row[1:]
            line += 1
        elif row.startswith(" "):
            line += 1


def faults():
    for path, line, text in added():
        code = path.endswith(".go") and not path.endswith("_test.go")
        if not code and not path.endswith("schema.json"):
            continue
        if not re.search(r"\w", text) or text.strip().startswith("//"):
            continue
        yield path, line, text, ""
        for pattern, others in CHANGES:
            for found in re.finditer(pattern, text):
                for other in others:
                    changed = (
                        text[: found.start()] + other + text[found.end() :]
                    )
                    if changed != text:
                        yield path, line, text, changed


def run(folder, package, names):
    said = subprocess.run(
        ["go", "test", "-timeout", "60s", package, "-run", names],
        cwd=folder,
        capture_output=True,
        text=True,
    )
    red = sorted(set(re.findall(r"^--- FAIL: (\S+)", said.stdout, re.M)))
    if said.returncode and not red:
        return "does not build"
    return ", ".join(red)


def red(folder, path):
    if path.startswith("internal/"):
        inside = run(folder, "./" + path.rpartition("/")[0], ".")
        if inside:
            return inside
    return run(folder, "./tokens", WORDS) or "none"


def lane(number):
    folder = SCRATCH / f"lane-{number}"
    shutil.rmtree(folder, ignore_errors=True)
    shutil.copytree(ARMORER, folder, ignore=shutil.ignore_patterns(".ai-docs"))
    rows = []
    for path, line, text, changed in PLANTED[number::2]:
        file = folder / path
        kept = file.read_text()
        lines = kept.split("\n")
        if lines[line - 1] != text:
            sys.exit(f"{path}:{line} is not the line of the patch")
        lines[line - 1] = changed
        file.write_text("\n".join(lines))
        shown = changed.strip() or "taken away: " + text.strip()
        rows.append((path, line, shown, red(folder, path)))
        file.write_text(kept)
    return rows


PLANTED = [f for n, f in enumerate(faults()) if n % PARTS == PART - 1]
with ThreadPoolExecutor(2) as lanes:
    rows = sorted(row for part in lanes.map(lane, (0, 1)) for row in part)
for path, line, shown, end in rows:
    print(f"{path}:{line} | {shown} | {end}")
