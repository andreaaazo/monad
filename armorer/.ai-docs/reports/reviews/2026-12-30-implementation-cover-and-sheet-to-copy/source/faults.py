# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change alone each value of the lines that a commit adds to the pages, and say which test sees it.

python3 faults.py <repository> <base> <commit> <empty folder> [page...], with the pinned Go and
browser in PATH. It opens six browsers at once at most. Of each added line it moves every number a step down and up, spoils every name
between backticks, every target of a link, every attribute and every text; and it takes the line of a
style or of a drawing away. A copy is tried by the tests that open it.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

REPO, BASE, COMMIT, WORK = (
    sys.argv[1],
    sys.argv[2],
    sys.argv[3],
    pathlib.Path(sys.argv[4]).resolve(),
)
PICTURES = {"TestACanvasIsDrawnAsItsPicture", "TestTheSlideIsDrawnAsItsPicture"}
SPOILED = (
    r"`([^`]+)`",
    r"\]\(([^)]+)\)",
    r'(?<= )[a-z-]+="([^"]+)"',
    r">([^<>]*[A-Za-z][^<>]*)<",
)


def git(*words: str) -> str:
    """Give what git says."""
    return subprocess.run(
        ["git", "-C", REPO, *words], check=True, capture_output=True, text=True
    ).stdout


def faults(name: str) -> list[tuple[int, str, str]]:
    """Give each line that the commit adds to a page, with a fault in it."""
    found, number = [], 0
    for line in git(
        "diff", "-U0", BASE, COMMIT, "--", f"armorer/docs/{name}"
    ).splitlines():
        if place := re.match(r"@@ -\S+ \+(\d+)", line):
            number = int(place[1])
        elif line.startswith("+") and not line.startswith("+++"):
            text, spans = line[1:], []
            for value in re.finditer(r"(?<![\w.#-])-?\d+(?:\.\d+)?", text):
                step = 10 ** -len(value[0].partition(".")[2])
                for moved in (float(value[0]) - step, float(value[0]) + step):
                    spans.append(
                        (
                            value.span(),
                            f"{moved:.{len(value[0].partition('.')[2])}f}",
                        )
                    )
            for pattern in SPOILED:
                for part in re.finditer(pattern, text):
                    spans.append(
                        (
                            part.span(1),
                            part[1][:-1] + ("q" if part[1][-1] != "q" else "p"),
                        )
                    )
            found += [
                (number, text, text[: at[0]] + new + text[at[1] :])
                for at, new in spans
            ]
            if name.endswith(".html") and text.strip() not in ("", "}"):
                found.append((number, text, ""))
            number += 1
    return list(dict.fromkeys(found))


def try_one(numbered: tuple[int, tuple[str, tuple[int, str, str]]]) -> str:
    """Give the fault with the tests that fail on it."""
    order, (name, (number, old, new)) = numbered
    folder = WORK / str(order)
    shutil.copytree(
        WORK / "whole" / "armorer", folder / "armorer", symlinks=True
    )
    (folder / "monados").symlink_to(WORK / "whole" / "monados")
    page = folder / "armorer" / "docs" / name
    lines = page.read_text().split("\n")
    if lines[number - 1] != old:
        sys.exit(f"{name}:{number} is not {old!r}")
    lines[number - 1 : number] = [new] if new else []
    page.write_text("\n".join(lines))
    failed = set()
    copy = name.removesuffix(".html")
    tests = {"cover": "Canvas|Cover|Page", "sheet": "Canvas|Sheet|Page"}.get(
        copy, "."
    )
    for part, run in (
        ("docs", f"{tests}/^{copy}$" if copy in ("cover", "sheet") else "."),
        ("results", "Docs"),
    ):
        done = subprocess.run(
            [WORK / f"{part}.test", "-test.run", run, "-test.parallel", "3"],
            cwd=folder / "armorer" / part,
            capture_output=True,
            text=True,
            check=False,
        )
        failed |= set(re.findall(r"^--- FAIL: (\w+)", done.stdout, re.M)) or (
            {"NO TEST RAN: " + done.stdout[-200:]} if done.returncode else set()
        )
    shutil.rmtree(folder)
    seen = sorted(failed - PICTURES) or [
        "the picture alone" if failed else "NONE"
    ]
    return "\t".join(
        (
            f"{name}:{number}",
            old.strip(),
            new.strip() or "(taken away)",
            ", ".join(seen),
        )
    )


pages = sys.argv[5:] or [
    pathlib.PurePath(name).name
    for name in git(
        "diff", "--name-only", BASE, COMMIT, "--", "armorer/docs"
    ).split()
    if name.endswith((".md", ".html"))
]
(WORK / "whole").mkdir(parents=True)
archive = subprocess.run(
    ["git", "-C", REPO, "archive", COMMIT, "armorer", "monados/docs"],
    check=True,
    capture_output=True,
)
subprocess.run(
    ["tar", "-x", "-C", WORK / "whole", "--exclude=.*"],
    input=archive.stdout,
    check=True,
)
for tested in ("docs", "results"):
    subprocess.run(
        ["go", "test", "-c", "-o", WORK / f"{tested}.test", f"./{tested}"],
        cwd=WORK / "whole" / "armorer",
        check=True,
    )
with concurrent.futures.ThreadPoolExecutor(2) as pool:
    print("line\twas\tis\tseen by")
    for line in pool.map(
        try_one,
        enumerate((page, one) for page in pages for one in faults(page)),
    ):
        print(line, flush=True)
