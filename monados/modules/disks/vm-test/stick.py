# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    DERIVATION,
    QUIET,
    TRY,
    UNPLUGGED,
    UNSCRUBBED,
    WAIT,
    answers,
    aside,
    asked,
    boot,
    greets,
    healthy,
    install,
    opens,
    refused,
    start,
    unhealthy,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

BROKEN = "empty1.qcow2"
SHOP = "/dev/disk/by-id/usb-QEMU_QEMU_HARDDISK_shop-0:0"


def making(recovery: str) -> str:
    asks = (
        f'timeout {WAIT.seconds} sh -c \'until grep -q "Type erase" /run/asks'
    )
    return (
        f"rm --force /run/asks; (echo {recovery}; {asks}; do sleep 0.1; done'"
        " && echo erase) | script --quiet --return --flush --command"
        f" 'monad-disks stick {SHOP}' /run/asks"
    )


def lose_stick(machine: QemuMachine) -> None:
    aside(machine, BROKEN)
    with (machine.state_dir / "shop").open("wb") as image:
        image.truncate(64 << 20)


def refuse_sticks(machine: QemuMachine, recovery: str, stick: str) -> None:
    unhealthy(machine, UNPLUGGED)
    machine.fail(start(TRY))
    machine.succeed(
        f"mkfs.vfat -I -n HOLIDAYS {SHOP}",
        "truncate --size 8M /run/older",
        f"sgdisk --new=1:0:+1M --partition-guid=1:{stick} /run/older",
        "losetup --partscan /dev/loop7 /run/older",
        "udevadm settle",
    )
    makes = f"stick {SHOP}"
    another = "/dev/loop7p1 is on another key stick of this server"
    refused(machine, asked(makes, recovery), another)
    machine.succeed("losetup --detach /dev/loop7", "udevadm settle")
    wrong = "the passphrase does not open the system of this server"
    refused(machine, asked(makes, "wrong"), wrong)
    machine.succeed(
        f"blkid --cache-file /dev/null --match-token LABEL=HOLIDAYS {SHOP}"
    )


def make_stick(machine: QemuMachine, recovery: str) -> None:
    machine.succeed(making(recovery), "grep HOLIDAYS /run/asks")
    opens(machine, recovery, "/dev/md/system")
    kept = DERIVATION.findall(
        machine.succeed("cryptsetup luksDump /dev/md/system")
    )
    if kept != ["pbkdf2", "argon2id", "argon2id"]:
        message = f"the older key, the passphrase and a new key, not {kept}"
        raise AssertionError(message)
    machine.shutdown()


def start_alone(machine: QemuMachine) -> None:
    boot(machine)
    healthy(machine)
    each_month = f", and {TRY} tries it each month\n"
    answers(machine, UNSCRUBBED, "stick: whole\n", each_month)
    left = "nothing was written: this stick opens the system already"
    refused(machine, asked(f"stick {SHOP}", "none"), left, 0)
    machine.succeed("rm /var/lib/monad-disks/stick.json", start(TRY))
    answers(machine, UNSCRUBBED, "stick: whole\n", each_month)


def try_a_dead_stick(machine: QemuMachine, stick: str) -> None:
    machine.succeed(
        f"dd if=/dev/urandom of=/dev/disk/by-partuuid/{stick} bs=4096 count=1"
        f" conv=fsync {QUIET}"
    )
    machine.fail(start(TRY))
    dead = " it did not open the system: before the next restart, run sudo"
    unhealthy(machine, "stick: not whole\n  on ", dead)
    greets(machine, "stick: not whole\n  on ")


def made_again(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)
    lose_stick(machine)
    boot(machine, typed=recovery)
    refuse_sticks(machine, recovery, stick)
    make_stick(machine, recovery)
    start_alone(machine)
    try_a_dead_stick(machine, stick)
