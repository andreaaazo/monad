# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import ast
import datetime as dt
import importlib
import inspect
import json
import os
import pty
import queue
import re
import select
import subprocess  # ruff: ignore[S404]  # The program of the questions.
import sys
import time
from contextlib import nullcontext, suppress
from pathlib import Path
from types import SimpleNamespace
from typing import TYPE_CHECKING
from unittest import mock

import least
import server
import steps

if TYPE_CHECKING:
    from collections.abc import Callable
    from types import ModuleType

BEGAN = "installer began: 0"
KERNEL = "[   11.605633] iTCO_wdt: Found a ICH9 TCO device (Version=2)\n"
PATIENCE = dt.timedelta(seconds=20)
QUESTIONS = ("Answer:", "Press Enter", "Type erase")
QUESTION = r"role\.disk"
OTHER = "reference"
REAL = "alice"
TAKEN = ("audio", "bluetooth", "desktop", r"keyboard\.layout", "wifi")
WAITS = ("answer", "follow", "hear")

WRITTEN = {
    "git": {"author": "Alice Rossi", "email": "alice@example.org"},
    "keyboards": {},
    "role": {
        "workstation": {
            "audio": "fast",
            "battery": False,
            "bluetooth": "fast",
            "desktop": "hyprland",
            "disks": {
                "bulk": {
                    "device": "/dev/disk/by-id/ata-QEMU_HARDDISK_QM00001",
                    "holds": ["data"],
                    "type": "hdd",
                },
                "main": {
                    "device": "/dev/disk/by-id/nvme-QEMU_NVMe_Ctrl_main",
                    "holds": ["ai", "vms"],
                    "type": "nvme",
                },
            },
            "hibernation": True,
            "keyboard": {"layout": "ch"},
            "wifi": "saving",
        }
    },
    "sshKeys": {},
    "timeZone": "Europe/Zurich",
    "user": "tester",
}

SYSTEMCTL = """systemctl() {
  case $* in
    "is-system-running --wait") echo "$STATE"; [ "$STATE" = running ] ;;
    "--failed --no-legend --plain")
      printf '%s loaded failed failed\n' fast.service b.mount ;;
    "status --lines=30 --no-pager "*) shift 3; echo "why $* failed"; return 3 ;;
  esac
}"""

FAST, NEAR, WIDE = ("QEMU NVMe Ctrl", "QEMU USB", "QEMU HARDDISK")

SERVED = {
    "role": {
        "server": {
            "disks": {
                "disks": [
                    {
                        "device": "/dev/disk/by-id/ata-QEMU_HARDDISK_QM00001",
                        "set": "large",
                        "type": "hdd",
                    },
                    {
                        "device": "/dev/disk/by-id/nvme-QEMU_NVMe_Ctrl_main",
                        "set": "fast",
                        "type": "nvme",
                    },
                    {
                        "device": "/dev/disk/by-id/usb-QEMU_HARDDISK_1-0:0",
                        "set": "large",
                        "type": "ssd",
                    },
                ],
                "fastStack": "md",
                "partner": {
                    "device": "/dev/disk/by-id/ata-QEMU_HARDDISK_QM00001",
                    "size": 884172,
                },
                "systemSize": 65536,
            },
        }
    },
    "timeZone": "Europe/Zurich",
    "user": "alice",
}

LISTS = """role.disk
  1) fast
Number: 7
type one of the numbers

role.disk
Another fast disk.

  1) Slow, 64 GiB, fast
     holds now: ext4 "fast"
  2) fast-low
  3) fast, 64 GiB, nvme-one
     holds now: nothing recognized
  4) twice
  5) twice
  6) v1x5
  7) v1.5"""


