# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import shutil
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    ENROLLED,
    PERSISTED,
    PERSON,
    SSH,
    TYPED,
    WRITES,
    expect,
    install_server,
    keep,
    mounted,
)

if TYPE_CHECKING:
    from steps import Server
    from test_driver.machine import QemuMachine

NETWORKS = ("192.0.2", "198.51.100")
TRIAL = "the value of the trial"
SETS = ("fast", "large", "system")
UNSCRUBBED = 3
DROPPED = 124
DEVICE_WAIT = 90
OPENING = 12


def enter_by(machine: QemuMachine, client: QemuMachine, network: str) -> str:
    address = machine.wait_until_succeeds(
        "ip -4 -brief address show scope global | grep --only-matching"
        f" '{network}[.][0-9]*'",
        timeout=60,
    ).strip()
    client.wait_until_succeeds(
        f"{SSH} -n {PERSON}@{address}"
        f" 'echo {TYPED} | sudo --stdin --prompt= id --user' | grep -qx 0",
        timeout=60,
    )
    return address


def holds_whole(
    machine: QemuMachine, client: QemuMachine, server: Server
) -> list[str]:
    machine.wait_for_unit("multi-user.target")
    addresses = [enter_by(machine, client, each) for each in NETWORKS]
    machine.succeed("systemctl is-system-running --wait")
    mounted(machine, *server.partitions)
    mounted(machine, "/persist/fast", "/persist/large", kind="btrfs")
    machine.wait_until_succeeds(
        f"monad-disks status || test $? -eq {UNSCRUBBED}", timeout=120
    )
    said = machine.execute("monad-disks status")[1].splitlines()
    if missing := {f"{each}: whole" for each in SETS} - set(said):
        message = f"the disks do not say {sorted(missing)}: {said}"
        raise AssertionError(message)
    machine.fail("journalctl --boot | grep 'is not here, or gives no answer'")
    return addresses


def visit(client: QemuMachine, address: str, *wanted: str) -> None:
    said = client.succeed(
        f"timeout 20 bash -c 'exec 3<>/dev/tcp/{address}/8080; cat <&3'"
    )
    if said.split("\n") != [*wanted, ""]:
        message = f"the service answers {said!r}, not {wanted}"
        raise AssertionError(message)


def closed(client: QemuMachine, address: str) -> None:
    code, said = client.execute(
        f"timeout 5 bash -c 'exec 3<>/dev/tcp/{address}/8080' 2>&1"
    )
    if code != DROPPED:
        message = f"port 8080 of {address} answers with no service: {said}"
        raise AssertionError(message)


def opened_slowly(machine: QemuMachine) -> None:
    began, *entered = map(
        int,
        machine.succeed(
            "systemctl show --value --property=UserspaceTimestampMonotonic",
            "systemctl show --value --property=ActiveEnterTimestampMonotonic"
            " persist-fast.mount persist-large.mount",
        ).split(),
    )
    if max(entered) - began < DEVICE_WAIT * 1_000_000:
        message = f"no data waited for slow disks: {began}, then {entered}"
        raise AssertionError(message)


def write_and_restart(
    machine: QemuMachine, client: QemuMachine, server: Server, version: str
) -> list[str]:
    machine.succeed(WRITES.format(getattr(server, version)), "sync")
    machine.reboot()
    addresses = holds_whole(machine, client, server)
    expect(machine, server, (version, True), f"the restart into {version}")
    return addresses


def start_whole(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    key: str,
) -> list[str]:
    keys, _ = install_server(
        installer,
        server,
        *PERSISTED,
        f"install -m 0400 {key} /persist/keys/age.txt",
    )
    shutil.copyfile(keys / Path(ENROLLED).name, machine.efi_vars_path)
    keep(installer.state_dir, machine.state_dir)
    client.start()
    machine.start(allow_reboot=True)
    return holds_whole(machine, client, server)


def wide(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    key: str,
) -> None:
    for address in start_whole(installer, machine, client, server, key):
        closed(client, address)
    expect(machine, server, ("first", True), "a server just installed")
    visits = 0
    for _ in range(2):
        for address in write_and_restart(machine, client, server, "second"):
            visits += 1
            visit(client, address, TRIAL, *["visit"] * visits)
        machine.succeed(f"echo {OPENING} >/persist/slow")
    opened_slowly(machine)
    for address in write_and_restart(machine, client, server, "first"):
        closed(client, address)
