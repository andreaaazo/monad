# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Check that each rule of the inventory has one home, and count the homes."""

import sys
from collections import Counter, defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
RULES = HERE.parents[2] / "plans/2026-12-25-usage-rules/source/rules.psv"


def rows(path):
    lines = path.read_text().splitlines()
    names = [name.strip() for name in lines[0].split(" | ")]
    for line in lines[1:]:
        cells = [cell.strip() for cell in line.split(" | ")]
        yield dict(zip(names, cells, strict=True))


def main():
    known = {rule["id"]: rule for rule in rows(RULES)}
    homes = [
        (row["home"], row["increment"], one)
        for row in rows(HERE / "homes.psv")
        for one in row["rules"].split()
    ]
    times = Counter(one for _, _, one in homes)
    wrong = {one for one in known.keys() | times.keys() if times[one] != 1}
    if wrong or times.keys() - known.keys():
        sys.exit(f"not one home each: {sorted(wrong)}")
    table = defaultdict(Counter)
    for home, when, _ in homes:
        table[home][when] += 1
        table[home]["all"] += 1
    for home, count in table.items():
        print(f"{home} | {count['all']} | {dict(count)}")
    print(f"{len(homes)} rules, one home each")
    for name, whens in (("increment 1", {"1"}), ("all", set("1234567-"))):
        held = Counter(
            known[one]["held"] for _, when, one in homes if when in whens
        )
        print(f"what holds the rules of {name}: {dict(held)}")


if __name__ == "__main__":
    main()
