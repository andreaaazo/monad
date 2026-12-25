# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import shutil
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

DISK = "empty0.qcow2"
TYPED = "trial"
CIPHER = "xchacha12,aes-adiantum-plain64"

KEPT = "/persist/kept"
LOST = ("/lost", "/home/lost", "/var/lib/lost")

TOP = "/run/disk"
PREVIOUS = f"{TOP}/@previous"

PROMPT = dt.timedelta(minutes=2)
QUERY = "Starting password query on /dev/ttyS0"


def install(
    installer: QemuMachine, machine: QemuMachine, script: str, passphrase: str
) -> None:
    installer.start()
    installer.succeed(f"echo -n {TYPED} > {passphrase}", script)
    installer.shutdown()
    shutil.copyfile(installer.state_dir / DISK, machine.state_dir / DISK)


def start(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_console_text(QUERY, timeout=PROMPT)
    machine.send_console(f"{TYPED}\n")
    machine.wait_for_unit("multi-user.target")
    machine.succeed(
        f"mount --mkdir --options subvolid=5 /dev/mapper/system {TOP}"
    )


def restart(machine: QemuMachine) -> None:
    machine.shutdown()
    start(machine)


def expect(
    machine: QemuMachine, *, found: bool, path: str, otherwise: str
) -> None:
    status, _ = machine.execute(f"test -e {path}")
    if (status == 0) != found:
        message = f"{path} {otherwise}"
        raise AssertionError(message)


def main(
    installer: QemuMachine, machine: QemuMachine, script: str, passphrase: str
) -> None:
    install(installer, machine, script, passphrase)
    start(machine)
    machine.succeed(f"cryptsetup status system | grep --fixed-strings {CIPHER}")
    machine.succeed(f"touch {KEPT} {' '.join(LOST)}")

    restart(machine)
    expect(machine, found=True, path=KEPT, otherwise="is lost at the reboot")
    for path in LOST:
        expect(
            machine,
            found=False,
            path=path,
            otherwise="is still there after a reboot: / is not emptied",
        )
        expect(
            machine,
            found=True,
            path=f"{PREVIOUS}{path}",
            otherwise="is not in the root of the last boot",
        )

    restart(machine)
    for path in LOST:
        expect(
            machine,
            found=False,
            path=f"{PREVIOUS}{path}",
            otherwise="is still there two reboots later",
        )
