# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import sys
import unittest
from pathlib import Path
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
            return {"bw": 1024, "iops": 1, "clat_ns": latency}, 9.0

        with mock.patch.object(measures, "fio", side_effect=fio):
            found = measures.measure_large_file(mock.Mock(), "/games")
        self.assertEqual((found["large read"], found["read cpu"]), (1900, 2))
        self.assertEqual(list(speeds), [])
