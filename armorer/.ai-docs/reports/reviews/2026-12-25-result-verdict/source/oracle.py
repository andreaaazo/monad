# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later
"""Say what a result says, by the rule as the doc of the reader writes it, apart from the code.

oracle.py list <a list of rows>...       hold each row of things and of a trend to the rule
oracle.py make <how many> <file> <file>  results near the limits, and what each should say
oracle.py hold <file> <file>             compare two files of answers, one for each line

It is the page `.ai-docs/code/internal/result.md`, "How a difference is judged", written again in
exact fractions. It reads no code of the reader, and shares none with it.
"""

import dataclasses
import json
import pathlib
import random
import sys
from fractions import Fraction

HUNDRED = 100
HIDDEN = "refused: digits that hide what was measured: /digits: "
LEAST_ENDS = 3
LONG_UNIT = 6
MINUS = "\u2212"
MOST_DIGITS = 4
NO_BREAK = "\u00a0"
SMALLER = "write the runs in a smaller unit"
TEN = 10


def rounded(number: Fraction, digits: int) -> Fraction:
    """Round a number as a reader does, a half away from none."""
    scaled = abs(number) * TEN**digits
    whole = (2 * scaled.numerator + scaled.denominator) // (
        2 * scaled.denominator
    )
    return Fraction(-whole if number < 0 else whole, TEN**digits)


def places(number: Fraction) -> int:
    """Count the decimals of a number."""
    digits = 0
    while (number * TEN**digits).denominator != 1:
        digits += 1
    return digits


def written(number: Fraction, digits: int) -> str:
    """Write the size of a number, its thousands parted."""
    short = rounded(abs(number), digits)
    whole = int(short)
    part = str(int((short - whole) * TEN**digits)).rjust(digits, "0")
    return f"{whole:,}" + (f".{part}" if digits else "")


def level_of(runs: list, mean: bool) -> Fraction:
    """Give the mean or the median."""
    ordered, half = sorted(runs), len(runs) // 2
    if mean:
        return sum(ordered) / len(ordered)
    if len(ordered) % 2:
        return ordered[half]
    return (ordered[half - 1] + ordered[half]) / 2


def shortest(number: Fraction, asked: Fraction | None) -> int:
    """Give the fewest decimals that neither hide a number nor take it over a limit."""
    digits = 0
    while (rounded(number, digits) == 0) != (number == 0) or (
        asked is not None
        and (number < asked) != (rounded(number, digits) < asked)
    ):
        digits += 1
    return digits


@dataclasses.dataclass
class Rule:
    """What the study asks, and how it writes."""

    apart: bool
    percent: Fraction | None = None
    least: Fraction | None = None
    unit: str = "ms"
    mean: bool = False
    digits: int | None = None


