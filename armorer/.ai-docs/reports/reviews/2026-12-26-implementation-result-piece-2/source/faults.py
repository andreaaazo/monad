# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the fixes of the piece add, one thing at a time, and name what sees it.

faults.py <armorer> <an empty folder> <go> <a commit> lines|planted|checks

It is the script of the piece, with the 41 faults planted there: MOVED gives the eight whose lines
the fixes changed their new place, each the same fault as before. FIXES are the findings of the
review, each undone, or made a little too narrow or too wide. "lines" changes each value, condition
and name of the lines written since the commit, and "planted" gives the 41 and the fixes to the
general test alone, then to every test of results/ and to the listed cases. "checks" switches off,
one at a time, the checks of the general test itself. Nothing is written in <armorer>. Each run of
the tests has a ceiling of memory and of time.
"""

import concurrent.futures
import importlib.util
import pathlib
import queue
import shutil
import sys

PIECE = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-26-implementation-result-piece/source/faults.py"
)
COUNTED = "\tcase !reading.judged() || len(counts) > twoThings:\n"
WHOSE = "claim += with + reading.Groups[reading.Lead+1].Thing.typed()"
STEP = (
    "return verdict.Why == Holds || "
    "verdict.Why == TooLittle && verdict.change.Sign() != 0\n"
)
MOVED = {
    "runs that differ are left out where nothing is compared, as signed": (
        COUNTED,
        "\tcase len(counts) > twoThings:\n",
    ),
    "runs that differ are said for want of a result alone": (
        COUNTED,
        "\tcase reading.uncompared() || len(counts) > twoThings:\n",
    ),
    "runs that differ stand under each sentence": (
        COUNTED,
        "\tcase len(counts) != 0:\n",
    ),
    "a step is said of what holds alone": (
        STEP,
        "return verdict.Why == Holds\n",
    ),
    "a pair of shares differs by per cent, as signed": (
        'gaps := reading.pointed(low + " to " + high)',
        'gaps := reading.amount(low + " to " + high)',
    ),
    "an image does not say whose the difference is, as signed": (
        WHOSE,
        'claim += ""',
    ),
    "an image gives the difference to the second thing": (
        WHOSE,
        "claim += with + reading.Groups[1].Thing.typed()",
    ),
    "a row says a name as a sentence does": (
        "append(labels, group.Thing.typed()",
        "append(labels, group.Thing.says()",
    ),
}
UNCLEAR = '!reading.holds() && title.Unclear == ""'
ROW = "value = reading.written(group)\n"
MANY = (
    "digits := reading.digits\n"
    "\t\t\tif {} && reading.Result.Digits == nil {{\n"
    "\t\t\t\tfor _, run := range group.Runs {{\n"
    "\t\t\t\t\tdigits = max(digits, places(run))\n\t\t\t\t}}\n\t\t\t}}\n\n"
    "\t\t\tvalue = signed(group.Level, digits)\n"
)
GAPS = "low, high := reading.gap(runs[0]), reading.gap(runs[len(runs)-1])\n"
EACH = 'gaps, order = "each "+reading.pointed(low), ""'
FIXES = (
    (
        "page",
        "V1, a name loses its three full stops",
        'strings.TrimSuffix(sentence, ".")',
        'strings.TrimRight(sentence, ".")',
    ),
    (
        "foot",
        "V2, one pair of shares is one points apart",
        "gaps, count = reading.pointed(low), onePair",
        "gaps, count = low+noBreak+reading.Result.apart(low+low), onePair",
    ),
    (
        "foot",
        "V2, pairs of shares are each one points apart",
        'gaps, order = "each "+reading.pointed(low), ""',
        'gaps, order = reading.pointed("each "+low), ""',
    ),
    (
        "foot",
        "V3, a step is said of the difference that leads alone",
        "return slices.ContainsFunc(reading.Verdicts, func(verdict Verdict) bool {",
        "return slices.ContainsFunc(reading.Verdicts[reading.Lead:reading.Lead+1], "
        "func(verdict Verdict) bool {",
    ),
    (
        "foot",
        "1, a run too few of three is not told",
        COUNTED,
        "\tcase !reading.judged():\n",
    ),
    (
        "foot",
        "1, the runs of two are told twice",
        COUNTED,
        "\tcase !reading.judged() || len(counts) > 1:\n",
    ),
    (
        "foot",
        "1, the runs are told of three, one of them missing",
        COUNTED,
        "\tcase !reading.judged() || len(reading.Groups) > twoThings:\n",
    ),
    (
        "foot",
        "2, A, a decimal more in a foot of pairs",
        GAPS,
        "was := reading.digits\n\tif reading.Result.Digits == nil && was > 0 {\n"
        "\t\treading.digits++\n\t}\n\n\t" + GAPS + "\treading.digits = was\n",
    ),
    (
        "canvas",
        "2, P, the decimals of the runs in the rows, where they mix",
        ROW,
        MANY.format("reading.Verdicts[reading.Lead].Why == Mixed"),
    ),
    (
        "canvas",
        "2, Q, the same where nothing is judged",
        ROW,
        MANY.format("!reading.judged()"),
    ),
    (
        "canvas",
        "3, one run or missing, of the whole measure",
        "claim += reading.notCompared()",
        "claim += verdict.Short",
    ),
    (
        "canvas",
        "3, no result with each, where none has one",
        'return "no result"\n',
        'return "no result" + with + strings.Join(gone, and)\n',
    ),
    (
        "canvas",
        "3, the first that is missing alone",
        "with + strings.Join(gone, and)",
        "with + gone[0]",
    ),
    (
        "canvas",
        "3, one run of each, as a page says",
        "return one + eachOne",
        'return one + " of each"',
    ),
    (
        "canvas",
        "3, the first of one run alone",
        '" each of " + strings.Join(alone, and)',
        '" each of " + alone[0]',
    ),
    (
        "canvas",
        "3, what has one run is told before what is missing",
        "case len(gone) != 0:",
        "case len(gone) != 0 && len(alone) == 0:",
    ),
    ("canvas", "3, two runs are one", "\t\tcase 1:\n", "\t\tcase 1, 2:\n"),
    (
        "canvas",
        "3, what is missing has the name of a sentence",
        "gone = append(gone, group.Thing.typed())",
        "gone = append(gone, group.Thing.says())",
    ),
    (
        "canvas",
        "3, what has one run has the name of a sentence",
        "alone = append(alone, group.Thing.typed())",
        "alone = append(alone, group.Thing.says())",
    ),
    (
        "canvas",
        "4, a claim has the name of a sentence",
        WHOSE,
        "claim += with + reading.Groups[reading.Lead+1].Thing.says()",
    ),
    (
        "canvas",
        "4, the step of an image has the name of a sentence",
        "reading.countAlone(), reading.Groups[0].Thing.typed()",
        "reading.countAlone(), reading.Groups[0].Thing.says()",
    ),
    (
        "foot",
        "4, the step of a page has the name of a row",
        "reading.count(), reading.Groups[0].Thing.says()",
        "reading.count(), reading.Groups[0].Thing.typed()",
    ),
    (
        "title",
        "5, what is missing does not hold",
        'return "nothing is compared"',
        'return "the difference does not hold"',
    ),
    (
        "title",
        "5, what does not hold is not compared",
        'if reading.judged() {\n\t\treturn "the',
        'if reading.holds() {\n\t\treturn "the',
    ),
    (
        "title",
        "5, a name out of its place is no title",
        "refuse(ErrOther, ",
        "refuse(ErrTitle, ",
    ),
    (
        "foot",
        "7, an outcome of flat groups has no order",
        "\tif reading.Result.Kind == Outcomes {\n\t\treturn lowestFirst\n\t}\n\n",
        "",
    ),
    (
        "page",
        "8, two full stops, everywhere",
        'strings.TrimSuffix(sentence, ".") + "."',
        'sentence + "."',
    ),
    (
        "page",
        "8, no full stop",
        'strings.TrimSuffix(sentence, ".") + "."',
        'strings.TrimSuffix(sentence, ".")',
    ),
    (
        "page",
        "8, two full stops of a difference",
        'closed(start+": "+reading.values(second, first)+result.on()) + " " +',
        'start + ": " + reading.values(second, first) + result.on() + stop +',
    ),
    (
        "page",
        "8, two full stops of a miss",
        'closed(fails + miss + ", and the rule asks " + reading.asks(verdict, miss))',
        'fails + miss + ", and the rule asks " + reading.asks(verdict, miss) + "."',
    ),
    (
        "page",
        "8, two full stops beside no result",
        'closed(said) + " No"',
        'said + stop + "No"',
    ),
    (
        "page",
        "8, two full stops of one alone",
        'closed(result.opens(result.Phrase)+": "+reading.values(group)+result.on()) + " " +',
        'result.opens(result.Phrase) + ": " + reading.values(group) + result.on() + stop +',
    ),
    (
        "page",
        "8, two full stops of its runs",
        "closed(result.opens(count))",
        'result.opens(count) + "."',
    ),
    (
        "page",
        "8, two full stops of one run",
        'closed(result.opens(result.Phrase) + ": " + reading.values(groups...) + result.on())',
        'result.opens(result.Phrase) + ": " + reading.values(groups...) + result.on() + "."',
    ),
    (
        "page",
        "8, two full stops of two groups",
        'closed(result.opens(result.Phrase)+with+result.Thing.says()+": "+\n'
        '\t\tstrings.Join(parts, andThen)+result.on()) + " Nothing',
        'result.opens(result.Phrase) + with + result.Thing.says() + ": " +\n'
        '\t\tstrings.Join(parts, andThen) + result.on() + ". Nothing',
    ),
    (
        "canvas",
        "8, two full stops of an image",
        'closed(foot) + " " +',
        "foot + stop +",
    ),
    (
        "foot",
        "8, two full stops before the step",
        'foot = closed(foot) + " Each step',
        'foot += stop + "Each step',
    ),
    (
        "title",
        "10, B5, an empty title where nothing is judged",
        UNCLEAR,
        '!reading.holds() && reading.judged() && title.Unclear == ""',
    ),
    (
        "title",
        "10, an empty title of one run",
        UNCLEAR,
        UNCLEAR + " &&\n\t\t(reading.judged() || reading.uncompared())",
    ),
    (
        "title",
        "10, an empty title of what is missing",
        UNCLEAR,
        UNCLEAR + " && !reading.uncompared()",
    ),
    (
        "foot",
        "11, a span of shares is one point",
        'gaps := reading.pointed(low + " to " + high)',
        'gaps := low + " to " + reading.pointed(high)',
    ),
    (
        "foot",
        "12, a step where nothing changed",
        STEP,
        "return verdict.Why == Holds || verdict.Why == TooLittle\n",
    ),
    (
        "canvas",
        "14, a share with no sign in its row",
        "reading.Result.Unit == percent {",
        "reading.Result.Unit == percent && false {",
    ),
    (
        "canvas",
        "14, each unit in its row",
        "reading.Result.Unit == percent {",
        'reading.Result.Unit != "" {',
    ),
    (
        "foot",
        "15, an order of what is all alike",
        EACH,
        'gaps = "each " + reading.pointed(low)',
    ),
)
CHECKS = (
    (
        "2, the decimals are not those of the sentence",
        "scan",
        "text.digits == sentence.digits, ",
        "text.digits != noDigits, ",
    ),
    (
        "9, the level of a row",
        "canvas",
        'row.says(value.is(levelOf(whole.Statistic, runs)), "no level of it")',
        "_ = value",
    ),
    (
        "9, the claim agrees with the rows",
        "canvas",
        "place < len(values) &&",
        "place > 99 && place < len(values) &&",
    ),
    (
        "9, not clear",
        "canvas",
        'head.wants("not clear, ")',
        'head.takes("not clear, ")',
    ),
    (
        "9, the step",
        "canvas",
        'text.stops(" Each step is from " + first)',
        'text.takes(". Each step is from " + first)',
    ),
    (
        "9, the decimals of a foot of pairs",
        "canvas",
        "\ttext.decimals()\n\n\tif len(gaps) == 1 {",
        "\n\tif len(gaps) == 1 {",
    ),
    (
        "9, the word of a title",
        "title",
        'text.says(text.isSo(strings.ToLower(word), rises), "it is not %q", word)',
        "text.isSo(word, rises)",
    ),
    (
        "8, a full stop after another",
        "scan",
        'read.says(!strings.Contains(whole.stopped(text), ".."), '
        '"a full stop after another")',
        "",
    ),
    (
        "trial, the full stops of a name are a fault",
        "scan",
        "whole.stopped(text)",
        "text",
    ),
    (
        "trial, the full stops of a name are not looked at",
        "scan",
        'strings.Repeat(".", end)',
        'strings.Repeat(".", end*0)',
    ),
    (
        "trial, nobody reads a foot",
        "truth",
        '\t\t"foot":     foot,\n',
        "",
    ),
    (
        "trial, nobody reads an image",
        "truth",
        '\t\t"image":    image,\n',
        "",
    ),
    (
        "trial, nobody reads whether a page is its claim and its sentence",
        "truth",
        '\t\t"page":     {held.pieces(reading)},\n',
        "",
    ),
    (
        "trial, nobody compares the decimals of two texts",
        "truth",
        "one.matches(pages[0])",
        "_ = one",
    ),
    (
        "trial, a refused result is not counted",
        "truth",
        "\ttally.add(allTried)\n",
        "\tif _, err := result.Read(whole); err == nil {\n"
        "\t\ttally.add(allTried)\n\t}\n",
    ),
    (
        "trial, no two things have other runs",
        "random",
        "many = 1 + from.below(5)",
        "_ = from.below(5)",
    ),
    (
        "8, a full stop at the end",
        "scan",
        'text.wants(".")',
        'text.takes(".")',
    ),
)


def loaded(path: pathlib.Path) -> object:
    """Give the script of the piece, as a module."""
    about = importlib.util.spec_from_file_location("piece", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


piece = loaded(PIECE)
sentence = piece.loaded(piece.SENTENCE)
verdicts = sentence.verdicts
LISTED = (
    '"$0" test -c -ldflags="-s -w" -o listed.test ./internal/result || exit 90; '
    "cd internal/result && exec ../../listed.test -test.timeout=30s"
)
EVERY = sentence.GENERAL.replace('"EveryWord"', '"."')


def moved() -> tuple:
    """Give the 41 faults of the piece, each where its line is now."""
    faults = []
    for name, words, *edits in piece.PLANTED:
        faults.append((name, words, *MOVED.get(words, edits)))
    if len(faults) != 41 or not MOVED.keys() <= {fault[1] for fault in faults}:
        sys.exit("These are not the 41 faults of the piece.")
    return tuple(faults)


def said(command: str, folder: pathlib.Path, go: str) -> str:
    """Run one command of the tests, and say how it ends."""
    run = verdicts.one.under_ceiling(["sh", "-c", command, go], folder)
    if run.returncode == verdicts.UNBUILT:
        return "does not build"
    if "test timed out" in run.stdout + run.stderr:
        return "timed out"
    return "red" if run.returncode else "green"


def tried(fault: tuple, commands: dict, copies: queue.Queue, go: str) -> str:
    """Try one fault, and say what each command sees."""
    name, words, source = fault
    folder = copies.get()
    path = folder / name
    right = path.read_text()
    try:
        path.write_text(source)
        ends = [
            f"{what} {said(run, folder, go)}" for what, run in commands.items()
        ]
    finally:
        path.write_text(right)
        copies.put(folder)
    return f"{words}: {', '.join(ends)}"


def of_checks(armorer: pathlib.Path) -> list:
    """Give the general test with one of its checks switched off."""
    faults = []
    for words, name, before, after in CHECKS:
        path = f"results/{name}_test.go"
        text = (armorer / path).read_text()
        if text.count(before) != 1:
            sys.exit(f"{words}: {before!r} does not stand once")
        faults.append((path, f"off, {words}", text.replace(before, after)))
    return faults


def main() -> None:
    """Try the faults of one group."""
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    go, commit, group = sys.argv[3:6]
    commands = {"general": sentence.GENERAL, "results": EVERY, "listed": LISTED}
    verdicts.PLANTED = moved() + FIXES
    faults = verdicts.planted(armorer)
    if group == "lines":
        faults = verdicts.faults_of(armorer, commit)
        commands = {"listed": LISTED}
    if group == "checks":
        faults = of_checks(armorer)
        commands = {"general": sentence.GENERAL, "results": EVERY}
    copies = queue.Queue()
    for worker in range(verdicts.one.WORKERS):
        folder = trial / str(worker)
        shutil.copytree(armorer, folder, ignore=shutil.ignore_patterns(".*"))
        copies.put(folder)
    name = f"{verdicts.one.READER}/page.go"
    right = (name, "no fault", (armorer / name).read_text())
    print(tried(right, commands, copies, go), flush=True)
    print(f"{len(faults)} faults", flush=True)
    with concurrent.futures.ThreadPoolExecutor(verdicts.one.WORKERS) as pool:
        unseen = []
        answers = pool.map(lambda one: tried(one, commands, copies, go), faults)
        for fault, answer in zip(faults, answers, strict=True):
            print(answer, flush=True)
            if group == "lines" and answer.endswith("green"):
                unseen.append(fault)
        if unseen:
            print(f"then {len(unseen)} on every test of results/", flush=True)
            for answer in pool.map(
                lambda one: tried(one, {"results": EVERY}, copies, go), unseen
            ):
                print(answer, flush=True)


if __name__ == "__main__":
    main()
