# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <a scratch folder> [<part>/<parts>]

Lays the two patches beside this file on a copy of armorer, plants one fault at a time, writes the
style sheet again, runs the tests and prints those that fail: none means that nothing sees the
fault. The copy holds armorer alone, so the test of the links out of it is left out. It wants the Go
of mise.toml in PATH: mise exec -- python3 faults.py ...
"""

import pathlib
import re
import shutil
import subprocess
import sys

ARMORER, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
PART, PARTS = (int(n) for n in (sys.argv[3] if len(sys.argv) > 3 else "1/1").split("/"))
HERE = pathlib.Path(__file__).resolve().parent
SHEET = "tokens/generated/armorer.css"
SPACE = "tokens/space.tokens.json"
PAPER = "tokens/medium/sheet.tokens.json"
NARROW = "tokens/medium/narrow.tokens.json"
WRITER = "internal/css/values.go"
MAIN = "cmd/generate/main.go"
WEB = "docs/web.md"
LINKS = "-skip=TestPagesLinkToWhatIsThere"
LEAST = "clamp(var(--page-names), "
FAULTS = [
    ("nothing", "CHANGELOG.md", "", "", ""),
    ("the claims at 32", SPACE, '"claims"', '"value": 33', '"value": 32'),
    ("the names at 21", SPACE, '"names"', '"value": 20', '"value": 21'),
    ("the measure at 33", SPACE, '"measure"', '"value": 32', '"value": 33'),
    ("the claims of A4 at 280", PAPER, '"claims"', '"value": 290', '"value": 280'),
    ("the narrow margin at 1.6", NARROW, '"margin"', '"value": 1.125', '"value": 1.6'),
    ("the wide margin at 4", SPACE, '"margin"', '"value": 3.5', '"value": 4'),
    ("the seam at 55", SPACE, '"seam"', '"value": 56', '"value": 55'),
    ("the words of the seam", SPACE, '"seam"', "From this width", "At this width"),
    ("page: no least of the claims", WEB, "", LEAST, "clamp(0px, "),
    ("page: no most of the claims", WEB, "", "var(--page-claims))", "100%)"),
    ("page: no half line", WEB, LEAST, "100% - var(--space-within) -", "100% -"),
    ("page: the title on the names", WEB, "", "calc(var(--claims) +", "calc(var(--page-names) +"),
    ("page: the pair on the names", WEB, "", "columns: var(--claims) ", "columns: var(--page-names) "),
    ("page: the table folds at 22", WEB, "", "(width < 23rem)", "(width < 22rem)"),
    ("page: the table folds at 24", WEB, "", "(width < 23rem)", "(width < 24rem)"),
    ("page: the seam at 57", WEB, "", "(width < 56rem)", "(width < 57rem)"),
    ("page: a proof over 28", WEB, "", "max-width: 28rem", "max-width: 32rem"),
    ("words: the table folds at 24", WEB, "", "own: 23 rem is", "own: 24 rem is"),
    ("words: the margin to 3", WEB, "", "there to 3.5 at 75", "there to 3 at 75"),
    ("words: a context changes one", WEB, "", "No\n  context changes one", "A\n  context changes one"),
    ("words: the pair wants 54", WEB, "", "The pair wants 53 rem", "The pair wants 54 rem"),
    ("words: 43 px in 21", WEB, "", "and 43 in one of 20", "and 43 in one of 21"),
    ("words: 20 rem at 57", WEB, "", "20 rem in a window of 56", "20 rem in a window of 57"),
    ("words: flex 2", WEB, "", "`flex: 1`", "`flex: 2`"),
    ("words: a program from 55", "docs/program.md", "", "Between 56 rem", "Between 55 rem"),
    ("words: no claims in the list", "CHANGELOG.md", "", "`page.claims`, ", ""),
    ("sheet: one margin, by hand", SHEET, "@media screen and (width < 75rem)", "max(1.125rem, ", "min(1.125rem, "),
    ("writer: no least", WRITER, "", "max(%[1]s, %[1]s + (100vw - %[2]s) * %[3]s)", "(%[1]s + (100vw - %[2]s) * %[3]s)"),
    ("writer: from 20, as signed", WRITER, "", "sheet.grow(held, widths[sheet.Beside],", 'sheet.grow(held, "20rem",'),
    ("writer: the ends swapped", WRITER, "", "widths[sheet.Beside], widths[sheet.Width])", "widths[sheet.Width], widths[sheet.Beside])"),
    ("writer: upside down", WRITER, "", "(%s - %s) / (%s - %s)", "(%s - %s) * (%s - %s)"),
    ("writer: any unit", WRITER, "", "if !isRelative {", 'if !isRelative && length == "" {'),
    ("writer: no second width", WRITER, "", ' || sheet.Growing != ""', ""),
    ("writer: one context for all", WRITER, "for context, shown", "\t\tslope", "\t\tcontext = sheet.Default\n\t\tslope"),
    ("generator: nothing grows", MAIN, "", '\t\tGrowing: "page.margin",\n', ""),
]


def run(folder, seconds, *command):
    done = subprocess.run(
        ["timeout", str(seconds), *command], cwd=folder, capture_output=True, text=True, check=False
    )
    return done.returncode, done.stdout, done.stdout + done.stderr


def plant(root, anchor, old, new):
    text = root.read_text()
    start = text.index(anchor)
    at = text.index(old, start)
    root.write_text(text[:at] + new + text[at + len(old) :])


def seen(copy, file):
    out = []
    if file != SHEET:
        code, sheet, said = run(copy, 60, "go", "run", "./cmd/generate", "tokens", SHEET[7:])
        if code == 0:
            (copy / SHEET).write_text(sheet)
        else:
            out.append(said.strip().splitlines()[0])
    tests = ["./tokens/", "./docs/", "./internal/css/", "./cmd/generate/"]
    _, _, said = run(copy, 110, "go", "test", "-count=1", "-timeout=100s", LINKS, *tests)
    broken = re.findall(r"^FAIL\s+\S+ \[build failed\]", said, re.M)
    return out + broken + re.findall(r"^--- FAIL: (\w+)", said, re.M)


copy = SCRATCH / f"part-{PART}" / "armorer"
shutil.copytree(ARMORER, copy, ignore=shutil.ignore_patterns(".ai-docs", ".claude", ".git"))
for patch in ("1-grid.diff", "2-margin.diff"):
    subprocess.run(["git", "apply", str(HERE / patch)], cwd=copy, check=True)

for number, (name, file, anchor, old, new) in enumerate(FAULTS):
    if number % PARTS != PART - 1:
        continue
    kept = {one: (copy / one).read_text() for one in {file, SHEET}}
    plant(copy / file, anchor, old, new)
    failed = seen(copy, file)
    print(f"{name}: {', '.join(dict.fromkeys(failed)) or 'none'}", flush=True)
    for one, text in kept.items():
        (copy / one).write_text(text)
