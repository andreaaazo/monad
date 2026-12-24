# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import subprocess
import sys
from pathlib import Path

ROLES = Path("cmd/matrix/roles.json")
KEPT = ROLES.read_text()
KNOWN = ("sheet|label|",)
SEEDS = {
    "the title of a slide in primary": lambda d: d["media"]["slide"][
        "title"
    ].__setitem__(3, "primary"),
    "a label of 14 px": lambda d: d["media"]["window"]["label"].__setitem__(
        0, 14
    ),
    "strong at 500 on a sheet": lambda d: d["roles"]["strong"].update(
        weight=500
    ),
}


def run() -> list[str]:
    said = subprocess.run(
        [sys.argv[1], "matrix"],
        capture_output=True,
        text=True,
        check=True,
    ).stdout.splitlines()
    return [
        line
        for line in said
        if ("MISSES" in line or "OVER" in line or "is not that" in line)
        and not line.startswith(KNOWN)
    ]


taken = len(run())
print(taken, "misses but those of label on a sheet")
try:
    for name, change in SEEDS.items():
        data = json.loads(KEPT)
        change(data)
        ROLES.write_text(json.dumps(data))
        found = run()
        taken += not found
        print("refused" if found else "TAKEN", f"{name}: {found[:1]}")
finally:
    ROLES.write_text(KEPT)
sys.exit(taken > 0)
