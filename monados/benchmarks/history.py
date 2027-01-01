# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import argparse
import datetime as dt
import json
import math
import os
import re
import statistics
import sys
from dataclasses import asdict, dataclass, field, replace
from pathlib import Path
from typing import TYPE_CHECKING, Any, Literal

if TYPE_CHECKING:
    from collections.abc import Iterator, Mapping, Sequence

CLEAR_PERCENT = 10
TWO_DECIMALS_BELOW = 10

ALWAYS_IN_THE_RULER = frozenset({"machines", "measures"})
WRITTEN = " written"
RED = "out of a limit"
SEPARATOR = "; "
OLD_RULERS = {
    "disks": {
        "383c6d5039c2": {
            "Firefox written": "162.0",
            "measures": "383c6d5039c2",
        },
        "dca72a4411ff": {"measures": "dca72a4411ff"},
        "9bd173202ea6": {"Firefox written": "162.0.1"},
        "31ac12d637fd": {"measures": "31ac12d637fd"},
        "4557a01fce27": {"Firefox written": "162.0.2"},
    },
    "disks-server": {
        "5163b24fadef": {
            "Firefox written": "162.0.1",
            "measures": "5163b24fadef",
        },
        "0aa6684370ca": {"measures": "0aa6684370ca"},
        "4557a01fce27": {"Firefox written": "162.0.2"},
    },
    "network": {
        "383c6d5039c2": {"measures": "383c6d5039c2"},
        "dca72a4411ff": {"measures": "dca72a4411ff"},
        "045cf6990d82": {"measures": "045cf6990d82"},
    },
    "server": {
        "7a33665615d3": {"measures": "7a33665615d3"},
        "d3f26e472cdc": {"measures": "d3f26e472cdc"},
    },
}
RULER_CHANGED = "The ruler changed: nothing here is called better or worse."
SEE_THE_LOG = "the log of its run says which"

INTRODUCTION = """\
## History

An entry is added when a setting, the list of the measures or the ruler changes,
or when a result that does not depend on the speed of the machine moves by at
least 10%. The ruler is the code that measures, the machines it runs on with the
NixOS beside monados, and the programs it writes: when it changes, no result is
called better or worse.
The other results are compared only with those of the same processor, through
their difference from the default of the same run, shown in brackets.

A run out of a limit gets an entry too, when the one before is within them or
when it differs, and no run is ever compared with it: each stands against the
last one within the limits. A loss of speed within them is told to nobody:
monadOS Compare measures one that is suspected.
"""


@dataclass(frozen=True, kw_only=True)
class Measure:
    unit: str
    better: Literal["less", "more"]
    samples: dict[str, list[float]]
    fixed: bool = False
    least: float = 0

    def median(self, column: str) -> float:
        return statistics.median(self.samples[column])

    def default(self) -> float:
        return self.median(next(iter(self.samples)))

    def compared(self, column: str) -> list[float]:
        if self.fixed:
            return self.samples[column]
        return [sample / self.default() for sample in self.samples[column]]

    def cell(self, column: str) -> str:
        value = shown(self.median(column), self.unit)
        if self.fixed:
            return value
        return f"{value} ({percent(self.default(), self.median(column))})"


type Results = dict[str, dict[str, Measure]]


def processor_field(name: str) -> str:
    lines = Path("/proc/cpuinfo").read_text(encoding="utf-8").splitlines()
    fields = (line.partition(":") for line in lines)
    return next(
        value.strip() for key, _, value in fields if key.strip() == name
    )


def this_processor() -> str:
    return processor_field("model name")


def this_generation() -> str:
    return f"{processor_field('cpu family')}-{processor_field('model')}"


@dataclass(frozen=True, kw_only=True)
class Run:
    date: str = field(
        default_factory=lambda: dt.datetime.now(tz=dt.UTC).date().isoformat()
    )
    commit: str = field(default_factory=lambda: os.environ["BENCHMARK_COMMIT"])
    processor: str = field(default_factory=this_processor)
    versions: dict[str, str]
    settings: dict[str, Any]
    results: Results

    def measures(self) -> Iterator[tuple[str, str, str]]:
        for title, measures in self.results.items():
            for label, measure in measures.items():
                for column in measure.samples:
                    yield title, label, column


def shown(value: float, unit: str) -> str:
    if isinstance(value, bool):
        return "yes" if value else "no"
    number = f"{value:.2f}" if value < TWO_DECIMALS_BELOW else f"{value:.0f}"
    return f"{number} {unit}"


def percent(before: float, after: float) -> str:
    change = (after / before - 1) * 100
    if after:
        change = max(change, -99)
    return f"{change:+.0f}%".replace("-", "\N{MINUS SIGN}")


def clear(
    before: Sequence[float], after: Sequence[float], least: float = 0
) -> bool:
    if max(before) >= min(after) and max(after) >= min(before):
        return False
    start = statistics.median(before)
    change = abs(statistics.median(after) - start)
    limit = max(least, abs(start) * CLEAR_PERCENT / 100)
    return change >= limit or math.isclose(change, limit)


