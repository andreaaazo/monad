# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
from typing import TYPE_CHECKING

from meet import FOLDER, GIVEN, SYSTEM, Pc, expect

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

AGAIN = "Once it answers, type again: sudo monad-folder put-out lap"
ENTERS = "/etc/ssh/authorized_keys.d"
GONE = "/run/before"
HOST_KEY = "/persist/keys/ssh_host_ed25519_key"
KEEPS = "vader has the version of the folder already."
LAP = ("devices/lap.json", "hosts/lap/host.nix")
OUT = "lap is out already."
RUNS = "vader runs it now."
WENT = "lap went out of your folder, put out by desk."
WORD = "disko"


def read_the_key_again(server: QemuMachine) -> None:
    server.succeed(
        "systemctl reset-failed sshd.service", "systemctl restart sshd.service"
    )
    server.wait_for_open_port(22)


def start(desk: Pc, server: QemuMachine) -> None:
    for machine in (desk.machine, server):
        machine.start()
    server.wait_for_unit("multi-user.target")
    server.succeed(
        "mkdir --parents /persist/keys /persist/passwords",
        f"echo '$y$trial' >/persist/passwords/{desk.person}",
        f"ssh-keygen -q -t ed25519 -N '' -C '' -f {HOST_KEY}",
        f"nix-env --profile {SYSTEM} --set $(readlink /run/current-system)",
    )
    read_the_key_again(server)


def host(role: str, system: str) -> str:
    return f'{{ role.{role} = {{ }}; system = "{system}"; user = "alice"; }}'


def fill(desk: Pc, server: QemuMachine, address: str, keys: str) -> None:
    desk.machine.wait_for_unit("multi-user.target")
    desk.machine.succeed(
        f"nix-env --profile {SYSTEM} --set $(readlink /run/current-system)"
    )
    desk.runs(
        "install -D --mode=0600 /etc/key ~/.ssh/id_ed25519"
        f" && cat /etc/makes >{FOLDER}/flake.nix"
    )
    system = desk.machine.succeed("readlink /run/current-system").strip()
    desk.writes(".gitignore", "*\n")
    desk.writes(f"people/{desk.person}/person.nix", keys)
    desk.writes("hosts/desk/host.nix", host("workstation", system))
    for _ in range(2):
        desk.looks()
    desk.git(f"rev-parse {GIVEN}")
    identity = server.succeed(f"cut -d ' ' -f 1,2 {HOST_KEY}.pub").strip()
    lap = json.loads(desk.runs(f"cat {FOLDER}/devices/desk.json"))
    lap["meets"] = desk.runs("wg genkey | wg pubkey")
    desk.runs("ssh-keygen -q -t ed25519 -N '' -C '' -f ~/lap")
    lap["signs"] = desk.runs("cat ~/lap.pub")
    desk.writes(LAP[0], json.dumps(lap))
    desk.writes(LAP[1], host("workstation", system))
    desk.writes("hosts/vader/host.nix", host("server", ""))
    desk.writes(
        "devices/vader.json",
        json.dumps({"address": address, "identity": identity, "version": 1}),
    )
    desk.git("add --force --all")
    desk.git(
        "-c user.name=alice -c user.email=alice@example.org"
        " commit --quiet --message 'all that I have'"
    )
    desk.looks()
    given = desk.git(f"ls-tree -r --name-only {GIVEN}").split()
    expect("desk gives", set(LAP) - set(given), set())


def types(desk: Pc, *steps: str) -> tuple[int, str]:
    code, said = desk.machine.execute(
        f"expect /etc/types {WORD} {' '.join(steps)} 2>&1", timeout=400
    )
    return code, said.replace("\r", "")


def says(found: tuple[int, str], code: int, *words: str) -> None:
    expect(f"the end of {found[1]}", found[0], code)
    for word in words:
        if word not in found[1]:
            message = f"it does not say {word!r}, but {found[1]}"
            raise AssertionError(message)


def lets_in(server: QemuMachine, person: str, keys: dict[str, str]) -> set[str]:
    held = server.succeed(f"cat {ENTERS}/{person}")
    return {name for name, key in keys.items() if key in held}


def leave_a_server_that_is_another(
    desk: Pc, server: QemuMachine, keys: dict[str, str]
) -> None:
    server.succeed(
        f"mkdir {GONE} && mv {HOST_KEY} {HOST_KEY}.pub {GONE}",
        f"ssh-keygen -q -t ed25519 -N '' -C '' -f {HOST_KEY}",
    )
    read_the_key_again(server)
    said = types(desk, "yes")
    says(said, 1, "lap is out.", "vader: ssh says: Host key verif", AGAIN)
    expect("who enters", lets_in(server, desk.person, keys), {"desk", "lap"})
    server.succeed(f"mv --force {GONE}/* /persist/keys")
    read_the_key_again(server)


def lose_the_device(desk: Pc) -> None:
    for place in LAP:
        desk.machine.fail(f"ls {FOLDER}/{place}")
        desk.machine.fail(
            f"runuser --login {desk.person} --command"
            f" 'git -C {FOLDER} show {GIVEN}:{place}'"
        )
    kept = desk.git(f"show {GIVEN}:people/{desk.person}/person.nix")
    if "lap" in kept or "desk" not in kept:
        message = f"the person is {kept}"
        raise AssertionError(message)
    desk.looks()
    if not any(text.startswith(WENT) for text in desk.says()):
        message = f"desk says {desk.says()}"
        raise AssertionError(message)


def update_the_server(
    desk: Pc, server: QemuMachine, keys: dict[str, str]
) -> None:
    says(types(desk, "update"), 0, OUT, RUNS)
    expect("who enters", lets_in(server, desk.person, keys), {"desk"})
    runs, kept = server.succeed(
        f"readlink --canonicalize /run/current-system {SYSTEM}"
    ).split()
    expect("the version that vader keeps", kept, runs)
    says(types(desk), 0, OUT, KEEPS)


def main(
    first: QemuMachine,
    server: QemuMachine,
    person: str,
    address: str,
    keys: dict[str, str],
) -> None:
    desk = Pc(first, person)
    written = " ".join(f'{name} = "{key}";' for name, key in keys.items())
    start(desk, server)
    fill(desk, server, address, f"{{ sshKeys = {{ {written} }}; }}")
    leave_a_server_that_is_another(desk, server, keys)
    lose_the_device(desk)
    update_the_server(desk, server, keys)
    for machine in (desk.machine, server):
        expect("failed", machine.succeed("systemctl --failed --quiet"), "")
