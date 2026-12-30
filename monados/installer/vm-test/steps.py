# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
import time
from contextlib import suppress
from queue import Empty
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

    Answer = tuple[str, str | tuple[str, ...]]
    Answers = tuple[Answer, ...]

HOST = "trial"
PERSON = "tester"
SERIAL_LOGIN = "io.systemd.credential:getty.ttys.serial=ttyS0"
TYPED = "nixos"

BOOT = dt.timedelta(minutes=5)
BUILD = dt.timedelta(minutes=15)
LIST = dt.timedelta(seconds=5)
QUESTION = dt.timedelta(minutes=2)

ROLE = r"role\.workstation"
SERVER = r"role\.server"
AGREED = "another way means to install again"
ANSWERS: Answers = (
    ("Exactly one", ("workstation",)),
    (rf"{ROLE}\.user", ("someone new",)),
    (rf"{ROLE}\.user", PERSON),
    (rf"{ROLE}\.repository", "rossi/hosts"),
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

DONE = r"Done\. (The log of this installation|Remove the USB stick)"
ECHO = 'echo "installer ended: $?"'
ENDED = r"installer ended: (\d+)"
INSTALL = f"installer install {HOST}; {ECHO}"
KERNEL = r"\[ *\d+\.\d{6}\] .*\n?"
LAST = "BECOMES THE KEY"
LAST_LINES = 40
NOTHING = "No bootable option or device was found"

CHECKS = {
    "state": "systemctl is-system-running --wait"
    " || systemctl status --lines=30 --no-pager"
    " $(systemctl --failed --no-legend --plain"
    " | cut --delimiter=' ' --fields=1) || true",
    "failed": "systemctl --failed --quiet --plain | wc -l",
    "host": "hostname",
    "repository": "stat --format '%U %a' /persist/monad",
    "revision": "git -C /persist/monad config get monad.revision",
    "origin": "git -C /persist/monad remote get-url origin",
    "email": "git config get user.email",
    "system": "grep --count workstation /persist/monad/monados/hosts/*/host.nix"
    " | grep trial",
    "log": "stat --format '%U %a' /persist/installer.log",
    "bound": "test /var/log -ef /persist/var/log && echo bound",
    "bulk": "findmnt --noheadings --output FSTYPE /persist/bulk/data",
}

FIRST = (
    'test "$(stat --format %W /persist/monad/monados)" -lt'
    ' "$(stat --format %W /nix/var/nix/profiles/system)" && echo first'
)

WHOLE = (
    "nix store verify --recursive --no-trust /run/current-system && echo whole"
)


def read_console(machine: QemuMachine) -> str:
    return re.sub(KERNEL, "", machine.get_console_log())


def hear(machine: QemuMachine, text: str, timeout: dt.timedelta) -> None:
    said, end = "", time.monotonic() + timeout.total_seconds()
    with machine.nested(f"waiting for {text} to appear on console"):
        while not re.search(text, said):
            if time.monotonic() > end:
                message = f"the console never said {text}"
                raise AssertionError(message)
            with suppress(Empty):
                said += re.sub(KERNEL, "", machine.last_lines.get(timeout=1))


def follow(machine: QemuMachine, text: str, timeout: dt.timedelta) -> None:
    hear(machine, f"{text}|{ENDED}", timeout)
    log = read_console(machine).rpartition(ECHO)[2]
    ended = re.search(ENDED, log)
    if ended and (ended[1] != "0" or not re.search(text, log)):
        lines = log[: ended.end()].splitlines()[-LAST_LINES:]
        message = "\n".join((f"no {text}: the installer ended, after", *lines))
        raise AssertionError(message)


def reply(machine: QemuMachine, text: str) -> None:
    time.sleep(1)
    dropped = ""
    with suppress(Empty):
        while True:
            dropped += re.sub(KERNEL, "", machine.last_lines.get_nowait())
    if re.search(ENDED, dropped):
        log = read_console(machine).rpartition(ECHO)[2]
        message = f"no {text!r} typed: the installer ended, after\n{log}"
        raise AssertionError(message)
    machine.send_console(f"{text}\n")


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


def serve(
    repository: str | tuple[str, ...], disks: tuple[str, ...], *others: Answer
) -> Answers:
    return (
        ("Exactly one", ("server",)),
        (rf"{SERVER}\.user", ("alice",)),
        (rf"{SERVER}\.repository", repository),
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


def erase(machine: QemuMachine, disks: int) -> None:
    give_password(machine)
    answer(machine, "will be lost", "erase")
    for _ in range(disks):
        answer(machine, "attempts=0", TYPED)
        answer(machine, "Enter password for", TYPED)
        answer(machine, "recovery key enrolled", "", BUILD)


def unlock(machine: QemuMachine) -> None:
    for _ in range(60):
        machine.send_chars(f"{TYPED}\n")
        with suppress(AssertionError):
            hear(machine, "Welcome to NixOS", dt.timedelta(seconds=5))
            return
    message = "the installed system does not start"
    raise AssertionError(message)


def expect(machine: QemuMachine, name: str, run: str, value: str) -> None:
    machine.send_console(f'echo "{name}=[$({run})]"\n')
    hear(machine, rf"{name}=\[{value}\]", BOOT)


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


def check_cuts(installer: QemuMachine, installed: QemuMachine) -> None:
    follow(installer, "updating GRUB 2 menu", BUILD)
    switch(installer, "stop", "paused")
    installed.start()
    hear(installed, NOTHING, BOOT)
    installed.crash()
    switch(installer, "cont", "running")

    follow(installer, "monad-boot-seal: entry", BUILD)
    switch(installer, "stop", "paused")
    installed.start()
    log_in(installed)
    expect(installed, "state", CHECKS["state"], "running")
    expect(installed, "repository", FIRST, "first")
    expect(installed, "store", WHOLE, "whole")
    installed.crash()
    switch(installer, "cont", "running")


def cut_and_install(
    installer: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    emulator: str,
    firmware: str,
) -> None:
    read_only = "snapshot=on,file.locking=off,file"
    flash = "-drive if=pflash,format=raw,unit"
    installed = create_machine(
        f"{emulator} -machine q35,accel=kvm -cpu host -smp 4 -m 4096 -nic none"
        f" {flash}=0,readonly=on,file={firmware}"
        f" {flash}=1,{read_only}={installer.efi_vars_path}"
        " -device virtio-blk-pci,drive=main,serial=main"
        " -drive if=none,id=main,format=qcow2,"
        f"{read_only}={installer.state_dir}/empty0.qcow2"
        f" -smbios type=11,value={SERIAL_LOGIN}",
        name="installed",
    )
    installer.start()
    answer(installer, "Welcome to NixOS", INSTALL, BOOT)
    answer(installer, "Start from this USB stick again", "y", BUILD)
    erase(installer, 1)
    try:
        check_cuts(installer, installed)
    finally:
        installed.crash()
    follow(installer, DONE, BUILD)


def greeted(entered: str) -> list[str]:
    return re.findall(r"^disks: [^,\r\n]*", entered, re.MULTILINE)
