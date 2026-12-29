# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Counts, on results in short, how far two written levels stand from what was measured, and what each rule would change.

Run from armorer/: python3 -I <this file> <rows> ..., where the rows are those that the levels had before the
rule: git show 3667197d:armorer/internal/result/testdata/published.jsonl. It never asks the reader anything.
"""

import json
import pathlib
import sys
from collections import Counter
from collections.abc import Callable, Iterator
from fractions import Fraction

type Rule = Callable[[Fraction, Fraction, int], bool]
type Pair = tuple[Fraction, Fraction, str]

BASES = json.loads(
    pathlib.Path("internal/result/testdata/bases.json").read_text()
)
HALF = Fraction(1, 2)


def rounded(value: Fraction, digits: int) -> Fraction:
    """Round half away from zero, as the reader does."""
    whole = int(abs(value) * 10**digits + HALF)
    return Fraction(whole if value >= 0 else -whole, 10**digits)


def places(number: str) -> int:
    """Say how many decimals a number is written with."""
    return len(number.partition(".")[2])


def level(statistic: str, runs: list[str]) -> Fraction:
    """Give the median or the mean of the runs."""
    values = sorted(Fraction(run) for run in runs)
    middle = len(values) // 2
    if statistic == "mean":
        return sum(values) / len(values)
    if len(values) % 2:
        return values[middle]
    return (values[middle - 1] + values[middle]) / 2


RULES: dict[str, Rule] = {
    "the measured one, in as many decimals": lambda true, seen, digits: (
        (true and not seen) or seen != rounded(true, digits)
    ),
    "the same, unless under a tenth away": lambda true, seen, digits: (
        (true and not seen)
        or (seen != rounded(true, digits) and abs(seen - true) * 10 >= true)
    ),
    "a tenth": lambda true, seen, _: true and abs(seen - true) * 10 >= true,
    "a quarter": lambda true, seen, _: true and abs(seen - true) * 4 >= true,
    "a half": lambda true, seen, _: true and abs(seen - true) * 2 >= true,
}


def results(path: str) -> Iterator[tuple[list[Pair], int, int]]:
    """Give the pairs of each result of the kind things, the decimals it had and the most it can take."""
    for line in pathlib.Path(path).read_text().splitlines():
        row = json.loads(line)
        more = row.get("more") or {}
        base = BASES[row["of"]]
        if (
            not row.get("runs")
            or more.get("kind", base["kind"]) != "things"
            or not row["says"].get("verdicts")
        ):
            continue
        runs = [
            group.split(",") if group else None
            for group in row["runs"].split("|")
        ]
        statistic = more.get("statistic", base.get("statistic", "median"))
        levels = [level(statistic, group) if group else None for group in runs]
        whys = [verdict.split(" | ")[0] for verdict in row["says"]["verdicts"]]
        pairs = [
            (levels[0], other, why)
            for other, why in zip(levels[1:], whys, strict=True)
        ]
        if len(levels) == 3:
            pairs.append((levels[1], levels[2], "second and third"))
        yield (
            [
                pair
                for pair in pairs
                if pair[0] is not None and pair[1] is not None
            ],
            max(places(value) for value in row["says"]["levels"]),
            max(places(run) for group in runs if group for run in group) + 1,
        )


def breaks(rule: Rule, pair: Pair, digits: int) -> bool:
    """Say whether two levels break a rule, in so many decimals."""
    first, second, _ = pair
    return bool(
        rule(
            abs(second - first),
            abs(rounded(second, digits) - rounded(first, digits)),
            digits,
        )
    )


for path in sys.argv[1:]:
    held = list(results(path))
    print(f"{pathlib.Path(path).name}: {len(held)} results")
    every, off, gone = Counter(), Counter(), Counter()
    for pairs, digits, _ in held:
        for pair in pairs:
            every[pair[2]] += 1
            off[pair[2]] += breaks(RULES["a tenth"], pair, digits)
            gone[pair[2]] += pair[0] != pair[1] and rounded(
                pair[0], digits
            ) == rounded(pair[1], digits)
    for why, count in every.items():
        print(
            f"  {why}: {count} pairs, {off[why]} a tenth or more away, {gone[why]} written as none"
        )
    for name, rule in RULES.items():
        added, still = Counter(), 0
        for pairs, digits, most in held:
            wanted = digits
            while wanted < most and any(
                breaks(rule, pair, wanted) for pair in pairs
            ):
                wanted += 1
            added[wanted - digits] += 1
            still += sum(
                breaks(RULES["a tenth"], pair, wanted) for pair in pairs
            )
        print(
            f"  {name}: {len(held) - added[0]} results change, {added[1]} by one decimal, "
            f"{added[2]} by two; {still} pairs stay a tenth or more away"
        )
