# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import sys
import tempfile
import unittest
from collections import UserList
from contextlib import contextmanager, nullcontext
from dataclasses import replace
from itertools import count
from pathlib import Path
from queue import Empty
from types import SimpleNamespace
from typing import TYPE_CHECKING
from unittest import mock

sys.path.append(str(Path(__file__).resolve().parents[2] / "tests"))

import rest
import steps

if TYPE_CHECKING:
    from collections.abc import Callable, Generator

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


def refused(step: Callable[[], None]) -> str:
    try:
        step()
    except AssertionError as refusal:
        return str(refusal)
    return "nothing"


def started(
    *,
    asks: bool = False,
    desktop: bool = False,
    key: str = "key",
    ports: str = "22",
    starts: str = "",
) -> steps.Host:
    return steps.Host(
        *("run", "vm", "alice", "/persist/fast", ports, starts),
        desktop=desktop,
        key=key,
        ssh="ssh",
        memory=4096,
        asks=asks,
    )


def wait(console: Console) -> None:
    console.typed.append("once the keyboard is there")


class OnTheConsole(unittest.TestCase):
    def setUp(self) -> None:
        clock = SimpleNamespace(
            monotonic=count(1000).__next__, sleep=lambda _: None
        )
        values = {"ATTEMPTS": 2, "time": clock, "wait_for_keyboard": wait}
        for name, value in values.items():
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
        self.assertEqual(
            console.typed, ["once the keyboard is there", "disko\n"]
        )
        self.assertEqual(console.sent, ["alice\n", "disko\n"])

    def test_a_host_that_never_greets_does_not_start(self) -> None:
        console = Console([], "Welcome")
        told = refused(lambda: steps.log_in(console, "alice"))
        self.assertEqual(told, "the host does not start")
        self.assertEqual(
            console.typed, ["once the keyboard is there", "disko\n"] * 2
        )


class OverSsh(unittest.TestCase):
    def setUp(self) -> None:
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        state = Path(folder.name, "monados/vm/vm")
        state.mkdir(parents=True)
        (state / "ssh_host_key.pub").write_text("the key of the host", "utf-8")
        key = Path(folder.name, "key")
        key.write_text("the key of the trial", "utf-8")
        self.log = []
        self.run = mock.Mock(side_effect=self.answer)
        for patch in (
            mock.patch.dict(steps.os.environ, XDG_CACHE_HOME=folder.name),
            mock.patch.object(steps.subprocess, "run", self.run),
        ):
            patch.start()
            self.addCleanup(patch.stop)
        machine = SimpleNamespace(nested=self.nested)
        self.read = steps.over_ssh(machine, "2200", started(key=str(key)))

    def answer(self, command: tuple[str, ...], **_: object) -> SimpleNamespace:
        self.log.append(command[-1])
        if command[-1] == "stand still":
            raise steps.subprocess.TimeoutExpired(command, 1)
        return SimpleNamespace(
            returncode=255 if command[-1] == "die" else 0, stdout=" lando\n"
        )

    @contextmanager
    def nested(self, message: str) -> Generator[None]:
        self.log.append(message)
        try:
            yield
        finally:
            self.log.append(f"{message}, ended")

    def test_each_command_is_named_as_it_begins_and_as_it_ends(self) -> None:
        for command, found in {
            "hostname": "lando",
            "die": steps.SILENT,
            "stand still": steps.SILENT,
        }.items():
            with self.subTest(command=command):
                self.log.clear()
                self.assertEqual(self.read("host-name", command), found)
                self.assertEqual(
                    self.log,
                    [
                        "reading host-name over SSH",
                        command,
                        "reading host-name over SSH, ended",
                    ],
                )

    def seconds_of(self, option: str) -> int:
        self.read("host-name", "hostname")
        command = " ".join(self.run.call_args.args[0])
        [seconds] = re.findall(rf"-o {option}=([1-9]\d*) ", command)
        return int(seconds)

    def test_a_machine_that_dies_ends_a_read_before_its_limit(self) -> None:
        silence = self.seconds_of("ServerAliveInterval")
        self.assertLess(silence * 4, steps.ANSWER.seconds / 2)

    def test_nobody_is_left_in_when_the_memory_at_rest_is_read(self) -> None:
        idle = self.seconds_of("ControlPersist")
        self.assertLess(idle, rest.SETTLES / 10)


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


