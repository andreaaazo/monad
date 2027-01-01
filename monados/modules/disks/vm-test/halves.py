# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import shutil
from typing import TYPE_CHECKING

from steps import (
    APART,
    CHECKS,
    FAST,
    FIRST,
    KEPT,
    PULLED,
    RAN,
    RETURN,
    WAIT,
    asked,
    boot,
    copied_whole,
    expect,
    install,
    member,
    partitions,
    pull_under_writes,
    roomy,
    run_apart,
    unhealthy,
    whole,
    written,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

STARTS = 6

LATER = (
    "  /dev/disk/by-id/virtio-a was written after the disk in use, if the clock"
    " was right: its files may be newer\n"
)
NEWER = (
    "  /dev/disk/by-id/virtio-a looked newer than the disk in use at an earlier"
    " start: its files may be newer\n"
)


def runs(machine: QemuMachine, serial: str) -> None:
    expect(machine, "system", {"ab".index(serial): "in_sync"})
    machine.succeed(
        f"grep -q ' /persist/{serial}$' /persist/sums",
        "sha256sum --check --status /persist/sums",
    )


def light(machine: QemuMachine) -> None:
    legs = machine.succeed("dmsetup table --target integrity").splitlines()
    heavy = [leg for leg in legs if "journal_sectors:16072" not in leg]
    if not legs or heavy:
        message = f"each leg has a journal of 8 MiB, but {heavy} of {legs}"
        raise AssertionError(message)
    queued = [
        line
        for line in machine.succeed("dmsetup table --target crypt").splitlines()
        if "no_read_workqueue" not in line
    ]
    if queued:
        message = f"what lies on two fast disks reads with no queue: {queued}"
        raise AssertionError(message)


def brings_an_old_disk_back(machine: QemuMachine) -> None:
    boot(machine)
    roomy(machine)
    light(machine)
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
