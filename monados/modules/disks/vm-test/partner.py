# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    FAST,
    FIRST,
    LARGE,
    LOGS,
    PULLED,
    QUIET,
    READ,
    REPLACES,
    RETURN,
    SMALL,
    SPARE,
    TIMER,
    WAIT,
    aside,
    boot,
    boot_whole,
    changes,
    copy,
    declare,
    ends_whole,
    entry,
    expect,
    healthy,
    install,
    joining,
    md_leg,
    member,
    members,
    node,
    opens,
    partition,
    partitions,
    pull,
    pull_under_writes,
    refused,
    replacing,
    roomy,
    unhealthy,
    whole,
    written,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

LARGE_JOURNAL = 60 * 2048
MIRRORED = {0: "in_sync", 1: "in_sync,write_mostly"}


def sectors_read(machine: QemuMachine, name: str) -> int:
    dm = machine.succeed(f"basename $(readlink -f /dev/mapper/{name})")
    return int(machine.succeed(f"cat /sys/block/{dm.strip()}/stat").split()[2])


def read_from_fast(machine: QemuMachine) -> None:
    names = ("integrity-fast-0", "integrity-fast-1")
    machine.succeed("udevadm settle")
    fast, partner = (sectors_read(machine, name) for name in names)
    machine.succeed(
        f"dd if=/dev/md/fast of=/dev/null bs=1M iflag=direct {QUIET}"
    )
    if sectors_read(machine, names[0]) <= fast:
        message = "a read of the fast data did not reach the fast disk"
        raise AssertionError(message)
    if sectors_read(machine, names[1]) != partner:
        message = "a read of the fast data reached the partner"
        raise AssertionError(message)


def enlarge_journal(machine: QemuMachine) -> None:
    name, device = "integrity-fast-1", partition("b", 4)
    leg = f"/dev/mapper/{name}"
    machine.succeed(
        f"mdadm /dev/md_fast --fail {leg} --remove {leg}",
        f"integritysetup close {name}",
        "integritysetup format --batch-mode --journal-size 64M"
        f" --sector-size 4096 {device}",
        f"integritysetup open {device} {name}",
        f"mdadm /dev/md_fast --add-spare {leg} && echo writemostly"
        f" > /sys/block/md_fast/md/dev-$(basename $(realpath {leg}))/state",
    )
    whole(machine, "fast")
    machine.succeed(f"systemctl restart {RETURN}")
    machine.shutdown()

    boot_whole(machine)
    expect(machine, "fast", MIRRORED)
    sectors = machine.succeed(
        f"dmsetup table {name} | grep -o 'journal_sectors:[0-9]*'"
    )
    if int(sectors.partition(":")[2]) < LARGE_JOURNAL:
        message = f"the leg kept its small journal: {sectors}"
        raise AssertionError(message)


def delay_spare(machine: QemuMachine) -> None:
    name = "integrity-system-3"
    machine.succeed(
        f"mdadm /dev/md/system --remove /dev/mapper/{name}",
        f"integritysetup close {name}",
    )
    unhealthy(machine, f"virtio-d: {name} is not open")
    machine.succeed(f"integritysetup open {partition('d', 2)} {name}")
    unhealthy(machine, f"virtio-d: {name} is not in its array")
    refused(machine, joining("d", "none"), f"{name} was left out of md_system")


def promote(machine: QemuMachine) -> None:
    partitions(machine, "e", n=4, system=SMALL)
    machine.succeed(f"mkfs.vfat -F 32 {partition('e', 1)}")
    for array, number in (("system", 2), ("fast", 3)):
        old, new = (f"integrity-{array}-{n}" for n in (1, 4))
        machine.succeed(
            *member("e", number, new),
            f"mdadm /dev/md/{array} --add /dev/mapper/{new}",
            f"mdadm /dev/md/{array} --replace /dev/mapper/{old}"
            f" --with /dev/mapper/{new}",
        )
        machine.wait_until_succeeds(
            f"grep -q faulty {entry(machine, old)}/state", timeout=WAIT
        )
        machine.succeed(f"mdadm /dev/md/{array} --remove /dev/mapper/{old}")
    spare = "integrity-system-1"
    machine.succeed(f"mdadm /dev/md/system --add-spare /dev/mapper/{spare}")
    machine.succeed(f"echo writemostly > {entry(machine, spare)}/state")


