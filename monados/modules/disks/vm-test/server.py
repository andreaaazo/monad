# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
import shutil
import time
from contextlib import suppress
from itertools import starmap
from queue import Empty
from typing import TYPE_CHECKING, Any

if TYPE_CHECKING:
    from pathlib import Path

    from test_driver.machine import QemuMachine

FIRST = "empty0.qcow2"
PULLED = "empty1.qcow2"
RENEWED = "empty2.qcow2"
STICK = "empty3.qcow2"
BROKEN = "empty1.qcow2"
SHOP = "/dev/disk/by-id/usb-QEMU_QEMU_HARDDISK_shop-0:0"

KEY = "/persist/keys/fast.key"
FAST = "/persist/fast"
LARGE = "/persist/large"
WRITES = 200
STARTS = 6
SYSTEM = 1536
DATA = 2500
SMALL = 512
FULL = 16
SHORT = 766
ROOM = 1024
MUTE = {"bps_rd": 1, "bps_rd_max": 24 << 20}
METADATA = "Metadata/RAID1"
LOG = ("/persist/r2", f"{FAST}/r2")
LOOK = "look /dev/disk/by-id/virtio-a"
WRITE = LOOK.replace(" ", " --write ", 1)
LOGS = (*LOG, f"{LARGE}/r2")
MIRRORED = {0: "in_sync", 1: "in_sync,write_mostly"}
SPARE = "write_mostly,spare"
REFUSED = 65
STOPPED = 70
UNREAD = 74
UNSCRUBBED = 3
UNITS_FAILED = 4
QUIET = "status=none"
SLOW = dt.timedelta(seconds=45)
SLOWLY = 8 << 20
ASLEEP = 70
TIMER = dt.timedelta(seconds=45)
WAIT = dt.timedelta(minutes=5)
PROMPT = dt.timedelta(minutes=2)
CUT = r"(?:\[ *\d+\.\d{6}\] .*?)?"
QUERY = CUT.join("Starting password query on /dev/ttyS0")
RECENT = 4000
STATUS = "runuser --user nobody -- monad-disks status"
ENTER = "echo exit | script --quiet --command 'login -f root' /dev/null"
WAITING = "monad-disks: waiting up to 90 seconds for"
RAN = "/run/monad-disks-ran"
APART = "/var/lib/monad-disks/apart"
RETURN = "monad-disks-return.service"
READ = "monad-disks-read.service"
TRY = "monad-disks-try-stick.service"
UNPLUGGED = "stick: not whole\n  it is not plugged in, or does not read"
STRAYED = f" is not in its array: run sudo systemctl restart {RETURN}"

BARRED = "  they stay closed while one of their disks is set aside\n"
KEPT = (
    "  each copy of these files is kept: one was used without the other, so"
    " each may hold files that the other lacks\n"
)
LATER = (
    "  /dev/disk/by-id/virtio-a was written after the disk in use, if the clock"
    " was right: its files may be newer\n"
)
NEWER = (
    "  /dev/disk/by-id/virtio-a looked newer than the disk in use at an earlier"
    " start: its files may be newer\n"
)
SILENT = (
    " is not in its array, for its disk gave no answer at the last start:"
    f" run sudo systemctl restart {RETURN}"
)
TWO = {0: "in_sync", 2: "in_sync"}
TAKEN = {**TWO, 3: "in_sync,write_mostly"}
LAYOUT = "/etc/monad-disks/layout.json"
SCRUBS = {
    path: f"btrfs-scrub@{name}.service"
    for path, name in (
        ("/", "-"),
        (FAST, "persist-fast"),
        (LARGE, "persist-large"),
    )
}
CHECKS = {
    array: f"monad-disks-md-check@md_{array}.service"
    for array in ("system", "fast")
}
DERIVATION = re.compile(r"PBKDF: +(\S+)")
RECOVERY = re.compile(r"Recovery passphrase[^:]*: ([a-z-]+)")


def formatted(installer: QemuMachine, script: str) -> str:
    found = RECOVERY.search(installer.succeed(f"IN_DISKO_TEST=1 {script}"))
    if found is None:
        message = "the format printed no recovery passphrase"
        raise AssertionError(message)
    return found.group(1)


