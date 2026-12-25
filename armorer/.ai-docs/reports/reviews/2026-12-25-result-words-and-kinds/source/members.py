# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Let into each record of the schema a member that only another one has, and say who sees it.

members.py <a copy of armorer> <go> <part> <parts>

The member keeps the rules that it has where it belongs. It writes in the copy, and puts the schema
back. Each run has a ceiling of memory and of time.
"""

import copy
import json
import pathlib
import subprocess
import sys

CEILING = (
    "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 "
    "timeout 120 nice"
).split()
RECORDS = (
    ("things", "outcomes", "pairs", "answers"),
    ("thing", "measured", "answered"),
)


def main() -> None:
    """Try the members of one part."""
    root, go = pathlib.Path(sys.argv[1]), sys.argv[2]
    part, parts = int(sys.argv[3]), int(sys.argv[4])
    file = root / "results/result.schema.json"
    text = file.read_text("utf-8")
    whole = json.loads(text)
    tried = []
    for names in RECORDS:
        known = {}
        for name in names:
            for member, rules in whole["definitions"][name][
                "properties"
            ].items():
                known.setdefault(member, rules)
        tried += [
            (name, member, rules)
            for name in names
            for member, rules in known.items()
            if member not in whole["definitions"][name]["properties"]
        ]
    for name, member, rules in tried[part::parts]:
        faulty = copy.deepcopy(whole)
        faulty["definitions"][name]["properties"][member] = rules
        try:
            file.write_text(json.dumps(faulty), "utf-8")
            run = subprocess.run(
                [
                    *CEILING,
                    go,
                    "test",
                    "-count=1",
                    "-timeout",
                    "60s",
                    "./results",
                ],
                cwd=root,
                capture_output=True,
                check=False,
            )
        finally:
            file.write_text(text, "utf-8")
        print(
            f"{name} takes {member}: {'seen' if run.returncode else 'NOT SEEN'}",
            flush=True,
        )


main()
