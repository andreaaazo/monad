# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change the title that the data puts together, one thing at a time, and name the tests that see it.

faults.py <armorer> <an empty folder> <go> <part>/<parts>

"trial" are faults of the reader, of the schema, of the register and of the signed titles: the listed cases
are tried first, then the general test with the published results. "alone" are the same faults of the reader,
seen by the general test with no listed case beside it. "off" switches off one question of the general test
and wants the false titles that it is shown to pass: red is right. Nothing is written in <armorer>.
"""

import pathlib
import re
import shutil
import subprocess
import sys

CAP = "systemd-run --user --scope -q -p MemoryMax=4G -p MemorySwapMax=0 nice timeout 100"
TITLE = "internal/result/title.go"
SCHEMA = "results/result.schema.json"
CONTRACT = "internal/result/contract.go"
READS = "results/title_test.go"
PHRASES = "results/slide_test.go"
SIGNED = "results/testdata/titles.jsonl"
REGISTER = "results/monados.json"
LISTED = ("listed", ("./internal/result",))
RESULTS = ("results", ("./results",))
GENERAL = ("general", ("-run", "FuzzEveryWordIsTrue", "./results"))
SLIPS = ("slips", ("-run", "False|Denies", "./results"))
READER = (
    (
        "the word of the contrary",
        "said.words.Whole, said.word)",
        "said.words.Whole, said.words.Words[0])",
    ),
    (
        "the word that goes with any unit",
        "said.words.Whole, said.word)",
        "said.words.Whole, said.more)",
    ),
    ("the phrase of a cover", "said.words.Whole", "said.words.Percent"),
    (
        "the two names change places",
        'with + said.second + " than" + with +\n\t\tsaid.first',
        'with + said.first + " than" + with +\n\t\tsaid.second',
    ),
    ("one name twice", "with +\n\t\tsaid.first", "with +\n\t\tsaid.second"),
    ("what is not clear is claimed", "said.verdict.Why != Holds", "false"),
    (
        "what mixes alone is not clear",
        "said.verdict.Why != Holds",
        "said.verdict.Why == Mixed",
    ),
    (
        "what is too little alone is not clear",
        "said.verdict.Why != Holds",
        "said.verdict.Why == TooLittle",
    ),
    ("every title is not clear", "said.verdict.Why != Holds", "true"),
    ("the verb is another", "said.words.Verb", '"there is"'),
    ("if is left out", '" if " + ', '" " + '),
    ("not clear in capitals", "notClear + ", "strings.ToUpper(notClear) + "),
    (
        "the conditions are left out",
        "parts = append(parts, limit.Short)",
        "_ = limit",
    ),
    ("the conditions are long", "limit.Short", "limit.Long"),
    (
        "the when is left out",
        "said.sentence(), said.limits()",
        "said.sentence(), limits",
    ),
    (
        "the conditions of the table are left out",
        "said.sentence(), said.limits()",
        "said.sentence(), said.limits()[:len(said.limits())-len(limits)]",
    ),
    (
        "the first condition alone",
        "range limits",
        "range limits[:min(1, len(limits))]",
    ),
    (
        "the conditions of a measure are left out",
        "reading.Result.Measure, reading.Result.Conditions",
        "reading.Result.Measure, []Forms(nil)",
    ),
    (
        "the conditions with no comma",
        "strings.Join(parts, comma)",
        'strings.Join(parts, " ")',
    ),
    ("no capital", "said.Result.opens(sentence)", "sentence"),
    (
        "no title but the measure",
        "if err == nil {",
        'if err == nil && title == "" {',
    ),
    (
        "nothing in place of the measure",
        "reading.Result.Measure, reading",
        '"", reading',
    ),
    (
        "the unit after the measure",
        "reading.Result.Measure, reading",
        'reading.Result.Measure+" "+reading.Result.Unit, reading',
    ),
    ("a yes or a no is stated", "reading.Result.Kind == Answers", "false"),
    ("every title is a question", "reading.Result.Kind == Answers", "true"),
    (
        "a trend is a question",
        "reading.Result.Kind == Answers",
        "reading.Result.Kind != Things",
    ),
    (
        "the question stands before the conditions",
        "\tparts := append(",
        '\tif reading.Result.Kind == Answers {\n\t\ttitle += "?"\n\t}\n\n\tparts := append(',
        '\t\ttitle += "?"\n\t}\n\n\treturn',
        '\t\ttitle += ""\n\t}\n\n\treturn',
    ),
)
OTHERS = (
    (
        SCHEMA,
        "the schema takes a title of things",
        '    "things": {\n      "additionalProperties": false,',
        '    "things": {\n      "additionalProperties": true,',
    ),
    (
        SCHEMA,
        "the schema takes any claim",
        '    "claimed": {\n      "additionalProperties": false,',
        '    "claimed": {\n      "additionalProperties": true,',
    ),
    (
        CONTRACT,
        "a title that both refusals of the reader let in",
        "memberPhrase, memberWords,",
        'memberPhrase, "title", memberWords,',
        'json:"words"`\n',
        'json:"words"`\n\tTitle any `json:"title"`\n',
    ),
    (
        SIGNED,
        "a signed title is another",
        "monados writes the programs [faster|slower]",
        "monados writes programs [faster|slower]",
    ),
    (
        SIGNED,
        "a signed title twice in the place of another",
        "Reads of swapped memory, measured only once",
        "Writing a large file, neither is clearly faster",
    ),
    (
        SIGNED,
        "a new title is another",
        '"title": "Slower to write',
        '"title": "Faster to write',
    ),
    (
        REGISTER,
        "two tables say the same in short",
        '"short": "laptop"',
        '"short": "desktop"',
    ),
    (
        REGISTER,
        "a phrase that says the contrary",
        "{word} wait for the passphrase at boot",
        "{word} wait saved at boot",
    ),
)
BLIND = (
    (
        "a phrase that denies",
        '!deniedByHand.MatchString(strings.Join(whole.phrases(), ";"))',
        "true",
    ),
    ("no word that denies", "no|not|never|", "zz|zq|"),
    ("stop being alone", "stop(s|ped)? being", "stop(s|ped) being"),
    ("fail to", "fails? to", "fails to"),
    ("the three apostrophes", "['ʼ´]", "[']"),
    ("a fold", "fold\\b", "zfold\\b"),
)
QUESTIONS = (
    (
        "the start of what is not clear",
        "\t\ttext.wants(start)\n",
        "\t\ttext.rest = strings.TrimPrefix(text.rest, start)\n",
    ),
    (
        "the capital",
        'text.says(word != strings.ToLower(word), "no capital in %q", word)',
        "_ = word",
    ),
    (
        "a word of the study",
        'text.says(slices.Contains(whole.Words.Words, word), "a word that is not of the study: %q", word)',
        "_ = word",
    ),
    (
        "a word that is true",
        'text.says(text.isSo(word, found.way > 0), "it is not %q", word)',
        "_ = word",
    ),
    (
        "the two names",
        '\ttext.wants(" with " + whole.Things[1].brief() + " than with " + whole.Things[0].brief())\n',
        '\t_, text.rest, _ = strings.Cut(text.rest, ",")\n\ttext.rest = "," + text.rest\n',
    ),
    (
        "each condition",
        '\t\ttext.wants(", " + limit.Short)\n',
        '\t\ttext.rest = strings.TrimPrefix(text.rest, ", "+limit.Short)\n',
    ),
    (
        "the question",
        '\t\ttext.wants("?")\n',
        '\t\ttext.rest = strings.TrimPrefix(text.rest, "?")\n',
    ),
)


def run(tests: tuple, copy: pathlib.Path, go: str) -> str:
    """Run some tests in the copy, and say how they end and which are red."""
    what, arguments = tests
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
    if said.returncode == 0:
        return f"{what} green"
    if "build failed" in out or "setup failed" in out:
        return f"{what} not built"
    red = sorted(
        {
            name
            for name in re.findall(r"--- FAIL: (\S+)", out)
            if "/" not in name
        }
    )
    return f"{what} red ({', '.join(red[:4]) or 'stopped'})"


def main() -> None:
    """Try each fault in a copy, and stop at the first tests that see it."""
    armorer, folder, go, part = (
        *map(pathlib.Path, sys.argv[1:3]),
        *sys.argv[3:5],
    )
    lane, lanes = map(int, part.split("/"))
    faults = [("trial", TITLE, *fault, (LISTED, RESULTS)) for fault in READER]
    faults += [("alone", TITLE, *fault, (GENERAL,)) for fault in READER]
    faults += [("trial", *fault, (LISTED, RESULTS)) for fault in OTHERS]
    faults += [("off", READS, *fault, (SLIPS,)) for fault in QUESTIONS]
    faults += [("off", PHRASES, *fault, (SLIPS,)) for fault in BLIND]
    copy = folder / "armorer"
    shutil.copytree(
        armorer,
        copy,
        ignore=shutil.ignore_patterns(
            ".ai-docs", ".claude", ".agents", ".codex"
        ),
    )
    ends = []
    for group, path, name, *changes, commands in faults[lane - 1 :: lanes]:
        whole = changed = (copy / path).read_text()
        for old, new in zip(changes[::2], changes[1::2], strict=True):
            if old not in changed:
                sys.exit(f"{name}: its place is not in {path}")
            changed = changed.replace(old, new, 1)
        (copy / path).write_text(changed)
        for tests in commands:
            said = run(tests, copy, go)
            if not said.endswith("green"):
                break
        (copy / path).write_text(whole)
        ends.append(f"{group} {said.split(' (')[0]}")
        print(f"{group}, {name}: {said}", flush=True)
    print({end: ends.count(end) for end in sorted(set(ends))})


if __name__ == "__main__":
    main()
