# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

ACTIVATED = (
    "journalctl --boot --unit=initrd-nixos-activation.service --output=cat"
)
IDENTITY = "cat /etc/machine-id"
INSTALLED = "nixos-enter --root {} --system {} --command true 2>&1"
SWITCH = "/run/current-system/bin/switch-to-configuration test"
SWITCHES = 2


def start(machine: QemuMachine) -> None:
    machine.start()
    machine.wait_for_unit("multi-user.target")


def expect_home_of(machine: QemuMachine, person: str, when: str) -> None:
    home = f"/home/{person}"
    for path in (home, f"{home}/.local", f"{home}/.local/state"):
        owner = machine.succeed(f"stat --format %U {path}").strip()
        if owner != person:
            message = f"{path} belongs to {owner} {when}, not to {person}"
            raise AssertionError(message)


def expect_folders(machine: QemuMachine, owners: dict[str, str]) -> None:
    for path, owner in owners.items():
        found = machine.succeed(f"stat --format '%U:%G %a' {path}").strip()
        if found != owner:
            message = f"{path} is of {found}, not of {owner}"
            raise AssertionError(message)


def expect_activation(said: str, *failures: str) -> None:
    failed = re.findall(r"snippet '(\S+)' failed", said)
    if failed != [*failures]:
        message = f"{failed} failed, not {failures}, in:\n{said}"
        raise AssertionError(message)


def expect_an_installation(machine: QemuMachine, person: str) -> None:
    home = f"persist/home/{person}"
    system = machine.succeed("readlink /run/current-system").strip()
    failures = (
        "monad-persistence",
        "createPersistentStorageDirs",
        "persist-files",
    )
    for root, make, failed in (
        ("/new", "mkdir persist", ()),
        ("/again", f"mkdir --parents {home} && chmod 750 {home}", ()),
        ("/blocked", "mkdir persist && touch persist/var", failures),
        ("/unmounted", "true", failures),
    ):
        machine.succeed(
            f"mkdir --parents {root}/etc && touch {root}/etc/NIXOS",
            f"mount --mkdir --bind /nix/store {root}/nix/store",
            f"cd {root} && {make}",
        )
        said = machine.succeed(INSTALLED.format(root, system))
        expect_activation(said, *failed)
    expect_folders(
        machine,
        {
            "/new/persist/var/log": "root:root 755",
            "/new/persist/home": "root:root 755",
            f"/new/{home}": "root:root 700",
            f"/again/{home}": "root:root 750",
        },
    )


def expect_after_a_reboot(machine: QemuMachine, *directories: str) -> None:
    files = [f"{directory}/kept" for directory in directories]
    machine.succeed(f"touch {' '.join(files)}")
    before = machine.succeed(IDENTITY)

    machine.wait_for_unit("systemd-machine-id-commit.service")
    machine.shutdown()
    start(machine)

    for kept in files:
        status, _ = machine.execute(f"test -e {kept}")
        if status != 0:
            message = f"{kept} is lost at the reboot"
            raise AssertionError(message)
    if machine.succeed(IDENTITY) != before:
        message = "/etc/machine-id changes at the reboot"
        raise AssertionError(message)


def main(
    machine: QemuMachine, directory: str, person: str, private: str
) -> None:
    start(machine)
    expect_home_of(machine, person, "at the first boot")
    said = machine.succeed(ACTIVATED)
    if "running activation script" not in said:
        message = f"no activation in the journal:\n{said}"
        raise AssertionError(message)
    expect_activation(said)
    root, own = "root:root 755", f"{person}:users"
    home = f"/persist/home/{person}"
    expect_folders(
        machine,
        {
            "/persist/var": root,
            "/persist/var/lib": root,
            f"/persist{directory}": root,
            "/persist/var/lib/seed": root,
            "/persist/home": root,
            home: f"{own} 700",
            f"{home}/.local": f"{own} 755",
            f"{home}/.local/state": f"{own} 755",
        },
    )

    closed = dict.fromkeys(
        (f"{home}/{private}", f"/home/{person}/{private}"), f"{own} 700"
    )
    expect_folders(machine, closed)

    machine.succeed(f"chmod 750 {home}", f"chmod 755 /home/{person}/{private}")
    expect_after_a_reboot(machine, directory, f"/home/{person}/{private}")
    expect_folders(machine, {home: f"{own} 750", **closed})
    expect_home_of(machine, person, "after a reboot")

    for switch in range(SWITCHES):
        machine.succeed(SWITCH)
        expect_home_of(machine, person, f"after switch {switch + 1}")

    expect_an_installation(machine, person)