class Difference:
    """One line of runs against another."""

    def __init__(self, first: list, second: list, rule: Rule) -> None:
        """Judge the two, in the order in which the rule is asked."""
        self.rule, self.why, self.sign = rule, "missing", ""
        if not first or not second:
            return
        self.start = level_of(first, rule.mean)
        self.end = level_of(second, rule.mean)
        self.change = abs(self.end - self.start)
        self.part = (
            self.change / abs(self.start) * HUNDRED if self.start else None
        )
        self.sign = "+" if self.end > self.start else MINUS
        if self.change == 0:
            self.sign = ""
        share = abs(self.start) * (rule.percent or 0) / HUNDRED
        self.by_share = rule.percent is not None and share >= (rule.least or 0)
        self.needs = max(share, rule.least or Fraction(0))
        mixes = max(first) >= min(second) and max(second) >= min(first)
        if 1 in (len(first), len(second)):
            self.why = "one run"
        elif rule.apart and mixes:
            self.why = "mixed"
        elif self.change == 0 or self.change < self.needs:
            self.why = "too little"
        else:
            self.why = "holds"

    def shown(self, digits: int) -> tuple:
        """Give what who subtracts the written levels finds, and as a share."""
        start = rounded(self.start, digits)
        gap = abs(rounded(self.end, digits) - start)
        return gap, gap / abs(start) * HUNDRED if start else None

    def share(self, digits: int) -> tuple:
        """Give the decimals of the share, and whether it is said as one."""
        if self.part is None:
            return 0, False
        fewest = shortest(self.part, self.rule.percent)
        said = rounded(self.part, fewest) < HUNDRED
        found = self.shown(digits)[1]
        if found is None or rounded(found, fewest) == rounded(
            self.part, fewest
        ):
            return fewest, said
        more = rounded(found, fewest + 1) == rounded(self.part, fewest + 1)
        return fewest + more, said

    def as_share(self, digits: int) -> bool:
        """Say whether it is written as a share."""
        said = self.share(digits)[1] and self.rule.unit != "%"
        return said and (self.why == "holds" or self.by_share)

    def crosses(self, digits: int) -> bool:
        """Find a difference that is written on the other side of the rule."""
        gap, part = self.shown(digits)
        least, percent = self.rule.least, self.rule.percent
        if part is not None and self.why == "holds":
            more = not self.as_share(digits) and digits < MOST_DIGITS
            part = rounded(part, self.share(digits)[0] + more)
        missed = (least is not None and gap < least) or (
            None not in (percent, part) and part < percent
        )
        return missed == (self.why == "holds")

    def lost(self, digits: int) -> bool:
        """Find a difference that who subtracts the written levels does not get."""
        if self.why not in ("holds", "too little") or self.change == 0:
            return False
        gap, part = self.shown(digits)
        if gap == 0 or self.crosses(digits):
            return True
        if self.as_share(digits):
            fewest = self.share(digits)[0]
            return part is None or rounded(part, fewest) != rounded(
                self.part, fewest
            )
        if self.why == "holds":
            return False
        fewest = shortest(self.change, self.needs)
        return rounded(gap, fewest) != rounded(self.change, fewest)

    def strays(self, digits: int) -> bool:
        """Find a share, said or in points, that the levels do not give whole."""
        written = self.why == "holds" or (
            self.why == "too little" and self.as_share(digits)
        )
        if not written or not self.share(digits)[1]:
            return False
        part, fewest = (
            self.shown(digits)[1],
            shortest(self.part, self.rule.percent),
        )
        return part is None or rounded(part, fewest) != rounded(
            self.part, fewest
        )

    def says(self, digits: int) -> str:
        """Write the verdict, its claim and how a table says it."""
        if self.why in ("missing", "one run"):
            return f"{self.why} |  | {self.why}"
        if self.why == "mixed":
            return "mixed | Not clear | not clear"
        unit = "points" if self.rule.unit == "%" else self.rule.unit
        if self.as_share(digits):
            short = self.sign + written(self.part, self.share(digits)[0]) + "%"
            claim = short
        elif self.why == "holds":
            number = self.sign + written(self.shown(digits)[0], digits)
            long = len(unit) > LONG_UNIT
            claim = number if long else f"{number} {unit}"
            short = f"{number}{' ' if long else NO_BREAK}{unit}"
        else:
            fewest = shortest(self.change, self.needs)
            short = self.sign + written(self.change, fewest) + NO_BREAK + unit
        if self.why == "too little":
            claim = "Not clear"
        return f"{self.why} | {claim} | {short}"


class Reading:
    """The levels that are written, and the differences between them."""

    def __init__(
        self, lines: list, pairs: list, runs: list, rule: Rule
    ) -> None:
        """Keep each line with its level; the runs are all that share the scale."""
        self.rule, self.lines = rule, [line for line in lines if line]
        self.levels = [level_of(line, rule.mean) for line in self.lines]
        self.stand = self.levels or runs
        self.found = [Difference(*pair, rule) for pair in pairs]
        self.most = max(map(places, runs), default=0)

    def hides(self, digits: int) -> bool:
        """Find what the decimals hide."""
        return any(
            number and rounded(number, digits) == 0 for number in self.stand
        ) or any(one.lost(digits) for one in self.found)

    def digits(self) -> int:
        """Give the decimals that the levels take by themselves."""
        least = min((abs(one) for one in self.stand if one), default=TEN)
        digits = 0
        if least < TEN:
            digits, grown = 2, least * HUNDRED
            while grown < TEN:
                digits, grown = digits + 1, grown * TEN
            digits = min(digits, self.most)
        digits += any(
            level not in line
            and rounded(level, digits) != rounded(level, digits + 1)
            for level, line in zip(self.levels, self.lines, strict=True)
        )
        start = digits
        while digits <= self.most and (
            self.hides(digits) or any(one.strays(digits) for one in self.found)
        ):
            digits += 1
        while digits > start and self.hides(digits):
            digits -= 1
        return digits

    def says(self) -> dict:
        """Give the whole answer, or the refusal."""
        asked = self.rule.digits
        digits = self.digits() if asked is None else asked
        if self.hides(digits):
            for more in range(digits + 1, MOST_DIGITS + 1):
                if not self.hides(more):
                    return {"refused": f"{HIDDEN}write {more}"}
            out = "" if asked is None else "leave it out, or "
            return {"refused": HIDDEN + out + SMALLER}
        return {
            "levels": [
                (MINUS if rounded(level, digits) < 0 else "")
                + written(level, digits)
                for level in self.levels
            ],
            "signs": [one.sign for one in self.found],
            "verdicts": [one.says(digits) for one in self.found],
        }


