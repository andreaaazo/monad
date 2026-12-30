# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from steps import (
    BOOT,
    BUILD,
    CHECKS,
    DONE,
    INSTALL,
    NOTHING,
    SERIAL_LOGIN,
    answer,
    erase,
    expect,
    follow,
    hear,
    log_in,
    switch,
)

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

FIRST = (
    'test "$(stat --format %W /persist/monad/monados)" -lt'
    ' "$(stat --format %W /nix/var/nix/profiles/system)" && echo first'
)

WHOLE = (
    "nix store verify --recursive --no-trust /run/current-system && echo whole"
)


def check_cuts(installer: QemuMachine, installed: QemuMachine) -> None:
    follow(installer, "updating GRUB 2 menu", BUILD)
    switch(installer, "stop", "paused")
    installed.start()
    hear(installed, NOTHING, BOOT)
    installed.crash()
    switch(installer, "cont", "running")

    follow(installer, "monad-boot-seal: entry", BUILD)
    switch(installer, "stop", "paused")
    installed.start()
    log_in(installed)
    expect(installed, "state", CHECKS["state"], "running")
    expect(installed, "repository", FIRST, "first")
    expect(installed, "store", WHOLE, "whole")
    installed.crash()
    switch(installer, "cont", "running")


def cut_and_install(
    installer: QemuMachine,
    create_machine: Callable[..., QemuMachine],
    emulator: str,
    firmware: str,
) -> None:
    read_only = "snapshot=on,file.locking=off,file"
    flash = "-drive if=pflash,format=raw,unit"
    installed = create_machine(
        f"{emulator} -machine q35,accel=kvm -cpu host -smp 4 -m 4096 -nic none"
        f" {flash}=0,readonly=on,file={firmware}"
        f" {flash}=1,{read_only}={installer.efi_vars_path}"
        " -device virtio-blk-pci,drive=main,serial=main"
        " -drive if=none,id=main,format=qcow2,"
        f"{read_only}={installer.state_dir}/empty0.qcow2"
        f" -smbios type=11,value={SERIAL_LOGIN}",
        name="installed",
    )
    installer.start()
    answer(installer, "Welcome to NixOS", INSTALL, BOOT)
    answer(installer, "Start from this USB stick again", "y", BUILD)
    erase(installer, 1)
    try:
        check_cuts(installer, installed)
    finally:
        installed.crash()
    follow(installer, DONE, BUILD)
