# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import re
import sys
import tempfile
import unittest
from pathlib import Path
from typing import TYPE_CHECKING, Any, NamedTuple
from unittest import mock

from fake_runs import (
    EPYC,
    LAYOUTS,
    MINUS,
    OURS,
    RUN,
    UNSEEN,
    XEON,
    judged_as_in_2026,
    table,
)

if TYPE_CHECKING:
    from collections.abc import Callable, Sequence

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
clock = importlib.import_module("clock")
history = importlib.import_module("history")
limits = importlib.import_module("limits")
losses = importlib.import_module("losses")
measures = importlib.import_module("measures")
server = importlib.import_module("server")

SPEED = {"bytes": 209715200, "operations": 120}
IN_TURN = [
    *("one", "plain", "ours", "alone"),
    *("alone", "ours", "plain", "one"),
    *("one", "plain", "ours", "alone"),
]
HELD_AT = "\nHDD is held at 200 MiB/s and 120 operations per second.\n"
MACHINES = (
    Path(server.__file__).with_name("server.nix").read_text(encoding="utf-8")
)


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
RANDOM_WRITES = limits.ALL_MEASURES["random write"][0]
WRITES = f"Two NVMe: {RANDOM_WRITES}, "
WAIT = limits.ALL_MEASURES["latency"][0]


@judged_as_in_2026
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
        loss = f"{RANDOM_WRITES}, {MINUS}19%: nobody accepted it"
        self.assertEqual(
            measured_again(title, "random write", speeds),
            Taken(
                order=IN_TURN
                + ["plain", "ours", "ours", "plain", "plain", "ours"] * 2,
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
            _machine: object,
            layouts: dict[str, Any],
            _held: object,
            rounds: int = 3,
        ) -> dict[str, list[dict[str, float]]]:
            return {
                f"{name}.{area}": [
                    slow if (name, area) == ("ours", "large") else OURS
                ]
                * rounds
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
        }
        limits = [("large", "large read", 0.5, "it buys space")]
        for held, unmeasured in (({"a": SPEED}, []), ({}, [list(LAYOUTS)])):
            with (
                self.subTest(held=held),
                mock.patch.object(losses, "LIMITS", limits),
                mock.patch.object(losses, "SMALLEST_GAINS", {}),
                mock.patch.object(
                    server, "run_layouts", side_effect=taken
                ) as ran,
            ):
                runs = server.measure_layouts(
                    mock.Mock(), data | {"held": held}, EPYC
                )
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
                [
                    *unmeasured,
                    ["one", "plain", "ours"],
                    *[["plain", "ours"]] * 2,
                ],
            )

    def test_a_round_is_thrown_away_first_where_no_disk_is_held(
        self,
    ) -> None:
        layouts = {
            name: {"name": name, "areas": {"fast": True}}
            for name in ("one", "plain", "ours")
        }
        for held, unmeasured in (({}, 1), ({"a": SPEED}, 0)):
            order: list[str] = []

            def found(
                _machine: object,
                layout: dict[str, Any],
                _held: object,
                done: list[str] = order,
            ) -> dict[str, dict[str, int]]:
                done.append(layout["name"])
                return {"fast": {"turn": len(done)}}

            with (
                self.subTest(held=held),
                mock.patch.object(
                    server, "format_and_measure", side_effect=found
                ),
            ):
                runs = server.measure_layouts(
                    mock.Mock(),
                    {"layouts": layouts, "tables": [], "held": held},
                    EPYC,
                )
                once = list(layouts)
                self.assertEqual(
                    order, once * unmeasured + once + once[::-1] + once
                )
                first = len(once) * unmeasured
                self.assertEqual(
                    [run["turn"] - first for run in runs["one.fast"]], [1, 6, 7]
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
                order=IN_TURN,
                samples={f"{name}.fast": run for name, run in speeds.items()},
                listed=[(f"{WRITES}{MINUS}20%: it buys space", False)],
                against=f"{MINUS}20%",
                logged=[],
            ),
        )


def recorded(
    _folder: Path, _name: str, _page: str, _run: object, past: list[str]
) -> None:
    if past:
        raise AssertionError("; ".join(past))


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
    def test_the_memory_is_touched_before_any_layout_writes_on_it(
        self,
    ) -> None:
        steps: list[str] = []
        machine = mock.Mock()
        machine.succeed.side_effect = lambda *said: (
            steps.extend(said)
            or '{"passphrase": "/key", "programs": "/programs", "stick": "a"}'
        )
        server.start(machine)
        self.assertEqual(
            steps[-3:],
            [
                "mount -t tmpfs -o size=100% tmpfs /run/data",
                (
                    "dd if=/dev/zero of=/run/data/touched bs=1M"
                    " count=$(awk '/^MemAvailable/"
                    "{print int($2 / 1024) - 512}' /proc/meminfo);"
                    " rm /run/data/touched"
                ),
                "cp --archive /programs /run/data/programs",
            ],
        )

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