class Console:
    def __init__(self, command: list[str]) -> None:
        self.asked = False
        self.last_lines = self
        self.log: list[str] = []
        self.nested = nullcontext
        self.read = 0
        self.rest = b""
        self.terminal, child = pty.openpty()
        self.program = subprocess.Popen(  # ruff: ignore[S603]  # Nix gives it.
            command, stdin=child, stdout=child, stderr=child
        )
        os.close(child)

    def fill(self, seconds: float) -> None:
        while select.select([self.terminal], [], [], seconds)[0]:
            with suppress(OSError):
                self.rest += os.read(self.terminal, 4096)
            *lines, self.rest = self.rest.split(b"\n")
            self.log += [line.decode().rstrip() for line in lines]
            if not lines:
                return

    def get_console_log(self) -> str:
        self.fill(0)
        return "\n".join(self.log)

    def get(self, timeout: float) -> str:
        end = time.monotonic() + PATIENCE.total_seconds()
        while time.monotonic() < end:
            self.fill(timeout / 100)
            if self.read < len(self.log):
                self.asked = True
                self.read += 1
                return self.log[self.read - 1]
        message = f"no more comes; the last lines: {self.log[-9:]}"
        raise AssertionError(message)

    def get_nowait(self) -> str:
        self.fill(0)
        if self.read == len(self.log):
            raise queue.Empty
        self.read += 1
        return self.log[self.read - 1]

    def send_console(self, chars: str) -> None:
        expect(self.asked, wanted=True)
        self.asked = False
        os.write(self.terminal, chars.encode())


def expect(found: object, wanted: object) -> None:
    if found != wanted:
        message = f"found {found}, not {wanted}"
        raise AssertionError(message)


def answer(command: list[str], answers: steps.Answers) -> tuple[dict, str]:
    console = Console(command)
    try:
        steps.interview(console, answers)
        steps.hear(console, "answers: ", PATIENCE)
    finally:
        console.program.kill()
    written = json.loads(
        console.log[console.read - 1].partition("answers: ")[2]
    )
    del written["stateVersion"]
    return written, console.get_console_log()


def prepare_workstation(command: list[str]) -> None:
    role, *others = steps.ANSWERS
    listed = (role, (steps.USER_TITLE, ("someone new",)), *others)
    for more, answers in (([], steps.ANSWERS), ([REAL], listed)):
        written, log = answer([*command, *more], answers)
        expect(written, WRITTEN)
        expect(log.count("there is nothing with this name"), wanted=2)


def take_another_machine(command: list[str]) -> None:
    taken = [rf"{steps.ROLE}\.{name}" for name in TAKEN] + ["timeZone"]
    role, _, *others = steps.ANSWERS
    left = [asked for asked in others if asked[0] not in taken]
    answers = (
        role,
        (steps.USER_TITLE, (OTHER,)),
        (rf"other machines of {OTHER}", ("audio fast",)),
        *left,
    )
    expect(len(answers), len(steps.ANSWERS) - 5)
    written, _ = answer([*command, OTHER], answers)
    workstation = WRITTEN["role"]["workstation"] | {
        "keyboard": {"layout": "us"},
        "wifi": "fast",
    }
    expect(
        written,
        WRITTEN
        | {
            "role": {"workstation": workstation},
            "timeZone": "UTC",
            "user": OTHER,
        },
    )


def prepare_server(command: list[str]) -> None:
    disks = (FAST, NEAR, WIDE)
    kinds = ("Is this disk a hard disk or an SSD", ("SSD",))
    ways = "These disks can work in two ways"
    answers = steps.serve(
        disks,
        kinds,
        (ways, ("Fast",)),
        (steps.AGREED, "n"),
        (rf"{steps.SERVER}\.disks", disks),
        kinds,
        (ways, ("More room",)),
    )
    written, _ = answer(command, answers)
    del written["role"]["server"]["disks"]["stick"]
    expect(written, SERVED)


def choose() -> None:
    late = iter([LISTS.rpartition("  1) Slow")[0], LISTS])
    arriving = SimpleNamespace(get_console_log=lambda: next(late))
    expect(steps.choose(arriving, QUESTION, ("Slow",)), "1")

    shown = SimpleNamespace(get_console_log=lambda: LISTS)
    expect(steps.choose(shown, QUESTION, ("fast", "Slow")), "3 1")
    expect(steps.choose(shown, QUESTION, ("v1.5",)), "7")

    cut = LISTS.replace("nvme-one", f"nvme{KERNEL}-one")
    shown = SimpleNamespace(get_console_log=lambda: cut)
    expect(steps.choose(shown, QUESTION, ("fast, 64 GiB, nvme-one",)), "3")


def find_title() -> None:
    offered = "  1) alice"
    before = f"the user is public\n{offered}\n"
    described = "Person who uses the machine, by"
    log = f"{before}user\n{KERNEL}{described}\n{offered}"
    expect(steps.choose(prints(log), steps.USER_TITLE, ("alice",)), "1")
    console = prints(log)
    steps.hear(console, steps.USER_TITLE, PATIENCE)
    expect(list(console.last_lines.queue), [offered])


