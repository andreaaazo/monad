# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Break each rule held by Armorer's own data, and run the test that holds it.

Run it as `python3 faults.py <copy of armorer>`, under a limit of memory and
time, with the pinned browser in `PATH`. A copy, since it writes the faults
there; each file takes its content back.
"""

import csv
import json
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
OWN = "$extensions io.github.andreaaazo.armorer"
FILES = {
    "light": "tokens/theme/light.tokens.json",
    "type": "tokens/type.tokens.json",
    "space": "tokens/space.tokens.json",
    "data": "tokens/data.tokens.json",
    "narrow": "tokens/medium/narrow.tokens.json",
    "slide": "tokens/medium/slide.tokens.json",
    "cover": "tokens/medium/cover.tokens.json",
    "moving": "tokens/motion/moving.tokens.json",
    "still": "tokens/motion/still.tokens.json",
    "resolver": "tokens/armorer.resolver.json",
    "readme": "README.md",
    "changelog": "CHANGELOG.md",
    "sheet": "tokens/generated/armorer.css",
    "families": "tokens/generated/chromatic.tokens.json",
    "judge": "internal/result/judge.go",
    "claim": "internal/result/claim.go",
    "ends": "internal/result/ends.go",
}
NEW = {"$description": "New.", "$value": {"unit": "rem", "value": 5.25}}
HUE = {"$description": "New.", "$value": "{primitive.neutral.20}"}
MOVES = [{"$ref": "motion/moving.tokens.json"}]
LINK = "a {\n  color: inherit;"
INVERSE = "  color: var(--color-text-inverse);\n"
FAULTS = {
    "C2 C3": ("light", "color state error $value", "{primitive.brand.primary}"),
    "C4": ("light", "color state error $value", "{primitive.brand.secondary}"),
    "C5 T36": ("type", f"type body {OWN} ink", "color.border.structure"),
    "C6": ("readme", LINK, LINK + "\n  text-decoration: none;"),
    "C7": (
        "light",
        "color state warning $value",
        "{primitive.chromatic.59.45}",
    ),
    "C12": (
        "type",
        "type strong $value fontWeight",
        "{primitive.weight.regular}",
    ),
    "C13": ("light", "color state info $value", "{primitive.chromatic.245.45}"),
    "C15": (
        "families",
        "primitive chromatic 27 47 $value components",
        [0.47, 0.25, 27],
    ),
    "C17": (
        "light",
        "color action primary hover $value",
        "{primitive.neutral.20}",
    ),
    "C21": (
        "readme",
        "background-color: var(--color-surface-highlight);",
        "background-color: var(--color-surface-raised);",
    ),
    "C22": (
        "readme",
        "border: 1px dashed var(--color-border-control);",
        "border: 1px solid var(--color-border-control);",
    ),
    "C26": (
        "type",
        "type label $value fontWeight",
        "{primitive.weight.regular}",
    ),
    "C27": ("type", f"type body {OWN} ink", "color.text.display"),
    "C29": ("light", "color text primary $value", "{primitive.neutral.60}"),
    "C30": ("light", "color focus ring $value", "{primitive.neutral.93}"),
    "C33": (
        "readme",
        "CanvasText;\n    background-color: Highlight;",
        "CanvasText;",
    ),
    "C34": ("readme", INVERSE + "  print-color-adjust: exact;\n", INVERSE),
    "C35": ("light", "color data series 2 $value", "{primitive.neutral.20}"),
    "C43": (
        "sheet",
        "@layer armorer.theme, armorer.context;",
        "@layer armorer.context, armorer.theme;",
    ),
    "C46": ("readme", "accent-color: auto;", "accent-color: red;"),
    "T13 T15": ("type", "type claim 2 $value fontSize value", 5),
    "T17": ("narrow", "type claim 3 $value fontSize value", 5),
    "T21": (
        "type",
        "type body $value fontFamily",
        "{primitive.family.literata}",
    ),
    "T23": ("type", "type body $value fontSize value", 0.875),
    "T24": ("type", "type label $value fontSize value", 0.75),
    "T25": ("space", "page measure $value value", 60),
    "T26": ("type", "type body $value lineHeight", 1.2),
    "T29": ("type", "type body $value letterSpacing value", -0.02),
    "T34": ("slide", f"type body {OWN} ink", "color.text.display"),
    "T37": ("type", f"type claim 3 {OWN} figures", "tabular"),
    "S1": ("space", "space within $value value", 0.5),
    "S2": ("space", "space next $value value", 1.5),
    "S3": ("space", "space group $value value", 3),
    "S4": ("space", "space part $value value", 6),
    "S5": ("space", "space extra", NEW),
    "S12": ("space", "window stack $value value", 80),
    "S13": ("space", f"page margin {OWN} media", ["wide", "slide"]),
    "S34": ("readme", "@media screen and (width >=", "@media (width >="),
    "M8": ("moving", "motion arrive $value duration value", 500),
    "M9": ("readme", "Product and Brand move", "Product moves"),
    "M10": ("resolver", "modifiers motion contexts reduced", MOVES),
    "M15": ("light", "color mark change $value", "{primitive.brand.secondary}"),
    "M25": ("moving", "motion leave $value duration value", 280),
    "D2 D16": (
        "judge",
        "case len(first.Runs) == 1 ||",
        "case len(first.Runs) == 0 ||",
    ),
    "D17": ("claim", "case share:", "case !share:"),
    "D21": ("light", "color data step $value", "{primitive.neutral.60}"),
    "D23": ("data", "data run thickness $value value", 0.5625),
    "D27": ("ends", "runs[:ends]", "runs[:1]"),
    "K9 K19": ("slide", "mark tie $value value", 3),
    "K11": ("cover", "type claim unclear $value fontSize value", 200),
    "K22": ("data", f"data plot height {OWN} media", ["wide", "slide"]),
    "G6": ("light", "color mark violet", HUE),
    "G7": ("changelog", "`color.mark.node`", "`color.mark.nod`"),
}


def seeded(text, place, value):
    if not text.startswith("{"):
        return text.replace(place, value, 1) if place in text else None
    document = node = json.loads(text)
    *parents, last = place.split()
    for key in parents:
        node = node[key]
    if last not in node and not isinstance(value, dict):
        return None
    node[last] = value
    return json.dumps(document, indent=2) + "\n"


def held():
    lines = (HERE / "rules.psv").read_text().splitlines()
    for row in csv.DictReader(lines, delimiter="|", skipinitialspace=True):
        cells = {key.strip(): cell.strip() for key, cell in row.items()}
        if cells["held"] == "data":
            yield cells["id"], cells["proof"].split()


def failing(root, tests, ready):
    names = "^(" + "|".join(tests) + ")$"
    if ready:
        command = [ready, f"-test.run={names}", "-test.timeout=60s"]
        where = root / "tokens"
    else:
        packages = ["./results", "./internal/result"]
        command = ["go", "test", *packages, "-count=1", f"-run={names}"]
        where = root
    said = subprocess.run(
        command, cwd=where, capture_output=True, text=True, check=False
    ).stdout
    return {line.split()[2] for line in said.splitlines() if "--- FAIL" in line}


def main():
    root = Path(sys.argv[1]).resolve()
    ready = str(root.parent / "tokens.test")
    build = ["go", "test", "-c", "-o", ready, "./tokens"]
    subprocess.run(build, cwd=root, check=True)
    rules = dict(held())
    tried = set()
    survived = 0
    for names, (name, place, value) in FAULTS.items():
        file = root / FILES[name]
        before = file.read_text()
        after = seeded(before, place, value)
        if after in {None, before}:
            sys.exit(f"{names}: nothing to break in {name}")
        tests = [test for rule in names.split() for test in rules[rule]]
        file.write_text(after)
        try:
            found = failing(
                root,
                tests,
                None if name in {"judge", "claim", "ends"} else ready,
            )
        finally:
            file.write_text(before)
        for rule in names.split():
            caught = found & set(rules[rule])
            tried.add(rule)
            survived += not caught
            print(rule, name, " ".join(sorted(caught)) or "SURVIVED", sep=" | ")
    left = " ".join(sorted(rules.keys() - tried))
    print(f"{len(tried)} rules broken, {survived} survived; not broken: {left}")


main()
