# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Write the inventory, one row per test, each with the reason of its verdict.

python3 inventory.py TESTS TIMES INVENTORY FAULTS

TESTS      what tests.go prints, one JSON object per test
TIMES      what `go test -count=1 -p 1 -parallel 1 -json ./...` prints, one run or more joined
INVENTORY  the CSV to write
FAULTS     the CSV of faults.py
ANSWERS    the CSV of alone.py

`alone` counts the faults that no other test sees. A fault that stopped a program by a panic is
left out of it: the tests that had not ended might have seen it too. For the reasons, alone.py asked
those tests again, one at a time.
"""

import collections
import csv
import json
import re
import statistics
import sys

sys.path.insert(0, __file__.rsplit("/", 1)[0])
from faults import numbered  # noqa: E402
from verdicts import KEEP, REWRITE, VERDICTS  # noqa: E402

tests_file, times_file, inventory_file, faults_file, answers_file = sys.argv[1:]
lines = lambda name: map(json.loads, open(name, encoding="utf-8"))

# The sizes of "Software Engineering at Google", chapter 11: small stays in one process and in
# memory; medium stays on one machine, and may read the disk, start a program or a browser; large
# leaves the machine. The scope says how much a test sees fail: one package, one decision held in
# files, the parts together, or the whole in a browser.
SIZE = {
    "memory": "small",
    "disk": "medium",
    "program": "medium",
    "browser": "medium",
}


def scope(test):
    if test["reaches"] == "browser":
        return "end to end"
    if test["package"] == "cmd/generate":
        return "integration"
    if test["package"].startswith("internal/"):
        return "unit"
    if test["test"].startswith(
        (
            "TestEachChanged",
            "TestEachLicenseFault",
            "TestFilesOf",
            "TestEachStray",
            "TestGitSees",
            "TestFontsAre",
            "TestNewestRelease",
        )
    ):
        return "unit"
    if "Schema" in test["test"] or "Schemas" in test["test"]:
        return "contract"
    return "decision"


def in_words(name):
    words = re.sub(
        r"(?<=[a-z0-9])(?=[A-Z])|(?<=[A-Z])(?=[A-Z][a-z])",
        " ",
        name.removeprefix("Test"),
    ).split()
    return " ".join(
        w if w.isupper() and len(w) > 1 else w.lower() for w in words
    )


times, cases = collections.defaultdict(list), collections.defaultdict(set)
for event in lines(times_file):
    if event["Action"] in ("pass", "fail", "skip") and "Test" in event:
        key = (
            event["Package"].split("armorer/")[-1]
            + "."
            + event["Test"].split("/")[0]
        )
        if "/" in event["Test"]:
            cases[key].add(event["Test"])
        else:
            times[key].append(event["Elapsed"])

number = numbered(tests_file)
key_of = {value: key for key, value in number.items()}
sees, whole, same, cut = (collections.defaultdict(list) for _ in range(4))
for fault in csv.DictReader(open(faults_file, encoding="utf-8")):
    if fault["verdict"] != "caught" or fault["id"].startswith("H"):
        continue
    failed = {key_of[int(value)] for value in fault["tests"].split()}
    if fault["panics"]:
        for test in failed:
            cut[test].append(fault["id"])
    if fault["twin"]:
        # The same program, run twice: it counts once, but a run that no panic cut says more.
        for test in failed if not fault["panics"] else ():
            same[test].append((fault["id"], failed - {test}))
        continue
    for test in failed:
        sees[test].append(fault["id"])
        if not fault["panics"]:
            whole[test].append((fault["id"], failed - {test}))


goes = {
    name
    for name, (verdict, _) in VERDICTS.items()
    if verdict != KEEP and verdict != REWRITE
}
passes = collections.defaultdict(set)
for answer in csv.DictReader(open(answers_file, encoding="utf-8")):
    if answer["answer"] == "passes":
        passes[answer["fault"]].add(answer["test"])


def why(key):
    """Why a test stays: a fault that it alone sees, or faults that no other test sees together."""
    alone = [name for name, others in whole[key] if not others]
    if alone:
        return "only it sees " + " ".join(alone[:3])
    alone = [name for name, others in whole[key] if not others - goes]
    if alone:
        return "once the merges are done only it sees " + " ".join(alone[:3])
    left, chosen = None, []
    for name, others in sorted(
        whole[key] + same[key], key=lambda pair: len(pair[1])
    ):
        rest = others - goes if left is None else left & others
        if left is None or len(rest) < len(left):
            left, chosen = rest, [*chosen, name]
    for name in cut[key]:
        if left and left & passes[name]:
            left, chosen = left - passes[name], [*chosen, name]
    if left:
        return "its faults are all seen by " + " ".join(sorted(left)) + " too"
    return "no other test sees all of " + " ".join(chosen)


rows = []
for test in lines(tests_file):
    key = test["package"] + "." + test["test"]
    verdict, reason = VERDICTS.get(key, (KEEP, ""))
    if verdict == KEEP:
        reason = "; ".join(filter(None, [why(key), reason]))
    alone = [name for name, others in whole[key] if not others]
    rows.append(
        {
            "n": number[key],
            "package": test["package"],
            "test": test["test"],
            "at": f"{test['file']}:{test['line']}",
            "lines": test["lines"],
            "size": SIZE[test["reaches"]],
            "reaches": test["reaches"],
            "scope": scope(test),
            "cases": len(cases[key]),
            "seconds": f"{statistics.median(times[key]):.2f}",
            "proves": in_words(test["test"]),
            "faults": len(sees[key]),
            "alone": len(alone),
            "verdict": verdict,
            "reason": reason,
        }
    )
rows.sort(key=lambda row: row["n"])
unknown = set(VERDICTS) - set(number)
assert not unknown, unknown

with open(inventory_file, "w", newline="", encoding="utf-8") as file:
    writer = csv.DictWriter(file, rows[0], lineterminator="\n")
    writer.writeheader()
    writer.writerows(rows)
print(
    len(rows),
    "tests;",
    sum(row["alone"] > 0 for row in rows),
    "alone see some fault;",
)
for row in rows:
    if (
        row["verdict"] == KEEP
        and "are all seen by" in row["reason"]
        or not row["reason"]
    ):
        print("  seen whole by another:", row["test"], "|", row["reason"])
