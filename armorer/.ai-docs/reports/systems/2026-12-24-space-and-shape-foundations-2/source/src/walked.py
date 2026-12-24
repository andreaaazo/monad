# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

failed = 0
for path in sorted(Path(sys.argv[1]).glob("*.json")):
    stops = json.loads(path.read_text())
    bad = []
    for stop in stops:
        if stop["page"]:
            continue
        by_key = "key" in stop["after"]
        if not stop["seen"]:
            bad.append(f"the focus is on something not seen: {stop['on']}")
        if by_key and not stop["ring"]:
            bad.append(f"no ring: {stop['on']}")
    chosen = {json.dumps(stop["chosen"]) for stop in stops}
    if "blank" in path.stem and len(chosen) > 1:
        bad.append(f"a click on a blanked group chose: {chosen}")
    failed += bool(bad)
    print(f"{'FAIL' if bad else 'ok  '} {path.stem}")
    for stop in stops:
        if "-v" in sys.argv:
            print(
                "      ",
                list(stop["after"].values())[0],
                "->",
                stop["on"],
                "| menu" if stop["menu"] else "",
                stop["chosen"][1:] if "blank" in path.stem else "",
            )
    for line in bad:
        print("       " + line)
print(f"{failed} failed")
sys.exit(bool(failed))
