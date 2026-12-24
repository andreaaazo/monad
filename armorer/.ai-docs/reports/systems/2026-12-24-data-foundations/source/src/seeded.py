# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import pathlib

missed = 0
for line in pathlib.Path("jobs/seeds.txt").read_text().splitlines():
    name, rule = line.split("\t")
    found = {
        f["rule"]
        for f in json.loads(pathlib.Path(f"seeds/{name}.json").read_text())[
            "out"
        ]
    }
    missed += rule not in found
    print(
        "found " if rule in found else "MISSED",
        name,
        "|",
        rule,
        "|",
        ", ".join(sorted(found - {rule})),
    )
print("missed", missed)
