# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Print the numbers of the report from the CSV files beside this script.

python3 tables.py

`after.csv` holds the faults run again on the suite with proposals.diff: each row takes the place of
the row of its fault in faults.csv, and in the other rows the tests that go are left out.
"""

import collections
import csv
import pathlib

FOLDER = pathlib.Path(__file__).parent
SCOPES = ["unit", "contract", "decision", "integration", "end to end"]


def read(name):
    with open(FOLDER / name, encoding="utf-8") as file:
        return list(csv.DictReader(file))


tests = {row["n"]: row for row in read("inventory.csv")}
goes = {
    name for name, row in tests.items() if row["verdict"] in ("merge", "remove")
}
faults = [
    row
    for row in read("faults.csv")
    if not row["twin"] and row["verdict"] != "does not build"
]
harmless = [row for row in faults if row["id"][0] == "H"]
faults = [row for row in faults if row["id"][0] != "H"]
# The second list of the Go faults ran on the tests of internal/ and cmd/, all others on every test.
everywhere = [row for row in faults if row["id"][0] != "M"]
again = {row["id"]: row for row in read("after.csv")}


def after(rows):
    for row in rows:
        left = " ".join(
            name for name in row["tests"].split() if name not in goes
        )
        yield again.get(row["id"], {**row, "tests": left})


def levels(title, rows):
    sees, alone, unsure = (collections.Counter() for _ in range(3))
    rows = list(rows)
    caught = [row for row in rows if row["verdict"] == "caught"]
    for row in caught:
        scopes = {tests[name]["scope"] for name in row["tests"].split()}
        assert scopes, row
        sees.update(scopes)
        if len(scopes) == 1:
            (unsure if row["panics"] else alone).update(scopes)
    print(f"\n{title}: {len(caught)} of {len(rows)} caught")
    for scope in SCOPES:
        print(
            f"  {scope:12} sees {sees[scope]:5}  alone {alone[scope]:5}  alone, or cut short by a panic {unsure[scope]:4}"
        )


print("scope: tests, cases, seconds, lines; and of those that stay")
for scope in SCOPES:
    group = [row for row in tests.values() if row["scope"] == scope]
    for rows in (group, [row for row in group if row["n"] not in goes]):
        total = lambda member: sum(float(row[member]) for row in rows)
        print(
            f"  {scope:12} {len(rows):4} {total('cases'):5.0f} {total('seconds'):6.2f} {total('lines'):6.0f}"
        )

print("\nlist: faults that build, caught, survive")
for title, kinds in (
    ("sample", "K"),
    ("other Go", "M"),
    ("written", "BCDEFGPQRSTVWXYZ"),
):
    rows = [row for row in faults if row["id"][0] in kinds]
    survive = [row["id"] for row in rows if row["verdict"] == "survived"]
    print(
        f"  {title:9} {len(rows):5} {len(rows) - len(survive):5} {len(survive):3}  {' '.join(survive)}"
    )
print(
    "  all      ",
    len(faults),
    sum(row["verdict"] == "caught" for row in faults),
)
print(
    "  harmless ",
    len(harmless),
    "red:",
    *(row["id"] for row in harmless if row["verdict"] == "caught"),
)

levels("every test, today", everywhere)
levels("every test, with the change", after(everywhere))
levels(
    "the other Go faults, on internal/ and cmd/",
    (row for row in faults if row["id"][0] == "M"),
)
alone = [row for row in faults if row["count"] == "1" and not row["panics"]]
print(
    "\none test alone sees",
    len(alone),
    "faults;",
    len({row["tests"] for row in alone}),
    "tests are that one",
)
print("a panic cut", sum(bool(row["panics"]) for row in faults), "runs short")
touched = [row for row in faults if set(row["tests"].split()) & goes]
print(
    "the tests that go saw",
    len(touched),
    "faults:",
    *(row["id"] for row in touched),
)
print(
    "of these, run again and caught:",
    sum(again.get(row["id"], {}).get("verdict") == "caught" for row in touched),
)
