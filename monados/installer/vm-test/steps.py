# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
import subprocess  # ruff: ignore[S404]  # grep is a program.
import time
from contextlib import contextmanager, suppress
from queue import Empty
from typing import TYPE_CHECKING

from keyboard import wait_for_keyboard

if TYPE_CHECKING:
    from collections.abc import Generator, Iterable
    from pathlib import Path

    from test_driver.machine import QemuMachine

    Answer = tuple[str, str | tuple[str, ...]]
    Answers = tuple[Answer, ...]

HOST = "trial"
PERSON = "tester"
SERIAL_LOGIN = "io.systemd.credential:getty.ttys.serial=ttyS0"
TYPED = "nixos"
OPENS_THE_DISK = "bdfgh" * 3

BOOT = dt.timedelta(minutes=5)
BUILD = dt.timedelta(minutes=15)
LIST = dt.timedelta(seconds=5)
QUESTION = dt.timedelta(minutes=2)

ROLE = r"role\.workstation"
SERVER = r"role\.server"
USER_TITLE = r"user\n?Person who uses the machine"
AGREED = "another way means to install again"
ANSWERS: Answers = (
    ("Exactly one", ("workstation",)),
    (USER_TITLE, PERSON),
    (rf"{ROLE}\.audio", ("fast",)),
    (rf"{ROLE}\.bluetooth", ("fast",)),
    (rf"{ROLE}\.desktop", ("hyprland",)),
    (rf"{ROLE}\.disks\.main\.device", ("QEMU NVMe Ctrl",)),
    (rf"{ROLE}\.disks\.main\.holds", ("ai", "vms")),
    (rf"{ROLE}\.disks\.bulk", "y"),
    (rf"{ROLE}\.disks\.bulk\.device", ("QEMU HARDDISK",)),
    (rf"{ROLE}\.disks\.bulk\.holds", ("data",)),
    (rf"{ROLE}\.hibernation", "y"),
    (rf"{ROLE}\.keyboard\.layout", "zz\nch"),
    (rf"{ROLE}\.wifi", ("saving",)),
    ("timeZone", "Europe/Zurigo\nEurope/Zurich"),
    (r"git\.author", "Alice Rossi"),
    (r"git\.email", "alice@example.org"),
)

BEGAN = r"installer began: \d+"
CUTS = r"\x1b\[\d+;\d+H|\[ *\d+\.\d{6}\] .*\n?"
DATUM = "a-datum-of-the-owner"
DEVICE = (
    "SHA256:WRE99XH6SRTlRZsgTU/LfHYH5KykP74kIsHHC1oQ7Q8, a device of your"
    " folder: it reaches the sealed copies here, and nothing else"
)
DONE = r"Done\. (The log of this installation|Remove the USB stick)"
ENDED = r"installer ended: (\d+)"
GROUP = r"From your paper, group (\d) of the passphrase"
KEYS = (
    "/KEK.key:",
    "/PK.key:",
    "/age.txt:",
    "/db.key:",
    "/private-keys-v1.d/",
    "/ssh_host_ed25519_key:",
)
LAST = "BECOMES THE KEY"
LAST_LINES = 40
NOTHING = "No bootable option or device was found"
READS_KEYS = (
    "grep --recursive --text --only-matching --extended-regexp"
    ' --include="*.key" --include=age.txt --include=ssh_host_ed25519_key'
    ' "[[:alnum:]+/=-]{60,}"'
)
RUN = 'echo "installer began: $?"; {}; echo "installer ended: $?"'
WORDS = r"(?:[cbdefghijklnrtuv]{8}[- ]){7}[cbdefghijklnrtuv]{8}"

FOLDER = " ".join(
    (
        "./.git",
        "./.gitignore",
        f"./devices/{HOST}.json",
        "./flake.lock",
        "./flake.nix",
        f"./hosts/{HOST}/facter.json",
        f"./hosts/{HOST}/host.nix",
        f"./hosts/{HOST}/key.pub",
        f"./people/{PERSON}/person.nix",
    )
)
UPDATES = "path:/persist/monad"

