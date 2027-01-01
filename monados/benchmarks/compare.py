# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import argparse
import itertools
import json
import math
import statistics
import sys
from collections import Counter
from dataclasses import dataclass
from pathlib import Path
from typing import TYPE_CHECKING, Literal, NamedTuple

from history import (
    RED,
    bullets,
    code,
    read,
    ruler_changes,
    settings_changes,
    versions_changes,
)

if TYPE_CHECKING:
    from collections.abc import Sequence

    from history import Run

type Side = Literal["base", "head"]
type Verdict = Literal["worse", "better", "inconclusive", "same"]

SIDES: tuple[Side, ...] = ("base", "head")
VERDICTS: tuple[Verdict, ...] = ("worse", "better", "inconclusive", "same")
LARGEST_CHANCE = 0.05
LEAST_WHOLE = 100

CELLS = """\
A cell has the median of its runs, with the least and the most; the difference
is the median of those inside the pairs. The kernel is that of the runner."""

MEASURED_OTHERWISE = """\
The two commits do not measure alike: what looks better or worse can come from
the ruler, and not from monados."""


class NothingToCompareError(Exception):
    pass


class Place(NamedTuple):
    title: str
    label: str
    column: str
    unit: str
    better: Literal["less", "more"]


@dataclass(frozen=True, kw_only=True)
class Pair:
    number: int
    first: Side
    kernel: str
    builds: dict[Side, str]
    runs: dict[Side, Run]
    red: list[Side]
    not_judged: list[Side]

    def limits(self) -> str:
        return ", ".join(
            [f"{side} out of a limit" for side in self.red]
            + [f"{side} not judged" for side in self.not_judged]
        )


@dataclass(frozen=True, kw_only=True)
class Row:
    place: Place
    base: list[float]
    head: list[float]
    alike: bool

    def relative(self) -> bool:
        return min(self.base) > 0

    def differences(self) -> list[float]:
        pairs = zip(self.base, self.head, strict=True)
        if self.relative():
            return [(after / before - 1) * 100 for before, after in pairs]
        return [after - before for before, after in pairs]

    def verdict(self) -> Verdict:
        between = interval(self.differences())
        if between is None:
            return "inconclusive"
        if self.alike:
            return "same"
        if between[0] <= 0 <= between[1]:
            return "inconclusive"
        more = between[0] > 0
        return "better" if more == (self.place.better == "more") else "worse"

    def signed(self, value: float) -> str:
        if self.relative():
            return f"{value:+.1f}%"
        return f"{'+' * (value >= 0)}{shown(value, self.place.unit)}"

    def spread(self, values: Sequence[float]) -> str:
        middle, least, most = (
            shown(value, self.place.unit)
            for value in (statistics.median(values), min(values), max(values))
        )
        return middle if least == most else f"{middle} ({least} to {most})"

    def line(self) -> str:
        between = interval(self.differences())
        cells = (
            f"{self.place.title}: {self.place.label}",
            self.place.column,
            self.spread(self.base),
            self.spread(self.head),
            self.signed(statistics.median(self.differences())),
            " to ".join(map(self.signed, between)) if between else "",
            self.verdict(),
        )
        return f"| {' | '.join(cells)} |"


def shown(value: float, unit: str) -> str:
    whole = abs(value) >= LEAST_WHOLE
    return f"{value:{'.0f' if whole else '.3g'}} {unit}".rstrip()


def yes_or_no(samples: Sequence[float]) -> bool:
    return all(isinstance(sample, bool) for sample in samples)


def typical(samples: Sequence[float]) -> float:
    if yes_or_no(samples):
        return 100 * statistics.mean(samples)
    return statistics.median(samples)


