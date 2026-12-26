# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""List each value, condition, message and statement of browser.go, change one at a time, and name
the first test that fails.

python3 -I faults.py all|hand|EARLIER ARMORER...: scratch copies of armorer/, one worker for each. The
faults of the test of the style sheet are listed by hand. EARLIER is what an earlier run printed:
only what survived there is seeded again. Each run of the tests has a limit of 4 GB and of two
minutes, since a fault may make a page that never ends, and stops what it leaves behind: without
its pipe, a browser never knows that the test is over.
"""

import concurrent.futures
import os
import pathlib
import queue
import re
import subprocess
import sys
import uuid

FILE = "internal/browser/browser.go"
CAP = "systemd-run --user --scope -q --unit={unit} -p MemoryMax=4G -p MemorySwapMax=0 timeout 120 nice"
TESTS = (("./internal/browser", "."), ("./tokens", "Browser"))
SHEET, PAGE = "tokens/browser_test.go", "tokens/testdata/browser/page.js"
NAVIGATE = (
    '\terr = browser.call("Page.navigate", target{URL: address}, &opened)'
)
BY_HAND = [
    (FILE, "for answer.ID != browser.last {", "for answer.ID == 0 {"),
    (
        FILE,
        "for browser.loaded != opened.LoaderID {",
        "for before == browser.loaded {",
        NAVIGATE,
        "\tbefore := browser.loaded\n" + NAVIGATE,
    ),
    (
        FILE,
        '\tcase received.Method == "Inspector.targetCrashed":',
        '\tcase received.Method == "Page.lifecycleEvent" && told.Name == "init":\n'
        '\t\tbrowser.faults = nil\n\tcase received.Method == "Inspector.targetCrashed":',
    ),
    (
        FILE,
        "\t\treturn errors.Join(browser.faults...)",
        "\t\treturn browser.faults[len(browser.faults)-1]",
    ),
    (FILE, "MAP * ~NOTFOUND", "MAP * ~NOTFOUND, EXCLUDE localhost"),
    (
        SHEET,
        'address := url.URL{Scheme: "file", Path: path}\n\n\treturn address.String()',
        '_ = url.URL{}\n\n\treturn "file://" + path',
    ),
    (SHEET, '"narrow": 1199', '"narrow": 1200'),
    (SHEET, '"wide": 1200', '"wide": 1199'),
    (SHEET, "_, err := opened.Print()", "err := error(nil)"),
    (
        SHEET,
        "browser.Start(limited, t.TempDir(), settings)",
        'browser.Start(limited, t.TempDir(), "")',
    ),
    (
        SHEET,
        'fileAddress(t, "testdata/browser/page.html")',
        'fileAddress(t, "testdata/browser/gone.html")',
    ),
    (SHEET, '+ "?" + asked.Encode()', "+ asked.Encode()[:0]"),
    (PAGE, "globalThis.report = {", "throw {"),
    *(
        (PAGE, f"      {name},\n", "")
        for name in (
            "dressed",
            "dressedOnPaper",
            "inkedOnPaper",
            "keptOnPaper",
            "looks",
            "prefersDark",
            "printed",
            "products",
            "system",
            "...focused",
        )
    ),
]
SWAPS = {
    " == ": " != ",
    " != ": " == ",
    " && ": " || ",
    " > ": " >= ",
    " * ": " + ",
    " / ": " * ",
    "true": "false",
    "+1)": "+2)",
    ":len(content)-1": ":len(content)",
    "return err\n": "return nil\n",
    "return nil, err\n": "return nil, nil\n",
}


def faults(lines: list[str]):
    """Give the number of each changed line, and what it becomes."""
    start = next(
        n for n, line in enumerate(lines) if line.startswith("const (")
    )
    for number, line in enumerate(lines):
        if number < start or line.strip().startswith("//"):
            continue
        for found in re.finditer(r'"([^"\\]*)"', line):
            word = found[1]
            for other in {"", word + "x"} - {word}:
                yield (
                    number,
                    line[: found.start(1)] + other + line[found.end(1) :],
                )
        for found in re.finditer(
            r"(?<![\w.%\"-])\d+(?:\.\d+)?(?![\w\"])", line
        ):
            for near in (-1, 1):
                changed = f"{float(found[0]) + near:g}"
                yield (
                    number,
                    line[: found.start()] + changed + line[found.end() :],
                )
        for old, new in SWAPS.items():
            for found in re.finditer(re.escape(old), line):
                yield number, line[: found.start()] + new + line[found.end() :]
        statement = line.strip()
        if statement.startswith(("case ", "if ")) and statement.endswith(
            (":", "{")
        ):
            word, end = statement.split(" ", 1)[0], statement[-1]
            condition = statement[len(word) + 1 : -1].strip()
            yield number, f"{word} false && ({condition}) {end}\n"
            yield number, f"{word} true || ({condition}) {end}\n"
        if re.fullmatch(r"\t+[^\t{}]*[^{(]\n", line) and not re.search(
            r":=|^\W*$", line
        ):
            yield number, "\n"
        if statement.startswith('"--') and "+" in statement:
            yield number, "\n"


def run(tree: pathlib.Path) -> str:
    """Give the tests that fail in a copy that holds a fault."""
    for package, names in TESTS:
        binary = tree / "fault.test"
        built = subprocess.run(
            ["go", "test", "-vet=off", "-c", "-o", binary, package],
            cwd=tree,
            capture_output=True,
            text=True,
            check=False,
        )
        if built.returncode:
            return "does not build"
        unit = f"fault-{uuid.uuid4().hex}.scope"
        ran = subprocess.run(
            [
                *CAP.format(unit=unit).split(),
                binary,
                "-test.run",
                names,
                "-test.timeout",
                "15s",
            ],
            cwd=tree / package,
            env={**os.environ, "GOMAXPROCS": "6"},
            capture_output=True,
            text=True,
            check=False,
        )
        subprocess.run(
            ["systemctl", "--user", "stop", unit],
            capture_output=True,
            check=False,
        )
        if ran.returncode not in {0, 1, 2, 124}:
            sys.exit(f"the tests do not run: {ran.returncode}: {ran.stderr}")
        if ran.returncode:
            said = r"test timed out|(?<=^--- FAIL: )\w+"
            names = re.findall(said, ran.stdout + ran.stderr, re.MULTILINE)
            return ", ".join(dict.fromkeys(names)) or f"exit {ran.returncode}"
    return "survives"


def main() -> None:
    """Run every fault, on as many copies as are named: all, or those by hand alone."""
    trees = queue.SimpleQueue()
    for name in sys.argv[2:]:
        trees.put(pathlib.Path(name).resolve())
    whole = {
        name: (pathlib.Path(sys.argv[2]) / name).read_text(encoding="utf-8")
        for name in (FILE, SHEET, PAGE)
    }

    def one(seed):
        name, _, changed = seed
        tree = trees.get()
        try:
            (tree / name).write_text(changed, encoding="utf-8")
            return run(tree)
        finally:
            (tree / name).write_text(whole[name], encoding="utf-8")
            trees.put(tree)

    if (said := one((FILE, "", whole[FILE]))) != "survives":
        sys.exit(f"the tests fail with no fault: {said}")

    seeds = []
    for name, *edits in BY_HAND:
        changed = whole[name]
        for old, new in zip(edits[::2], edits[1::2]):
            if whole[name].count(old) != 1:
                sys.exit(f"{name} does not hold {old!r} once")
            changed = changed.replace(old, new)
        label = f"{edits[0].strip()} -> {edits[1].strip() or 'nothing'}"
        seeds.append((name, " ".join(label.split()), changed))
    if sys.argv[1] != "hand":
        lines = whole[FILE].splitlines(True)
        for number, changed in dict.fromkeys(faults(lines)):
            seeds.append(
                (
                    f"{FILE}",
                    f"{number + 1}: {lines[number].strip()} -> {changed.strip() or 'nothing'}",
                    "".join([*lines[:number], changed, *lines[number + 1 :]]),
                )
            )
    if sys.argv[1] not in {"all", "hand"}:
        before = pathlib.Path(sys.argv[1]).read_text(encoding="utf-8")
        unseen = {
            line.removesuffix(" | survives").split(": ", 1)[-1]
            for line in before.splitlines()
            if line.endswith(" | survives")
        }
        seeds = [seed for seed in seeds if seed[1].split(": ", 1)[-1] in unseen]
    with concurrent.futures.ThreadPoolExecutor(len(sys.argv) - 2) as pool:
        for (name, label, _), said in zip(seeds, pool.map(one, seeds)):
            print(name, label, said, sep=" | ", flush=True)


main()