def largest(series: dict, claims: dict, rule: Rule) -> str | None:
    """Refuse the claim that the first series changes most, where it does not."""
    ends = claims["ends"]
    one, *others = (
        Difference(runs[:ends], runs[-ends:], rule)
        for runs in [series[claims["series"][0]]]
        + [runs for name, runs in series.items() if name != claims["series"][0]]
    )
    names = [name for name in series if name != claims["series"][0]]
    for name, other in zip(names, others, strict=True):
        if other.change >= one.change or (
            None not in (other.part, one.part) and other.part >= one.part
        ):
            return (
                "refused: a first series that does not change most: /claims/most: leave it out, "
                "or claim first the series that changes most, if one does both in the unit and in "
                f"percent: {name} changes as much as {claims['series'][0]}"
            )
    return None


def says(lines: list, rule: Rule, claims: dict | None, trend: bool) -> dict:
    """Read a result in short: the things, or the series of a trend with its claims."""
    runs = [run for line in lines for run in line]
    if not trend:
        pairs = [(lines[0], line) for line in lines[1:]]
        return Reading(lines, pairs, runs, rule).says()
    series = dict(zip(("one", "two", "three", "four"), lines, strict=False))
    if claims is None:
        return Reading([], [], runs, rule).says()
    refused = claims.get("most") and largest(series, claims, rule)
    if refused:
        return {"refused": refused}
    ends = claims["ends"]
    pairs = [
        (series[name][:ends], series[name][-ends:]) for name in claims["series"]
    ]
    return Reading(
        [end for pair in pairs for end in pair], pairs, runs, rule
    ).says()


def lines_of(short: str) -> list:
    """Read the runs of each line, past those that are missing."""
    return [
        [Fraction(run) for run in line.split(",") if run and run != "null"]
        for line in short.split("|")
    ]


def rule_of(more: dict) -> Rule:
    """Read the rule of a row over the base of its kind."""
    asked = more.get("rule") or {"apart": True}
    limits = {
        name: Fraction(str(asked[name]))
        for name in ("percent", "least")
        if name in asked
    }
    return Rule(
        apart=asked["apart"],
        unit=more["unit"],
        mean=more.get("statistic") == "mean",
        digits=more.get("digits"),
        **limits,
    )


def held(path: pathlib.Path) -> tuple:
    """Hold each row of a list to the rule, and say how many there are."""
    bases = json.loads((path.parent / "bases.json").read_text())
    tried, wrong = 0, []
    for line in path.read_text().splitlines():
        row = json.loads(line)
        whole = bases[row["of"]] | row.get("more", {})
        if whole["kind"] not in ("things", "trend") or not row.get("runs"):
            continue
        tried += 1
        trend = whole["kind"] == "trend"
        got = says(
            lines_of(row["runs"]), rule_of(whole), whole.get("claims"), trend
        )
        wrong += [
            (row["name"], name, got.get(name), want)
            for name, want in row["says"].items()
            if name in ("levels", "refused", "signs", "verdicts")
            and got.get(name, []) != want
        ]
    return tried, wrong


def number_near(chance: random.Random, base: float, whole: bool) -> str:
    """Give a run near a level, as a person writes it."""
    if whole:
        return str(chance.randint(max(1, int(base) - 3), int(base) + 3))
    return str(
        round(base * chance.uniform(0.93, 1.07), chance.choice([0, 1, 2, 3]))
    )


