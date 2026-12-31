# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import unittest
from collections import UserList
from contextlib import nullcontext
from itertools import count
from queue import Empty
from types import SimpleNamespace
from unittest import mock

import steps

KERNEL = "[    5.210000] usb 1-1: Manufacturer: QEMU"
SENTENCES = (
    "Finished Cryptography Setup for system",
    "Starting password query on /dev/ttyS0",
    "monad-disks: waiting up to 90 seconds for",
    "monadOS does not find its disk: /dev/disk/by-id/virtio-main",
)


class Lines(UserList[str]):
    def get(self, *, timeout: float) -> str:
        if timeout and self:
            return self.pop(0)
        raise Empty


def hears(sentence: str, lines: Lines) -> str:
    console = SimpleNamespace(last_lines=lines, nested=nullcontext)
    try:
        steps.hear(console, sentence)
    except AssertionError as refusal:
        return str(refusal)
    return "heard"


class Hearing(unittest.TestCase):
    def setUp(self) -> None:
        clock = SimpleNamespace(monotonic=count(1000).__next__)
        patch = mock.patch.object(steps, "time", clock)
        patch.start()
        self.addCleanup(patch.stop)

    def test_a_sentence_is_heard_wherever_the_kernel_cuts_it(self) -> None:
        for sentence in SENTENCES:
            for edge in range(1, len(sentence) - 1):
                with self.subTest(sentence=sentence, edge=edge):
                    lines = Lines(
                        (f"{sentence[:edge]}{KERNEL}", sentence[edge:], "next")
                    )
                    self.assertEqual(hears(sentence, lines), "heard")
                    self.assertEqual(lines, ["next"])

    def test_a_sentence_that_is_not_said_is_named(self) -> None:
        for lines in ((), ("in 2m0s: b",), ("in 2m0s", "x", ". [b]")):
            with self.subTest(lines=lines):
                self.assertEqual(
                    hears("in 2m0s. [b]", Lines(lines)),
                    "the console never said in 2m0s. [b]",
                )


if __name__ == "__main__":
    unittest.main()
