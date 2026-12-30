# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import collections
import csv
import importlib
import math
import re
import statistics
import sys
import unittest
from pathlib import Path
from typing import TYPE_CHECKING, Any
from unittest import mock

from fake_runs import judged

if TYPE_CHECKING:
    from collections.abc import Mapping, Sequence

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
history = importlib.import_module("history")
limits = importlib.import_module("limits")
losses = importlib.import_module("losses")
measures = importlib.import_module("measures")
server = importlib.import_module("server")

MACHINES = (
    Path(server.__file__).with_name("server.nix").read_text(encoding="utf-8")
)


class Limits(unittest.TestCase):
    def test_each_limit_is_of_a_measure_and_accepts_a_loss(self) -> None:
        for title, key, limit, gain in limits.LIMITS:
            with self.subTest(title=title, key=key):
                self.assertIn(key, limits.ALL_MEASURES)
                self.assertGreaterEqual(limit, 0.25)
                self.assertLess(limit, 0.9)
                self.assertTrue(gain)

    def test_each_limit_is_of_a_table_of_the_machines(self) -> None:
        for title in {title for title, *_ in limits.LIMITS}:
            self.assertIn(f'(table "{title}" ', MACHINES)
        self.assertEqual(
            sorted(re.findall(r'"(\w+\.\w+)"\s*\)', MACHINES)),
            [
                "alone.fast",
                "mixed.fast",
                "mixed.large",
                "pair.fast",
                "pair.system",
            ],
        )


REPLAYED = 37
RUNS = Path(server.__file__).with_name("runs.csv")
HISTORY = Path(history.__file__).parent / "results/disks-server.jsonl"
DECIDED = {
    ("Two NVMe, the fast data", "read cpu"): 0.61,
    ("Three HDDs, the large data", "write cpu"): 0.61,
    ("Three HDDs, the large data", "read cpu"): 0.61,
}
FORGOTTEN = (
    "a measure has no line in runs.csv: add it with its runs, "
    "or with none and 'none: no run yet'"
)


def fio(
    _machine: object, _filename: str, *options: str
) -> tuple[dict[str, Any], float]:
    iops = 2 if "--rw=randwrite" in " ".join(options) else 1
    waits = {"percentile": {"50.000000": 1}}
    return {"bw": 1, "iops": iops, "clat_ns": waits}, 1.0


def measured_in(area: str, *, programs: bool) -> dict[str, float]:
    machine = mock.Mock()
    machine.succeed.return_value = "1"
    with (
        mock.patch.object(measures, "fio", side_effect=fio),
        mock.patch.object(measures, "timed", return_value=(1.0, 1.0)),
    ):
        return server.measure_area(machine, area, programs=programs)


def measured() -> set[tuple[str, str]]:
    cells = set()
    for node in MACHINES.split("(measured ")[1:]:
        areas = dict(re.findall(r'(\w+) = layout "[^"]+" .*?\{([^}]*)\}', node))
        for title, *columns in re.findall(
            r'\(table "([^"]+)" \(settings \w+\)\s+"([\w.]+)"\s+"([\w.]+)"',
            node,
        ):
            found = [
                measured_in(area, programs=f"{area} = true;" in areas[layout])
                for layout, area in (
                    column.split(".") for column in ("one.fast", *columns)
                )
            ]
            cells |= {
                (title, key) for key in set.intersection(*map(set, found))
            }
    return cells


def shares(row: dict[str, str]) -> dict[str, float]:
    more = limits.ALL_MEASURES[row["measure"]][2] == "more"
    found = {}
    for name, value in row.items():
        run = name.removesuffix(" plain")
        if run != name and value:
            plain, ours = float(value), float(row[f"{run} monados"])
            found[run] = ours / plain if more else plain / ours
    return found


def generation_of(run: str) -> str:
    return run.split(" ")[1]


def loses(runs: dict[str, float]) -> bool:
    processors = {run.partition(" ")[2] for run in runs}
    return round(statistics.median(runs.values()), 2) < 1 or any(
        statistics.median(
            share for run, share in runs.items() if run.endswith(processor)
        )
        <= 1 / 1.1
        for processor in processors
    )


def limit_of(runs: Sequence[float]) -> float:
    worst, best = min(runs), max(runs)
    return max(0.25, math.floor((worst - (best - worst)) * 20) / 20)


def limit_from(
    origin: str, cell: tuple[str, str], runs: Mapping[str, float]
) -> float | None:
    if not runs:
        return {"none: no run yet": None}[origin]
    each = list(runs.values())
    epyc = [share for run, share in runs.items() if "EPYC" in run]
    return {
        "the first five runs": limit_of(each[:5]),
        "the first eight runs": limit_of(each[:8]),
        "the EPYC runs": limit_of(epyc),
        "a decision": DECIDED.get(cell),
        "its smallest gain": None,
        "none: no loss at the median, nor 10% on a processor": None,
    }[origin]


