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
import tempfile
import unittest
from pathlib import Path
from typing import TYPE_CHECKING, Any, NamedTuple
from unittest import mock

if TYPE_CHECKING:
    from collections.abc import Callable, Mapping, Sequence

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
history = importlib.import_module("history")
limits = importlib.import_module("limits")
losses = importlib.import_module("losses")
measures = importlib.import_module("measures")
server = importlib.import_module("server")

MINUS = "\N{MINUS SIGN}"
LAYOUTS = {
    "one": {"name": "One disk"},
    "plain": {"name": "Plain NixOS"},
    "ours": {"name": "monados"},
}
RUN: dict[str, float] = dict.fromkeys(limits.ALL_MEASURES, 100.0)
OURS: dict[str, float] = {**RUN, "programs space": 50.0}
XEON = limits.GRANITE_RAPIDS
EMERALD = limits.EMERALD_RAPIDS
UNSEEN = "19-1"
EPYC = limits.MILAN
SPEED = {"bytes": 209715200, "operations": 120}
HELD_AT = "\nHDD is held at 200 MiB/s and 120 operations per second.\n"
MACHINES = (
    Path(server.__file__).with_name("server.nix").read_text(encoding="utf-8")
)


def table(*columns: str) -> dict[str, Any]:
    return {
        "title": "Two NVMe",
        "columns": columns or ("one.fast", "plain.fast", "ours.fast"),
    }


def lost(
    *,
    plain: dict[str, float] | None = None,
    ours: dict[str, float] | None = None,
) -> list[tuple[str, bool]]:
    runs = {
        f"{name}.fast": [{**run, **(changed or {})}] * 3
        for name, run, changed in (
            ("one", RUN, None),
            ("plain", RUN, plain),
            ("ours", OURS, ours),
        )
    }
    found = server.measures_of(table(), LAYOUTS, runs)
    listed: list[tuple[str, bool]] = losses.losses(table(), found, EPYC)
    return listed


@mock.patch.object(
    losses,
    "LIMITS",
    [
        ("Two NVMe", "large read", 0.5, "it buys space"),
        ("Two NVMe", "latency", 0.5, "it buys repairs"),
        ("Two", "random read", 0.5, "of another table"),
    ],
)
class Losses(unittest.TestCase):
    def test_an_accepted_loss_says_what_it_buys(self) -> None:
        self.assertEqual(
            lost(plain={"large read": 200.0}, ours={"large read": 180.0}),
            [(f"Two NVMe: Large file, read, {MINUS}10%: it buys space", False)],
        )
        self.assertEqual(
            lost(ours={"latency": 110.0}),
            [
                (
                    "Two NVMe: 4 KiB read, median wait, +10%: it buys repairs",
                    False,
                )
            ],
        )

    def test_a_loss_at_its_limit_is_accepted_and_one_past_it_is_not(
        self,
    ) -> None:
        self.assertEqual(
            lost(ours={"large read": 50.0, "latency": 200.0}),
            [
                (
                    f"Two NVMe: Large file, read, {MINUS}50%: it buys space",
                    False,
                ),
                (
                    "Two NVMe: 4 KiB read, median wait, +100%: it buys repairs",
                    False,
                ),
            ],
        )
        self.assertEqual(
            lost(ours={"large read": 49.0, "latency": 201.0}),
            [
                (
                    (
                        f"Two NVMe: Large file, read, {MINUS}51%: "
                        "past its limit, 50% of the speed of plain NixOS: "
                        "it buys space"
                    ),
                    True,
                ),
                (
                    (
                        "Two NVMe: 4 KiB read, median wait, +101%: "
                        "past its limit, 50% of the speed of plain NixOS: "
                        "it buys repairs"
                    ),
                    True,
                ),
            ],
        )

    def test_a_loss_that_nobody_accepted_for_its_table_is_past(self) -> None:
        self.assertEqual(
            lost(ours={"random read": 90.0}),
            [
                (
                    (
                        f"Two NVMe: 4 KiB random reads, {MINUS}10%: "
                        "nobody accepted it"
                    ),
                    True,
                )
            ],
        )

    def test_programs_no_longer_compressed_are_a_loss(self) -> None:
        for space, past in ((80.0, False), (81.0, True), (100.0, True)):
            listed = lost(ours={"programs space": space})
            self.assertEqual(
                [
                    is_past
                    for loss, is_past in listed
                    if "the programs are no longer compressed" in loss
                ],
                [True] if past else [],
            )

    def test_a_measure_worse_by_less_or_better_is_no_loss(self) -> None:
        self.assertEqual(lost(ours={"random read": 91.0}), [])
        self.assertEqual(
            lost(ours={"synced write": 300.0, "latency": 10.0}), []
        )

    def test_runs_that_overlap_are_no_loss(self) -> None:
        runs = {
            f"{name}.fast": [{**run, "random read": v} for v in values]
            for name, run, values in (
                ("one", RUN, (100, 100, 100)),
                ("plain", RUN, (100, 300, 300)),
                ("ours", OURS, (100, 100, 100)),
            )
        }
        found = server.measures_of(table(), LAYOUTS, runs)
        self.assertEqual(losses.losses(table(), found, EPYC), [])


