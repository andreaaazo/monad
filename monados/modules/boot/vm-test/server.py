# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import shutil
import time
from contextlib import contextmanager
from datetime import UTC, datetime
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    DISKS,
    ENROLLED,
    RECOVERY,
    ROOTS,
    WRITES,
    expect,
    hear,
    install_server,
    keep,
    mounted,
    secure_boot,
    start,
)

if TYPE_CHECKING:
    from collections.abc import Callable, Generator

    from steps import Server
    from test_driver.machine import QemuMachine

NAMES = ("/dev/disk/by-id/virtio-a", "/dev/disk/by-id/virtio-b")
CORE_STAMP = "EFI/monados/bios"
FIRST_DISK_FIRST = "-set device.a.bootindex=1"
SMALL_SECTORS = " ".join(
    f"-set device.b.{size}_block_size=512" for size in ("logical", "physical")
)
COUNTDOWN = re.compile(r"automatically in (\d+)s")


def entries(machine: QemuMachine, server: Server, *wanted: str) -> None:
    said = machine.succeed(server.efibootmgr)
    found = sorted(
        re.findall(r"^Boot.{4}[* ] (monadOS \d+)", said, re.MULTILINE)
    )
    if found != [f"monadOS {n}" for n in wanted]:
        message = f"the firmware holds the entries {found}, not {wanted}"
        raise AssertionError(message)


def slot_of(server: Server, disk: int, version: str) -> str:
    return (
        f"$(for slot in {server.partitions[disk]}/monados/?; do"
        f" {server.editenv} $slot/parameters list"
        f" | grep --line-regexp toplevel={version} >&2 && echo $slot;"
        " done; true)"
    )


def damage(
    machine: QemuMachine, server: Server, disk: int, version: str
) -> None:
    machine.succeed(f"echo X >>{slot_of(server, disk, version)}/initrd")


def aligned(
    machine: QemuMachine, *disks: int, end: str = "Deactivated successfully"
) -> None:
    for n in disks:
        machine.wait_until_succeeds(
            f"journalctl --boot --quiet --unit monad-boot-align-{n} --grep"
            f" '{end}'",
            timeout=60,
        )


def holds_both(machine: QemuMachine, server: Server, disk: int) -> None:
    aligned(machine, *range(len(server.partitions)))
    for version in (server.first, server.second):
        machine.succeed(
            f"slot={slot_of(server, disk, version)};"
            f" test $(readlink {ROOTS}/{disk}-${{slot: -1}}) = {version}"
        )


def in_line(machine: QemuMachine, server: Server, disk: int) -> None:
    holds_both(machine, server, disk)
    entries(machine, server, "0", "1")


def whole(machine: QemuMachine) -> None:
    state = "/sys/block/md_system/md"
    machine.wait_until_succeeds(
        f"grep -qx 0 {state}/degraded && grep -qx idle {state}/sync_action",
        timeout=120,
    )


def update_past_a_dead_disk(machine: QemuMachine, server: Server) -> None:
    machine.succeed(
        "echo 1 > /sys/block/$(basename $(realpath"
        " /dev/disk/by-id/virtio-a))/device/../remove",
    )
    said = machine.succeed(WRITES.format(server.second) + " 2>&1")
    if "disk 0 is left out: /dev/" not in said or "disk 1 is left" in said:
        message = f"the update names no disk, or the wrong one: {said}"
        raise AssertionError(message)


def update_with_a_dead_disk(machine: QemuMachine, server: Server) -> None:
    machine.succeed(f"{server.first}/bin/switch-to-configuration boot")
    update_past_a_dead_disk(machine, server)
    entries(machine, server, "1")
    machine.succeed(
        f"nix-store --load-db <{server.closure}/registration",
        f"{server.nh} clean all --no-gc --keep 1",
        "nix-store --gc --print-roots >/tmp/live",
        f"grep --fixed-strings '\"{ROOTS}/1-b\" -> {server.second}' /tmp/live",
        f"grep --fixed-strings '\"{ROOTS}/0-a\" -> {server.first}' /tmp/live",
        "sync",
    )


def start_from_each_disk(
    machine: QemuMachine, server: Server, kept: Path
) -> None:
    for disk in DISKS:
        keep(kept, machine.state_dir)
        (machine.state_dir / disk).unlink()
        start(machine)
        expect(machine, server, ("first", True), f"a blank disk for {disk}")
        machine.crash()


