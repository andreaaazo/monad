# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    FAST,
    FIRST,
    FULL,
    LOG,
    RENEWED,
    SCRUBS,
    STATUS,
    STOPPED,
    SYSTEM,
    UNPLUGGED,
    UNSCRUBBED,
    WAIT,
    WRITES,
    answers,
    aside,
    at_rest,
    boot,
    changes,
    chunks,
    copy,
    corrupt,
    crowd,
    degrade,
    end_scrub,
    ends_whole,
    expect,
    filling,
    healthy,
    install,
    md_leg,
    never,
    opens,
    partition,
    pull,
    pull_under_writes,
    refused,
    replacing,
    scrub_slowly,
    start,
    unallocated,
    unhealthy,
    whole,
    written,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

STICK = "empty3.qcow2"

DATA = 2500
SHORT = 766
METADATA = "Metadata/RAID1"
UNITS_FAILED = 4


def whole_without_stick(machine: QemuMachine) -> None:
    alone = "test \"$(grep ': not whole$')\" = 'stick: not whole'"
    machine.wait_until_succeeds(f"({STATUS} || true) | {alone}", timeout=WAIT)
    unhealthy(machine, UNPLUGGED)


def btrfs_leg(machine: QemuMachine, leg: str, at: int) -> None:
    digest = machine.succeed(f"sha256sum {FAST}/r3")
    corrupt(machine, partition(leg, 3), at)
    machine.execute(f"btrfs scrub start -B {FAST}")
    stats = machine.succeed(f"btrfs scrub status -R {FAST}")
    fields = dict(
        line.strip().split(": ", 1)
        for line in stats.splitlines()
        if ": " in line
    )
    if (
        int(fields["uncorrectable_errors"]) != 0
        or int(fields["corrected_errors"]) == 0
    ):
        message = f"the scrub of disk {leg} did not repair it: {stats}"
        raise AssertionError(message)
    if machine.succeed(f"sha256sum {FAST}/r3") != digest:
        message = f"a block changed on disk {leg} changed the data"
        raise AssertionError(message)


def mend(machine: QemuMachine, *legs: str) -> None:
    unhealthy(machine, *(f"virtio-{leg} had errors" for leg in legs))
    machine.succeed(
        f"{start(SCRUBS[FAST])} && btrfs device stats --reset {FAST}",
        f"touch {FAST}/mended",
        "sync",
    )
    healthy(machine)


def come_back(machine: QemuMachine) -> None:
    unhealthy(
        machine,
        "fast: not whole\n  /dev/disk/by-id/virtio-b: the disk is missing",
        "md_system misses 1 of its 2 disks\n  /dev/disk/by-id/virtio-b: the",
    )
    machine.succeed("echo 1 > /sys/bus/pci/rescan")
    machine.wait_until_succeeds(f"test -e {partition('b', 3)}")
    unhealthy(
        machine,
        "virtio-b: fast-1 is open on a disk that went away",
        "virtio-b: integrity-system-1 is open on a disk that went away",
    )
    machine.shutdown()
    boot(machine)
    whole(machine, "system")
    expect(machine, "system", dict.fromkeys(range(2), "in_sync"))
    mend(machine, "b: fast-1")
    written(machine)


def fast_set(machine: QemuMachine) -> str:
    uuid = machine.succeed(f"findmnt -no UUID {FAST}").strip()
    return f"/sys/fs/btrfs/{uuid}"


def deploy(machine: QemuMachine, system: str) -> None:
    code, said = machine.execute(
        f"{system}/bin/switch-to-configuration test 2>&1"
    )
    failed = [line for line in said.splitlines() if "ailed" in line]
    if code != UNITS_FAILED or failed != [
        r"Failed to restart boot-esp\x2d0.mount"
    ]:
        message = f"the deploy of a blank disk exits {code}: {said}"
        raise AssertionError(message)


def replace(machine: QemuMachine, recovery: str, deployed: str) -> None:
    command = replacing("a", "c", recovery)
    pull(machine, "a")
    refused(machine, command, "is not a disk of this server")
    mounted = f"findmnt --noheadings --output ID {FAST}"
    before = machine.succeed(mounted)
    deploy(machine, deployed)
    crowd(machine, "sed 1,2d")
    if (room := unallocated(machine, FAST)) >= FULL:
        message = f"the replace meets no full disk: {room} MiB are free"
        raise AssertionError(message)
    machine.succeed(
        "udevadm trigger --action=add --subsystem-match=block --settle",
        f"(while echo >> {FAST}/steady && sync {FAST}/steady; do sleep 0.1;"
        " done) >/dev/null 2>&1 &",
    )
    machine.succeed(ends_whole(command))
    if machine.succeed(mounted) != before:
        message = "the data were unmounted while their disk was replaced"
        raise AssertionError(message)
    healthy(machine)
    answers(machine, UNSCRUBBED, never(SCRUBS[FAST]))


def split_metadata(machine: QemuMachine) -> None:
    scrub_slowly(machine, FAST)
    for _ in range(WRITES):
        if chunks(machine, FAST).count(METADATA) > 1:
            break
        machine.succeed(f"echo >> {FAST}/steady && sync {FAST}/steady")
    end_scrub(machine, FAST)
    if (order := chunks(machine, FAST)).count(METADATA) == 1:
        message = f"no write during a scrub split the metadata: {order}"
        raise AssertionError(message)


