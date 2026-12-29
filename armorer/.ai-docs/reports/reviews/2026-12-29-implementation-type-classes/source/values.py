# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: values.py <a scratch copy of the folder armorer>

Changes every value that the classes give, in the generated sheet, all at once for one medium, and
says which of them the browser test does not name. The test reports each part on its own, so one run
judges them all.
"""

import pathlib
import re
import subprocess
import sys

COPY = pathlib.Path(sys.argv[1]).resolve()
SHEET = COPY / "tokens/generated/armorer.css"
OTHER = {
    "color": "rgb(9, 9, 9)",
    "font-family": "fantasy",
    "font-size": "71px",
    "font-variant-ligatures": "no-contextual",
    "font-variant-numeric": "ordinal",
    "font-weight": "300",
    "letter-spacing": "3px",
    "line-height": "7",
    "overflow-wrap": "anywhere",
    "text-box": "trim-start ex text",
    "text-wrap-style": "pretty",
}
READ = {"text-box": ("text-box-trim", "text-box-edge")}
WHOLE = SHEET.read_text()
QUERIES = ("", "@media screen and (width < 75rem)", "@media print")


def seeded(query):
    lines, medium, classes, scope, faults = [], "", [], "", []
    for line in WHOLE.splitlines(keepends=True):
        bare = line.strip()
        if bare.startswith("@media"):
            medium = bare.removesuffix(" {")
        elif re.match(r"  [.:@\[]", line):
            medium = "" if not line.startswith("    ") else medium
        if bare.endswith("{") and not bare.startswith("@media"):
            scope = "".join(re.findall(r"@scope \((.*?)\) \{ ", bare))
            classes = re.findall(r"\.(type-[a-z0-9-]+)", bare)
            inner = ":is(" in bare
        found = re.match(r"^(\s+)([a-z-]+): (.*);$", line)
        if found and classes and medium == query and found[2] in OTHER:
            name = "inside " + classes[-1] if inner else classes[0]
            faults.append((name, scope, found[2]))
            line = f"{found[1]}{found[2]}: {OTHER[found[2]]};\n"
        lines.append(line)
    return "".join(lines), faults


for query in QUERIES:
    text, faults = seeded(query)
    SHEET.write_text(text)
    output = subprocess.run(
        [
            "mise",
            "exec",
            "--",
            "go",
            "test",
            "-timeout",
            "60s",
            "-run",
            "InEveryCombination",
            "./tokens",
        ],
        cwd=COPY,
        capture_output=True,
        text=True,
        check=False,
    ).stdout
    SHEET.write_text(WHOLE)
    parts = set(re.findall(r": (\.\S+ [a-z-]+) is ", output))
    inside = {
        "inside type-code": [".named"],
        "inside type-strong": [".counted", ".stressed"],
    }
    missed = []
    for name, scope, part in faults:
        wanted = [
            f"{at} {read}"
            for at in inside.get(name, ["." + name])
            for read in READ.get(part, (part,))
        ]
        if not any(one in parts for one in wanted):
            missed.append(f"{name} {scope} {part}")
    titles = output.count(": a title is ")
    print(
        f"{query or 'the screen'}: {len(faults)} values changed, not named: {missed or 'none'}; titles named {titles}"
    )