def update_while_md_lacks_a_disk(
    machine: QemuMachine, server: Server, kept: Path
) -> None:
    keep(kept, machine.state_dir)
    start(machine)
    mounted(machine, *server.partitions)
    aligned(machine, *range(len(server.partitions)))
    out = "/dev/mapper/integrity-system-0"
    machine.succeed(f"mdadm /dev/md/system --fail {out} --remove {out}")
    said = machine.succeed(WRITES.format(server.second) + " 2>&1")
    if "disk 0 is left out: md " not in said or "disk 1 is left" in said:
        message = f"the update names no disk, or the wrong one: {said}"
        raise AssertionError(message)
    entries(machine, server, "1")
    taken = f'test -n "{slot_of(server, 0, server.second)}"'
    machine.fail(taken)
    machine.succeed("systemctl restart monad-disks-return")
    whole(machine)
    machine.succeed("systemctl restart monad-boot-align-0")
    machine.wait_until_fails(
        "systemctl is-active monad-boot-align-0", timeout=60
    )
    machine.succeed(taken)
    in_line(machine, server, 0)
    machine.crash()


def update_without_a_disk(
    machine: QemuMachine, server: Server, kept: Path
) -> None:
    newest = server.partitions[1]
    keep(kept, machine.state_dir)
    start(machine)
    mounted(machine, *server.partitions)
    update_with_a_dead_disk(machine, server)
    machine.crash()
    old = machine.state_dir / DISKS[0]
    old.rename(aside := machine.state_dir / "old.qcow2")
    start(machine)
    expect(machine, server, ("second", True), "updated with a dead disk")
    waits = COUNTDOWN.findall(machine.get_console_log())
    if max(map(int, waits)) != server.wait:
        message = f"the menu waits {waits} s, not those of the newest version"
        raise AssertionError(message)
    aligned(machine, 1)
    entry = re.findall(
        r"^Boot(.{4})[* ] monadOS",
        machine.succeed(server.efibootmgr),
        re.MULTILINE,
    )
    machine.succeed(
        f"rm {newest}/EFI/BOOT/BOOTX64.EFI",
        f"{server.efibootmgr} --bootnum {entry[0]} --delete-bootnum",
    )
    machine.shutdown()
    aside.replace(old)


def old_disk_back(machine: QemuMachine, server: Server) -> None:
    start(machine)
    expect(machine, server, ("second", True), "started by the old disk")
    whole(machine)
    in_line(machine, server, 0)
    machine.shutdown()
    (machine.state_dir / DISKS[1]).unlink()
    start(machine)
    expect(machine, server, ("second", True), "the disk that was old, alone")


def put_the_blank_disk_in(machine: QemuMachine, recovery: str) -> None:
    disk = "/dev/disk/by-id/virtio-"
    machine.wait_until_succeeds("test -e /dev/mapper/fast-0", timeout=60)
    machine.succeed(
        f"echo {recovery} | script --quiet --return --command"
        f" 'monad-disks replace {disk}dead {disk}b' /dev/null || test $? -eq 3"
    )


def blank_disk_back(
    machine: QemuMachine, server: Server, recovery: str
) -> None:
    old, blank = server.partitions
    put_the_blank_disk_in(machine, recovery)
    in_line(machine, server, 1)
    machine.succeed(f"rm --recursive {old}/EFI")
    damage(machine, server, 0, server.second)
    machine.shutdown()
    (machine.state_dir / DISKS[0]).rename(aside := machine.state_dir / "aside")
    shutil.copyfile(machine.state_dir / DISKS[1], machine.state_dir / "new")
    start(machine)
    expect(machine, server, ("second", True), "the blank disk, alone")
    machine.crash()
    aside.replace(machine.state_dir / DISKS[0])
    (machine.state_dir / "new").replace(machine.state_dir / DISKS[1])
    start(machine)
    expect(machine, server, ("second", True), "started by the blank disk")
    mounted(machine, old, blank)
    in_line(machine, server, 0)
    machine.succeed(
        f"test -e {old}/EFI/BOOT/BOOTX64.EFI",
        "cmp"
        f" {slot_of(server, 0, server.second)}/initrd"
        f" {slot_of(server, 1, server.second)}/initrd",
    )
    for disk in range(len(server.partitions)):
        damage(machine, server, disk, server.second)
    machine.shutdown()
    start(machine)
    expect(machine, server, ("first", True), "each newest copy damaged")
    machine.shutdown()