class LargeFile(unittest.TestCase):
    def test_it_is_read_three_times_and_the_median_counts(self) -> None:
        speeds = iter([(900.0, 3.0), (2000.0, 1.0), (1900.0, 2.0)])

        def fio(
            _machine: object, _file: str, *options: str
        ) -> tuple[dict[str, float], float]:
            if "--rw=read --bs=1M " in options[0]:
                speed, cpu = next(speeds)
                return {"bw": speed * 1024}, cpu
            latency = {"percentile": {"50.000000": 1000}}
            return {"bw": 1024, "iops": 1, "clat_ns": latency}, 9.0

        with mock.patch.object(measures, "fio", side_effect=fio):
            found = measures.measure_large_file(mock.Mock(), "/games")
        self.assertEqual((found["large read"], found["read cpu"]), (1900, 2))
        self.assertEqual(list(speeds), [])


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


def judged_losses(
    key: str, plain: float, ours: float, title: str, processor: str
) -> list[tuple[str, bool]]:
    runs = {
        f"{name}.fast": [{key: value}] * 3
        for name, value in (
            ("one", plain),
            ("plain", plain),
            ("ours", ours),
        )
    }
    named = {**table(), "title": title}
    found = server.measures_of(named, LAYOUTS, runs)
    listed: list[tuple[str, bool]] = losses.losses(named, found, processor)
    return listed


def past_common(title: str, key: str, *shares: float) -> bool:
    less = limits.ALL_MEASURES[key][2] == "less"
    measured = [100.0 / share if less else 100.0 * share for share in shares]
    runs = {
        f"{name}.fast": [{key: value} for value in values for _ in range(3)]
        for name, values in (
            ("one", [100.0] * len(shares)),
            ("plain", [100.0] * len(shares)),
            ("ours", measured),
        )
    }
    found: bool = losses.past_common(
        {title: server.measures_of(table(), LAYOUTS, runs)}
    )
    return found


def judged(
    key: str,
    plain: float,
    ours: float,
    title: str = "Three HDDs, the large data",
    processor: str = EPYC,
) -> list[bool]:
    listed = judged_losses(key, plain, ours, title, processor)
    return [past for _, past in listed]


