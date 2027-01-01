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

SAVING = measures.Result(
    ready=True, waits=[9.0, 8.0], wakeups=0.9, busy_wait=19.9
)
FAST = measures.Result(ready=True, waits=[0.0, 0.0], wakeups=40, busy_wait=19.9)


def told(saving: measures.Result) -> str:
    found = {"nixos": SAVING, "saving": saving, "fast": FAST}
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
        try:
            measures.main(mock.Mock(), machines)
        except AssertionError as error:
            said = str(error)
        else:
            said = "nothing"
    patched["history"].record.assert_called_once()
    return said


def lost(
    saving: measures.Result = SAVING, fast: measures.Result = FAST
) -> list[str]:
    found: list[str] = measures.lost_effects({"saving": saving, "fast": fast})
    return found


class LostEffectsTest(unittest.TestCase):
    def test_each_effect_that_is_lost_is_named_at_its_edge(self) -> None:
        asleep = "saving no longer lets the card sleep"
        login = "{} no longer starts the sound server at the login"
        before = "the sound of {} no longer goes before the other programs"
        for found, said in (
            (lost(), []),
            (lost(replace(SAVING, ready=False)), [login.format("saving")]),
            (lost(fast=replace(FAST, ready=False)), [login.format("fast")]),
            (lost(replace(SAVING, busy_wait=20)), [before.format("saving")]),
            (lost(fast=replace(FAST, busy_wait=20)), [before.format("fast")]),
            (lost(replace(SAVING, waits=[9.0, 0.0])), [asleep]),
            (lost(replace(SAVING, wakeups=1)), [asleep]),
            (
                lost(fast=replace(FAST, waits=[0.0, 0.1])),
                ["fast no longer keeps the card awake"],
            ),
        ):
            with self.subTest(said=said):
                self.assertEqual(found, said)


class RedTest(unittest.TestCase):
    def test_an_effect_that_is_lost_turns_the_benchmark_red_once_recorded(
        self,
    ) -> None:
        self.assertEqual(told(SAVING), "nothing")
        self.assertEqual(told(FAST), "saving no longer lets the card sleep")