class Started(unittest.TestCase):
    def test_the_clock_is_the_true_one_before_all_else(self) -> None:
        machine = mock.Mock()
        machine.succeed.side_effect = lambda *_: (
            '{"passphrase": "/key", "programs": "/programs", "stick": "a"}'
        )
        server.start(machine)
        self.assertEqual(
            [name for name, *_ in machine.mock_calls][:3],
            ["start", "wait_for_unit", "succeed"],
        )
        self.assertEqual(
            machine.succeed.call_args_list[0], mock.call(clock.TRUE_CLOCK)
        )

    def test_an_hdd_says_its_blocks_are_larger_than_those_of_an_nvme(
        self,
    ) -> None:
        for said in (
            "blocks = {\n    nvme = 512;\n    hdd = 4096;\n  };",
            "physical_block_size = toString blocks.hdd;",
            " bs=${toString blocks.nvme} ",
        ):
            self.assertEqual(MACHINES.count(said), 1, said)
        for said in ("its blocks are of 512 bytes,", "HDD of 4096: plain"):
            self.assertIn(said, server.INTRODUCTION)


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
        mock.patch.object(history, "record", side_effect=recorded) as record,
    ):
        driver = mock.Mock(out_dir=Path(folder))
        stopped_by = stopped(server.measure_server, driver, [mock.Mock()])
        files = [
            (file.name, file.read_text(encoding="utf-8"))
            for file in Path(folder).iterdir()
        ]
    *logged, where = [call.args[0] for call in driver.logger.log.call_args_list]
    if where != "here":
        message = f"the log does not end with where it was measured: {where}"
        raise ValueError(message)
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

    def test_each_table_says_once_what_ours_adds(self) -> None:
        self.assertEqual(
            sorted(title for title, _ in limits.COMPARED),
            sorted(re.findall(r'\(table\s+"([^"]+)"', MACHINES)),
        )
        self.assertLessEqual(
            {title for title, _ in limits.NOTES},
            {title for title, _ in limits.COMPARED},
        )

    def test_a_note_is_beside_its_table_alone(self) -> None:
        runs = {"one.fast": [RUN] * 3, "ours.fast": [RUN] * 3}
        found = server.measures_of(table(*runs), LAYOUTS, runs)
        with (
            mock.patch.object(server, "COMPARED", [("A", "It adds a copy.")]),
            mock.patch.object(server, "NOTES", [("A", "Low."), ("A", "Held.")]),
        ):
            shown = "\n".join(server.shown("A", found))
            other = "\n".join(server.shown("B", found))
        self.assertIn("## A\n\nIt adds a copy.\n\n| Measure |", shown)
        self.assertTrue(shown.endswith(" |\n\n- Low.\n- Held.\n"))
        self.assertIn("## B\n\n| Measure |", other)
        self.assertTrue(other.endswith(" |\n"))

    def test_the_rows_that_only_show_the_simulated_disk_say_so(self) -> None:
        (large,) = (text for name, text in limits.NOTES if name == limits.LARGE)
        request, disk = (
            text for name, text in limits.NOTES if name == limits.PARTNER
        )
        for key in ("large read", "random write", "latency"):
            self.assertIn(limits.ALL_MEASURES[key][0], large)
        self.assertTrue(large.endswith(f"{limits.THE_DISK}."))
        self.assertTrue(request.startswith(f"{RANDOM_WRITES}: plain NixOS"))
        self.assertTrue(disk.startswith("One HDD: "))

    def test_the_page_says_what_differs_from_a_real_server(self) -> None:
        runs = {"one.fast": [RUN] * 3, "ours.fast": [RUN] * 3}
        page = page_of(tuple(runs), runs)
        (size,) = re.findall(r"systemSize = (\d+);", MACHINES)
        self.assertIn(f"has about {int(size) // 128} MiB", page)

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
            mock.patch.object(
                history, "record", side_effect=recorded
            ) as record,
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
                mock.call.logger.log("here"),
                mock.call.record(
                    steps.out_dir,
                    "disks-server",
                    mock.ANY,
                    run.return_value,
                    said.split("; "),
                ),
            ],
        )
        self.assertNotIn("here", said)
        self.assertEqual(
            [
                f"- {call.args[0]}"
                for call in steps.logger.log.call_args_list[:-1]
            ],
            re.findall(
                r"^- .*",
                record.call_args.args[2].partition("\n## Losses\n")[2],
                re.MULTILINE,
            ),
        )
        for title in titles:
            self.assertIn(f"- {title}: {WAIT}", record.call_args.args[2])
            self.assertEqual(f"{title}: {WAIT}" in said, title != "Second")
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
        loss = f"Two NVMe: {WAIT}, +100%"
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
            for last, red, said in (
                ("new", False, "measured on new, as the result kept"),
                ("red", True, "measured on new, as the result kept"),
                ("old", False, "measured on new, and the result kept on old"),
            ):
                other = history.Run(
                    date="",
                    commit="",
                    processor=last,
                    versions={history.RED: "slow"} if red else {},
                    settings={},
                    results={},
                )
                with kept.open("a", encoding="utf-8") as file:
                    file.write(history.written(other))
                self.assertEqual(server.processors(run, Path(folder)), said)
