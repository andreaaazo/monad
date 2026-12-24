# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import collections
import json
import pathlib
import sys

total = collections.Counter()
for path in sorted(pathlib.Path(sys.argv[1]).glob("*.json")):
    data = json.loads(path.read_text())
    for fault in data["out"]:
        total[fault["rule"]] += 1
        print(
            path.stem,
            "|",
            fault["rule"],
            "|",
            (fault["where"] or "")[:60],
            "|",
            fault["what"],
        )
names = {
    j["name"]
    for p in pathlib.Path("jobs").glob("c*.json")
    for j in json.loads(p.read_text())
}
seen = {p.stem for p in pathlib.Path(sys.argv[1]).glob("*.json")}
print("not run:", sorted(names - seen) or "none")
print(
    len(list(pathlib.Path(sys.argv[1]).glob("*.json"))),
    "pages",
    dict(total) or "no fault",
)