class Starting(unittest.TestCase):
    def setUp(self) -> None:
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.etc = Path(folder.name)
        for manager, names in steps.SHIPPED.items():
            for name in names:
                self.start(f"{manager}/sockets.target.wants/{name}")
        self.start("system/multi-user.target.wants/sshd.service")
        self.start("system/multi-user.target.wants/remote-fs.target")
        self.start("system/sshd.service.d/overrides.conf")
        self.start("system/by-hand.socket")

    def start(self, unit: str) -> None:
        path = self.etc / "systemd" / unit
        path.parent.mkdir(parents=True, exist_ok=True)
        path.touch()

    def told(self) -> str:
        try:
            steps.name_what_starts(
                str(self.etc), {"system": ["sshd.service"], "user": []}
            )
        except AssertionError as refusal:
            return str(refusal)
        return "nothing"

    def test_what_systemd_ships_and_the_host_declares_says_nothing(
        self,
    ) -> None:
        self.assertEqual(self.told(), "nothing")

    def test_what_starts_or_goes_with_no_list_that_says_so_is_named(
        self,
    ) -> None:
        self.start("user/timers.target.wants/extra.timer")
        self.start("system/paths.target.requires/extra.path")
        gone = "sockets.target.wants/systemd-importd.socket"
        (self.etc / "systemd/system" / gone).unlink()
        self.assertEqual(
            self.told(),
            (
                "no list says so: extra.path of the system starts,"
                " extra.timer of the user starts,"
                " systemd-importd.socket of the system is gone"
            ),
        )


class Greeting(unittest.TestCase):
    def test_a_clock_that_waits_for_its_servers_is_no_fault(self) -> None:
        module = Path(__file__).parents[2]
        greeting = (module / "modules/health/greeting.nix").read_text("utf-8")
        [words] = re.findall(r'no\) tell "(clock: [^"]*)"', greeting)
        command, healthy = steps.HEALTH["greeting"]
        [(taken, said)] = re.findall(r"sed 's/([^/]*)/([^/]*)/'", command)
        self.assertRegex(words, taken)
        self.assertEqual(healthy, said)


class Locked(unittest.TestCase):
    def setUp(self) -> None:
        self.now = 1000.0
        clock = SimpleNamespace(monotonic=lambda: self.now, sleep=self.sleep)
        for name, value in {"time": clock, "wait_for_keyboard": wait}.items():
            patch = mock.patch.object(steps, name, value)
            patch.start()
            self.addCleanup(patch.stop)

    def sleep(self, seconds: float) -> None:
        self.now += seconds

    def test_ssh_is_silent_for_three_minutes_of_wrong_passphrases(self) -> None:
        console = Console([])
        heard = [True, True, *[False] * 37]
        with mock.patch.object(steps, "answers", side_effect=heard) as answers:
            steps.stay_locked(console, "22")
        self.assertEqual(
            console.typed, ["once the keyboard is there", "wrong\n"] * 36
        )
        self.assertEqual(answers.call_count, len(heard))

    def test_ssh_that_answers_before_the_disk_is_open_ends_the_test(
        self,
    ) -> None:
        heard = [False] * 36 + [True]
        with mock.patch.object(steps, "answers", side_effect=heard):
            told = refused(lambda: steps.stay_locked(Console([]), "22"))
        self.assertEqual(told, "SSH answers before the disk is open")