def refuse(name: str) -> None:
    console = SimpleNamespace(get_console_log=lambda: LISTS)
    try:
        steps.choose(console, QUESTION, (name,))
    except AssertionError as refusal:
        told = str(refusal)
    else:
        told = "nothing"
    offered = LISTS.rpartition("role.disk")[2]
    expect(told, f"{QUESTION}: not each of ('{name}',) once in:{offered}")


def prints(log: str) -> SimpleNamespace:
    lines = queue.Queue()
    for line in log.split("\n"):
        lines.put(line)
    return SimpleNamespace(
        get_console_log=lambda: log, last_lines=lines, nested=nullcontext
    )


def tell(step: Callable[..., None], *given: object) -> str:
    try:
        step(*given)
    except AssertionError as refusal:
        return str(refusal)
    return "went on"


def follow(log: str) -> str:
    return tell(steps.follow, prints(log), "Done", PATIENCE)


def stop(log: str) -> str:
    return tell(steps.stops, prints(log), "It failed")


def hear() -> None:
    console = prints(f"was {KERNEL} cut short\nIt {KERNEL}ended\nIt ended")
    steps.hear(console, "was  cut short", PATIENCE)
    steps.hear(console, "It ended", PATIENCE)
    expect(console.last_lines.get(timeout=1), "It ended")
    try:
        steps.hear(console, "never", dt.timedelta())
    except AssertionError as refusal:
        told = str(refusal)
    else:
        told = "nothing"
    expect(told, "the console never said never")


def read_value() -> None:
    typed = 'echo "key=[$(cat key)]"'
    cut = f"{typed}\nkey=[root {KERNEL}400]"
    for value, wanted in {
        "root [0-9]+": "went on",
        "root 40": "key is 'root 400', not 'root 40'",
    }.items():
        console = prints(cut)
        expect(tell(steps.read_value, console, "key", value), wanted)
    empty = prints(f"{typed}\nkey=[]")
    expect(
        tell(steps.read_value, empty, "key", "root"), "key is '', not 'root'"
    )
    mute = tell(steps.read_value, prints(typed), "key", "root", dt.timedelta())
    expect(mute.startswith("the console never said key="), wanted=True)


def hear_a_screen_of_the_bios() -> None:
    title = "GNU GRUB  version 2.14"
    for edge in range(1, len(title)):
        moves = f"\x1b[02;{29 + edge}H\x1b[02;{30 + edge}H"
        console = prints(f"{title[:edge]}{moves}{title[edge:]}\nBooting")
        steps.hear(console, re.escape(title), PATIENCE)
        expect(console.last_lines.get(timeout=1), "Booting")


def reply() -> None:
    console = prints("Go on?\nDone, as the screen before says\nDone")
    console.send_console = console.last_lines.put
    clock = SimpleNamespace(
        monotonic=time.monotonic,
        sleep=lambda _: console.last_lines.put("Done, a moment later"),
    )
    with mock.patch.object(steps, "time", clock):
        steps.answer(console, "Go on", "yes", PATIENCE)
    expect(list(console.last_lines.queue), ["yes\n"])

    ended = f"It failed\ninstaller {KERNEL}en\x1b[02;36Hded: 1"
    try:
        steps.reply(prints(ended), "yes")
    except AssertionError as refusal:
        told = str(refusal)
    else:
        told = "nothing"
    after = "It failed\ninstaller ended: 1"
    expect(told, f"no 'yes' typed: the installer ended, after\n{after}")


def greet() -> None:
    late = (
        "disks: whole, but a read or the try of the key stick is late: run it"
    )
    for said, wanted in {
        "disks: whole\r\n[alice@pair:~]$ exit\r\n": ["disks: whole"],
        "exit\r\ndisks: whole\r\n[alice@pair:~]$ ": ["disks: whole"],
        f"exit\r\n{late}\r\n": ["disks: whole"],
        "exit\r\nfast: not whole\r\n": [],
        "exit\r\nlogout\r\n": [],
    }.items():
        steps.greets(said, *wanted)
        try:
            steps.greets(said, "disks: not known")
        except AssertionError as refusal:
            told = str(refusal)
        else:
            told = "nothing"
        expect(repr(said) in told, wanted=True)


