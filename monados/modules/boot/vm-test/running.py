# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import shutil
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    ENROLLED,
    HUNG,
    REFUSED,
    ROOTS,
    UNWRITTEN,
    WRITES,
    goes_back,
    hear,
    install_server,
    keep,
    special,
    starts,
    stays,
    warned,
)

if TYPE_CHECKING:
    from steps import Server
    from test_driver.machine import QemuMachine

LOCK = "/run/nixos/switch-to-configuration.lock"


def switch(machine: QemuMachine, version: str, *actions: str) -> None:
    for action in actions:
        machine.succeed(f"{version}/bin/switch-to-configuration {action}")


def refused(machine: QemuMachine, version: str, why: str) -> None:
    said = machine.fail(f"{version}/bin/switch-to-configuration switch 2>&1")
    if f"nothing was written: {why}" not in said:
        message = f"{version} is refused for another reason: {said}"
        raise AssertionError(message)


def spared(machine: QemuMachine) -> None:
    said = machine.succeed(
        "cat /proc/$(pgrep --full '^@monad-guard$')/oom_score_adj"
    )
    if said != "-1000\n":
        message = f"memory that runs out may kill the guard: {said}"
        raise AssertionError(message)


def hears(machine: QemuMachine) -> None:
    folder = int(machine.succeed("stat --format=%i /run/nixos"))
    machine.succeed(
        f"grep --quiet '^inotify .* ino:{folder:x} .* mask:8 '"
        " /proc/$(pgrep --full '^@monad-guard$')/fdinfo/*"
    )


def first_started(
    installer: QemuMachine, machine: QemuMachine, server: Server
) -> str:
    keys, _ = install_server(installer, server)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    starts(machine, server, "first", "a server just installed")
    return special(machine, server, "third")


def lack_a_disk(machine: QemuMachine, server: Server) -> None:
    fewer = special(machine, server, "fewer")
    disk = "/dev/disk/by-id/virtio-b"
    refused(
        machine,
        fewer,
        f"{fewer} does not declare these disks, which are in use: {disk}. ",
    )
    machine.succeed(f"monad-boot without {disk}")
    refused(machine, fewer, f"{server.first} runs, not")


def fill(machine: QemuMachine, n: int, partition: str) -> None:
    room = f"$(($(stat --file-system --format=%a*%S {partition})))"
    takes = f"fallocate --keep-size --length {room} {partition}/full"
    machine.succeed(
        f"systemd-run --expand-environment=no --setenv=PATH --unit=full-{n} sh"
        f" -c 'exec 9>{partition}/full; {takes} && exec sleep infinity'"
    )
    machine.wait_until_succeeds(
        f"test $(stat --file-system --format=%a {partition}) -eq 0", timeout=60
    )


def keeps_both_when_full(machine: QemuMachine, server: Server) -> None:
    larger = special(machine, server, "larger")
    slots = " ".join(f"{it}/monados/[ab]/*" for it in server.partitions)
    before = machine.succeed(f"sha256sum {slots}")
    for n, partition in enumerate(server.partitions):
        fill(machine, n, partition)
    said = machine.fail(WRITES.format(larger) + " 2>&1")
    after = machine.succeed(f"sha256sum {slots}")
    if said.count("the versions there stay") != len(server.partitions):
        message = f"a full start partition refuses for another reason: {said}"
        raise AssertionError(message)
    if after != before or before.count("grub.cfg.sig") != 2 * len(
        server.partitions
    ):
        message = f"the versions are {after}, no more {before}"
        raise AssertionError(message)
    machine.succeed(
        *(f"systemctl stop full-{n}" for n in range(len(server.partitions))),
        *(f"rm {it}/full" for it in server.partitions),
        "sync",
    )


def running(
    installer: QemuMachine, machine: QemuMachine, server: Server
) -> None:
    third = first_started(installer, machine, server)
    lack_a_disk(machine, server)
    refused(machine, server.second, f"{server.first} runs, not")
    machine.succeed(
        f"test $(readlink /run/current-system) = {server.first}",
        "test ! -e /run/monad-boot/kept",
        f"test $(stat --format=%U%a {LOCK}) = root600",
    )
    switch(machine, server.second, "test")
    machine.succeed(
        f"systemd-run --setenv=PATH --uid=nobody flock {ROOTS} sleep infinity"
    )
    machine.wait_until_fails(f"flock --nonblock {ROOTS} true", timeout=10)
    machine.succeed(
        WRITES.format(server.second),
        "test $(stat --format=%U%a /run/monad-boot-start/lock) = root600",
    )
    spared(machine)
    hears(machine)
    stays(machine, server.second)
    keeps_both_when_full(machine, server)

    machine.succeed("touch /persist/fault")
    switch(machine, third, "test")
    goes_back(machine, server, UNWRITTEN.format(third))
    machine.succeed("test -e /persist/stopped", "systemctl is-failed broken")
    stays(machine, server.second)

    machine.succeed("rm /persist/fault", "pkill --full @monad-guard")
    switch(machine, server.first, "test")
    refused(machine, server.first, "the guard of the start does not run")
    switch(machine, third, "test")
    machine.crash()
    starts(machine, server, "second", "the power cut in a test")


def hung(installer: QemuMachine, machine: QemuMachine, server: Server) -> None:
    third = first_started(installer, machine, server)
    switch(machine, server.second, "test")
    machine.succeed(WRITES.format(server.second))
    machine.shutdown()
    starts(machine, server, "second", "a version just written")

    machine.succeed(
        f"systemd-run {third}/bin/switch-to-configuration test",
        "until [ $(systemctl is-active slow) = activating ]; do sleep .1; done",
        "pkill --signal STOP --full switch-to-configuration",
    )
    code, said = machine.execute(
        "monad-disks join /dev/disk/by-id/virtio-b 2>&1"
    )
    if code != REFUSED or "switch-to-configuration test) runs" not in said:
        message = f"a disk joins during an update: {code}, {said}"
        raise AssertionError(message)
    goes_back(machine, server, HUNG)

    lost = Path(server.second).name
    machine.succeed(f"mknod /nix/.rw-store/upper/{lost} c 0 0", "sync")
    switch(machine, server.first, "test")
    warned(machine, server, UNWRITTEN.format(server.first))
    hear(machine, "a monadOS with another number", 90)
    stays(machine, server.second)
    machine.crash()