CHECKS = {
    "state": "systemctl is-system-running --wait"
    " || systemctl status --lines=30 --no-pager"
    " $(systemctl --failed --no-legend --plain"
    " | cut --delimiter=' ' --fields=1) || true",
    "failed": "systemctl --failed --quiet --plain | wc -l",
    "host": "hostname",
    "repository": "stat --format '%U %a' /persist/monad",
    "folder": f"(cd /persist/monad && timeout 90 sh -c"
    f" 'until test -e devices/{HOST}.json; do sleep 1; done';"
    " find . -type f | LC_ALL=C sort)"
    " | paste --serial --delimiters ' '",
    "revision": "nixos-version --configuration-revision",
    "updates": "echo $NH_FLAKE",
    "email": "git config get user.email",
    "system": "grep --count --with-filename workstation"
    " /persist/monad/hosts/*/host.nix"
    " | grep trial",
    "log": "stat --format '%U %a' /persist/installer.log",
    "bound": "test /var/log -ef /persist/var/log && echo bound",
    "bulk": "findmnt --noheadings --output FSTYPE /persist/bulk/data",
}


@contextmanager
def running(
    machine: QemuMachine, *, allow_reboot: bool = False
) -> Generator[None]:
    machine.start(allow_reboot=allow_reboot)
    try:
        yield
    finally:
        machine.crash()


def read_console(machine: QemuMachine) -> str:
    return re.sub(CUTS, "", machine.get_console_log())


def read_run(machine: QemuMachine) -> str:
    return re.split(BEGAN, read_console(machine))[-1]


def hear(machine: QemuMachine, text: str, timeout: dt.timedelta) -> str:
    said, end = "", time.monotonic() + timeout.total_seconds()
    with machine.nested(f"waiting for {text} to appear on console"):
        while not re.search(text, said):
            if time.monotonic() > end:
                message = f"the console never said {text}"
                raise AssertionError(message)
            with suppress(Empty):
                said += re.sub(CUTS, "", machine.last_lines.get(timeout=1))
    return said


def follow(machine: QemuMachine, text: str, timeout: dt.timedelta) -> None:
    hear(machine, f"{text}|{ENDED}", timeout)
    log = read_run(machine)
    if failed := re.findall(r"Activation script snippet .*", log):
        message = "\n".join(("the installation shows a failure:", *failed))
        raise AssertionError(message)
    ended = re.search(ENDED, log)
    if ended and (ended[1] != "0" or not re.search(text, log)):
        lines = log[: ended.end()].splitlines()[-LAST_LINES:]
        message = "\n".join((f"no {text}: the installer ended, after", *lines))
        raise AssertionError(message)


def differ(found: object, wanted: object) -> None:
    if found != wanted:
        message = f"found {found}, not {wanted}"
        raise AssertionError(message)


def stops(machine: QemuMachine, *told: str) -> None:
    hear(machine, ENDED, BUILD)
    log = read_run(machine)
    differ(re.findall(ENDED, log), ["1"])
    for text in told:
        _, found, log = log.partition(text)
        differ(found, text)


def reply(machine: QemuMachine, text: str) -> None:
    time.sleep(1)
    dropped = ""
    with suppress(Empty):
        while True:
            dropped += re.sub(CUTS, "", machine.last_lines.get_nowait())
    if re.search(ENDED, dropped):
        log = read_run(machine)
        message = f"no {text!r} typed: the installer ended, after\n{log}"
        raise AssertionError(message)
    machine.send_console(f"{text}\n")


def launch(machine: QemuMachine, command: str) -> None:
    reply(machine, RUN.format(command))
    hear(machine, BEGAN, BUILD)


def answer(
    machine: QemuMachine,
    question: str,
    text: str,
    timeout: dt.timedelta = QUESTION,
) -> None:
    follow(machine, question, timeout)
    reply(machine, text)


def choose(machine: QemuMachine, question: str, names: tuple[str, ...]) -> str:
    end = time.monotonic() + LIST.total_seconds()
    while True:
        offered = re.split(question, read_console(machine))[-1]
        numbers = [
            re.findall(
                rf"^ *(\d+)\) {re.escape(name)}(?:[,:] .*)?$",
                offered,
                re.MULTILINE,
            )
            for name in names
        ]
        if all(len(found) == 1 for found in numbers):
            return " ".join(number for (number,) in numbers)
        if time.monotonic() > end:
            message = f"{question}: not each of {names} once in:{offered}"
            raise AssertionError(message)
        time.sleep(0.1)


