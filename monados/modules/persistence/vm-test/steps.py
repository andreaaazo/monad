# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

IDENTITY = "cat /etc/machine-id"
SWITCH = "/run/current-system/bin/switch-to-configuration test"
SWITCHES = 2


def start(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_unit("multi-user.target")


def expect_home_of(machine: QemuMachine, person: str, when: str) -> None:
    home = f"/home/{person}"
    for path in (home, f"{home}/.local", f"{home}/.local/state"):
        owner = machine.succeed(f"stat --format %U {path}").strip()
        if owner != person:
            message = f"{path} belongs to {owner} {when}, not to {person}"
            raise AssertionError(message)


def expect_after_a_reboot(machine: QemuMachine, directory: str) -> None:
    kept = f"{directory}/kept"
    machine.succeed(f"touch {kept}")
    before = machine.succeed(IDENTITY)

    machine.wait_for_unit("systemd-machine-id-commit.service")
    machine.shutdown()
    start(machine)

    status, _ = machine.execute(f"test -e {kept}")
    if status != 0:
        message = f"{kept} is lost at the reboot"
        raise AssertionError(message)
    if machine.succeed(IDENTITY) != before:
        message = "/etc/machine-id changes at the reboot"
        raise AssertionError(message)


def main(machine: QemuMachine, directory: str, person: str) -> None:
    start(machine)
    expect_home_of(machine, person, "at the first boot")

    expect_after_a_reboot(machine, directory)
    expect_home_of(machine, person, "after a reboot")

    for switch in range(SWITCHES):
        machine.succeed(SWITCH)
        expect_home_of(machine, person, f"after switch {switch + 1}")
