# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import shutil
from contextlib import suppress
from typing import TYPE_CHECKING

from steps import hear

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

MAIN = "empty0.qcow2"
BULK = "empty1.qcow2"
OLD = "empty2.qcow2"
SPARE = "spare.qcow2"
TYPED = "trial"
CIPHER = "xchacha12,aes-adiantum-plain64"

KEPT = "/persist/kept"
LOST = ("/lost", "/home/lost", "/var/lib/lost")

TOP = "/run/disk"
PREVIOUS = f"{TOP}/@previous"

NAMED = dt.timedelta(minutes=2)
ATTEMPT = dt.timedelta(seconds=5)
ATTEMPTS = 24
QUESTION = "Started Forward Password Requests to Plymouth."
UNLOCKED = "Finished Cryptography Setup for system"

BY_ID = "/dev/disk/by-id/virtio"
OPENED = "cryptsetup status {} | sed -n 's/^ *device: *//p'"
LABELS = {
    "disk-main-ESP": ("main-part1", "findmnt -no SOURCE /boot"),
    "disk-main-system": ("main-part2", OPENED.format("system")),
    "disk-bulk-bulk": ("bulk-part1", OPENED.format("bulk")),
}
DATA = "/persist/bulk/data"
GAMES = "/persist/gaming"
MOUNTS = "persist-bulk-data.mount persist-gaming.mount"
NOTICE = f"The data disk is not mounted: {BY_ID}-bulk"
NOT_FOUND = f"monadOS does not find its disk: {BY_ID}-main"


def install(
    installer: QemuMachine, machine: QemuMachine, script: str, passphrase: str
) -> None:
    installer.start()
    installer.succeed(
        f"echo -n {TYPED} > {passphrase}",
        script,
        f"printf 'size=16MiB, name=%s\\n' {' '.join(LABELS)}"
        f" | sfdisk --label gpt {BY_ID}-old",
    )
    installer.shutdown()
    for disk in (MAIN, BULK, OLD):
        shutil.copyfile(installer.state_dir / disk, machine.state_dir / disk)


def start(machine: QemuMachine) -> None:
    machine.start()
    hear(machine, QUESTION)
    for _ in range(ATTEMPTS):
        machine.send_chars(f"{TYPED}\n")
        with suppress(AssertionError):
            hear(machine, UNLOCKED, ATTEMPT)
            break
    else:
        message = "no passphrase opens the system"
        raise AssertionError(message)

    machine.wait_for_unit("multi-user.target")
    machine.succeed(
        f"mount --mkdir --options subvolid=5 /dev/mapper/system {TOP}"
    )


def restart(machine: QemuMachine, disk: str, renamed: str) -> None:
    machine.shutdown()
    (machine.state_dir / disk).replace(machine.state_dir / renamed)
    start(machine)


def expect(
    machine: QemuMachine, *, found: bool, path: str, otherwise: str
) -> None:
    status, _ = machine.execute(f"test -e {path}")
    if (status == 0) != found:
        message = f"{path} {otherwise}"
        raise AssertionError(message)


def opens_its_own(machine: QemuMachine) -> None:
    for number, (label, (own, opened)) in enumerate(LABELS.items(), 1):
        machine.succeed(
            f"test /dev/disk/by-partlabel/{label} -ef {BY_ID}-old-part{number}",
            f'test "$({opened})" -ef {BY_ID}-{own}',
        )


def data_disk(machine: QemuMachine, *, out: bool) -> None:
    if out:
        machine.wait_until_succeeds(
            "systemctl is-failed missing-data-disk.service"
        )
    else:
        machine.wait_for_unit("persist-bulk-data.mount")
    _, shown = machine.execute("setsid --wait bash -ic true 2>/dev/null")
    _, written = machine.execute(f"touch {DATA}/written 2>&1")
    if (NOTICE in shown, "Operation not permitted" in written) != (out, out):
        message = f"data disk out: {out}, shown {shown!r}, written {written!r}"
        raise AssertionError(message)


def the_person_writes(machine: QemuMachine) -> None:
    machine.succeed(
        *(
            f"runuser --user alice -- mktemp --tmpdir={folder}"
            for folder in (DATA, GAMES)
        ),
        f'test "$(stat --format=%U {DATA}/kept {GAMES}/kept | uniq)" = root',
    )


def give_to_root(machine: QemuMachine) -> None:
    machine.succeed(f"chown root:root {DATA} {GAMES}")
    machine.fail(f"runuser --user alice -- touch {DATA}/refused")


def name_the_main_disk(machine: QemuMachine) -> None:
    machine.shutdown()
    (machine.state_dir / MAIN).unlink()
    machine.start()
    hear(machine, NOT_FOUND, NAMED)
    machine.crash()


def main(
    installer: QemuMachine, machine: QemuMachine, script: str, passphrase: str
) -> None:
    install(installer, machine, script, passphrase)
    start(machine)
    machine.succeed(f"cryptsetup status system | grep --fixed-strings {CIPHER}")
    data_disk(machine, out=False)
    opens_its_own(machine)
    machine.succeed(f"touch {KEPT} {DATA}/kept {GAMES}/kept {' '.join(LOST)}")
    the_person_writes(machine)
    give_to_root(machine)
    machine.succeed(f"systemctl reload {MOUNTS}")
    the_person_writes(machine)
    give_to_root(machine)

    restart(machine, BULK, SPARE)
    data_disk(machine, out=True)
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

    restart(machine, SPARE, BULK)
    data_disk(machine, out=False)
    expect(machine, found=True, path=f"{DATA}/kept", otherwise="left its disk")
    the_person_writes(machine)
    for path in LOST:
        expect(
            machine,
            found=False,
            path=f"{PREVIOUS}{path}",
            otherwise="is still there two reboots later",
        )

    name_the_main_disk(machine)
