# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import json
import time
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

WAIT = dt.timedelta(minutes=1)
ATTEMPTS = 20

TYPED = "disko"
DESKTOP = "tty1"
ANOTHER = "tty2"
LOGINS = 3
FALLS = "/run/falls-at-once"

BUILT_IN = "at-translated-set-2-keyboard"
LISTED = "qemu-qemu-usb-keyboard"
SECOND = "qemu-qemu-usb-keyboard-1"

UNPLUGGED = {BUILT_IN: "German"}
ONE = UNPLUGGED | {LISTED: "German (Switzerland)"}
TWO = ONE | {SECOND: "German"}


def ask_the_desktop(person: str, request: str) -> str:
    return (
        f"XDG_RUNTIME_DIR=/run/user/$(id --user {person})"
        f" runuser --user {person} -- hyprctl --instance 0 {request}"
    )


def read_the_layouts(machine: QemuMachine, person: str) -> dict[str, str]:
    answer = machine.succeed(ask_the_desktop(person, "devices -j"))
    return {
        keyboard["name"]: keyboard["active_keymap"]
        for keyboard in json.loads(answer)["keyboards"]
        if keyboard["name"] in TWO
    }


def expect(
    machine: QemuMachine, person: str, layouts: dict[str, str], when: str
) -> None:
    for _ in range(ATTEMPTS):
        found = read_the_layouts(machine, person)
        if found == layouts:
            return
        time.sleep(1)
    message = f"{when} the layouts are {found}, not {layouts}"
    raise AssertionError(message)


def plug(machine: QemuMachine, name: str) -> None:
    command = f"device_add usb-kbd,bus=usb.0,id={name}"
    answer = machine.send_monitor_command(command)
    if "Error" in answer:
        message = f"QEMU refuses {command}: {answer}"
        raise AssertionError(message)


def running_on(machine: QemuMachine, console: str) -> str:
    return " ".join(
        machine.execute(f"ps --no-headers -o comm -t {console}")[1].split()
    )


def expect_a_login(machine: QemuMachine, console: str, when: str) -> None:
    for _ in range(ATTEMPTS):
        found = running_on(machine, console)
        if found == "agetty":
            return
        time.sleep(1)
    message = f"{when} {console} runs {found}, and does not ask for a login"
    raise AssertionError(message)


def log_in(machine: QemuMachine, person: str, console: str) -> None:
    number = console.removeprefix("tty")
    for prompt, text in (("login", person), ("Password", TYPED)):
        machine.wait_until_tty_matches(number, rf"{prompt}: \s*\Z", WAIT)
        machine.send_chars(f"{text}\n")


def open_the_desktop(machine: QemuMachine, person: str) -> None:
    expect_a_login(machine, DESKTOP, "with no desktop")
    log_in(machine, person, DESKTOP)
    machine.wait_until_succeeds(
        ask_the_desktop(person, "monitors | grep --quiet Monitor"), WAIT
    )


def leave_for_a_text_console(machine: QemuMachine) -> None:
    for number in (2, 1):
        machine.send_key(f"ctrl-alt-f{number}")
        machine.wait_until_succeeds(f"test $(fgconsole) = {number}", WAIT)
    expect_a_login(machine, ANOTHER, "after the keys that leave the desktop")


def start_a_login_shell(machine: QemuMachine, person: str) -> None:
    ran = f"/home/{person}/ran"
    command = f'hl.dsp.exec_cmd([[bash --login -c "touch {ran}"]])'
    machine.succeed(ask_the_desktop(person, f"dispatch '{command}'"))
    machine.wait_until_succeeds(f"test -e {ran}", WAIT)


def end_the_desktop(machine: QemuMachine, person: str) -> None:
    machine.succeed("pkill --signal KILL --exact .Hyprland-wrapp")
    expect_a_login(machine, DESKTOP, "after a crash of the desktop")

    open_the_desktop(machine, person)
    start_a_login_shell(machine, person)
    machine.fail("pgrep --full '[h]yprland-update-screen'")
    machine.send_key("meta_l-m")
    expect_a_login(machine, DESKTOP, "after the key that exits")


def get_in_with_no_desktop(
    machine: QemuMachine, person: str, hyprland: str
) -> None:
    starts = f"/home/{person}/starts"
    machine.succeed(
        f"printf '#!/bin/sh\\necho >>{starts}\\nkill -SEGV $$\\n' >{FALLS}",
        f"chmod 755 {FALLS}",
        f"mount --bind {FALLS} {hyprland}",
    )
    for start in range(1, LOGINS + 1):
        log_in(machine, person, DESKTOP)
        machine.wait_until_succeeds(
            f"test $(wc --lines <{starts}) = {start}", WAIT
        )
        expect_a_login(machine, DESKTOP, "with a desktop that falls at once")

    machine.send_key("ctrl-alt-f2")
    log_in(machine, person, ANOTHER)
    machine.send_chars(f"echo {TYPED} | sudo --stdin umount {hyprland}\n")
    machine.wait_until_fails(f"findmnt --mountpoint {hyprland}", WAIT)

    machine.send_key("ctrl-alt-f1")
    open_the_desktop(machine, person)


def main(machine: QemuMachine, person: str, hyprland: str) -> None:
    machine.start()
    machine.succeed(
        "dmesg --console-off",
        "udevadm settle",
        "systemctl restart systemd-vconsole-setup.service",
        "loadkeys us",
        f"systemctl restart getty@{DESKTOP}.service",
    )
    open_the_desktop(machine, person)
    expect(machine, person, UNPLUGGED, "with no USB keyboard")

    plug(machine, "first")
    expect(machine, person, ONE, "with the listed keyboard")

    plug(machine, "second")
    expect(machine, person, TWO, "with a second one of the same name")

    leave_for_a_text_console(machine)
    end_the_desktop(machine, person)
    get_in_with_no_desktop(machine, person, hyprland)
