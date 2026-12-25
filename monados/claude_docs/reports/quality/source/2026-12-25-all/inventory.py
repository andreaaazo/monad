# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""List every test of monados, tools and scripts, one a row.

Run from the root of the repository. It reads the names of the tests from the
code, and what was measured from the lists beside it.
"""

# ruff: file-ignore[INP001] -- a script beside its report, not a package

import csv
import re
import sys
from collections import Counter, defaultdict
from pathlib import Path
from typing import NamedTuple

HERE = Path(__file__).parent
MEDIUM = ("scripts/history", "scripts/release", "scripts/secrets")
SOURCES = (
    ("monados", "tests.nix", r"\s+(test\w+) =(?: |$)"),
    ("monados/tests", "*.nix", r"\s+(test\w+) =(?: |$)"),
    ("monados", "*_test.go", r"func (Test\w+)\("),
    ("tools", "*_test.go", r"func (Test\w+)\("),
    ("monados", "test_*.py", r"    def (test_\w+)\("),
)
GROUPS = {"host": "contract", "program": "installer", "tests": "slices"}


class Test(NamedTuple):
    where: str
    name: str
    size: str
    proves: str


def words(name: str) -> str:
    spaced = re.sub(
        r"(?<=[a-z0-9])(?=[A-Z])|(?<=[A-Z])(?=[A-Z][a-z])", " ", name
    )
    return " ".join(spaced.replace("_", " ").split()[1:]).lower()


def group(path: Path) -> str:
    if path.name == "changed-test.nix":
        return "changed"
    if path.parent.name == "tests":
        return path.stem
    return GROUPS.get(path.parent.name, path.parent.name)


def named(path: Path, name: str) -> str:
    return name if path.suffix == ".py" else f"{group(path)}.{name}"


def tests_of(folder: str, files: str, pattern: str) -> list[Test]:
    return [
        Test(
            f"{path}:{number}",
            named(path, found[1]),
            "medium" if any(part in str(path) for part in MEDIUM) else "small",
            words(found[1]),
        )
        for path in sorted(Path(folder).rglob(files))
        for number, line in enumerate(path.read_text().splitlines(), 1)
        if (found := re.match(pattern, line))
    ]


def listed(name: str) -> list[dict[str, str]]:
    with (HERE / name).open(newline="") as file:
        return list(csv.DictReader(file))


def main() -> None:
    caught = Counter[str]()
    alone = Counter[str]()
    for fault in listed("faults.csv"):
        tests = fault["tests"].split()
        caught.update(tests)
        if len(tests) == 1:
            alone.update(tests)

    seconds = {row["test"]: row["seconds"] for row in listed("seconds.csv")}
    verdicts = defaultdict(lambda: ("keep", ""))
    for row in listed("verdicts.csv"):
        verdicts[row["test"]] = (row["verdict"], row["why"])

    others = [
        Test(row["where"], row["test"], row["size"], row["proves"])
        for row in listed("others.csv")
    ]
    tests = {
        (test.where, test.name): test
        for source in SOURCES
        for test in tests_of(*source)
    }
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(
        [
            *Test._fields,
            "seconds",
            "faults caught",
            "caught alone",
            "verdict",
            "why",
        ]
    )
    for test in (*tests.values(), *others):
        writer.writerow(
            [
                *test,
                seconds.get(test.name, ""),
                caught[test.name],
                alone[test.name],
                *verdicts[test.name],
            ]
        )


if __name__ == "__main__":
    main()
