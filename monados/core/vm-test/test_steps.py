# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import time
import unittest
from collections import UserList
from contextlib import nullcontext
from queue import Empty
from types import SimpleNamespace
from unittest import mock

import steps

USB = "[    3.362922] usb usb4: New USB device strings: Mfr=3"
ATA = "[    3.938075] ata5: SATA link down (SStatus 0 SControl 300)"
STATE = {"system-state": ("is-system-running", "running")}


class Lines(UserList[str]):
    def get(self, *, timeout: float) -> str:
        if timeout and self:
            return self.pop(0)
        raise Empty


class Console:
    def __init__(self, before: list[str], *lines: str) -> None:
        self.log = [*before, *lines]
        self.last_lines = Lines(lines)
        self.nested = nullcontext
        self.sent = []
        self.typed = []

    def get_console_log(self) -> str:
        return "\n".join(self.log)

    def send_chars(self, chars: str) -> None:
        self.typed.append(chars)

    def send_console(self, chars: str) -> None:
        self.sent.append(chars)


class OnTheConsole(unittest.TestCase):
    def setUp(self) -> None:
        clock = SimpleNamespace(monotonic=time.monotonic, sleep=lambda _: None)
        moment = dt.timedelta(seconds=0.01)
        for name, value in {
            "ANSWER": moment,
            "ATTEMPT": moment,
            "ATTEMPTS": 2,
            "time": clock,
        }.items():
            patch = mock.patch.object(steps, name, value)
            patch.start()
            self.addCleanup(patch.stop)

    def test_an_answer_is_read_without_the_lines_of_the_kernel(self) -> None:
        for lines, answer in {
            ("<state>running</state>",): "running",
            ("<state></state>",): "",
            (f"<state>run{USB}", "ning</state>"): "running",
            (f"<sta{USB}", ATA, "te>running</state>"): "running",
            (f"<state>degraded{USB}", "", "why <b></state>"): (
                "degraded\nwhy <b>"
            ),
        }.items():
            with self.subTest(lines=lines):
                console = Console(["<state>of before</state>"], *lines)
                read = steps.on_the_console(console)
                self.assertEqual(read("state", "ask"), answer)
                self.assertEqual(
                    console.sent,
                    ["printf '<%s>%s</%s>\\n' state \"$(ask)\" state\n"],
                )

    def test_no_answer_is_said_and_never_the_one_of_before(self) -> None:
        read = steps.on_the_console(Console(["<state>of before</state>"]))
        self.assertEqual(read("state", "ask"), "no answer")

    def test_a_person_logs_in_once_the_host_greets(self) -> None:
        console = Console([], f"<<< Welcome to Ni{USB}", "xOS 26.11 >>>")
        steps.log_in(console, "alice")
        self.assertEqual(console.typed, ["disko\n"])
        self.assertEqual(console.sent, ["alice\n", "disko\n"])

    def test_a_host_that_never_greets_does_not_start(self) -> None:
        console = Console([], "Welcome")
        try:
            steps.log_in(console, "alice")
        except AssertionError as refusal:
            told = str(refusal)
        else:
            told = "nothing"
        self.assertEqual(told, "the host does not start")
        self.assertEqual(console.typed, ["disko\n", "disko\n"])


class Comparing(unittest.TestCase):
    def test_a_state_that_is_right_asks_nothing_more(self) -> None:
        read = mock.Mock(return_value="running")
        self.assertEqual(steps.compare(read, STATE), [])
        read.assert_called_once_with("system-state", "is-system-running")

    def test_a_state_that_is_wrong_says_why(self) -> None:
        read = mock.Mock(side_effect=["degraded", "fast.service\n  no disk"])
        self.assertEqual(
            steps.compare(read, STATE),
            [
                (
                    "system-state is degraded, not running:\n"
                    "fast.service\n  no disk"
                )
            ],
        )
        self.assertEqual(
            read.call_args_list[1:],
            [
                mock.call(
                    "system-state-why",
                    "systemctl status --all --failed --lines=30 --no-pager",
                )
            ],
        )

    def test_another_check_that_is_wrong_asks_nothing_more(self) -> None:
        read = mock.Mock(return_value="2")
        self.assertEqual(
            steps.compare(read, {"failed-units": ("count", "0")}),
            ["failed-units is 2, not 0"],
        )
        read.assert_called_once_with("failed-units", "count")


if __name__ == "__main__":
    unittest.main()
