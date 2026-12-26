# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the title, the foot and the image add to the reader, one thing at a time.

faults.py <armorer> <an empty folder> <go> <the commit before the piece> [<a file of names>]

It is the script of the sentence, on the lines of this piece, with the faults planted by hand below:
each a rule of the piece as it was before, or a little too wide or too narrow, and T1 to T6 those of
the mutation trial. What the listed cases do not see meets every test of results/, on the random
results of one start. Then the general test alone meets each planted one, to show that what it reads
of a title, a foot and an image sees it.
Nothing is written in <armorer>. Each run of the tests has a ceiling of memory and of time.
"""

import importlib.util
import pathlib
import sys

SENTENCE = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-sentence/source/faults.py"
)
CAPITAL = (
    "if strings.ContainsFunc(word, unicode.IsUpper) || "
    "result.startsInUnit(text) {"
)
ONE_THING = "one.thing != reading.Lead+1"
WHOSE = "claim += with + reading.Groups[reading.Lead+1].Thing.says()"
SORTED = "return len(folded(other.name)) - len(folded(one.name))"
PLANTED = (
    (
        "page",
        "a unit takes a capital, as before",
        CAPITAL,
        "if strings.ContainsFunc(word, unicode.IsUpper) {",
    ),
    (
        "page",
        "a capital anywhere keeps the phrase",
        CAPITAL,
        "if strings.ContainsFunc(word+text, unicode.IsUpper) || "
        "result.startsInUnit(text) {",
    ),
    (
        "page",
        "a capital past the second letter is not seen",
        CAPITAL,
        "if strings.ContainsFunc(word[:min(2, len(word))], unicode.IsUpper) "
        "|| result.startsInUnit(text) {",
    ),
    (
        "page",
        "a space that does not break joins two words, as before",
        "word := strings.Fields(text)[0]",
        'word, _, _ := strings.Cut(text, " ")',
    ),
    (
        "page",
        "the sign of another time takes a capital",
        " || signs.MatchString(text)",
        "",
    ),
    (
        "page",
        "a unit that is no time takes a capital",
        "return is && !unicode",
        "return is && times.MatchString(result.Unit) && !unicode",
    ),
    (
        "page",
        "a word that starts as the unit does keeps its letters",
        "return is && !unicode.IsLetter(next) && ",
        "return is && ",
    ),
    (
        "title",
        "than is looked for after the two words too",
        "compared.FindStringSubmatch(title[:place[0]])",
        "compared.FindStringSubmatch(title)",
    ),
    (
        "title",
        "a title may name another thing before the two words",
        ONE_THING,
        "one.thing < 0",
    ),
    (
        "title",
        "a title speaks of the second thing, whichever leads",
        ONE_THING,
        "one.thing != 1",
    ),
    (
        "title",
        "the first may stand alone after the two words",
        "one.thing != 0 || len(before) == 0",
        "one.thing != 0",
    ),
    (
        "title",
        "any thing may stand after the two words",
        "one.thing != 0 || len(before) == 0",
        "len(before) == 0",
    ),
    (
        "title",
        "the shortest name is found first",
        SORTED,
        "return len(folded(one.name)) - len(folded(other.name))",
    ),
    (
        "title",
        "the names are looked for in the order of the things",
        SORTED,
        "return len(one.name) - len(one.name)",
    ),
    (
        "title",
        "the two words are turned round",
        "reading.Verdicts[reading.Lead].Sign == plus:",
        "reading.Verdicts[reading.Lead].Sign != plus:",
    ),
    (
        "title",
        "the way is that of the first difference",
        "reading.Verdicts[reading.Lead].Sign == plus:",
        "reading.Verdicts[0].Sign == plus:",
    ),
    (
        "title",
        "what is too little has the title of what holds",
        "reading.Verdicts[reading.Lead].Why == Holds\n",
        "(reading.Verdicts[reading.Lead].Why == Holds ||\n"
        "\t\treading.Verdicts[reading.Lead].Why == TooLittle)\n",
    ),
    (
        "foot",
        "where a result is missing the foot has no runs, as before",
        "case len(counts) != 0 && slices",
        "case len(counts) == len(reading.Groups) && slices",
    ),
    (
        "foot",
        "runs that differ are left out where nothing is compared, as signed",
        "\tcase !reading.judged():\n\t\treturn reading.countAlone()\n",
        "",
    ),
    (
        "foot",
        "runs that differ are said for want of a result alone",
        "\tcase !reading.judged():\n",
        "\tcase reading.uncompared():\n",
    ),
    (
        "foot",
        "runs that differ stand under each sentence",
        "\tcase !reading.judged():\n",
        "\tcase len(counts) != 0:\n",
    ),
    (
        "foot",
        "a step is said of two things",
        "len(reading.Groups) > twoThings && reading.hasStep()",
        "reading.hasStep()",
    ),
    (
        "foot",
        "a step is said of runs that all mix",
        "len(reading.Groups) > twoThings && reading.hasStep()",
        "len(reading.Groups) > twoThings",
    ),
    (
        "foot",
        "a step is said of what holds alone",
        "return verdict.Why == Holds || verdict.Why == TooLittle\n",
        "return verdict.Why == Holds\n",
    ),
    (
        "foot",
        "runs that are all alike have an order",
        "run.Cmp(runs[0]) != 0",
        "run.Cmp(runs[0]) >= 0",
    ),
    (
        "foot",
        "a pair of shares differs by per cent, as signed",
        'gaps, count := low+" to "+reading.pointed(high)',
        'gaps, count := low+" to "+reading.amount(high)',
    ),
    (
        "foot",
        "pairs that differ by as much have a span, as signed",
        "case low == high:",
        "case low == high && len(runs) == 0:",
    ),
    (
        "page",
        "the two signs of micro are two",
        "strings.CutPrefix(oneMicro(text), oneMicro(result.Unit))",
        "strings.CutPrefix(text, result.Unit)",
    ),
    (
        "title",
        "T1, a typed thing is not known by what is said of it",
        "thing.Name, thing.Said, thing.Short}",
        "thing.Name, thing.says(), thing.Short}",
    ),
    (
        "title",
        "T2, the way out names the second thing, whichever leads",
        "reading.Groups[reading.Lead+1].Thing.Name",
        "reading.Groups[1].Thing.Name",
    ),
    (
        "title",
        "T3, a thing with no result is not looked for",
        "\tfor index := range reading.Groups {\n"
        "\t\tthing := &reading.Groups[index].Thing\n",
        "\tfor index := range reading.Groups {\n"
        "\t\tif len(reading.Groups[index].Runs) == 0 {\n"
        "\t\t\tcontinue\n\t\t}\n\n"
        "\t\tthing := &reading.Groups[index].Thing\n",
    ),
    (
        "title",
        "T4, than is looked for with a plain space after it",
        "compared.FindStringSubmatch(title[:place[0]]); than != nil {",
        "compared.FindStringSubmatch(title[:place[0]]); than != nil &&\n"
        "\t\tstrings.Contains(strings.ToLower(title[:place[0]]), "
        'than[2]+" ") {',
    ),
    (
        "title",
        "T5, the spaces of a title are not one",
        "text = folded(text)",
        "text = strings.ToLower(text)",
    ),
    (
        "foot",
        "T6, pairs are alike by their runs, not as written",
        "case low == high:",
        "case runs[0].Cmp(runs[len(runs)-1]) == 0:",
    ),
    (
        "canvas",
        "an image does not say whose the difference is, as signed",
        WHOSE,
        'claim += ""',
    ),
    (
        "canvas",
        "an image gives the difference to the second thing",
        WHOSE,
        "claim += with + reading.Groups[1].Thing.says()",
    ),
    (
        "canvas",
        "an image does not say that a miss is not clear, as signed",
        "if verdict.Why == TooLittle {",
        'if verdict.Why == TooLittle && verdict.Short == "" {',
    ),
    (
        "canvas",
        "a row says a name as a sentence does",
        "group.Thing.typed()",
        "group.Thing.says()",
    ),
    (
        "canvas",
        "an image leaves its conditions out",
        'limits != "" {',
        'limits == "" {',
    ),
    (
        "canvas",
        "a page claims the first difference",
        "claim = reading.Verdicts[reading.Lead].Claim",
        "claim = reading.Verdicts[0].Claim",
    ),
    (
        "canvas",
        "a page has the short words of an image",
        "claim = reading.Verdicts[reading.Lead].Claim",
        "claim = reading.Verdicts[reading.Lead].Short",
    ),
)


def loaded(path: pathlib.Path) -> object:
    """Give the script of the sentence, as a module."""
    about = importlib.util.spec_from_file_location("sentence", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


def main() -> None:
    """Try each fault, then the planted ones on the general test alone."""
    sentence = loaded(SENTENCE)
    sentence.verdicts.PLANTED = PLANTED
    general = sentence.GENERAL
    sentence.GENERAL = general.replace('"EveryWord"', '"."')
    sentence.main()
    sentence.GENERAL = general
    armorer, trial = (pathlib.Path(name).resolve() for name in sys.argv[1:3])
    print("the general test alone", flush=True)
    for fault in sentence.verdicts.planted(armorer):
        print(sentence.met(fault, trial / "whole", sys.argv[3]), flush=True)


if __name__ == "__main__":
    main()
