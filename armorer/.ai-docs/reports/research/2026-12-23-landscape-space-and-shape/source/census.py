# SPDX-FileCopyrightText: 2026 Andrea Zorzi
# SPDX-License-Identifier: AGPL-3.0-or-later
import collections
import pathlib
import re
import sys

LINE = 28
FILES = ("evidence.html", "product.html", "route.css")
SPACE = re.compile(
    r"(?<![-\w])(margin(?:-\w+)*|padding(?:-\w+)*|gap|row-gap|column-gap|top|right|bottom|left)\s*:\s*([^;}\"]+)"
)
LENGTH = re.compile(r"(?<![\w.#-])-?(\d*\.?\d+)(px|rem)")


def values(folder):
    for name in FILES:
        text = re.sub(
            r"/\*[\s\S]*?\*/|<!--[\s\S]*?-->", "", (folder / name).read_text()
        )
        for prop, declared in SPACE.findall(text):
            for number, unit in LENGTH.findall(declared):
                size = round(float(number) * (16 if unit == "rem" else 1), 2)
                if size:
                    vertical = prop.startswith("margin") or prop == "row-gap"
                    yield (
                        name,
                        "margins and row gaps"
                        if vertical
                        else "paddings, column gaps, offsets",
                        size,
                    )


def report(label, sizes):
    quarter = [s for s in sizes if s % (LINE / 4) == 0]
    four = [s for s in sizes if s % 4 == 0]
    both = [s for s in sizes if s % LINE == 0]
    neither = [s for s in sizes if s % (LINE / 4) and s % 4]
    print(
        f"{label}: {len(sizes)} values, {len(quarter)} quarters of the line, {len(four)} multiples of 4, {len(both)} both, {len(neither)} neither"
    )


found = list(values(pathlib.Path(sys.argv[1]) / "C"))
report("route C", [s for _, _, s in found])
for index in (0, 1):
    for key in sorted({row[index] for row in found}):
        report(f"  {key}", [row[2] for row in found if row[index] == key])
print(sorted(collections.Counter(s for _, _, s in found).items()))