def installed(
    installer: QemuMachine, machine: QemuMachine, server: Server
) -> tuple[Path, str]:
    keys, said = install_server(installer, server)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    start(machine)
    secure_boot(machine, "on")
    expect(machine, server, ("first", True), "a server just installed")
    mounted(machine, *server.partitions)
    aligned(machine, *range(len(server.partitions)))
    machine.succeed(f"{server.first}/bin/switch-to-configuration boot")
    entries(machine, server, "0", "1")
    machine.shutdown()
    kept = machine.state_dir / "kept"
    keep(machine.state_dir, kept)
    return kept, RECOVERY.findall(said)[0]


def run_apart(
    machines: tuple[QemuMachine, QemuMachine],
    server: Server,
    kept: Path,
    apart: Path,
) -> None:
    for disk, machine in enumerate(machines):
        keep(kept, machine.state_dir)
        (machine.state_dir / DISKS[1 - disk]).unlink()
        machine.start()
        hear(machine, "waiting up to 90 seconds", 60)
    apart.mkdir()
    for disk, machine in enumerate(machines):
        machine.wait_for_unit("multi-user.target")
        mounted(machine, server.partitions[disk])
        aligned(machine, disk)
        machine.succeed(f"echo {disk} >/persist/disk", "sync")
        if disk:
            machine.succeed(WRITES.format(server.second), "sync")
        machine.shutdown()
        shutil.copyfile(machine.state_dir / DISKS[disk], apart / DISKS[disk])


def runs_from(
    machine: QemuMachine,
    server: Server,
    disk: int,
    why: str,
    end: str = "Deactivated successfully",
) -> tuple[int, int]:
    mounted(machine, *server.partitions)
    aligned(machine, disk, end=end)
    ran, reason, turn, started = machine.succeed(
        "cat /persist/disk /run/monad-disks-start",
        f"{server.editenv} {server.partitions[disk]}/monados/turn list"
        " | grep '^turn='",
        "stat --format=%Y /run/monad-disks-start",
    ).split()
    if [ran, reason] != [str(disk), why]:
        message = f"disk {ran} runs, by {reason}: not {disk}, by {why}"
        raise AssertionError(message)
    return int(turn.removeprefix("turn=")), int(started)


def told(machine: QemuMachine, *words: str) -> str:
    _, status = machine.execute("runuser --user nobody -- monad-disks status")
    for word in words:
        if word not in status:
            message = f"the status does not say {word}: {status}"
            raise AssertionError(message)
    return status


def lose_the_clock(machine: QemuMachine, server: Server, turn: int) -> None:
    machine.succeed(
        "hwclock --set --utc --noadjfile --date='2000-01-01 00:00:00'", "sync"
    )
    machine.reboot()
    machine.wait_for_unit("multi-user.target")
    lost, _ = runs_from(machine, server, 1, "version")
    if lost != turn + 1:
        message = f"with a clock at zero the number is {lost}, after {turn}"
        raise AssertionError(message)


def set_the_clock(machine: QemuMachine, server: Server) -> int:
    status = told(
        machine,
        "the clock had lost the time when",
        "run sudo systemctl reboot, but only once the clock is right",
    )
    command = status.split("wrong, run ")[1].split(", with the time")[0]
    machine.fail(command)
    now = datetime.now(UTC).strftime("%Y-%m-%d %H:%M:%S")
    machine.succeed(command.replace("YYYY-MM-DD HH:MM", now))
    if "it still says" in told(machine, "the last line of the menu"):
        message = "the clock is right, and the status asks to set it again"
        raise AssertionError(message)
    machine.reboot()
    machine.wait_for_unit("multi-user.target")
    turn, started = runs_from(machine, server, 1, "version")
    if turn != started:
        message = f"once the clock is set the number is {turn}, not {started}"
        raise AssertionError(message)
    return turn


def start_from_the_menu(machine: QemuMachine) -> None:
    machine.start()
    hear(machine, "GNU GRUB", 60)
    machine.send_key("end")
    machine.send_key("ret")
    hear(machine, "GNU GRUB", 60)
    machine.send_key("home")
    machine.send_key("ret")
    machine.wait_for_unit("multi-user.target")


