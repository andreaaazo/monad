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


class LostEffects(unittest.TestCase):
    @staticmethod
    def lost(writes: float = 1200, space: float = 50) -> list[str]:
        ours = {
            "programs space": space,
            "written by reading": 0.0,
            "image extents": 1.0,
            "save extents": 50.0,
            "read cpu": 50.0,
            "random write": writes,
        }
        machines = ("desktop", "laptop", "hdd", "noAes")
        return measures.lost_effects(
            {
                (machine, system): [values]
                for machine in machines
                for system, values in {
                    "disko": dict.fromkeys(ours, 1000.0),
                    "monados": ours
                    if machine == "laptop"
                    else ours | {"random write": 1000.0},
                }.items()
            },
            {
                machine: {
                    "machine": machine,
                    "before": "disko",
                    "after": "monados",
                }
                for machine in machines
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
