# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
import shutil
import subprocess
import sys
from pathlib import Path

SEEDS = [
    (
        "canvas.go",
        "own",
        '\town := [][]string{{share + tail + ":", row}, {share + ":", values[0], values[1]}}',
        '\town := [][]string{{share + tail + ":", row}, {share + ":", values[1], values[1]}}',
    ),
    (
        "canvas.go",
        "plain",
        "\tplain := [][]string{{gap, row}, {gap, values[0], values[1]}}",
        "\tplain := [][]string{{gap, row}, {gap, values[1], values[1]}}",
    ),
    (
        "canvas.go",
        "order of slower",
        '\tcase said.words.Words[0] == "slower":',
        '\tcase said.words.Words[0] != "slower":',
    ),
    (
        "page.go",
        "outcomes counted twice",
        "\tresult, low, high := reading.Result, reading.Groups[0].Runs, reading.Groups[1].Runs",
        "\tresult, low, high := reading.Result, reading.Groups[1].Runs, reading.Groups[1].Runs",
    ),
    (
        "judge.go",
        "digits of the smallest run",
        "\tif len(levels) == 0 {",
        "\tif len(levels) != 0 {",
    ),
    (
        "judge.go",
        "gap as wide as the upper group",
        "\t\twidest.Cmp(between(high[0], high[len(high)-1])) <= 0 {",
        "\t\twidest.Cmp(between(high[0], high[len(high)-1])) < 0 {",
    ),
    (
        "judge.go",
        "gap as wide as the lower group",
        "\t\twidest.Cmp(between(low[0], low[len(low)-1])) <= 0 ||",
        "\t\twidest.Cmp(between(low[0], low[len(low)-1])) < 0 ||",
    ),
    (
        "read.go",
        "wrong place in difference",
        "\t\treturn refuse(ErrPlace, words.Difference)\n\t}\n\n\tfor",
        "\t\t_ = words.Difference\n\t}\n\n\tfor",
    ),
    (
        "read.go",
        "digits 4 refused",
        "*result.Digits > mostDigits",
        "*result.Digits >= mostDigits",
    ),
    (
        "judge.go",
        "least of digits at ten",
        "\tif least.Sign() == 0 || least.Cmp(ten) >= 0 {",
        "\tif least.Sign() == 0 || least.Cmp(ten) > 0 {",
    ),
    (
        "judge.go",
        "digits grow at ten",
        "grown.Cmp(ten) < 0; digits++",
        "grown.Cmp(ten) <= 0; digits++",
    ),
    ("number.go", "mostTried", "\tmostTried = 12", "\tmostTried = 13"),
    (
        "claim.go",
        "reached",
        "number.Cmp(under) < 0 &&",
        "number.Cmp(under) <= 0 &&",
    ),
    (
        "judge.go",
        "stands equal",
        "size(stands).Cmp(least) < 0",
        "size(stands).Cmp(least) <= 0",
    ),
    (
        "read.go",
        "pairing",
        '(words.Words[0] == "slower") != (words.Ways[0] == "slow")',
        "false",
    ),
    (
        "read.go",
        "judges",
        'typed := judges().FindString(text); typed != ""',
        'typed := judges().FindString(text); typed == "zz"',
    ),
    (
        "read.go",
        "figures in words",
        "figures().FindAllString(result.figured(), -1)",
        "figures().FindAllString(result.Phrase, -1)",
    ),
    ("read.go", "said shared", " || slices.Contains(said, sentence)", ""),
    (
        "read.go",
        "series compared",
        "called = append(called, series.Name, series.Said)",
        "_ = series",
    ),
    (
        "read.go",
        "series quoted",
        'strings.Contains(series.Name+series.Said, "`")',
        "false",
    ),
    ("canvas.go", "image names", "Label: rows,", "Label: nil,"),
    ("canvas.go", "image not clear", 'head += "not clear, "', 'head += ""'),
    ("canvas.go", "empty cover", "len(covers) == 0", "false"),
    ("canvas.go", "zero of a cover", "return []string{zero}", "zero = unit"),
    ("claim.go", "equal values", "if gap.Sign() == 0 {", "if false {"),
    (
        "page.go",
        "missing first",
        "case reading.missing() && (",
        "case false && (",
    ),
    ("page.go", "foot of answers", "if result.Kind == Answers {", "if false {"),
    ("page.go", "none counted", "if first == 0 {", "if false {"),
]


def tested(work: Path, go: str) -> list[str]:
    done = subprocess.run(
        [go, "test", "-count=1", "./internal/result", "./results"],
        cwd=work,
        capture_output=True,
        text=True,
        check=False,
    )
    lines = done.stdout.splitlines()
    failed = sorted(
        {line.split()[2] for line in lines if line.startswith("--- FAIL")}
    )
    return failed or (["stopped"] if done.returncode else [])


def main() -> int:
    if len(sys.argv) != 4:
        print(
            "usage: seeds.py <armorer with the diffs> <a folder that is not there> <go>"
        )
        return 64
    base, work, go = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
    shutil.copytree(base, work)
    control = tested(work, go)
    print(f"control: {control or 'green'}", flush=True)
    if control:
        return 1
    missed = 0
    for name, what, old, new in SEEDS:
        file = work / "internal" / "result" / name
        text = file.read_text()
        if text.count(old) != 1:
            print(f"absent   {name}: {what}")
            continue
        file.write_text(text.replace(old, new))
        failed = tested(work, go)
        file.write_text(text)
        missed += not failed
        print(
            f"{'seen    ' if failed else 'MISSED  '} {name}: {what}: {', '.join(failed)}"
        )
    print(f"{len(SEEDS)} seeds, {missed} missed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
