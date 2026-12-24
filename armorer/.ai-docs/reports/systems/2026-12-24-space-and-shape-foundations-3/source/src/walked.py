# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

PLANTED = (
    {
        job["name"]: job["expect"]
        for job in json.loads(Path(sys.argv[2]).read_text())
    }
    if len(sys.argv) > 2
    else {}
)
failed = missed = 0
for path in sorted(Path(sys.argv[1]).glob("*.json")):
    stops = json.loads(path.read_text())
    bad = []
    for stop in stops:
        if stop["page"]:
            continue
        by_key = "key" in stop["after"]
        if not stop["seen"]:
            bad.append(f"the focus is on something not seen: {stop['on']}")
        if by_key and not stop["view"]:
            bad.append(f"the focus is out of sight: {stop['on']}")
        if by_key and not stop["ring"]:
            bad.append(f"no ring: {stop['on']}")
    chosen = {json.dumps(stop["chosen"]) for stop in stops}
    if "blank" in path.stem and len(chosen) > 1:
        bad.append(f"a click on a blanked group chose: {chosen}")
    if path.stem in PLANTED:
        caught = any(line.startswith(PLANTED[path.stem]) for line in bad)
        missed += not caught
        print(f"{'caught' if caught else 'MISSED'} {path.stem}: {bad[:1]}")
        continue
    failed += bool(bad)
    print(f"{'FAIL' if bad else 'ok  '} {path.stem}")
    for line in bad:
        print("       " + line)
if PLANTED:
    print(f"{len(PLANTED) - missed} caught of {len(PLANTED)}")
else:
    print(f"{failed} failed")
sys.exit(bool(failed or missed))
