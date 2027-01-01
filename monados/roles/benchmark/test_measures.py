# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import json
import os
import sys
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[2] / "benchmarks"))
measures = importlib.import_module("measures")

SAID = """\
200.50 790.00
version 17
timestamp 4294892296
cpu0 0 0 0 0 0 0 1500000000 7 9
domain0 MC 3 0 0 0 0 0 0 0 0
cpu1 0 0 0 0 0 0 500000000 7 9
MemTotal:        2048000 kB
MemFree:         1024000 kB
MemAvailable:    1536000 kB
HugePages_Total:       0
              count:    1000
              count:    24
"""

MORE_WORK = (
    "at rest the processor works 0.60% of one core, and 0.40% on plain NixOS"
)
LEGS = "journal_sectors:16072\n" * 8
HELD = 8 * 16072 / 2048
MORE_MEMORY = (
    "at rest 168 MiB more than plain NixOS are in use, 63 of them the journals"
    " of the disks: the rest is past 105"
)
MORE_ON_A_LARGER_MACHINE = (
    "at rest 113 MiB more than plain NixOS are in use, and 144 more on a"
    " machine with 32 GiB: past 256"
)
CAP = 16384


def rested(shares: list[float], memory: float) -> list[measures.Reading]:
    return [
        measures.Reading(
            uptime=100 * window, worked=sum(shares[:window]), memory=memory
        )
        for window in range(len(shares) + 1)
    ]


def found(
    plain: list[float], ours: list[float], more: float = 0
) -> dict[str, measures.Measure]:
    return measures.measures_of(
        {
            measures.PLAIN: rested(plain, 200),
            measures.OURS: rested(ours, 200 + more),
        }
    )


class ReadingTest(unittest.TestCase):
    def test_reads_the_work_of_every_processor_and_the_memory_in_use(
        self,
    ) -> None:
        self.assertEqual(
            measures.reading(SAID),
            measures.Reading(uptime=200.5, worked=2, memory=496),
        )

    def test_the_work_is_a_share_of_one_core_window_by_window(self) -> None:
        readings = [
            measures.Reading(uptime=uptime, worked=worked, memory=0)
            for uptime, worked in ((100, 1), (150, 1.5), (250, 3.5))
        ]
        self.assertEqual(measures.processor(readings), [1, 2])


class RestTest(unittest.TestCase):
    def test_reads_at_both_ends_of_each_window_of_the_rest(self) -> None:
        machine = mock.Mock()
        machine.succeed.return_value = SAID
        with mock.patch.object(measures, "sleep") as sleep:
            readings = measures.rest({measures.OURS: machine})
        self.assertEqual(
            sleep.mock_calls,
            [mock.call(wait) for wait in (180, 30, 30, 30, 30)],
        )
        self.assertEqual(
            readings, {measures.OURS: [measures.reading(SAID)] * 5}
        )
        self.assertEqual(
            machine.succeed.mock_calls,
            [mock.call(measures.TRUE_CLOCK)] + [mock.call(measures.READ)] * 5,
        )


class JournalsTest(unittest.TestCase):
    def test_the_journals_of_every_leg_count(self) -> None:
        machine = mock.Mock()
        machine.succeed.return_value = LEGS
        self.assertEqual(measures.journals(machine), HELD)
        machine.succeed.assert_called_once_with(measures.JOURNALS)


class PastLimitsTest(unittest.TestCase):
    def test_a_server_that_rests_as_plain_nixos_passes(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.4, 0.5], [0.4, 0.6], 167), CAP, HELD),
            [],
        )

    def test_a_server_that_rests_more_passes(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.8, 0.9], [0.4, 0.5], -9), CAP, HELD),
            [],
        )

    def test_a_core_kept_at_work_fails_though_plain_nixos_does_too(
        self,
    ) -> None:
        self.assertEqual(
            measures.past_limits(found([1.1, 1.2], [1.1, 1.2]), CAP, HELD),
            ["at rest the processor works 1.15% of one core, past 1%"],
        )

    def test_more_work_than_plain_nixos_fails_once_clear(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.4, 0.4], [0.6, 0.6]), CAP, HELD),
            [MORE_WORK],
        )

    def test_less_than_a_fifth_of_a_percent_more_is_not_clear(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.2, 0.2], [0.39, 0.39]), CAP, HELD), []
        )

    def test_more_memory_than_the_servers_of_today_fails(self) -> None:
        self.assertEqual(
            measures.past_limits(found([0.5], [0.5], 168), CAP, HELD),
            [MORE_MEMORY],
        )

    def test_the_tables_of_zram_of_a_larger_machine_count(self) -> None:
        self.assertEqual(
            [
                measures.past_limits(found([0.5], [0.5], more), 2 * CAP, HELD)
                for more in (112, 113)
            ],
            [[], [MORE_ON_A_LARGER_MACHINE]],
        )


class RedTest(unittest.TestCase):
    def test_a_server_past_a_limit_turns_the_benchmark_red_once_recorded(
        self,
    ) -> None:
        plain, ours = mock.Mock(), mock.Mock()
        described = json.dumps(
            {
                "settings": {"zramSwap": {"memoryMax": CAP * 2**20}},
                "versions": dict.fromkeys(
                    measures.history.ALWAYS_IN_THE_RULER, "1"
                ),
            }
        )
        ours.succeed.side_effect = lambda command: (
            LEGS if command == measures.JOURNALS else described
        )
        said = {}
        for more in (167, 168):
            readings = {
                measures.PLAIN: rested([0.5], 200),
                measures.OURS: rested([0.5], 200 + more),
            }
            with (
                TemporaryDirectory() as folder,
                mock.patch.object(
                    measures, "rest", return_value=readings
                ) as rest,
                mock.patch.dict(os.environ, BENCHMARK_COMMIT="0" * 40),
            ):
                kept = Path(folder, "server.jsonl")
                kept.touch()
                try:
                    measures.at_rest(
                        mock.Mock(out_dir=Path(folder)), plain, ours
                    )
                except AssertionError as error:
                    said[more] = str(error)
                self.assertEqual(
                    len(kept.read_text(encoding="utf-8").splitlines()), 1
                )
                rest.assert_called_once_with(
                    {measures.PLAIN: plain, measures.OURS: ours}
                )
        self.assertEqual(said, {168: MORE_MEMORY})
