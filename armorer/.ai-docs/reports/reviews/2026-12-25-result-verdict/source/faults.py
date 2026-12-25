# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change the verdicts of a result, one thing at a time, and run the tests of the reader.

faults.py <armorer> <an empty folder> <go> <a commit> [<a file of names>]

It reads what both pieces wrote, the verdict and that of a trend, whole: the second gives the
first more groups to meet, so a fault of the first may show only now. Beside the faults that it
finds by itself, it plants those of the two scripts before, those of a critic that every test had
passed, and one for each rule that the review added. Nothing is written in <armorer>.
"""

import importlib.util
import pathlib

HERE = pathlib.Path(__file__).resolve().parents[2]
NAME = "2026-12-25-implementation-result-{}/source/faults.py"
MOVED = "the first verdict alone is checked"
CHECKED = (
    "return slices.ContainsFunc(reading.Verdicts, func(verdict Verdict) bool {\n"
    "\t\treturn (verdict.Why == Holds || "
)
JUDGED = "(verdict.Why == Holds || verdict.Why == TooLittle) && !reading.finds"
LARGER = "reaches(other.part, most.part)"
MORE = "\tfor reading.digits < mostPlaces(runs)+oneMore && "
PLANTED = (
    (
        "ends",
        "most stands where another ties in percent alone",
        LARGER,
        f"({LARGER} && other.part.Cmp(most.part) != 0)",
    ),
    (
        "ends",
        "most is asked of the percent as it is written",
        LARGER,
        "(other.part != nil && most.part != nil && "
        "rounded(other.part, 0).Cmp(rounded(most.part, 0)) >= 0)",
    ),
    (
        "ends",
        "most is asked only of a first series that holds",
        "!result.Claims.Most {",
        "!result.Claims.Most || verdicts[0].Why != Holds {",
    ),
    (
        "ends",
        "the thing of a trend keeps its name alone",
        "return result.group(series[place].Thing, runs[:ends]),\n"
        "\t\tresult.group(series[place].Thing, runs[len(runs)-ends:])",
        "return result.group(&Thing{Name: name}, runs[:ends]),\n"
        "\t\tresult.group(&Thing{Name: name}, runs[len(runs)-ends:])",
    ),
    (
        "digits",
        "a miss of a trend is not looked for in its levels",
        JUDGED,
        JUDGED.replace(
            "verdict.Why == TooLittle",
            "verdict.Why == TooLittle && reading.Result.Kind == Things",
        ),
    ),
    (
        "digits",
        "the first two claims alone are looked at",
        CHECKED,
        CHECKED.replace(
            "reading.Verdicts,",
            "reading.Verdicts[:min(len(reading.Verdicts), 2)],",
        ),
    ),
    (
        "digits",
        "the first verdict alone is looked at",
        CHECKED,
        CHECKED.replace(
            "reading.Verdicts,",
            "reading.Verdicts[:min(len(reading.Verdicts), 1)],",
        ),
    ),
    (
        "digits",
        "a trend takes no decimal past those of its values",
        MORE,
        MORE + "(reading.Result.Kind != Trend || "
        "reading.digits < mostPlaces(runs)) && ",
    ),
    (
        "digits",
        "a trend asks a decimal more of its starts alone",
        "\t\t\treturn group.Level != nil && ",
        "\t\t\treturn (reading.Result.Kind != Trend || slices.IndexFunc(reading.Groups, "
        "func(one Group) bool {\n\t\t\t\treturn one.Level == group.Level\n\t\t\t})%2 == 0) "
        "&& group.Level != nil && ",
    ),
    (
        "digits",
        "the levels of the first two claims alone give the decimals",
        "\t\tif reading.Groups[index].Level != nil {",
        "\t\tif index < 4 && reading.Groups[index].Level != nil {",
    ),
    (
        "digits",
        "the starts of a trend alone give the decimals",
        "\t\tif reading.Groups[index].Level != nil {",
        "\t\tif (reading.Result.Kind != Trend || index%2 == 0) && "
        "reading.Groups[index].Level != nil {",
    ),
    (
        "digits",
        "a trend with no claims has no decimals",
        "reading.Result.Kind == Outcomes || len(levels) == 0",
        "reading.Result.Kind == Outcomes",
    ),
    (
        "digits",
        "an outcome of runs that read as none passes",
        "reading.Result.Kind == Outcomes || len(levels) == 0 {\n",
        "len(levels) == 0 {\n",
    ),
    (
        "digits",
        "the level of a pair is not looked at",
        "numbers = append(numbers, runs...)",
        "numbers = runs",
    ),
    (
        "digits",
        "the runs of a pair are not looked at",
        "numbers = append(numbers, runs...)",
        "numbers = append(numbers, runs[:0]...)",
    ),
    (
        "digits",
        "the search for digits starts from none",
        "\tfor reading.digits < mostDigits {",
        "\treading.digits = 0\n\tfor reading.digits < mostDigits {",
    ),
    (
        "digits",
        "what holds may be written under the rule",
        "missed == (verdict.Why == Holds)",
        "!missed && verdict.Why != Holds",
    ),
    (
        "digits",
        "a miss may be written as if it held",
        "missed == (verdict.Why == Holds)",
        "missed && verdict.Why == Holds",
    ),
    (
        "digits",
        "the least of the rule is not asked of the levels",
        "under(gap, verdict.least) || ",
        "",
    ),
    (
        "digits",
        "the percent of the rule is not asked of the levels",
        " || under(reached, verdict.asks)",
        "",
    ),
    (
        "digits",
        "the larger of the two asked stands for both",
        "under(gap, verdict.least) || under(reached, verdict.asks)",
        "under(gap, verdict.needs)",
    ),
    (
        "digits",
        "a share that holds is asked by the levels as they stand",
        "part != nil && verdict.Why == Holds {",
        "part != nil && verdict.Why == Missing {",
    ),
    (
        "digits",
        "a miss is asked as it is said too",
        "part != nil && verdict.Why == Holds {",
        "part != nil {",
    ),
    (
        "digits",
        "a share takes the digit more where neither is found",
        " && alike(part, verdict.part, digits+1) {",
        " {",
    ),
    (
        "digits",
        "a share under a hundred is told with its digit more",
        "\tsaid = rounded(verdict.part, digits).Cmp(big.NewRat(hundred, 1)) < 0\n\n",
        "",
        "\t\tdigits++\n\t}\n\n\treturn digits, said\n",
        "\t\tdigits++\n\t}\n\n\tsaid = rounded(verdict.part, digits)."
        "Cmp(big.NewRat(hundred, 1)) < 0\n\n\treturn digits, said\n",
    ),
    (
        "digits",
        "points that stray are refused",
        "\t\treturn (verdict.Why == Holds || ",
        "\t\treturn reading.strays() || (verdict.Why == Holds || ",
    ),
    (
        "digits",
        "points are held to the percent as a share is said",
        "\t\tif !share && reading.digits < mostDigits {\n\t\t\tplaces++\n\t\t}\n\n",
        "",
    ),
    (
        "digits",
        "a share is held to the percent as points are",
        "if !share && reading.digits < mostDigits {",
        "if reading.digits < mostDigits {",
    ),
    (
        "digits",
        "points are held with a decimal more at any digits",
        "if !share && reading.digits < mostDigits {",
        "if !share {",
    ),
    (
        "digits",
        "what holds is asked as a whole percent",
        "reached = rounded(part, places)",
        "reached = rounded(part, min(places, 1))",
    ),
    (
        "digits",
        "the least is asked only where it is the larger",
        "under(gap, verdict.least) || ",
        "!verdict.byShare && under(gap, verdict.least) || ",
    ),
    (
        "digits",
        "the percent is asked only where it is the larger",
        " || under(reached, verdict.asks)",
        " || verdict.byShare && under(reached, verdict.asks)",
    ),
    (
        "digits",
        "the first difference of a pair alone is looked at",
        "numbers = append(numbers, runs...)",
        "numbers = append(numbers, runs[0])",
    ),
    (
        "digits",
        "a level of an outcome asks a decimal more",
        "return reading.Result.Kind != Outcomes &&",
        "return reading.Result.Kind != Answers &&",
    ),
    (
        "digits",
        "a fall has no decimal of its share, and no more digits",
        "if !alike(part, verdict.part, digits) && ",
        "if verdict.Sign == plus && !alike(part, verdict.part, digits) && ",
        "if !said || verdict.Why != Holds && !missed {",
        "if verdict.Sign != plus || !said || verdict.Why != Holds && !missed {",
    ),
    (
        "digits",
        "a trend asks no more digits for its points",
        "if !said || verdict.Why != Holds && !missed {",
        "if reading.Result.Kind == Trend || !said || verdict.Why != Holds && !missed {",
    ),
    (
        "digits",
        "the first difference alone asks more digits",
        "\treturn slices.ContainsFunc(reading.Verdicts, func(verdict Verdict) bool {\n"
        "\t\t_, said",
        "\treturn slices.ContainsFunc(reading.Verdicts[:min(len(reading.Verdicts), 1)], "
        "func(verdict Verdict) bool {\n\t\t_, said",
    ),
    (
        "digits",
        "a share told with a decimal asks no more digits",
        "return !alike(part, verdict.part, shortest(verdict.part, verdict.asks))",
        "whole, _ := reading.share(&verdict)\n\n"
        "\t\treturn !alike(part, verdict.part, whole)",
    ),
    (
        "digits",
        "a miss told with a decimal asks no more digits",
        "if !said || verdict.Why != Holds && !missed {",
        "if !said || verdict.Why != Holds && missed == missed {",
    ),
    (
        "digits",
        "the levels never go back to what hides nothing",
        "\tfor reading.digits > start && reading.hides() {\n\t\treading.digits--\n\t}\n",
        "\t_ = start\n",
    ),
    (
        "digits",
        "the first two claims alone ask a decimal more",
        "\t\tslices.ContainsFunc(reading.Groups, func(group Group) bool {",
        "\t\tslices.ContainsFunc(reading.Groups[:min(len(reading.Groups), 4)], "
        "func(group Group) bool {",
    ),
    (
        "digits",
        "the refusal shows the digits of things alone",
        "\tif reading.Result.Digits != nil {\n\t\tfound",
        "\tif reading.Result.Digits != nil && reading.Result.Kind == Things {\n\t\tfound",
    ),
    (
        "judge",
        "a least alone is not asked of runs that may mix",
        "|| verdict.change.Cmp(verdict.needs) < 0:",
        "|| (*result.Rule.Apart || result.Rule.Percent != nil) && "
        "verdict.change.Cmp(verdict.needs) < 0:",
    ),
    (
        "judge",
        "the difference is judged with twelve decimals",
        "way := between(first.Level, second.Level)",
        "way := rounded(between(first.Level, second.Level), 12)",
    ),
    (
        "number",
        "the share is judged with twelve decimals",
        "return part.Mul(part, big.NewRat(hundred, 1))",
        "return rounded(part.Mul(part, big.NewRat(hundred, 1)), 12)",
    ),
    (
        "claim",
        "a miss in the unit loses its thousands",
        "return written(change, digits) + noBreak",
        "return size(change).FloatString(digits) + noBreak",
    ),
    (
        "judge",
        "a thing with no runs beside one with a single run has one run",
        "\tif len(first.Runs) == 0 || len(second.Runs) == 0 {\n",
        "\tif len(first.Runs)+len(second.Runs) == 1 {\n\t\treturn Verdict{Why: OneRun}\n\t}\n\n"
        "\tif len(first.Runs) == 0 || len(second.Runs) == 0 {\n",
    ),
    (
        "judge",
        "what is mixed has no sign",
        "\t\tverdict.Why = Mixed\n",
        '\t\tverdict.Why, verdict.Sign = Mixed, ""\n',
    ),
    (
        "judge",
        "the least of a trend sets its percent aside",
        "\tif rule.Percent == nil {",
        "\tif rule.Percent == nil || result.Kind == Trend && rule.Least != nil {",
        "func (verdict *Verdict) ask(rule *Rule, ",
        "func (verdict *Verdict) ask(result *Result, rule *Rule, ",
        "verdict.ask(result.Rule, ",
        "verdict.ask(result, result.Rule, ",
    ),
    (
        "judge",
        "a trend that falls may touch its start",
        "!apart(first.Runs, second.Runs):",
        "!apart(first.Runs, second.Runs) && (result.Kind != Trend || "
        "way.Sign() > 0 ||\n\t\tsorted(first.Runs)[0].Cmp("
        "sorted(second.Runs)[len(second.Runs)-1]) != 0):",
    ),
    (
        "judge",
        "the percent is asked of the smaller level",
        "Mul(size(from), verdict.asks)",
        "Mul(slices.MinFunc([]*big.Rat{size(from), size(verdict.level)}, "
        "(*big.Rat).Cmp), verdict.asks)",
    ),
    (
        "claim",
        "a long unit leaves the table in a miss",
        "return written(change, digits) + noBreak + reading.Result.apart()",
        "if utf8.RuneCountInString(reading.Result.apart()) > longUnit {\n"
        "\t\treturn written(change, digits)\n\t}\n\n"
        "\treturn written(change, digits) + noBreak + reading.Result.apart()",
    ),
    (
        "claim",
        "what holds may be written under what is asked",
        "under(number, asked) == under(short, asked)",
        "(!under(number, asked) || under(short, asked))",
    ),
)


def loaded(name: str) -> object:
    """Give the script of one of the two pieces, as a module."""
    about = importlib.util.spec_from_file_location(
        name, HERE / NAME.format(name)
    )
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


if __name__ == "__main__":
    verdict, trend = loaded("verdict"), loaded("trend-verdict")
    before = [fault for fault in verdict.PLANTED if fault[1] != MOVED]
    verdict.PLANTED = (*before, *trend.PLANTED, *PLANTED)
    verdict.main()
