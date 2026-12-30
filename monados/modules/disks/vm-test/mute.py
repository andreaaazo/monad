# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import time
from typing import TYPE_CHECKING

from steps import (
    CHECKS,
    FAST,
    RETURN,
    WAITING,
    boot,
    copied_whole,
    expect,
    healthy,
    install,
    limit,
    node,
    unhealthy,
    whole,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

MUTE = {"bps_rd": 1, "bps_rd_max": 24 << 20}
ASLEEP = 70

SILENT = (
    " is not in its array, for its disk gave no answer at the last start:"
    f" run sudo systemctl restart {RETURN}"
)


def goes_mute(machine: QemuMachine) -> None:
    machine.start()
    limit(machine, **MUTE)
    machine.wait_for_console_text(WAITING)


def goes_on(machine: QemuMachine, fault: str) -> None:
    machine.wait_for_unit("multi-user.target")
    expect(machine, "system", {0: "in_sync"})
    machine.fail("grep -q '^md_fast : active' /proc/mdstat")
    unhealthy(machine, f"virtio-b: {fault}")


def left_out(machine: QemuMachine) -> None:
    goes_on(machine, f"integrity-system-1{SILENT}")
    machine.succeed(
        "dmesg | grep 'virtio-b gave no answer in 90 seconds: .*"
        f" sudo systemctl restart {RETURN} brings it back'"
    )


def unwritten(machine: QemuMachine) -> list[str]:
    limit(machine)
    return [
        machine.succeed(f"sha256sum < {node(machine, name)}")
        for name in ("integrity-system-1", "integrity-fast-1")
    ]


def nameless(machine: QemuMachine, name: str) -> None:
    machine.succeed("udevadm settle")
    machine.fail(f"test -e /dev/mapper/{name}")
    machine.succeed(f"systemctl restart {RETURN}")
    copied_whole(machine, name)
    machine.succeed(f"printf quick | dd of={node(machine, name)} conv=fsync")


def muted(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    install(installer, machine, scripts, stick)

    goes_mute(machine)
    limit(machine, bps_wr=1)
    left_out(machine)
    legs = unwritten(machine)
    machine.crash()

    machine.start()
    limit(machine, bps_rd=1)
    goes_on(machine, "the disk is missing")
    machine.crash()

    goes_mute(machine)
    left_out(machine)
    machine.wait_until_fails(
        "systemctl list-jobs | grep persist-fast.mount >/dev/null"
    )
    machine.fail(f"mountpoint -q {FAST}")
    if unwritten(machine) != legs:
        message = "a start wrote on the disk that it left out"
        raise AssertionError(message)
    nameless(machine, "integrity-system-1")
    unhealthy(
        machine,
        "md_fast does not run, and each of its disks is back:"
        " run sudo systemctl reboot",
    )
    machine.succeed(
        "journalctl --boot --unit=monad-arrays.service | grep 'mdadm: .*fast'"
    )
    machine.shutdown()

    goes_mute(machine)
    time.sleep(ASLEEP)
    limit(machine)
    boot(machine)
    for array in CHECKS:
        whole(machine, array)
    healthy(machine)
    machine.fail("journalctl --boot | grep 'this start leaves it out'")
