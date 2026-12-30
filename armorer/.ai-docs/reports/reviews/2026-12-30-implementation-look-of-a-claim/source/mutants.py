# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: mutants.py <the folder armorer, with the change> <the patch> <a scratch folder> [part/parts]

Lists the faults from the patch itself. In the Go code: each line that it adds is taken away, and each
operator, number, text and truth in it is changed alone. In the page to copy of docs/web.md: each line,
each declaration, each selector of a list and each class is taken away, each number is one narrower and
one wider, each keyword is another. In the words around: each number is one narrower and one wider, and
each name between backticks is another. Plants one at a time, two copies at once, and prints the tests
that fail; "none" means that nothing sees the fault. It wants the Go of mise.toml in PATH:
mise exec -- python3 mutants.py ...
"""

import pathlib
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

ARMORER, PATCH, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:4])
PART, PARTS = (int(n) for n in (sys.argv[4:] or ["1/1"])[0].split("/"))
PAGE = "TestThePage|TestTheWebPage|TestTheRulesOfTheWebPage|TestAProgram"
CLAIMS = "TestAClaim"
NEAR = (r"(?<![\w.-])(\d+)(?=rem|px| rem|%|\b)", ["narrower", "wider"])
GO = [
    (r"(?<![<>=!:])==", ["!="]),
    (r"!=", ["=="]),
    (r"&&", ["||"]),
    (r"\|\|", ["&&"]),
    (r"(?<![\w!])!(?=[\w(])", [""]),
    (r"(?<![\w.\-\"])\d+(?![\w.])", ["0", "9"]),
    (r'"(?:[^"\\]|\\.)*"', ['"changed"', '""']),
]
CSS = [
    (r" ?[a-z-]+: [^;{}]+;", [""]),
    (r"[\w.>:()+* -]+, (?=[\w.])", [""]),
    (r"(?<=\S), [\w.>:() +*-]+(?= \{)", [""]),
    (r"\bstart\b", ["end", "center"]),
    (r"\bend\b", ["start"]),
    (r"\binline-size\b", ["size", "normal"]),
    (r"(?<!inline-)\bsize\b", ["inline-size", "normal"]),
    (r"screen and ", [""]),
    (r"var\([^)]+\)", ["0px", "9px"]),
    (r"&nbsp;", [" "]),
    (r" class=\"[^\"]+\"", [""]),
    (r"type-claim-3", ["type-claim-2", "type-claim-4"]),
    (r"(?<=<)div(?= class=\"type)", ["strong"]),
    NEAR,
]
WORDS = [NEAR, (r"`[^`]+`", ["`other`"])]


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


def forms(path, text):
    if path.endswith(".go"):
        return GO, True
    is_code = re.match(r" {4,}\S", text) or re.match(
        r" *</?(div|t[rhd]|h1|pre)", text
    )
    return (CSS, True) if is_code else (WORDS, False)


def other_of(found, other):
    if other in ("narrower", "wider"):
        return str(int(found[0]) + (1 if other == "wider" else -1))
    return other


def faults():
    for path, line, text in added():
        if not re.search(r"\w", text) or text.strip().startswith("//"):
            continue
        changes, is_code = forms(path, text)
        if is_code:
            yield path, line, text, ""
        seen = set()
        for pattern, others in changes:
            for found in re.finditer(pattern, text):
                for other in others:
                    changed = (
                        text[: found.start()]
                        + other_of(found, other)
                        + text[found.end() :]
                    )
                    if (
                        changed != text
                        and changed.strip()
                        and changed not in seen
                    ):
                        seen.add(changed)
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
    if path.endswith(".go"):
        inside = run(folder, "./" + path.rpartition("/")[0], ".")
        return inside or run(folder, "./tokens", "TestSheet") or "none"
    return (
        run(folder, "./tokens", PAGE)
        or run(folder, "./tokens", CLAIMS)
        or "none"
    )


def lane(number):
    folder = SCRATCH / f"lane-{PART}-{number}"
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
        print(f"{path}:{line} | {shown} | {rows[-1][3]}", flush=True)
        file.write_text(kept)
    shutil.rmtree(folder)
    return rows


PLANTED = [f for n, f in enumerate(faults()) if n % PARTS == PART - 1]
if sys.argv[5:] == ["count"]:
    sys.exit(f"{len(PLANTED)} faults")
with ThreadPoolExecutor(2) as lanes:
    list(lanes.map(lane, (0, 1)))
