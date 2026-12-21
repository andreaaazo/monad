# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

KEY = "/persist/keys/age.txt"
VALUE = "/run/secrets/trial"
TRIAL = "the value of the trial"
UNIT = "sops-install-secrets.service"
CONSUMER = "trial.service"
WAITING = "is not the one this release declares"
LOST = "is missing or damaged"
SWITCH = "/run/current-system/bin/switch-to-configuration test 2>&1"

FAILED = "failed exit-code"
SKIPPED = "inactive exec-condition"
WAITED = "inactive success"
DONE = "active success"


def start(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_unit("multi-user.target")


def restart(machine: QemuMachine) -> None:
    machine.shutdown()
    start(machine)


def expect(machine: QemuMachine, unit: str, state: str, when: str) -> None:
    found = " ".join(
        machine.succeed(
            f"systemctl show --property=ActiveState,Result --value {unit}"
        ).split()
    )
    if found != state:
        message = f"{unit} is {found} {when}, not {state}"
        raise AssertionError(message)


def put_the_key(machine: QemuMachine, command: str) -> None:
    machine.succeed(
        "install --directory --mode=0700 /persist/keys",
        f"rm --force {KEY}",
        command,
        f"chmod 0400 {KEY}",
    )


def expect_a_missing_key(machine: QemuMachine) -> None:
    expect(machine, UNIT, FAILED, "without a key")
    expect(machine, CONSUMER, WAITED, "without a key")


def expect_a_damaged_key(machine: QemuMachine) -> None:
    put_the_key(machine, f"printf 'damaged\\n' > {KEY}")
    restart(machine)
    expect(machine, UNIT, FAILED, "with a damaged key")
    if LOST not in machine.fail(SWITCH):
        message = "the switch does not refuse a damaged key"
        raise AssertionError(message)


def expect_another_key(machine: QemuMachine) -> None:
    put_the_key(machine, f"age-keygen -pq --output {KEY}")
    restart(machine)
    expect(machine, UNIT, SKIPPED, "with another key")
    expect(machine, CONSUMER, WAITED, "with another key")
    machine.succeed(
        f"journalctl --boot --unit {UNIT} --priority=warning"
        f" | grep --fixed-strings '{WAITING}'"
    )
    if WAITING not in machine.succeed(SWITCH):
        message = "the switch does not warn of another key"
        raise AssertionError(message)


def expect_the_value(machine: QemuMachine, key: str, person: str) -> None:
    machine.succeed(f"rm --force {KEY}")
    machine.copy_from_host(key, KEY)
    machine.succeed(f"chmod 0400 {KEY}")
    restart(machine)
    expect(machine, UNIT, DONE, "with the key")
    expect(machine, CONSUMER, DONE, "with the key")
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
    expect_a_missing_key(machine)
    expect_a_damaged_key(machine)
    expect_another_key(machine)
    expect_the_value(machine, key, person)
