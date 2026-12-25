# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import re
import sys
import tempfile
import unittest
from pathlib import Path
from typing import TYPE_CHECKING, Any
from unittest import mock

if TYPE_CHECKING:
    from collections.abc import Callable, Sequence

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
history = importlib.import_module("history")
measures = importlib.import_module("measures")
server = importlib.import_module("server")

MINUS = "\N{MINUS SIGN}"
LAYOUTS = {
    "one": {"name": "One disk"},
    "plain": {"name": "Plain NixOS"},
    "ours": {"name": "monados"},
}
RUN: dict[str, float] = dict.fromkeys(server.ALL_MEASURES, 100.0)
OURS: dict[str, float] = {**RUN, "programs space": 50.0}
SPEED = {"bytes": 209715200, "operations": 120}
HELD_AT = "\nHDD is held at 200 MiB/s and 120 operations per second.\n"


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
    listed: list[tuple[str, bool]] = server.losses(table(), found)
    return listed


@mock.patch.object(
    server,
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
        self.assertEqual(server.losses(table(), found), [])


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
        for title, key, limit, gain in server.LIMITS:
            with self.subTest(title=title, key=key):
                self.assertIn(key, server.ALL_MEASURES)
                self.assertGreaterEqual(limit, 0.25)
                self.assertLess(limit, 0.9)
                self.assertTrue(gain)

    def test_each_limit_is_of_a_table_of_the_machines(self) -> None:
        machines = (
            Path(server.__file__)
            .with_name("server.nix")
            .read_text(encoding="utf-8")
        )
        for title in {title for title, *_ in server.LIMITS}:
            self.assertIn(f'(table "{title}" ', machines)
        self.assertEqual(
            sorted(re.findall(r'"(\w+\.\w+)"\s*\)', machines)),
            [
                "alone.fast",
                "mixed.fast",
                "mixed.large",
                "pair.fast",
                "pair.system",
            ],
        )


def judged(
    key: str,
    plain: float,
    ours: float,
    title: str = "Three HDDs, the large data",
) -> list[bool]:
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
    return [past for _, past in server.losses(named, found)]


class Judged(unittest.TestCase):
    def test_the_cpu_may_lose_up_to_its_limit(self) -> None:
        for key, title in (
            ("read cpu", "Two NVMe, the fast data"),
            ("read cpu", "Three HDDs, the large data"),
            ("write cpu", "Three HDDs, the large data"),
        ):
            for ours, past in ((1.63, False), (1.65, True)):
                with self.subTest(key=key, title=title, ours=ours):
                    self.assertEqual(judged(key, 1.0, ours, title), [past])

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
            mock.patch.object(
                server, "LIMITS", [("Second", "latency", 0.5, "it is worth it")]
            ),
            mock.patch.object(server, "start", side_effect=started),
            mock.patch.object(server, "run_layouts", return_value=runs) as ran,
            mock.patch.object(server, "Run") as run,
            mock.patch.object(
                server, "processors", return_value="here"
            ) as processors,
            mock.patch.object(history, "record") as record,
        ):
            steps = mock.Mock()
            steps.attach_mock(processors, "processors")
            steps.attach_mock(record, "record")
            said = stopped(
                server.measure_server, steps, [mock.Mock(), mock.Mock()]
            )
        self.assertEqual(
            steps.mock_calls,
            [
                mock.call.processors(run.return_value, steps.out_dir),
                mock.call.record(
                    steps.out_dir, "disks-server", mock.ANY, run.return_value
                ),
            ],
        )
        self.assertTrue(said.endswith("; here"))
        for title in titles:
            self.assertIn(f"- {title}: 4 KiB read", record.call_args.args[2])
            self.assertEqual(f"{title}: 4 KiB read" in said, title != "Second")
        self.assertIn(HELD_AT, record.call_args.args[2])
        self.assertEqual(
            [list(call.args[2]) for call in ran.call_args_list], [["a"], ["b"]]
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

    def test_a_run_with_only_accepted_losses_passes(self) -> None:
        slow = {**OURS, "latency": 200.0}
        runs = {"one.fast": [RUN] * 3, "ours.fast": [slow] * 3}
        started = {
            "versions": {},
            "layouts": LAYOUTS,
            "tables": [{**table(*runs), "settings": {}}],
            "held": {},
        }
        with (
            mock.patch.object(
                server,
                "LIMITS",
                [("Two NVMe", "latency", 0.5, "it is worth it")],
            ),
            mock.patch.object(server, "start", return_value=started),
            mock.patch.object(server, "run_layouts", return_value=runs),
            mock.patch.object(server, "Run"),
            mock.patch.object(server, "processors", return_value="here"),
            mock.patch.object(history, "record"),
        ):
            self.assertEqual(
                stopped(server.measure_server, mock.Mock(), [mock.Mock()]),
                "not stopped",
            )

    def test_the_losses_are_listed_or_none(self) -> None:
        runs = {"one.fast": [RUN] * 3, "ours.fast": [RUN] * 3}
        columns = ("one.fast", "ours.fast")
        self.assertIn("\n- None.\n", page_of(columns, runs))
        self.assertIn("\n- Slow.\n", page_of(columns, runs, ["Slow."]))