def choose_the_other_disk(machine: QemuMachine, server: Server) -> None:
    machine.start(allow_reboot=True)
    machine.wait_for_unit("multi-user.target")
    turn, started = runs_from(machine, server, 1, "version")
    if turn != started:
        message = f"the number of a start is {turn}, not its time, {started}"
        raise AssertionError(message)
    entry = machine.succeed(
        f"findmnt --noheadings --output PARTUUID {server.partitions[0]}"
    )
    told(
        machine,
        f"in use: {NAMES[1]}; last written ",
        "taken for the version that the menu started",
        f"set aside: {NAMES[0]}, last written ",
        f"; in the menu, Disk {entry[:8]}\n",
    )
    lose_the_clock(machine, server, turn)
    last = set_the_clock(machine, server)
    damage(machine, server, 0, server.first)
    machine.shutdown()
    start_from_the_menu(machine)
    expect(machine, server, ("first", True), "a disk chosen in the menu")
    turn, _ = runs_from(machine, server, 0, "menu", "disk 0 lacks a whole copy")
    if turn != -(last + 1):
        message = f"the number of the disk chosen is {turn}, beside {last}"
        raise AssertionError(message)
    told(machine, "for this time alone", "taken by hand, in the menu")
    machine.succeed(WRITES.format(server.second), "sync")
    machine.crash()
    machine.start(allow_reboot=True)
    turn, _ = runs_from(machine, server, 1, "version")
    told(machine, f"{NAMES[0]} was written after the disk in use")
    lose_the_clock(machine, server, turn)
    machine.shutdown()


def start_without_the_other(machine: QemuMachine) -> None:
    (machine.state_dir / DISKS[1]).rename(machine.state_dir / "away")
    machine.start()
    hear(machine, "waiting up to 90 seconds", 60)


def go_on_after_the_other_died(machine: QemuMachine, server: Server) -> None:
    machine.wait_for_unit("multi-user.target")
    mounted(machine, server.partitions[0])
    aligned(machine, 0)
    machine.shutdown()
    (machine.state_dir / "away").rename(machine.state_dir / DISKS[1])
    start(machine)
    runs_from(machine, server, 0, "version")
    told(machine, f"{NAMES[1]} last ran with a clock that had lost")
    for version in (server.first, server.second):
        damage(machine, server, 0, version)
    machine.shutdown()
    start(machine)
    runs_from(machine, server, 0, "version")
    wait_for_a_choice(machine, server)


def keep_the_disk_chosen(machine: QemuMachine, server: Server) -> None:
    start_from_the_menu(machine)
    runs_from(machine, server, 0, "menu")
    machine.succeed(
        "sysctl dev.raid.speed_limit_min=1000 dev.raid.speed_limit_max=1000",
        '(timeout 120 sh -c \'until grep -q "Type erase" /run/asks;'
        " do sleep 0.1; done'; echo erase) | script --quiet --return --flush"
        f" --command 'monad-disks keep {NAMES[0]}' /run/asks",
        "grep --line-regexp recover /sys/block/md_system/md/sync_action",
    )
    machine.crash()
    start(machine)
    runs_from(machine, server, 0, "version")
    whole(machine)
    machine.shutdown()
    start(machine)
    runs_from(machine, server, 0, "version")
    expect(machine, server, ("first", True), "the disk that was kept")
    aligned(machine, 1, end="disk 1 is left alone")
    machine.succeed(WRITES.format(server.second), "sync")
    machine.shutdown()
    start(machine)
    in_line(machine, server, 1)
    machine.shutdown()


def wait_for_a_choice(machine: QemuMachine, server: Server) -> None:
    slots = f"{server.partitions[0]}/monados"
    machine.succeed(
        f"cp --recursive {slots}/a {slots}/trial",
        f"{server.editenv} {slots}/trial/tried create",
        f"for slot in {slots}/{{a,b,trial}};"
        " do echo X"
        " | tee --append $slot/{grub.cfg,initrd,kernel,parameters}; done",
        "sync",
    )
    machine.shutdown()
    machine.start()
    hear(machine, "GNU GRUB", 60)
    time.sleep(10)
    said = machine.get_console_log().rsplit("GNU GRUB", 1)[1]
    if "Booting" in said or " on trial" in said:
        message = f"an older half starts alone, the newest damaged: {said}"
        raise AssertionError(message)
    machine.send_key("ret")
    hear(machine, "GNU GRUB", 60)
    machine.crash()


