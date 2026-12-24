# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

STATES = ("rest", "hover", "pressed")


def judge(folder, jobs):
    found = {}
    for job in jobs:
        for name, seen in json.loads(
            (folder / f"{job['name']}.json").read_text()
        ).items():
            found.setdefault((job["of"], name), {})[job["state"]] = seen
    bad = []
    for (of, name), states in sorted(found.items()):
        for i, a in enumerate(STATES):
            for b in STATES[i + 1 :]:
                if states[a]["form"] == states[b]["form"]:
                    bad.append(
                        f"{of} {name}: {a} and {b} have one form, {states[a]['form']}"
                    )
                if states[a]["size"] != states[b]["size"]:
                    bad.append(
                        f"{of} {name}: {a} and {b} differ in size, "
                        f"{states[a]['size']} and {states[b]['size']}"
                    )
    return bad, len(found)


def main():
    jobs = json.loads(Path(sys.argv[1]).read_text())
    bad, seen = judge(Path(sys.argv[2]), jobs)
    for line in bad:
        print("FAIL", line)
    if "planted" in sys.argv[3:]:
        want = {
            (job["of"], word) for job in jobs for word in job.get("expect", [])
        }
        missed = [
            (of, word)
            for of, word in sorted(want)
            if not any(b.startswith(f"{of} ") and word in b for b in bad)
        ]
        print(f"{len(want) - len(missed)} caught of {len(want)}", *missed)
        sys.exit(bool(missed))
    print(f"{len(bad)} failed, {seen} controls in 3 states")
    sys.exit(bool(bad))


if __name__ == "__main__":
    main()