PROTECTED = (
    "firewall",
    "registry-of-machines",
    "sudo-without-password",
    "write-in-etc",
)
RUNNING = ("system-state", "failed-units")
OF_THE_HOST = (
    "host-name",
    "owner-of-the-home",
    "memory-within-the-stated",
    "open-ports",
)
OF_A_SERVER = (
    "services",
    "colours-of-the-terminal-of-a-workstation",
    "left-out",
    "greeting",
)
ALWAYS = {
    "workstation": (*PROTECTED, *RUNNING, *OF_THE_HOST),
    "server": (
        *PROTECTED,
        *RUNNING,
        *OF_THE_HOST,
        *OF_A_SERVER,
        "disks",
        "scrub-of-the-disks",
        "memory-of-who-enters",
        "start-partitions-not-mounted",
    ),
    "cloud": (*PROTECTED, *RUNNING, *OF_THE_HOST, *OF_A_SERVER),
}
ONCE = {
    "workstation": (
        "desktop-left-out",
        "fonts-not-of-the-person",
        "default-fonts",
        "keyboard-layout",
        "login-on-the-screen",
        "hyprland",
        "terminal",
        "portal",
        "sound-server",
        "sound-card",
        "failed-units-of-the-person",
        "with the desktop, open-ports",
        "abm-level-of-amdgpu",
    ),
    "server": (),
    "cloud": (),
}
REBOOTED = {
    "workstation": ("files-lost", "files-kept", "machine-id"),
    "server": ("files-lost", "files-kept", "machine-id", "spare", "flushed"),
    "cloud": (
        "files-lost",
        "files-kept",
        "machine-id",
        "spare",
        "flushed",
        "wrong-passphrases-for-90-seconds",
    ),
}


HOSTS = {
    "workstation": started(desktop=True, key="", ports="", asks=True),
    "server": started(starts="/boot/esp-0"),
    "cloud": started(asks=True),
}
KNOWN = {
    (name, check[0]): check[1]
    for table in vars(steps).values()
    if isinstance(table, dict)
    for name, check in table.items()
    if isinstance(check, tuple)
}
MADE_BY_MAIN = {
    "files-kept": "1",
    "files-lost": "0",
    "files-written": "0",
    "flushed": "1",
    "host-name": "vm",
    "machine-id": "0123456789abcdef",
    "memory-within-the-stated": "1",
    "owner-of-the-home": "alice 700",
    "reboot": "",
    "spare": "spare",
    "start-partitions-not-mounted": "",
}


def right(host: steps.Host) -> steps.Read:
    made = MADE_BY_MAIN | {"open-ports": f"open {host.ports}".strip()}
    return lambda name, command: (
        KNOWN[name, command] if (name, command) in KNOWN else made[name]
    )


def told_by(
    host: steps.Host, read: steps.Read, get_in: mock.Mock | None = None
) -> str:
    with mock.patch.multiple(
        steps,
        cut_a_server=mock.Mock(return_value=[]),
        enter=mock.Mock(return_value=(read, get_in or mock.Mock())),
        time=mock.DEFAULT,
    ):
        return refused(lambda: steps.main(mock.Mock(), host))


