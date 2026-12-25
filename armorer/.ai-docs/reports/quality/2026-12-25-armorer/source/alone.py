# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Where a panic hid what a test would have said of a fault, ask that test alone.

python3 alone.py COPY ANSWERS SECONDS RESULTS...

For each test whose faults, those with no panic, are all seen by another one too, take the faults
that ended in a panic and run the other test alone on each, until one passes: that fault tells the
two apart. ANSWERS is the CSV it adds to, for inventory.py to read. It prints what no fault tells apart.
"""

import collections
import csv
import json
import os
import subprocess
import sys
import tempfile
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from faults import short  # noqa: E402
from run import judge  # noqa: E402
from verdicts import KEEP, VERDICTS  # noqa: E402

copy, answers, budget = sys.argv[1], sys.argv[2], float(sys.argv[3])
module, began = os.path.join(copy, "armorer"), time.time()
goes = {
    name
    for name, (verdict, _) in VERDICTS.items()
    if verdict in ("merge", "remove")
}
faults, whole, cut = (
    {},
    collections.defaultdict(list),
    collections.defaultdict(list),
)
for name in sys.argv[4:]:
    for fault in map(json.loads, open(name, encoding="utf-8")):
        if fault["verdict"] != "caught" or fault["id"][0] == "H":
            continue
        faults[fault["id"]] = fault
        failed = {short(test) for test in fault["failed"]}
        for test in failed:
            (cut if fault["panics"] else whole)[test].append(
                (fault["id"], failed - {test} - goes)
            )
known = {}
if os.path.exists(answers):
    rows = csv.DictReader(open(answers, encoding="utf-8"))
    known = {(row["fault"], row["test"]): row["answer"] for row in rows}
else:
    with open(answers, "w", encoding="utf-8") as file:
        file.write("fault,test,answer\n")


def ask(name, test):
    if (name, test) in known:
        return known[name, test]
    fault, (package, test_name) = faults[name], test.rsplit(".", 1)
    path = os.path.join(module, fault["file"])
    content = open(path, "rb").read()
    assert content[fault["start"] : fault["end"]].decode() == fault["old"]
    with tempfile.TemporaryDirectory() as folder:
        changed, overlay = (
            os.path.join(folder, "x.go"),
            os.path.join(folder, "overlay.json"),
        )
        with open(changed, "wb") as file:
            file.write(
                content[: fault["start"]]
                + fault["new"].encode()
                + content[fault["end"] :]
            )
        with open(overlay, "w") as file:
            json.dump({"Replace": {path: changed}}, file)
        go = [
            "nice",
            "-n",
            "19",
            "mise",
            "exec",
            "--",
            "go",
            "test",
            "-vet=off",
            "-json",
            "-p",
            "4",
        ]
        only = [
            "-timeout",
            "60s",
            "-overlay",
            overlay,
            "-run",
            f"^{test_name}$",
            "./" + package,
        ]
        ran = subprocess.run(
            [*go, *only], cwd=module, capture_output=True, text=True
        )
    built, failed, stopped = judge(ran.stdout)
    assert built, ran.stdout[-400:]
    known[name, test] = "sees" if failed or stopped else "passes"
    with open(answers, "a") as file:
        file.write(f"{name},{test},{known[name, test]}\n")
    return known[name, test]


for test in sorted(set(whole) | set(cut)):
    if test in goes:
        continue
    left = None
    for _, others in whole[test]:
        left = others if left is None else left & others
    # With no whole run at all, the tests that failed in every cut run are the ones to ask.
    if left is None:
        left = set.intersection(*(others for _, others in cut[test]))
    for name, others in cut[test]:
        for other in sorted(left):
            if (
                other not in others
                and time.time() - began < budget
                and ask(name, other) == "passes"
            ):
                left = left - {other}
        if not left:
            break
    if left:
        print(test, "<=", *sorted(left))
print(round(time.time() - began), "s", len(known), "answers")