class Judged(unittest.TestCase):
    def test_a_loss_past_a_common_limit_is_told_on_any_processor(self) -> None:
        for title, key, limit, _ in limits.LIMITS:
            for part, past in ((0.99, True), (1.01, False)):
                with self.subTest(title=title, key=key, part=part):
                    self.assertIs(past_common(title, key, limit * part), past)
        self.assertFalse(past_common("Another table", "read cpu", 0.1))

    def test_a_loss_measured_twice_more_is_told_by_its_median(self) -> None:
        for shares, past in (
            ((0.6, 0.8, 0.8), False),
            ((0.6, 0.6, 0.8), True),
        ):
            with self.subTest(shares=shares):
                self.assertIs(
                    past_common("One NVMe", "read cpu", *shares), past
                )

    def test_the_cpu_may_lose_up_to_its_limit(self) -> None:
        for key, title in (
            ("read cpu", "Two NVMe, the fast data"),
            ("read cpu", "Three HDDs, the large data"),
            ("write cpu", "Three HDDs, the large data"),
        ):
            for ours, past in ((1.63, False), (1.65, True)):
                with self.subTest(key=key, title=title, ours=ours):
                    self.assertEqual(judged(key, 1.0, ours, title), [past])

    def test_each_processor_may_lose_up_to_the_limit_it_is_given(self) -> None:
        for key, title, edges in (
            (
                "read cpu",
                "One NVMe",
                {
                    XEON: (1.66, 1.67),
                    EPYC: (1.33, 1.34),
                    EMERALD: (1.33, 1.34),
                },
            ),
            (
                "read cpu",
                "Two NVMe, the system",
                {XEON: (2.0, 2.01), EPYC: (1.33, 1.34)},
            ),
            (
                "programs written",
                "Two NVMe, the system",
                {XEON: (0.5, 0.49), EPYC: (0.65, 0.64)},
            ),
            (
                "write cpu",
                "Two NVMe, the system",
                {
                    XEON: (1.81, 1.82),
                    EPYC: (1.81, 1.82),
                },
            ),
            (
                limits.SYNCED,
                "One NVMe",
                {
                    EMERALD: (0.6, 0.59),
                    XEON: (0.75, 0.74),
                    EPYC: (0.75, 0.74),
                },
            ),
            (
                limits.SYNCED,
                "Two NVMe, the system",
                {
                    EMERALD: (0.25, 0.24),
                    XEON: (0.35, 0.34),
                    EPYC: (0.5, 0.49),
                },
            ),
        ):
            for processor, (within, beyond) in edges.items():
                with self.subTest(key=key, title=title, processor=processor):
                    self.assertEqual(
                        [
                            judged(key, 1.0, ours, title, processor)
                            for ours in (within, beyond)
                        ],
                        [[False], [True]],
                    )

    def test_a_loss_says_whose_limit_it_had(self) -> None:
        speed = "of the speed of plain NixOS"
        generation = "that of its generation, which lost more"
        own = f"its limit, 60% {speed}, {generation}"
        common = f"its limit, 75% {speed}, the common one"
        between = ", and past the common one, 75%"
        buys = "a second disk of any kind joins with no reformat"
        for processor, ours, said, past in (
            (XEON, 1.3, f"+30%: within {own}", False),
            (XEON, 1.5, f"+50%: within {own}{between}", False),
            (XEON, 1.7, f"+70%: past {own}", True),
            (EPYC, 1.2, f"+20%: within {common}", False),
            (EPYC, 1.5, f"+50%: past {common}", True),
            (UNSEEN, 1.3, "+30%: not judged", False),
            (
                UNSEEN,
                9,
                "+800%: not judged, past the common limit, 75%",
                False,
            ),
        ):
            with self.subTest(processor=processor, ours=ours):
                loss = f"One NVMe: CPU to read 1 GiB, {said}: {buys}"
                self.assertEqual(
                    judged_losses("read cpu", 1.0, ours, "One NVMe", processor),
                    [(loss, past)],
                )

    def test_a_loss_on_the_limit_is_within(self) -> None:
        said = "its limit, 75% of the speed of plain NixOS, the common one"
        for processor, side in (
            (EPYC, f"within {said}"),
            (UNSEEN, "not judged"),
        ):
            with self.subTest(processor=processor):
                ((loss, past),) = judged_losses(
                    limits.SYNCED, 100.0, 75.0, "One NVMe", processor
                )
                self.assertIn(f"{MINUS}25%: {side}: a second", loss)
                self.assertFalse(past)

    def test_a_loss_nobody_accepted_is_past_but_on_a_processor_with_no_limits(
        self,
    ) -> None:
        title = "Two NVMe, the system"
        for processor, said, past in (
            (EPYC, "", True),
            (XEON, "", True),
            (EMERALD, "", True),
            (UNSEEN, "not judged: ", False),
        ):
            loss = f"{MINUS}90%: {said}nobody accepted it"
            with self.subTest(processor=processor):
                self.assertEqual(
                    judged_losses("random write", 100, 10, title, processor),
                    [(f"{title}: 4 KiB random writes, {loss}", past)],
                )

    def test_the_space_of_the_programs_is_judged_on_any_processor(self) -> None:
        title = "Two NVMe, the system"
        for processor in (EPYC, XEON, EMERALD, UNSEEN):
            for ours, past in ((81.0, [True]), (79.0, [])):
                with self.subTest(processor=processor, ours=ours):
                    self.assertEqual(
                        judged("programs space", 100, ours, title, processor),
                        past,
                    )

    def test_the_loss_of_the_xeon_of_run_51855001133_is_accepted(self) -> None:
        for processor, past in ((XEON, False), (EMERALD, True), (EPYC, True)):
            with self.subTest(processor=processor):
                self.assertEqual(
                    judged("read cpu", 1.32, 1.77, "One NVMe", processor),
                    [past],
                )

    def test_the_synced_writes_of_run_51955134311_are_accepted(self) -> None:
        plain = [1009.0, 954.3, 963.8, 968.5, 865.3, 944.3, 946.5, 974.5, 955.5]
        ours = [757.3, 694.3, 738.3, 468.1, 440.6, 683.8, 551.1, 716.1, 739.6]
        runs = {
            f"{name}.fast": [{limits.SYNCED: speed} for speed in speeds]
            for name, speeds in (
                ("one", plain),
                ("plain", plain),
                ("ours", ours),
            )
        }
        named = {**table(), "title": "One NVMe"}
        found = server.measures_of(named, LAYOUTS, runs)
        for processor, past in (
            (EMERALD, False),
            (UNSEEN, False),
            (XEON, True),
            (EPYC, True),
        ):
            with self.subTest(processor=processor):
                ((loss, is_past),) = losses.losses(named, found, processor)
                self.assertIn(
                    f"{MINUS}25% (of {MINUS}23%, {MINUS}50%, {MINUS}25%): ",
                    loss,
                )
                self.assertEqual(is_past, past)

    def test_large_reads_of_a_partner_may_lose_up_to_their_limit(self) -> None:
        title = "One NVMe and its partner, an HDD"
        buys = "a bad block is repaired from the other copy"
        past = "past its limit, 70% of the speed of plain NixOS: "
        for ours, said, is_past in (
            (70.0, f"{MINUS}30%: {buys}", False),
            (69.0, f"{MINUS}31%: {past}{buys}", True),
        ):
            with self.subTest(ours=ours):
                self.assertEqual(
                    judged_losses("large read", 100.0, ours, title, EPYC),
                    [(f"{title}: Large file, read, {said}", is_past)],
                )

    def test_the_loss_of_the_xeon_of_run_51820856693_is_accepted(self) -> None:
        self.assertEqual(judged("write cpu", 7.40, 9.12), [False])

    def test_a_worse_one_and_one_nobody_accepted_stay_past(self) -> None:
        self.assertEqual(judged("write cpu", 7.40, 12.3), [True])
        self.assertEqual(judged("random write", 123.0, 100.0), [True])

    def test_a_loss_past_names_the_processor_and_the_one_kept(self) -> None:
        with tempfile.TemporaryDirectory() as folder:
            kept = Path(folder) / "disks-server.jsonl"
            run = history.Run(
                date="",
                commit="",
                processor="new",
                versions={},
                settings={},
                results={},
            )
            kept.write_text("", encoding="utf-8")
            self.assertEqual(
                server.processors(run, Path(folder)),
                "measured on new, with no result kept",
            )
            for last, said in (
                ("new", "measured on new, as the result kept"),
                ("old", "measured on new, and the result kept on old"),
            ):
                other = history.Run(
                    date="",
                    commit="",
                    processor=last,
                    versions={},
                    settings={},
                    results={},
                )
                with kept.open("a", encoding="utf-8") as file:
                    file.write(history.written(other))
                self.assertEqual(server.processors(run, Path(folder)), said)


