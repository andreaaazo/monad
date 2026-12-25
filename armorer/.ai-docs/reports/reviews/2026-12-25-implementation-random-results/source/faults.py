# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change the reading of a result, one thing at a time, and run the general test alone.

faults.py <armorer> <an empty folder> <go> planted|verdict|reader|found [<a start>]

The listed cases do not run: what is seen here, random results see. "planted" are the faults
written by hand, of this work and of those before it. "verdict" changes each line that judges a
result, and "reader" one in five of those that read it. Each fault meets the 8,000 results of one
start, always the same. Where a test sees one, the shortest result that shows it goes in
found.jsonl, in the folder. "found" runs the results of testdata/found.jsonl alone, each on the
fault that it is named after. The last lines count the faults that each check of the test saw: one
that is never there was not seen to fail. Nothing is written in <armorer>.
"""

import collections
import concurrent.futures
import importlib.util
import json
import pathlib
import re
import shutil
import sys

REPORTS = pathlib.Path(__file__).resolve().parents[2]
DRAFTS = REPORTS.parent / "designs/2026-12-24-result-contract-2/source"
VERDICT = ("judge", "digits", "claim", "ends", "number")
READER = ("read", "words", "trend", "contract", "refusal")
EACH = 5
STARTED = 5
RUNS = {
    "planted": "^Fuzz",
    "verdict": "^FuzzEveryWordIsTrue$",
    "reader": "^Fuzz",
    "found": "WhatWasFound$",
}
UNBUILT = 90
TRIAL = (
    '"$0" test -c -ldflags="-s -w" -o broken.test ./results || exit 90; cd results && '
    'RESULTS_START="$1" exec ../broken.test -test.timeout=20s -test.run="$2"'
)
EARLIER = re.compile(r"^(drafts: )?((critic|review)[a-z, ]*: )?")
OTHER = "return verdict.part, digits, true"
DECIMAL = (
    "\tif !alike(part, verdict.part, digits) && "
    "alike(part, verdict.part, digits+1) {\n\t\tdigits++\n\t}\n"
)
STRAYS = "(reading.hides() || reading.strays())"
FOUND = "\treturn alike(found, change, digits)\n"
PLANTED = (
    ("digits", "a share never has a decimal", DECIMAL, "\t_ = part\n"),
    (
        "digits",
        "a share has a decimal wherever it can",
        "if !alike(part, verdict.part, digits) && ",
        "if ",
    ),
    (
        "digits",
        "the levels stop at the first decimal of a share",
        STRAYS,
        "reading.hides()",
    ),
    (
        "digits",
        "a share is told whatever its levels give",
        FOUND,
        "\treturn share || alike(found, change, digits)\n",
    ),
    (
        "digits",
        "a difference is told whatever its levels give",
        FOUND,
        "\treturn true\n",
    ),
    ("digits", "nothing is hidden", "\t\treturn true\n\t}\n", "\t}\n"),
    (
        "digits",
        "a share is that of the second level",
        OTHER,
        "return partOf(verdict.change, size(verdict.level)), digits, true",
    ),
    (
        "judge",
        "what is mixed holds",
        "verdict.Why = Mixed",
        "verdict.Why = Holds",
    ),
    (
        "judge",
        "one run is enough",
        "len(first.Runs) == 1 || len(second.Runs) == 1",
        "false",
    ),
    (
        "judge",
        "what is too little holds",
        "verdict.change.Cmp(verdict.needs) < 0",
        "false",
    ),
    (
        "judge",
        "each thing is compared with the one before",
        "&groups[0], &groups[index+1]",
        "&groups[index], &groups[index+1]",
    ),
    (
        "judge",
        "the first of two things is told as the second",
        "way := between(first.Level, second.Level)",
        "way := between(second.Level, first.Level)",
    ),
    (
        "judge",
        "the last that holds leads",
        "\t\t\t\treading.Lead = index\n\n\t\t\t\treturn\n",
        "\t\t\t\treading.Lead = index\n",
    ),
    (
        "ends",
        "a trend is read from its last values to its first",
        "runs[:ends]),\n\t\tresult.group(series[place].Thing, runs[len(runs)-ends:])",
        "runs[len(runs)-ends:]),\n\t\tresult.group(series[place].Thing, runs[:ends])",
    ),
    (
        "ends",
        "a claim of most is believed",
        "if result.Claims == nil || !result.Claims.Most {",
        "if true || !result.Claims.Most {",
    ),
    (
        "number",
        "an even number of runs has no middle of its own",
        "if len(ordered)%2 == 1 {",
        "if len(ordered)%2 < 2 {",
    ),
    (
        "ends",
        "an end is of three values, whatever the claims say",
        "int(result.Claims.Ends.Num().Int64())",
        "3 + 0*int(result.Claims.Ends.Num().Int64())",
    ),
    (
        "words",
        "a phrase with the place of its unit has none",
        "case words.unitFilled():",
        "case !words.unitFilled():",
    ),
    (
        "trend",
        "a mark with no value counts as a value of the ends",
        "result.Series[index].values()/bothEnds",
        "len(result.Series[index].Runs)/bothEnds",
    ),
    (
        "digits",
        "what hides asks for no decimal more",
        "(reading.hides() || reading.strays())",
        "reading.strays()",
    ),
    (
        "judge",
        "the difference of a pair is given to the first",
        "result.group(&result.Things[1], result.differences())",
        "result.group(&result.Things[0], result.differences())",
    ),
    (
        "claim",
        "a share stops at four decimals, whatever it says",
        "if !hidden && under(",
        "if digits == mostDigits || !hidden && under(",
    ),
    (
        "claim",
        "a unit is written in small letters",
        "\treturn result.Unit\n",
        "\treturn strings.ToLower(result.Unit)\n",
        "import (\n",
        'import (\n\t"strings"\n',
    ),
    (
        "judge",
        "a miss is always told as a share",
        "\tif share.Cmp(verdict.needs) >= 0 {\n"
        "\t\tverdict.needs, verdict.byShare = share, true\n\t}\n",
        "\tif share.Cmp(verdict.needs) >= 0 {\n\t\tverdict.needs = share\n\t}\n\n"
        "\tverdict.byShare = true\n",
    ),
    (
        "read",
        "a name that a thing has twice is that of another",
        "owner != thing",
        "owner >= 0",
    ),
    (
        "digits",
        "levels that start from none are not held to the rule",
        "(gap.Sign() == 0 || missed == (verdict.Why == Holds))",
        "(gap.Sign() == 0 || part != nil && missed == (verdict.Why == Holds))",
    ),
    (
        "judge",
        "a pair has two levels",
        "return []Group{result.group(&result.Things[1], "
        "result.differences())}, nil",
        "one := result.group(&result.Things[1], result.differences())\n\n"
        "\t\treturn []Group{one, one}, nil",
    ),
    (
        "judge",
        "a percent over a hundred is taken as a hundred",
        "\tverdict.asks = &rule.Percent.Rat\n",
        "\tverdict.asks = &rule.Percent.Rat\n"
        "\tif top := big.NewRat(hundred, 1); verdict.asks.Cmp(top) > 0 {\n"
        "\t\tverdict.asks = top\n\t}\n",
    ),
    (
        "judge",
        "a percent under one is read as a fraction",
        "\tverdict.asks = &rule.Percent.Rat\n",
        "\tverdict.asks = &rule.Percent.Rat\n"
        "\tif verdict.asks.Cmp(big.NewRat(1, 1)) < 0 {\n"
        "\t\tverdict.asks = new(big.Rat).Mul(verdict.asks, big.NewRat(hundred, 1))\n"
        "\t}\n",
    ),
    (
        "judge",
        "the percent asked is rounded to a tenth",
        "\tverdict.asks = &rule.Percent.Rat\n",
        "\tverdict.asks = rounded(&rule.Percent.Rat, 1)\n",
    ),
    (
        "judge",
        "the least asked is rounded to two decimals",
        "verdict.least, verdict.needs = &rule.Least.Rat, &rule.Least.Rat",
        "verdict.least = rounded(&rule.Least.Rat, 2)\n"
        "\t\tverdict.needs = verdict.least",
    ),
    (
        "digits",
        "a share from ninety-nine per cent is told in the unit",
        "said = rounded(verdict.part, digits).Cmp(big.NewRat(hundred, 1)) < 0",
        "said = verdict.part.Cmp(big.NewRat(hundred-1, 1)) < 0",
    ),
    (
        "digits",
        "a share that holds is asked with a digit more too",
        "if !share && reading.digits < mostDigits",
        "if reading.digits < mostDigits",
    ),
    (
        "judge",
        "digits typed past those that are needed are refused",
        "\tif reading.hides() {\n"
        "\t\treturn nil, result.named(reading.hidden())\n\t}",
        "\tif asked := result.Digits; asked != nil {\n"
        "\t\tresult.Digits = nil\n\t\treading.setDigits()\n"
        "\t\tresult.Digits = asked\n\n"
        "\t\tif int(*asked) > reading.digits && !reading.hides() {\n"
        '\t\t\treturn nil, result.named(refuse(ErrDigits, memberDigits, "", '
        '"write "+strconv.Itoa(reading.digits)))\n\t\t}\n\n'
        "\t\treading.digits = int(*asked)\n\t}\n\n"
        "\tif reading.hides() {\n"
        "\t\treturn nil, result.named(reading.hidden())\n\t}",
        '\t"slices"\n',
        '\t"slices"\n\t"strconv"\n',
    ),
    (
        "judge",
        "a change exactly as large as the rule asks is too little",
        "verdict.change.Cmp(verdict.needs) < 0:",
        "verdict.change.Cmp(verdict.needs) <= 0:",
    ),
    (
        "words",
        "only the first figure of a text is looked for",
        "figures.FindAllString(one.words, -1) {\n\t\t\tif !held",
        "figures.FindAllString(one.words, 1) {\n\t\t\tif !held",
    ),
    (
        "judge",
        "a thing with no value has a level of none",
        "return Group{Thing: *thing}\n",
        "return Group{Thing: *thing, Level: new(big.Rat)}\n",
    ),
    (
        "judge",
        "from none, any change is enough",
        "way.Sign() == 0 || verdict.change.Cmp(verdict.needs) < 0:",
        "way.Sign() == 0 || verdict.part != nil && "
        "verdict.change.Cmp(verdict.needs) < 0:",
    ),
)


def loaded(name: str) -> object:
    """Give the script of an earlier work, as a module."""
    about = importlib.util.spec_from_file_location(
        name, REPORTS / f"2026-12-25-{name}/source/faults.py"
    )
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


verdict = loaded("implementation-result-verdict")
one = verdict.one


def by_hand(armorer: pathlib.Path) -> list:
    """Give the faults written by hand whose text still stands once."""
    drafted = [
        (
            fault["file"].removesuffix(".go"),
            f"drafts: {fault['name']}",
            fault["from"],
            fault["to"],
        )
        for fault in json.loads((DRAFTS / "faults.json").read_text())
    ]
    before = (
        *verdict.PLANTED,
        *loaded("implementation-result-trend-verdict").PLANTED,
        *loaded("result-verdict").PLANTED,
        *drafted,
    )
    found = []
    for name, words, *edits in (*PLANTED, *before):
        path = f"{one.READER}/{name}.go"
        text = (
            (armorer / path).read_text() if (armorer / path).is_file() else ""
        )
        for old, new in zip(edits[::2], edits[1::2], strict=True):
            text = text.replace(old, new) if text.count(old) == 1 else ""
        if text:
            found.append((path, words, text))
        elif (name, words, *edits) in PLANTED:
            sys.exit(f"{words}: its text does not stand once")
    return found


def by_line(armorer: pathlib.Path, names: tuple) -> list:
    """Give each fault that a change of one word makes."""
    found = []
    for name in names:
        path = f"{one.READER}/{name}.go"
        text = (armorer / path).read_text()
        every = set(range(1, text.count("\n") + 2))
        found += verdict.Faults(path, text, every).every()
    return found


def listed(armorer: pathlib.Path) -> list:
    """Give the faults that the results of the fixed list are named after."""
    lines = (armorer / "results/testdata/found.jsonl").read_text().splitlines()
    names = [json.loads(line)["name"] for line in lines]
    faults = {}
    for fault in by_hand(armorer):
        faults.setdefault(EARLIER.sub("", fault[1]), fault)
    found = [faults[name] for name in names if name in faults]
    if len(found) != len(names):
        sys.exit(f"{len(names)} results, and {len(found)} faults")
    return found


def shortest(said: str) -> str:
    """Give the shortest result that a test printed, as it was written."""
    found = []
    for start in re.finditer(r'\{"[a-z]+":', said):
        try:
            _, end = json.JSONDecoder().raw_decode(said, start.start())
        except ValueError:
            continue
        if '"measure"' in said[start.start() : end]:
            found.append(said[start.start() : end])
    return min(found, key=len, default="")


def checks(said: str) -> set:
    """Give what the test said was false, with no number and no name."""
    return {
        re.sub(r'"[^"]*"|−?\d[\d/.]*', "…", text)
        for text in re.findall(r"_test\.go:\d+: (.*?) at \"", said)
    }


def tried(fault: tuple, copies: object, go: str, trial: tuple) -> tuple:
    """Run the general test on one fault: what sees it, and the shortest result that does."""
    name, _, source = fault
    folder = copies.get()
    path = folder / name
    right = path.read_text()
    try:
        path.write_text(source)
        run = one.under_ceiling(["sh", "-c", TRIAL, go, *trial], folder)
    finally:
        path.write_text(right)
        copies.put(folder)
    said = run.stdout + run.stderr
    if run.returncode == UNBUILT:
        return "does not build", "", set()
    seen = [
        f"{test} ({count})"
        for test in sorted(set(re.findall(r"^--- FAIL: (\w+)", said, re.M)))
        if (count := len(re.findall(rf"^ +--- FAIL: {test}/", said, re.M)))
    ]
    stopped = (
        "never ends"
        if "test timed out" in said or run.returncode in (124, 137)
        else "stops the program"
    )
    if run.returncode and not seen:
        seen = [
            "a sort that no result is"
            if "no random result is" in said
            else stopped
        ]
    return ", ".join(seen) or "MISSED", shortest(said), checks(said)


def main() -> None:
    """Try each fault, after the code as it is."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, which = sys.argv[3:5]
    start = sys.argv[STARTED] if len(sys.argv) > STARTED else "1"
    copies = verdict.placed(armorer, trial)
    for worker in range(one.WORKERS):
        shutil.copytree(armorer / "results", trial / str(worker) / "results")
    every = {
        "planted": lambda: by_hand(armorer),
        "verdict": lambda: by_line(armorer, VERDICT),
        "reader": lambda: by_line(armorer, READER)[::EACH],
        "found": lambda: listed(armorer),
    }[which]()
    name = f"{one.READER}/judge.go"
    right = (name, "no fault", (armorer / name).read_text())
    ways = (start, RUNS[which])
    if tried(right, copies, go, ways)[0] != "MISSED":
        sys.exit("The test fails with no fault: nothing here would prove one.")
    print(f"{len(every)} faults", flush=True)
    found, fired = [], collections.Counter()
    with concurrent.futures.ThreadPoolExecutor(one.WORKERS) as pool:
        answers = pool.map(lambda fault: tried(fault, copies, go, ways), every)
        for (_, words, _), (seen, shown, told) in zip(
            every, answers, strict=True
        ):
            fired.update(told)
            print(f"{words}: {seen}", flush=True)
            if shown:
                name = json.dumps(words, ensure_ascii=False)
                found.append(f'{{"name": {name}, "result": {shown}}}\n')
    (trial / "found.jsonl").write_text("".join(found))
    for text, count in fired.most_common():
        print(f"{count} faults: {text}")


if __name__ == "__main__":
    main()
