# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import itertools
import json
import os
import subprocess
import sys
from collections import Counter
from pathlib import Path

COPIES = dict(zip(("d33ba74", "1cc9e61", "now"), map(Path, sys.argv[1:4])))
CASES = Path(sys.argv[4]).resolve() / "cases.json"

NAME = "color.x"
PLACES = ("", "Added", "Changed", "Deprecated", "Fixed", "Removed")

LOST = {
    "d33ba74": "false",
    "1cc9e61": "func() bool { _, known := stands[name]; return !known }()",
    "now": "len(namesThatDoNotStand(log)) > 0",
}
PROBE = """package tokens

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestProbe(t *testing.T) {
	content, err := os.ReadFile(os.Getenv("CASES"))
	if err != nil {
		t.Fatal(err)
	}

	var logs []string
	if err := json.Unmarshal(content, &logs); err != nil {
		t.Fatal(err)
	}

	const name = "color.x"
	var said strings.Builder
	for _, log := range logs {
		stands := namesThatStand(log)
		lost := strings.Contains(log, name) && LOST
		for _, role := range []bool{true, false} {
			if lost || role != stands[name] {
				said.WriteByte('1')
			} else {
				said.WriteByte('0')
			}
		}
	}

	if err := os.WriteFile(os.Getenv("SAID"), []byte(said.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
"""


def written(releases):
    text = "# Changelog\n"
    for number, places in zip(range(len(releases), 0, -1), releases):
        text += f"\n## [{number}]\n"
        for place in places:
            text += f"\n### {place}\n" if place else ""
            text += f"\n- `{NAME}`.\n"
    return text


def by_the_doc(releases, role):
    stands = False
    lost = False
    for places in reversed(releases):
        told = "Added" in places or "Removed" in places
        lost = lost or (bool(places) and not told and not stands)
        if told:
            stands = "Removed" not in places
    return lost or role != stands


one = [()] + [(place,) for place in PLACES]
one += [pair for pair in itertools.permutations(PLACES, 2) if pair[1] != ""]
cases = [
    releases
    for count in (1, 2, 3)
    for releases in itertools.product(one, repeat=count)
    if any(releases)
]
CASES.write_text(json.dumps([written(case) for case in cases]))

said = {}
for version, copy in COPIES.items():
    probe = copy / "tokens" / "probe_test.go"
    probe.write_text(PROBE.replace("LOST", LOST[version]))
    out = CASES.with_name(f"{version}.txt")
    subprocess.run(
        ["go", "test", "-count=1", "-run", "^TestProbe$", "./tokens"],
        cwd=copy,
        check=True,
        env=dict(os.environ, CASES=str(CASES), SAID=str(out)),
        stdout=subprocess.DEVNULL,
    )
    probe.unlink()
    said[version] = [mark == "1" for mark in out.read_text()]

asked = [(case, role) for case in cases for role in (True, False)]
said["the doc"] = [by_the_doc(case, role) for case, role in asked]
assert {len(answers) for answers in said.values()} == {len(asked)}

print(
    f"{len(cases)} changelogs, each with the name a role and not: {len(asked)}"
)
for version, answers in said.items():
    print(f"refused by {version}: {sum(answers)}")

for before, after in itertools.permutations(said, 2):
    only = [
        question
        for question, a, b in zip(asked, said[before], said[after])
        if a and not b
    ]
    print(f"\nrefused by {before}, not by {after}: {len(only)}")
    shortest = sorted(only, key=lambda q: (len(q[0]), sum(map(len, q[0]))))
    for releases, role in shortest[:3]:
        shown = " over ".join(
            "+".join(place or "no heading" for place in places) or "nothing"
            for places in releases
        )
        print(f"  {shown}; {'a role' if role else 'no role'}")
