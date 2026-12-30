# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in a copy of the repository, and say which test of docs/ sees it.

python3 faults.py <copy> <empty folder> <first> <step>, with the pinned Go and browser in PATH.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

COPY, WORK = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
PICTURES = {"TestACanvasIsDrawnAsItsPicture", "TestTheSlideIsDrawnAsItsPicture"}
COMMIT = "0603ee219f29795d05afddc10c097feb8c58a598"
SLIDE = "TheSlide|ASlide|TheClaimIs|AName|AValueCan|ARowIs|TheStep|TheSource"
FAULTS = [
    ("cover.md", "less than 41 px", "less than 40 px"),
    ("cover.md", "less than 41 px", "less than 42 px"),
    ("cover.md", "other side, if it is allowed", "same side, if it is allowed"),
    ("cover.md", '"10 runs"', '"3 runs"'),
    ("cover.md", '"10 runs"', '"10 trials"'),
    ("cover.md", "10 px clear of what", "4 px clear of what"),
    ("cover.md", "10 px clear of what", "12 px clear of what"),
    ("cover.md", "Where it stands over the words at zero with", "With"),
    ("cover.md", "first the right and then the left", "first the left and then the right"),
    ("cover.md", "one row over the words", "one row under the words"),
    ("cover.md", "slide.md#put-your-result-in), in the link", "slide.md#put-your-result), in the link"),
    ("cover.md", "copy of the `unit`", "copy of the `over`"),
    ("cover.md", "`margin-bottom` of 93 px", "`margin-bottom` of 23 px"),
    ("cover.md", "`margin-bottom` of 93 px", "`margin-bottom` of 92 px"),
    ("cover.md", "`margin-bottom` of 93 px", "`margin-top` of 93 px"),
    ("cover.md", "an `--at` of 0", "an `--at` of 1"),
    ("cover.md", "an `--at` of 0", "a `--value` of 0"),
    ("cover.html", "      .unit {\n        right: 0;\n      }", ""),
    ("cover.html", '<span class="under end" style="--at: 7; --value: 297.3">', '<span class="under end" style="--at: 7; --value: 90">'),
    ("cover.html", "        print-color-adjust: exact;\n", ""),
    ("sheet.html", "        background: var(--color-mark-node);\n        print-color-adjust: exact;\n", "        background: var(--color-mark-node);\n"),
    ("sheet.html", "border-structure);\n      }", "border-structure);\n        print-color-adjust: exact;\n      }"),
    ("sheet.html", "border-top: var(--data-run-thickness) solid var(--color-data-series);", "height: var(--data-run-thickness);\n        background: var(--color-data-series);"),
    ("sheet.html", "        text-wrap-style: pretty;\n", ""),
    ("sheet.html", "text-wrap-style: pretty", "text-wrap-style: balance"),
    ("sheet.html", "Network benchmark, 25&nbsp;December&nbsp;2026", "Runs of 25&nbsp;December&nbsp;2026"),
    ("sheet.html", "25&nbsp;December&nbsp;2026", "24&nbsp;December&nbsp;2026"),
    ("sheet.html", "25&nbsp;December&nbsp;2026", "25 December 2026"),
    ("sheet.html", "<p>To a far server, in a virtual machine.</p></div>", "<p>To a far server, in a virtual machine.</p></div>\n        <p>Network benchmark, 25&nbsp;December&nbsp;2026</p>"),
    ("sheet.html", COMMIT, "main"),
    ("sheet.html", COMMIT, "254c7d6e15a05efc77d259220ec48fa148a16dfc"),
    ("sheet.html", "        display: block;\n        color: inherit;", "        display: block;"),
    ("sheet.html", "        text-decoration: none;\n", ""),
    ("sheet.md", "Boot benchmark, 14 December", "Boot benchmark, 15 December"),
    ("sheet.md", '"Boot benchmark', '"The boot benchmark'),
    ("sheet.md", "under the last. The address", "under the first. The address"),
    ("sheet.md", "a `p` of its own", "a `span` of its own"),
    ("sheet.md", "a `p` of its own", "a `strong` of its own"),
    ("sheet.md", "in an `a` that", "in a `strong` that"),
    ("sheet.md", "a commit of its own](slide.md#put-your-result-in)", "a commit of its own](slide.md#your-result)"),
    ("sheet.md", "[a commit of its own]", "[a branch of its own]"),
    ("sheet.md", "With backgrounds it keeps its grey ground", "Without backgrounds it keeps its grey ground"),
    ("slide.html", COMMIT, "main"),
    ("slide.html", COMMIT, COMMIT[:8]),
    ("slide.html", COMMIT, "254c7d6e15a05efc77d259220ec48fa148a16dfc"),
    ("slide.html", "network.md", "net.md"),
    ("slide.html", "network.md", "boot.md"),
    ("slide.md", "`/blob/<commit>/`", "`/tree/<commit>/`"),
    ("slide.md", "`/blob/<commit>/`", "`/blob/main/`"),
    ("slide.md", "of a commit where", "of a branch where"),
]


def try_one(numbered: tuple[int, tuple[str, str, str]]) -> str:
    """Give the fault with the tests that fail on it."""
    number, (name, old, new) = numbered
    folder = WORK / str(number)
    shutil.copytree(COPY / "armorer", folder / "armorer", ignore=shutil.ignore_patterns(".*", "*.go"))
    (folder / "monados").symlink_to(COPY / "monados")
    page = folder / "armorer" / "docs" / name
    text = page.read_text()
    if text.count(old) != 1:
        seen = ["THE PAGE HAS NO SUCH TEXT, OR MORE THAN ONE"]
    else:
        page.write_text(text.replace(old, new))
        done = subprocess.run(
            [WORK / "docs.test", "-test.parallel=6", f"-test.skip={'^$' if name.startswith('slide') else SLIDE}"], cwd=folder / "armorer" / "docs", capture_output=True, text=True, check=False
        )
        failed = re.findall(r"^--- FAIL: (\w+)", done.stdout, re.M)
        seen = sorted(set(failed) - PICTURES) or ["the picture alone" if failed else "NONE"]
    shutil.rmtree(folder)
    return " | ".join(" ".join(part.split()) for part in (name, old, new, ", ".join(seen)))


first, step = map(int, sys.argv[3:])
subprocess.run(["go", "test", "-c", "-o", WORK / "docs.test", "./docs"], cwd=COPY / "armorer", check=True)
with concurrent.futures.ThreadPoolExecutor(3) as pool:
    for line in pool.map(try_one, list(enumerate(FAULTS))[first::step]):
        print(line, flush=True)
