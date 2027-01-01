# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from keyboard import TRACED
from steps import (
    BOOT,
    BUILD,
    CHECKS,
    DONE,
    FOLDER,
    HOST,
    NOTHING,
    SERIAL_LOGIN,
    UPDATES,
    answer,
    erase,
    expect,
    follow,
    hear,
    launch,
    log_in,
    running,
    switch,
)

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

FIRST = (
    'test "$(stat --format %W /persist/monad/flake.nix)" -lt'
    ' "$(stat --format %W /nix/var/nix/profiles/system)" && echo first'
)

WHOLE = (
    "nix store verify --recursive --no-trust /run/current-system && echo whole"
)


def check_cuts(installer: QemuMachine, installed: QemuMachine) -> None:
    follow(installer, "updating GRUB 2 menu", BUILD)
    switch(installer, "stop", "paused")
    with running(installed):
        hear(installed, NOTHING, BOOT)
    switch(installer, "cont", "running")

    follow(installer, "monad-boot-seal: entry", BUILD)
    switch(installer, "stop", "paused")
    with running(installed):
        log_in(installed)
        expect(installed, "state", CHECKS["state"], "running")
        expect(installed, "repository", FIRST, "first")
        expect(installed, "folder", CHECKS["folder"], FOLDER)
        expect(installed, "updates", CHECKS["updates"], UPDATES)
        expect(installed, "store", WHOLE, "whole")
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
        f" -smbios type=11,value={SERIAL_LOGIN} {TRACED}",
        name="installed",
    )
    installer.start()
    follow(installer, "Welcome to NixOS", BOOT)
    launch(installer, f"installer install {HOST}")
    answer(installer, "Start from this USB stick again", "y", BUILD)
    erase(installer, 1)
    check_cuts(installer, installed)
    follow(installer, DONE, BUILD)
