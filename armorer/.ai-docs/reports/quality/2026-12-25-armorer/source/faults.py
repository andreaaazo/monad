# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Join the results of every seeded fault into one CSV, one row per fault.

python3 faults.py TESTS CSV RESULTS...

TESTS is what tests.go prints. Each test has the number of its row in inventory.csv, and `tests`
holds the numbers of all those that failed, by name too where they are three or fewer. `twin` names
the row that holds the same program: `faults.go` writes an `if` of one equality both as a condition
turned round and as a comparison moved. A twin is left out of every count. `panics` holds the tests
in which a panic stopped a program: the tests that had not ended are then not in `tests`.
"""

import csv
import json
import re
import sys


def numbered(tests_file):
    """The number of each test: the order of the packages, the files and the lines."""
    tests = map(json.loads, open(tests_file, encoding="utf-8"))
    order = sorted(
        tests, key=lambda test: (test["package"], test["file"], test["line"])
    )
    return {
        f"{test['package']}.{test['test']}": number
        for number, test in enumerate(order, 1)
    }


def program(fault):
    """What tells one changed program from another: an equality turned round is one, not two."""
    start, new = fault["start"], fault["new"]
    if fault["operator"] == "condition inverted":
        equality = re.fullmatch(
            r"([^&|=!<>]+?) (==|!=) ([^&|=!<>]+)", fault["old"]
        )
        if equality:
            start += len(equality[1].encode()) + 1
            new = {"==": "!=", "!=": "=="}[equality[2]]
    return fault["file"], start, new, new in ("==", "!=") or fault["end"]


def short(name):
    """The name of a test in the inventory, also for the one that proposals.diff renames."""
    return name.split("armorer/")[-1].replace(
        "ReadmeLinksTo", "ReadmeOfTheViewsLinksTo"
    )


if __name__ == "__main__":
    tests_file, table, *result_files = sys.argv[1:]
    number = numbered(tests_file)
    flat = lambda text, most: re.sub(r"\s+", " ", text).strip()[:most]
    rows, seen = [], {}
    for name in result_files:
        for fault in map(json.loads, open(name, encoding="utf-8")):
            failed = sorted(
                (short(test) for test in fault["failed"]), key=number.get
            )
            change, twin = fault.get("change"), ""
            if not change:
                change = f"{fault['operator']}: {flat(fault['old'], 60)} -> {flat(fault['new'], 40)}"
                twin = seen.setdefault(program(fault), fault["id"])
            rows.append(
                {
                    "id": fault["id"],
                    "where": f"{fault['file']}:{fault['line']}"
                    if "file" in fault
                    else "",
                    "fault": change,
                    "aim": fault.get("aim", ""),
                    "verdict": fault["verdict"],
                    "twin": "" if twin == fault["id"] else twin,
                    "count": len(failed),
                    "tests": " ".join(str(number[test]) for test in failed),
                    "names": " ".join(failed) if len(failed) <= 3 else "",
                    "panics": " ".join(map(short, fault["panics"])),
                }
            )
    with open(table, "w", newline="", encoding="utf-8") as file:
        writer = csv.DictWriter(file, rows[0], lineterminator="\n")
        writer.writeheader()
        writer.writerows(rows)
    print(len(rows), "rows,", sum(1 for row in rows if row["twin"]), "twins")
