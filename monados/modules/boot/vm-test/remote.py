# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import shlex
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


def written(remote: Remote, words: dict[str, str]) -> list[str]:
    text = Path(remote.readme).read_text(encoding="utf-8")
    section = text.split("\n## Update a Server\n")[1].split("\n## ")[0]
    commands = [
        re.sub("|".join(words), lambda it: words[it[0]], block.strip())
        for block in re.findall(r"```bash\n(.*?)```", section, re.DOTALL)
    ]
    if left := [it for it in commands if "<" in it or "\n" in it]:
        message = f"the README has words the test does not know: {left}"
        raise AssertionError(message)
    return commands


def at_the_pc(*lines: str) -> str:
    words = shlex.join(["expect", "/etc/typed", TYPED, *lines])
    return f"su --login owner --command {shlex.quote(words)} 2>&1"


def typed(client: QemuMachine, *lines: str) -> str:
    said = client.succeed(at_the_pc(*lines))
    return re.sub(r"\x1b\[[0-9;?]*[A-Za-z]|\r", "", said)


def says_next(said: str, *wanted: str) -> None:
    commands = re.findall(r"^  (sudo .*|nh .*)$", said, re.MULTILINE)
    if list(dict.fromkeys(commands)) != list(wanted):
        message = f"the server says {commands}, not {wanted}: {said}"
        raise AssertionError(message)


def holds_no_repository(machine: QemuMachine) -> None:
    found = machine.succeed(
        "nix path-info --all | tr '\\n' '\\0' | find -files0-from -"
        " -maxdepth 4 -path '*/monados/flake.nix' -o -name host.nix"
        " -o -name person.nix -o -name '*.sops.*'"
    ).split()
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
        remote,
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
    said = typed(client, *commands[:left])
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
    said = typed(client, *commands[left:])
    says_next(said, confirm)
    if f"{server.second} is written for good" not in said:
        message = f"the update does not end: {said}"
        raise AssertionError(message)
    says_next(typed(client, commands[left]))
    holds_no_repository(machine)


def turned_on(machine: QemuMachine, client: QemuMachine) -> None:
    client.start()
    client.wait_for_unit("multi-user.target")
    account(machine)


def off_while_it_builds(
    machine: QemuMachine, client: QemuMachine, *lines: str
) -> None:
    building = "pgrep --full '^sleep 15$'"
    client.succeed(f"systemd-run --quiet {at_the_pc(*lines)}")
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
    client.succeed(f"systemd-run --quiet {at_the_pc(*lines)}")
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
    says_next(typed(client, flakes, nh, test), "nh os switch")
    off_while_it_starts(machine, client, client.crash, flakes, nh, switch)
    turned_on(machine, client)
    says_next(typed(client, enter), "sudo systemctl reboot")