def refill(machine: QemuMachine) -> None:
    pull(machine, "a")
    declare(machine, "a", "e")
    machine.succeed(ends_whole(replacing("a", "e", "none")))
    written(machine, (LOGS[1],))
    expect(machine, "fast", MIRRORED)
    expect(machine, "system", {**MIRRORED, 2: SPARE, 3: SPARE})
    healthy(machine)


def give_back_the_place(machine: QemuMachine) -> None:
    leg = node(machine, "integrity-system-0")
    machine.succeed(f"mdadm /dev/md/system --fail {leg}")
    whole(machine, "system")
    machine.succeed(
        f"mdadm /dev/md/system --remove {leg}",
        "echo away > /persist/away",
        "sync /persist/away",
    )
    machine.shutdown()

    boot(machine)
    healthy(machine)
    expect(machine, "system", {**MIRRORED, 2: SPARE, 3: SPARE})
    machine.succeed(
        f"journalctl --boot --unit={RETURN} --unit={READ}"
        " | grep 'as a spare took its place' >/dev/null",
        f"test ! -e {REPLACES}",
    )


def lose_fast(machine: QemuMachine) -> None:
    pull_under_writes(machine, "a", LOGS)
    whole(machine, "system")
    held = members(machine, "system")
    if (
        "in_sync" not in held["integrity-system-1"]
        or "in_sync" in held.get("integrity-system-0", set())
        or not any("in_sync" in held[f"integrity-system-{n}"] for n in (2, 3))
    ):
        message = f"no spare took the place of the dead disk: {held}"
        raise AssertionError(message)
    unhealthy(machine, "virtio-a: the disk is missing", " is in use")
    machine.shutdown()

    aside(machine, FIRST)
    boot(machine, fast=False)
    machine.wait_for_unit("persist-large.mount")
    machine.wait_until_succeeds(
        "journalctl --boot --unit systemd-cryptsetup@fast"
        " | grep 'md_fast holds 1 of its 2 disks' >/dev/null"
    )
    machine.fail(f"mountpoint -q {FAST}")
    whole(machine, "system")
    written(machine, (LOGS[0], LOGS[2]))
    refill(machine)
    machine.shutdown()


def lose_partner(machine: QemuMachine) -> None:
    aside(machine, PULLED)
    boot(machine, fast=False)
    whole(machine, "system")
    machine.sleep(duration=TIMER)
    for path in (FAST, LARGE):
        machine.fail(f"mountpoint -q {path}")
    machine.fail("grep -q '^md_fast : active' /proc/mdstat")
    machine.shutdown()


def partnered(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)

    boot_whole(machine)
    opens(machine, recovery, partition("b", 3), partition("c", 3))
    expect(machine, "system", {**MIRRORED, 2: SPARE, 3: SPARE})
    expect(machine, "fast", MIRRORED)
    roomy(machine)
    enlarge_journal(machine)
    machine.succeed(f'test -z "$(wipefs {partition("d", 3)})"')
    read_from_fast(machine)
    delay_spare(machine)
    legs = (
        ("integrity-fast-0", partition("a", 3)),
        ("integrity-fast-1", partition("b", 4)),
    )
    places = changes(
        machine,
        tuple((device, SMALL, 64) for _, device in legs),
        ((f"{FAST}/r3", 128),),
    )
    for leg, (other, _), at in zip(legs, reversed(legs), places, strict=True):
        md_leg(machine, leg, other, f"{FAST}/r3", at)
    give_back_the_place(machine)
    lose_fast(machine)


def promoted(
    installer: QemuMachine,
    machine: QemuMachine,
    renewed: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    install(installer, machine, scripts, stick)
    lose_partner(machine)

    copy(installer, machine)
    boot_whole(machine)
    machine.succeed(f"echo kept > {FAST}/promoted", "sync")
    promote(machine)
    machine.shutdown()
    copy(machine, renewed)

    boot_whole(renewed)
    expect(
        renewed,
        "system",
        {0: "in_sync", 4: "in_sync", **dict.fromkeys((1, 2, 3), SPARE)},
    )
    expect(renewed, "fast", {0: "in_sync", 4: "in_sync"})
    renewed.succeed(f"grep -qx kept {FAST}/promoted")
    healthy(renewed)
