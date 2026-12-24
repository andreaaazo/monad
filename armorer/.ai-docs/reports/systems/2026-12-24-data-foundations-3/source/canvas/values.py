# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""How many bold values stand over the run that gives them, on every piece: python3 values.py"""

import re
from collections import Counter
from pathlib import Path

from measure import width
from tokens import medium

HERE = Path(__file__).parent
KINDS = ("cover", "sheet", "slide")
MARK = r'<rect class="run" x="([-\d.]+)" y="[-\d.]+" width="([-\d.]+)"'
WORD = r'<text x="([-\d.]+)" y="[-\d.]+" text-anchor="(\w+)">(.*?)</text>'


def count(kind):
    out, size = Counter(), medium(kind)["type.data.size"]
    page = (HERE / f"every-{kind}.html").read_text()
    for svg in re.findall(r"<svg role.*?</svg>", page, re.DOTALL):
        runs = [tuple(map(float, m)) for m in re.findall(MARK, svg)]
        half = len(runs) // 2
        said = [
            (float(x), anchor, value[1])
            for x, anchor, words in re.findall(WORD, svg)
            if (value := re.search(r'class="value">([^<]+)', words))
        ]
        medians = re.findall(r"median ([\d.,]+)\.", svg.split(">")[0])
        for x, anchor, value in said:
            out["values"] += 1
            if half % 2 == 0:
                out["between two runs"] += 1
                continue
            wide = width(value, size, 600, ("tnum",))
            left = x if anchor == "start" else x - wide
            shared, long = max(
                (min(left + wide, at + long) - max(left, at), long)
                for index, median in enumerate(medians)
                if median == value
                for at, long in [runs[index * half + half // 2]]
            )
            over = shared >= min(long, wide) / 2
            out["over their run" if over else "beside it"] += 1
    return out


if __name__ == "__main__":
    for kind in KINDS:
        print(f"{kind}:", ", ".join(f"{n} {k}" for k, n in count(kind).items()))