class Checking(unittest.TestCase):
    def test_each_check_of_a_host_ends_the_test_before_and_after_a_reboot(
        self,
    ) -> None:
        for name, host in HOSTS.items():
            with self.subTest(name):
                answers = count()
                told = told_by(host, lambda *_, new=answers: f"{next(new)}?")
                wrong = [each.split(" is ")[0] for each in told.split("; ")]
                named = [
                    *ALWAYS[name],
                    *ONCE[name],
                    "files-written",
                    *(
                        f"after a reboot, {check}"
                        for check in (*ALWAYS[name], *REBOOTED[name])
                    ),
                ]
                self.assertEqual(
                    [each for each in named if each not in wrong], []
                )

    def test_a_host_that_is_right_passes_once_entered_twice(self) -> None:
        for name, host in HOSTS.items():
            get_in = mock.Mock()
            with self.subTest(name):
                self.assertEqual(told_by(host, right(host), get_in), "nothing")
                self.assertEqual(get_in.call_count, 2)

    def test_the_least_machine_rests_before_anyone_works_on_it(self) -> None:
        host = replace(HOSTS["cloud"], memory=2048)
        answer, asked = right(host), []

        def read(name: str, command: str) -> str:
            asked.append(name)
            return answer(name, command)

        with mock.patch.object(
            steps, "rests", side_effect=lambda *_: asked.append("rest") or ["!"]
        ) as rested:
            self.assertEqual(told_by(host, read), "!")
        rested.assert_called_once_with(read, mock.ANY, steps.ROOT)
        self.assertEqual(asked[0], "rest")

    def test_only_the_least_machine_is_left_to_rest(self) -> None:
        with mock.patch.object(steps, "rests") as rested:
            told = told_by(HOSTS["server"], right(HOSTS["server"]))
        rested.assert_not_called()
        self.assertEqual(told, "nothing")

    def test_a_host_that_is_another_after_a_reboot_ends_the_test(self) -> None:
        identities = iter(["of before", "of after"])
        answer = right(HOSTS["server"])

        def read(name: str, command: str) -> str:
            if name == "machine-id":
                return next(identities)
            return answer(name, command)

        self.assertEqual(
            told_by(HOSTS["server"], read),
            "after a reboot, machine-id is of after, not of before",
        )


