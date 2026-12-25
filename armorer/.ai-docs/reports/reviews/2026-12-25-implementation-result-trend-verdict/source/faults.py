# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Change what the verdict of a trend adds, one thing at a time, and run the tests of the reader.

faults.py <armorer> <an empty folder> <go> <a commit> [<a file of names>]

It is the script of the verdict, the piece before, with other faults planted by hand: each a rule of
a trend asked of the wrong values, of the wrong series, or not asked. The last six are those of the
mutation trial. The rest it finds by itself, in
the lines that <a commit> does not hold. Nothing is written in <armorer>.
"""

import importlib.util
import pathlib

BEFORE = (
    pathlib.Path(__file__).resolve().parents[2]
    / "2026-12-25-implementation-result-verdict/source/faults.py"
)
OTHER = "\t\tother := result.compare(&first, &last)\n"
RUNS = "\truns := exact(series[place].Runs)\n"
SERIES = "\t\truns = append(runs, exact(series.Runs)...)\n"
PLANTED = (
    (
        "ends",
        "an end counts the marks, and not the values",
        RUNS,
        RUNS
        + "\tall, half := series[place].Runs, int(result.Claims.Ends.Num().Int64())\n"
        "\n\tif len(all) >= half {\n\t\treturn result.group(series[place].Thing, exact(all[:half])),\n"
        "\t\t\tresult.group(series[place].Thing, exact(all[len(all)-half:]))\n\t}\n\n",
    ),
    (
        "ends",
        "most is asked only of a change that holds",
        OTHER,
        OTHER + "\n\t\tif other.Why != Holds {\n\t\t\tcontinue\n\t\t}\n",
    ),
    (
        "ends",
        "most is asked only of a series that is claimed",
        "if name == result.Claims.Series[0] {",
        "if name == result.Claims.Series[0] || !slices.Contains(result.Claims.Series, name) {",
    ),
    (
        "ends",
        "most is asked only of a series that is not claimed",
        "if name == result.Claims.Series[0] {",
        "if slices.Contains(result.Claims.Series, name) {",
    ),
    (
        "ends",
        "most is asked only of a change the same way",
        OTHER,
        OTHER + "\n\t\tif other.Sign != most.Sign {\n\t\t\tcontinue\n\t\t}\n",
    ),
    (
        "ends",
        "the first series stands for the first that is claimed",
        "if name == result.Claims.Series[0] {",
        "if index == 0 {",
    ),
    (
        "ends",
        "the start holds the end too",
        "runs[:ends]",
        "runs[:min(len(runs), ends*2)]",
    ),
    (
        "ends",
        "the values are put in order before the ends are cut",
        RUNS,
        "\truns := sorted(exact(series[place].Runs))\n",
    ),
    (
        "judge",
        "the start is judged against the end",
        "result.compare(&ends[0], &ends[1])",
        "result.compare(&ends[1], &ends[0])",
    ),
    (
        "judge",
        "each end is judged against the first start",
        "result.compare(&ends[0], &ends[1])",
        "result.compare(&groups[0], &ends[1])",
    ),
    (
        "judge",
        "the first claim leads a trend",
        "\treading.setLead()\n",
        "\treading.setLead()\n\n\tif result.Kind == Trend && len(reading.Verdicts) > 0 {\n"
        "\t\treading.Lead = 0\n\t}\n",
    ),
    (
        "digits",
        "the decimals of the claimed series alone are read",
        "range reading.Result.Series {",
        "range reading.Result.Series[:0] {",
    ),
    (
        "ends",
        "a gap inside an end counts as a value",
        RUNS,
        RUNS + "\tif all := series[place].Runs; true {\n"
        "\t\tfor !all[0].measured() {\n\t\t\tall = all[1:]\n\t\t}\n\n"
        "\t\tfor !all[len(all)-1].measured() {\n\t\t\tall = all[:len(all)-1]\n\t\t}\n\n"
        "\t\thalf := int(result.Claims.Ends.Num().Int64())\n\n"
        "\t\treturn result.group(series[place].Thing, exact(all[:half])),\n"
        "\t\t\tresult.group(series[place].Thing, exact(all[len(all)-half:]))\n\t}\n\n",
    ),
    (
        "digits",
        "the decimals between the ends are not read",
        SERIES,
        "\t\tif reading.Result.Claims != nil {\n"
        "\t\t\tfirst, last := reading.Result.ended(series.Name)\n"
        "\t\t\truns = slices.Concat(runs, first.Runs, last.Runs)\n\t\t}\n",
    ),
    (
        "digits",
        "the least value of every series stands for the least level",
        SERIES,
        SERIES + "\t\tlevels = append(levels, exact(series.Runs)...)\n",
    ),
    (
        "ends",
        "a series with no percent is not compared",
        OTHER,
        OTHER
        + "\n\t\tif other.part == nil || most.part == nil {\n\t\t\tcontinue\n\t\t}\n",
    ),
    (
        "ends",
        "the refusal names the first series of the data",
        'changes as much as "+result.Claims.Series[0]',
        'changes as much as "+result.Series[0].Name',
    ),
    (
        "ends",
        "of shares most is asked in points alone",
        "|| reaches(other.part, most.part)",
        "|| result.Unit != percent && reaches(other.part, most.part)",
    ),
)


def loaded(path: pathlib.Path) -> object:
    """Give the script of the verdict, as a module."""
    about = importlib.util.spec_from_file_location("verdict", path)
    module = importlib.util.module_from_spec(about)
    about.loader.exec_module(module)
    return module


if __name__ == "__main__":
    verdict = loaded(BEFORE)
    verdict.PLANTED = PLANTED
    verdict.main()
