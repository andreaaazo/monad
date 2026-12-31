# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import shutil
import time
from dataclasses import dataclass
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    CORE,
    ENROLLED,
    FAULTS,
    HUNG,
    PERSISTED,
    QUERY,
    SSH,
    UNWRITTEN,
    account,
    confirmed,
    enter,
    expect,
    greets,
    hear,
    install_server,
    keep,
    on_trial,
    special,
)

if TYPE_CHECKING:
    from steps import Server
    from test_driver.machine import QemuMachine

UNLOCKS = "bdfghijk" * 8
START_ID = "cat /proc/sys/kernel/random/boot_id"
STARTS = 4


@dataclass(frozen=True)
class Build:
    flake: str
    tools: str


def unlocks(
    machine: QemuMachine,
    server: Server,
    version: str,
    moment: str,
    seconds: int = 90,
) -> None:
    hear(machine, QUERY, seconds)
    machine.send_console(f"{UNLOCKS}\n")
    machine.connected = False
    machine.wait_for_unit("multi-user.target")
    expect(machine, server, (version, True), moment)


def in_place(
    machine: QemuMachine, server: Server, why: str, version: str = "first"
) -> None:
    stays = getattr(server, version)
    said = f"{why} in {server.minutes}m0s: the server goes back to {stays}, and"
    journal = "journalctl --boot --quiet --identifier=monad-guard --grep"
    machine.wait_until_succeeds(
        f"{journal} '{said} does not restart'",
        timeout=server.minutes * 60 + 90,
    )
    machine.wait_until_succeeds(
        "journalctl --boot --quiet --identifier=monad-guard --output=cat"
        " --lines=1 | grep --line-regexp --fixed-strings"
        f" '{stays} runs again.'",
        timeout=90,
    )
    machine.succeed(f"test $(readlink /run/current-system) = {stays}")


def same_start(machine: QemuMachine, began: str) -> None:
    if (now := machine.succeed(START_ID)) != began:
        message = f"the server restarted: {began}, then {now}"
        raise AssertionError(message)


def cloud(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    build: Build,
) -> None:
    keys, _ = install_server(installer, server, *PERSISTED, first=CORE)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    client.start()
    machine.start(allow_reboot=True)
    unlocks(machine, server, "first", "a server just installed")
    compiles(machine, client, server, build)
    left_in_place(machine, client, server)
    tried_in_place(machine, client, server)
    ends_by_hand(machine, client, server)
    said = machine.succeed(
        "journalctl --quiet --boot=all --output=cat"
        " --grep='Linux version|oom-kill:' _TRANSPORT=kernel"
    )
    if said.count("Linux version") < STARTS or "oom-kill:" in said:
        message = f"a program killed, or not {STARTS} starts: {said}"
        raise AssertionError(message)


def compiles(
    machine: QemuMachine, client: QemuMachine, server: Server, build: Build
) -> None:
    machine.succeed(
        f"nix-store --load-db <{server.closure}/registration",
        f"nix-store --load-db <{build.tools}/registration",
    )
    entry = enter(machine, client).replace("Timeout=3", "Timeout=30")
    person = account(machine)
    recipe = client.succeed(f"nix path-info --derivation {build.flake}").strip()
    client.succeed(
        f"NIX_SSHOPTS='{SSH.removeprefix('ssh ')}' nix copy --quiet"
        f" --derivation --to ssh-ng://{person} {recipe}",
        "systemd-run --unit=update --remain-after-exit --setenv=PATH"
        f" {SSH} -n {person} nix build --no-link '{recipe}^out'",
    )
    state = "systemctl show --property=SubState --value update"
    ran = set()
    while client.succeed(state) == "running\n":
        ran |= set(client.succeed(entry.format("ps -e -o comm=")).split())
        time.sleep(2)
    said = client.succeed("journalctl --unit=update --output=cat")
    if client.succeed(state) != "exited\n":
        message = f"the server did not build the next version: {said}"
        raise AssertionError(message)
    built = set(re.findall(r"building '/nix/store/\w+-(\w+-\w+)", said))
    if "go" not in ran or not {"monad-guard", "initrd-linux"} <= built:
        message = f"it built {built}, and who entered saw {ran}"
        raise AssertionError(message)
    machine.succeed("grep --line-regexp 'oom_kill 0' /proc/vmstat")


def left_in_place(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> None:
    began = machine.succeed(START_ID)
    cable = special(machine, server, "cable")
    enter(machine, client)
    person = account(machine)
    machine.succeed(f"{cable}/bin/switch-to-configuration test")
    said = client.fail(f"{SSH} -n {person} true 2>&1")
    if FAULTS["cable"] not in said:
        message = f"the server without its cable refuses otherwise: {said}"
        raise AssertionError(message)
    in_place(machine, server, UNWRITTEN.format(cable))
    enter(machine, client)
    hangs = special(machine, server, "hangs")
    machine.succeed(
        f"systemd-run --unit=update {hangs}/bin/switch-to-configuration test",
    )
    machine.wait_until_succeeds(
        "test $(systemctl is-active hangs) = activating"
    )
    in_place(machine, server, HUNG)
    machine.succeed("test $(systemctl is-active hangs) = inactive")
    same_start(machine, began)


def tried_in_place(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> None:
    on_trial(machine, client, server.second)
    machine.reboot()
    hear(machine, QUERY, 90)
    time.sleep(server.minutes * 60 + 20)
    machine.send_console("wrong\n")
    unlocks(machine, server, "second", "a trial that waits for its passphrase")
    began = machine.succeed(START_ID)
    in_place(machine, server, UNWRITTEN.format(server.second))
    same_start(machine, began)
    greets(machine, client, "sudo journalctl --identifier=monad-guard")


def ends_by_hand(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> None:
    on_trial(machine, client, server.second)
    machine.reboot()
    unlocks(machine, server, "second", "the same version, on trial again")
    greets(machine, client, f"sudo monad-boot confirm {server.second}")
    confirmed(machine, client, server.second)
    on_trial(machine, client, server.first)
    machine.reboot()
    hear(machine, QUERY, 90)
    machine.crash()
    machine.start(allow_reboot=True)
    unlocks(machine, server, "second", "a trial that nobody unlocked", 60)
    greets(machine, client, "sudo journalctl --identifier=monad-guard")
