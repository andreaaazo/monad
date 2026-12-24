# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Seed faults in the writer, one at a time, and say which test catches each.

faults.py SOURCE SCRATCH RUN: SOURCE is armorer/, SCRATCH a new folder, and RUN a program that
runs a command in a folder with the pinned tools: RUN FOLDER COMMAND.
"""

import shutil
import subprocess
import sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from queue import Queue

V = "internal/css/values.go"
C = "internal/css/css.go"
S = "internal/css/sheet.css.tmpl"
M = "cmd/generate/main.go"
WIDTH = 'if shown[name] == "" || shown[name] != width {'
THEME = 'if found && name != "" {'
FAULT = "value != before"
MISSING = 'value == "" || other == ""'
CHANGED = "if medium == screen || held[screen][context][name] != value {"
OVER = "for context, shown := range held[medium] {"
PLACED = "for _, contexts := range held {\n"
DRAWN = "return []string{sheet.Screen, sheet.Narrow, sheet.Paper}"
NARROW = 'sheet.Narrow != "" && !reflect.DeepEqual('
CHECKED = "err := sheet.check(media[medium])"
NAME = "\t\terr := checkName(path)\n\t\tif err != nil {\n\t\t\treturn nil, err\n\t\t}\n"
READ = "\tmedia, err := sheet.read(permutations)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n"
HOLD = "\theld, err := sheet.hold(permutations)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n"
SAID = 'if name != "" {\n\t\t\t\treturn fmt.Errorf("on %s: %s: %s, not'

FAULTS = [
    (
        "the narrow rule reaches paper",
        V,
        "@media screen and (width < ",
        "@media (width < ",
    ),
    ("the narrow rule takes its own width", V, "(width < ", "(width <= "),
    ("the narrow rule takes a wide window", V, "(width < ", "(width > "),
    (
        "the width is not in the rule",
        V,
        '" + width + ")"',
        '75rem" + width[:0] + ")"',
    ),
    ("no rule for paper", V, 'query = "@media print"', 'query = ""'),
    (
        "the rule of paper on the screen",
        V,
        'query = "@media print"',
        'query = "@media all"',
    ),
    (
        "narrow after paper",
        V,
        DRAWN,
        "return []string{sheet.Screen, sheet.Paper, sheet.Narrow}",
    ),
    (
        "narrow not drawn",
        V,
        DRAWN,
        "return []string{sheet.Screen, sheet.Paper}",
    ),
    (
        "narrow drawn when nobody asks",
        V,
        'if sheet.Narrow == "" {\n\t\treturn []string',
        "if false {\n\t\treturn []string",
    ),
    ("a value may follow the theme", V, THEME, "if found && false {"),
    (
        "the theme is compared on the screen alone",
        V,
        THEME,
        'if medium == sheet.Screen && found && name != "" {',
    ),
    (
        "the theme is compared on paper alone",
        V,
        THEME,
        'if medium == sheet.Paper && found && name != "" {',
    ),
    (
        "the theme is compared in the default context alone",
        V,
        THEME,
        'if context == sheet.Default && found && name != "" {',
    ),
    (
        "a value of one theme alone passes",
        V,
        FAULT,
        'value != before && value != "" && before != ""',
    ),
    (
        "the message of the theme names no property",
        V,
        "sheet.Theme, name, ErrForm",
        "sheet.Theme, context, ErrForm",
    ),
    (
        "the message of the theme names the last property",
        V,
        "for _, name := range slices.Sorted(maps.Keys(both)) {",
        "for _, name := range slices.Backward(slices.Sorted(maps.Keys(both))) {\n\t\tname := string(name)",
    ),
    (
        "no comparison of the views",
        V,
        "err := held.compare(sheet.Screen, sheet.Default)",
        "err := media{}.compare(sheet.Screen, sheet.Default)",
    ),
    (
        "the views are compared before their contexts",
        C,
        "\terr = sheet.checkMedia(media)\n",
        "\terr = held.compare(sheet.Screen, sheet.Default)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n\terr = sheet.checkMedia(media)\n",
    ),
    (
        "the views are compared in the default context alone",
        V,
        "\t\t\tname := held[medium][context].first(",
        "\t\t\tif context != base {\n\t\t\t\tcontinue\n\t\t\t}\n\n\t\t\tname := held[medium][context].first(",
    ),
    (
        "the views are compared off the screen alone",
        V,
        "\t\t\tname := held[medium][context].first(",
        "\t\t\tif medium == screen {\n\t\t\t\tcontinue\n\t\t\t}\n\n\t\t\tname := held[medium][context].first(",
    ),
    ("a value missing here passes", V, MISSING, 'other == ""'),
    ("a value missing on the screen passes", V, MISSING, 'value == ""'),
    (
        "a value missing on both sides alone stops",
        V,
        MISSING,
        'value == "" && other == ""',
    ),
    (
        "a section keeps the value of the page around it",
        V,
        'rules = append(rules, rule{Selector: section + "]", Values: base.declarations(placed)})',
        "_ = base",
    ),
    (
        "a section takes every value that changes",
        V,
        'Selector: section + "]", Values: base.declarations(placed)',
        'Selector: section + "]", Values: base.declarations(changed)',
    ),
    (
        "every name on every section",
        V,
        "return !held.isPlaced(name, sheet.Default)",
        "return false",
    ),
    (
        "no name on a section",
        V,
        "return !held.isPlaced(name, sheet.Default)",
        "return true",
    ),
    (
        "no context has its own value",
        V,
        "if len(own) > 0 {",
        "if len(own) > 99 {",
    ),
    (
        "a context with nothing of its own",
        V,
        "if len(own) > 0 {",
        "if len(own) >= 0 {",
    ),
    (
        "a context of two values alone",
        V,
        "if len(own) > 0 {",
        "if len(own) > 1 {",
    ),
    (
        "a context writes what it shares",
        V,
        "return base[value.Name] == value.Value",
        "return false",
    ),
    (
        "a context placed by the screen alone",
        V,
        PLACED,
        'for medium, contexts := range held {\n\t\tif medium != "glass" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    (
        "a context not placed by the screen",
        V,
        PLACED,
        'for medium, contexts := range held {\n\t\tif medium == "glass" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    (
        "a context not placed by a narrow window",
        V,
        PLACED,
        'for medium, contexts := range held {\n\t\tif medium == "slit" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    (
        "a context not placed by paper",
        V,
        PLACED,
        'for medium, contexts := range held {\n\t\tif medium == "leaf" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    ("the width may change", V, WIDTH, 'if shown[name] == "" {'),
    ("no width is accepted", V, WIDTH, "if shown[name] != width {"),
    (
        "the width is read on the screen alone",
        V,
        WIDTH,
        'if medium == sheet.Screen && (shown[name] == "" || shown[name] != width) {',
    ),
    (
        "the width is read in the default context alone",
        V,
        WIDTH,
        'if context == sheet.Default && (shown[name] == "" || shown[name] != width) {',
    ),
    ("the width is a property", V, "\t\t\tdelete(shown, name)\n", ""),
    (
        "the message of the width takes the first view that comes",
        V,
        "\tfor _, medium := range slices.Sorted(maps.Keys(held)) {\n\t\tfor _, context := range slices.Sorted(maps.Keys(held[medium])) {\n\t\t\tshown :=",
        "\tfor _, medium := range slices.Backward(slices.Sorted(maps.Keys(held))) {\n\t\tfor _, context := range slices.Sorted(maps.Keys(held[string(medium)])) {\n\t\t\tshown :=",
    ),
    (
        "every value in every medium",
        V,
        CHANGED,
        'if medium == screen || held[screen][context][name] != value+" " {',
    ),
    (
        "only what changes, on the screen too",
        V,
        CHANGED,
        "if held[screen][context][name] != value {",
    ),
    (
        "a medium read in the default context alone",
        V,
        OVER,
        OVER + '\n\t\tif context != "home" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    (
        "a medium not read in the default context",
        V,
        OVER,
        OVER + '\n\t\tif context == "home" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    (
        "a medium read in one other context alone",
        V,
        OVER,
        OVER + '\n\t\tif context != "cave" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    ("a name is not checked", V, NAME, ""),
    (
        "the root of a group stays in the name",
        V,
        "path := strings.TrimSuffix(token.Path, root)",
        "path := strings.TrimSpace(token.Path)",
    ),
    (
        "a type with no form passes",
        V,
        'if shown[name] == "" ||',
        'if shown[name] == "-" ||',
    ),
    ("a length without its unit", V, " + string(value.Unit)", ""),
    ("every length in rem", V, "+ string(value.Unit)", '+ "rem"'),
    ("a length rounded to one digit", V, "'f', -1, 64)", "'f', 1, 64)"),
    ("a length rounded to six figures", V, "'f', -1, 64)", "'g', 6, 64)"),
    ("no lines", V, "\tcase dtcg.StrokeStyle:\n\t\treturn string(value)\n", ""),
    (
        "every line dashed",
        V,
        "return string(value)",
        'return "dashed" + string(value[:0])',
    ),
    (
        "a color is no color",
        V,
        "token.Value.(dtcg.Color); isColor {",
        "token.Value.(dtcg.Typography); isColor {",
    ),
    (
        "the last of two paths with one property",
        V,
        "shown[name] = text(token.Value)",
        'if shown[name] == "" {\n\t\t\tshown[name] = text(token.Value)\n\t\t}',
    ),
    (
        "a narrow window with its own colors",
        C,
        NARROW,
        "false && !reflect.DeepEqual(",
    ),
    (
        "narrow compared with paper",
        C,
        "media[sheet.Narrow], media[sheet.Screen])",
        "media[sheet.Narrow], media[sheet.Paper])",
    ),
    (
        "the views are not checked",
        C,
        CHECKED,
        "err := sheet.check(media[sheet.Screen])",
    ),
    (
        "paper is not checked",
        C,
        CHECKED,
        "if medium == sheet.Paper {\n\t\t\tcontinue\n\t\t}\n\n\t\t" + CHECKED,
    ),
    (
        "narrow is not checked",
        C,
        CHECKED,
        "if medium == sheet.Narrow {\n\t\t\tcontinue\n\t\t}\n\n\t\t" + CHECKED,
    ),
    (
        "a medium nobody draws",
        C,
        "!slices.Contains(sheet.drawn(), medium) {",
        'medium == "none" {',
    ),
    (
        "the message of a medium names the screen alone",
        C,
        'strings.Join(sheet.drawn(), ", ")',
        "sheet.Screen",
    ),
    ("the names of colors not checked", C, NAME, ""),
    (
        "a form is asked after the views",
        C,
        "\theld, err := sheet.hold(permutations)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n\terr = sheet.checkMedia(media)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n",
        "\terr = sheet.checkMedia(media)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\n\theld, err := sheet.hold(permutations)\n\tif err != nil {\n\t\treturn nil, err\n\t}\n",
    ),
    ("the rules of a medium outside it", S, "  {{ . }} {", "  {{ . }} { }"),
    (
        "no line between two rules",
        S,
        "{{ if $index }}\n{{ end }}",
        "{{ if $index }}{{ end }}",
    ),
    ("a rule of a medium with no indent", S, '{{ $in = "  " }}', ""),
    (
        "the primitives in the sheet",
        M,
        "sheetName: {primitivePrefix},",
        "sheetName: {},",
    ),
    (
        "the primitives in the views",
        M,
        "viewsName: {primitivePrefix},",
        "viewsName: {},",
    ),
    ("the marks on a canvas", M, '"layout.", "mark.")', '"layout.")'),
    ("the layout on a canvas", M, '"layout.", "mark.")', '"mark.")'),
    (
        "almost the name of layout",
        M,
        '"layout.", "mark.")',
        '"layout", "mark.")',
    ),
    ("almost the name of mark", M, '"layout.", "mark.")', '"layout.", "mark")'),
    (
        "almost the name of the primitives",
        M,
        'primitivePrefix  = "primitive."',
        'primitivePrefix  = "primitive"',
    ),
    (
        "a group anywhere in the path",
        M,
        "strings.HasPrefix(path, group)",
        "strings.Contains(path, group)",
    ),
    (
        "the measures of a canvas left out of a window",
        M,
        "coverName, paperName, slideName}, medium)",
        'coverName, paperName, slideName, "wide", "tall"}, medium)',
    ),
    (
        "the measures of a canvas on paper",
        M,
        "coverName, paperName, slideName}, medium)",
        "coverName, slideName}, medium)",
    ),
    (
        "the measures of a canvas on a slide",
        M,
        "coverName, paperName, slideName}, medium)",
        "coverName, paperName}, medium)",
    ),
    (
        "the measures of a canvas on a cover",
        M,
        "coverName, paperName, slideName}, medium)",
        "paperName, slideName}, medium)",
    ),
    (
        "the views read the list of the sheet",
        M,
        "resolveRoles(dir, viewsName)",
        "resolveRoles(dir, sheetName)",
    ),
    (
        "the sheet reads the list of the views",
        M,
        "resolveRoles(dir, sheetName)",
        "resolveRoles(dir, viewsName)",
    ),
    ("a length of seven digits", V, "'f', -1, 64)", "'f', -1, 32)"),
    (
        "no paper after a narrow window that changes nothing",
        V,
        "if len(changed) == 0 {\n\t\t\tcontinue",
        "if len(changed) == 0 {\n\t\t\tbreak",
    ),
    (
        "a first theme with no value at all",
        V,
        THEME,
        'if found && len(other) > 0 && name != "" {',
    ),
    (
        "a narrow window with a width of its own",
        V,
        WIDTH,
        'if shown[name] == "" || medium != sheet.Narrow && shown[name] != width {',
    ),
    (
        "almost the name of the primitives in the sheet",
        M,
        "sheetName: {primitivePrefix},",
        'sheetName: {"primitive"},',
    ),
    (
        "the values are read before the modifiers",
        C,
        READ + "\n" + HOLD,
        HOLD + "\n" + READ,
    ),
    (
        "the theme is not compared in a narrow window",
        V,
        THEME,
        'if medium != sheet.Narrow && found && name != "" {',
    ),
    (
        "the theme is not compared in one context of paper",
        V,
        THEME,
        'if (medium != sheet.Paper || context != "same") && found && name != "" {',
    ),
    (
        "the width is not read in a narrow window",
        V,
        WIDTH,
        'if medium != sheet.Narrow && (shown[name] == "" || shown[name] != width) {',
    ),
    (
        "the width is not read in one context of the screen",
        V,
        WIDTH,
        'if (medium != sheet.Screen || context != "snow") && (shown[name] == "" || shown[name] != width) {',
    ),
    (
        "a value missing on paper in every context but one",
        V,
        SAID,
        'if (medium != "leaf" || context == "cave") && name != "" {'
        + SAID[15:],
    ),
    (
        "a value missing in one context of a narrow window",
        V,
        SAID,
        'if (medium != "slit" || context != "same") && name != "" {'
        + SAID[15:],
    ),
    (
        "the colors of a narrow window in the light theme alone",
        C,
        NARROW,
        'sheet.Narrow != "" && len(media[sheet.Narrow]) == len(media[sheet.Screen]) && reflect.DeepEqual(media[sheet.Narrow][sheet.Default][light], media[sheet.Screen][sheet.Default][light]) {\n\t\treturn nil\n\t}\n\n\tif sheet.Narrow != "" && !reflect.DeepEqual(',
    ),
    (
        "the colors of a narrow window in the default context alone",
        C,
        NARROW,
        'sheet.Narrow != "" && len(media[sheet.Narrow]) == len(media[sheet.Screen]) && reflect.DeepEqual(media[sheet.Narrow][sheet.Default], media[sheet.Screen][sheet.Default]) {\n\t\treturn nil\n\t}\n\n\tif sheet.Narrow != "" && !reflect.DeepEqual(',
    ),
    ("a length with an exponent", V, "'f', -1, 64)", "'g', -1, 64)"),
    (
        "a line for the width",
        V,
        "return isLength && length.Value > 0",
        "return !isLength || length.Value > 0",
    ),
    (
        "a width of zero",
        V,
        "return isLength && length.Value > 0",
        "return isLength && length.Value >= 0",
    ),
    (
        "no width is asked to be a length",
        V,
        "&& !isWidth(token.Value) {",
        '&& name == "" {',
    ),
    (
        "every length asked to be over zero",
        V,
        "name == property(sheet.Width) && !isWidth",
        "!isWidth",
    ),
    (
        "a value lost in one context alone",
        V,
        OVER,
        OVER + '\n\t\tif context == "snow" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    (
        "a value lost in one context of a narrow window",
        V,
        OVER,
        OVER
        + '\n\t\tif medium == "slit" && context == "same" {\n\t\t\tcontinue\n\t\t}\n',
    ),
    (
        "a value not placed for one context",
        V,
        "if shown[name] != contexts[base][name] {",
        'if shown[name] != contexts[base][name] && shown[name] != contexts["snow"][name] {',
    ),
    (
        "a value compared with the default context of the screen",
        V,
        "held[screen][context][name] != value",
        'held[screen]["home"][name] != value+context[:0]',
    ),
]


def main() -> int:
    source, scratch, run = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
    folders: Queue[Path] = Queue()
    for index in range(6):
        folder = scratch / f"copy-{index}"
        for part in ("internal", "cmd", "tokens"):
            shutil.copytree(source / part, folder / part)
        (folder / "scripts").mkdir()
        for name in (
            "go.mod",
            "go.sum",
            "README.md",
            "CHANGELOG.md",
            "scripts/generate",
        ):
            shutil.copy(source / name, folder / name)
        folders.put(folder)

    def seed(fault: tuple[str, str, str, str]) -> tuple[bool, str]:
        name, file, old, new = fault
        text = (source / file).read_text()
        if text.count(old) < 1:
            return False, f"NOT SEEDED {name}"
        folder = folders.get()
        (folder / file).write_text(text.replace(old, new))
        ran = subprocess.run(
            [
                run,
                str(folder),
                "go",
                "test",
                "./internal/css",
                "./cmd/generate",
                "./tokens",
            ],
            capture_output=True,
            text=True,
            check=False,
        )
        (folder / file).write_text(text)
        folders.put(folder)
        if "build failed" in ran.stdout:
            return False, f"DOES NOT BUILD {name}: {ran.stderr[:400]}"
        lines = (line.strip() for line in ran.stdout.splitlines())
        failed = sorted(
            {line.split()[2] for line in lines if line.startswith("--- FAIL")}
        )
        return bool(
            failed
        ), f"{'caught' if failed else 'MISSED'} | {name} | {', '.join(failed)}"

    with ThreadPoolExecutor(6) as pool:
        rows = list(pool.map(seed, FAULTS))
    print(*(row.rstrip(" |") for _, row in rows), sep="\n")
    print(f"{sum(caught for caught, _ in rows)} caught of {len(rows)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