class WhereEachLimitComesFrom(unittest.TestCase):
    def setUp(self) -> None:
        with RUNS.open(encoding="utf-8", newline="") as file:
            self.rows = {
                (row["table"], row["measure"]): row
                for row in csv.DictReader(file)
            }
        self.limits = {(t, key): limit for t, key, limit, _ in limits.LIMITS}

    def test_each_measure_of_each_table_has_its_line(self) -> None:
        cells = measured()
        self.assertEqual(cells - set(self.rows), set(), FORGOTTEN)
        self.assertEqual(set(self.rows) - cells, set())
        self.assertEqual(set(self.limits) - cells, set())
        self.assertEqual(len(self.limits), len(limits.LIMITS))
        self.assertEqual(
            {title for title, _ in cells},
            set(re.findall(r'\(table\s+"([^"]+)"', MACHINES)),
        )

    def test_each_measure_is_the_one_its_label_says(self) -> None:
        labels = {label for label, *_ in limits.ALL_MEASURES.values()}
        self.assertEqual(len(labels), len(limits.ALL_MEASURES))
        found = measured_in("fast", programs=False)
        self.assertEqual((found["random read"], found["random write"]), (1, 2))

    def test_each_limit_is_the_one_its_origin_gives(self) -> None:
        for cell, row in self.rows.items():
            with self.subTest(cell=cell):
                runs = shares(row)
                limit = self.limits.get(cell)
                self.assertIn(len(runs), {0, sum(" plain" in n for n in row)})
                self.assertEqual(
                    limit, limit_from(row["limit from"], cell, runs)
                )
                for run, share in runs.items():
                    used, _ = losses.limit_used(
                        cell, limit or 0, generation_of(run)
                    )
                    self.assertGreaterEqual(share, used)

    def test_the_first_three_runs_of_a_generation_set_its_limits(self) -> None:
        own: dict[str, dict[tuple[str, str], float]] = {}
        for cell, row in self.rows.items():
            generations = collections.defaultdict(list)
            for run, share in shares(row).items():
                generations[generation_of(run)].append((run, share))
            for generation, runs in generations.items():
                if len(runs) < limits.NEEDED_RUNS:
                    continue
                its_own = own.setdefault(generation, {})
                first = [share for _, share in runs[: limits.NEEDED_RUNS]]
                common = self.limits.get(cell, 0)
                near = min(first) < 1.1 * common and "EPYC" not in runs[0][0]
                if near and limit_of(first) < common:
                    its_own[cell] = limit_of(first)
        self.assertEqual(limits.OWN_LIMITS, own)

    def test_a_processor_is_always_of_one_generation(self) -> None:
        for row in self.rows.values():
            names = {}
            for run in shares(row):
                _, generation, name = run.split(" ", 2)
                self.assertEqual(names.setdefault(name, generation), generation)

    def test_a_run_that_costs_more_is_past_most_of_all_on_an_epyc(
        self,
    ) -> None:
        one, two = "One NVMe", "Two NVMe, the system"
        for title, key, costs in (
            (one, "read cpu", {1: (0, 0), 1.3: (25, 5), 1.6: (25, 8)}),
            (two, "read cpu", {1: (0, 0), 1.3: (25, 0), 1.6: (25, 5)}),
            (one, limits.SYNCED, {1: (0, 0), 1.3: (25, 8), 1.6: (25, 8)}),
            (
                two,
                limits.SYNCED,
                {1: (0, 0), 1.3: (0, 0), 1.6: (24, 2), 2: (25, 7)},
            ),
        ):
            less = limits.ALL_MEASURES[key][2] == "less"
            for more, red in costs.items():
                runs = list(shares(self.rows[title, key]).items())
                past = [
                    run
                    for run, share in runs[:REPLAYED]
                    if judged(
                        key,
                        share if less else more,
                        more if less else share,
                        title,
                        generation_of(run),
                    )
                    == [True]
                ]
                with self.subTest(title=title, key=key, more=more):
                    self.assertEqual(
                        tuple(
                            sum(name in run for run in past)
                            for name in ("EPYC", "Xeon")
                        ),
                        red,
                    )

    def test_the_first_runs_of_the_history_keep_the_same_shares(self) -> None:
        for line in HISTORY.read_text(encoding="utf-8").splitlines()[:4]:
            run = history.read(line)
            for (title, key), row in self.rows.items():
                (share,) = (
                    share
                    for name, share in shares(row).items()
                    if name.startswith(run.commit[:8])
                    and name.endswith(run.processor)
                )
                measure = run.results[title][limits.ALL_MEASURES[key][0]]
                *_, plain, ours = map(measure.median, measure.samples)
                kept = (
                    ours / plain if measure.better == "more" else plain / ours
                )
                with self.subTest(commit=run.commit, title=title, key=key):
                    self.assertAlmostEqual(share / kept, 1, delta=0.02)

    def test_an_origin_reads_only_its_runs(self) -> None:
        cell = ("One NVMe", "random read")
        first = {f"{n} EPYC": 1.0 for n in range(5)}
        runs = {**first, "5 EPYC": 0.8, "6 EPYC": 0.8, "7 EPYC": 0.8}
        for origin, given, limit in (
            ("the first five runs", runs, 1.0),
            ("the first eight runs", {**runs, "8 EPYC": 0.1}, 0.6),
            ("the EPYC runs", {"8 Xeon": 0.1, **runs}, 0.6),
            ("a decision", runs, None),
            ("none: no run yet", {}, None),
        ):
            with self.subTest(origin=origin):
                self.assertEqual(limit_from(origin, cell, given), limit)

    def test_a_measure_with_no_limit_does_not_lose(self) -> None:
        for cell in set(self.rows) - set(self.limits):
            row = self.rows[cell]
            with self.subTest(cell=cell):
                runs = shares(row)
                self.assertFalse(runs and loses(runs))
                self.assertEqual(
                    row["limit from"] == "its smallest gain",
                    cell[1] in limits.SMALLEST_GAINS,
                )

    def test_a_loss_on_one_processor_alone_is_a_loss(self) -> None:
        for last, lost in ((0.9, True), (0.92, False)):
            runs = {"1 A": 1.2, "2 A": 1.2, "3 A": 1.2, "4 B": last}
            with self.subTest(last=last):
                self.assertEqual(loses(runs), lost)

    def test_a_loss_at_the_median_is_one_of_a_whole_percent(self) -> None:
        for median, lost in ((0.99, True), (0.996, False)):
            with self.subTest(median=median):
                self.assertEqual(loses({"1 A": median}), lost)
