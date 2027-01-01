# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
from statistics import median
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

A_SECOND = 0.9
ACTIVATED = (
    "journalctl --boot --unit=initrd-nixos-activation.service --output=cat"
)
BEGUN = (
    "journalctl --boot={} --output=short-monotonic"
    r" --grep='Mounting /sysroot/(run|etc)\.\.\.'"
)
CLOSED = "root:root 700"
COLLECTING = "systemctl list-units --no-legend 'systemd-coredump@*' | grep ."
CRASH = "({}) of user {} terminated abnormally with signal 11/SEGV"
CRASHES = (
    "journalctl --all --output=export"
    " | grep --text --only-matching --extended-regexp"
    r" 'token-in-the-[a-z]+|\(\S+\) of user [0-9]+ terminated.*/[A-Z]+'"
)
FAILED = 4
HELD = 0.3
HOLDS = 5
IDENTITY = "cat /etc/machine-id"
IN_A_ROW = (
    "for each in {1..8}; do"
    " mount --mkdir --types tmpfs trial /run/trial/$each; sleep 0.02; done;"
    " begun=$EPOCHREALTIME; systemd-mount --quiet --tmpfs /run/trial/held;"
    " echo $begun $EPOCHREALTIME; umount /run/trial/*"
)
INSTALLED = "nixos-enter --root {} --system {} --command true 2>&1"
MEMORIES = "find / /var/lib/systemd/coredump -maxdepth 1 -type f -name '*core*'"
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


def expect_no_wait_in_the_initrd(machine: QemuMachine, *boots: int) -> None:
    waits = []
    for boot in boots:
        said = machine.succeed(BEGUN.format(boot))
        before, after = re.findall(r"(?m)^\[ *([\d.]+)\]", said)
        waits.append(float(after) - float(before))
    if min(waits) > A_SECOND:
        message = f"the initrd waits between two mounts: {waits} seconds"
        raise AssertionError(message)


def expect_mounts_held_back_in_the_running_system(machine: QemuMachine) -> None:
    waits = []
    for _ in range(HOLDS):
        before, after = map(float, machine.succeed(IN_A_ROW).split())
        waits.append(after - before)
    if median(waits) < HELD:
        message = (
            "the running system holds no mount back after eight in a row,"
            f" {waits} seconds: what the initrd sets reached it"
        )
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


def expect_an_installation(machine: QemuMachine, directory: str) -> None:
    kept = f"persist{directory}"
    system = machine.succeed("readlink /run/current-system").strip()
    failures = ("monad-persistence", "createPersistentStorageDirs")
    for root, make, failed in (
        ("/new", "mkdir persist", ()),
        ("/again", f"mkdir --parents {kept} && chmod 750 {kept}", ()),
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
            f"/new/{kept}": "root:root 755",
            f"/again/{kept}": "root:root 750",
        },
    )


def crash(machine: QemuMachine, *people: str) -> None:
    for person in people:
        machine.fail(f"systemctl start crasher@{person}.service")
        machine.wait_until_fails(COLLECTING, timeout=30)
    memories = machine.succeed(MEMORIES).split()
    if memories:
        message = f"the memory of a crashed program is in {memories}"
        raise AssertionError(message)


def expect_only_the_names_of_the_crashed(
    machine: QemuMachine, *people: str
) -> None:
    users = [machine.succeed(f"id --user {name}").strip() for name in people]
    found = machine.succeed(CRASHES).splitlines()
    if found != [CRASH.format("crasher", user) for user in users]:
        message = f"the journal holds of the crashed programs: {found}"
        raise AssertionError(message)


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


def expect_after_the_last_reboot(machine: QemuMachine, person: str) -> None:
    machine.shutdown()
    start(machine)
    expect_home_of(machine, person, "after the last reboot")
    machine.succeed(f"test -e /home/{person}/.local/state/kept")
    expect_no_wait_in_the_initrd(machine, 0, -1, -2)


def expect_a_missing_folder_to_be_named(
    machine: QemuMachine, folder: str
) -> None:
    machine.succeed(f"umount {folder}", f"rmdir {folder}")
    machine.fail("systemctl restart bind-kept-folders.service")
    status, said = machine.execute(f"{SWITCH} 2>&1")
    if status != FAILED or f"{folder} is not kept" not in said:
        message = f"the switch ends with {status}, and says:\n{said}"
        raise AssertionError(message)


def main(
    machine: QemuMachine, directory: str, person: str, private: str
) -> None:
    start(machine)
    expect_mounts_held_back_in_the_running_system(machine)
    expect_home_of(machine, person, "at the first boot")
    said = machine.succeed(ACTIVATED)
    if "running activation script" not in said:
        message = f"no activation in the journal:\n{said}"
        raise AssertionError(message)
    expect_activation(said)
    root, own = "root:root 755", f"{person}:users"
    home, kept = f"/home/{person}", f"/persist/home/{person}"
    state = f"{kept}/.local/state"
    expect_folders(
        machine,
        {
            "/persist/var": root,
            "/persist/var/lib": root,
            f"/persist{directory}": root,
            "/persist/home": root,
            state: f"{own} 755",
        },
    )

    closed = {
        kept: CLOSED,
        f"{kept}/.local": CLOSED,
        f"{kept}/{private}": f"{own} 700",
        f"{home}/{private}": f"{own} 700",
    }
    expect_folders(machine, closed)

    machine.succeed(
        f"chmod 750 {state}",
        f"chmod 755 {kept} {home}/{private}",
    )
    crash(machine, "root", person)
    expect_after_a_reboot(
        machine, directory, f"{home}/{private}", f"{home}/.local/state"
    )
    expect_only_the_names_of_the_crashed(machine, "root", person)
    expect_folders(machine, {state: f"{own} 750", **closed})
    expect_home_of(machine, person, "after a reboot")

    machine.succeed(f"chown {person}: {kept} {kept}/.local")
    for switch in range(SWITCHES):
        machine.succeed(SWITCH)
        expect_home_of(machine, person, f"after switch {switch + 1}")
        expect_folders(machine, closed)

    expect_a_missing_folder_to_be_named(machine, f"{home}/.local/state")
    expect_after_the_last_reboot(machine, person)

    expect_an_installation(machine, directory)
