# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

WORK, SCRATCH = Path(sys.argv[1]), Path(sys.argv[2])
TEST, LOG = "tokens/tokens_test.go", "CHANGELOG.md"

CHANGED = "- `color.border.structure` is no longer"
OUT = (
    LOG,
    "`color.border.structure`, `color.border.control`,",
    "`color.border.control`,",
)
WRONG = (LOG, CHANGED, CHANGED.replace("structure", "structur"))
SKIP = 'if kind != "### Added" && kind != "### Removed" {'
STANDS = "!named && !older[name[1]] {"
LATER = "## [Unreleased]\n\n### Changed\n\n- `color.old.name` is wider.\n\n## [0.1.0]\n"
END = "Its values are the same.\n"
GONE = "### Removed\n\n- `color.gone.role`.\n\n"

faults = {
    "CONTROL, no fault": [],
    "log: a name removed, then changed in a newer release": [
        (LOG, "## [Unreleased]\n", LATER),
        (LOG, END, END + "\n### Removed\n\n- `color.old.name`.\n"),
    ],
    "log: a name changed in an older release than its addition": [
        (LOG, "### Changed\n", "## [0]\n\n### Changed\n")
    ],
    "log: a name removed and changed in one release": [
        (LOG, "### Changed\n", GONE + "### Changed\n\n- `color.gone.role`.\n")
    ],
    "log: a wrong name under Changed": [WRONG],
    "log: structure out of Added, under Changed": [OUT],
    "log: structure out of Added, under Fixed": [
        OUT,
        (LOG, "### Changed", "### Fixed"),
    ],
    "log: structure out of Added, under Deprecated": [
        OUT,
        (LOG, "### Changed", "### Deprecated"),
    ],
    "commit: the new check never refuses, and a wrong name": [
        WRONG,
        (
            TEST,
            '!known {\n\t\t\tt.Errorf("%s is changed',
            '!known && false {\n\t\t\tt.Errorf("%s is changed',
        ),
    ],
    "fix: the check never refuses": [
        (TEST, STANDS, "!named && !older[name[1]] && false {")
    ],
    "fix: older turned round": [(TEST, STANDS, "!named && older[name[1]] {")],
    "fix: named dropped": [
        (
            TEST,
            "if _, named := here[name[1]]; " + STANDS,
            "if !older[name[1]] {",
        )
    ],
    "fix: older never filled": [(TEST, "\t\tmaps.Copy(older, here)\n", "")],
    "fix: newest first": [
        (
            TEST,
            'slices.Backward(strings.Split(changelog, "\\n## "))',
            'strings.Split(changelog, "\\n## ")',
        )
    ],
    "fix: no heading skipped": [
        (TEST, "\t\t" + SKIP + "\n\t\t\tcontinue\n\t\t}\n\n", "")
    ],
    "fix: Changed alone skipped": [(TEST, SKIP, 'if kind == "### Changed" {')],
    "fix: Added skipped": [(TEST, SKIP, 'if kind != "### Removed" {')],
    "fix: Removed skipped": [(TEST, SKIP, 'if kind != "### Added" {')],
}


def run(item):
    number, (name, edits) = item
    copy = SCRATCH / f"fault-{number}"
    shutil.copytree(WORK, copy, symlinks=True)
    for file, old, new in edits:
        text = (copy / file).read_text()
        if text.count(old) != 1:
            shutil.rmtree(copy)
            return f"{name}: not in this version"
        (copy / file).write_text(text.replace(old, new))
    tests = subprocess.run(
        ["go", "test", "./tokens"],
        cwd=copy,
        capture_output=True,
        text=True,
    )
    failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", tests.stdout, re.M)))
    shutil.rmtree(copy)
    nothing = "no test fails" if tests.returncode == 0 else "no build"
    return f"{name}: {', '.join(failed) or nothing}"


with ThreadPoolExecutor(4) as pool:
    for line in pool.map(run, enumerate(faults.items())):
        print(line, flush=True)
