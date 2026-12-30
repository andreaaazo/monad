# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import shutil
from dataclasses import dataclass
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    ARCHIVE,
    DISKS,
    ENROLLED,
    PROFILE,
    Versions,
    expect,
    make_keys,
    secure_boot,
    start,
    started,
)

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

OTHER = "/dev/disk/by-id/virtio-other"
DEVICE = "/dev/disk/by-id/virtio-esp"
ESP = "/boot"
ENTRY = re.compile(r"Boot[0-9A-F]{4}[* ] monadOS(\s|$)")
INSMOD = re.compile(r"^\s*insmod\s+(\S+)", re.MULTILINE)
BIOS_ONLY = frozenset({"vbe"})

SIGNATURE = -1


@dataclass(frozen=True)
class Boot(Versions):
    seal: str
    modules: str
    efibootmgr: str
    editenv: str
    older: str
    first_menu: str
    second_menu: str


def install(installer: QemuMachine, monados: QemuMachine, boot: Boot) -> Path:
    installer.start()
    installer.wait_for_unit("multi-user.target")
    keys = make_keys(installer, boot)
    installer.succeed(
        f"echo 'type=uefi' | sfdisk --label gpt {OTHER}",
        f"echo 'type=uefi' | sfdisk --label gpt {DEVICE}",
        "udevadm settle",
        f"mkfs.vfat -n OTHER {OTHER}-part1",
        "udevadm control --stop-exec-queue",
        f"mkfs.vfat -F 32 -n ESP {DEVICE}-part1",
        f"mount --mkdir --types vfat {DEVICE}-part1 {ESP}",
        "udevadm control --start-exec-queue",
        f"{boot.first}/bin/switch-to-configuration boot",
        f"mount --mkdir --types vfat {OTHER}-part1 /mnt/other",
        "mkdir /mnt/other/monados",
        f"cp {ESP}/monados/boot.cfg {ESP}/monados/boot.cfg.sig"
        " /mnt/other/monados",
        "umount /mnt/other",
        f"umount {ESP}",
    )
    installer.shutdown()
    for disk in DISKS:
        shutil.copyfile(installer.state_dir / disk, monados.state_dir / disk)
    return keys


def give_keys(machine: QemuMachine, boot: Boot, keys: Path) -> None:
    status, _ = machine.execute(f"test -d {boot.target}")
    if status != 0:
        parent = Path(boot.target).parent
        machine.copy_from_host(str(keys / Path(ARCHIVE).name), ARCHIVE)
        machine.succeed(
            f"mkdir --parents {parent}",
            f"tar --extract --file {ARCHIVE} --directory {parent}",
            f"chmod --recursive go-rwx {boot.target}",
        )


def cut(
    machine: QemuMachine,
    boot: Boot,
    steps: list[str],
    done: int,
    toward: tuple[str, str],
) -> None:
    toplevel, menu = toward
    machine.succeed(f"rm --force {ESP}/grub/grub.cfg.sig")
    if done >= 0:
        machine.succeed(
            f"test $(grep --count monad-boot-seal {menu}) -eq 1",
            f"grep --invert-match monad-boot-seal {menu} >/tmp/menu",
            f"bash /tmp/menu {toplevel}",
        )
    if done > 0:
        machine.succeed(
            f"{boot.seal} --bootspec {toplevel}/boot.json"
            f" {' '.join(steps[:done])}"
        )
    machine.succeed("sync")
    machine.crash()


def wanted(steps: list[str], done: int, *, secure: bool) -> tuple[str, bool]:
    if done == SIGNATURE:
        return "first", secure
    if secure and done <= steps.index("commit"):
        return "first", True
    return "second", False


def described(steps: list[str], done: int) -> str:
    if done == SIGNATURE:
        return "the signature of the menu removed"
    if done == 0:
        return "the menu written"
    return f"the menu written, then {', '.join(steps[:done])}"


