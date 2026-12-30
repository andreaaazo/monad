# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Usage: faults.py <the folder armorer> <a scratch folder>

Lays the patch beside this file on two copies of armorer, plants one fault at a time, two copies at
once, and prints the tests that fail: none means that nothing sees the fault. It wants the Go of
mise.toml in PATH: mise exec -- python3 faults.py ...
"""

import pathlib
import re
import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor

ARMORER, SCRATCH = (pathlib.Path(a).resolve() for a in sys.argv[1:3])
PATCH = pathlib.Path(__file__).resolve().parent / "alpha.patch"
WORDS = "TestViews|TestThePage|TestChangelog"
FAULTS = [
    ("none", "internal/dtcg/color.go", "", ""),
    ("no fault in the words", "CHANGELOG.md", "", ""),
    (
        "alpha read again as unsupported",
        "internal/dtcg/color.go",
        'case memberAlpha, memberComponents, memberSpace:\n\t\tcase "hex":',
        'case memberComponents, memberSpace:\n\t\tcase "alpha", "hex":',
    ),
    (
        "alpha < 0 -> <= 0",
        "internal/dtcg/color.go",
        "case alpha < 0, alpha > 1:",
        "case alpha <= 0, alpha > 1:",
    ),
    (
        "alpha > 1 -> >= 1",
        "internal/dtcg/color.go",
        "case alpha < 0, alpha > 1:",
        "case alpha < 0, alpha >= 1:",
    ),
    (
        "below 0 taken",
        "internal/dtcg/color.go",
        "case alpha < 0, alpha > 1:",
        "case alpha > 1:",
    ),
    (
        "above 1 taken",
        "internal/dtcg/color.go",
        "case alpha < 0, alpha > 1:",
        "case alpha < 0:",
    ),
    (
        "0 taken",
        "internal/dtcg/color.go",
        "case alpha == 0, alpha == 1:",
        "case alpha == 1:",
    ),
    (
        "1 taken",
        "internal/dtcg/color.go",
        "case alpha == 0, alpha == 1:",
        "case alpha == 0:",
    ),
    (
        "range as unsupported",
        "internal/dtcg/color.go",
        "reader.faults.add(Range, spot.path(), string(value))",
        "reader.faults.add(Unsupported, spot.path(), string(value))",
    ),
    (
        "alpha lost by the reader",
        "internal/dtcg/color.go",
        "Translucent{Color: color, Alpha: reader.readAlpha(path, alpha)}",
        "Translucent{Color: color, Alpha: 0*reader.readAlpha(path, alpha)}",
    ),
    (
        "translucent read as whole",
        "internal/dtcg/color.go",
        "\treturn reading{value: Translucent{Color: color, Alpha: reader.readAlpha(path, alpha)}}",
        "\treader.readAlpha(path, alpha)\n\n\treturn reading{value: color}",
    ),
    (
        "whole has alpha 0",
        "internal/dtcg/color.go",
        "Translucent{Color: whole, Alpha: 1}, true",
        "Translucent{Color: whole, Alpha: 0}, true",
    ),
    (
        "WithAlpha refuses a translucent",
        "internal/dtcg/color.go",
        "\tshown, isTranslucent := value.(Translucent)\n\n\treturn shown, isTranslucent",
        "\treturn Translucent{}, false",
    ),
    (
        "css writes no alpha",
        "internal/css/css.go",
        "if color.Alpha != 1 {",
        "if false {",
    ),
    (
        "css writes alpha always",
        "internal/css/css.go",
        "if color.Alpha != 1 {",
        "if true {",
    ),
    (
        "css slash lost",
        "internal/css/css.go",
        '" / " + number(color.Alpha)',
        '" " + number(color.Alpha)',
    ),
    (
        "css does not skip it",
        "internal/css/values.go",
        "case dtcg.Color, dtcg.Translucent, dtcg.Typography:",
        "case dtcg.Color, dtcg.Typography:",
    ),
    (
        "css reads whole colors alone",
        "internal/css/css.go",
        "color, isColor := dtcg.WithAlpha(token.Value)\n\t\tif !isColor {\n\t\t\tcontinue",
        "whole, isColor := token.Value.(dtcg.Color)\n\t\tcolor := dtcg.Translucent{Color: whole, Alpha: 1}\n\t\tif !isColor {\n\t\t\tcontinue",
    ),
    (
        "views no alpha",
        "internal/views/views.go",
        "if exact.Alpha != 1 {",
        "if false {",
    ),
    (
        "views alpha always",
        "internal/views/views.go",
        "if exact.Alpha != 1 {",
        "if true {",
    ),
    (
        "views whole alone",
        "internal/views/views.go",
        "if exact, isColor := dtcg.WithAlpha(value); isColor {",
        "if whole, isColor := value.(dtcg.Color); isColor {\n\t\texact := dtcg.Translucent{Color: whole, Alpha: 1}",
    ),
    (
        "views alpha of 1 - alpha",
        "internal/views/views.go",
        "form.Alpha = &exact.Alpha",
        "through := 1 - exact.Alpha\n\t\tform.Alpha = &through",
    ),
    (
        "views take a translucent ink",
        "internal/views/views.go",
        "(!isColor || ink.Alpha != nil)",
        '(!isColor || ink.Hex == "")',
    ),
    (
        "views member renamed",
        "internal/views/views.go",
        '`json:"alpha,omitzero"`',
        '`json:"opacity,omitzero"`',
    ),
    (
        "views omitzero lost",
        "internal/views/views.go",
        '`json:"alpha,omitzero"`',
        '`json:"alpha"`',
    ),
    (
        "roles no alpha",
        "internal/roles/roles.go",
        "if exact.Alpha != 1 {",
        "if false {",
    ),
    (
        "roles alpha always",
        "internal/roles/roles.go",
        "if exact.Alpha != 1 {",
        "if true {",
    ),
    (
        "roles whole alone",
        "internal/roles/roles.go",
        "exact, isColor := dtcg.WithAlpha(token.Value)",
        "whole, isColor := token.Value.(dtcg.Color)\n\t\texact := dtcg.Translucent{Color: whole, Alpha: 1}",
    ),
    (
        "ramp takes a translucent",
        "internal/ramp/generate.go",
        "color, isColor := ends[0].Value.(dtcg.Color)",
        "exact, isColor := dtcg.WithAlpha(ends[0].Value)\n\tcolor := exact.Color",
    ),
    (
        "contrast takes a translucent",
        "internal/contrast/pairs.go",
        "if color, isColor := token.Value.(dtcg.Color); isColor {\n\t\t\tcolors[token.Path] = color",
        "if color, isColor := dtcg.WithAlpha(token.Value); isColor {\n\t\t\tcolors[token.Path] = color.Color",
    ),
    (
        "css takes a translucent ink",
        "internal/css/styles.go",
        "_, isColor := token.Value.(dtcg.Color)",
        "_, isColor := dtcg.WithAlpha(token.Value)",
    ),
    (
        "write takes a translucent: refused as it is read back",
        "internal/dtcg/write.go",
        "\t\tcolor, isColor := token.Value.(Color)",
        "\t\texact, isColor := WithAlpha(token.Value)\n\t\tcolor := exact.Color",
    ),
    (
        "schema: 0 taken",
        "tokens/armorer.views.schema.json",
        '"exclusiveMaximum": 1,\n          "exclusiveMinimum": 0,\n          "type": "number"',
        '"exclusiveMaximum": 1,\n          "minimum": 0,\n          "type": "number"',
    ),
    (
        "schema: no least",
        "tokens/armorer.views.schema.json",
        '"exclusiveMaximum": 1,\n          "exclusiveMinimum": 0,\n          "type": "number"',
        '"exclusiveMaximum": 1,\n          "type": "number"',
    ),
    (
        "schema: least 0.001",
        "tokens/armorer.views.schema.json",
        '"exclusiveMaximum": 1,\n          "exclusiveMinimum": 0,\n          "type": "number"',
        '"exclusiveMaximum": 1,\n          "exclusiveMinimum": 0.001,\n          "type": "number"',
    ),
    (
        "schema: no type",
        "tokens/armorer.views.schema.json",
        '"exclusiveMaximum": 1,\n          "exclusiveMinimum": 0,\n          "type": "number"',
        '"exclusiveMaximum": 1,\n          "exclusiveMinimum": 0',
    ),
    (
        "schema: another member closed out",
        "tokens/armorer.views.schema.json",
        '"alpha": {',
        '"alfa": {',
    ),
    (
        "schema: no most",
        "tokens/armorer.views.schema.json",
        '"exclusiveMaximum": 1,\n',
        "",
    ),
    (
        "schema: 1 taken",
        "tokens/armorer.views.schema.json",
        '"exclusiveMaximum": 1,',
        '"maximum": 1,',
    ),
    (
        "schema: most 0.999",
        "tokens/armorer.views.schema.json",
        '"exclusiveMaximum": 1,',
        '"exclusiveMaximum": 0.999,',
    ),
    (
        "schema: alpha required",
        "tokens/armorer.views.schema.json",
        '"required": [\n        "colorSpace",',
        '"required": [\n        "alpha",\n        "colorSpace",',
    ),
    (
        "changelog: no alpha",
        "CHANGELOG.md",
        "through, in `alpha`, how",
        "through, how",
    ),
    (
        "page: no alpha",
        "docs/program.md",
        "| `alpha` | How much",
        "| `strength` | How much",
    ),
]


def test(folder, path):
    package, names = "./" + path.rpartition("/")[0], "."
    if not package.startswith("./internal/"):
        package, names = "./tokens", WORDS
    run = subprocess.run(
        ["go", "test", "-timeout", "60s", package, "-run", names],
        cwd=folder,
        capture_output=True,
        text=True,
    )
    red = re.findall(r"^--- FAIL: (\S+)", run.stdout, re.M)
    if run.returncode and not red:
        return "it does not build: " + (run.stdout + run.stderr)[:300]
    return ", ".join(sorted(red)) or "none"


def lane(number):
    folder = SCRATCH / f"lane-{number}"
    shutil.rmtree(folder, ignore_errors=True)
    shutil.copytree(ARMORER, folder, ignore=shutil.ignore_patterns(".ai-docs"))
    with PATCH.open() as patch:
        subprocess.run(
            ["patch", "-p1", "-s"], cwd=folder, stdin=patch, check=True
        )
    rows = []
    for name, path, old, new in FAULTS[number::2]:
        file = folder / path
        kept = file.read_text()
        if old and kept.count(old) != 1:
            sys.exit(f"{name}: its text is there {kept.count(old)} times")
        file.write_text(kept.replace(old, new) if old else kept)
        rows.append(f"{name} | {test(folder, path)}")
        file.write_text(kept)
    return rows


with ThreadPoolExecutor(2) as lanes:
    for rows in lanes.map(lane, (0, 1)):
        print("\n".join(rows))