def judged_alike(
    before: Run, after: Run, title: str, label: str
) -> tuple[Measure, Measure]:
    new = after.results[title][label]
    return replace(before.results[title][label], fixed=new.fixed), new


def moved(before: Measure, after: Measure, column: str) -> bool:
    return clear(before.compared(column), after.compared(column), after.least)


def moves(before: Run, after: Run) -> list[tuple[str, str, str]]:
    known = set(before.measures())
    same_processor = before.processor == after.processor
    return [
        (title, label, column)
        for title, label, column in after.measures()
        if (title, label, column) in known
        and (after.results[title][label].fixed or same_processor)
        and moved(*judged_alike(before, after, title, label), column)
    ]


def leaves(tree: Mapping[str, Any], path: str = "") -> dict[str, Any]:
    found = {}
    for name, value in tree.items():
        if isinstance(value, dict):
            found |= leaves(value, f"{path}{name}.")
        else:
            found[f"{path}{name}"] = value
    return found


def code(value: object) -> str:
    return f"`{value if isinstance(value, str) else json.dumps(value)}`"


def change(before: object, after: object) -> str:
    if isinstance(before, list) and isinstance(after, list):
        gone = [f"without {code(item)}" for item in before if item not in after]
        new = [f"with {code(item)}" for item in after if item not in before]
        if gone or new:
            return ", ".join(gone + new)
    if before is None:
        return f"set to {code(after)}"
    if after is None:
        return f"no longer {code(before)}"
    return f"from {code(before)} to {code(after)}"


def settings_changes(before: Run, after: Run) -> list[str]:
    places: dict[str, list[str]] = {}
    shared = [name for name in after.settings if name in before.settings]
    for name in shared:
        old, new = leaves(before.settings[name]), leaves(after.settings[name])
        for path in sorted(old | new):
            if old.get(path) != new.get(path):
                text = f"`{path}` {change(old.get(path), new.get(path))}"
                places.setdefault(text, []).append(name)
    return [
        text if names == shared else f"{text} ({', '.join(names)})"
        for text, names in places.items()
    ]


def is_red(run: Run) -> bool:
    return RED in run.versions


def limits_passed(run: Run) -> list[str]:
    return run.versions[RED].split(SEPARATOR) if is_red(run) else []


def other_limits(before: Run, after: Run) -> bool:
    named, now = (
        {re.sub(r"[\d.]+", "", limit) for limit in limits_passed(run)}
        for run in (before, after)
    )
    return named != now


def in_the_ruler(tool: str) -> bool:
    return tool in ALWAYS_IN_THE_RULER or tool.endswith(WRITTEN)


def versions_changes(
    before: Run, after: Run, *, of_the_ruler: bool
) -> list[str]:
    return [
        f"{tool} {change(before.versions.get(tool), after.versions.get(tool))}"
        for tool in before.versions | after.versions
        if tool != RED
        and before.versions.get(tool) != after.versions.get(tool)
        and in_the_ruler(tool) == of_the_ruler
    ]


def ruler_changes(before: Run, after: Run) -> list[str]:
    return versions_changes(before, after, of_the_ruler=True)


def opens(last: Run, run: Run) -> bool:
    return (
        bool(settings_changes(last, run))
        or bool(ruler_changes(last, run))
        or set(last.measures()) != set(run.measures())
        or any(
            run.results[title][label].fixed
            for title, label, _ in moves(last, run)
        )
    )


def only_in(run: Run, other: Run) -> list[str]:
    known = set(other.measures())
    return list(
        dict.fromkeys(
            f"{title}: {label}"
            for title, label, column in run.measures()
            if (title, label, column) not in known
        )
    )


def bullets(title: str, items: Sequence[str]) -> list[str]:
    return [f"{title}:", "", *(f"- {item}" for item in items), ""] * bool(items)


def results_table(before: Run, after: Run, *, judged: bool) -> list[str]:
    rows = []
    for title, label, column in moves(before, after):
        old, new = judged_alike(before, after, title, label)
        more = statistics.median(new.compared(column)) > statistics.median(
            old.compared(column)
        )
        verdict = "better" if more == (new.better == "more") else "worse"
        rows.append(
            f"| {title}: {label} | {column} | {old.cell(column)}"
            f" | {new.cell(column)} | {verdict if judged else ''} |"
        )
    if not rows:
        return ["No result moved clearly.", ""]
    return [
        "| Measure | Where | Before | After | |",
        "| --- | --- | --- | --- | --- |",
        *rows,
        "",
    ]


def results_changes(before: Run, after: Run) -> list[str]:
    if not ruler_changes(before, after):
        return results_table(before, after, judged=True)
    unjudged = results_table(before, after, judged=False)
    return [RULER_CHANGED, "", *unjudged * is_red(after)]


