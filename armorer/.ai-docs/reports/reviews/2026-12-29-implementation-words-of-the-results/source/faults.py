# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what this piece adds, one thing at a time, and name the tests that see it.

faults.py <armorer> <an empty folder> <go> <part>/<parts>

It alters internal/register/register.go and what cmd/generate/main.go and scripts/generate got: a line
taken out, a comparison turned, a number one more, a text with a letter more, two names in each other's
place. Then the register, the page and what a canvas says, as a person or a merge would break them. Nothing is written in
<armorer>: the tests run in a copy, with a ceiling of memory and of time.
"""

import pathlib
import re
import shutil
import subprocess
import sys

CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 100"
CODE = "internal/register/register.go"
COMMAND = "cmd/generate/main.go"
SCRIPT = "scripts/generate"
PAGE = "results/generated/texts.md"
REGISTER = "results/monados.json"
SPOKEN = "internal/result/spoken.go"
PAGED = "internal/result/page.go"
TESTS = (
    ("page", ("./internal/register",)),
    ("command", ("./cmd/generate",)),
    ("canvases", ("-run", "Texts", "./results")),
)
TURNS = (
    (" == ", " != "),
    (" != ", " == "),
    (" || ", " && "),
    ("[0]", "[1]"),
    ("[1]", "[0]"),
    ("words.When != nil", "true"),
    ("lower, higher,", "higher, lower,"),
    ("forms.Short, forms.Long,", "forms.Long, forms.Short,"),
    ("one.Short, other.Short", "other.Short, one.Short"),
    ("one.Long, other.Long", "other.Long, one.Long"),
    ("cmp.Or(thing.Short, name)", "name"),
    ("cmp.Or(thing.Short, name)", "cmp.Or(thing.Short, thing.Said, name)"),
    ("cmp.Or(said, name)", "cmp.Or(name, said)"),
    ("if err != nil {", "if false {"),
    ("if wrong != nil {", "if false {"),
    ("len(places) == 0", "false"),
    ("len(shown.rows) == 0", "false"),
    ("!= bothWords", "< bothWords"),
    ("!= bothWords", "> bothWords"),
    ("range register.Limits", "range map[string][]result.Forms{}"),
    (
        "range register.Conditions",
        "range map[string]map[string][]result.Forms{}",
    ),
    ("range shown.rows", "range shown.rows[1:]"),
    ('add(study+": "+name, forms...)', "add(name, forms...)"),
    ("range register.Things", "range register.Things[1:]"),
    ("[]byte(opening)", "[]byte(opening[1:])"),
    ("thing.Name, thing.Said", "thing.Name, thing.Short"),
    ('backquote+name+backquote, ""', "backquote+name+backquote, said"),
    (
        "slices.Sorted(maps.Keys(register.Words))",
        "slices.Collect(maps.Keys(register.Words))",
    ),
    ("json.RejectUnknownMembers(true)", "json.RejectUnknownMembers(false)"),
    ("measure, measure, words.Whole", "measure, words.Whole"),
    ("words.Whole, words.Verb", "words.Verb"),
    ("words.Verb, words.Words[0]", "words.Words[0]"),
    ("words.Words[0], words.Words[1])\n", "words.Words[0])\n"),
    ("words.Words[0], words.Words[1])\n", "words.Words[1])\n"),
    ("[]string{forms.Short, forms.Long}", "[]string{forms.Short}"),
    ("[]string{forms.Short, forms.Long}", "[]string{forms.Long}"),
    ("}, said...)...)", "})...)"),
    ("strings.TrimSpace(one)", "one"),
    ('"|<\\r\\n"', '"<\\r\\n"'),
    ('"|<\\r\\n"', '"|\\r\\n"'),
    ('"|<\\r\\n"', '"|<\\n"'),
    ('"|<\\r\\n"', '"|<\\r"'),
    ("check(thing.Name, cells...)", "check(thing.Name, cells[0])"),
    ("check(thing.Name, cells...)", "check(thing.Name, cells[1])"),
    (
        "register.measured, register.conditions, register.names",
        "register.measured, register.names",
    ),
)
PLANTED = (
    (
        COMMAND,
        "the register of another name",
        '"monados.json"',
        '"monado.json"',
    ),
    (COMMAND, "a line of the opening", "No check knows", "A check knows"),
    (
        COMMAND,
        "the usage leaves it out",
        ", or the folder of the results and ",
        ", or ",
    ),
    (
        COMMAND,
        "the register is read, and nothing says so",
        '"read the register: %w"',
        '"%w"',
    ),
    (
        COMMAND,
        "the page is written, and nothing says so",
        '"write the texts: %w"',
        '"%w"',
    ),
    (
        COMMAND,
        "the file is not known",
        "\tcase textsName:\n\t\treturn deriveTexts(dir)\n",
        "",
    ),
    (
        SCRIPT,
        "the script leaves the page out",
        "  results/generated/texts.md\n",
        "",
    ),
    (
        SCRIPT,
        "the script writes the page first",
        "=(\n  tokens",
        "=(\n  results/generated/texts.md\n  tokens",
    ),
    (
        REGISTER,
        "a phrase that says the contrary",
        "{word} time to set the clock right",
        "{word} time saved",
    ),
    (
        REGISTER,
        "a condition that is not so",
        '"short": "laptop"',
        '"short": "real laptop"',
    ),
    (
        REGISTER,
        "a system of another name",
        '"short": "disko"',
        '"short": "btrfs"',
    ),
    (
        REGISTER,
        "a new kind of text",
        '  "each": {',
        '  "titles": {},\n  "each": {',
    ),
    (
        SPOKEN,
        "the reader says another name",
        "return thing.Short",
        "return thing.Name",
    ),
    (
        SPOKEN,
        "the reader says the condition whole",
        "append(last, limit.Short)",
        "append(last, limit.Long)",
    ),
    (
        SPOKEN,
        "the reader says another phrase",
        "said.words.Whole",
        "said.words.Percent",
    ),
    (
        SPOKEN,
        "the reader says another start",
        '"if " + said.words.Verb',
        '"when " + said.words.Verb',
    ),
    (
        PAGED,
        "a page says another name",
        'thing.Said != "" && !thing.Code',
        "false",
    ),
    (
        PAGED,
        "a page says the condition in short",
        "condition.Long",
        "condition.Short",
    ),
    (PAGE, "a row by hand", "| desktop |", "| a real desktop |"),
    (
        PAGE,
        "a row less",
        "| no swap | without a swap disk | memory: Without a swap disk |\n",
        "",
    ),
)


def altered(armorer: pathlib.Path) -> list[tuple]:
    """List the changes of the code: each line out, then each turn where it stands."""
    text = (armorer / CODE).read_text()
    body = text.index("func Write(")
    found = []
    place = body
    for line in text[body:].splitlines(keepends=True):
        bare = line.strip()
        if bare and not re.match(
            r"//|func|}|return|for |if |package|\"|[a-z]+:|\)|register\.", bare
        ):
            found.append((CODE, f"without {bare}", place, line, ""))
        found.extend(
            (
                CODE,
                f"{bare}: {quoted[1]!r} with a letter more",
                place + quoted.end() - 1,
                '"',
                'x"',
            )
            for quoted in re.finditer(r'"((?:[^"\\]|\\.)+)"', line)
        )
        place += len(line)
    for old, new in TURNS:
        at = text.find(old)
        while at >= 0:
            found.append(
                (CODE, f"{old.strip()}  ->  {new.strip()}", at, old, new)
            )
            at = text.find(old, at + 1)
    return found


def main() -> None:
    """Try each fault in a copy, and stop at the first tests that see it."""
    armorer, folder, go, part = (
        *map(pathlib.Path, sys.argv[1:3]),
        *sys.argv[3:5],
    )
    lane, lanes = map(int, part.split("/"))
    faults = altered(armorer) + [
        (path, name, (armorer / path).read_text().index(old), old, new)
        for path, name, old, new in PLANTED
    ]
    copy = folder / "armorer"
    shutil.copytree(
        armorer,
        copy,
        ignore=shutil.ignore_patterns(
            ".ai-docs", ".claude", ".agents", ".codex"
        ),
    )
    ends = []
    for path, name, place, old, new in faults[lane - 1 :: lanes]:
        whole = (copy / path).read_text()
        if whole[place : place + len(old)] != old:
            sys.exit(f"{name}: its place is not in {path}")
        (copy / path).write_text(
            whole[:place] + new + whole[place + len(old) :]
        )
        end = "green"
        for what, arguments in TESTS:
            command = [
                *CAP.split(),
                go,
                "test",
                "-count=1",
                "-timeout",
                "90s",
                *arguments,
            ]
            said = subprocess.run(
                command, cwd=copy, capture_output=True, text=True, check=False
            )
            out = said.stdout + said.stderr
            if "build failed" in out or "setup failed" in out:
                end = "not built"
                break
            if said.returncode != 0:
                end = f"{what} red"
                break
        (copy / path).write_text(whole)
        ends.append(end)
        print(f"{name}: {end}", flush=True)
    print({end: ends.count(end) for end in sorted(set(ends))})


if __name__ == "__main__":
    main()