def loads_only_image_modules(machine: QemuMachine, boot: Boot) -> None:
    menu = machine.succeed(f"cat {ESP}/grub/grub.cfg")
    missing = set(INSMOD.findall(menu)) - BIOS_ONLY - set(boot.modules.split())
    if missing:
        message = (
            f"NixOS's menu loads modules the image lacks: {sorted(missing)}"
        )
        raise AssertionError(message)


def stale_entry(machine: QemuMachine, boot: Boot) -> None:
    machine.succeed(
        f"{boot.efibootmgr} --create --disk {OTHER} --part 1 --label monadOS"
        " --loader '\\EFI\\monados\\grubx64.efi'",
        f"{boot.first}/bin/switch-to-configuration boot",
    )
    partuuid = machine.succeed(
        f"lsblk --noheadings --nodeps --output PARTUUID {DEVICE}-part1"
    )
    ours = [
        line.lower()
        for line in machine.succeed(boot.efibootmgr).splitlines()
        if ENTRY.match(line)
    ]
    if len(ours) != 1 or partuuid.strip().lower() not in ours[0]:
        message = f"after a rebuild the entries monadOS are {ours}"
        raise AssertionError(message)


def newest_first(machine: QemuMachine, boot: Boot, mode: str) -> None:
    machine.succeed(f"{boot.second}/bin/switch-to-configuration boot")
    cut(machine, boot, [], 0, (boot.first, boot.first_menu))
    start(machine)
    expect(
        machine,
        boot,
        ("second", True) if mode == "on" else ("first", False),
        f"Secure Boot {mode}, the second version the newest slot, cut with"
        " the menu of the first written",
    )


def older(machine: QemuMachine, boot: Boot, mode: str) -> None:
    environment = f"{ESP}/grub/grubenv"
    machine.succeed(
        f"mkdir --parents $(dirname {PROFILE})",
        f"ln --symbolic --no-target-directory {boot.first} {PROFILE}-1-link",
        f"{boot.second}/bin/switch-to-configuration boot",
        f"{boot.editenv} {environment} create",
        f"{boot.editenv} {environment} set 'next_entry={boot.older}>0>0'",
        f"{boot.seal} files",
        "sync",
    )
    machine.shutdown()
    start(machine)
    expect(
        machine,
        boot,
        ("first", False),
        f"Secure Boot {mode}, the first version from the submenu of older"
        " versions",
    )


def run(
    machine: QemuMachine, boot: Boot, mode: str, variables: Path, keys: Path
) -> None:
    shutil.copyfile(variables, machine.efi_vars_path)
    start(machine)
    give_keys(machine, boot, keys)
    secure_boot(machine, mode)
    expect(machine, boot, ("first", False), f"Secure Boot {mode}, installed")
    loads_only_image_modules(machine, boot)
    if mode == "on":
        stale_entry(machine, boot)

    steps = machine.succeed(f"{boot.seal} --steps").split()
    for done in range(SIGNATURE, len(steps) + 1):
        machine.succeed(f"{boot.first}/bin/switch-to-configuration boot")
        cut(machine, boot, steps, done, (boot.second, boot.second_menu))
        start(machine)
        expect(
            machine,
            boot,
            wanted(steps, done, secure=mode == "on"),
            f"Secure Boot {mode}, cut with {described(steps, done)}",
        )

    newest_first(machine, boot, mode)
    older(machine, boot, mode)

    for _ in range(2):
        machine.succeed(f"{boot.first}/bin/switch-to-configuration boot")
    machine.crash()
    start(machine)
    version, _ = started(machine, boot)
    if version != "first":
        message = (
            f"Secure Boot {mode}: a rebuild with no change started {version}"
        )
        raise AssertionError(message)
    machine.shutdown()


def main(installer: QemuMachine, monados: QemuMachine, boot: Boot) -> None:
    keys = install(installer, monados, boot)
    for mode, variables in (
        ("on", keys / Path(ENROLLED).name),
        ("off", Path(boot.template)),
    ):
        run(monados, boot, mode, variables, keys)