class Taken(NamedTuple):
    order: list[str]
    samples: dict[str, list[float]]
    listed: list[tuple[str, bool]]
    against: str
    logged: list[str]


def measured_again(
    title: str,
    key: str,
    speeds: dict[str, list[float]],
    processor: str = EPYC,
) -> Taken:
    order: list[str] = []

    def format_and_measure(
        _machine: object, layout: dict[str, Any], held: dict[str, Any]
    ) -> dict[str, dict[str, float]]:
        name = layout["script"]
        order.append(name)
        speed = speeds[name][order.count(name) - 1]
        return {"fast": {key: speed}} if held == {"a": SPEED} else {}

    tables = [
        {"title": title, "columns": ["one.fast", "plain.fast", "ours.fast"]},
        {
            "title": "One NVMe",
            "columns": ["one.fast", "one.fast", "alone.fast"],
        },
    ]
    names = {**LAYOUTS, "alone": {"name": "monados"}}
    data = {
        "layouts": {
            name: {**layout, "script": name, "areas": {"fast": False}}
            for name, layout in names.items()
        },
        "tables": tables,
        "held": {"a": SPEED},
    }
    machine = mock.Mock()
    with mock.patch.object(
        server, "format_and_measure", side_effect=format_and_measure
    ):
        runs = server.measure_layouts(machine, data, processor)
    found = server.measures_of(tables[0], names, runs)
    (measure,) = found.values()
    return Taken(
        order,
        {name: [run[key] for run in rounds] for name, rounds in runs.items()},
        losses.losses(tables[0], found, processor),
        losses.against_plain(measure),
        [call.args[0] for call in machine.log.call_args_list],
    )


def three_times(*shares: float) -> list[float]:
    return [100 * share for share in shares for _ in range(3)]


def kept_in_turn(key: str, *shares: float) -> list[tuple[str, bool]]:
    less = limits.ALL_MEASURES[key][2] == "less"
    ours = [1 / share for share in shares] if less else shares
    speeds = dict.fromkeys(("one", "plain", "alone"), three_times(1, 1, 1))
    speeds["ours"] = three_times(*ours)
    return measured_again("Two NVMe", key, speeds).listed


