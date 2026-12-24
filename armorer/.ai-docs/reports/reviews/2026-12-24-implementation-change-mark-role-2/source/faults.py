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

LINE = "- `color.border.structure` is no longer"
WRONG = (LOG, LINE, LINE.replace("structure", "structur"))
SKIP = 'if kind != "### Added" && kind != "### Removed" {'
FIND = "changelogName().FindAllStringSubmatch(release, -1)"
OLDER = "\t\tmaps.Copy(older, here)\n"
SPLIT = 'slices.Backward(strings.Split(changelog, "\\n## "))'
KEEP = "lost = append(lost, name[1])"
ONCE = """\t\tfor name, standing := range here {
\t\t\tolder[name] = older[name] || standing
\t\t}
"""
NEW = "## [Unreleased]\n"
RELEASED = "## [1.0.0]\n\n### {}\n\n- `{}`.\n\n## [0.1.0]\n"


def release(place, name):
    return (LOG, NEW, RELEASED.format(place, name))


faults = {
    "CONTROL, no fault": [],
    "right: a role changed in a release after its addition": [
        release("Changed", "color.border.structure")
    ],
    "right: a role deprecated in a release after its addition": [
        release("Deprecated", "color.border.structure")
    ],
    "log: a wrong name, the first of two": [
        (LOG, LINE, "- `color.border.structur`, " + LINE[2:])
    ],
    "log: a wrong name, the last of two": [
        (
            LOG,
            LINE,
            "- `color.border.structure`, `color.border.structur` are no longer",
        )
    ],
    "log: a wrong name one step longer": [
        (LOG, LINE, LINE.replace("structure", "structure.hover"))
    ],
    "log: a wrong name in a later release": [
        release("Changed", "color.border.structur")
    ],
    "log: a wrong name under Security": [
        WRONG,
        (LOG, "### Changed", "### Security"),
    ],
    "log: a role removed by a later release": [
        release("Removed", "color.border.structure")
    ],
    "log: Added misspelt": [(LOG, "### Added", "### Add")],
    "log: a name removed that no release added": [
        release("Removed", "color.gone.role")
    ],
    "log: a wrong name with no backticks": [
        (LOG, LINE, "- color.border.structur is no longer")
    ],
    "code: Added one letter shorter": [
        (TEST, SKIP, SKIP.replace("Added", "Adde"))
    ],
    "code: Removed one letter shorter": [
        (TEST, SKIP, SKIP.replace("Removed", "Remove"))
    ],
    "code: or for and": [(TEST, SKIP, SKIP.replace("&&", "||"))],
    "code: the whole match for the name": [
        (TEST, KEEP, KEEP.replace("[1]", "[0]"))
    ],
    "code: the first lost name alone": [
        (TEST, KEEP, "return []string{name[1]}")
    ],
    "code: the last lost name alone": [
        (TEST, KEEP, "lost = []string{name[1]}")
    ],
    "code: the first name of a release alone": [
        (TEST, FIND, FIND.replace("-1", "1"))
    ],
    "code: the first name of a release left out": [(TEST, FIND, FIND + "[1:]")],
    "code: the last name of a release left out": [
        (TEST, FIND, FIND.replace("-1", 'strings.Count(release, "`color.")-1'))
    ],
    "M1: a name removed in its own release does not stand": [
        (
            TEST,
            "if _, named := here[name[1]]; !named &&",
            "if !here[name[1]] &&",
        )
    ],
    "M2: Changed and Deprecated alone skipped": [
        (TEST, SKIP, 'if kind == "### Changed" || kind == "### Deprecated" {'),
    ],
    "M3: the text before the first release left out": [
        (
            TEST,
            'strings.Split(changelog, "\\n## "))',
            'strings.Split(changelog, "\\n## ")[1:])',
        )
    ],
    "M5: a primitive in the changelog": [
        (LOG, LINE, "- `primitive.chromatic.274.58` is no longer")
    ],
    "M6: a property in the changelog that does not exist": [
        (LOG, LINE, "- `--color-border-line` is no longer")
    ],
    "log: structure out of its line, in the words of another": [
        (
            LOG,
            "`color.border.structure`, `color.border.control`,",
            "`color.border.control`,",
        ),
        (
            LOG,
            "  its place between the two ends.\n",
            "  its place between the two ends, as in `color.border.structure`.\n",
        ),
    ],
    "code: a name once added always stands": [(TEST, OLDER, ONCE)],
    "code: split at the headings too": [
        (TEST, SPLIT, SPLIT.replace("\\n## ", "\\n##"))
    ],
    "code: never split": [(TEST, SPLIT, SPLIT.replace("\\n## ", "\\n#### "))],
    "code: one wrong name allowed, and a wrong name": [
        WRONG,
        (TEST, "len(lost) > 0", "len(lost) > 1"),
    ],
    "code: the real file not read, and a wrong name": [
        WRONG,
        (
            TEST,
            "namesThatDoNotStand(changelog(t)); len",
            'namesThatDoNotStand(""); len',
        ),
    ],
}


def run(item):
    number, (name, edits) = item
    copy = SCRATCH / f"fault-{number}"
    shutil.copytree(WORK, copy, symlinks=True)
    for file, old, new in edits:
        text = (copy / file).read_text()
        assert text.count(old) == 1, (name, text.count(old))
        (copy / file).write_text(text.replace(old, new))
    tests = subprocess.run(
        ["go", "test", "./tokens"], cwd=copy, capture_output=True, text=True
    )
    failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", tests.stdout, re.M)))
    shutil.rmtree(copy)
    nothing = "no test fails" if tests.returncode == 0 else "no build"
    return f"{name}: {', '.join(failed) or nothing}"


with ThreadPoolExecutor(3) as pool:
    for line in pool.map(run, enumerate(faults.items())):
        print(line, flush=True)