def entry(before: Run, after: Run, *, again: bool = False) -> list[str]:
    versions = versions_changes(before, after, of_the_ruler=False)
    elsewhere = (
        f"Measured on {code(after.processor)} and not on "
        f"{code(before.processor)}: the speeds are not compared."
    )
    return [
        f"### {after.date}, `{after.commit}`{f', {RED}' * is_red(after)}",
        "",
        *bullets("Limits passed", limits_passed(after)),
        *["Within the limits again.", ""] * again,
        *[elsewhere, ""] * (after.processor != before.processor),
        *bullets("Ruler", ruler_changes(before, after)),
        *bullets("Settings", settings_changes(before, after)),
        *bullets("Versions", versions),
        *bullets("New measures", only_in(after, before)),
        *bullets("Measures removed", only_in(before, after)),
        *results_changes(before, after),
    ]


def within(entries: Sequence[Run]) -> list[Run]:
    return [entry for entry in entries if not is_red(entry)]


def history(entries: Sequence[Run]) -> str:
    first = entries[0]
    later = [
        line
        for place in reversed(range(1, len(entries)))
        for line in entry(
            within(entries[:place])[-1],
            entries[place],
            again=is_red(entries[place - 1]) and not is_red(entries[place]),
        )
    ]
    return "\n".join(
        [
            INTRODUCTION,
            *later,
            f"### {first.date}, `{first.commit}`",
            "",
            "The first result kept.",
            "",
        ]
    )


def rounded(sample: float) -> float:
    return float(f"{sample:.4g}") if isinstance(sample, float) else sample


def written(run: Run) -> str:
    fields = asdict(run)
    for measures in fields["results"].values():
        for measure in measures.values():
            measure["samples"] = {
                column: [rounded(sample) for sample in samples]
                for column, samples in measure["samples"].items()
            }
    return json.dumps(fields) + "\n"


def read(line: str) -> Run:
    fields = json.loads(line)
    fields["results"] = {
        title: {label: Measure(**measure) for label, measure in table.items()}
        for title, table in fields["results"].items()
    }
    return Run(**fields)


def with_old_rulers(name: str, runs: Sequence[Run]) -> list[Run]:
    known = []
    ruler: dict[str, str] = {}
    for run in runs:
        ruler |= OLD_RULERS.get(name, {}).get(run.commit, {})
        if run.versions.keys() >= ALWAYS_IN_THE_RULER:
            ruler = {}
        known.append(replace(run, versions=run.versions | ruler))
    return known


def entries_of(kept: Path) -> list[Run]:
    lines = kept.read_text(encoding="utf-8").splitlines()
    return with_old_rulers(kept.stem, [read(line) for line in lines])


def add(kept: Path, shown_on: Path, page: str, run: Run) -> list[str]:
    line = written(run)
    lines = kept.read_text(encoding="utf-8").splitlines()
    *entries, run = with_old_rulers(kept.stem, [*map(read, lines), run])
    worse = []
    if not entries or other_limits(entries[-1], run) or opens(entries[-1], run):
        worse = [
            row
            for before in within(entries)[-1:]
            for row in results_changes(before, run)
            if row.endswith("| worse |")
        ]
        entries.append(run)
        with kept.open("a", encoding="utf-8") as file:
            file.write(line)
    shown_on.write_text(f"{page}\n{history(entries)}", encoding="utf-8")
    return worse


def headed(page: str, run: Run) -> str:
    title, _, rest = page.partition("\n")
    return (
        f"{title}\n\nMeasured on {run.date}, at {code(run.commit)}, on"
        f" {code(run.processor)}.\n{rest}"
    )


def record(
    directory: Path, name: str, page: str, run: Run, past: Sequence[str] = ()
) -> None:
    if missing := ALWAYS_IN_THE_RULER - run.versions.keys():
        message = f"the versions of {name} miss {' and '.join(sorted(missing))}"
        raise KeyError(message)
    if past:
        run = replace(run, versions=run.versions | {RED: SEPARATOR.join(past)})
    page = headed(page, run)
    (directory / f"{name}.run.json").write_text(written(run), encoding="utf-8")
    add(directory / f"{name}.jsonl", directory / f"{name}.md", page, run)
    if past:
        raise AssertionError(SEPARATOR.join(past))


def main() -> None:
    parser = argparse.ArgumentParser(allow_abbrev=False)
    for name in ("kept", "shown_on", "run", "page"):
        parser.add_argument(name, type=Path)
    given = parser.parse_args()
    run = read(given.run.read_text(encoding="utf-8"))
    if given.run.suffix == ".red" and not is_red(run):
        run = replace(run, versions=run.versions | {RED: SEE_THE_LOG})
    if is_red(run) and not given.kept.read_text(encoding="utf-8"):
        parser.error(f"no entry within the limits before it: {given.kept}")
    shown = given.shown_on if is_red(run) else given.page
    page = shown.read_text(encoding="utf-8")
    tables, found, _ = page.partition("\n## History\n")
    if not found:
        parser.error(f"no history in the page: {shown}")
    if worse := add(given.kept, given.shown_on, tables, run):
        rows = "%0A".join(row.replace("%", "%25") for row in worse)
        sys.stdout.write(
            f"::warning title={given.kept.stem} got worse::{rows}\n"
        )


if __name__ == "__main__":
    main()