BUYS_SPACE = [("Two NVMe", "random write", 0.75, "it buys space")]
WRITES = "Two NVMe: 4 KiB random writes, "


class MeasuredAgain(unittest.TestCase):
    def test_a_loss_must_come_back_once_in_two_more_measures(self) -> None:
        for key in ("random write", "large read", "write cpu", "latency"):
            for shares, past in (
                ((0.8, 1, 1), []),
                ((0.8, 1.3, 1), []),
                ((0.8, 1, 0.8), [True]),
                ((0.8, 0.8, 1), [True]),
                ((0.8, 0.8, 0.8), [True]),
            ):
                with self.subTest(key=key, shares=shares):
                    listed = kept_in_turn(key, *shares)
                    self.assertEqual([is_past for _, is_past in listed], past)

    def test_a_loss_past_its_limit_is_judged_on_the_median_of_three(
        self,
    ) -> None:
        past = "past its limit, 75% of the speed of plain NixOS: "
        with mock.patch.object(losses, "LIMITS", BUYS_SPACE):
            for shares, said, is_past in (
                ((0.7, 0.8, 0.85), "-20% (of -30%, -20%, -15%): ", False),
                ((0.7, 1, 0.8), "-20% (of -30%, not clear, -20%): ", False),
                (
                    (0.7, 0.74, 1),
                    f"-26% (of -30%, -26%, not clear): {past}",
                    True,
                ),
            ):
                with self.subTest(shares=shares):
                    loss = said.replace("-", MINUS)
                    self.assertEqual(
                        kept_in_turn("random write", *shares),
                        [(f"{WRITES}{loss}it buys space", is_past)],
                    )

    def test_a_red_then_two_green_measures_pass_and_keep_every_sample(
        self,
    ) -> None:
        after = {
            "plain": [3443.0, 3348.0, 3275.0, 3377.0, 3409.0, 3448.0],
            "ours": [3449.0, 2664.0, 3454.0, 3369.0, 3477.0, 3393.0],
        }
        speeds = {
            "one": [3563.0] * 3,
            "alone": [3379.0] * 3,
            "plain": [3325.0] * 3 + after["plain"],
            "ours": [2680.0] * 3 + after["ours"],
        }
        title = "Two NVMe, the fast data"
        loss = f"4 KiB random writes, {MINUS}19%: nobody accepted it"
        self.assertEqual(
            measured_again(title, "random write", speeds),
            Taken(
                order=["one", "plain", "ours", "alone"] * 3
                + ["plain", "ours"] * 6,
                samples={f"{name}.fast": run for name, run in speeds.items()},
                listed=[],
                against=f"not clear (of {MINUS}19%, not clear, not clear)",
                logged=[f"measured twice more: {title}: {loss}"],
            ),
        )

    def test_a_loss_within_the_limit_of_a_xeon_is_measured_once(self) -> None:
        speeds = dict.fromkeys(("one", "plain", "alone"), three_times(1, 1, 1))
        speeds["ours"] = three_times(1.5, 1.5, 1.5)
        for processor, rounds, past in ((XEON, 3, False), (EPYC, 9, True)):
            with self.subTest(processor=processor):
                taken = measured_again(
                    "Two NVMe, the system", "read cpu", speeds, processor
                )
                self.assertEqual(len(taken.samples["ours.fast"]), rounds)
                self.assertEqual([lost for _, lost in taken.listed], [past])

    def test_both_layouts_of_a_later_table_are_measured_again(self) -> None:
        areas = ("fast", "large")
        slow = {**OURS, "large read": 60.0, "random write": 60.0}

        def taken(
            _machine: object, layouts: dict[str, Any], _held: object
        ) -> dict[str, list[dict[str, float]]]:
            return {
                f"{name}.{area}": [
                    slow if (name, area) == ("ours", "large") else OURS
                ]
                * 3
                for name in layouts
                for area in areas
            }

        data = {
            "layouts": {
                name: {"name": name, "areas": dict.fromkeys(areas, False)}
                for name in LAYOUTS
            },
            "tables": [
                {"title": a, "columns": ["one.fast", f"plain.{a}", f"ours.{a}"]}
                for a in areas
            ],
            "held": {},
        }
        limits = [("large", "large read", 0.5, "it buys space")]
        with (
            mock.patch.object(losses, "LIMITS", limits),
            mock.patch.object(losses, "SMALLEST_GAINS", {}),
            mock.patch.object(server, "run_layouts", side_effect=taken) as ran,
        ):
            runs = server.measure_layouts(mock.Mock(), data, EPYC)
        self.assertEqual(
            {column: len(rounds) for column, rounds in runs.items()},
            {
                "one.fast": 3,
                "one.large": 3,
                "plain.fast": 9,
                "plain.large": 9,
                "ours.fast": 9,
                "ours.large": 9,
            },
        )
        self.assertEqual(
            [list(call.args[1]) for call in ran.call_args_list],
            [["one", "plain", "ours"], ["plain", "ours"], ["plain", "ours"]],
        )

    def test_an_accepted_loss_is_measured_once_by_the_median_of_its_rounds(
        self,
    ) -> None:
        speeds = {
            "one": three_times(1),
            "plain": [100.0, 110.0, 95.0],
            "ours": [80.0, 60.0, 90.0],
            "alone": three_times(1),
        }
        with mock.patch.object(losses, "LIMITS", BUYS_SPACE):
            taken = measured_again("Two NVMe", "random write", speeds)
        self.assertEqual(
            taken,
            Taken(
                order=["one", "plain", "ours", "alone"] * 3,
                samples={f"{name}.fast": run for name, run in speeds.items()},
                listed=[(f"{WRITES}{MINUS}20%: it buys space", False)],
                against=f"{MINUS}20%",
                logged=[],
            ),
        )


