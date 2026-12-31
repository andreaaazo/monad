# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    FAST,
    FIRST,
    QUIET,
    RENEWED,
    REPLACES,
    RESUME,
    RETURN,
    SPARE,
    TIMER,
    WAIT,
    boot,
    expect,
    healthy,
    install,
    joining,
    node,
    opens,
    refused,
    replacing,
    unhealthy,
    whole,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

UNREAD = 74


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


def goes_on_with_a_closed_leg(machine: QemuMachine) -> None:
    disk, name = "/dev/disk/by-id/virtio-", "integrity-fast-0"
    leg = node(machine, name)
    start = machine.succeed(
        f"blkid --match-tag PARTUUID --output value {disk}a-part1"
    ).strip()
    machine.succeed(
        f"mdadm /dev/md/fast --fail {leg}",
        f"mdadm /dev/md/fast --remove {leg}",
        f"mdadm --zero-superblock {leg}",
        f"""echo '{{"new":"{disk}a","old":"{disk}z","start":"{start}"}}'"""
        f" > {REPLACES}",
        f"systemctl mask --runtime {RESUME}",
        f"systemctl restart {RETURN}",
        f"journalctl --boot --unit={RETURN}"
        f" | grep '{name} is new to md_fast' >/dev/null",
        f"systemctl unmask --runtime {RESUME}",
        f"integritysetup close {name}",
        f"systemctl start {RESUME}",
    )
    machine.wait_until_succeeds(f"test ! -e {REPLACES}", timeout=WAIT)
    whole(machine, "fast")
    expect(machine, "fast", {0: "in_sync", 1: "in_sync"})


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
    goes_on_with_a_closed_leg(machine)
    machine.succeed(f"grep -qx kept {FAST}/joined")
