# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the fixes of the sentence add to the reader, one thing at a time.

faults.py <armorer> <an empty folder> <go> <the commit of the sentence> [<a file of names>]

It is the script of the sentence, on the lines of the fixes, with the faults planted by hand below:
each a rule of the review made as it was, or a little too wide. Nothing is written in <armorer>.
Each run of the tests has a ceiling of memory and of time.
"""

import importlib.util
import pathlib

SENTENCE = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-sentence/source/faults.py"
)
PLANTED = (
    (
        "digits",
        "every share is held as it is said, as before",
        "\tcase share && verdict.neverReaches():\n",
        "\tcase share:\n",
    ),
    (
        "digits",
        "a share that no digits write is held by the rule",
        "\tcase share && verdict.neverReaches():\n",
        "\tcase share && verdict.neverReaches() && reading.digits < 0:\n",
    ),
    (
        "digits",
        "the digits are looked for from those typed, as before",
        "\t\tfor digits := range mostDigits + 1 {\n\t\t\treading.digits = digits\n",
        "\t\tfor digits := reading.digits + 1; digits <= mostDigits; digits++ {\n"
        "\t\t\treading.digits = digits\n",
    ),
    (
        "page",
        "before rounding wherever the share is not whole",
        "\tif under(part, &reading.Result.Rule.Percent.Rat) {\n",
        "\tif part != nil && !part.IsInt() {\n",
    ),
    (
        "page",
        "before rounding is asked of the first verdict",
        "reading.shown(&reading.Verdicts[reading.Lead])",
        "reading.shown(&reading.Verdicts[0])",
    ),
    (
        "page",
        "a capital anywhere keeps the phrase",
        'if capital >= 0 && !strings.Contains(text[:capital], " ") {',
        "if capital >= 0 {",
    ),
    (
        "page",
        "a span is one value where its runs are equal, not as written",
        "\t\tvalues := span(signed(runs[0], reading.digits), "
        "signed(runs[len(runs)-1], reading.digits))\n",
        "\t\tvalues := signed(runs[0], reading.digits)\n"
        "\t\tif runs[0].Cmp(runs[len(runs)-1]) == 0 {\n"
        '\t\t\tvalues = "each " + values\n\t\t} else {\n'
        '\t\t\tvalues = "from " + values + " to " + '
        "signed(runs[len(runs)-1], reading.digits)\n\t\t}\n",
    ),
    (
        "page",
        "two things with one run each share it, as before",
        '" each of " + strings.Join(names, " and ")',
        '" of " + strings.Join(names, " and of ")',
    ),
    (
        "page",
        "M1, before rounding is asked of the gap",
        "\t_, part := reading.shown(&reading.Verdicts[reading.Lead])\n"
        "\tif under(part, &reading.Result.Rule.Percent.Rat) {\n",
        "\tgap, _ := reading.shown(&reading.Verdicts[reading.Lead])\n"
        "\tif under(gap, reading.Verdicts[reading.Lead].needs) {\n",
    ),
    (
        "page",
        "M2, a span forgets the signs",
        "\tif first == last {\n",
        "\tif strings.TrimLeft(first, plus+minus) == strings.TrimLeft(last, plus+minus) {\n",
    ),
    (
        "page",
        "M3, a byte is taken for a letter",
        'if capital >= 0 && !strings.Contains(text[:capital], " ") {',
        "if capital == 0 || capital == 1 {",
    ),
    (
        "page",
        "M5, a share of the first is one of the thing that leads",
        "reading.written(&reading.Groups[0])",
        "reading.written(&reading.Groups[reading.Lead])",
    ),
    (
        "page",
        "M6, before rounding is said only where the percent asks more",
        "\tif under(part, &reading.Result.Rule.Percent.Rat) {\n",
        "\tif reading.Verdicts[reading.Lead].byShare && "
        "under(part, &reading.Result.Rule.Percent.Rat) {\n",
    ),
    (
        "digits",
        "the fewest digits, whatever they make of a difference, as the review tried",
        "[]bool{false, true}",
        "[]bool{true}",
    ),
    (
        "digits",
        "digits that blur are never told",
        "[]bool{false, true}",
        "[]bool{false}",
    ),
    (
        "digits",
        "the levels go back to digits that blur, as before",
        "if !reading.hides() && !reading.blurs() {\n\t\t\treturn true",
        "if !reading.hides() {\n\t\t\treturn true",
    ),
    (
        "digits",
        "what is missing is asked for its levels",
        "\t\tif verdict.Why != Holds {\n\t\t\treturn false\n\t\t}\n\n\t\tgap, _, share",
        "\t\tgap, _, share",
    ),
)


def loaded(path: pathlib.Path) -> object:
    """Give the script of the sentence, as a module."""
    about = importlib.util.spec_from_file_location("sentence", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


if __name__ == "__main__":
    sentence = loaded(SENTENCE)
    sentence.verdicts.PLANTED = PLANTED
    sentence.main()
