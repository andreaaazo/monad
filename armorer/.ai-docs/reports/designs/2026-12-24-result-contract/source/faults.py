# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Break the draft one value at a time, and say what fails.

faults.py <armorer with the four diffs> <an empty folder> <go>
"""

import concurrent.futures
import copy
import json
import pathlib
import queue
import re
import shutil
import subprocess
import sys

CODE = [
    ("read.go", "size < closest", "size < 1e-300"),
    ("read.go", "size >= farthest", "size >= 1e200"),
    ("read.go", "len(content) > longest", "len(content) > 400"),
    ("read.go", "leastAtEnds = 3", "leastAtEnds = 2"),
    ("read.go", "mostSeries  = 4", "mostSeries  = 5"),
    ("read.go", "mostThings  = 3", "mostThings  = 4"),
    ("read.go", "mostDigits  = 4", "mostDigits  = 5"),
    (
        "read.go",
        "case rule.Percent != nil && rule.Percent.Sign() == 0:",
        "case false:",
    ),
    (
        "read.go",
        "case rule.Least != nil && rule.Least.Sign() == 0:",
        "case false:",
    ),
    (
        "read.go",
        "case !*rule.Apart && rule.Percent == nil && rule.Least == nil:",
        "case false:",
    ),
    (
        "read.go",
        "if result.Kind == Pairs && len(things[0].Runs) != len(things[1].Runs) {",
        "if false {",
    ),
    (
        "read.go",
        "strings.ToLower(things[index].Name), strings",
        "things[index].Name, strings",
    ),
    ("read.go", "|| slices.Contains(shorts, short)", ""),
    ("read.go", "case len(series.Runs) != len(result.Marks):", "case false:"),
    (
        "read.go",
        "case slices.Contains(names, strings.ToLower(series.Name)):",
        "case false:",
    ),
    (
        "read.go",
        "told := []string{result.Phrase, result.Basis}",
        "told := []string{result.Phrase}",
    ),
    (
        "read.go",
        "told = append(told, condition.Long, condition.Short)",
        "told = append(told, condition.Long)",
    ),
    ("read.go", "told = append(told, words.When.Long, words.When.Short)", ""),
    (
        "read.go",
        '&& result.Words.Words[0] == "slower" && result.Better != more',
        "&& false",
    ),
    (
        "read.go",
        'case strings.Contains(thing.Name+thing.Said+thing.Short, "`"):',
        "case false:",
    ),
    ("read.go", '{"fewer", more}, ', ""),
    ("read.go", '{"short", "long"}, ', ""),
    (
        "read.go",
        "json.RejectUnknownMembers(true)",
        "json.RejectUnknownMembers(false)",
    ),
    (
        "read.go",
        "if !words.unitFilled() && !words.counts(unit) {",
        "if false {",
    ),
    (
        "read.go",
        "absent := token.Kind() == 'n' && !gap(place)",
        "absent := false",
    ),
    ("read.go", ' && !strings.ContainsAny(text, "\\n\\r")', ""),
    ("read.go", "text == strings.TrimSpace(text) && ", ""),
    ("read.go", 'kind != Things && thing.Missing != "":', "false:"),
    ("read.go", "case filled != 1:", "case filled == 0:"),
    ("judge.go", "longUnit  = 6", "longUnit  = 5"),
    ("judge.go", "longUnit  = 6", "longUnit  = 8"),
    ("judge.go", "fewest    = 3", "fewest    = 2"),
    (
        "judge.go",
        "case len(first.Runs) == 1 || len(second.Runs) == 1:",
        "case len(first.Runs) == 1:",
    ),
    (
        "judge.go",
        "case *result.Rule.Apart && !apart(first.Runs, second.Runs):",
        "case !apart(first.Runs, second.Runs):",
    ),
    (
        "judge.go",
        "verdict.change.Cmp(verdict.needs) < 0:",
        "verdict.change.Cmp(verdict.needs) <= 0:",
    ),
    ("judge.go", "case way.Sign() == 0 || ", "case "),
    (
        "judge.go",
        "if share.Cmp(verdict.needs) >= 0 {",
        "if share.Cmp(verdict.needs) > 0 {",
    ),
    (
        "judge.go",
        "[]Why{Holds, Mixed, TooLittle, OneRun, Missing}",
        "[]Why{Mixed, Holds, TooLittle, OneRun, Missing}",
    ),
    (
        "judge.go",
        "[]Why{Holds, Mixed, TooLittle, OneRun, Missing}",
        "[]Why{Holds, TooLittle, Mixed, OneRun, Missing}",
    ),
    (
        "judge.go",
        "\t\treading.digits++\n\t}\n\n\tfor reading",
        "\t}\n\n\tfor reading",
    ),
    ("judge.go", "reading.digits < mostTried && slices", "false && slices"),
    ("judge.go", "widest.Cmp(between(low[0], low[len(low)-1])) <= 0 ||", ""),
    (
        "judge.go",
        "widest.Cmp(between(high[0], high[len(high)-1])) <= 0",
        "false",
    ),
    (
        "judge.go",
        "between(first[index], second[index])",
        "between(second[index], first[index])",
    ),
    (
        "number.go",
        ".Cmp(slices.MinFunc(second, (*big.Rat).Cmp)) < 0",
        ".Cmp(slices.MinFunc(second, (*big.Rat).Cmp)) <= 0",
    ),
    (
        "number.go",
        ".Cmp(slices.MinFunc(first, (*big.Rat).Cmp)) < 0",
        ".Cmp(slices.MinFunc(first, (*big.Rat).Cmp)) <= 0",
    ),
    ("number.go", "twoShown  = 2", "twoShown  = 3"),
    ("number.go", "if statistic == mean {", "if false {"),
    ("number.go", "if len(ordered)%2 == 1 {", "if true {"),
    (
        "claim.go",
        ".Cmp(big.NewRat(hundred, 1)) < 0 {",
        ".Cmp(big.NewRat(hundred, 1)) <= 0 {",
    ),
    ("claim.go", "rounded(verdict.part, share).Cmp", "verdict.part.Cmp"),
    (
        "claim.go",
        "if unit != percent && verdict.part != nil {",
        "if verdict.part != nil {",
    ),
    ("claim.go", "if gap.Sign() == 0 {", "if false {"),
    (
        "claim.go",
        "reached := under != nil && number.Cmp(under) < 0 && short.Cmp(under) >= 0",
        "reached := false",
    ),
    (
        "claim.go",
        "hidden := short.Sign() == 0 && number.Sign() != 0",
        "hidden := false",
    ),
    ("claim.go", "\t\tverdict.unit = points\n", "\t\tverdict.unit = percent\n"),
    ("claim.go", "verdict.left = verdict.unit", "_ = 0"),
    ("page.go", "len(reading.Groups) > 2 && slices", "slices"),
    ("page.go", "if alone && len(result.Conditions) != 0 {", "if false {"),
    ("page.go", 'word := "$2"', 'word := "$1"'),
    ("page.go", 'if result.Basis != "" {\n\t\trest', "if false {\n\t\trest"),
    (
        "page.go",
        "case len(first.Runs) != 1:\n\t\tonly",
        "case false:\n\t\tonly",
    ),
    (
        "page.go",
        "if first == second {\n\t\treturn taken",
        "if true {\n\t\treturn taken",
    ),
    ("page.go", 'return "lowest first"', 'return ""'),
    (
        "canvas.go",
        "case reading.Verdicts[0].Why == OneRun, reading",
        "case reading",
    ),
    ("canvas.go", "len(reading.Groups) != 2:", "false:"),
    ("canvas.go", "case result.Words == nil:", "case false:"),
    (
        "canvas.go",
        "if said.verdict.Sign == noPlus {",
        "if said.verdict.Sign != noPlus {",
    ),
    ("canvas.go", 'open = "if "', 'open = ""'),
    ("canvas.go", "mostRows = 4", "mostRows = 5"),
    ("canvas.go", '"No " + result.Each.One', '"One " + result.Each.One'),
    ("canvas.go", "zero = unit", "_ = 0"),
    ("canvas.go", 'pair = said.value(&said.Groups[1]) + " with both"', "_ = 0"),
    ("canvas.go", "if first != second {\n\t\tof", "if false {\n\t\tof"),
    (
        "canvas.go",
        "if len(said.Groups[0].Runs) == len(said.Groups[1].Runs) {",
        "if true {",
    ),
    ("canvas.go", "if rate(result.Unit) {", "if false {"),
    ("canvas.go", 'said.more = "fewer"', "_ = 0"),
    (
        "read.go",
        "if !slices.Contains(own, figure) {",
        "if !slices.Contains(own, figure) && false {",
    ),
    (
        "read.go",
        'if typed := comparing().FindString(text); typed != "" {',
        'if typed := comparing().FindString(text); typed == "zz" {',
    ),
    ("read.go", 'if mark.Full == "" {', 'if mark.Full == "zz" {'),
    (
        "canvas.go",
        "if reflect.DeepEqual(&forms[index], piece) {",
        "if reflect.DeepEqual(forms[index].Claim, piece.Claim) {",
    ),
    (
        "canvas.go",
        "if reflect.DeepEqual(&forms[index], piece) {",
        "if reflect.DeepEqual(forms[index].Proof, piece.Proof) && reflect.DeepEqual(forms[index].Claim, piece.Claim) && reflect.DeepEqual(forms[index].Label, piece.Label) {",
    ),
    (
        "read.go",
        'if !slices.Contains([]string{"it is", "there are", "there is"}, words.Verb) {',
        'if words.Verb == "zz" {',
    ),
    ("read.go", "case rule.Apart == nil:", "case false:"),
    ("read.go", "return refuse(ErrPlace, title.Holds)", "return nil"),
    (
        "read.go",
        "case rule.Percent != nil && rule.Percent.Sign() == 0:",
        "case rule.Percent != nil:",
    ),
]
WORKERS = 10
PACKAGES = ("internal/result", "results")
FAILED = re.compile(r"^--- FAIL: (\w+)", re.MULTILINE)


def tables(register, disks):
    part, measure = next(
        (p, next(iter(t))) for p, t in disks["results"].items()
    )
    of = lambda entry: entry["results"][part]
    table = lambda held: held["conditions"]["disks"]
    return [
        ("as it is", lambda held, entry: None),
        (
            "a new measure",
            lambda held, entry: of(entry).update({"New": of(entry)[measure]}),
        ),
        (
            "a new table",
            lambda held, entry: entry["results"].update({"New": of(entry)}),
        ),
        (
            "a new column",
            lambda held, entry: of(entry)[measure]["samples"].update(
                {"zfs": [1, 2]}
            ),
        ),
        (
            "a measure renamed",
            lambda held, entry: of(entry).update(
                {"New": of(entry).pop(measure)}
            ),
        ),
        (
            "a measure with no runs",
            lambda held, entry: of(entry)[measure].update({"samples": {}}),
        ),
        ("an entry with no results", lambda held, entry: entry.pop("results")),
        (
            "no words of a measure",
            lambda held, entry: held["words"].pop(measure),
        ),
        (
            "words of no measure",
            lambda held, entry: held["words"].update(
                {"New": held["words"][measure]}
            ),
        ),
        (
            "the two words swapped",
            lambda held, entry: held["words"][measure]["words"].reverse(),
        ),
        ("no conditions of a table", lambda held, entry: table(held).pop(part)),
        (
            "a table with an empty list",
            lambda held, entry: table(held).update({part: []}),
        ),
        ("a system left out", lambda held, entry: held["things"].pop()),
        ("the mean", lambda held, entry: held.update({"statistic": "mean"})),
        (
            "a rule of 5",
            lambda held, entry: held["rule"].update({"percent": 5}),
        ),
        (
            "a rule of 11",
            lambda held, entry: held["rule"].update({"percent": 11}),
        ),
        (
            "runs that may mix",
            lambda held, entry: held["rule"].update({"apart": False}),
        ),
        (
            "a condition that is false",
            lambda held, entry: table(held)[part][1].update(
                {"long": "on a real desktop"}
            ),
        ),
        (
            "a word that is false",
            lambda held, entry: held["words"][measure].update(
                {"whole": "{word} bread"}
            ),
        ),
    ]


def main() -> None:
    whole, scratch, go = (
        pathlib.Path(sys.argv[1]),
        pathlib.Path(sys.argv[2]),
        sys.argv[3],
    )
    pool: queue.Queue[pathlib.Path] = queue.Queue()
    for worker in range(WORKERS):
        copied = scratch / str(worker)
        copied.mkdir()
        for name in ("go.mod", "go.sum"):
            shutil.copy(whole / name, copied)
        for name in PACKAGES:
            shutil.copytree(whole / name, copied / name)
        pool.put(copied)

    def tests(folder: pathlib.Path) -> str:
        try:
            ran = subprocess.run(
                [
                    go,
                    "test",
                    "-vet=off",
                    "-p=2",
                    *(f"./{name}" for name in PACKAGES),
                ],
                cwd=folder,
                capture_output=True,
                text=True,
                timeout=40,
                check=False,
            )
        except subprocess.TimeoutExpired:
            return "it never ends"
        if "build failed" in ran.stdout + ran.stderr:
            return "IT DOES NOT BUILD"
        return (
            ", ".join(sorted(set(FAILED.findall(ran.stdout))))
            or "NOTHING FAILS"
        )

    def code(fault) -> str:
        name, old, new = fault
        folder = pool.get()
        path = folder / "internal/result" / name
        text = path.read_text()
        try:
            if old not in text:
                return f"{name}: {old!r} IS NOT THERE"
            path.write_text(text.replace(old, new, 1))
            return f"{name}: {old!r} -> {new!r}: {tests(folder)}"
        finally:
            path.write_text(text)
            pool.put(folder)

    held = json.loads((whole / "results/monados.json").read_text())
    entry = json.loads(
        (whole / "results/testdata/monados/disks.jsonl").read_text()
    )

    def data(fault) -> str:
        name, edit = fault
        folder = pool.get()
        paths = [
            folder / "results/monados.json",
            folder / "results/testdata/monados/disks.jsonl",
        ]
        texts = [path.read_text() for path in paths]
        changed = [copy.deepcopy(held), copy.deepcopy(entry)]
        edit(*changed)
        try:
            for path, value in zip(paths, changed, strict=True):
                path.write_text(json.dumps(value) + "\n")
            return f"{name}: {tests(folder)}"
        finally:
            for path, text in zip(paths, texts, strict=True):
                path.write_text(text)
            pool.put(folder)

    with concurrent.futures.ThreadPoolExecutor(WORKERS) as workers:
        print("The table of words and the copied entries\n")
        print("\n".join(workers.map(data, tables(held, entry))))
        print("\nThe code\n")
        print("\n".join(workers.map(code, CODE)))


main()