def unlock() -> None:
    console = prints("login\nWelcome to NixOS")
    typed: list[str] = []
    console.send_chars = typed.append

    def wait(_: SimpleNamespace) -> None:
        typed.append("once it is there")

    with mock.patch.object(steps, "wait_for_keyboard", wait):
        steps.unlock(console)
    expect(typed, ["once it is there", f"{steps.OPENS_THE_DISK}\n"])


def fail(shell: str) -> None:
    for state, told in {
        "running": "running\n",
        "degraded": "degraded\nwhy fast.service b.mount failed\n",
    }.items():
        asked = subprocess.run(  # ruff: ignore[S603]  # The test writes it.
            [shell, "-c", f"{SYSTEMCTL}\n{steps.CHECKS['state']}"],
            check=True,
            env=os.environ | {"STATE": state},
            stdout=subprocess.PIPE,
            text=True,
        )
        expect(asked.stdout, told)


def end() -> None:
    ended = "no Done: the installer ended, after\n"
    lines = "\n".join(str(line) for line in range(50))
    expect(follow(f"{lines}\nDone"), "went on")
    expect(follow(f"{lines}\nDo{KERNEL}ne"), "went on")
    expect(follow(f"Do{KERNEL}ne\ninstaller ended: 0"), "went on")
    expect(follow("Done\ninstaller ended: 0"), "went on")
    expect(follow(f"installer ended: 1\n{BEGAN}\nDone"), "went on")
    expect(follow("installer ended: 0\nlogin"), f"{ended}installer ended: 0")
    failure = "Activation script snippet 'var' failed (1)"
    for after in ("Done", "Done\ninstaller ended: 0", "installer ended: 1"):
        expect(
            follow(f"{failure}\n{after}"),
            f"the installation shows a failure:\n{failure}",
        )
    expect(follow(f"{failure}\n{BEGAN}\nDone"), "went on")
    expect(
        follow("Done\ninstaller ended: 12"),
        f"{ended}Done\ninstaller ended: 12",
    )
    expect(
        follow(f"{lines}\ninstaller ended: 1\nlogin"),
        f"{ended}{lines.partition('10\n')[2]}\ninstaller ended: 1",
    )


def launch(shell: str) -> None:
    refusal = "installer: this program runs from the ISO"
    console = Console([shell, "-c", f"echo ready; exec {shell}"])
    try:
        steps.hear(console, "ready", PATIENCE)
        steps.launch(console, "true")
        steps.follow(console, "installer ended: 0", PATIENCE)
        steps.launch(console, "installer install trial")
        steps.stops(console, refusal)
        steps.launch(console, "installer install trial")
        told = tell(steps.follow, console, "Password of", PATIENCE)
    finally:
        console.program.kill()
    expect(refusal in told, wanted=True)
    expect(told.endswith("installer ended: 1"), wanted=True)

    silent = prints("a prompt")
    silent.send_console = lambda _: None
    with mock.patch.object(steps, "BUILD", dt.timedelta()):
        told = tell(steps.launch, silent, "true")
    expect(told, rf"the console never said {steps.BEGAN}")


def power_off(path: str) -> None:
    screens = Path(path).read_text(encoding="utf-8")
    last = screens[screens.index("\nDone.") :]
    console = prints(f"{BEGAN}\n{last}\ninstaller ended: 0")
    typed: list[str] = []
    console.send_console = typed.append
    least.power_off(console)
    expect(typed, ["poweroff\n"])


def take_whole(shell: str) -> None:
    for code, told in {0: "whole", 1: "fast: not whole", 3: "whole"}.items():
        status = f"monad-disks() {{ echo fast: not whole; return {code}; }}"
        asked = subprocess.run(  # ruff: ignore[S603]  # The test writes it.
            [shell, "-c", f"{status}\n{least.WHOLE}"],
            check=True,
            stdout=subprocess.PIPE,
            text=True,
        )
        expect(asked.stdout, f"{told}\n")


