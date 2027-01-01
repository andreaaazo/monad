# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import sys
import unittest
from pathlib import Path
from typing import Any
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[3] / "benchmarks"))
measures = importlib.import_module("measures")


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
            return {"bw": 1024, "iops": 1, "lat_ns": latency}, 9.0

        with mock.patch.object(measures, "fio", side_effect=fio):
            found = measures.measure_large_file(mock.Mock(), "/games")
        self.assertEqual((found["large read"], found["read cpu"]), (1900, 2))
        self.assertEqual(list(speeds), [])

    def test_the_wait_of_one_read_holds_its_submission(self) -> None:
        asked: list[str] = []

        def fio(
            _machine: object, _file: str, *options: str
        ) -> tuple[dict[str, Any], float]:
            words = " ".join(options)
            asked.append(words)
            after = {"percentile": {"50.000000": 40_000}}
            whole = {"percentile": {"50.000000": 54_000}}
            return {
                "bw": 1,
                "iops": 1,
                "clat_ns": after,
                "lat_ns": whole if "--lat_percentiles=1" in words else {},
            }, 1.0

        with mock.patch.object(measures, "fio", side_effect=fio):
            found = measures.measure_large_file(mock.Mock(), "/games")
        self.assertEqual(found["latency"], 54)
        self.assertIn("--rw=randread --iodepth=1 ", asked[-1])

    def test_random_reads_are_left_out_when_not_asked(self) -> None:
        asked: list[str] = []

        def fio(
            _machine: object, _file: str, *options: str
        ) -> tuple[dict[str, Any], float]:
            asked.append(" ".join(options))
            waits = {"percentile": {"50.000000": 1}}
            return {"bw": 1, "iops": 1, "lat_ns": waits}, 1.0

        with mock.patch.object(measures, "fio", side_effect=fio):
            found = measures.measure_large_file(
                mock.Mock(), "/large", random_reads=False
            )
        self.assertNotIn("random read", found)
        self.assertFalse(
            [said for said in asked if "--rw=randread --iodepth=32" in said]
        )


def compsize(**sizes: int) -> str:
    return "\n".join(
        [
            "Processed 3 files, 2 regular extents (2 refs), 1 inline.",
            "Type       Perc     Disk Usage   Uncompressed Referenced  ",
            *(
                f"{kind:<10} {'50%':<8} {size:<12} {9000:<12} {9000:<12}"
                for kind, size in sizes.items()
            ),
            "",
        ]
    )


class Game(unittest.TestCase):
    def test_the_part_that_is_left_uncompressed_is_read(self) -> None:
        for said, whole in (
            (compsize(TOTAL=8000, none=8000), 100.0),
            (compsize(TOTAL=8000, none=6000, zstd=2000), 75.0),
            (compsize(TOTAL=8000, none=6000, zlib=1000, lzo=1000), 75.0),
            (compsize(TOTAL=8000, none=7000, prealloc=1000), 100.0),
        ):
            with (
                self.subTest(said=said),
                mock.patch.multiple(
                    measures,
                    copy=mock.Mock(return_value=(700.0, 300.0, 650.0)),
                    read=mock.Mock(return_value=400.0),
                    written=mock.Mock(side_effect=[5.0, 12.0]),
                ),
            ):
                machine = mock.Mock(succeed=mock.Mock(return_value=said))
                found = measures.measure_game(machine, "system", "/games")
                self.assertEqual(
                    found,
                    {
                        "game read": 400,
                        "game whole": whole,
                        "game written": 300,
                        "written by reading": 7,
                    },
                )
                self.assertLessEqual(found.keys(), measures.MEASURES.keys())


MACHINES = ("desktop", "laptop", "ssd", "hdd", "noAes")


def runs_with(
    writes: float = 1200, space: float = 50, packed: str = ""
) -> measures.Runs:
    ours = {
        "game whole": 1000.0,
        "programs space": space,
        "written by reading": 0.0,
        "image extents": 1.0,
        "save extents": 50.0,
        "read cpu": 50.0,
        "random write": writes,
    }
    return {
        (machine, system): [values]
        for machine in MACHINES
        for system, values in {
            "disko": dict.fromkeys(ours, 1000.0),
            "monados": ours
            | ({} if machine == "laptop" else {"random write": 1000.0})
            | ({"game whole": 999.0} if machine == packed else {}),
        }.items()
    }


