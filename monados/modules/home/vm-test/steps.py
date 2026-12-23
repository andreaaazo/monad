# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import time
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

SECONDS = 60
ATTEMPTS = 20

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


def main(machine: QemuMachine, person: str) -> None:
    machine.start()
    machine.wait_until_succeeds(
        ask_the_desktop(person, "monitors | grep --quiet Monitor"), SECONDS
    )
    expect(machine, person, UNPLUGGED, "with no USB keyboard")

    plug(machine, "first")
    expect(machine, person, ONE, "with the listed keyboard")

    plug(machine, "second")
    expect(machine, person, TWO, "with a second one of the same name")
