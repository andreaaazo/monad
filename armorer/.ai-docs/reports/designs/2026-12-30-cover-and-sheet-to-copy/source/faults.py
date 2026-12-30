# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed one fault at a time in the drafts, and say which test sees it.

python3 faults.py <copy with the four diffs> <empty folder>, with the pinned Go and browser in PATH.
"""

import concurrent.futures
import pathlib
import re
import shutil
import subprocess
import sys

COPY, WORK = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
PICTURE = "TestACanvasIsDrawnAsItsPicture"
FAULTS = [
    ('cover.html', '--layout-margin: 56px', '--layout-margin: 57px'),
    ('cover.html', '--layout-thing: 366px', '--layout-thing: 360px'),
    ('cover.html', '--mark-node: 36px', '--mark-node: 34px'),
    ('cover.html', '--mark-ring: 4px', '--mark-ring: 3px'),
    ('cover.html', '--mark-tie: 3px', '--mark-tie: 2px'),
    ('cover.html', '--data-run-thickness: 18px', '--data-run-thickness: 16px'),
    ('cover.html', '--data-run-gap: 6px', '--data-run-gap: 4px'),
    ('cover.html', '--space-within: 35px', '--space-within: 40px'),
    ('cover.html', '--height-of-one: 1.1px', '--height-of-one: 1.05px'),
    ('cover.html', '--height-of-one: 1.1px', '--height-of-one: 1.2px'),
    ('cover.html', '--white-before-9: 7px', '--white-before-9: 0px'),
    ('cover.html', '--above-a-line: 20px', '--above-a-line: 12px'),
    ('cover.html', 'data-theme="dark" data-context="brand"', 'data-theme="dark"'),
    ('cover.html', 'size: 1200px 630px', 'size: 1200px 640px'),
    ('cover.html', '500 158px/1', '500 150px/1'),
    ('cover.html', 'letter-spacing: -1.58px', 'letter-spacing: 0'),
    ('cover.html', '400 56px/1.25', '400 54px/1.25'),
    ('cover.html', '500 56px/1.1429', '700 56px/1.1429'),
    ('cover.html', 'font-weight: 600', 'font-weight: 500'),
    ('cover.html', '<h1>97%', '<h1>98%'),
    ('cover.html', 'monados: 298&nbsp;Mbit/s', 'monados: 299&nbsp;Mbit/s'),
    ('cover.html', '3 runs, far server, VM', '3 runs, far server'),
    ('cover.html', '0, lowest first', '0'),
    ('cover.html', '<p>Monad</p>', ''),
    ('cover.html', '<i class="node"></i>', ''),
    ('cover.html', '--to: 298.2', '--to: 290'),
    ('cover.html', 'class="fall" style="--value: 298.2"', 'class="fall" style="--value: 151"'),
    ('cover.html', 'class="under end" style="--at: 7; --value: 297.3"', 'class="under end" style="--at: 7; --value: 151"'),
    ('cover.html', 'median 298."', 'median 299."'),
    ('cover.html', '--at: 5; --value: 298.2', '--at: 5; --value: 200'),
    ('sheet.html', '--layout-margin: 50px', '--layout-margin: 52px'),
    ('sheet.html', '--layout-thing: 296px', '--layout-thing: 300px'),
    ('sheet.html', '--mark-node: 12px', '--mark-node: 14px'),
    ('sheet.html', '--mark-tie: 1px', '--mark-tie: 2px'),
    ('sheet.html', '--data-run-thickness: 5.333px', '--data-run-thickness: 5px'),
    ('sheet.html', '--space-next: 25px', '--space-next: 20px'),
    ('sheet.html', '--space-part: 100px', '--space-part: 90px'),
    ('sheet.html', '--finding: 402px', '--finding: 380px'),
    ('sheet.html', '--above-a-line: 6px', '--above-a-line: 2px'),
    ('sheet.html', '--height-of-one: 1.01px', '--height-of-one: 0.99px'),
    ('sheet.html', '--height-of-one: 9.09px', '--height-of-one: 9.2px'),
    ('sheet.html', '--lanes: 21', '--lanes: 20'),
    ('sheet.html', '--white-before: 4px', '--white-before: 0px'),
    ('sheet.html', 'size: 794px 1123px', 'size: A4'),
    ('sheet.html', '500 27px/1.1852', '500 24px/1.1852'),
    ('sheet.html', '500 52px/1', '500 48px/1'),
    ('sheet.html', '500 21px/1.1905', '400 21px/1.1905'),
    ('sheet.html', 'font-weight: 600', 'font-weight: 700'),
    ('sheet.html', 'white-space: nowrap;', ''),
    ('sheet.html', '<h2>Not clear', '<h2>Unclear'),
    ('sheet.html', 'The runs of the two mix.', ''),
    ('sheet.html', 'the median of the 10', 'the median of the 3'),
    ('sheet.html', 'Right after another name, in', 'In'),
    ('sheet.html', '0&nbsp;ms, less is better', '0&nbsp;ms, more is better'),
    ('sheet.html', 'class="fall" style="--value: 22.27"', 'class="fall" style="--value: 22.545"'),
    ('sheet.html', '<h2>Not clear</h2>', '<h2>Not clear</h2><i class="node"></i>'),
    ('sheet.html', 'Runs of 25 December 2026', 'Runs of 24 December 2026'),
    ('sheet.html', 'benchmarks/network.md', 'benchmarks/net.md'),
    ('sheet.html', '<strong>Monad</strong>Andrea Zorzi', '<strong>Monad</strong>'),
    ('sheet.html', '--at: 5; --value: 22.48', '--at: 5; --value: 20'),
    ('sheet.html', 'data-theme="light"', 'data-theme="dark"'),
    ('sheet.html', '35.71', '35.1'),
    ('cover.md', 'at most 118 px', 'at most 18 px'),
    ('cover.md', 'leaves 84 px', 'leaves 94 px'),
    ('cover.md', '64 px between', '84 px between'),
    ('cover.md', '| 530 px |', '| 531 px |'),
    ('cover.md', '| 112 px |', '| 110 px |'),
    ('cover.md', 'four rows at most', 'five rows at most'),
    ('cover.md', '-1.12 px', '-1 px'),
    ('cover.md', '10 px clear', '4 px clear'),
    ('sheet.md', 'at most 34 px', 'at most 14 px'),
    ('sheet.md', 'leaves 44 px', 'leaves 54 px'),
    ('sheet.md', 'and 38 px', 'and 28 px'),
    ('sheet.md', '1.778 px', '1.7 px'),
    ('sheet.md', '402 px each', '400 px each'),
    ('sheet.md', '804 px', '800 px'),
    ('slide.md', '`right: 0`', '`right: 1`'),
    ('slide.html', 'white-space: nowrap;', ''),
    ('results.md', 'times, x, ×', 'times, x'),
    ('results.md', 'ns, us, µs', 'ns, µs'),
    ('results.md', '(cover.md)', '(covers.md)'),
    ('results.md', '12 points apart', '30 points apart'),
    ('../README.md', '(docs/cover.md)', '(docs/slide.md)'),
    ('web.md', 'results.md#write-it-as-data', 'results.md#as-data'),
    ('cover.html', '--value: 154.4"', '--value: 151"'),
    ('cover.html', 'white-space: nowrap;', ''),
    ('sheet.html', 'network.md', 'net.md'),
    ('cover.md', '| 158 px |', '| 150 px |'),
    ('cover.md', '112 px and -1.12 px', '112 px and -1.1 px'),
    ('slide.md', 'leaves 86 px', 'leaves 80 px'),
    ('sheet.md', 'always 804 px', 'always 800 px'),
    ('sheet.md', '| 27 px |', '| 26 px |'),
    ('cover.md', 'then starts 32 px', 'then starts 12 px'),
    ('cover.md', '100% + 32px', '100% + 12px'),
    ('results.md', '](slide.md', '](slides.md'),
    ('slide.md', 'put the span of the value in the span of the name', 'put the span of the value after the name'),
    ('cover.html', 'class="step"', 'class="stop"'),
    ('sheet.html', 'class="step"', 'class="stop"'),
    ('sheet.html', 'class="lead"', 'class="leaf"'),
    ('cover.html', 'class="lead"', 'class="leaf"'),
    ('cover.html', 'github.com/andreaaazo<', 'github.com/andreaaazo/monad<'),
    ('sheet.html', 'right: 0; left: auto;', '--at: 16;'),
    ('slide.md', 'leaves 86 px', 'leaves 6 px'),
    ('cover.md', '10 px clear', '14 px clear'),
    ('cover.html', 'class="over" style="--at: 0; --value: 154.4"', 'class="over" style="--at: 0; --value: 90.43"'),
    ('sheet.html', '--finding: 402px', '--finding: 400px'),
    ('cover.html', '<i class="step"', '<i class="stop"'),
    ('sheet.html', '<i class="step"', '<i class="stop"'),
    ('sheet.md', '](type.md#a-claim-and-its-proof)', '](type.md#a-claim)'),
    ('slide.md', '`left: auto`', '`left: 0`'),
    ('cover.md', '](type.md#a-size-as-it-is-seen)', '](type.md#a-size)'),
    ('cover.html', 'class="under end"', 'class="under"'),
    ('cover.html', '.end {', '.last {'),
    ('cover.html', 'left: auto;', ''),
    ('cover.html', 'var(--layout-thing) - var(--at) * var(--lane) + var(--data-run-gap)', 'var(--layout-thing) - var(--at) * var(--lane)'),
    ('cover.md', 'With `end` too', 'With `last` too'),
    ('cover.md', '10 px clear of each run', 'clear of each run'),
    ('sheet.md', 'set `--finding` on both', 'set `--height` on both'),
]


def try_one(numbered: tuple[int, tuple[str, str, str]]) -> str:
    """Give the fault with the tests that fail on it."""
    number, (name, old, new) = numbered
    folder = WORK / str(number)
    shutil.copytree(COPY / "armorer", folder / "armorer", ignore=shutil.ignore_patterns(".*"))
    (folder / "monados").symlink_to(COPY / "monados")
    page = folder / "armorer" / "docs" / name
    text = page.read_text()
    if old not in text:
        failed = ["THE PAGE HAS NO SUCH TEXT"]
    else:
        page.write_text(text.replace(old, new, 1))
        failed = []
        for part in ("docs", "results"):
            command = [WORK / f"{part}.test", "-test.run", "." if part == "docs" else "Readme|Docs"]
            done = subprocess.run(
                command, cwd=folder / "armorer" / part, capture_output=True, text=True, check=False
            )
            failed += re.findall(r"^--- FAIL: (\w+)", done.stdout, re.M)
    shutil.rmtree(folder)
    seen = [test for test in failed if test != PICTURE] or ["the picture alone" if failed else "NONE"]
    return " | ".join(" ".join(part.split()) for part in (name, old, new, ", ".join(sorted(seen))))


for tested in ("docs", "results"):
    subprocess.run(
        ["go", "test", "-c", "-o", WORK / f"{tested}.test", f"./{tested}"], cwd=COPY / "armorer", check=True
    )
with concurrent.futures.ThreadPoolExecutor(6) as pool:
    print("page | was | is | seen by")
    print("\n".join(pool.map(try_one, enumerate(FAULTS))))
