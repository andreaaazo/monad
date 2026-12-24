# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Printed pages, read back from their PDF: python3 -I check_print.py <expect.json> <pdf>..."""

import html
import json
import re
import subprocess
import sys
from pathlib import Path

MARGIN = 36
"""48 CSS pixels, in points."""


def words(pdf):
    text = subprocess.run(
        ["pdftotext", "-bbox", pdf, "-"],
        capture_output=True,
        check=True,
        text=True,
    ).stdout
    for page in re.findall(r"<page .*?</page>", text, re.S):
        width, height = map(
            float,
            re.search(r'width="([\d.]+)" height="([\d.]+)"', page).groups(),
        )
        yield (
            width,
            height,
            [
                (*map(float, found[:4]), html.unescape(found[4]))
                for found in re.findall(
                    r'<word xMin="([\d.]+)" yMin="([\d.]+)" xMax="([\d.]+)" yMax="([\d.]+)">(.*?)</word>',
                    page,
                )
            ],
        )


def faults_of(pdf, rows):
    faults, places = [], {}
    pages = list(words(pdf))
    for i, (width, height, found) in enumerate(pages, 1):
        said = " ".join(word for *_, word in found)
        for left, _, right, bottom, word in found:
            if (
                left < MARGIN - 1
                or right > width - MARGIN + 1
                or bottom > height - 20
            ):
                faults.append(f"page {i}: inside the margins: {word}")
        lines = {}
        for _, top, _, bottom, word in found:
            lines.setdefault(round((top + bottom) / 4), []).append(word)
        held = [
            row["measure"]
            for row in rows
            if any(
                all(c["value"] in line for c in row["cells"])
                for line in lines.values()
            )
        ]
        for measure in held:
            places.setdefault(measure, i)
        if held and not re.search(r"Measure .*disko default.*Difference", said):
            faults.append(
                f"page {i}: the head of a table on each sheet: missing"
            )
    faults += [
        f"every row is printed: {row['measure']}"
        for row in rows
        if row["measure"] not in places
    ]
    return len(pages), faults


wanted = [
    row
    for figure in json.loads(Path(sys.argv[1]).read_text())["sheet"]["figures"]
    if figure["form"] == "table"
    for row in figure["rows"]
]
for pdf in sys.argv[2:]:
    sheets, found = faults_of(pdf, wanted)
    said = " | ".join(
        [f"{sheets} sheets, {len(wanted)} rows, {len(found)} faults", *found]
    )
    print(f"{Path(pdf).stem}: {said}")
