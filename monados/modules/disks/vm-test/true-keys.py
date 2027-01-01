# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    DERIVATION,
    LOGS,
    boot_whole,
    declare,
    ends_whole,
    healthy,
    install,
    opens,
    pull_under_writes,
    replacing,
    written,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

JOURNAL = "journal_sectors:16072"
ON_A_HARD_DISK = "integrity-fast-1"
READ_INLINE = "no_read_workqueue"


def light(machine: QemuMachine) -> None:
    legs = machine.succeed("dmsetup table --target integrity").splitlines()
    larger = [leg.partition(":")[0] for leg in legs if JOURNAL not in leg]
    if larger != [ON_A_HARD_DISK]:
        message = (
            "each leg has a journal of 8 MiB, but the fast data on the hard"
            f" disk: {larger} of {legs}"
        )
        raise AssertionError(message)
    inline = sorted(
        line.partition(":")[0]
        for line in machine.succeed("dmsetup table --target crypt").splitlines()
        if READ_INLINE in line
    )
    if inline != ["fast", "system"]:
        message = f"only what lies on a mirror reads with no queue: {inline}"
        raise AssertionError(message)


def true_keys(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)

    boot_whole(machine)
    light(machine)
    pull_under_writes(machine, "c", LOGS)
    declare(machine, "c", "d")
    machine.succeed(ends_whole(replacing("c", "d", recovery)))
    healthy(machine)
    written(machine, LOGS)
    volumes = machine.succeed(
        "blkid --cache-file /dev/null --match-token TYPE=crypto_LUKS"
        " --output device"
    ).split()
    opens(machine, recovery, *volumes)
    made = {
        each: DERIVATION.findall(machine.succeed(f"cryptsetup luksDump {each}"))
        for each in volumes
    }
    if list(made.values()) != [["argon2id"] * 2] * 4:
        message = f"four disks with two argon2id keys each, not {made}"
        raise AssertionError(message)
