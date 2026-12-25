# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import sys
import unittest
from pathlib import Path
from typing import TYPE_CHECKING, Any
from unittest import mock

if TYPE_CHECKING:
    from collections.abc import Sequence

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
history = importlib.import_module("history")
server = importlib.import_module("server")

MINUS = "\N{MINUS SIGN}"
LAYOUTS = {
    "one": {"name": "One disk"},
    "plain": {"name": "Plain NixOS"},
    "ours": {"name": "monados"},
}
RUN: dict[str, float] = dict.fromkeys(server.ALL_MEASURES, 100.0)


def table(writes: int | None, *columns: str) -> dict[str, Any]:
    return {
        "title": "Two NVMe",
        "writes": writes,
        "columns": columns or ("one.fast", "plain.fast", "ours.fast"),
    }


def lost(
    writes: int | None,
    *,
    plain: dict[str, float] | None = None,
    ours: dict[str, float] | None = None,
) -> list[str]:
    runs = {
        f"{name}.fast": [{**RUN, **(changed or {})}] * 3
        for name, changed in (("one", None), ("plain", plain), ("ours", ours))
    }
    found = server.measures_of(table(writes), LAYOUTS, runs)
    return server.losses(table(writes), found)


class Losses(unittest.TestCase):
    def test_a_measure_worse_by_a_tenth_is_a_loss(self) -> None:
        self.assertEqual(
            lost(1, plain={"large read": 200.0}, ours={"large read": 180.0}),
            [f"Two NVMe: Large file, read, {MINUS}10% against plain NixOS"],
        )
        self.assertEqual(
            lost(1, ours={"latency": 110.0}),
            ["Two NVMe: 4 KiB read, median wait, +10% against plain NixOS"],
        )

    def test_a_measure_worse_by_less_or_better_is_no_loss(self) -> None:
        self.assertEqual(lost(1, ours={"large read": 91.0}), [])
        self.assertEqual(lost(1, ours={"latency": 109.0}), [])
        self.assertEqual(
            lost(1, ours={"large read": 300.0, "latency": 10.0}), []
        )

    def test_runs_that_overlap_are_no_loss(self) -> None:
        for one, plain, ours in (
            ((100, 100, 100), (100, 300, 300), (100, 100, 100)),
            ((100, 100, 80), (89, 89, 89), (89, 101, 85)),
        ):
            runs = {
                f"{name}.fast": [{**RUN, "large read": v} for v in values]
                for name, values in (
                    ("one", one),
                    ("plain", plain),
                    ("ours", ours),
                )
            }
            found = server.measures_of(table(1), LAYOUTS, runs)
            self.assertEqual(server.losses(table(1), found), [])

    def test_each_read_and_write_below_its_share_is_a_loss(self) -> None:
        for writes, key, label in (
            (2, "programs read", "Programs, first read"),
            (2, "large read", "Large file, read"),
            (2, "random read", "4 KiB random reads"),
            (1, "programs written", "Programs, written"),
            (1, "large write", "Large file, written"),
            (1, "random write", "4 KiB random writes"),
            (1, "synced write", "4 KiB writes, each synced"),
        ):
            slow = {key: 89.0}
            self.assertEqual(
                lost(writes, plain=slow, ours=slow),
                [f"Two NVMe: {label}, 89% of one disk, below 90%"],
            )

    def test_the_journal_halves_the_target_of_the_writes(self) -> None:
        slow = {"large write": 45.0}
        self.assertEqual(lost(2, plain=slow, ours=slow), [])
        slow = {"large write": 44.0}
        self.assertEqual(
            lost(2, plain=slow, ours=slow),
            ["Two NVMe: Large file, written, 44% of one disk, below 45%"],
        )

    def test_only_reads_and_writes_have_a_target(self) -> None:
        slow = {"latency": 10.0}
        self.assertEqual(lost(1, plain=slow, ours=slow), [])

    def test_a_candidate_is_not_judged(self) -> None:
        self.assertEqual(lost(None, ours={"large read": 1.0}), [])


def page_of(
    columns: Sequence[str],
    runs: dict[str, list[dict[str, float]]],
    losses: Sequence[str] = (),
) -> str:
    found = server.measures_of(table(1, *columns), LAYOUTS, runs)
    page: str = server.server_page({"Two NVMe": found}, losses, {"NixOS": "1"})
    return page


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

    def test_a_measure_that_a_layout_lacks_is_left_out(self) -> None:
        runs = {"one.fast": [RUN] * 3, "ours.fast": [{"large read": 1.0}] * 3}
        page = page_of(("one.fast", "ours.fast"), runs)
        self.assertNotIn("Space of the programs", page)

    def test_only_what_does_not_depend_on_speed_is_fixed(self) -> None:
        run = {"programs space": 1.0, "large read": 1.0}
        runs = {"one.fast": [run] * 3, "ours.fast": [run] * 3}
        found = server.measures_of(
            table(1, "one.fast", "ours.fast"), LAYOUTS, runs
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
            {**table(1, *runs), "title": title, "settings": {}}
            for title in titles
        )
        started = [
            {"versions": {}, "layouts": LAYOUTS, "tables": tables}
            for tables in ([first, second], [third])
        ]
        with (
            mock.patch.object(server, "start", side_effect=started),
            mock.patch.object(server, "run_layouts", return_value=runs),
            mock.patch.object(server, "Run"),
            mock.patch.object(history, "record") as record,
        ):
            server.measure_server(mock.Mock(), [mock.Mock(), mock.Mock()])
        for title in titles:
            self.assertIn(f"- {title}: 4 KiB read", record.call_args.args[2])

    def test_the_losses_are_listed_or_none(self) -> None:
        runs = {"one.fast": [RUN] * 3, "ours.fast": [RUN] * 3}
        columns = ("one.fast", "ours.fast")
        self.assertIn("\n- None.\n", page_of(columns, runs))
        self.assertIn("\n- Slow.\n", page_of(columns, runs, ["Slow."]))