def stopped(step: Callable[..., None], *given: object) -> str:
    try:
        step(*given)
    except AssertionError as error:
        return str(error)
    return "not stopped"


def throttled(disk: str, speed: int, operations: int) -> str:
    return (
        f"    I/O throttling:   bps={speed} bps_rd=0 iops={operations}"
        f" iops_rd=0 group=/machine/peripheral/{disk}/virtio-backend\r\n"
    )


class Held(unittest.TestCase):
    def test_each_disk_is_free_while_it_is_prepared_and_held_after(
        self,
    ) -> None:
        steps: list[str] = []
        machine = mock.Mock()
        machine.succeed.side_effect = lambda *said: steps.extend(said)
        machine.wait_until_succeeds.side_effect = steps.append
        machine.send_monitor_command.side_effect = lambda said: (
            steps.append(said)
            or "".join(throttled(name, 200, 120) for name in ("a", "b"))
        )
        held = {name: {"bytes": 200, "operations": 120} for name in ("a", "b")}
        with mock.patch.object(
            server,
            "measure_area",
            side_effect=lambda *_, **__: steps.append("measure"),
        ):
            server.format_and_measure(
                machine,
                {"script": "disko", "areas": {"fast": True, "large": False}},
                held,
            )
        set_to = "block_set_io_throttle"
        disk_a, disk_b = (
            f"/machine/peripheral/{name}/virtio-backend" for name in held
        )
        self.assertEqual(
            [step for step in steps if set_to in step or "disko" in step],
            [
                f"{set_to} {disk_a} 0 0 0 0 0 0",
                f"{set_to} {disk_b} 0 0 0 0 0 0",
                "IN_DISKO_TEST=1 disko < /dev/null 2>&1",
                f"{set_to} {disk_a} 200 0 0 120 0 0",
                f"{set_to} {disk_b} 200 0 0 120 0 0",
            ],
        )
        held_at = steps.index(f"{set_to} {disk_b} 200 0 0 120 0 0")
        self.assertEqual(
            steps[held_at + 1 : held_at + 5],
            ["info block", "measure", "info block", "measure"],
        )
        copies = next(i for i, s in enumerate(steps) if "degraded" in s)
        self.assertLess(
            copies, steps.index(f"{set_to} {disk_a} 200 0 0 120 0 0")
        )

    def test_each_run_of_a_layout_is_held(self) -> None:
        held = {"a": {"bytes": 200, "operations": 120}}
        with mock.patch.object(
            server, "format_and_measure", return_value={"fast": RUN}
        ) as measured:
            server.run_layouts(
                mock.Mock(), {"one": {"areas": {"fast": True}}}, held
            )
        self.assertEqual(
            [call.args[2] for call in measured.call_args_list], [held] * 3
        )

    def test_a_speed_that_qemu_refuses_stops_the_measure(self) -> None:
        machine = mock.Mock()
        machine.send_monitor_command.return_value = (
            "block_set_io_throttle a\r\nError: Device 'a' not found\r\n"
        )
        self.assertIn(
            "QEMU refuses", stopped(server.hold, machine, {"a": server.FREE})
        )

    def test_a_disk_not_held_at_its_speed_stops_the_measure(self) -> None:
        held = {name: {"bytes": 200, "operations": 120} for name in ("a", "b")}
        good = throttled("a", 200, 120)
        for other in (
            "",
            throttled("b", 201, 120),
            throttled("b", 200, 121),
            throttled("c", 200, 120),
        ):
            machine = mock.Mock()
            machine.send_monitor_command.return_value = good + other
            self.assertIn(
                "b is not held", stopped(server.check_held, machine, held)
            )


