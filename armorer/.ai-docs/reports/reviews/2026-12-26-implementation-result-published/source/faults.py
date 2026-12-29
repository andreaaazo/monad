# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what this piece adds, one thing at a time, and name what sees it.

faults.py <armorer> <an empty folder> <go> <a commit> lines|planted|checks [<part>/<parts>]

"lines" changes each value and condition of the lines that internal/result/digits.go has and the commit had
not: a comparison to the near ones, a sign, a number by one, a word for its contrary, a condition left out.
"planted" are faults with a name, in the code, in the register, in its schema and in an entry. "checks"
switches off, one at a time, what the tests ask, and wants a slip that they must see to pass: red is right.
Nothing is written in <armorer>: the tests run in a copy. Each run has a ceiling of memory and of time.
"""

import pathlib
import re
import shutil
import subprocess
import sys

CAP = (
    "systemd-run",
    "--user",
    "--scope",
    "-q",
    "-p",
    "MemoryMax=4G",
    "-p",
    "MemorySwapMax=0",
    "nice",
)
LISTED = ("listed", "./internal/result", "")
GENERAL = ("general", "./results", "Every|Agree|False")
REGISTER = ("register", "./results", "Published|Register|Schema|Reader")
DIGITS = "internal/result/digits.go"
LEVELS, PAGE, SLIDE = (
    "results/levels_test.go",
    "results/page_test.go",
    "results/slide_test.go",
)
HELD, SHAPE, LAID = (
    "results/monados.json",
    "results/monados.schema.json",
    "results/monados_test.go",
)
SERVER, NETWORK = (
    "results/testdata/monados/disks-server.jsonl",
    "results/testdata/monados/network.jsonl",
)
NEAR = {
    "<=": ("<", "=="),
    ">=": (">", "=="),
    "==": ("!=",),
    "!=": ("==",),
    " < ": (" <= ", " > "),
    " > ": (" >= ", " < "),
    "&&": ("||",),
    "||": ("&&",),
    " + ": (" - ",),
    " - ": (" + ",),
    "true": ("false",),
    "false": ("true",),
    "!": ("",),
    "min(": ("max(",),
    "max(": ("min(",),
    "oneMore": ("0", "2"),
    "tenth": ("9", "11", "5"),
    "mostDigits": ("(mostDigits-1)",),
    "bothEnds": ("1", "3"),
    ", 1)": (", 2)",),
    "+1": ("", "+2"),
    "-1": ("-2",),
    "[0]": ("[1]",),
    "[1]": ("[0]",),
    "Outcomes": ("Trend",),
    "Trend": ("Things", "Outcomes"),
    "hides()": ("warps()", "blurs()"),
    "warps()": ("hides()", "blurs()"),
    "strays()": ("blurs()",),
    "takes()": ("hides()",),
    "return false": ("return true",),
    "return true": ("return false",),
}
PLANTED = (
    (
        DIGITS,
        "nothing warps",
        "\treturn slices.ContainsFunc(reading.beside(),",
        "\treturn false && slices.ContainsFunc(reading.beside(),",
    ),
    (
        DIGITS,
        "a quarter is let pass",
        "big.NewRat(tenth, 1)",
        "big.NewRat(4, 1)",
    ),
    (DIGITS, "a ninth is let pass", "big.NewRat(tenth, 1)", "big.NewRat(9, 1)"),
    (
        DIGITS,
        "an eleventh is refused",
        "big.NewRat(tenth, 1)",
        "big.NewRat(11, 1)",
    ),
    (
        DIGITS,
        "exactly a tenth is let pass",
        "!under(off.Mul(off, big.NewRat(tenth, 1)), size(measured))",
        "under(size(measured), off.Mul(off, big.NewRat(tenth, 1)))",
    ),
    (
        DIGITS,
        "only what looks larger warps",
        "off := size(between(measured, found))",
        "off := size(between(measured, found))\n\tif size(found).Cmp(size(measured)) < 0 {\n\t\treturn false\n\t}",
    ),
    (
        DIGITS,
        "only what looks smaller warps",
        "off := size(between(measured, found))",
        "off := size(between(measured, found))\n\tif size(found).Cmp(size(measured)) > 0 {\n\t\treturn false\n\t}",
    ),
    (
        DIGITS,
        "what vanishes alone warps",
        "off := size(between(measured, found))",
        "off := size(between(measured, found))\n\tif found.Sign() != 0 {\n\t\treturn false\n\t}",
    ),
    (
        DIGITS,
        "what vanishes does not warp",
        "off := size(between(measured, found))",
        "off := size(between(measured, found))\n\tif found.Sign() == 0 {\n\t\treturn false\n\t}",
    ),
    (
        DIGITS,
        "what falls does not warp",
        "off := size(between(measured, found))",
        "off := size(between(measured, found))\n\tif measured.Sign() < 0 {\n\t\treturn false\n\t}",
    ),
    (
        DIGITS,
        "what rises does not warp",
        "off := size(between(measured, found))",
        "off := size(between(measured, found))\n\tif measured.Sign() > 0 {\n\t\treturn false\n\t}",
    ),
    (
        DIGITS,
        "MiB alone warps",
        "off := size(between(measured, found))",
        'off := size(between(measured, found))\n\tif reading.Result.Unit != "MiB" {\n\t\treturn false\n\t}',
    ),
    (
        DIGITS,
        "points never warp",
        "off := size(between(measured, found))",
        "off := size(between(measured, found))\n\tif reading.Result.Unit == percent {\n\t\treturn false\n\t}",
    ),
    (
        DIGITS,
        "an outcome never warps",
        "\tcase len(runs) == 0:\n",
        "\tcase len(runs) == 0 || reading.Result.Kind == Outcomes:\n",
    ),
    (
        DIGITS,
        "pairs never warp",
        "\tcase len(runs) == 0:\n",
        "\tcase len(runs) == 0 || reading.Result.Kind == Pairs:\n",
    ),
    (
        DIGITS,
        "the runs of an outcome that face alone",
        "return []*big.Rat{runs[0], runs[len(runs)-1]}",
        "if group == &reading.Groups[0] {\n\t\t\treturn []*big.Rat{runs[len(runs)-1]}\n\t\t}\n\n\t\treturn []*big.Rat{runs[0]}",
    ),
    (
        DIGITS,
        "the first group of an outcome alone",
        "return []*big.Rat{runs[0], runs[len(runs)-1]}",
        "if group != &reading.Groups[0] {\n\t\t\treturn []*big.Rat{runs[0]}\n\t\t}\n\n\t\treturn []*big.Rat{runs[0], runs[len(runs)-1]}",
    ),
    (
        DIGITS,
        "the last group of an outcome alone",
        "return []*big.Rat{runs[0], runs[len(runs)-1]}",
        "if group == &reading.Groups[0] {\n\t\t\treturn []*big.Rat{runs[len(runs)-1]}\n\t\t}\n\n\t\treturn []*big.Rat{runs[0], runs[len(runs)-1]}",
    ),
    (
        DIGITS,
        "the level of pairs is left out",
        "return []*big.Rat{group.Level, runs[0], runs[len(runs)-1]}",
        "return []*big.Rat{runs[0], runs[len(runs)-1]}",
    ),
    (
        DIGITS,
        "the least of pairs is left out",
        "return []*big.Rat{group.Level, runs[0], runs[len(runs)-1]}",
        "return []*big.Rat{group.Level, runs[len(runs)-1]}",
    ),
    (
        DIGITS,
        "the largest of pairs is left out",
        "return []*big.Rat{group.Level, runs[0], runs[len(runs)-1]}",
        "return []*big.Rat{group.Level, runs[0]}",
    ),
    (
        DIGITS,
        "the runs are taken in the order of the study",
        "\truns := sorted(group.Runs)\n\n\tswitch {\n\tcase len(runs) == 0:",
        "\truns := group.Runs\n\n\tswitch {\n\tcase len(runs) == 0:",
    ),
    (
        DIGITS,
        "a trend never warps",
        "\tif reading.Result.Kind == Trend {\n\t\ttogether = bothEnds",
        "\tif reading.Result.Kind == Trend {\n\t\ttogether = 1",
    ),
    (
        DIGITS,
        "the ends of two series stand side by side",
        "\t\ttogether = bothEnds\n",
        "",
    ),
    (
        DIGITS,
        "the first value alone is set beside the others",
        "slices.ContainsFunc(values[:index], func",
        "slices.ContainsFunc(values[:min(index, 1)], func",
    ),
    (
        DIGITS,
        "each value is set beside the one before alone",
        "slices.ContainsFunc(values[:index], func",
        "slices.ContainsFunc(values[max(index-1, 0):index], func",
    ),
    (
        DIGITS,
        "typed digits may warp",
        "\tif !reading.warps() {\n\t\treturn true\n\t}\n",
        "\tif !reading.warps() || reading.Result.Digits != nil {\n\t\treturn true\n\t}\n",
    ),
    (
        DIGITS,
        "typed digits that warp are refused whatever the others do",
        "\t_, runs := reading.numbers()\n\tother, last",
        "\tif reading.Result.Digits != nil {\n\t\treturn false\n\t}\n\n\t_, runs := reading.numbers()\n\tother, last",
    ),
    (HELD, "the rule asks 9%", '"percent": 10', '"percent": 9'),
    (HELD, "the rule asks 11%", '"percent": 10', '"percent": 11'),
    (HELD, "the rule asks no runs apart", '"apart": true', '"apart": false'),
    (
        HELD,
        "the mean stands for the runs",
        '"statistic": "median"',
        '"statistic": "mean"',
    ),
    (
        HELD,
        "a disk alone stays in the results of a server",
        '"Two NVMe, the system": [\n        "One NVMe"\n      ]',
        '"Two NVMe, the systems": [\n        "One NVMe"\n      ]',
    ),
    (
        HELD,
        "a system that nobody measured is left out",
        '"Two NVMe, the system": [\n        "One NVMe"',
        '"Two NVMe, the system": [\n        "One HDD"',
    ),
    (
        HELD,
        "the wrong system is left out",
        '"Two NVMe, the system": [\n        "One NVMe"',
        '"Two NVMe, the system": [\n        "Plain NixOS"',
    ),
    (
        HELD,
        "a measure loses its own condition",
        '"RAM of the kernel tables": [',
        '"RAM of the tables": [',
    ),
    (
        HELD,
        "the desktop is a laptop",
        "on the simulated NVMe of a desktop",
        "on the simulated NVMe of a laptop",
    ),
    (
        HELD,
        "the large data are on two disks",
        "three simulated hard disks",
        "two simulated hard disks",
    ),
    (
        HELD,
        "the start is of a real machine",
        '"Boot": [\n        {\n          "long": "in a virtual machine"',
        '"Boot": [\n        {\n          "long": "on a real laptop"',
    ),
    (
        HELD,
        "to write is to read",
        "processor time to write 1 GiB",
        "processor time to read 1 GiB",
    ),
    (
        HELD,
        "a first read is a second one",
        '"long": "on a first read"',
        '"long": "on a second read"',
    ),
    (
        HELD,
        "there is no swap disk, and there is one",
        '"long": "without a swap disk"',
        '"long": "with a swap disk of 8 GiB"',
    ),
    (
        HELD,
        "the silence is shorter",
        '"long": "after 20 s idle"',
        '"long": "after 2 s idle"',
    ),
    (
        HELD,
        "the page says it of any data",
        "for data that shrinks, 99 reads",
        "99 reads",
    ),
    (
        HELD,
        "a system has no name",
        '"name": "One NVMe",\n',
        '"name": "One disk",\n',
    ),
    (
        HELD,
        "a table has no conditions",
        '"Two NVMe, the fast data": [',
        '"Two NVMe, the fast": [',
    ),
    (
        HELD,
        "two tables have the same conditions",
        "for the fast data of a server with two simulated NVMe",
        "for the system of a server with two simulated NVMe",
    ),
    (
        HELD,
        "a measure has no words",
        '"4 KiB writes, each synced": {',
        '"4 KiB writes, synced": {',
    ),
    (
        HELD,
        "the words of a measure are those of its contrary",
        '"whole": "{word} synced writes of 4 KiB per second",\n      "words": [\n        "fewer",\n        "more"',
        '"whole": "{word} synced writes of 4 KiB per second",\n      "words": [\n        "more",\n        "fewer"',
    ),
    (
        HELD,
        "a condition says a number",
        '"long": "on a simulated hard disk"',
        '"long": "on all simulated hard disks"',
    ),
    (
        HELD,
        "a member that the schema does not know",
        '"rule": {',
        '"limit": 5,\n  "rule": {',
    ),
    (
        HELD,
        "a system is no code",
        '"code": true,\n      "name": "fast"',
        '"name": "fast"',
    ),
    (HELD, "a study is left out", '"boot": {', '"boat": {'),
    (
        LAID,
        "the limit of an entry judges two systems",
        'whole["rule"], whole["statistic"] = held.Rule, held.Statistic',
        'whole["rule"], whole["statistic"] = members{"apart": true, "least": 5.0}, held.Statistic',
    ),
    (
        LAID,
        "the measure is left without its phrase",
        "\tmaps.Copy(whole, held.Phrases[name])\n",
        "",
    ),
    (
        LAID,
        "the last run is left out",
        'thing["runs"] = runs',
        'thing["runs"] = runs[:max(len(runs)-1, 1)]',
    ),
    (SERVER, "a run of the disks of a server is another", "", ""),
    (NETWORK, "the clock is right after one second", "", ""),
    (
        SHAPE,
        "the register may hold anything",
        '"additionalProperties": false,\n  "description": "What the results',
        '"description": "What the results',
    ),
    (
        SHAPE,
        "a condition may say a number",
        "result.schema.json#/definitions/conditions",
        "result.schema.json#/definitions/pairs",
    ),
)
RUNS = {
    SERVER: lambda text: re.sub(
        r'("4 KiB writes, each synced": \{.*?"One NVMe": \[)[0-9.]+',
        r"\g<1>1",
        text,
        count=1,
    ),
    NETWORK: lambda text: re.sub(r"\b5\.\d+(?=[,\]])", "0.3", text),
}
CHECKS = (
    (
        LEVELS,
        "a tenth",
        "found.Cmp(big.NewRat(9, 10)) <= 0 || found.Cmp(big.NewRat(11, 10)) >= 0",
        "false",
    ),
    (LEVELS, "a tenth more", "|| found.Cmp(big.NewRat(11, 10)) >= 0", ""),
    (LEVELS, "a tenth less", "found.Cmp(big.NewRat(9, 10)) <= 0 ||", ""),
    (
        LEVELS,
        "a larger one of those that the levels take",
        "return other > digits && other <= last ||\n",
        "return ",
    ),
    (
        LEVELS,
        "any that tells",
        "||\n\t\t\t\twhole.tells(other) && (other <= last || digits < last)",
        "",
    ),
    (
        LEVELS,
        "a level of others that tell more",
        '\t\ttext.says(!better(digits), "others tell more of the difference")\n',
        "",
    ),
    (
        PAGE,
        "two values side by side",
        "two values side by side that give another difference",
        None,
    ),
    (PAGE, "one less would do", "decimals, and one less would do", None),
)


def lines_of(armorer: pathlib.Path, commit: str) -> list[tuple]:
    """Give each change of a value of a line of the reader that the commit had not."""
    said = subprocess.run(
        ["git", "diff", "-U0", commit, "--", DIGITS],
        cwd=armorer,
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    source = (armorer / DIGITS).read_text().split("\n")
    faults, at = [], 0
    for line in said.split("\n"):
        if line.startswith("@@"):
            at = int(re.search(r"\+(\d+)", line)[1]) - 1
        elif line.startswith("+") and not line.startswith("+++"):
            faults += [
                (DIGITS, f"{at + 1}: {name}", at, new)
                for name, new in changes(source[at])
            ]
            at += 1
    return faults


def changes(line: str) -> list[tuple[str, str]]:
    """Give a line with one of its values changed, each time one."""
    if line.strip().startswith("//") or line.startswith("func"):
        return []
    found = []
    for old, others in NEAR.items():
        for place in re.finditer(re.escape(old), line):
            if old == "!" and line[place.end() : place.end() + 1] == "=":
                continue
            for new in others:
                changed = line[: place.start()] + new + line[place.end() :]
                found.append(
                    (f"{line.strip()}  ->  {changed.strip()}", changed)
                )
    if re.match(r"\t+[a-z.]+(, [a-z]+)? \+?= ", line):
        found.append((f"without {line.strip()}", ""))
    return found


def broken(text: str, fault: tuple) -> str:
    """Give the text of a file with the fault in it."""
    path, name, old, new = fault
    if path in RUNS:
        changed = RUNS[path](text)
    elif isinstance(old, int):
        lines = text.split("\n")
        lines[old] = new
        changed = "\n".join(lines)
    elif new is None:
        changed = re.sub(
            r"\n\t+text\.says\((?:(?!\n\t+text\.).)*?"
            + re.escape(old)
            + r'".*?\)(?=\n)',
            "",
            text,
            count=1,
            flags=re.DOTALL,
        )
    else:
        if text.count(old) < 1:
            sys.exit(f"{name}: its place is not in {path}")
        changed = text.replace(old, new, 1)
    if changed == text:
        sys.exit(f"{name}: nothing changes in {path}")
    return changed


def run(command: tuple, copy: pathlib.Path, go: str) -> str:
    """Run some of the tests, and say how they end and which are red."""
    what, package, names = command
    said = subprocess.run(
        [
            *CAP,
            "timeout",
            "120",
            go,
            "test",
            "-count=1",
            "-timeout",
            "110s",
            "-run",
            names or ".",
            package,
        ],
        cwd=copy,
        capture_output=True,
        text=True,
        check=False,
    )
    out = said.stdout + said.stderr
    if said.returncode == 0:
        return f"{what} green"
    if "build failed" in out or "setup failed" in out:
        return f"{what} not built"
    red = sorted(
        {
            name
            for name in re.findall(r"--- FAIL: (\S+)", out)
            if name.count("/") < 2
        }
    )
    return f"{what} red ({', '.join(red[:4]) or 'stopped'})"


def main() -> None:
    """Try each fault of a group in a copy, and stop at the first command that sees it."""
    armorer, folder, go, commit, group = (
        *map(pathlib.Path, sys.argv[1:3]),
        *sys.argv[3:6],
    )
    part, _, parts = (sys.argv[6] if sys.argv[6:] else "1/1").partition("/")
    faults = {
        "lines": lambda: lines_of(armorer, commit),
        "planted": lambda: PLANTED,
        "checks": lambda: CHECKS,
    }[group]()
    copy = folder / "armorer"
    shutil.copytree(
        armorer,
        copy,
        ignore=shutil.ignore_patterns(
            ".ai-docs", ".claude", ".agents", ".codex"
        ),
    )
    ends = []
    for fault in faults[int(part) - 1 :: int(parts)]:
        path = copy / fault[0]
        whole = path.read_text()
        path.write_text(broken(whole, fault))
        commands = (
            (LISTED, GENERAL)
            if fault[0] == DIGITS
            else (GENERAL,)
            if group == "checks"
            else (REGISTER,)
        )
        for command in commands:
            said = run(command, copy, go)
            if not said.endswith("green"):
                break
        path.write_text(whole)
        ends.append(said.split()[1])
        print(f"{fault[1]}: {said}", flush=True)
    print({end: ends.count(end) for end in sorted(set(ends))})


if __name__ == "__main__":
    main()
