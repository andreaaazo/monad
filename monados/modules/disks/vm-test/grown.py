# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    FAST,
    RENEWED,
    REPLACES,
    RESUME,
    STOPPED,
    WAIT,
    aside,
    at_rest,
    boot,
    crowd,
    degrade,
    expect,
    filling,
    healthy,
    install,
    joining,
    opens,
    partition,
    refused,
    replacing,
    unhealthy,
    until,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine


def goes_on_with_a_closed_leg(machine: QemuMachine) -> None:
    at_rest(machine)
    disk = "/dev/disk/by-id/virtio-"
    start = machine.succeed(
        f"blkid --match-tag PARTUUID --output value {disk}c-part1"
    ).strip()
    machine.succeed(
        f"umount {FAST}",
        "systemctl stop unlock-fast-2.service",
        f"""echo '{{"new":"{disk}c","old":"{disk}z","start":"{start}"}}'"""
        f" > {REPLACES}",
        f"systemctl start {RESUME}",
    )
    machine.wait_until_succeeds(f"test ! -e {REPLACES}", timeout=WAIT)
    healthy(machine)


def resume(machine: QemuMachine, recovery: str) -> None:
    command = replacing("z", "c", recovery)
    for leg in ("fast-0", "fast-1"):
        machine.wait_until_succeeds(f"test -e /dev/mapper/{leg}", timeout=WAIT)
    degrade(machine)
    crowd(machine, "awk 'NR % 2'")
    machine.succeed(f"umount {FAST}")
    refused(machine, command, "the btrfs has no room for the copy", STOPPED)
    machine.succeed(
        "rm $(ls -v /run/monad-disks/fast/@fast/full* | tail -n 2)",
        "btrfs balance start -dusage=90 /run/monad-disks/fast",
        until(
            command,
            "btrfs replace status -1 /run/monad-disks/fast"
            ' | grep "^[1-9].*% done" >/dev/null',
        ),
    )
    machine.crash()
    boot(machine, fast=False)
    healthy(machine)
    machine.succeed(
        "dmesg | grep 'continuing dev_replace' >/dev/null",
        f"test ! -e {REPLACES}",
    )
    order = machine.succeed(
        f"journalctl --boot --output=cat --unit={RESUME}"
        " --unit=persist-fast.mount | grep --only-matching --extended-regexp"
        f" 'umount /run/monad-disks/fast|Mounted {FAST}'"
    )
    if order.index("Mounted") < order.rindex("umount"):
        message = f"the data opened before their copies ended: {order}"
        raise AssertionError(message)
    goes_on_with_a_closed_leg(machine)


def header(machine: QemuMachine, serial: str) -> str:
    return machine.succeed(
        f"cryptsetup luksDump {partition(serial, 3)}"
        " | grep -E 'cipher:|sector:|Flags:'"
    )


def hold_updates_back(machine: QemuMachine, disk: str) -> None:
    joins = f"monad-disks join {disk}"
    asks = "pgrep systemd-ask-pas"
    update = "/run/current-system/bin/switch-to-configuration check 2>&1"
    machine.succeed(
        f"sleep infinity | script --quiet --command '{joins}' /dev/null >&2 &"
        f" timeout {WAIT.seconds} sh -c 'until {asks}; do sleep 0.01; done'"
    )
    refused(machine, update, f"({joins}) changes the disks", 1)
    refused(machine, f"{joins} 2>&1", f"({joins}) runs. Wait for its end")
    machine.succeed(
        "pkill monad-disks",
        "while pgrep monad-disks; do sleep 0.01; done",
        update,
    )


def grow(machine: QemuMachine, recovery: str) -> None:
    disk = "/dev/disk/by-id/virtio-c"
    unhealthy(machine, "virtio-c: fast-2 is not open")
    hold_updates_back(machine, disk)
    refused(
        machine,
        joining("c", "wrong"),
        "does not open the system of this server",
    )
    machine.succeed(
        f'test -z "$(wipefs {disk})"',
        until(joining("c", recovery), "test -e /dev/mapper/fast-2")
        + "; pkill monad-disks; wait $! || true",
    )
    wipe = f"sudo wipefs --all {disk}-part1 {disk}-part2 {disk}-part3 {disk}"
    refused(machine, joining("c", "wrong"), f"run {wipe}, then try again")

    machine.succeed(
        wipe,
        "sync",
        until(
            joining("c", recovery), 'dmesg | grep "balance: start" >/dev/null'
        ),
    )
    machine.crash()
    boot(machine)
    machine.wait_until_succeeds(
        "dmesg | grep 'balance: resume -d'", timeout=WAIT
    )
    unhealthy(machine, "its metadata is raid1, not raid1c3: run monad-disks")
    machine.wait_until_succeeds(f"monad-disks join {disk}", timeout=WAIT)
    healthy(machine)


def move(source: QemuMachine, target: QemuMachine) -> None:
    source.shutdown()
    for image in source.state_dir.glob("empty*.qcow2"):
        image.rename(target.state_dir / image.name)


def start_from_before(machine: QemuMachine, before: QemuMachine) -> None:
    move(machine, before)
    boot(before, fast=False)
    expect(before, "system", dict.fromkeys(range(2), "in_sync"))
    before.fail("test -e /dev/mapper/fast-2")
    unhealthy(
        before,
        f"not mounted at {FAST}",
        "md_system misses 1 of its 3 disks",
    )
    before.succeed("touch /persist/before")
    move(before, machine)
    boot(machine)
    machine.succeed("test -e /persist/before")
    healthy(machine)


def grown(
    installer: QemuMachine,
    before: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)

    boot(machine)
    machine.succeed(filling(f"{FAST}/grown", 1024))
    digest = machine.succeed(f"sha256sum {FAST}/grown")
    grow(machine, recovery)
    if machine.succeed(f"sha256sum {FAST}/grown") != digest:
        message = "the data changed while a disk joined them"
        raise AssertionError(message)
    expect(machine, "system", dict.fromkeys(range(3), "in_sync"))
    machine.succeed(
        f"btrfs device usage {FAST} | grep -A3 'ID: 3$'"
        " | grep Data,RAID1: >/dev/null"
    )
    opens(machine, recovery, partition("c", 3))
    if header(machine, "c") != header(machine, "a"):
        message = "the disk that joined is not encrypted as the first one"
        raise AssertionError(message)
    start_from_before(machine, before)
    machine.shutdown()

    aside(machine, RENEWED)
    boot(machine, fast=False)
    resume(machine, recovery)
    if machine.succeed(f"sha256sum {FAST}/grown") != digest:
        message = "the data changed while a disk of theirs was replaced"
        raise AssertionError(message)
    expect(machine, "system", dict.fromkeys(range(3), "in_sync"))
