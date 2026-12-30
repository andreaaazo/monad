# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import shutil
from dataclasses import dataclass
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    ENROLLED,
    PERSISTED,
    PROFILE,
    TYPED,
    UNWRITTEN,
    account,
    back,
    goes_back,
    install_server,
    keep,
    starts,
)
from typed import REPOSITORY, at_the_pc, says_next, typed, written

if TYPE_CHECKING:
    from collections.abc import Callable

    from steps import Server
    from test_driver.machine import QemuMachine

ACTIVATION = "nixos-rebuild-switch-to-configuration.service"


@dataclass(frozen=True)
class Remote:
    readme: str
    commit: str
    key: str
    tools: str


def holds_no_repository(machine: QemuMachine) -> None:
    found = machine.succeed(REPOSITORY).split()
    if len(found) != 1 or not found[0].endswith("-trial.sops.json"):
        message = f"the server holds more than the secret it declares: {found}"
        raise AssertionError(message)


def set_up(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> list[str]:
    key = f"install --mode=0600 {remote.key} /persist/keys/age.txt"
    keys, _ = install_server(installer, server, *PERSISTED, key)
    keep(installer.state_dir, machine.state_dir)
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    client.start()
    starts(machine, server, "first", "a server just installed")
    turned_on(machine, client)
    machine.succeed(
        f"nix-store --load-db <{server.closure}/registration",
        f"nix-store --load-db <{remote.tools}/registration",
    )
    person, address = account(machine).split("@")
    return written(
        remote.readme,
        "Update a Server",
        {
            "<owner/name>": "alice/monad",
            "<commit>": remote.commit,
            "<host>": "monados",
            "<person>": person,
            "<address>": address,
            "<version>": server.second,
        },
    )


def by_the_steps(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> None:
    commands = set_up(installer, machine, client, server, remote)
    identity = machine.succeed(
        "tail --lines=1 /run/issue.d/identity.issue"
    ).strip()
    _, switch, restart, confirm = (
        it.split(" '")[0] for it in commands if it.startswith(("nh ", "sudo "))
    )
    left = commands.index(restart) + 1
    said = typed(client, TYPED, *commands[:left])
    says_next(said, switch, restart)
    for shown in (
        f"Revision:      {remote.commit}\n",
        f"key fingerprint is: {identity}\n",
        f"<<< {server.first}\n>>> {server.second}\n",
    ):
        if shown not in said:
            message = f"the PC does not show {shown}: {said}"
            raise AssertionError(message)
    back(machine, server, "second", "a trial")
    machine.succeed(
        f"test $(readlink --canonicalize {PROFILE}) = {server.second}"
    )
    account(machine)
    said = typed(client, TYPED, *commands[left:])
    says_next(said, confirm)
    if f"{server.second} is written for good" not in said:
        message = f"the update does not end: {said}"
        raise AssertionError(message)
    says_next(typed(client, TYPED, commands[left]))
    holds_no_repository(machine)


def turned_on(machine: QemuMachine, client: QemuMachine) -> None:
    client.start()
    client.wait_for_unit("multi-user.target")
    account(machine)


def off_while_it_builds(
    machine: QemuMachine, client: QemuMachine, *lines: str
) -> None:
    building = "pgrep --full '^sleep 15$'"
    client.succeed(f"systemd-run --quiet {at_the_pc(TYPED, *lines)}")
    machine.wait_until_succeeds(building, timeout=300)
    client.succeed("sync")
    client.crash()
    machine.wait_until_fails(building, timeout=60)


def off_while_it_starts(
    machine: QemuMachine,
    client: QemuMachine,
    off: Callable[[], None],
    *lines: str,
) -> None:
    folder = f"/run/systemd/system/{ACTIVATION}.d"
    state = (
        f"test $(systemctl show --property=ActiveState --value {ACTIVATION}) = "
    )
    machine.succeed(
        f"mkdir {folder}",
        "mkfifo /run/off",
        "printf '[Service]\\nExecStartPre=/bin/sh -c \": </run/off\"\\n'"
        f" >{folder}/held.conf",
        "systemctl daemon-reload",
    )
    client.succeed(f"systemd-run --quiet {at_the_pc(TYPED, *lines)}")
    machine.wait_until_succeeds(f"{state}activating", timeout=300)
    off()
    machine.succeed(f"{state}activating", ": >/run/off")
    machine.wait_until_succeeds(f"{state}inactive", timeout=150)


def pc_off(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> None:
    commands = set_up(installer, machine, client, server, remote)
    flakes, nh, _, test, switch, enter, *_ = commands
    runs = "test $(readlink /run/current-system) = {}"
    off_while_it_builds(machine, client, flakes, nh, test)
    machine.succeed("monad-boot stays", runs.format(server.first))
    turned_on(machine, client)
    off_while_it_starts(machine, client, client.shutdown, flakes, nh, test)
    machine.succeed(runs.format(server.second))
    goes_back(machine, server, UNWRITTEN.format(server.second), "first")
    turned_on(machine, client)
    says_next(typed(client, TYPED, flakes, nh, test), "nh os switch")
    off_while_it_starts(machine, client, client.crash, flakes, nh, switch)
    turned_on(machine, client)
    says_next(typed(client, TYPED, enter), "sudo systemctl reboot")
