# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

KEY = "/persist/keys/age.txt"
VALUE = "/run/secrets/trial"
TRIAL = "the value of the trial"


def start(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_unit("multi-user.target")


def give_the_key(machine: QemuMachine, key: str) -> None:
    machine.succeed("install --directory --mode=0700 /persist/keys")
    machine.copy_from_host(key, KEY)
    machine.succeed(f"chmod 0400 {KEY}")


def expect_the_value(machine: QemuMachine, person: str) -> None:
    found = machine.succeed(
        f"stat --dereference --format '%U %a' {VALUE}"
    ).strip()
    if found != f"{person} 400":
        message = f"{VALUE} is {found} after a reboot, not {person} 400"
        raise AssertionError(message)
    if machine.succeed(f"cat {VALUE}") != TRIAL:
        message = f"{VALUE} does not hold the value of the trial"
        raise AssertionError(message)


def main(machine: QemuMachine, key: str, person: str) -> None:
    start(machine)
    give_the_key(machine, key)
    machine.shutdown()
    start(machine)
    expect_the_value(machine, person)
