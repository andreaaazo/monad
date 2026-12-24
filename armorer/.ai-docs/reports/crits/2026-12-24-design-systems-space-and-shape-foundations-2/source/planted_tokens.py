# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import subprocess
import sys
from pathlib import Path

ROOT = Path(sys.argv[1])
OWN = "io.github.andreaaazo.armorer"
BASE = "tokens/space.tokens.json"
NARROW = "tokens/medium/narrow.tokens.json"


def value(group, token, number):
    def change(body):
        held = body[group][token]
        if isinstance(held["$value"], dict):
            held["$value"]["value"] = number
        else:
            held["$value"] = number

    return change


def wrong_type(body):
    body["space"]["next"]["$type"] = "number"


def unknown_medium(body):
    body["page"]["names"]["$extensions"][OWN]["media"].append("slyde")


FAULTS = (
    ("space.next typed as a number", BASE, wrong_type),
    ("an unknown medium, slyde", BASE, unknown_medium),
    ("window.stack at 5 rem", BASE, value("window", "stack", 5)),
    ("window.wide at 80 rem", BASE, value("window", "wide", 80)),
    ("edge.gap at 0", BASE, value("edge", "gap", 0)),
    ("a narrow measure of 60 rem", NARROW, value("page", "measure", 60)),
)
for name, file, change in FAULTS:
    path = ROOT / file
    kept = path.read_text()
    body = json.loads(kept)
    change(body)
    path.write_text(json.dumps(body))
    done = subprocess.run(
        [sys.executable, "src/relations.py"],
        cwd=ROOT,
        capture_output=True,
        text=True,
        check=False,
    )
    path.write_text(kept)
    print(done.returncode, name, "|", done.stdout.splitlines()[0])
