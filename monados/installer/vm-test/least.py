# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

from typing import TYPE_CHECKING

from server import enter_server, make_disks, make_server, reach_erase
from steps import (
    BOOT,
    BUILD,
    CHECKS,
    DONE,
    SERIAL_LOGIN,
    follow,
    interview,
    launch,
    reply,
    running,
    serve,
    stops,
)

if TYPE_CHECKING:
    from collections.abc import Callable

    from test_driver.machine import QemuMachine

LEAST = "least"
NOBODY = "no real person has an SSH key"
PERSON_FOLDER = "/root/monad/people/alice"

SERVED = {
    CHECKS["state"]: "running",
    CHECKS["failed"]: "0",
    CHECKS["host"]: LEAST,
    "monad-disks status >/dev/null && echo whole"
    " || monad-disks status || true": "whole",
    f"grep --quiet graphics_card /persist/monad/hosts/{LEAST}/facter.json"
    " && echo installed with a card": "installed with a card",
    "cat /sys/bus/pci/devices/*/class | grep --count ^0x03 || true": "0",
}


def bring_person(installer: QemuMachine, key: str) -> None:
    launch(installer, f"installer install {LEAST}")
    interview(installer, (("Exactly one", ("server",)),))
    stops(installer, NOBODY)
    reply(
        installer,
        f"mkdir --parents {PERSON_FOLDER} && echo"
        f" '{{ sshKeys.laptop = \"{key}\"; }}' >{PERSON_FOLDER}/person.nix",
    )


def install_least(
    create_machine: Callable[..., QemuMachine],
    sizes: dict[str, int],
    paths: dict[str, str],
) -> None:
    flash = "-drive if=pflash,format=raw,unit"
    installer = create_machine(
        f"{paths['emulator']} -machine q35,accel=kvm -smp 2 -m 4096"
        f" {flash}=0,readonly=on,file={paths['firmware']}"
        f" {flash}=1,file=variables {paths['disks']} {paths['medium']}"
        f" -smbios type=11,value={SERIAL_LOGIN}",
        name="installer",
    )
    alone = {"disks": f"{paths['disks']} -vga none"}
    installed = make_server(installer, create_machine, paths | alone)
    make_disks(installer, sizes)
    with running(installer):
        follow(installer, "Welcome to NixOS", BOOT)
        bring_person(installer, paths["public"])
        reach_erase(installer, LEAST, serve(("QEMU HARDDISK",)))
        reply(installer, "erase")
        follow(installer, "copying path", BUILD)
        follow(installer, DONE, BUILD)
        reply(installer, "poweroff")
        installer.wait_for_shutdown(BOOT)
    enter_server(installer, installed, paths, SERVED)