def page_of(
    columns: Sequence[str],
    runs: dict[str, list[dict[str, float]]],
    losses: Sequence[str] = (),
) -> str:
    found = server.measures_of(table(*columns), LAYOUTS, runs)
    page: str = server.server_page(
        {"Two NVMe": found},
        losses,
        {"NixOS": "1"},
        {},
    )
    return page


def measured_on(
    processor: str, latency: float = 200.0
) -> tuple[str, list[str], str, list[tuple[str, str]]]:
    runs = {
        "one.fast": [RUN] * 3,
        "ours.fast": [{**OURS, "latency": latency}] * 3,
    }
    started = {
        "versions": {},
        "layouts": LAYOUTS,
        "tables": [{**table(*runs), "settings": {}}],
        "held": {},
    }
    limits = [("Two NVMe", "latency", 0.6, "it is worth it")]
    own = {EPYC: {}, XEON: {("Two NVMe", "latency"): 0.5}}
    with (
        tempfile.TemporaryDirectory() as folder,
        mock.patch.object(losses, "LIMITS", limits),
        mock.patch.object(losses, "OWN_LIMITS", own),
        mock.patch.object(history, "this_generation", return_value=processor),
        mock.patch.object(server, "start", return_value=started),
        mock.patch.object(
            server,
            "measure_layouts",
            side_effect=lambda machine, *_: (
                machine.shutdown.assert_not_called() or runs
            ),
        ),
        mock.patch.object(server, "Run"),
        mock.patch.object(server, "processors", return_value="here"),
        mock.patch.object(history, "record") as record,
    ):
        driver = mock.Mock(out_dir=Path(folder))
        stopped_by = stopped(server.measure_server, driver, [mock.Mock()])
        files = [
            (file.name, file.read_text(encoding="utf-8"))
            for file in Path(folder).iterdir()
        ]
    logged = [call.args[0] for call in driver.logger.log.call_args_list]
    return stopped_by, logged, record.call_args.args[2], files