def tell_runs_apart() -> None:
    typed = steps.RUN.format("cloud install web 192.0.2.2")
    ended = "no Done: the installer ended, after\n\n"
    for edge in range(1, len(typed)):
        echoed = f"$ {typed[:edge]} {typed[edge:]}"
        before = f"{BEGAN}\nDone\ninstaller ended: 0\n{echoed}\n{BEGAN}\n"
        failed = "It failed\ninstaller ended: 1"
        expect(stop(f"{before}{failed}"), "went on")
        expect(follow(f"{before}{failed}"), f"{ended}{failed}")
        twice = f"{before}installer ended: 0\n{failed}"
        expect(stop(twice), "found ['0', '1'], not ['1']")
        well = f"{before}It failed\ninstaller ended: 0"
        expect(stop(well), "found ['0'], not ['1']")


def waited(script: str, names: ModuleType) -> list[str]:
    found = set()
    for node in ast.walk(ast.parse(script)):
        match node:
            case ast.Call(
                func=ast.Name(step) | ast.Attribute(attr=step),
                args=[_, ast.Constant(str(words)), *_],
            ) if step in WAITS:
                found.add(words)
            case ast.Call(
                func=ast.Name(step) | ast.Attribute(attr=step),
                args=[_, ast.Name(name) | ast.Attribute(attr=name), *_],
            ) if step in WAITS and name.isupper():
                found.add((vars(steps) | vars(names))[name])
    return sorted(found)


def repeated(script: str, screens: str, names: ModuleType) -> list[str]:
    parts = re.split(rf"(?<=\n)(?={'|'.join(QUESTIONS)})", screens)
    return [
        words
        for words in waited(script, names)
        if [bool(re.search(words, part)) for part in parts].count(True) > 1
    ]


def reply_by_one_way(script: str) -> None:
    by_hand = (
        r"sleep\(1\)\n +machine\.send_console|send_console\(\"(?:erase|repair)"
    )
    expect(re.findall(by_hand, script), [])


def scripts() -> dict[str, str]:
    folder = Path(steps.__file__).parent
    texts = {
        file.stem: file.read_text(encoding="utf-8")
        for file in folder.glob("*.py")
        if file.name != Path(__file__).name
    }
    imports = re.compile(rf"^(from|import) {steps.__name__}\b", re.MULTILINE)
    return {
        name: text
        for name, text in texts.items()
        if name == steps.__name__ or imports.search(text)
    }


def wait_for_one_screen(path: str) -> None:
    screens = Path(path).read_text(encoding="utf-8")
    expect([one for one in QUESTIONS if f"\n{one}" not in screens], [])
    twice = 'follow(machine, "Done", BUILD)'
    expect(repeated(twice, screens, steps), ["Done"])
    for name, script in scripts().items():
        reply_by_one_way(script)
        expect(repeated(script, screens, importlib.import_module(name)), [])
    expect(len(re.findall(steps.LAST, screens)), 1)
    for last in (screens, "Done. Remove the USB stick and run: reboot"):
        expect(len(re.findall(steps.DONE, last)), 1)


def not_of_one_file(script: str, folder: str) -> list[str]:
    texts = [
        file.read_text(encoding="utf-8").replace("%[1]s", "pair")
        for file in Path(folder).glob("*.go")
    ]
    return [
        words
        for words in waited(script, server)
        if [bool(re.search(words, text)) for text in texts].count(True) != 1
    ]


def wait_for_what_the_repair_says(folder: str) -> None:
    script = inspect.getsource(server.repair_alone)
    expect(not_of_one_file(script, folder), [])
    for words in ("those on its disks are used", "SPDX-License-Identifier"):
        script = f'follow(machine, "{words}", BUILD)'
        expect(not_of_one_file(script, folder), [words])


if __name__ == "__main__":
    clock = SimpleNamespace(monotonic=time.monotonic, sleep=lambda _: None)
    with mock.patch.object(steps, "time", clock):
        shell, questions, image, machine, screens, said = sys.argv[1:]
        prepare_workstation([questions, image])
        take_another_machine([questions, machine])
        prepare_server([questions, image, REAL])
        choose()
        find_title()
        hear()
        read_value()
        hear_a_screen_of_the_bios()
        reply()
        greet()
        unlock()
        fail(shell)
        end()
        launch(shell)
        tell_runs_apart()
        power_off(screens)
        take_whole(shell)
        wait_for_one_screen(screens)
        wait_for_what_the_repair_says(said)
        with mock.patch.object(steps, "LIST", dt.timedelta()):
            refuse("low")
            refuse("twice")
