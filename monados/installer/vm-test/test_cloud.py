# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import sys
import unittest
from contextlib import nullcontext
from itertools import count
from pathlib import Path
from queue import Empty
from types import SimpleNamespace
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[2] / "tests"))

import cloud

IDENTITY = f"SHA256:{'a' * 43}"
SCREENS = (
    (
        "Done. web is installed, and restarts now.",
        f"  identity of web: {IDENTITY}",
        "installer ended: 0",
    ),
    (
        f"ED25519 key fingerprint is: {IDENTITY}",
        "This key is not known by any other names.",
    ),
    ("Last login: today",),
    ("entered: alice",),
)


class Console:
    nested = nullcontext

    def __init__(self, screens: tuple[tuple[str, ...], ...]) -> None:
        self.last_lines = self
        self.lines: list[str] = []
        self.log: list[str] = []
        self.screens = list(screens)
        self.typed = 0
        self.succeed = self.fail = mock.Mock()

    def send_console(self, _: str) -> None:
        self.typed += 1

    def get(self, timeout: float) -> str:
        if timeout and not self.lines and self.typed:
            self.typed -= 1
            self.lines += self.screens[0]
            self.log += self.screens.pop(0)
        return self.get_nowait()

    def get_nowait(self) -> str:
        if not self.lines:
            raise Empty
        return self.lines.pop(0)

    def get_console_log(self) -> str:
        return "\n".join(self.log)


class Entering(unittest.TestCase):
    def test_the_end_of_the_installation_is_not_the_one_of_the_entry(
        self,
    ) -> None:
        clock = SimpleNamespace(
            monotonic=count(1000).__next__, sleep=lambda _: None
        )
        pc = Console(SCREENS)
        with (
            mock.patch("steps.time", clock),
            mock.patch.multiple(
                cloud, wait_for_the_first=mock.Mock(), answer_all=mock.Mock()
            ),
        ):
            cloud.install(mock.Mock(), pc, "192.0.2.1", "install")
            cloud.enter(pc, "enter")
        self.assertEqual(pc.screens, [])


def refusal(said: str) -> str:
    pc = mock.Mock()
    pc.execute.return_value = (1, said)
    steps = ["test", "switch", "enter", "sudo systemctl reboot"]
    with mock.patch("cloud.written", return_value=steps):
        try:
            cloud.update(mock.Mock(), pc, "192.0.2.2", "README.md", "")
        except AssertionError as failure:
            return str(failure)
    return ""


class Updating(unittest.TestCase):
    def test_a_package_that_the_server_lacks_is_named(self) -> None:
        recipe = f"Cannot build '/nix/store/{'a' * 32}-%s.drv'. "
        names = ("acl-2.4.0.tar.gz", "acl-2.4.0", "system-path")
        said = refusal("".join(recipe % it for it in (*names, names[1])))
        self.assertIn(f"{', needed by '.join(names)}. Add it to tools", said)

    def test_another_failure_stays_as_it_is(self) -> None:
        self.assertEqual(refusal("denied"), "denied")


def told_of(seconds: float) -> str:
    try:
        cloud.check_length(mock.Mock(), seconds)
    except AssertionError as failure:
        return str(failure)
    return ""


class Lasting(unittest.TestCase):
    def test_an_installation_takes_thirty_minutes_at_most(self) -> None:
        self.assertEqual(told_of(1800), "")
        self.assertIn("takes 1801 s, over 0:30:00", told_of(1801))


class Unlocking(unittest.TestCase):
    def test_an_older_version_is_picked_before_it_starts(self) -> None:
        installed, pc = mock.Mock(), mock.Mock()
        pc.execute.return_value = (0, "")
        with (
            mock.patch("cloud.hear"),
            mock.patch("cloud.time", SimpleNamespace(sleep=lambda _: None)),
        ):
            cloud.unlock(installed, pc, "192.0.2.2", "letters", "down")
        self.assertEqual(
            installed.mock_calls,
            [
                mock.call.send_key("down"),
                mock.call.send_key("ret"),
                mock.call.send_chars("letters\n"),
            ],
        )


if __name__ == "__main__":
    unittest.main()
