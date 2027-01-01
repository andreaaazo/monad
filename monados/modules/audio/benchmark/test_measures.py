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


def lost(nixos: float) -> list[str]:
    found: list[str] = measures.lost_effects(
        {
            name: measures.Result(
                ready=True, waits=[wait], wakeups=0, busy_wait=busy
            )
            for name, wait, busy in (
                ("nixos", 9, nixos),
                ("saving", 9, 1),
                ("fast", 0, 1),
            )
        }
    )
    return found


class ReferenceTest(unittest.TestCase):
    def test_a_processor_that_nothing_keeps_busy_is_no_measure(self) -> None:
        self.assertEqual(lost(20), [])
        self.assertEqual(
            lost(19.996),
            [
                (
                    "the sound of NixOS waits 19.996 \N{MICRO SIGN}s for a busy"
                    " processor, at least 20: nothing kept it busy, or NixOS"
                    " has our priority now"
                )
            ],
        )

    def test_the_busy_programs_are_still_there_once_the_sound_ends(
        self,
    ) -> None:
        machine = mock.Mock()
        turns = iter([(0, 0), (50000, 2)])
        with (
            mock.patch.object(measures, "time"),
            mock.patch.object(measures, "waited_and_turns", side_effect=turns),
        ):
            self.assertEqual(measures.wait_when_busy(machine), 25)
        self.assertEqual(
            machine.succeed.call_args,
            mock.call("systemctl is-active busy", "systemctl stop busy"),
        )


class PageTest(unittest.TestCase):
    def test_a_card_that_never_sleeps_is_awake_and_waits_no_time(self) -> None:
        found = measures.measures_of(
            {
                name: measures.Result(
                    ready=True, waits=waits, wakeups=0, busy_wait=1
                )
                for name, waits in (
                    ("nixos", [60.0, 62.0, 0]),
                    ("saving", [61.0]),
                    ("fast", [0, 0, 0]),
                )
            }
        )
        rows = measures.page(found, {}).splitlines()
        self.assertEqual(
            [row for row in rows if row.startswith("| Wait for the card")],
            [
                (
                    "| Wait for the card after a silence, median"
                    " | 60 ms | 61 ms | awake |"
                )
            ],
        )