def halves(
    installer: QemuMachine,
    machine: QemuMachine,
    beside: QemuMachine,
    server: Server,
) -> None:
    kept, _ = installed(installer, machine, server)
    shutil.copyfile(machine.efi_vars_path, beside.efi_vars_path)
    apart = machine.state_dir / "apart"
    try:
        run_apart((beside, machine), server, kept, apart)
        keep(apart, machine.state_dir)
        choose_the_other_disk(machine, server)
        start_without_the_other(machine)
        keep(apart, beside.state_dir)
        keep_the_disk_chosen(beside, server)
        go_on_after_the_other_died(machine, server)
    finally:
        beside.crash()


def by_bios(
    create_machine: Callable[..., QemuMachine],
    vm: str,
    name: str,
    disks: Path,
    options: str,
) -> QemuMachine:
    made = create_machine(f"QEMU_OPTS='{options}' {vm}", name=name)
    keep(disks, made.state_dir)
    return made


@contextmanager
def running(machine: QemuMachine) -> Generator[None]:
    machine.start()
    try:
        yield
    finally:
        machine.crash()


def started_by_bios(
    machine: QemuMachine, server: Server, version: str, disk: str, case: str
) -> None:
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, (version, True), f"by BIOS, {case}")
    machine.succeed(
        "test ! -e /sys/firmware/efi",
        f"grep --fixed-strings 'BOOT_IMAGE=({disk},gpt1)/' /proc/cmdline",
    )


def move_from_uefi(machine: QemuMachine, server: Server) -> None:
    with running(machine):
        started_by_bios(machine, server, "first", "hd0", "moved from UEFI")
        mounted(machine, *server.partitions)
        aligned(machine, *range(len(server.partitions)))
        update_past_a_dead_disk(machine, server)
        machine.succeed("sync")
    with running(machine):
        case = "the disk of the newest hidden from GRUB"
        started_by_bios(machine, server, "first", "hd0", case)
        whole(machine)
        holds_both(machine, server, 0)
        machine.shutdown()


def join_by_bios(machine: QemuMachine, server: Server, recovery: str) -> None:
    old, new = server.partitions
    (machine.state_dir / DISKS[1]).unlink()
    with running(machine):
        started_by_bios(machine, server, "second", "hd0", "back in line")
        put_the_blank_disk_in(machine, recovery)
        whole(machine)
        holds_both(machine, server, 1)
        machine.succeed(
            f"cmp {old}/{CORE_STAMP} {new}/{CORE_STAMP}",
            f"umount {old}",
            f"dd if=/dev/zero of={NAMES[0]}-part1 bs=1M count=64 oflag=direct",
        )
        machine.shutdown()


def start_by_bios(
    create_machine: Callable[..., QemuMachine],
    vm: str,
    server: Server,
    kept: Path,
    recovery: str,
) -> None:
    moved = by_bios(create_machine, vm, "moved", kept, FIRST_DISK_FIRST)
    move_from_uefi(moved, server)
    joined = by_bios(
        create_machine,
        vm,
        "joined",
        moved.state_dir,
        f"{FIRST_DISK_FIRST} {SMALL_SECTORS}",
    )
    join_by_bios(joined, server, recovery)
    alone_now = by_bios(
        create_machine,
        vm,
        "alone",
        joined.state_dir,
        f"-set device.b.bootindex=1 {SMALL_SECTORS}",
    )
    (alone_now.state_dir / DISKS[0]).unlink()
    for machine, disk, case in (
        (alone_now, "hd0", "the disk that joined, alone"),
        (joined, "hd1", "the first disk with its core and no menu"),
    ):
        with running(machine):
            started_by_bios(machine, server, "second", disk, case)


def alone(
    installer: QemuMachine,
    machine: QemuMachine,
    server: Server,
    create_machine: Callable[..., QemuMachine],
    vm: str,
) -> None:
    kept, recovery = installed(installer, machine, server)
    start_from_each_disk(machine, server, kept)
    update_while_md_lacks_a_disk(machine, server, kept)
    start_by_bios(create_machine, vm, server, kept, recovery)


def servers(
    installer: QemuMachine, machine: QemuMachine, server: Server
) -> None:
    kept, recovery = installed(installer, machine, server)
    update_without_a_disk(machine, server, kept)
    old_disk_back(machine, server)
    blank_disk_back(machine, server, recovery)
