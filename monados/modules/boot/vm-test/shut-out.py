# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import shutil
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    DISKS,
    ENROLLED,
    FAULTS,
    GRUB_ERROR,
    PERSISTED,
    REFUSED,
    UNWRITTEN,
    back,
    confirmed,
    enter,
    goes_back,
    greets,
    install_server,
    keep,
    mounted,
    on_trial,
    restarts_by_panic,
    special,
    starts,
    stays,
    warned,
)

if TYPE_CHECKING:
    from steps import Server
    from test_driver.machine import QemuMachine

UNSTARTED = "a version on trial did not start"


def refusals(machine: QemuMachine, version: str, count: int) -> None:
    machine.wait_until_succeeds(
        "[ $(journalctl --boot --quiet --output cat --grep 'opened from another"
        f" machine since {version} runs asks' | wc --lines) = {count} ]",
        timeout=60,
    )


def update_whole(
    machine: QemuMachine, client: QemuMachine, version: str
) -> str:
    entry = enter(machine, client)
    switch = f"{version}/bin/switch-to-configuration"
    seen = f"tail -n 1 /run/monad-boot/guard | grep --quiet {version}"
    whole = (
        f'systemd-run --collect --wait sh -lc "{switch} test;'
        f" until {seen}; do sleep 0.1; done; {switch} boot;"
        f' until rm /run/again; do sleep 0.1; done; {switch} boot"'
    )
    client.succeed(f"{entry.format(whole)} >/dev/null 2>&1 &")
    refusals(machine, version, 1)
    return entry


def tried(machine: QemuMachine, client: QemuMachine, version: str) -> None:
    machine.succeed("touch /persist/earlier")
    machine.fail("systemctl start earlier")
    entry = update_whole(machine, client, version)
    code, said = client.execute(
        entry.format("monad-disks join /dev/disk/by-id/virtio-b") + " 2>&1"
    )
    if (
        code != REFUSED
        or "an update is not over" not in said
        or "sgdisk" in said
    ):
        message = f"a disk joins during a trial: {code}, {said}"
        raise AssertionError(message)
    client.succeed(f"{entry.format('sleep 60')} >/dev/null 2>&1 &")
    machine.wait_until_succeeds(
        "pgrep --euid 0 --full '^[^ ]*sleep 60$'", timeout=30
    )
    machine.succeed("touch /run/again")
    refusals(machine, version, 2)
    switch = f"{version}/bin/switch-to-configuration"
    machine.fail("systemd-run --unit=new --wait false")
    said = client.fail(entry.format(f"{switch} boot") + " 2>&1")
    if "before it they did not: new.service. " not in said:
        message = f"what broke with a version is not named: {said}"
        raise AssertionError(message)
    machine.succeed("systemctl reset-failed new")
    said = client.succeed(entry.format(f"{switch} boot") + " 2>&1")
    if (
        "did before this version too" not in said
        or "earlier.service. " not in said
    ):
        message = f"what failed before a version is not named: {said}"
        raise AssertionError(message)
    machine.succeed("rm /run/monad-boot/kept /persist/earlier")
    client.succeed(entry.format(f"systemd-run --wait {switch} switch"))


def trial_with_disks(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> None:
    on_trial(machine, client, server.second)
    machine.reboot()
    back(machine, server, "second", "a trial, before its disk dies")
    began = machine.succeed("cat /proc/cmdline")
    words = [f"{it}/monados/trial/tried" for it in server.partitions]
    copies = [
        (machine.state_dir / disk, word)
        for disk, partition, word in zip(
            DISKS, ("hd0", "hd1"), words, strict=True
        )
        if f"BOOT_IMAGE=({partition}," in began
    ]
    mounted(machine, *server.partitions)
    for disk, word in copies:
        machine.succeed(f"{server.editenv} {word} unset tried", "sync")
        machine.crash()
        starts(machine, server, "first", "a trial whose disk lost its word")
        machine.crash()
        disk.rename(machine.state_dir / "aside")
        starts(machine, server, "first", "a trial whose disk died")
        machine.crash()
        (machine.state_dir / "aside").replace(disk)
        starts(machine, server, "first", "the disk of the trial, back")
    mounted(machine, *server.partitions)
    machine.succeed(f"truncate --size=0 {' '.join(words)}", "sync")
    machine.crash()
    starts(machine, server, "first", "a trial whose word GRUB cannot write")
    if len(copies) != 1:
        message = f"the trial started from no known disk: {began}"
        raise AssertionError(message)


def ends(machine: QemuMachine, client: QemuMachine, server: Server) -> None:
    on_trial(machine, client, server.second)
    machine.reboot()
    back(machine, server, "second", "a trial, before it is confirmed")
    greets(machine, client, f"sudo monad-boot confirm {server.second}")
    confirmed(machine, client, server.second)
    machine.crash()
    starts(machine, server, "second", "a trial confirmed, then a power cut")
    greets(machine, client)


def restarted(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
) -> None:
    keys, _ = install_server(installer, server, *PERSISTED)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    client.start()
    starts(machine, server, "first", "a server just installed")
    if errors := GRUB_ERROR.findall(machine.get_console_log()):
        message = f"with no trial GRUB printed {errors}"
        raise AssertionError(message)
    on_trial(machine, client, server.second)
    stays(machine, server.second)
    machine.succeed("touch /persist/newer", "sync")
    machine.crash()
    starts(machine, server, "second", "a power cut before the restart")
    goes_back(machine, server, UNWRITTEN.format(server.second), "first")
    machine.succeed("test -e /persist/newer")
    on_trial(machine, client, special(machine, server, "panics"))
    machine.reboot()
    restarts_by_panic(machine, 90)
    back(machine, server, "first", "a panic in the initrd of a trial")
    greets(machine, client, "sudo journalctl --identifier=monad-guard")
    on_trial(machine, client, special(machine, server, "stuck"))
    machine.reboot()
    warned(machine, server, UNSTARTED)
    back(machine, server, "first", UNSTARTED)
    trial_with_disks(machine, client, server)
    ends(machine, client, server)


def shut_out(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
) -> None:
    keys, _ = install_server(installer, server, *PERSISTED)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    client.start()
    machine.start(allow_reboot=True)
    code, cards = machine.execute(
        "timeout 60 sh -c 'until ip -4 -brief address show dev cable"
        ' | grep " 192"; do sleep 1; done\' || ! ip -brief address'
    )
    if code != 0:
        message = f"the card cable took no address in a minute: {cards}"
        raise AssertionError(message)
    tried(machine, client, server.second)
    stays(machine, server.second)
    machine.succeed("touch /persist/earlier", "sync")
    machine.reboot()
    back(machine, server, "second", "a trial")
    said = confirmed(machine, client, server.second)
    if "did before this version too" not in said:
        message = f"what failed before the restart counts: {said}"
        raise AssertionError(message)
    machine.succeed("rm /persist/earlier")
    for fault, why in FAULTS.items():
        broken = special(machine, server, fault)
        entry = update_whole(machine, client, broken)
        client.succeed(f"{entry.format('id; sleep 60')} >/tmp/said 2>&1 &")
        client.wait_until_succeeds(
            f"grep --quiet --fixed-strings '{why}' /tmp/said", timeout=30
        )
        if fault == "cable":
            machine.succeed(
                "ip -brief link show dev cable"
                " | grep --invert-match '[<,]UP[,>]'"
            )
        machine.succeed("touch /run/again")
        refusals(machine, broken, 2)
        goes_back(machine, server, UNWRITTEN.format(broken))
    enter(machine, client)
