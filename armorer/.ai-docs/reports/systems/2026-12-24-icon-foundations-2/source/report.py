# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import glob, json
from collections import Counter

load = lambda path: json.load(open(path))
short = lambda path: path.split("/")[-1][:-5]
print("The target, on the two pages")
for f in sorted(glob.glob("out/target-*.json")):
    d = load(f)
    print(
        f"  {short(f)[7:]}: {d['icons']} icons, {len(d['faults'])} faults, alone: {', '.join(d['alone']) or 'none'}",
        *d["faults"],
    )
print("The page of seeded faults")
for browser in ("", "ff-"):
    seen = load(f"out/{browser}faults-seen.json")["faults"]
    for name in load("out/faults.json"):
        got = [s.split(": ")[0] for s in seen if s.endswith(": " + name)]
        print(
            f"  {'Firefox ' if browser else 'Chromium'} {'seen  ' if got else 'MISSED'} {name}: {', '.join(got)}"
        )
print("The tie: widths of 60 to 460 px at which the icon leaves its word")
for f in sorted(glob.glob("out/*tie-*.json")):
    print(
        f"  {short(f)}:",
        "; ".join(
            f"{k} {v['torn']}"
            + (f" ({v['from']} to {v['to']})" if v["torn"] else "")
            for k, v in load(f).items()
        ),
    )
print("The header of Product, in px of the window, from 240 to 1440")
for text in (100, 200):
    print(
        f"  text at {text}%:",
        "; ".join(
            f"{k} " + ", ".join(f"{a} to {b}" for a, b in v)
            for k, v in load(f"out/row-{text}.json").items()
        ),
    )
print("On paper: the four inks and that of the text")
kinds = Counter()
for f in sorted(glob.glob("out/paper-*.json")):
    d = load(f)
    one = {i.split(" ", 1)[1] for i in d["inks"]} == {d["text"]}
    kinds[("print" in f, "one ink" if one else "in colour")] += 1
for (paper, how), n in sorted(kinds.items()):
    print(f"  {'printed' if paper else 'on a screen'}, {how}: {n}")
