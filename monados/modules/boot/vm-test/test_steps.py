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
PANICS = "[    2.341487] Kernel panic - not syncing: sysrq triggered crash"
TRACE = "[    2.343334] Kernel Offset: 0x25400000 from 0xffffffff81000000"
LAST = "[    2.343340] Rebooting in 10 seconds.."
MIXED = (
    " Unit process 124 (sleep) remains running after unit stopped.[",
    (
        "    1.556487] Ker[ n   e1.l48 3655]p sanyistce m-d [n1o]:t  Sstyonpcpi"
        "nge:d  sSytsarrqt  etarcihg gaerred rcarya sfhrom"
    ),
    "ther[.",
    "  1.560734]  <TASK>",
    "[    1.561072]  dump[_ s t a c1k._4l8v8l1+807]x 5sd/0x8y0st",
    "emd[1]: S[t a r t 1.561765]  vpanic+0xd8/0x2cd",
)
FIRMWARE = '\x1b[=3hBdsDxe: loading Boot000F "monadOS 0" from HD(1,GPT'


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


class Clock:
    def __init__(self, *said: tuple[float, str]) -> None:
        self.said, self.now = list(said), 0.0
        self.last_lines, self.nested = self, nullcontext

    def monotonic(self) -> float:
        return self.now

    def get(self, *, timeout: float) -> str:
        if not self.said or self.said[0][0] > self.now + timeout:
            self.now += timeout
            raise Empty
        at, line = self.said.pop(0)
        self.now = max(self.now, at)
        return line


def restarts(*said: tuple[float, str]) -> str:
    machine = Clock(*said)
    with mock.patch.object(steps, "time", machine):
        try:
            steps.restarts_by_panic(machine, 90)
        except AssertionError as refusal:
            return str(refusal)
    return "restarted"


class Restarting(unittest.TestCase):
    def test_a_panic_restarts_after_its_seconds_whatever_it_says(self) -> None:
        for said in (
            (PANICS, TRACE),
            (PANICS, TRACE, LAST),
            MIXED,
            *((sentence,) for sentence in steps.PANICS),
        ):
            with self.subTest(said=said):
                lines = ((40, line) for line in said)
                self.assertEqual(restarts(*lines, (53, FIRMWARE)), "restarted")

    def test_a_panic_heard_a_second_late_is_no_early_restart(self) -> None:
        said = (41, PANICS), (50.1, FIRMWARE)
        self.assertEqual(restarts(*said), "restarted")

    def test_another_restart_is_refused(self) -> None:
        for said, refusal in {
            ((40, FIRMWARE),): (
                f"the console never said {' or '.join(steps.PANICS)}"
            ),
            ((40, PANICS), (40, LAST)): "the console never said BdsDxe: ",
            ((40, PANICS), (46, FIRMWARE)): (
                "a panic restarts in 6.0 seconds, not 10"
            ),
        }.items():
            with self.subTest(said=said):
                self.assertEqual(restarts(*said), refusal)


if __name__ == "__main__":
    unittest.main()
