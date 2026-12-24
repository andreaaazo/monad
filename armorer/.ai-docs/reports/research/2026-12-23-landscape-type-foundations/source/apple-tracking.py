# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import sys, re, json

L = open(sys.argv[1]).read().split("\n")
out = []
on = False
for i, l in enumerate(L):
    c = [x.strip() for x in l.split("|")]
    if re.match(r"Size \(points\)", c[0]) and "racking" in l:
        if out:
            break
        on = True
        continue
    if on:
        if len(c) < 2 or not re.match(r"^\d+$", c[0]):
            break
        out.append(
            [int(c[0]), float(c[1].replace("−", "-").replace("+", "")) / 1000]
        )
json.dump(out, open(sys.argv[2], "w"))
print(len(out), out[:3], out[-3:])
