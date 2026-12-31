# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import unittest
from contextlib import nullcontext
from itertools import count
from queue import Empty
from types import SimpleNamespace
from unittest import mock

import machines
import steps

WATCH = "Started Forward Password Requests to Plymouth Directory Watch."
QUESTION = "Started Forward Password Requests to Plymouth."
CUT = (
    "Started Forward Pass[    5.210000] usb 1-1: Manufacturer: QEMU",
    "word Requests to Plymouth.",
)
OPENED = "Finished Cryptography Setup for system."


class Machine:
    def __init__(self, *said: str) -> None:
        self.said = list(said)
        self.done = []
        self.last_lines = self
        self.nested = nullcontext

    def get(self, *, timeout: float) -> str:
        if not timeout or not self.said:
            raise Empty
        self.done.append(self.said.pop(0))
        return self.done[-1]

    def start(self) -> None:
        self.done.append("start")

    def send_chars(self, chars: str) -> None:
        self.done.append(chars)

    def wait_for_unit(self, unit: str) -> None:
        self.done.append(unit)

    def succeed(self, command: str) -> None:
        self.done.append(command)


class Starting(unittest.TestCase):
    def setUp(self) -> None:
        clock = SimpleNamespace(monotonic=count(1000).__next__)
        patch = mock.patch.object(steps, "time", clock)
        patch.start()
        self.addCleanup(patch.stop)

    def test_nothing_is_typed_before_the_machine_asks(self) -> None:
        for question in ((QUESTION,), CUT):
            with self.subTest(question=question):
                machine = Machine(WATCH, *question, OPENED)
                machines.start(machine)
                before = ["start", WATCH, *question]
                self.assertEqual(
                    machine.done[: len(before) + 2],
                    [*before, "trial\n", OPENED],
                )

    def test_a_machine_that_never_asks_is_red_with_nothing_typed(self) -> None:
        machine = Machine(WATCH)
        try:
            machines.start(machine)
        except AssertionError as refusal:
            told = str(refusal)
        else:
            told = "nothing"
        self.assertEqual(told, f"the console never said {QUESTION}")
        self.assertEqual(machine.done, ["start", WATCH])


if __name__ == "__main__":
    unittest.main()