def chance(count: int) -> tuple[int, float] | None:
    kept, outside = None, 0.0
    for left_out in range(count // 2):
        outside += 2 * math.comb(count, left_out) / 2**count
        if outside > LARGEST_CHANCE:
            break
        kept = left_out, outside
    return kept


def interval(differences: Sequence[float]) -> tuple[float, float] | None:
    found = chance(len(differences))
    if found is None:
        return None
    ordered = sorted(differences)
    return ordered[found[0]], ordered[-1 - found[0]]


def fewest_pairs() -> int:
    return next(count for count in itertools.count(1) if chance(count))


def measured(file: Path) -> Run:
    run = read(file.read_text(encoding="utf-8"))
    samples = [
        run.results[title][label].samples[column]
        for title, label, column in run.measures()
    ]
    if not samples or not all(samples):
        message = f"a run measured nothing, {file}"
        raise NothingToCompareError(message)
    return run


def pair_in(folder: Path) -> Pair:
    runs: dict[Side, Run] = {}
    red: list[Side] = []
    for side in SIDES:
        green, past = folder / f"{side}.json", folder / f"{side}.json.red"
        if green.is_file():
            runs[side] = measured(green)
        elif past.is_file():
            runs[side] = measured(past)
            red.append(side)
    speeds = {side: folder / f"{side}.json.speed" for side in SIDES}
    said = json.loads((folder / "pair.json").read_text(encoding="utf-8"))
    return Pair(
        **said,
        runs=runs,
        red=red,
        not_judged=[
            side
            for side, speed in speeds.items()
            if speed.is_file()
            and speed.read_text(encoding="utf-8").startswith("not-judged-")
        ],
    )


def pairs_in(directory: Path) -> list[Pair]:
    found = (pair_in(file.parent) for file in directory.rglob("pair.json"))
    pairs = sorted(
        (pair for pair in found if len(pair.runs) == len(SIDES)),
        key=lambda pair: pair.number,
    )
    if not pairs:
        message = "no pair has the runs of both commits"
        raise NothingToCompareError(message)
    for side in SIDES:
        if len({pair.runs[side].commit for pair in pairs}) > 1:
            message = f"the runs of {side} are not of one commit"
            raise NothingToCompareError(message)
    return pairs


def places(run: Run) -> list[Place]:
    return [
        Place(
            title=title,
            label=label,
            column=column,
            unit="% yes"
            if yes_or_no(measure.samples[column])
            else measure.unit,
            better=measure.better,
        )
        for title, label, column in run.measures()
        for measure in [run.results[title][label]]
    ]


def rows(pairs: Sequence[Pair]) -> list[Row]:
    everywhere = set.intersection(
        *(set(places(run)) for pair in pairs for run in pair.runs.values())
    )

    def samples(side: Side, place: Place) -> list[list[float]]:
        return [
            sorted(
                pair.runs[side]
                .results[place.title][place.label]
                .samples[place.column]
            )
            for pair in pairs
        ]

    return [
        Row(
            place=place,
            base=list(map(typical, samples("base", place))),
            head=list(map(typical, samples("head", place))),
            alike=samples("base", place) == samples("head", place),
        )
        for place in places(pairs[0].runs["head"])
        if place in everywhere
    ]


def missing_from(pairs: Sequence[Pair], measure: tuple[str, str, str]) -> str:
    found = []
    for side in SIDES:
        numbers = [
            str(pair.number)
            for pair in pairs
            if measure not in set(pair.runs[side].measures())
        ]
        if len(numbers) == len(pairs):
            found.append(f"not in {side}")
        elif numbers:
            named = " and ".join(dict.fromkeys(numbers))
            found.append(f"not in {side} of pair {named}")
    return ", ".join(found) or "of another unit or direction"


def not_compared(pairs: Sequence[Pair], compared: Sequence[Row]) -> list[str]:
    anywhere = {
        measure
        for pair in pairs
        for run in pair.runs.values()
        for measure in run.measures()
    }
    return [
        f"{title}: {label}, {column}: "
        + missing_from(pairs, (title, label, column))
        for title, label, column in sorted(
            anywhere - {row.place[:3] for row in compared}
        )
    ]


def certainty(count: int, moved: int) -> str:
    known = chance(count)
    if known is None:
        return (
            f"With fewer than {fewest_pairs()} pairs no difference can be told"
            " from noise."
        )
    return (
        f"The range holds the true median {1 - known[1]:.0%} of the times."
        " Inconclusive is not equal: it excludes only what is out of the range."
        f" By chance alone about {moved * known[1]:.1f} would look better or"
        " worse, often many together: trust the row that you chose before the"
        " run. Any other is a lead for a second run. The plain NixOS, when the"
        " change does not reach it, shows the noise of this very comparison."
    )


def summary(pairs: Sequence[Pair], compared: Sequence[Row]) -> list[str]:
    counts = Counter(row.verdict() for row in compared)
    said = ", ".join(f"{counts[verdict]} {verdict}" for verdict in VERDICTS)
    lines = [
        CELLS,
        certainty(len(pairs), len(compared) - counts["same"]),
        f"Pairs: {len(pairs)}. Measures: {said}.",
    ]
    if any(pair.red for pair in pairs):
        red = Counter(side for pair in pairs for side in pair.red)
        lines.append(
            f"Out of a limit: base {red['base']} of {len(pairs)}, head"
            f" {red['head']} of {len(pairs)}. Each log says which, above its"
            " table; the last of each commit, below."
        )
    first = Counter(pair.first for pair in pairs)
    if abs(first["base"] - first["head"]) > 1:
        lines.append(
            f"The order is uneven: base went first in {first['base']} pairs"
            f" and head in {first['head']}. A difference can come from it."
        )
    if all(len(set(pair.builds.values())) == 1 for pair in pairs):
        lines.append(
            "Both commits build the same benchmark: any difference is noise."
        )
    return [part for line in lines for part in (line, "")]


def runs_table(pairs: Sequence[Pair]) -> list[str]:
    return [
        "| Pair | First | Processor | Kernel | Limits |",
        "| --- | --- | --- | --- | --- |",
        *(
            f"| {pair.number} | {pair.first} | {pair.runs['base'].processor}"
            f" | {pair.kernel} | {pair.limits()} |"
            for pair in pairs
        ),
        "",
    ]


def passed(pairs: Sequence[Pair], side: Side) -> list[str]:
    said = [
        pair.runs[side].versions[RED]
        for pair in pairs
        if RED in pair.runs[side].versions
    ]
    return bullets(
        f"Limits that the last red {side} passed",
        said[-1].split("; ") if said else [],
    )


def page(pairs: Sequence[Pair], asked: int) -> str:
    compared = rows(pairs)
    measured_pairs = {pair.number for pair in pairs}
    lost = [
        f"pair {number}"
        for number in range(1, asked + 1)
        if number not in measured_pairs
    ]
    if not compared:
        message = "the two commits have no measure in common"
        raise NothingToCompareError(message)
    base, head = (pairs[0].runs[side] for side in SIDES)
    ruler = ruler_changes(base, head)
    versions = versions_changes(base, head, of_the_ruler=False)
    return "\n".join(
        [
            f"## Base {code(base.commit)}, head {code(head.commit)}",
            "",
            *summary(pairs, compared),
            *[MEASURED_OTHERWISE, ""] * bool(ruler),
            *bullets("Ruler", ruler),
            *(line for side in SIDES for line in passed(pairs, side)),
            *bullets("Settings", settings_changes(base, head)),
            *bullets("Versions", versions),
            *bullets("Not compared", not_compared(pairs, compared)),
            *bullets("Asked, and without the runs of both commits", lost),
            "| Measure | Where | Base | Head | Difference | Range | |",
            "| --- | --- | --- | --- | --- | --- | --- |",
            *(
                row.line()
                for row in sorted(
                    compared, key=lambda row: VERDICTS.index(row.verdict())
                )
            ),
            "",
            *runs_table(pairs),
        ]
    )


def main() -> None:
    parser = argparse.ArgumentParser(allow_abbrev=False)
    parser.add_argument("directory", type=Path)
    parser.add_argument("asked", type=int)
    given = parser.parse_args()
    try:
        sys.stdout.write(page(pairs_in(given.directory), given.asked))
    except NothingToCompareError as error:
        sys.exit(f"compare.py: error: {error}: {given.directory}")


if __name__ == "__main__":
    main()
