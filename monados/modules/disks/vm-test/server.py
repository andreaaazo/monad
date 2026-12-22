# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import re
import shutil
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from pathlib import Path

    from test_driver.machine import QemuMachine

FIRST = "empty0.qcow2"
PULLED = "empty1.qcow2"
STICK = "empty3.qcow2"

KEY = "/persist/keys/fast.key"
FAST = "/persist/fast"
WRITES = 200
SYSTEM = 1536
DATA = 2500
REDUCED = 640
LOG = ("/persist/r2", f"{FAST}/r2")
QUIET = "status=none"
TIMER = dt.timedelta(seconds=45)
MAPPED = r"'dev-mapper-fast\x2d1.device'"
WAIT = dt.timedelta(minutes=5)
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


def boot(
    machine: QemuMachine, *, typed: str | None = None, fast: bool = True
) -> None:
    machine.start()
    if typed is not None:
        machine.wait_for_console_text("Please enter passphrase")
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


def partitions(machine: QemuMachine, serial: str) -> None:
    machine.succeed(
        "sgdisk --new=1:0:+4096M --typecode=1:EF00 --change-name=1:esp-1"
        f" --new=2:0:+{SYSTEM}M --change-name=2:system-1"
        f" --new=3:0:0 --change-name=3:data-1 /dev/disk/by-id/virtio-{serial}",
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


def md_leg(machine: QemuMachine, leg: str, other: str, at: int) -> None:
    corrupted, spare = (
        "integrity-system-" + str("ab".index(serial)) for serial in (leg, other)
    )
    dm = machine.succeed(f"basename $(readlink -f /dev/mapper/{spare})")
    state = f"/sys/block/md_system/md/dev-{dm.strip()}/state"
    before = mismatches(machine, corrupted)
    digest = machine.succeed("sha256sum /persist/r3")
    corrupt(machine, partition(leg, 2), at)
    machine.succeed(
        f"echo writemostly > {state}",
        f"dd if=/dev/md/system of=/dev/null bs=1M iflag=direct {QUIET}",
        f"echo -writemostly > {state}",
        "echo 3 > /proc/sys/vm/drop_caches",
    )
    if mismatches(machine, corrupted) <= before:
        message = f"no read of {corrupted} met its corrupted block"
        raise AssertionError(message)
    if machine.succeed("sha256sum /persist/r3") != digest:
        message = f"a block changed under {corrupted} changed the data"
        raise AssertionError(message)
    machine.succeed("grep -q '\\[UU\\]' /proc/mdstat")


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


def written(machine: QemuMachine) -> None:
    expected = "".join(f"{i}\n" for i in range(1, WRITES + 1))
    for path in LOG:
        if machine.succeed(f"cat {path}") != expected:
            message = f"a synced write to {path} is lost"
            raise AssertionError(message)


def pull_under_writes(machine: QemuMachine) -> None:
    writes = " && ".join(f"echo $i >> {path} && sync {path}" for path in LOG)
    machine.succeed(
        f"(for i in $(seq 1 {WRITES}); do {writes} || exit 1; done;"
        " touch /run/written) >/dev/null 2>&1 &"
    )
    machine.wait_until_succeeds(f"test $(wc -l < {LOG[0]}) -ge {WRITES // 4}")
    machine.send_monitor_command("device_del b")
    machine.wait_until_fails("test -e /dev/disk/by-id/virtio-b")
    machine.wait_until_succeeds("test -e /run/written", timeout=WAIT)
    machine.succeed(f"mountpoint -q {FAST}")
    written(machine)


def singles(machine: QemuMachine) -> bool:
    uuid = machine.succeed(f"findmnt -no UUID {FAST}").strip()
    status, _ = machine.execute(
        f"ls -d /sys/fs/btrfs/{uuid}/allocation/*/single"
    )
    return status == 0


def degrade(machine: QemuMachine) -> None:
    machine.succeed(
        f"umount {FAST}",
        "cryptsetup close fast-1",
        "btrfs device scan --forget",
    )
    machine.wait_until_fails(f"systemctl is-active --quiet {MAPPED}")
    machine.succeed(
        f"mount -o degraded,subvol=@fast /dev/mapper/fast-0 {FAST}",
        f"dd if=/dev/urandom of={FAST}/degraded bs=1M count={REDUCED} {QUIET}",
        "sync",
    )
    if not singles(machine):
        message = "a write to the reduced set made no single chunk"
        raise AssertionError(message)


def replace(machine: QemuMachine) -> None:
    partitions(machine, "c")
    devid = machine.succeed(
        f"btrfs filesystem show {FAST} | grep -i missing"
        " | grep -o 'devid *[0-9]*'"
    ).split()[-1]
    machine.succeed(
        "mdadm /dev/md/system --fail /dev/mapper/integrity-system-1 || true",
        "mdadm /dev/md/system --remove failed",
        "dmsetup remove integrity-system-1",
        *member("c", 2, "integrity-system-1"),
        "mdadm /dev/md/system --add /dev/mapper/integrity-system-1",
        "mdadm --wait /dev/md/system || true",
        "grep -q '\\[UU\\]' /proc/mdstat",
        "cryptsetup luksFormat --batch-mode --sector-size 4096"
        f" --luks2-metadata-size 64k --key-file {KEY} {partition('c', 3)}",
        "cryptsetup open --allow-discards --persistent"
        f" --key-file {KEY} {partition('c', 3)} fast-new",
        f"btrfs replace start -B {devid} /dev/mapper/fast-new {FAST}",
        "btrfs balance start -dconvert=raid1,soft,profiles=single"
        f" -mconvert=raid1,soft,profiles=single {FAST}",
    )
    if singles(machine):
        message = "a single chunk is left after the replace"
        raise AssertionError(message)
    machine.fail(f"btrfs filesystem show {FAST} | grep -i missing")


def changes(machine: QemuMachine) -> tuple[int, int, int]:
    legs = (
        (partition("a", 2), SYSTEM, 128),
        (partition("a", 3), DATA, 32),
        (partition("b", 3), DATA, 32),
    )
    before = [hashes(machine, leg, size) for leg, size, _ in legs]
    machine.succeed(
        f"dd if=/dev/urandom of=/persist/r3 bs=1M count=600 {QUIET}",
        f"dd if=/dev/urandom of={FAST}/r3 bs=1M count=1024 {QUIET}",
        "sync",
    )
    system, data_a, data_b = (
        written_at(old, hashes(machine, leg, size), skip)
        for old, (leg, size, skip) in zip(before, legs, strict=True)
    )
    return system, data_a, data_b


def replaced(
    installer: QemuMachine,
    machine: QemuMachine,
    renewed: QemuMachine,
    scripts: tuple[str, str],
    stick: str,
) -> None:
    recovery = install(installer, machine, scripts, stick)

    boot(machine)
    machine.succeed(
        "grep -q '^md_system : active raid1' /proc/mdstat",
        *(
            f"echo -n {recovery} | cryptsetup open --test-passphrase"
            f" --key-file=- {partition(serial, 3)}"
            for serial in ("a", "b")
        ),
    )
    system, data_a, data_b = changes(machine)
    md_leg(machine, "a", "b", system)
    md_leg(machine, "b", "a", system)
    btrfs_leg(machine, "a", data_a)
    btrfs_leg(machine, "b", data_b)

    pull_under_writes(machine)
    degrade(machine)
    replace(machine)
    machine.shutdown()
    (machine.state_dir / PULLED).unlink()
    copy(machine, renewed)

    moved = aside(renewed, STICK)
    boot(renewed, typed=recovery)
    written(renewed)
    renewed.succeed(f"test -s {FAST}/degraded")
    renewed.shutdown()
    moved.rename(renewed.state_dir / STICK)

    aside(renewed, FIRST)
    boot(renewed, fast=False)
    renewed.succeed(
        "grep -q '\\[2/1\\]' /proc/mdstat",
        f"test $(wc -l < {LOG[0]}) -eq {WRITES}",
    )
    renewed.fail(f"mountpoint -q {FAST}")


def join(machine: QemuMachine) -> None:
    partitions(machine, "b")
    for array, number in (("system", 2), ("fast", 3)):
        machine.succeed(
            *member("b", number, f"integrity-{array}-1"),
            f"mdadm /dev/md/{array} --add /dev/mapper/integrity-{array}-1",
            f"mdadm --grow /dev/md/{array} --raid-devices=2",
            f"mdadm --wait /dev/md/{array} || true",
        )
    machine.succeed(
        "test $(grep -c '\\[UU\\]' /proc/mdstat) -eq 2",
        f"grep -qx kept {FAST}/joined",
    )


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
    join(machine)
    machine.shutdown()

    aside(machine, FIRST)
    boot(machine, fast=False)
    machine.sleep(duration=TIMER)
    machine.succeed(
        "grep -A1 '^md_system : active' /proc/mdstat | grep -q '\\[2/1\\]'",
        "grep -qx kept /persist/joined",
    )
    machine.fail(f"mountpoint -q {FAST}")
    machine.fail("grep -q '^md_fast : active' /proc/mdstat")