class LostEffects(unittest.TestCase):
    @staticmethod
    def lost(
        writes: float = 1200, space: float = 50, packed: str = ""
    ) -> list[str]:
        return measures.lost_effects(
            runs_with(writes, space, packed),
            {
                machine: {
                    "machine": machine,
                    "before": "disko",
                    "after": "monados",
                }
                for machine in MACHINES
            },
        )

    def test_a_laptop_writes_at_random_a_fifth_faster(self) -> None:
        self.assertEqual(self.lost(writes=1200), [])
        self.assertEqual(
            self.lost(writes=1190),
            [
                (
                    "a laptop no longer writes at random faster:"
                    " 1.19 of the default, at least 1.2"
                ),
            ],
        )

    def test_a_game_is_compressed_on_no_disk(self) -> None:
        for machine in MACHINES:
            with self.subTest(machine):
                self.assertEqual(
                    self.lost(packed=machine),
                    [
                        (
                            f"the games of {machine} are compressed:"
                            " 1.00 of the default, at least 1"
                        )
                    ],
                )

    def test_a_loss_past_a_limit_is_named_beside_a_gain_too_small(self) -> None:
        self.assertEqual(
            self.lost(writes=1190, space=810),
            [
                (
                    "the programs are no longer compressed:"
                    " 0.81 of the default, limit 0.8"
                ),
                (
                    "a laptop no longer writes at random faster:"
                    " 1.19 of the default, at least 1.2"
                ),
            ],
        )


class Rounds(unittest.TestCase):
    def test_each_layout_is_formatted_on_an_emptied_disk(self) -> None:
        steps: list[str] = []
        machine = mock.Mock()
        machine.succeed.side_effect = lambda *said: steps.extend(said)
        scenarios = [
            {
                "after": f"/monados-{disk}",
                "before": "/disko",
                "device": f"/dev/{disk}",
                "mapping": "system",
            }
            for disk in ("nvme", "nvme", "hdd")
        ]
        scenarios[2]["before"] = "/disko-hdd"
        with mock.patch.object(measures, "measure", return_value={}):
            runs = measures.run_layouts(machine, scenarios)
        formats = [
            step.removesuffix(" < /dev/null 2>&1")
            for step in steps
            if "blkdiscard" in step or "/dev/null" in step
        ]
        self.assertEqual(
            formats,
            [
                *("blkdiscard --force /dev/nvme", "/disko"),
                *("blkdiscard --force /dev/nvme", "/monados-nvme"),
                *("blkdiscard --force /dev/hdd", "/disko-hdd"),
                *("blkdiscard --force /dev/hdd", "/monados-hdd"),
            ]
            * 3,
        )
        self.assertEqual({len(found) for found in runs.values()}, {3})


def told(writes: float) -> list[str]:
    def prepare(machine: mock.Mock) -> dict[str, object]:
        scenario = {
            "after": "monados",
            "before": "disko",
            "name": machine.name,
            "settings": {},
            "title": machine.name,
        }
        return {"scenarios": [scenario], "versions": {}}

    machines = [mock.Mock() for _ in MACHINES]
    for machine, name in zip(machines, MACHINES, strict=True):
        machine.name = name
    with mock.patch.multiple(
        measures,
        history=mock.DEFAULT,
        page=mock.DEFAULT,
        prepare=prepare,
        Run=mock.DEFAULT,
        run_layouts=lambda machine, _scenarios: {
            place: values
            for place, values in runs_with(writes).items()
            if place[0] == machine.name
        },
    ) as patched:
        measures.main(mock.Mock(), machines)
    patched["history"].record.assert_called_once()
    lost: list[str] = patched["history"].record.call_args.args[4]
    return lost


class RedTest(unittest.TestCase):
    def test_an_effect_that_is_lost_is_recorded_as_a_red(
        self,
    ) -> None:
        self.assertEqual(told(1200), [])
        self.assertEqual(
            told(1190),
            [
                (
                    "a laptop no longer writes at random faster:"
                    " 1.19 of the default, at least 1.2"
                )
            ],
        )
