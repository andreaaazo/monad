# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

"""Tests that a step types only once Linux has started the keyboard."""

import unittest
from contextlib import nullcontext
from itertools import count
from pathlib import Path
from tempfile import TemporaryDirectory
from types import SimpleNamespace
from unittest import mock

import keyboard

FIRMWARE = (
    *("reset", "cad", "ca7", "caa", "c60", "kf4", "cab", "kff", "kf0", "k02"),
    *("kf4", "ked", "k00"),
)
LINUX = (
    *("c20", "c60", "cd3", "ca7", "c20", "ca8", "c60", "cd3", "c60", "cd3"),
    *("c60", "kf2", "kf5", "ked", "k00", "kf3", "k00", "kf4"),
)


def said(*written: str) -> str:
    kinds = {
        "c": "pckbd_kbd_write_command 0x{}\n",
        "k": "ps2_write_keyboard 0x55d0c8 val {}\n",
        "r": "ps2_kbd_reset 0x55d0c8\n",
    }
    return "".join(
        kinds[one[0]].format(int(one[1:], 16) if one[0] == "k" else one[1:])
        for one in written
    )


class Started(unittest.TestCase):
    def test_the_keyboard_is_there_once_linux_enables_it(self) -> None:
        whole = (*FIRMWARE, *LINUX)
        for length in range(len(whole)):
            with self.subTest(length=length):
                self.assertFalse(keyboard.is_started(said(*whole[:length])))
        self.assertTrue(keyboard.is_started(said(*whole)))
        self.assertTrue(keyboard.is_started(said(*whole, "ked", "k02")))

    def test_a_new_start_in_the_same_qemu_waits_again(self) -> None:
        before = (*FIRMWARE, *LINUX)
        for length in range(1, len(before)):
            with self.subTest(length=length):
                again = said(*before, *before[:length])
                self.assertFalse(keyboard.is_started(again))
        self.assertTrue(keyboard.is_started(said(*before, *before)))


class Waiting(unittest.TestCase):
    def setUp(self) -> None:
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.trace = Path(folder.name, "keyboard")
        self.machine = SimpleNamespace(
            nested=nullcontext, state_dir=Path(folder.name)
        )
        self.slept = 0
        clock = SimpleNamespace(
            monotonic=count(1000).__next__, sleep=self.sleep
        )
        patch = mock.patch.object(keyboard, "time", clock)
        patch.start()
        self.addCleanup(patch.stop)

    def sleep(self, _: float) -> None:
        self.slept += 1
        written = {2: FIRMWARE, 4: (*FIRMWARE, *LINUX)}.get(self.slept)
        if written:
            self.trace.write_text(said(*written), encoding="utf-8")

    def test_it_waits_for_the_trace_and_for_linux(self) -> None:
        keyboard.wait_for_keyboard(self.machine)
        self.assertEqual(self.slept, 4)

    def test_a_keyboard_that_never_starts_is_said(self) -> None:
        self.slept = 4
        try:
            keyboard.wait_for_keyboard(self.machine)
        except AssertionError as refusal:
            told = str(refusal)
        else:
            told = "nothing"
        self.assertEqual(told, "Linux never started the keyboard")


if __name__ == "__main__":
    unittest.main()