def merge_metadata(machine: QemuMachine) -> None:
    extra = chunks(machine, FAST).count(METADATA) - 1
    machine.succeed(*[f"btrfs balance start -mlimit=1 {FAST}"] * extra)


def crossed(machine: QemuMachine, path: str) -> None:
    order = chunks(machine, path)
    room = unallocated(machine, path)
    first = [METADATA, "Data/RAID1", "Data/RAID1"]
    if order[:3] != first or order[-1] != "System/RAID1":
        message = f"the dead disk does not end with its SYSTEM chunk: {order}"
        raise AssertionError(message)
    if order.count(METADATA) != 1:
        message = f"the metadata of the dead disk are split: {order}"
        raise AssertionError(message)
    if room >= SHORT:
        message = f"the replace has room for three chunks more: {room} MiB"
        raise AssertionError(message)


def reduce(machine: QemuMachine, recovery: str) -> None:
    aside(machine, RENEWED)
    boot(machine, fast=False)
    machine.wait_until_succeeds("test -e /dev/mapper/fast-1", timeout=WAIT)
    machine.succeed(
        "grep -q '\\[2/1\\]' /proc/mdstat",
        f"test $(wc -l < {LOG[0]}) -eq {WRITES}",
    )
    machine.fail(f"mountpoint -q {FAST}")
    unhealthy(
        machine,
        f"not mounted at {FAST}\n  "
        "/dev/disk/by-id/virtio-c: fast-0 is not open\n  no full scrub",
    )
    command = replacing("a", "c", recovery)
    refused(machine, command, "a is still in this server")
    pull(machine, "a")
    degrade(machine)
    machine.succeed(
        f"i=0; until ls -d {fast_set(machine)}/allocation/*/single; do"
        f" {filling(f'{FAST}/degraded$i', 64)} || exit; i=$((i + 1)); done",
    )
    machine.succeed(
        f"umount {FAST}",
        "mount --mkdir -o degraded,commit=600 /dev/mapper/fast-1 /held",
    )
    crossed(machine, "/held")
    machine.succeed(ends_whole(command))
    healthy(machine)
    written(machine)
    spread(machine, command)


def spread(machine: QemuMachine, command: str) -> None:
    machine.succeed(
        "umount /held",
        "systemctl restart persist-fast.mount",
        f"btrfs balance start --force -sconvert=single {FAST}",
    )
    crowd(machine, "tail -n 1")
    at_rest(machine)
    refused(machine, command, "2 GiB unallocated on each disk", STOPPED)
    unhealthy(machine, "its system has one copy")
    machine.succeed(
        f"rm {FAST}/full* {FAST}/r3",
        f"btrfs balance start -dusage=90 {FAST}",
        ends_whole(command),
    )
    healthy(machine)
    written(machine)


def corrupted(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)

    boot(machine)
    machine.succeed("grep -q '^md_system : active raid1' /proc/mdstat")
    opens(machine, recovery, partition("a", 3), partition("b", 3))
    system, data_a, data_b = changes(
        machine,
        (
            (partition("a", 2), SYSTEM, 128),
            (partition("a", 3), DATA, 32),
            (partition("b", 3), DATA, 32),
        ),
        (("/persist/r3", 600), (f"{FAST}/r3", 1024)),
    )
    legs = [
        (f"integrity-system-{n}", partition(s, 2)) for n, s in enumerate("ab")
    ]
    for leg, (other, _) in zip(legs, reversed(legs), strict=True):
        md_leg(machine, leg, other, "/persist/r3", system)
    answers(
        machine,
        UNSCRUBBED,
        "system: whole, but /dev/disk/by-id/virtio-a and"
        " /dev/disk/by-id/virtio-b gave blocks that did not read,",
    )
    btrfs_leg(machine, "a", data_a)
    btrfs_leg(machine, "b", data_b)
    mend(machine, "a: fast-0", "b: fast-1")


def replaced(
    installer: QemuMachine,
    machine: QemuMachine,
    replacement: tuple[QemuMachine, str],
    scripts: tuple[str, str],
    stick: str,
) -> None:
    renewed, deployed = replacement
    recovery = install(installer, machine, scripts, stick)

    boot(machine)
    machine.succeed(
        filling("/persist/r3", 600), filling(f"{FAST}/r3", 1024), "sync"
    )
    pull_under_writes(machine, "b")
    come_back(machine)
    refused(machine, replacing("b", "a", recovery), "b is still declared")
    replace(machine, recovery, deployed)
    machine.shutdown()
    (machine.state_dir / FIRST).unlink()
    copy(machine, renewed)

    moved = aside(renewed, STICK)
    boot(renewed, typed=recovery)
    written(renewed)
    renewed.wait_until_succeeds("mountpoint -q /boot/esp-0", timeout=WAIT)
    whole_without_stick(renewed)
    split_metadata(renewed)
    merge_metadata(renewed)
    renewed.succeed(f"btrfs balance start --force -s {FAST}")
    renewed.shutdown()
    moved.rename(renewed.state_dir / STICK)

    reduce(renewed, recovery)
