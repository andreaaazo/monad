# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

source, scratch = (pathlib.Path(path).resolve() for path in sys.argv[1:])
scratch.mkdir(parents=True, exist_ok=True)
README = "README.md"
SHEET = "tokens/generated/armorer.css"
PAGE = "tokens/testdata/browser/page.html"
SCRIPT = "tokens/testdata/browser/page.js"
TEST = "tokens/browser_test.go"
WORDS = "tokens/sheet_test.go"
PART = "@layer armorer.paper {\n  @media print {\n    .part {\n"
LAYERED = (
    '    `${asked.get("order")} @layer app { ${text} }`,\n  ].flatMap((written)'
)
KEEPS = "`@layer armorer.paper { @media print { :root,"


def swap(path, old, new):
    def change(folder):
        file = folder / path
        text = file.read_text()
        assert text.count(old) == 1, (path, old, text.count(old))
        file.write_text(text.replace(old, new))

    return change


def part(old, new):
    return swap(README, PART, PART.replace(old, new))


def out_of_its_layer(folder):
    file = folder / SHEET
    text = file.read_text()
    rule = re.search(
        r"  @media print \{\n    :root,\n.*?\n  \}\n\n", text, re.S
    )[0]
    file.write_text(
        text.replace(rule, "") + "\n@layer paper {\n" + rule.rstrip() + "\n}\n"
    )


def told(old, new):
    return swap(README, old, new)


half = swap(SCRIPT, LAYERED, "    text,\n  ].flatMap((written)")
FAULTS = {
    "control: nothing changed": [],
    "1: the ground is not kept": [
        told("      print-color-adjust: exact;\n", "")
    ],
    "1: the ground is left to the browser": [
        told(
            "      print-color-adjust: exact;",
            "      print-color-adjust: economy;",
        )
    ],
    "2: the words, no color": [
        told(
            "sets `color`, `--color-text-primary`",
            "sets `--color-text-primary`",
        )
    ],
    "2: the words, another role for the ink": [
        told(
            "sets `color`, `--color-text-primary`",
            "sets `color`, `--color-text-secondary`",
        )
    ],
    "2: the words, the states on every medium": [
        told("inside `@media screen`", "beside them")
    ],
    "3: the words, the rule before the link": [
        told("After the link, this rule", "This rule")
    ],
    "3: the layer named before the link": [
        swap(
            PAGE,
            '    <link rel="stylesheet"',
            '    <style>@layer armorer.paper;</style>\n    <link rel="stylesheet"',
        )
    ],
    "3: a rule that a part with a theme misses": [
        part(".part", ".part:not([data-theme])")
    ],
    "3: the part, in no layer": [
        part("@layer armorer.paper {", "@media all {")
    ],
    "3: the part, in the layer of the contexts": [
        part("armorer.paper", "armorer.context")
    ],
    "3: the part, in a layer of another name": [part("armorer.paper", "paper")],
    "3: the part, on every medium": [part("print", "all")],
    "3: the part, on a screen": [part("print", "screen")],
    "3: the part, another class": [part(".part", ".parts")],
    "3: the part, its children alone": [part(".part", ".part > *")],
    "3: the PDF, in no layer": [
        swap(WORDS, KEEPS, KEEPS.replace("layer armorer.paper", "media all"))
    ],
    "3: the PDF, before the contexts": [
        swap(WORDS, KEEPS, KEEPS.replace("armorer.paper", "armorer.theme"))
    ],
    "3: the PDF, the page without Brand": [
        swap(WORDS, ':root, [data-context="brand"] { ` +', ":root { ` +")
    ],
    "3 and 5: the words, another layer for the PDF": [
        told("inside `@layer armorer.paper` and", "inside `@layer paper` and")
    ],
    "5: the words, before the link": [
        told("alone: after the link,", "alone: before the link,")
    ],
    "5: the words, no light-dark()": [
        told(
            "  hold `light-dark()` in `armorer.css`.",
            "  stand in `armorer.css`.",
        )
    ],
    "5: the words, any document": [
        told("in the document of the slides alone", "in a document")
    ],
    "5: the words, no second copy": [
        told(" Copy them again when the changelog changes one.", "")
    ],
    "6: the words, on a sheet": [
        told("on paper (the choice `medium`)", "on a sheet")
    ],
    "4: half the inks written twice": [half],
    "4: and the rule of print out of its layer": [half, out_of_its_layer],
    "4: the rule of print out of its layer": [out_of_its_layer],
    "4: a section seen twice, Brand never": [
        swap(
            SCRIPT, '  "product",\n  "brand",\n', '  "product",\n  "product",\n'
        )
    ],
    "4: no count": [
        half,
        out_of_its_layer,
        swap(TEST, "len(places) != 24 ||", "len(places) > 24 ||"),
        swap(TEST, "len(layered) != 12", "len(layered) > 12"),
    ],
    "7: for colour printers alone": [part("print", "print and (color)")],
    "7: for a wide sheet alone": [part("print", "print and (min-width: 10em)")],
    "7: when the browser knows the layer": [
        part("@media print", "@supports (color: red)")
    ],
    "3: the part sets no state": [
        swap(PAGE, "        --color-state-error: rgb(1, 2, 3);\n", "")
    ],
}
for state in ("error", "info", "success", "warning"):
    line = f"      --color-state-{state}: var(--color-text-primary);\n"
    FAULTS[f"3: {state} left out"] = [told(line, "")]
    FAULTS[f"3: {state} over a colour of the product"] = [
        told(line, line.replace(";", " !important;"))
    ]
    FAULTS[f"3: {state} in the ink of the words around"] = [
        told(line, line.replace("var(--color-text-primary)", "currentcolor"))
    ]


def tried(item):
    name, changes = item
    folder = pathlib.Path(tempfile.mkdtemp(dir=scratch)) / "armorer"
    shutil.copytree(
        source, folder, ignore=shutil.ignore_patterns(".ai-docs", ".claude")
    )
    for change in changes:
        change(folder)
    test = subprocess.run(
        ["mise", "exec", "--", "go", "test", "-count=1", "./tokens"],
        cwd=folder,
        env=os.environ | {"MISE_TRUSTED_CONFIG_PATHS": str(scratch)},
        capture_output=True,
        text=True,
    )
    failed = sorted(set(re.findall(r"^--- FAIL: (\w+)", test.stdout, re.M)))
    shutil.rmtree(folder.parent)
    assert test.returncode == 0 or failed, (name, test.stdout, test.stderr)
    return name, ", ".join(failed) or "no test"


with ThreadPoolExecutor(6) as pool:
    for name, failed in pool.map(tried, FAULTS.items()):
        print(f"{name}: {failed}")
