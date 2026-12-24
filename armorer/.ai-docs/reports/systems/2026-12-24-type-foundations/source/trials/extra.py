# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import re
import sys
from pathlib import Path

RUN = Path(sys.argv[1])
ROLES = {
    "table",
    "row",
    "columnheader",
    "rowheader",
    "cell",
    "heading",
    "list",
    "listitem",
    "link",
}
WIDTHS = (1440, 390, 320)
faults = 0
for page in ("contributing", "network"):
    trees = [
        [
            (each["role"], each["name"])
            for each in json.loads((RUN / f"ax-{page}-{w}.json").read_text())
            if each["role"] in ROLES
        ]
        for w in WIDTHS
    ]
    same = all(tree == trees[0] for tree in trees)
    faults += not same
    heads = sum(role == "columnheader" for role, _ in trees[0])
    print(
        f"{page}: {len(trees[0])} roles and names, {heads} column headers,",
        "the same at" if same else "FAULT, not the same at",
        ", ".join(map(str, WIDTHS)),
    )
source = Path("src/copy/CONTRIBUTING.md").read_text()
blocks = [
    "\n".join(line[len(indent) :] for line in text.rstrip("\n").split("\n"))
    for indent, kind, text in re.findall(
        r"^( *)```(\w*)\n(.*?)^ *```", source, flags=re.DOTALL | re.MULTILINE
    )
    if kind != "mermaid"
]
for w in WIDTHS:
    copied = [
        each.rstrip("\n")
        for each in json.loads((RUN / f"copy-{w}.json").read_text())
    ]
    same = copied == blocks
    faults += not same
    print(
        f"{len(copied)} commands copied at {w}: {'as written' if same else 'FAULT'}"
    )
sys.exit(faults > 0)