class Cutting(unittest.TestCase):
    host = SimpleNamespace(asks=True, key="key", kept="/persist/fast")

    def test_a_disk_is_kept_locked_once(self) -> None:
        with mock.patch.multiple(
            steps,
            answers=mock.Mock(return_value=True),
            forward_ssh=mock.DEFAULT,
            over_ssh=mock.DEFAULT,
            stay_locked=mock.DEFAULT,
            wait_for_a_start=mock.Mock(side_effect=["a", "b", "c"]),
        ) as patched:
            _, get_in = steps.enter(mock.Mock(), self.host)
            for _ in range(3):
                get_in()
        patched["stay_locked"].assert_called_once()

    def test_an_ssh_that_the_probe_does_not_hear_ends_the_test(self) -> None:
        with mock.patch.multiple(
            steps,
            answers=mock.Mock(return_value=False),
            forward_ssh=mock.DEFAULT,
            over_ssh=mock.DEFAULT,
            wait_for_a_start=mock.Mock(return_value="a"),
        ):
            _, get_in = steps.enter(mock.Mock(), self.host)
            told = refused(get_in)
        self.assertEqual(told, "SSH is open, but the probe does not hear it")

    def test_a_server_that_reads_nothing_is_wrong_in_each_check(self) -> None:
        read = mock.Mock(return_value=steps.SILENT)
        wrong = steps.cut_an_update(read, mock.Mock(), self.host)
        self.assertEqual(
            [difference.split(" is ")[0] for difference in wrong],
            [
                "files-written",
                "nothing-written-for-five-minutes",
                "after a power cut, files-lost",
                "after a power cut, built-again",
                "after a power cut, counted-and-not-there",
                "after a power cut, cleanup",
                "after a power cut, rooted-by-hand",
                "after a power cut, paths-of-the-versions",
                "after a power cut, system-state",
                "after a power cut, failed-units",
            ],
        )

    def test_a_server_that_loses_its_data_is_read(self) -> None:
        read = mock.Mock(return_value=steps.SILENT)
        self.assertEqual(
            [
                difference.split(" is ")[0]
                for difference in steps.lose_the_data(read, self.host)
            ],
            [
                "with no data disk, cleanup",
                "with no data disk, weekly-cleanup",
                "with no data disk, nix-answers",
                "with no data disk, rooted-by-hand",
                "with no data disk, cleanup-once-it-is-back",
                "with no data disk, weekly-cleanup-once-it-is-back",
                "with no data disk, rooted-once-it-is-back",
                "with no data disk, cleanup-in-the-same-start",
            ],
        )

    def test_a_server_with_a_broken_version_is_read(self) -> None:
        read = mock.Mock(return_value=steps.SILENT)
        self.assertEqual(
            [
                difference.split(" is ")[0]
                for difference in steps.break_a_version(read)
            ],
            [
                f"with {what} not whole, {check}"
                for what in (
                    "the version that runs",
                    "the version that started",
                    "a version of the menu",
                    "a path of a version",
                    "the database",
                )
                for check in (
                    "cleanup",
                    "weekly-cleanup",
                    "spare",
                    "the-next-update",
                )
            ],
        )

    def test_a_server_mended_by_what_it_says_is_read(self) -> None:
        read = mock.Mock(return_value=steps.SILENT)
        self.assertEqual(
            [
                difference.split(" is ")[0]
                for difference in steps.mend_a_version(read)
            ],
            [
                "rooted",
                "with-no-part",
                "names-the-part",
                "repaired",
                "with-the-part-back",
                "with-no-whole",
                "names-the-whole",
                "with-the-whole-back",
                "with-a-root-of-nothing",
                "with-an-older-version-lost",
                "names-the-older",
                "wider-than-a-terminal",
                "with-the-older-given-up",
                "weekly-cleanup",
                "with-no-database",
                "names-the-database",
                "with-the-database-back",
            ],
        )

    def test_systemd_refuses_no_start_for_the_ones_before_it(self) -> None:
        for starts in (steps.break_a_version, steps.mend_a_version):
            read = mock.Mock(return_value=steps.SILENT)
            starts(read)
            again = [
                call.args[1].partition("systemctl start nix-leftovers")
                for call in read.call_args_list
                if "systemctl start nix-leftovers" in call.args[1]
            ]
            self.assertGreater(len(again), 1)
            for before, _, _ in again:
                with self.subTest(starts=starts.__name__, before=before):
                    self.assertIn(
                        "systemctl reset-failed nix-leftovers", before
                    )

    def test_what_a_server_says_to_mend_is_read_with_no_line_of_systemd(
        self,
    ) -> None:
        read = mock.Mock(return_value=steps.SILENT)
        steps.mend_a_version(read)
        told = [
            call.args[1]
            for call in read.call_args_list
            if "journalctl" in call.args[1]
        ]
        self.assertGreater(len(told), 1)
        for command in told:
            with self.subTest(command=command):
                self.assertIn("_SYSTEMD_UNIT=nix-leftovers.service", command)

    def test_a_host_with_no_way_in_is_not_cut(self) -> None:
        read = mock.Mock()
        host = SimpleNamespace(key="")
        self.assertEqual(steps.cut_a_server(read, mock.Mock(), host), [])
        read.assert_not_called()

    def test_each_step_of_a_cut_tells_what_it_broke(self) -> None:
        with mock.patch.multiple(
            steps,
            cut_an_update=mock.Mock(return_value=["a path"]),
            break_a_version=mock.Mock(return_value=["a version"]),
            lose_the_data=mock.Mock(return_value=["a root"]),
            mend_a_version=mock.Mock(return_value=["a repair"]),
        ):
            told = steps.cut_a_server(mock.Mock(), mock.Mock(), self.host)
        self.assertEqual(told, ["a path", "a root", "a version", "a repair"])

    def test_what_the_cut_broke_ends_the_test(self) -> None:
        with mock.patch.multiple(
            steps,
            compare=mock.Mock(return_value=[]),
            cut_a_server=mock.Mock(return_value=["a path is gone"]),
            enter=mock.Mock(return_value=(mock.Mock(), mock.Mock())),
        ):
            told = refused(lambda: steps.main(mock.Mock(), started(asks=True)))
        self.assertEqual(told, "a path is gone")


if __name__ == "__main__":
    unittest.main()
