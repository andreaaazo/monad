# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Takes each keyword out of the schema of the chromatic rule, one at a time, and moves each limit; prints what the tests of the schema say.

schema_faults.py COPY: COPY is the folder of a checkout of the repository with both increments, never the one of the user. The tests are built once, since the schema is read when they run. A keyword that no test misses is printed as NOTHING FAILED. GO_BIN and CHROME_BIN are those of env.sh, beside this file.
"""

import copy
import json
import os
import pathlib
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
ROOT = pathlib.Path(sys.argv[1]).resolve() / "armorer"
FILE = ROOT / "tokens/rules/chromatic.schema.json"
BINARY = pathlib.Path(tempfile.mkdtemp()) / "tokens.test"
subprocess.run(
    [
        "bash",
        str(HERE / "env.sh"),
        "go",
        "test",
        "-c",
        "-o",
        str(BINARY),
        "./tokens",
    ],
    cwd=ROOT,
    check=True,
)


def places(node, path=()):
    if isinstance(node, dict):
        for key, value in node.items():
            yield path, key, value
            if key not in ("const", "required"):
                yield from places(value, (*path, key))


def at(node, path):
    for part in path:
        node = node[part]
    return node


def fails():
    done = subprocess.run(
        [str(BINARY), "-test.run", "^TestChromaticSchema"],
        cwd=ROOT / "tokens",
        capture_output=True,
        text=True,
    )
    return sorted(
        {
            line.split()[2]
            for line in done.stdout.splitlines()
            if line.startswith("--- FAIL")
        }
    ) or ["NOTHING FAILED"]


kept = FILE.read_text()
schema = json.loads(kept)
trials = []
names = ("properties",)
for path, key, value in places(schema):
    in_names = bool(path) and path[-1] == "properties"
    if in_names:
        continue
    label = "/".join((*path, key))
    if key == "required":
        for name in value:
            edited = copy.deepcopy(schema)
            at(edited, path)[key].remove(name)
            trials.append((f"{label} without {name}", edited))
        continue
    if key in ("properties", "items"):
        continue
    edited = copy.deepcopy(schema)
    del at(edited, path)[key]
    trials.append((f"no {label}", edited))
    if isinstance(value, (int, float)) and not isinstance(value, bool):
        for factor in (0.98, 1.02) if value else ():
            edited = copy.deepcopy(schema)
            at(edited, path)[key] = (
                value * factor
                if isinstance(value, float)
                else value + (1 if factor > 1 else -1)
            )
            trials.append(
                (f"{label} is {at(edited, path)[key]}, was {value}", edited)
            )
try:
    held = 0
    for label, edited in [("nothing", schema), *trials]:
        FILE.write_text(json.dumps(edited, indent=2) + "\n")
        said = fails()
        held += said != ["NOTHING FAILED"]
        if said == ["NOTHING FAILED"]:
            print(f"{label}: NOTHING FAILED")
    print(f"{held} of {len(trials)} caught")
finally:
    FILE.write_text(kept)