def install(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> str:
    installer.start()
    installer.succeed(
        f"sgdisk --new=1:0:+1M --partition-guid=1:{stick}"
        " /dev/disk/by-id/virtio-stick",
        "udevadm settle",
        f"dd if=/dev/urandom of=/dev/disk/by-partuuid/{stick}"
        f" bs=1M count=1 {QUIET}",
    )
    script, again = scripts
    recovery = formatted(installer, script)
    kept = ("/mnt/persist/formatted", f"/mnt{FAST}/formatted")
    installer.succeed(*(f"echo once > {path}" for path in kept), "sync")
    if formatted(installer, again) != recovery:
        message = "a second format made another recovery passphrase"
        raise AssertionError(message)
    installer.succeed(*(f"grep -qx once {path}" for path in kept))
    installer.shutdown()
    copy(installer, machine)
    return recovery


def copy(source: QemuMachine, target: QemuMachine) -> None:
    for image in source.state_dir.glob("empty*.qcow2"):
        shutil.copyfile(image, target.state_dir / image.name)


def opens(machine: QemuMachine, recovery: str, *devices: str) -> None:
    machine.succeed(
        *(
            f"echo -n {recovery} | cryptsetup open --test-passphrase"
            f" --key-file=- {device}"
            for device in devices
        )
    )


def asks(machine: QemuMachine) -> None:
    said, end = "", time.monotonic() + PROMPT.total_seconds()
    with machine.nested("waiting for the server to ask for its passphrase"):
        while not re.search(QUERY, said):
            if time.monotonic() > end:
                message = "the server never asked for its passphrase"
                raise AssertionError(message)
            with suppress(Empty):
                said = (said + machine.last_lines.get(timeout=1))[-RECENT:]


def boot(
    machine: QemuMachine, *, typed: str | None = None, fast: bool = True
) -> None:
    machine.start()
    if typed is not None:
        asks(machine)
        machine.send_console(f"{typed}\n")
    machine.wait_for_unit("multi-user.target")
    if fast:
        machine.wait_for_unit("persist-fast.mount")


def aside(machine: QemuMachine, image: str) -> Path:
    moved = machine.state_dir / f"{image}.aside"
    (machine.state_dir / image).rename(moved)
    return moved


def partition(serial: str, number: int) -> str:
    return f"/dev/disk/by-id/virtio-{serial}-part{number}"


def partitions(
    machine: QemuMachine, serial: str, *, n: int = 1, system: int = SYSTEM
) -> None:
    machine.succeed(
        "sgdisk --align-end"
        f" --new=1:0:+4096M --typecode=1:EF00 --change-name=1:esp-{n}"
        f" --new=2:0:+{system}M --change-name=2:system-{n}"
        f" --new=3:0:0 --change-name=3:data-{n}"
        f" /dev/disk/by-id/virtio-{serial}",
        "udevadm settle",
    )


def member(serial: str, number: int, name: str) -> tuple[str, str]:
    device = partition(serial, number)
    return (
        f"integritysetup format --batch-mode --sector-size 4096 {device}",
        f"integritysetup open --allow-discards {device} {name}",
    )


def hashes(machine: QemuMachine, device: str, mebibytes: int) -> list[str]:
    return machine.succeed(
        f"dd if={device} bs=1M count={mebibytes} iflag=direct {QUIET}"
        f" | for i in $(seq {mebibytes}); do head -c 1048576 | md5sum; done"
    ).splitlines()


def written_at(before: list[str], after: list[str], skip: int) -> int:
    runs: list[list[int]] = []
    for i in range(skip, len(after)):
        if before[i] == after[i]:
            continue
        if runs and runs[-1][-1] == i - 1:
            runs[-1].append(i)
        else:
            runs.append([i])
    if not runs:
        message = "the test data changed no block of the partition"
        raise AssertionError(message)
    longest = max(runs, key=len)
    return longest[len(longest) // 2]


def corrupt(machine: QemuMachine, device: str, at: int) -> None:
    machine.succeed(
        f"dd if=/dev/urandom of={device} bs=64K seek={at * 16 + 8} count=1"
        f" oflag=direct conv=notrunc {QUIET}",
        "echo 3 > /proc/sys/vm/drop_caches",
    )


def mismatches(machine: QemuMachine, name: str) -> int:
    fields = machine.succeed(f"dmsetup status {name}").split()
    return int(fields[fields.index("integrity") + 1])


def members(machine: QemuMachine, array: str) -> dict[str, set[str]]:
    lines = machine.succeed(
        f"for i in /sys/block/md_{array}/md/dev-*; do"
        " echo $(cat /sys/class/block/${i##*/dev-}/dm/name) $(cat $i/state);"
        " done"
    ).splitlines()
    return {
        name: set(state.split(","))
        for name, state in (line.split() for line in lines)
    }


def entry(machine: QemuMachine, name: str) -> str:
    dm = machine.succeed(f"basename $(readlink -f /dev/mapper/{name})")
    return f"/sys/block/md_{name.split('-')[1]}/md/dev-{dm.strip()}"


def whole(machine: QemuMachine, array: str) -> None:
    state = f"/sys/block/md_{array}/md"
    machine.wait_until_succeeds(
        f"grep -qx 0 {state}/degraded && grep -qx idle {state}/sync_action",
        timeout=WAIT,
    )


def whole_without_stick(machine: QemuMachine) -> None:
    alone = "test \"$(grep ': not whole$')\" = 'stick: not whole'"
    machine.wait_until_succeeds(f"({STATUS} || true) | {alone}", timeout=WAIT)
    unhealthy(machine, UNPLUGGED)


def ends_whole(command: str) -> str:
    return f"{command} || test $? -eq {UNSCRUBBED}"


def healthy(machine: QemuMachine) -> None:
    machine.wait_until_succeeds(ends_whole(STATUS), timeout=WAIT)


def answers(machine: QemuMachine, expected: int, *lines: str) -> None:
    code, said = machine.execute(STATUS)
    if code != expected or not all(line in said for line in lines):
        message = f"status exits {code}, not {expected} with {lines}: {said}"
        raise AssertionError(message)


def greets(machine: QemuMachine, told: str) -> None:
    said = machine.succeed(ENTER).replace("\r", "")
    if told not in said or said.count("whole") != told.count("whole"):
        message = f"who enters reads {said!r}, not {told!r}"
        raise AssertionError(message)


def unhealthy(machine: QemuMachine, *faults: str) -> None:
    answers(machine, 1, *faults)


def md_leg(
    machine: QemuMachine, leg: tuple[str, str], other: str, path: str, at: int
) -> None:
    name, device = leg
    array = name.split("-")[1]
    held = members(machine, array)
    entries = {each: entry(machine, each) for each in (name, other)}
    before = mismatches(machine, name)
    digest = machine.succeed(f"sha256sum {path}")
    corrupt(machine, device, at)
    machine.succeed(
        f"echo -writemostly > {entries[name]}/state",
        f"echo writemostly > {entries[other]}/state",
        f"dd if=/dev/md/{array} of=/dev/null bs=1M iflag=direct {QUIET}",
        *(
            f"echo {'' if 'write_mostly' in held[each] else '-'}writemostly"
            f" > {state}/state"
            for each, state in entries.items()
        ),
        "echo 3 > /proc/sys/vm/drop_caches",
    )
    if mismatches(machine, name) <= before:
        message = f"no read of {name} met its corrupted block"
        raise AssertionError(message)
    if machine.succeed(f"sha256sum {path}") != digest:
        message = f"a block changed under {name} changed the data"
        raise AssertionError(message)
    if members(machine, array) != held:
        message = f"a block changed under {name} changed {array}'s members"
        raise AssertionError(message)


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


def written(machine: QemuMachine, log: tuple[str, ...] = LOG) -> None:
    expected = "".join(f"{i}\n" for i in range(1, WRITES + 1))
    for path in log:
        if machine.succeed(f"cat {path}") != expected:
            message = f"a synced write to {path} is lost"
            raise AssertionError(message)


def pull(machine: QemuMachine, serial: str) -> None:
    disk = f"/dev/disk/by-id/virtio-{serial}"
    machine.succeed(
        f"echo 1 > /sys/block/$(basename $(realpath {disk}))/device/../remove"
    )
    machine.wait_until_fails(f"test -e {disk}")


def pull_under_writes(
    machine: QemuMachine, serial: str, log: tuple[str, ...] = LOG
) -> None:
    writes = " && ".join(f"echo $i >> {path} && sync {path}" for path in log)
    machine.succeed(
        f"(for i in $(seq 1 {WRITES}); do {writes} || exit 1; done;"
        " touch /run/written) >/dev/null 2>&1 &"
    )
    machine.wait_until_succeeds(f"test $(wc -l < {log[0]}) -ge {WRITES // 4}")
    pull(machine, serial)
    machine.wait_until_succeeds("test -e /run/written", timeout=WAIT)
    machine.succeed(f"mountpoint -q {FAST}")
    written(machine, log)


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


def filling(path: str, size: int) -> str:
    return (
        f"dd if=/dev/urandom of={path} bs=1M count={size} oflag=direct {QUIET}"
    )


def crowd(machine: QemuMachine, dropped: str) -> None:
    machine.succeed(
        f"mount -o remount,commit=600 {FAST}",
        f"i=0; while {filling(f'{FAST}/full$i', 32)}; do i=$((i + 1)); done;"
        " sync",
        f"rm $(ls -v {FAST}/full* | {dropped})",
        f"btrfs filesystem sync {FAST}",
    )


def unallocated(machine: QemuMachine, path: str) -> int:
    return int(
        machine.succeed(
            f"btrfs device usage -b {path}"
            " | sed -n '/, ID: 2$/,/Unallocated/s/.*Unallocated: *//p'"
        )
    ) // (1 << 20)


def chunks(machine: QemuMachine, path: str) -> list[str]:
    return machine.succeed(
        f"btrfs inspect-internal list-chunks --raw {path}"
        " | awk '$1 == 1 { print $3 }'"
    ).split()


def scrub_slowly(machine: QemuMachine, path: str) -> None:
    machine.succeed(f"btrfs scrub start --limit 1M {path} >&2")


def end_scrub(machine: QemuMachine, path: str) -> None:
    limits = "/sys/fs/btrfs/*/devinfo/*/scrub_speed_max"
    machine.succeed(f"btrfs scrub cancel {path}")
    machine.wait_until_succeeds(f'test "$(sort --unique {limits})" = 0')


def degrade(machine: QemuMachine) -> None:
    machine.succeed(f"mount -o degraded,subvol=@fast /dev/mapper/fast-1 {FAST}")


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
    for leg in ("fast-0", "fast-1", "fast-2"):
        machine.wait_until_succeeds(f"test -e /dev/mapper/{leg}", timeout=WAIT)
    machine.succeed(
        ends_whole(command), "dmesg | grep 'continuing dev_replace' >/dev/null"
    )
    healthy(machine)


def changes(
    machine: QemuMachine,
    legs: tuple[tuple[str, int, int], ...],
    files: tuple[tuple[str, int], ...],
) -> list[int]:
    before = [hashes(machine, leg, size) for leg, size, _ in legs]
    machine.succeed(
        *starmap(filling, files),
        "sync",
    )
    return [
        written_at(old, hashes(machine, leg, size), skip)
        for old, (leg, size, skip) in zip(before, legs, strict=True)
    ]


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


def asked(command: str, typed: str) -> str:
    return (
        f"echo {typed} | script --quiet --return --command"
        f" 'monad-disks {command}' /dev/null"
    )


def joining(serial: str, typed: str) -> str:
    return asked(f"join /dev/disk/by-id/virtio-{serial}", typed)


def replacing(old: str, new: str, typed: str) -> str:
    disk = "/dev/disk/by-id/virtio-"
    return asked(f"replace {disk}{old} {disk}{new}", typed)


def declare(machine: QemuMachine, old: str, new: str) -> None:
    machine.succeed(
        f"sed 's/virtio-{old}/virtio-{new}/g' {LAYOUT} > /run/layout.json",
        f"mount --bind /run/layout.json $(realpath {LAYOUT})",
        f"sed 's/virtio-{old}/virtio-{new}/g' /etc/fstab > /run/fstab",
        "mount --bind /run/fstab $(realpath /etc/fstab)",
    )


def until(command: str, condition: str) -> str:
    return (
        f"({command}) >&2 & timeout {WAIT.seconds} sh -c"
        f" 'until {condition}; do sleep 0.01; done'"
    )


def refused(
    machine: QemuMachine, command: str, reason: str, expected: int = REFUSED
) -> None:
    code, said = machine.execute(command)
    if code != expected or reason not in said:
        message = f"it exits {code}, not {expected} with {reason}: {said}"
        raise AssertionError(message)


def unreadable(machine: QemuMachine, disk: str, again: str) -> None:
    formats = "/dev/disk/by-id/virtio-a"
    good = machine.succeed(f"realpath {disk} {formats}").split()
    blocks = 64 * 256
    machine.succeed(
        "echo -n kept | cryptsetup luksFormat --batch-mode --pbkdf pbkdf2"
        f" --pbkdf-force-iterations 1000 {disk} -",
        "udevadm settle",
        f"dmsetup create bad --table '0 {blocks * 8} dust {good[0]} 0 4096'",
        "dmsetup message bad 0 enable",
        f"ln --symbolic --force $(realpath /dev/mapper/bad) {disk}",
        f"ln --symbolic --force $(realpath /dev/mapper/bad) {formats}",
    )
    for block in (blocks - 1, 1):
        machine.succeed(
            "dmsetup message bad 0 clearbadblocks",
            f"dmsetup message bad 0 addbadblock {block}",
            "echo 3 > /proc/sys/vm/drop_caches",
            f'test -z "$(wipefs --noheadings {disk})"',
        )
        refused(machine, f"monad-disks join {disk} 2>&1", "does not read")
        refused(machine, f"{again} 2>&1", "does not read", UNREAD)
    machine.fail(f"cryptsetup isLuks {disk}")
    machine.succeed(
        f"dd if={disk} bs=16K skip=1 count=1 {QUIET} | grep -a SKUL >/dev/null",
        "dmsetup message bad 0 clearbadblocks",
    )
    opens(machine, "kept", disk)
    machine.succeed("dmsetup suspend bad")
    refused(machine, f"monad-disk-readable {disk} 2>&1", "no answer", UNREAD)
    machine.succeed(
        "dmsetup resume bad",
        f"blkdiscard --force --zeroout {disk}",
        f"monad-disk-readable {disk}",
        "dmsetup remove bad",
        f"ln --symbolic --force {good[0]} {disk}",
        f"ln --symbolic --force {good[1]} {formats}",
    )


def join(machine: QemuMachine, again: str) -> None:
    disk = "/dev/disk/by-id/virtio-b"
    refused(machine, joining("stick", "wrong"), "is not a disk of this server")
    machine.succeed("systemctl start --no-block /boot/esp-1")
    machine.fail(
        f"monad-disks join {disk} & timeout 60 sh -c 'until"
        " test -e /dev/mapper/integrity-fast-1; do sleep 0.01; done';"
        " kill $!; wait $!"
    )
    touched = (
        "journalctl --boot --output=cat --unit=/boot/esp-1 --unit=$("
        f"systemd-escape --path --template=systemd-fsck@.service {disk}-part1)"
        " | grep -E 'Starting|Mounting'"
    )
    machine.fail(touched)
    wipe = f"sudo wipefs --all {disk}-part1 {disk}-part2 {disk}-part3 {disk}"
    refused(machine, joining("b", "wrong"), f"run {wipe}, then try again")
    machine.succeed("systemctl start /boot/esp-1", touched)
    wipe = f"sudo umount /boot/esp-1 && {wipe}"
    refused(machine, joining("b", "wrong"), f"run {wipe}, then try again")
    machine.succeed(
        "mountpoint -q /boot/esp-1",
        wipe,
        f"monad-disks join {disk}",
        "umount /boot/esp-1",
        f"monad-disks join {disk}",
        "mountpoint -q /boot/esp-1",
    )
    for array in ("system", "fast"):
        whole(machine, array)
    spare = "/dev/disk/by-id/virtio-c"
    unreadable(machine, spare, again)
    machine.succeed(f"dmsetup create held --table '0 8 linear {spare} 0'")
    refused(machine, joining("c", "wrong"), "is in use")
    machine.succeed(
        "dmsetup remove held",
        f"env --ignore-environment $(command -v monad-disks) join {spare}",
    )
    expect(machine, "system", {0: "in_sync", 1: "in_sync", 2: SPARE})
    expect(machine, "fast", {0: "in_sync", 1: "in_sync"})
    machine.succeed(f"grep -qx kept {FAST}/joined")


def joined(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    install(installer, machine, scripts, stick)

    boot(machine)
    machine.succeed(
        "echo kept > /persist/joined",
        f"echo kept > {FAST}/joined",
        "sync",
    )
    unhealthy(
        machine,
        "virtio-b: integrity-fast-1 is not open",
        "virtio-b: integrity-system-1 is not open",
    )
    join(machine, scripts[1])
    healthy(machine)
    machine.shutdown()

    for image in (FIRST, RENEWED):
        (machine.state_dir / image).unlink()
    boot(machine, fast=False)
    machine.sleep(duration=TIMER)
    machine.succeed(
        "grep -A1 '^md_system : active' /proc/mdstat"
        " | grep '\\[2/1\\]' >/dev/null",
        "grep -qx kept /persist/joined",
    )
    machine.fail(f"mountpoint -q {FAST}")
    machine.fail("grep -q '^md_fast : active' /proc/mdstat")
    unhealthy(
        machine,
        "md_fast does not run\n  "
        "/dev/disk/by-id/virtio-a: integrity-fast-0 is not open\n  no full",
        "md_system misses 1 of its 2 disks",
        "virtio-a: integrity-system-0 is not open",
    )
    machine.succeed(f"{replacing('z', 'a', 'none')} || test $? -eq 1")
    for array in ("system", "fast"):
        whole(machine, array)
    machine.succeed(f"grep -qx kept {FAST}/joined")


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


def true_keys(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)

    boot_whole(machine)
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


def expect(machine: QemuMachine, array: str, roles: dict[int, str]) -> None:
    expected = {
        f"integrity-{array}-{n}": set(state.split(","))
        for n, state in roles.items()
    }
    found = members(machine, array)
    if found != expected:
        message = f"{array} holds {found}, not {expected}"
        raise AssertionError(message)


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


def boot_whole(machine: QemuMachine) -> None:
    boot(machine)
    machine.wait_for_unit("persist-large.mount")
    for array in ("system", "fast"):
        whole(machine, array)
    healthy(machine)


def refill(machine: QemuMachine) -> None:
    pull(machine, "a")
    declare(machine, "a", "e")
    machine.succeed(ends_whole(replacing("a", "e", "none")))
    written(machine, (LOGS[1],))
    expect(machine, "fast", MIRRORED)
    expect(machine, "system", {**MIRRORED, 2: SPARE, 3: SPARE})
    healthy(machine)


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


def start(unit: str) -> str:
    return f"systemctl start --wait {unit}"


def never(unit: str) -> str:
    kind = "check" if unit in CHECKS.values() else "scrub"
    return (
        f"no full {kind} of its disks yet:"
        f" run sudo systemctl start --no-block {unit}"
    )


def cut(unit: str) -> str:
    return f" was cut: run sudo systemctl start --no-block {unit}"


def count_repairs(machine: QemuMachine) -> None:
    leg, unit = "integrity-fast-1", CHECKS["fast"]
    (at,) = changes(
        machine,
        ((partition("b", 4), SMALL, 64),),
        ((f"{FAST}/r3", 128),),
    )
    before = mismatches(machine, leg)
    corrupt(machine, partition("b", 4), at)
    machine.succeed(start(unit))
    met = mismatches(machine, leg)
    if met == before:
        message = "no check read the corrupted block of the partner"
        raise AssertionError(message)
    answers(machine, 0, f"by {unit}, which met ")
    machine.succeed(start(unit))
    if mismatches(machine, leg) != met:
        message = "the check did not write the corrupted block again"
        raise AssertionError(message)


def cut_checks(machine: QemuMachine) -> None:
    unit, state = CHECKS["fast"], "/sys/block/md_fast/md"
    for stop in (
        f"systemctl stop {unit}",
        "mdadm --action=idle /dev/md_fast",
    ):
        machine.succeed(
            f"echo 10000 > {state}/sync_speed_max",
            f"systemctl start --no-block {unit}",
        )
        machine.wait_until_succeeds(f"grep -qx check {state}/sync_action")
        machine.succeed(stop, f"grep -qx idle {state}/sync_action")
        machine.wait_until_succeeds(f"systemctl is-failed {unit}")
        machine.succeed(f"systemctl reset-failed {unit}")
        answers(machine, UNSCRUBBED, cut(unit))
        machine.succeed(f"echo system > {state}/sync_speed_max", start(unit))
        answers(machine, 0)


def cut_short(machine: QemuMachine) -> None:
    unit = SCRUBS[LARGE]
    machine.succeed(
        filling(f"{LARGE}/r3", 256),
        "sync",
        f"systemctl start --no-block {unit}",
    )
    machine.wait_until_succeeds(
        f"btrfs scrub status {LARGE} | grep running >/dev/null"
    )
    machine.succeed("systemctl stop persist-large.mount")
    unhealthy(machine, f"not mounted at {LARGE}", " was cut\n")
    machine.succeed("systemctl start persist-large.mount")
    answers(machine, UNSCRUBBED, cut(unit))
    machine.succeed(start(unit))
    answers(machine, 0, f"by {unit}")


def miss_a_disk(machine: QemuMachine) -> None:
    unit = SCRUBS[LARGE]
    pull(machine, "c")
    machine.fail(start(unit))
    unhealthy(machine, "the disk is missing", " was cut\n")
    machine.shutdown()

    aside(machine, RENEWED)
    boot(machine)
    kept = (SCRUBS["/"], SCRUBS[FAST], *CHECKS.values())
    unhealthy(
        machine,
        *(f"by {each}" for each in kept),
        " was cut\n",
        "large: not whole\n  nothing changes on these files",
        "\n  never mount them by hand with the option degraded",
    )
    _, large, rest = machine.execute(STATUS)[1].partition("large: not whole\n")
    greets(machine, large + rest.partition("stick: whole\n")[0])
    machine.wait_until_succeeds("test -e /dev/mapper/large-1", timeout=WAIT)
    machine.succeed(
        f"mount -o degraded,subvol=@large /dev/mapper/large-1 {LARGE}"
    )
    machine.fail(start(unit))
    machine.succeed(
        f"systemctl show --property=ExecMainStatus {unit} | grep =0 >/dev/null"
    )
    unhealthy(machine, " was cut\n")


def replace_during_a_scrub(machine: QemuMachine, recovery: str) -> None:
    unit, command = SCRUBS[LARGE], replacing("c", "d", recovery)
    machine.succeed(filling(f"{LARGE}/r3", 256), "sync")
    digest = machine.succeed(f"sha256sum {LARGE}/r3")
    if (room := unallocated(machine, LARGE)) < ROOM:
        order = chunks(machine, LARGE)
        message = f"the replace meets {room} MiB, not {ROOM}, after {order}"
        raise AssertionError(message)
    pull(machine, "c")
    declare(machine, "c", "d")
    scrub_slowly(machine, LARGE)
    refused(machine, command, f"run btrfs scrub cancel {LARGE},", STOPPED)
    end_scrub(machine, LARGE)
    machine.succeed(f"systemctl start --no-block {unit}")
    machine.wait_until_succeeds(
        f"btrfs scrub status {LARGE} | grep running >/dev/null"
    )
    machine.succeed(
        ends_whole(command),
        f"journalctl --unit {unit} | grep 'the scrub was cut' >/dev/null",
    )
    healthy(machine)
    answers(machine, UNSCRUBBED, never(unit))
    if machine.succeed(f"sha256sum {LARGE}/r3") != digest:
        message = "the data changed while a disk was replaced during a scrub"
        raise AssertionError(message)


def scrubbed(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)
    units = (*SCRUBS.values(), *CHECKS.values())

    boot_whole(machine)
    untried = "no try of its key yet: run sudo systemctl start --no-block "
    never_yet = (never(unit) for unit in units)
    answers(machine, UNSCRUBBED, f"{untried}{TRY}\n", *never_yet)
    greets(
        machine,
        "\ndisks: whole, but a read or the try of the key stick is late: run ",
    )
    machine.succeed("date --set='+40 days'")
    machine.wait_until_succeeds(STATUS, timeout=WAIT)
    machine.shutdown()

    copy(installer, machine)
    boot_whole(machine)
    machine.succeed(*(start(unit) for unit in (*units, TRY)))
    answers(machine, 0, f"and {TRY} tries", *(f"by {unit}" for unit in units))
    greets(machine, "\ndisks: whole\n")
    machine.succeed(
        f"systemd-analyze security --threshold=50 {CHECKS['system']} {TRY}"
    )
    count_repairs(machine)
    cut_checks(machine)
    cut_short(machine)
    miss_a_disk(machine)
    machine.shutdown()

    copy(installer, machine)
    boot_whole(machine)
    replace_during_a_scrub(machine, recovery)


def run_apart(
    machine: QemuMachine, serial: str, without: str, *, writes: int
) -> None:
    moved = aside(machine, without)
    boot(machine, fast=False)
    machine.succeed(
        f"for i in $(seq {writes}); do echo $i >> /persist/{serial}; sync;"
        " sleep 0.4; done",
        f"sha256sum /persist/formatted /persist/{serial} > /persist/sums",
        "sync",
    )
    machine.fail("grep -q '^md_fast' /proc/mdstat")
    machine.shutdown()
    moved.replace(machine.state_dir / without)


def runs(machine: QemuMachine, serial: str) -> None:
    expect(machine, "system", {"ab".index(serial): "in_sync"})
    machine.succeed(
        f"grep -q ' /persist/{serial}$' /persist/sums",
        "sha256sum --check --status /persist/sums",
    )


def copied_whole(machine: QemuMachine, name: str) -> None:
    array, last = name.split("-")[1], 1
    state = f"/sys/block/md_{array}/md"
    whole(machine, array)
    expect(machine, array, dict.fromkeys(range(2), "in_sync"))
    machine.succeed(f"echo check > {state}/sync_action")
    whole(machine, array)
    differ = int(machine.succeed(f"cat {state}/mismatch_cnt"))
    number = int(
        machine.succeed(
            f"dd if={node(machine, name)} bs=4096 skip=1 count=1 iflag=direct"
            f" {QUIET} | od --address-radix=n --format=u4 --skip-bytes=160"
            " --read-bytes=4"
        )
    )
    if differ != 0 or number <= last:
        message = f"{name} is back as {number}, and {differ} sectors differ"
        raise AssertionError(message)


def brings_an_old_disk_back(machine: QemuMachine) -> None:
    boot(machine)
    pull_under_writes(machine, "a")
    machine.shutdown()
    boot(machine, fast=False)
    machine.wait_until_succeeds(f"mountpoint -q {FAST}", timeout=WAIT)
    for array in CHECKS:
        copied_whole(machine, f"integrity-{array}-0")
    written(machine)
    machine.succeed(f"grep virtio-b {RAN}", f"test -f {APART}")
    machine.fail(
        "journalctl --boot | grep 'ordering cycle'",
        f"grep virtio-a {RAN}",
        f"grep virtio-a {APART}",
    )


def opens_the_data_again(machine: QemuMachine, *, held: bool) -> None:
    out = "/dev/mapper/integrity-fast-0"
    machine.succeed(
        "systemctl stop persist-fast.mount systemd-cryptsetup@fast",
        f"test {'' if held else '!'} -e /dev/mapper/fast",
        f"mdadm /dev/md/fast --fail {out} --remove {out}",
    )
    machine.fail(f"systemctl start {FAST}")
    machine.wait_until_succeeds(
        "journalctl --boot --unit=systemd-cryptsetup@fast | tail --lines=8"
        " | grep 'holds 1 of its 2 disks.* sudo systemctl start"
        f" {FAST} default.target opens'"
    )
    machine.succeed(f"systemctl restart {RETURN}")
    machine.wait_until_succeeds(f"mountpoint -q {FAST}", timeout=WAIT)
    written(machine)
    whole(machine, "fast")


def keeping(serial: str, typed: str) -> str:
    asks = (
        f'timeout {WAIT.seconds} sh -c \'until grep -q "Type erase" /run/asks'
    )
    apart = (
        "own=/proc/$(pgrep -x .monad-disks-wr)/ns/mnt; test -e $own"
        " -a ! $own -ef /proc/1/ns/mnt"
    )
    return (
        f"rm --force /run/asks; ({asks}; do sleep 0.1; done'"
        f" && {{ {apart}; }} && echo {typed})"
        " | script --quiet --return --flush --command"
        f" 'monad-disks keep /dev/disk/by-id/virtio-{serial}' /run/asks"
    )


def keeps_one_half(machine: QemuMachine) -> None:
    half = machine.state_dir / "half"
    shutil.copyfile(machine.state_dir / FIRST, half)
    boot(machine)
    disk = "/dev/disk/by-id/virtio-"
    aside = "sha256sum /dev/mapper/integrity-system-0"
    left = machine.succeed(aside, f"grep '^{disk}a ' {APART}")
    machine.fail(keeping("b", "yes"), asked(f"keep {disk}a", "erase"))
    if not left.startswith(machine.succeed(aside)):
        message = "keep wrote on the half set aside before it was told to"
        raise AssertionError(message)
    machine.succeed(
        "sysctl dev.raid.speed_limit_min=1000 dev.raid.speed_limit_max=1000",
        keeping("b", "erase"),
        f"test -e {APART} -a ! -s {APART}",
        "grep --line-regexp recover /sys/block/md_system/md/sync_action",
    )
    machine.crash()
    boot(machine)
    whole(machine, "system")
    expect(machine, "system", dict.fromkeys(range(2), "in_sync"))
    machine.succeed("test -e /persist/b", "sha256sum --check /persist/sums")
    machine.shutdown()
    half.replace(machine.state_dir / FIRST)


def halved(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    install(installer, machine, scripts, stick)

    brings_an_old_disk_back(machine)
    opens_the_data_again(machine, held=False)
    machine.succeed(
        "systemd-run --property=Type=exec"
        " --property=StandardInput=file:/dev/mapper/fast sleep infinity"
    )
    opens_the_data_again(machine, held=True)
    machine.shutdown()

    run_apart(machine, "b", FIRST, writes=25)
    run_apart(machine, "a", PULLED, writes=1)
    left = set()
    later = LATER
    for _ in range(STARTS):
        boot(machine)
        runs(machine, "b")
        machine.succeed("grep --line-regexp latest /run/monad-disks-start")
        unhealthy(
            machine,
            f"system: not whole\n{later}{KEPT}  leave /dev/disk/by-id/virtio-a"
            " in: it holds files of fast too\n  the last line of the menu at"
            " the start, Files missing or old? Start from one disk, starts from"
            " the others: to look at their files, run sudo systemctl reboot\n"
            "  once you have looked at both, to keep the disks in use, and"
            " erase for good what is set aside of system, run sudo"
            " monad-disks keep /dev/disk/by-id/virtio-b\n"
            "  in use: /dev/disk/by-id/virtio-b; last written ",
            ", before this start; taken as the one written most\n"
            "  set aside: /dev/disk/by-id/virtio-a, last written ",
        )
        later = NEWER
        machine.succeed(
            f"systemctl is-active {RETURN}",
            f"journalctl --boot --unit={RETURN}"
            " | grep 'integrity-system-0 .* it had a place, and may hold'",
            "test $(mdadm --examine --export /dev/mapper/integrity-system-0"
            " | sed -n 's/^MD_UPDATE_TIME=//p')"
            " -lt $(sed -n 's/^btime //p' /proc/stat)",
        )
        left.add(machine.succeed("sha256sum /dev/mapper/integrity-system-0"))
        machine.shutdown()
    if len(left) != 1:
        message = "a start wrote on the half that it left out"
        raise AssertionError(message)
    keeps_one_half(machine)

    (machine.state_dir / PULLED).unlink()
    boot(machine, fast=False)
    runs(machine, "a")
    partitions(machine, "b")
    machine.succeed(
        *member("b", 2, "integrity-system-1"),
        *member("b", 3, "integrity-fast-1"),
        "mdadm --create /dev/md/other --run --name=system --homehost=any"
        " --level=1 --raid-devices=2 --assume-clean"
        " /dev/mapper/integrity-system-1 missing",
        "mdadm --stop /dev/md/other",
    )
    machine.shutdown()
    boot(machine, fast=False)
    runs(machine, "a")


def loses_a_block(machine: QemuMachine) -> None:
    whole(machine, "system")
    held = partition("b", 2)
    before = hashes(machine, held, SYSTEM)
    machine.succeed(filling("/persist/kept", ROOM // 16), "sync")
    after = hashes(machine, held, SYSTEM)
    corrupt(machine, held, written_at(before, after, FULL))
    machine.shutdown()


def names_the_file(machine: QemuMachine, *steps: str) -> None:
    unhealthy(machine, "holds blocks that do not read", *steps)
    machine.succeed(
        f"eval \"$({STATUS} | sed -n 's/.*sudo \\(.*path.\\) names.*/\\1/p')\""
        " | grep 'path: .*kept'"
    )


def stays_out(machine: QemuMachine) -> str:
    boot(machine)
    machine.wait_until_succeeds(f"systemctl is-failed {READ}", timeout=WAIT)
    names_the_file(machine, f"monad-disks {LOOK} shows", "in old/system: copy")
    machine.succeed(
        f"journalctl --boot --unit={READ}"
        " | grep 'went out: integrity-system-0 of .*virtio-a,'",
    )
    expect(machine, "system", {1: "in_sync"})
    return machine.succeed("sha256sum /dev/mapper/integrity-system-0")


def reads_slowly(machine: QemuMachine) -> None:
    scrub, limits = SCRUBS["/"], "/sys/fs/btrfs/*/devinfo/1/scrub_speed_max"
    slow = f"/run/systemd/system/{scrub}.d/slow.conf"
    machine.succeed(
        f"echo 1M | tee {limits}",
        f"mkdir $(dirname {slow})",
        r"printf '[Service]\nExecStart=\nExecStart=%s scrub start -B --limit 1M"
        rf" /\n' $(type -P btrfs) > {slow}",
        "systemctl daemon-reload",
        f"systemctl start --no-block {scrub}",
    )
    machine.wait_until_succeeds(
        "btrfs scrub status / | grep running >/dev/null"
    )
    machine.succeed(f"systemctl restart {RETURN}")
    machine.wait_until_succeeds(
        f"journalctl --boot --unit={scrub} | grep 'the scrub was cut'"
    )
    machine.wait_until_succeeds("btrfs scrub cancel /")
    machine.wait_until_succeeds(
        f"systemctl show --property=Result {READ}"
        " | grep -x Result=exit-code >/dev/null"
    )
    unhealthy(machine, "  scrub /: operation canceled\n")
    expect(machine, "system", {1: "in_sync"})
    machine.succeed(
        f"systemctl restart {RETURN}",
        f"systemctl start --no-block {scrub}",
        f"systemctl list-jobs | grep '{scrub} *start *waiting'",
        f"systemctl list-jobs | grep '{READ} *start *running'",
        "systemctl is-active systemd-user-sessions.service",
        f"({STATUS} || test $? = 1) | grep 'md_system holds is read before'",
        f"systemctl stop {READ}",
        f"systemctl show --property=Result {READ}"
        " | grep -x Result=success >/dev/null",
        f"journalctl --boot --unit={READ} | grep 'stopped before its end'",
    )
    expect(machine, "system", {1: "in_sync"})
    machine.succeed(f"systemctl stop {scrub}", f"echo 0 | tee {limits}")


def loses_a_closed_block(machine: QemuMachine) -> None:
    whole(machine, "fast")
    held = partition("b", 3)
    before = hashes(machine, held, SYSTEM)
    machine.succeed(filling(f"{FAST}/kept", ROOM // 16), "sync")
    machine.succeed(f"sha256sum < {FAST}/kept > /persist/kept.sum", "sync")
    corrupt(
        machine, held, written_at(before, hashes(machine, held, SYSTEM), FULL)
    )


def stays_closed(machine: QemuMachine) -> str:
    boot(machine, fast=False)
    machine.wait_until_succeeds(f"systemctl is-failed {READ}", timeout=WAIT)
    names_the_file(machine, f"monad-disks {WRITE} shows", "in old/fast/@fast:")
    machine.succeed(
        "dmesg | sed '1,/read-fast-copy/d' | grep 'start tree-log replay'",
        f"journalctl --boot --unit={READ}"
        " | grep 'md_fast holds blocks .*: integrity-fast-0 of .*virtio-a,'",
    )
    machine.fail(f"mountpoint -q {FAST}")
    machine.fail(
        "(dmsetup ls; losetup --list) | grep 'read-fast\\|monad-disks'"
    )
    expect(machine, "fast", {1: "in_sync"})
    return machine.succeed(
        "sha256sum /dev/mapper/integrity-fast-0",
        "dd if=/dev/md_fast bs=64K iflag=direct conv=noerror,sync | sha256sum",
    )


def reads_the_fast_data(machine: QemuMachine) -> None:
    limit(machine, bps_rd=SLOWLY)
    machine.succeed(f"systemctl start --no-block {READ}")
    machine.wait_until_succeeds("dmsetup info read-fast-copy")
    unhealthy(machine, "md_fast holds is read before", "these data open by")


def keeps_looking(machine: QemuMachine) -> None:
    machine.succeed(
        "(echo touch /run/looks; exec sleep infinity) | script --quiet"
        f" --command 'monad-disks {LOOK}' /dev/null > /dev/null 2>&1 &"
    )
    machine.wait_until_succeeds("test -e /run/looks")


def looks_at_both_disks(machine: QemuMachine) -> None:
    machine.succeed(
        asked(
            LOOK,
            "'test $(wc -l < old/fast/@fast/r2) -lt $(wc -l < fast/@fast/r2)"
            " && touch /run/older; touch fast/x old/fast/x"
            " || touch /run/unwritten; exit 3'",
        ),
        "test -e /run/older -a -e /run/unwritten",
    )
    keeps_looking(machine)
    machine.fail("findmnt | grep monad-disks-look")
    machine.succeed("pkill -KILL -x script")
    machine.wait_until_fails("dmsetup ls | grep look-")
    machine.wait_until_fails("systemctl is-active monad-disks-look")
    machine.succeed("rm /run/looks")
    keeps_looking(machine)


def writes(typed: str) -> str:
    return (
        f"({typed}) | script --quiet --return --flush"
        f" --command 'monad-disks {WRITE}' /run/asks"
    )


def puts_a_file_back(machine: QemuMachine) -> None:
    question = "test $(grep --count 'Write keep' /run/asks) = 2"
    back = "echo 'cp --archive old/fast/@fast/kept copy/; exit'"
    machine.succeed(writes(f"{back}; sleep infinity") + " > /dev/null 2>&1 &")
    machine.wait_until_succeeds(question, timeout=WAIT)
    machine.crash()

    boot(machine, fast=False)
    machine.wait_until_succeeds(f"systemctl is-failed {RETURN}", timeout=WAIT)
    unhealthy(machine, "look --write made on")
    machine.fail(f"systemctl start {READ}")
    expect(machine, "fast", {1: "in_sync"})
    machine.succeed(
        writes(f"echo exit; until {question}; do sleep 1; done; echo keep"),
        "grep 'in all 1 changed, 0 added, 0 removed' /run/asks",
    )


def reads_the_closed_data(machine: QemuMachine) -> None:
    loses_a_closed_block(machine)
    pull_under_writes(machine, "a")
    machine.crash()

    left = stays_closed(machine)
    whole(machine, "system")
    looks_at_both_disks(machine)
    reads_the_fast_data(machine)
    machine.crash()
    if stays_closed(machine) != left:
        message = "a read of the closed data wrote on a disk"
        raise AssertionError(message)

    puts_a_file_back(machine)
    machine.succeed(f"systemctl start {READ}")
    machine.wait_for_unit("uses-the-fast-data.service")
    machine.succeed(f"sha256sum < {FAST}/kept | cmp - /persist/kept.sum")
    written(machine)
    copied_whole(machine, "integrity-fast-0")


def replaces_during_a_read(machine: QemuMachine, recovery: str) -> None:
    out = "/dev/mapper/integrity-fast-0"
    machine.succeed(
        "systemctl stop persist-fast.mount systemd-cryptsetup@fast",
        f"mdadm /dev/md/fast --fail {out} --remove {out}",
    )
    reads_the_fast_data(machine)
    pull(machine, "a")
    machine.wait_until_succeeds(
        "touch /persist/pulled && sync"
        " && grep -qx 1 /sys/block/md_system/md/degraded"
    )
    declare(machine, "a", "c")
    command = f"{replacing('a', 'c', recovery)} || test $? -eq 1"
    machine.succeed(
        until(
            f"({command}) && touch /run/replaced",
            f"journalctl --boot --unit={READ}"
            ' | grep "stopped before its end" >/dev/null',
        )
    )
    limit(machine)
    machine.wait_until_succeeds("test -e /run/replaced", timeout=WAIT)
    machine.succeed(f"mountpoint -q {FAST}")
    unhealthy(
        machine,
        "integrity-fast-0 has unreadable blocks",
        "integrity-fast-1 has unreadable blocks",
        "a file may have lost a piece there",
    )
    crowd(machine, "cat")
    healthy(machine)
    machine.succeed(f"sha256sum < {FAST}/kept | cmp - /persist/kept.sum")
    written(machine)
    machine.shutdown()


def read_first(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    install(installer, machine, scripts, stick)

    boot(machine)
    loses_a_block(machine)
    run_apart(machine, "b", FIRST, writes=1)
    left = stays_out(machine)
    machine.crash()
    if stays_out(machine) != left:
        message = "a start wrote on the disk that it left out"
        raise AssertionError(message)

    machine.succeed(
        asked(LOOK, "'cp old/system/@persist/kept /persist/kept; exit'"), "sync"
    )
    if machine.succeed("sha256sum /dev/mapper/integrity-system-0") != left:
        message = "a look wrote on the disk that it shows"
        raise AssertionError(message)
    reads_slowly(machine)
    machine.succeed(f"systemctl start {READ}")
    whole(machine, "system")
    expect(machine, "system", dict.fromkeys(range(2), "in_sync"))
    machine.shutdown()

    aside(machine, PULLED)
    boot(machine, fast=False)
    expect(machine, "system", {0: "in_sync"})
    machine.succeed("sha256sum --check --status /persist/sums")


def read_closed(
    installer: QemuMachine,
    machine: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)

    boot(machine)
    reads_the_closed_data(machine)
    replaces_during_a_read(machine, recovery)


def leg(array: str, n: int) -> str:
    return f"/dev/mapper/integrity-{array}-{n}"


def legs(array: str, *numbers: int) -> str:
    return " ".join(leg(array, n) for n in numbers)


def open_leg(
    machine: QemuMachine, array: str, n: int, *, reads: bool = True
) -> None:
    device = partition("abcd"[n], {"system": 2, "fast": 3}[array])
    head = f"linear {device} 0" if reads else "error"
    machine.succeed(
        f"printf '0 64 {head}\\n64 %d linear {device} 64\\n'"
        f" $(($(blockdev --getsz {device}) - 64))"
        f" | dmsetup create integrity-{array}-{n}",
        "udevadm settle",
    )


def reopen(
    machine: QemuMachine, array: str, *numbers: int, reads: bool = True
) -> None:
    for n in numbers:
        machine.succeed(f"dmsetup remove --retry integrity-{array}-{n}")
        open_leg(machine, array, n, reads=reads)


def assemble(machine: QemuMachine, array: str, *numbers: int) -> None:
    machine.succeed(
        f"mdadm --assemble --run --name={array} /dev/md/{array}"
        f" {legs(array, *numbers)}"
    )


def digest(machine: QemuMachine, device: str, skip: str = "0") -> str:
    return machine.succeed(
        f"dd if={device} bs=4096 count=8192 skip={skip} iflag=direct {QUIET}"
        " | sha256sum"
    )


def fill(machine: QemuMachine, array: str) -> str:
    device = f"/dev/md/{array}"
    machine.succeed(
        f"dd if=/dev/urandom of={device} bs=1M count=32 oflag=direct {QUIET}"
    )
    return digest(machine, device)


def stop(machine: QemuMachine, *arrays: str) -> None:
    for array in arrays:
        machine.succeed(f"mdadm --stop /dev/md_{array}", "udevadm settle")


def make(machine: QemuMachine, array: str, places: int, *spares: int) -> None:
    held = legs(array, *range(places))
    machine.succeed(
        f"for leg in /dev/mapper/integrity-{array}-*; do"
        " blkdiscard --force --zeroout $leg; done",
        f"rm --force {APART}",
        f"mdadm --create /dev/md/{array} --run --force --name={array}"
        f" --homehost=any --level=1 --raid-devices={places} --assume-clean"
        f" --bitmap=internal --bitmap-chunk=1M {held}",
        *(f"mdadm /dev/md/{array} --add-spare {leg(array, n)}" for n in spares),
    )


def starts(machine: QemuMachine, verb: str = "restart") -> int:
    machine.execute(f"rm --force {RAN}; systemctl {verb} monad-arrays")
    code, _ = machine.execute(f"systemctl restart {RETURN}")
    machine.succeed("udevadm settle")
    return code


def holds(
    machine: QemuMachine, array: str, data: str, roles: dict[int, str]
) -> None:
    state = f"/sys/block/md_{array}/md"
    machine.wait_until_succeeds(
        f"grep -qx idle {state}/sync_action", timeout=WAIT
    )
    for name, role in members(machine, array).items():
        skip = f"$(($(cat {entry(machine, name)}/offset) / 8))"
        if "in_sync" in role and data != digest(
            machine, f"/dev/mapper/{name}", skip
        ):
            message = f"{name} counts as whole, with old blocks"
            raise AssertionError(message)
    expect(machine, array, roles)


def waits_for_a_slow_disk(machine: QemuMachine) -> None:
    make(machine, "system", 3, 3)
    make(machine, "fast", 2, 2)
    data = {array: fill(machine, array) for array in CHECKS}
    stop(machine, *CHECKS)
    for array in CHECKS:
        machine.succeed(f"dmsetup remove --retry integrity-{array}-1")
    machine.succeed("systemctl start --no-block monad-arrays")
    machine.sleep(duration=SLOW)
    for array in CHECKS:
        open_leg(machine, array, 1)
    starts(machine, "start")
    pair = dict.fromkeys(range(2), "in_sync")
    holds(machine, "system", data["system"], {**pair, **TWO, 3: SPARE})
    holds(machine, "fast", data["fast"], {**pair, 2: "spare"})
    machine.fail("dmesg | grep 'recover of RAID array'")
    machine.succeed(
        f"dmesg | grep '{WAITING} /dev/disk/by-id/virtio-b[.]' >/dev/null",
        "grep -E '^integrity-fast-1 /dev/disk/by-id/virtio-b [0-9]+ [0-9]+$'"
        f" {RAN}",
    )
    machine.fail(f"grep -E '^integrity-(system-3|fast-2) ' {RAN}")
    stop(machine, *CHECKS)


def gives_a_number_again(machine: QemuMachine) -> None:
    make(machine, "fast", 2, 2)
    make(machine, "system", 3, 3)
    stop(machine, *CHECKS)
    assemble(machine, "system", 0, 2)
    machine.succeed(f"mdadm /dev/md/system --add-spare {leg('system', 1)}")
    whole(machine, "system")
    data = fill(machine, "system")
    stop(machine, "system")
    reopen(machine, "system", 1, reads=False)
    if starts(machine) == 0:
        message = "a disk that does not read came back with no word"
        raise AssertionError(message)
    holds(machine, "system", data, TAKEN)
    unhealthy(machine, f"virtio-b: integrity-system-1{STRAYED}")
    machine.succeed(
        f"journalctl --unit={RETURN}"
        " | grep 'integrity-system-1 stays out of md_system, as it is'"
    )
    stop(machine, *CHECKS)
    reopen(machine, "system", 1)


def cuts_a_copy(machine: QemuMachine) -> dict[str, str]:
    data = {}
    for array, places in (("system", 3), ("fast", 2)):
        state, spare = f"/sys/block/md_{array}/md", leg(array, places)
        make(machine, array, places, places)
        stop(machine, array)
        assemble(machine, array, *range(0, places, 2))
        data[array] = fill(machine, array)
        machine.succeed(
            f"dd if={spare} of=/run/{array} bs=4096 skip=1 count=1"
            f" iflag=direct {QUIET}",
            f"echo 1 | tee {state}/sync_speed_min {state}/sync_speed_max",
            f"mdadm /dev/md/{array} --add-spare {spare}",
        )
        machine.wait_until_succeeds(f"grep -qx recover {state}/sync_action")
        stop(machine, array)
        reopen(machine, array, 1, reads=False)
    return data


def resumes_a_copy(machine: QemuMachine) -> None:
    data = cuts_a_copy(machine)
    starts(machine)
    holds(machine, "system", data["system"], {**TWO, 3: "in_sync"})
    holds(machine, "fast", data["fast"], TWO)
    stop(machine, *CHECKS)
    reopen(machine, "system", 0, 2, reads=False)
    starts(machine)
    holds(machine, "system", data["system"], {3: "in_sync"})
    stop(machine, *CHECKS)
    reopen(machine, "system", *range(3))
    reopen(machine, "fast", 1)


def tears_a_copy(machine: QemuMachine) -> None:
    data = cuts_a_copy(machine)
    for array, n in (("system", 3), ("fast", 2)):
        machine.succeed(
            f"dd if=/run/{array} of={leg(array, n)} bs=4096 seek=1 count=1"
            f" oflag=direct conv=notrunc {QUIET}"
        )
    starts(machine)
    holds(machine, "system", data["system"], TWO)
    unhealthy(machine, "md_fast does not run")
    machine.fail("grep md_fast /proc/mdstat")
    assemble(machine, "fast", 0)
    machine.execute(f"systemctl restart {RETURN}")
    holds(machine, "fast", data["fast"], {0: "in_sync"})
    for name in ("system-3", "fast-2"):
        machine.succeed(
            f"journalctl --unit={RETURN}"
            f" | grep 'integrity-{name} .* it had a place, so it may hold'"
        )
    stop(machine, *CHECKS)
    for array in CHECKS:
        reopen(machine, array, 1)


def grows_from_one_disk(machine: QemuMachine) -> None:
    array = "/dev/md/system"
    make(machine, "fast", 2, 2)
    make(machine, "system", 1)
    machine.succeed(f"mdadm {array} --add-spare {leg('system', 1)}")
    stop(machine, *CHECKS)
    assemble(machine, "system", 0)
    machine.succeed(
        f"mdadm {array} --add-spare {leg('system', 2)}",
        f"mdadm --grow {array} --raid-devices=2",
    )
    whole(machine, "system")
    data = fill(machine, "system")
    stop(machine, "system")

    starts(machine)
    holds(machine, "system", data, {0: "in_sync", 2: "in_sync"})
    unhealthy(machine, f"virtio-b: integrity-system-1{STRAYED}")
    machine.succeed(
        f"journalctl --unit={RETURN}"
        " | grep 'integrity-system-1 .* no disk in use shows that it holds'"
    )
    stop(machine, *CHECKS)


def turns_a_copy_back(machine: QemuMachine) -> None:
    array, state = "/dev/md/system", "/sys/block/md_system/md"
    make(machine, "system", 2, 2)
    fill(machine, "system")
    machine.succeed(f"echo 1 >{state}/bitmap/time_base")
    machine.wait_until_succeeds(
        f"mdadm --examine-bitmap {leg('system', 1)} | grep ', 0 dirty'",
        timeout=WAIT,
    )
    machine.succeed(f"mdadm {array} --fail {leg('system', 0)}")
    whole(machine, "system")
    machine.succeed(
        f"mdadm {array} --add-spare {leg('system', 3)}",
        f"echo 1 | tee {state}/sync_speed_min {state}/sync_speed_max",
        f"mdadm {array} --fail {leg('system', 1)}",
    )
    machine.wait_until_succeeds(f"grep -qx recover {state}/sync_action")
    machine.succeed(
        f"dd if=/dev/urandom of={array} bs=4K count=1 oflag=direct {QUIET}",
        "dmsetup wipe_table --noflush integrity-system-2",
        f"echo 200000 | tee {state}/sync_speed_min {state}/sync_speed_max",
    )
    machine.wait_until_succeeds(
        f"mdadm --examine {leg('system', 3)} | grep 'Device Role : spare'",
        timeout=WAIT,
    )
    stop(machine, "system")
    reopen(machine, "system", 2)
    machine.succeed(f"blkdiscard --force --zeroout {leg('system', 2)}")


def keeps_a_cut_copy(machine: QemuMachine) -> None:
    held = leg("system", 3)
    make(machine, "fast", 2, 2)
    turns_a_copy_back(machine)
    assemble(machine, "system", 1)
    machine.succeed(f"mdadm /dev/md/system --add-spare {leg('system', 2)}")
    whole(machine, "system")
    data, cut = fill(machine, "system"), digest(machine, held)
    stop(machine, *CHECKS)
    starts(machine)
    pair = {0: "spare", 1: "in_sync", 2: "in_sync"}
    holds(machine, "system", data, pair)
    if digest(machine, held) != cut:
        message = "the start wrote over a copy that was cut"
        raise AssertionError(message)
    machine.succeed(
        f"mdadm --examine-bitmap {held}"
        " | grep -E 'Bitmap : 63 bits [(]chunks[)], [1-9] dirty'",
        f"journalctl --unit={RETURN} --output=cat"
        " | sed -n 's/.*system-3 .* lists an array not whole.*: sudo/sudo/p'"
        " | tail -n 1 >/run/by-hand",
        "grep -q add-spare /run/by-hand",
        "sh -e /run/by-hand",
    )
    holds(machine, "system", data, {**pair, 3: SPARE})
    stop(machine, *CHECKS)


def leaves_the_other_half(machine: QemuMachine) -> None:
    data, left = {}, {}
    for array in CHECKS:
        make(machine, array, 2)
        stop(machine, array)
        for n in (0, 1, 1):
            assemble(machine, array, n)
            data[array] = fill(machine, array)
            stop(machine, array)
        left[array] = digest(machine, leg(array, 0))
    starts(machine)
    for array in CHECKS:
        holds(machine, array, data[array], {1: "in_sync"})
        if digest(machine, leg(array, 0)) != left[array]:
            message = f"the start wrote on the half of {array} it left out"
            raise AssertionError(message)
        said = machine.succeed(
            f"journalctl --unit={RETURN}"
            f" | grep 'integrity-{array}-0 .* it had a place, and may hold'"
        )
        if "--add-spare" in said:
            message = f"the return says how to erase a half: {said}"
            raise AssertionError(message)
        closed = BARRED if array == "fast" else ""
        unhealthy(
            machine,
            f"{array}: not whole\n{KEPT}{closed}  leave"
            " /dev/disk/by-id/virtio-a as it is, or take it out and put a new"
            " disk in its place",
        )
    stop(machine, *CHECKS)


def waits_for_a_place(machine: QemuMachine) -> None:
    state = "/sys/block/md_fast/md"
    make(machine, "fast", 3)
    stop(machine, "fast")
    assemble(machine, "fast", 0, 1)
    data = fill(machine, "fast")
    machine.succeed(
        "touch /run/opens",
        f"echo 1 | tee {state}/sync_speed_min {state}/sync_speed_max",
        f"echo check > {state}/sync_action",
        f"systemctl restart {RETURN}",
        f"journalctl --unit={RETURN} | grep 'fast-2 .* with no place yet'",
        f"systemctl show --property=ActiveState {READ} | grep activating",
        f"echo 200000 | tee {state}/sync_speed_min {state}/sync_speed_max",
    )
    machine.wait_until_succeeds(
        f"mountpoint -q {FAST}", timeout=dt.timedelta(minutes=1)
    )
    holds(machine, "fast", data, dict.fromkeys(range(3), "in_sync"))
    machine.succeed(f"umount {FAST}")
    stop(machine, "fast")


def says_that_the_return_hangs(machine: QemuMachine) -> None:
    make(machine, "system", 2, 2, 3)
    make(machine, "fast", 2, 2)
    machine.succeed(
        f"mdadm /dev/md/system --remove {legs('system', 2, 3)}",
        "dmsetup suspend integrity-system-2",
    )
    machine.fail(f"systemctl restart {RETURN}")
    pair = dict.fromkeys(range(2), "in_sync")
    expect(machine, "system", {**pair, 3: SPARE})
    unhealthy(machine, f"virtio-c: integrity-system-2{STRAYED}")
    machine.succeed(
        "dmsetup resume integrity-system-2", f"systemctl restart {RETURN}"
    )
    expect(machine, "system", {**pair, 2: "spare", 3: SPARE})
    stop(machine, *CHECKS)


def returned(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_unit("multi-user.target")
    machine.succeed(
        "modprobe btrfs",
        *(
            "sgdisk --new=1:0:+1M --new=2:0:+64M --new=3:0:+64M"
            f" /dev/disk/by-id/virtio-{serial}"
            for serial in "abcd"
        ),
        "udevadm settle",
    )
    for array, count in (("system", 4), ("fast", 3)):
        for n in range(count):
            open_leg(machine, array, n)
    waits_for_a_slow_disk(machine)
    gives_a_number_again(machine)
    resumes_a_copy(machine)
    tears_a_copy(machine)
    grows_from_one_disk(machine)
    keeps_a_cut_copy(machine)
    leaves_the_other_half(machine)
    waits_for_a_place(machine)
    says_that_the_return_hangs(machine)


def limit(machine: QemuMachine, **rates: int) -> None:
    if machine.qmp_client is None:
        message = "the machine is not started"
        raise AssertionError(message)
    names = ("bps", "bps_rd", "bps_wr", "iops", "iops_rd", "iops_wr")
    limits: dict[str, Any] = {
        "id": "/machine/peripheral/b/virtio-backend",
        **dict.fromkeys(names, 0),
        **rates,
    }
    machine.qmp_client.send("block_set_io_throttle", limits)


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


def node(machine: QemuMachine, name: str) -> str:
    found = machine.succeed(
        "grep --files-with-matches --line-regexp"
        f" {name} /sys/block/dm-*/dm/name"
    )
    return f"/dev/{found.split('/')[3]}"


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
