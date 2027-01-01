# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import sys
import unittest
from collections import UserList
from contextlib import nullcontext
from itertools import count
from pathlib import Path
from queue import Empty
from types import SimpleNamespace
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[3] / "tests"))

import steps

USB = "[    3.362922] usb usb4: New USB device strings: Mfr=3"
ATA = "[    3.938075] ata5: SATA link down (SStatus 0 SControl 300)"
FINISHED = "Startup finished"


class Lines(UserList[str]):
    def get(self, *, timeout: float) -> str:
        if timeout and self:
            return self.pop(0)
        raise Empty


def hears(sentence: str, lines: Lines) -> str:
    console = SimpleNamespace(last_lines=lines, nested=nullcontext)
    try:
        steps.hear(console, sentence, 10)
    except AssertionError as refusal:
        return str(refusal)
    return "heard"


class Hearing(unittest.TestCase):
    def setUp(self) -> None:
        clock = SimpleNamespace(monotonic=count(1000).__next__)
        patch = mock.patch.object(steps, "time", clock)
        patch.start()
        self.addCleanup(patch.stop)

    def test_a_sentence_is_heard_whole_or_cut_by_the_kernel(self) -> None:
        for lines in (
            ("[    3.373120] systemd[1]: Startup finished in 1.7s.",),
            (f"[    3.373120] systemd[1]: Startup finis{USB}", "hed in 1.7s."),
            (f"Startup {USB}", ATA, "finished in 1.7s."),
            (f"S{USB}", f"tartup{ATA}", " finished"),
            ("x" * 5000, "Startup finished"),
        ):
            with self.subTest(lines=lines):
                self.assertEqual(hears(FINISHED, Lines(lines)), "heard")

    def test_only_whole_lines_of_the_kernel_may_cut_it(self) -> None:
        for lines in (
            (),
            ("Startup finis", "hed"),
            ("Startup finis usb usb4", "hed"),
            (f"Startup finis{USB}", "usb4", "hed"),
            (f"Startup finis{USB} hed",),
        ):
            with self.subTest(lines=lines):
                self.assertEqual(
                    hears(FINISHED, Lines(lines)),
                    "the console never said Startup finished",
                )

    def test_a_sentence_is_no_pattern(self) -> None:
        self.assertEqual(
            hears("in 2m0s. [b]", Lines(["in 2m0s: b"])),
            "the console never said in 2m0s. [b]",
        )
        self.assertEqual(
            hears("in 2m0s. [b]", Lines(["in 2m0s. [b]"])), "heard"
        )

    def test_what_follows_is_left_for_the_next_wait(self) -> None:
        lines = Lines(["GNU GRUB  version 2.14", "GNU GRUB  version 2.14"])
        self.assertEqual(hears("GNU GRUB", lines), "heard")
        self.assertEqual(lines, ["GNU GRUB  version 2.14"])


if __name__ == "__main__":
    unittest.main()
