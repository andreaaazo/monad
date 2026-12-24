# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import json
import sys
from pathlib import Path

READER = "reader" in sys.argv[1:]
RATIO = 1 if READER else 2
ROUNDING = 0.5
LEVELS = 3
ALLOWED = json.loads((Path(__file__).parent / "allowed.json").read_text())
LISTS = (
    "answers",
    "apart",
    "backwards",
    "bare",
    "covered",
    "cut",
    "faults",
    "frames",
    "inks",
    "long",
    "lost",
    "margins",
    "missing",
    "moved",
    "over",
    "overflow",
    "pale",
    "round",
    "rules",
    "shadows",
    "steps",
    "targets",
    "unlisted",
)


KEYS = (
    *LISTS,
    "declared",
    "gap",
    "group",
    "levels",
    "over the margin of the sheet by",
    "the bar starts",
    "the names end at",
    "wider than the window by",
)
OF_THE_READER = ("declared", "steps")


def known(gap, steps):
    held = [*steps, *(g["gap"] for g in ALLOWED["gaps"])]
    return any(abs(gap - step) <= ROUNDING for step in held)


def judge(got):
    bad = [
        f"group {g['name']}: {g['inner']} inside, {g['outer']} to {g['near']}"
        for g in got["groups"]
        if g["inner"] > ROUNDING
        and g["outer"] is not None
        and g["outer"] < RATIO * g["inner"] - ROUNDING
    ]
    if got["depth"] > LEVELS:
        bad.append(f"levels: {got['depth']}")
    keys = (*LISTS, "declared")
    bad += [
        f"{key}: {x}"
        for key in keys
        for x in got[key]
        if not (READER and (key in OF_THE_READER or x.startswith("a line of")))
    ]
    if not READER:
        bad += [
            f"gap {g['gap']}: {x}"
            for g in got["gaps"]
            if not known(g["gap"], got["set"])
            for x in g["where"]
        ]
    if got["wide"] > 0:
        bad.append(f"wider than the window by {got['wide']}")
    if len(got["seam"]) > 1:
        bad.append(f"the names end at {got['seam']}")
    if got["bar"] and got["bar"][0] != 0:
        bad.append(f"the bar starts {got['bar'][0]} from the margin")
    if got["leftOnSheet"] is not None and got["leftOnSheet"] < 0:
        bad.append(f"over the margin of the sheet by {-got['leftOnSheet']}")
    return bad


def main():
    paths = sorted(Path(sys.argv[1]).glob("*.json"))
    if not paths:
        sys.exit("no measure to judge")
    failed = 0
    for path in paths:
        got = json.loads(path.read_text())
        bad = judge(got)
        failed += bool(bad)
        print(
            f"{'FAIL' if bad else 'ok  '} {path.stem}: {len(got['groups'])} groups"
        )
        for line in bad:
            print("       " + line)
    print(f"{failed} failed of {len(paths)}")
    sys.exit(bool(failed))


if __name__ == "__main__":
    main()