def serve(disks: tuple[str, ...], *others: Answer) -> Answers:
    return (
        ("Exactly one", ("server",)),
        (USER_TITLE, ("alice",)),
        (rf"{SERVER}\.disks", disks),
        *others,
        (AGREED, "y"),
        ("timeZone", "Europe/Zurich"),
    )


def interview(machine: QemuMachine, answers: Answers = ANSWERS) -> None:
    for question, wanted in answers:
        hear(machine, question, QUESTION)
        text = (
            choose(machine, question, wanted)
            if isinstance(wanted, tuple)
            else wanted
        )
        first, *others = text.split("\n")
        reply(machine, first)
        for other in others:
            answer(machine, "there is nothing with this name", other)


def give_password(machine: QemuMachine, person: str = PERSON) -> None:
    answer(machine, f"Password of {person}", TYPED, BUILD)
    reply(machine, TYPED)


def keep_passphrase(machine: QemuMachine) -> str:
    follow(machine, "Press Enter once it is written", BUILD)
    passphrase = re.findall(WORDS, read_console(machine))[-1]
    reply(machine, "")
    for _ in range(2):
        follow(machine, GROUP, QUESTION)
        asked = re.findall(GROUP, read_console(machine))[-1]
        reply(machine, re.split(r"[- ]", passphrase)[int(asked) - 1])
    return passphrase


def give_passphrase(machine: QemuMachine) -> None:
    for typed in (TYPED, OPENS_THE_DISK):
        answer(machine, "another of your own", typed)
        reply(machine, typed)


def erase(machine: QemuMachine, disks: int) -> None:
    give_password(machine)
    give_passphrase(machine)
    answer(machine, "will be lost", "erase")
    for _ in range(disks):
        answer(machine, "recovery key enrolled", "", BUILD)


def unlock(machine: QemuMachine) -> None:
    for _ in range(60):
        wait_for_keyboard(machine)
        machine.send_chars(f"{OPENS_THE_DISK}\n")
        with suppress(AssertionError):
            hear(machine, "Welcome to NixOS", dt.timedelta(seconds=5))
            return
    message = "the installed system does not start"
    raise AssertionError(message)


def read_value(
    machine: QemuMachine, name: str, value: str, timeout: dt.timedelta = BOOT
) -> None:
    shown = rf"{name}=\[(?!\$\()([^\]]*)\]"
    found = re.findall(shown, hear(machine, shown, timeout))[-1]
    if not re.fullmatch(value, found):
        message = f"{name} is {found!r}, not {value!r}"
        raise AssertionError(message)


def expect(
    machine: QemuMachine,
    name: str,
    run: str,
    value: str,
    timeout: dt.timedelta = BOOT,
) -> None:
    reply(machine, f'echo "{name}=[$({run})]"')
    read_value(machine, name, value, timeout)


def log_in(machine: QemuMachine) -> None:
    unlock(machine)
    time.sleep(2)
    for text in (PERSON, TYPED):
        machine.send_console(f"{text}\n")
        time.sleep(3)


def switch(machine: QemuMachine, command: str, state: str) -> None:
    machine.send_monitor_command(command)
    status = machine.send_monitor_command("info status")
    if f"VM status: {state}" not in status:
        message = f"QEMU does not obey {command}: {status}"
        raise AssertionError(message)


def greets(entered: str, *wanted: str) -> None:
    told = re.findall(r"^disks: [^,\r\n]*", entered, re.MULTILINE)
    if told != list(wanted):
        message = f"who enters reads {told}, not {list(wanted)}: {entered!r}"
        raise AssertionError(message)


def tells(said: str, *facts: str) -> None:
    for fact in facts:
        if fact not in said:
            raise AssertionError(said)


def keys_in(held: str) -> tuple[str, ...]:
    tells(held, *KEYS)
    lines = (line.partition(":") for line in held.splitlines())
    last = {file: word for file, _, word in lines}
    return tuple(last.values())


def search(images: Iterable[Path], secrets: tuple[str, ...]) -> None:
    for image in images:
        found = subprocess.run(  # ruff: ignore[S603]  # The test writes them all.
            [
                *("grep", "--text", "--null-data"),
                *("--quiet", "--fixed-strings"),
                *(word for secret in secrets for word in ("-e", secret)),
                str(image),
            ],
            check=False,
        )
        differ((image.name, found.returncode), (image.name, 1))