class Page(unittest.TestCase):
    def test_each_layout_is_a_column_in_its_order(self) -> None:
        speeds = {"one": 100.0, "plain": 200.0, "ours": 150.0}
        runs = {f"{n}.fast": [{"large read": v}] * 3 for n, v in speeds.items()}
        self.assertIn(
            "| Measure | Better | One disk | Plain NixOS | monados "
            "| Against Plain NixOS | Share of one disk |\n"
            "| --- | --- | --- | --- | --- | --- | --- |\n"
            "| Large file, read | more | 100 MiB/s | 200 MiB/s | 150 MiB/s "
            f"| {MINUS}25% | 150% |\n",
            page_of(tuple(runs), runs),
        )

    def test_a_gain_is_shown(self) -> None:
        speeds = {"one": 100.0, "plain": 100.0, "ours": 200.0}
        runs = {f"{n}.fast": [{"large read": v}] * 3 for n, v in speeds.items()}
        self.assertIn("| +100% | 200% |", page_of(tuple(runs), runs))

    def test_a_measure_that_a_layout_lacks_is_left_out(self) -> None:
        runs = {"one.fast": [RUN] * 3, "ours.fast": [{"large read": 1.0}] * 3}
        page = page_of(("one.fast", "ours.fast"), runs)
        self.assertNotIn("Space of the programs", page)

    def test_only_what_does_not_depend_on_speed_is_fixed(self) -> None:
        run = {"programs space": 1.0, "large read": 1.0}
        runs = {"one.fast": [run] * 3, "ours.fast": [run] * 3}
        found = server.measures_of(
            table("one.fast", "ours.fast"), LAYOUTS, runs
        )
        self.assertEqual(
            {label: measure.fixed for label, measure in found.items()},
            {"Space of the programs": True, "Large file, read": False},
        )

    def test_the_page_lists_the_losses_of_every_machine_and_table(self) -> None:
        slow = {**RUN, "latency": 200.0}
        runs = {"one.fast": [RUN] * 3, "ours.fast": [slow] * 3}
        titles = ("First", "Second", "Third")
        first, second, third = (
            {**table(*runs), "title": title, "settings": {}} for title in titles
        )
        started = [
            {
                "versions": {"NixOS": "1"},
                "layouts": LAYOUTS,
                "tables": tables,
                "held": {disk: SPEED},
            }
            for disk, tables in (("a", [first, second]), ("b", [third]))
        ]
        with (
            tempfile.TemporaryDirectory() as folder,
            mock.patch.object(
                losses, "LIMITS", [("Second", "latency", 0.6, "it is worth it")]
            ),
            mock.patch.object(
                losses, "OWN_LIMITS", {XEON: {("Second", "latency"): 0.5}}
            ),
            mock.patch.object(history, "this_generation", return_value=XEON),
            mock.patch.object(server, "start", side_effect=started),
            mock.patch.object(
                server, "measure_layouts", return_value=runs
            ) as measured,
            mock.patch.object(server, "Run") as run,
            mock.patch.object(
                server, "processors", return_value="here"
            ) as processors,
            mock.patch.object(history, "record") as record,
        ):
            steps = mock.Mock(out_dir=Path(folder))
            steps.attach_mock(processors, "processors")
            steps.attach_mock(record, "record")
            said = stopped(
                server.measure_server, steps, [mock.Mock(), mock.Mock()]
            )
            self.assertEqual(
                (steps.out_dir / "disks-server.speed").read_text("utf-8"),
                "judged-past-common\n",
            )
        self.assertEqual(
            steps.mock_calls,
            [
                *[mock.call.logger.log(mock.ANY)] * 6,
                mock.call.processors(run.return_value, steps.out_dir),
                mock.call.record(
                    steps.out_dir, "disks-server", mock.ANY, run.return_value
                ),
            ],
        )
        self.assertTrue(said.endswith("; here"))
        self.assertEqual(
            [f"- {call.args[0]}" for call in steps.logger.log.call_args_list],
            re.findall(r"^- .*", record.call_args.args[2], re.MULTILINE),
        )
        for title in titles:
            self.assertIn(f"- {title}: 4 KiB read", record.call_args.args[2])
            self.assertEqual(f"{title}: 4 KiB read" in said, title != "Second")
        self.assertIn(HELD_AT, record.call_args.args[2])
        self.assertEqual(
            [
                (list(call.args[1]["held"]), call.args[2])
                for call in measured.call_args_list
            ],
            [(["a"], XEON), (["b"], XEON)],
        )
        self.assertEqual(run.call_args.kwargs["versions"], {"NixOS": "1"})
        found = server.measures_of(first, LAYOUTS, runs)
        self.assertEqual(
            run.call_args.kwargs["results"], dict.fromkeys(titles, found)
        )
        self.assertEqual(
            {
                title: list(settings["held"])
                for title, settings in run.call_args.kwargs["settings"].items()
            },
            {"First": ["a"], "Second": ["a"], "Third": ["b"]},
        )

    def test_a_run_with_only_accepted_or_unjudged_losses_passes(self) -> None:
        loss = "Two NVMe: 4 KiB read, median wait, +100%"
        speed = "of the speed of plain NixOS"
        own_and_common = (
            ", that of its generation, which lost more,"
            " and past the common one, 60%"
        )
        for processor, stop, said in (
            (
                XEON,
                "not stopped",
                f"within its limit, 50% {speed}{own_and_common}",
            ),
            (EPYC, loss, f"past its limit, 60% {speed}, the common one"),
            (UNSEEN, "not stopped", "not judged, past the common limit, 60%"),
        ):
            with self.subTest(processor=processor):
                stopped_by, logged, _, _ = measured_on(processor)
                self.assertIn(stop, stopped_by)
                self.assertEqual(logged[-1], f"{loss}: {said}: it is worth it")

    def test_log_page_and_file_say_whether_a_speed_is_judged(self) -> None:
        said = (
            "Speed not judged: CPU family 19, model 1, has fewer than the 3"
            " runs that set its limits"
        )
        for processor, latency, first, speed in (
            (EPYC, 160.0, [], "judged\n"),
            (XEON, 160.0, [], "judged\n"),
            (XEON, 170.0, [], "judged-past-common\n"),
            (UNSEEN, 160.0, [said], "not-judged-19-1\n"),
            (UNSEEN, 170.0, [said], "not-judged-19-1\n"),
        ):
            with self.subTest(processor=processor, latency=latency):
                _, logged, page, files = measured_on(processor, latency)
                self.assertEqual(logged[:-1], first)
                listed = "".join(f"- {line}\n" for line in logged)
                self.assertIn(f"\n\n{listed}\n", page)
                self.assertEqual(files, [("disks-server.speed", speed)])

    def test_the_losses_are_listed_or_none(self) -> None:
        runs = {"one.fast": [RUN] * 3, "ours.fast": [RUN] * 3}
        columns = ("one.fast", "ours.fast")
        self.assertIn("\n- None.\n", page_of(columns, runs))
        self.assertIn("\n- Slow.\n", page_of(columns, runs, ["Slow."]))
