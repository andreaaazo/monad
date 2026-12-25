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
    from collections.abc import Callable, Sequence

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
SPEED = {"bytes": 209715200, "operations": 120}
HELD_AT = "\nHDD is held at 200 MiB/s and 120 operations per second.\n"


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
    found = server.measures_of(table(1, *columns), LAYOUTS, runs)
    page: str = server.server_page(
        {"Two NVMe": found},
        losses,
        {"NixOS": "1"},
        {},
    )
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
            {
                "versions": {},
                "layouts": LAYOUTS,
                "tables": tables,
                "held": {disk: SPEED},
            }
            for disk, tables in (("a", [first, second]), ("b", [third]))
        ]
        with (
            mock.patch.object(server, "start", side_effect=started),
            mock.patch.object(server, "run_layouts", return_value=runs) as ran,
            mock.patch.object(server, "Run") as run,
            mock.patch.object(history, "record") as record,
        ):
            server.measure_server(mock.Mock(), [mock.Mock(), mock.Mock()])
        for title in titles:
            self.assertIn(f"- {title}: 4 KiB read", record.call_args.args[2])
        self.assertIn(HELD_AT, record.call_args.args[2])
        self.assertEqual(
            [list(call.args[2]) for call in ran.call_args_list], [["a"], ["b"]]
        )
        self.assertEqual(
            {
                title: list(settings["held"])
                for title, settings in run.call_args.kwargs["settings"].items()
            },
            {"First": ["a"], "Second": ["a"], "Third": ["b"]},
        )

    def test_the_losses_are_listed_or_none(self) -> None:
        runs = {"one.fast": [RUN] * 3, "ours.fast": [RUN] * 3}
        columns = ("one.fast", "ours.fast")
        self.assertIn("\n- None.\n", page_of(columns, runs))
        self.assertIn("\n- Slow.\n", page_of(columns, runs, ["Slow."]))
