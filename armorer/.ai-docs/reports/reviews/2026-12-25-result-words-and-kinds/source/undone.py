# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Undo alone each fix of the review, and name the tests that see it.

undone.py <a copy of armorer> <go> <part> <parts>

It writes in the copy, and puts each file back. Each run has a ceiling of memory and of time.
"""

import pathlib
import subprocess
import sys

CEILING = (
    "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 "
    "timeout 120 nice"
).split()
READER = "internal/result/words.go"
SCHEMA = "results/result.schema.json"
BESIDE = """            "patternProperties": {
              "^(difference|percent|whole)$": {
                "not": {
                  "$ref": "#/definitions/shares"
                }
              }
            },
            "properties": {
              "difference": {
                "pattern": "\\\\{unit\\\\}"
              }
            }
"""
FIXES = [
    (
        "2: no place is looked for",
        READER,
        "		result.checkPlaces(),\n",
        "",
    ),
    (
        "2: unclear is left out",
        READER,
        "words: result.Title.Unclear}",
        'words: ""}',
    ),
    (
        "2: a brace in a title that holds",
        READER,
        "ContainsAny(around, filling)",
        'ContainsAny(around, "[]")',
    ),
    (
        "2: a bracket in words",
        READER,
        "rest = `[^\\[\\]{}]*`",
        "rest = `[^{}]*`",
    ),
    ("2: schema, a bracket", SCHEMA, '"[\\\\[\\\\]{}]"', '"[{}]"'),
    ("2: schema, a brace", SCHEMA, '"[\\\\[\\\\]{}]"', '"[\\\\[\\\\]]"'),
    (
        "3: the advice of the unit",
        READER,
        "write {unit} after {word} in difference, or the unit in it as a word: ",
        "write the unit in it as a word: ",
    ),
    ("6: the curly apostrophe", READER, '"’", "x", ', ""),
    (
        "6: the figure of a long condition",
        READER,
        "result.Conditions[index].texts(memberConditions)...",
        "text{words: result.Conditions[index].Short}",
    ),
    (
        "6: the figure of a short or a said name",
        READER,
        "named = append(named, thing.names()...)",
        "named = append(named, thing.names()[0])",
    ),
    (
        "6: per before what is no time",
        READER,
        'return strings.HasPrefix(unit, "per ")',
        'return strings.HasPrefix(unit, "per ") && rates.MatchString(unit)',
    ),
    (
        "7: the figure of the unit",
        READER,
        "{words: result.Measure}, {words: result.Unit}",
        "{words: result.Measure}",
    ),
    (
        "8: the unit of a refused pair",
        READER,
        'write, of "+result.Unit+", one',
        "write one",
    ),
    (
        "11: the kelvin and the dotted capital",
        READER,
        "strings.Map(small, ",
        "strings.ToLower(",
    ),
    ("12: the unit in the place of the word", READER, ', "{word}", "x"', ""),
    (
        "12: a unit joined to the place",
        READER,
        '"{word}", "x"',
        '"{word}", ";"',
    ),
    ("13: an apostrophe of the unit", READER, "alike.Replace(unit)", "unit"),
    ("13: the two signs of micro", READER, ', "μ", "µ"', ""),
    (
        "2: the advice of a title that holds",
        READER,
        ", with no bracket: one",
        ": one",
    ),
]


def main() -> None:
    """Undo each fix of one part."""
    root, go = pathlib.Path(sys.argv[1]), sys.argv[2]
    part, parts = int(sys.argv[3]), int(sys.argv[4])
    faults = [(name, path, (old, new)) for name, path, old, new in FIXES]
    faults.append(("1: the member beside its pattern", SCHEMA, None))
    for name, path, change in faults[part::parts]:
        file = root / path
        whole = file.read_text("utf-8")
        if change:
            old, new = change
        else:
            start = whole.index(
                '            "allOf": [\n              {\n                "pat'
            )
            end = whole.index("            ]\n", start) + len("            ]\n")
            old, new = whole[start:end], BESIDE
        if whole.count(old) != 1:
            sys.exit(f"{name}: {whole.count(old)} places")
        try:
            file.write_text(whole.replace(old, new), "utf-8")
            run = subprocess.run(
                [
                    *CEILING,
                    go,
                    "test",
                    "-count=1",
                    "-timeout",
                    "60s",
                    "./results",
                ],
                cwd=root,
                capture_output=True,
                text=True,
                check=False,
            )
        finally:
            file.write_text(whole, "utf-8")
        seen = sorted(
            {
                line.split()[2]
                for line in run.stdout.split("\n")
                if line.startswith("--- FAIL")
            }
        )
        if run.returncode and not seen:
            sys.exit(f"{name}: {run.stdout[:400]}{run.stderr[:400]}")
        print(f"{name}: {', '.join(seen) or 'NOT SEEN'}", flush=True)


main()
