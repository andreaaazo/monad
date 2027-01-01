# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import importlib
import json
import sys
import unittest
from dataclasses import replace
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


SAVING = measures.Result(
    ready=True, waits=[9.0, 8.0], wakeups=0.9, busy_wait=19.9
)
NIXOS = replace(SAVING, busy_wait=20)
FAST = measures.Result(ready=True, waits=[0.0, 0.0], wakeups=40, busy_wait=19.9)


def told(saving: measures.Result) -> list[str]:
    found = {"nixos": NIXOS, "saving": saving, "fast": FAST}
    machines = [mock.Mock() for _ in found]
    for machine, name in zip(machines, found, strict=True):
        machine.name = name
        machine.succeed.return_value = json.dumps(
            {"settings": {}, "versions": {}}
        )
    with mock.patch.multiple(
        measures,
        history=mock.DEFAULT,
        measure=lambda machine: found[machine.name],
        page=mock.DEFAULT,
        Run=mock.DEFAULT,
    ) as patched:
        measures.main(mock.Mock(), machines)
    patched["history"].record.assert_called_once()
    lost: list[str] = patched["history"].record.call_args.args[4]
    return lost


def lost_by(
    saving: measures.Result = SAVING, fast: measures.Result = FAST
) -> list[str]:
    found: list[str] = measures.lost_effects(
        {"nixos": NIXOS, "saving": saving, "fast": fast}
    )
    return found


class LostEffectsTest(unittest.TestCase):
    def test_each_effect_that_is_lost_is_named_at_its_edge(self) -> None:
        asleep = "saving no longer lets the card sleep"
        login = "{} no longer starts the sound server at the login"
        before = "the sound of {} no longer goes before the other programs"
        for found, said in (
            (lost_by(), []),
            (lost_by(replace(SAVING, ready=False)), [login.format("saving")]),
            (lost_by(fast=replace(FAST, ready=False)), [login.format("fast")]),
            (lost_by(replace(SAVING, busy_wait=20)), [before.format("saving")]),
            (
                lost_by(fast=replace(FAST, busy_wait=20)),
                [before.format("fast")],
            ),
            (lost_by(replace(SAVING, waits=[9.0, 0.0])), [asleep]),
            (lost_by(replace(SAVING, wakeups=1)), [asleep]),
            (
                lost_by(fast=replace(FAST, waits=[0.0, 0.1])),
                ["fast no longer keeps the card awake"],
            ),
        ):
            with self.subTest(said=said):
                self.assertEqual(found, said)


class RedTest(unittest.TestCase):
    def test_an_effect_that_is_lost_is_recorded_as_a_red(
        self,
    ) -> None:
        self.assertEqual(told(SAVING), [])
        self.assertEqual(told(FAST), ["saving no longer lets the card sleep"])