def near(chance: random.Random) -> tuple:
    """Make a result that stands near a limit of its rule."""
    whole, trend = chance.random() < 1 / 2, chance.random() < 1 / 3
    base = chance.choice(
        [5, 12, 30, 95, 140, 1100, 0.4, 0.05][: 6 + 2 * (not whole)]
    )
    count = LEAST_ENDS if trend else chance.choice([1, 2, 3, 3, 3, 6, 7])
    lines = []
    for _ in range(chance.choice([1, 2, 2, 3])):
        ways = [
            base * chance.choice([1, 1.02, 1.05, 1.075, 1.1, 0.9, 0.925])
            for _ in range(1 + trend)
        ]
        ways[-1] *= chance.choice([1, 1, 1.125, 1.5, 2, 2.005, 3])
        lines.append(
            ",".join(
                number_near(chance, way, whole)
                for way in ways
                for _ in range(count)
            )
        )
    rule = {"apart": trend or chance.random() < 1 / 2}
    if chance.random() < 4 / 5:
        rule["percent"] = chance.choice([10, 10, 10, 3.3, 2.5, 12.4, 50])
    if "percent" not in rule or chance.random() < 1 / 3:
        rule["least"] = chance.choice([1, 0.5, 1.5, 5, round(base / 10, 3)])
    more = {
        "kind": "trend" if trend else "things",
        "unit": chance.choice(["ms", "%", "%", "pieces", "fragments"]),
        "statistic": chance.choice(["mean", "mean", "median"]),
        "rule": rule,
    }
    digits = chance.choice([None, None, None, 0, 1, 2, 4])
    if digits is not None:
        more["digits"] = digits
    if trend and chance.random() < 9 / 10:
        names = ["one", "two", "three"][: len(lines)]
        chance.shuffle(names)
        more["claims"] = {
            "ends": LEAST_ENDS,
            "series": names[: chance.randint(1, len(names))],
        }
        if len(lines) > 1 and chance.random() < 1 / 2:
            more["claims"]["most"] = True
    return lines, more


def whole_of(lines: list, more: dict) -> str:
    """Write a result as a file holds it, each number in its own digits."""
    names = ("one", "two", "three")
    held = ",".join(
        f'{{"name":"{name}","runs":[{line}]}}'
        for name, line in zip(names, lines, strict=False)
    )
    rest = {
        "measure": "m",
        "conditions": [],
        "each": {"one": "run", "many": "runs"},
        "phrase": "in the size",
    } | more
    where = "things"
    if more["kind"] == "trend":
        where = "series"
        count = lines[0].count(",") + 1
        rest["marks"] = [{"full": str(mark + 1)} for mark in range(count)]
    return f'{json.dumps(rest)[:-1]},"{where}":[{held}]}}'


def make(count: int, results: str, answers: str) -> None:
    """Write results, and beside each what it should say."""
    chance = random.Random(7)  # noqa: S311 # The same results each time, and no secret.
    made = [near(chance) for _ in range(count)]
    pathlib.Path(results).write_text(
        "".join(f"{whole_of(*one)}\n" for one in made)
    )
    pathlib.Path(answers).write_text(
        "".join(
            json.dumps(
                says(
                    [lines_of(line)[0] for line in lines],
                    rule_of(more),
                    more.get("claims"),
                    more["kind"] == "trend",
                )
            )
            + "\n"
            for lines, more in made
        )
    )


def compare(answers: str, others: str) -> int:
    """Count the answers that differ, and show the first."""
    pairs = [
        tuple(map(json.loads, pair))
        for pair in zip(
            pathlib.Path(answers).read_text().splitlines(),
            pathlib.Path(others).read_text().splitlines(),
            strict=True,
        )
    ]
    wrong = [
        (line, want, got)
        for line, (want, got) in enumerate(pairs, 1)
        if any(got.get(name, []) != said for name, said in want.items())
        or ("refused" in got) != ("refused" in want)
    ]
    refused = sum("refused" in want for want, _ in pairs)
    print(f"{len(pairs)} results, {refused} refused: {len(wrong)} differ")
    for one in wrong[:3]:
        print(*one, sep="\n  ")
    return len(wrong)


def main() -> None:
    """Run one of the three."""
    way, *rest = sys.argv[1:]
    if way == "make":
        make(int(rest[0]), *rest[1:])
    elif way == "hold":
        sys.exit(compare(*rest) != 0)
    else:
        tried = [held(pathlib.Path(path)) for path in rest]
        wrong = [one for _, more in tried for one in more]
        print(f"{sum(count for count, _ in tried)} rows, {len(wrong)} differ")
        for one in wrong:
            print(*one, sep=" | ")
        sys.exit(bool(wrong))


if __name__ == "__main__":
    main()
