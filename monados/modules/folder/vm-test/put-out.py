# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import shlex
from pathlib import Path
from typing import TYPE_CHECKING

from meet import FOLDER, GIVEN, SYSTEM, Pc, expect

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

FILLED, STOLEN = "2026-12-29", "2026-12-31"
AGAIN = "Once it answers, type again: sudo monad-folder put-out lap"
CLOSED = 255
ENTERS = "/etc/ssh/authorized_keys.d"
GONE = "/run/before"
GOOD = "vader keeps the version for good."
HOST_KEY = "/persist/keys/ssh_host_ed25519_key"
KEEPS = "vader has the version of the folder already."
LAP = ("devices/lap.json", "hosts/lap/host.nix")
LEFT = "monad-boot: type what is left"
LOCK = "flake.lock"
NEWEST = "it holds the newest monadOS, "
OUT = "lap is out already."
PROGRAMS = "/run/current-system/sw/bin"
RELEASES = ("/srv/monad", "/srv/other")
RUNS = "vader runs it now."
SEALED = "/var/lib/monad-folder/sealed"
SHUT = "vader first takes no more files from any device, until it starts again."
STOPPED = "nh os test did not end well, as it says above"
TREE = "/var/cache/monad-folder/tree"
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


def release(desk: Pc, place: str, words: str) -> None:
    flake = f'{{ outputs = _: {{ is = "{words}"; }}; }}'
    desk.machine.succeed(
        f"mkdir --parents {place}",
        f"echo {shlex.quote(flake)} >{place}/flake.nix",
    )


def locks(desk: Pc, more: str = "") -> str:
    desk.runs(
        "nix --extra-experimental-features 'nix-command flakes'"
        f" flake lock {more} --output-lock-file ~/lock path:{FOLDER}"
    )
    return desk.runs("cat ~/lock")


def fill(desk: Pc, server: QemuMachine, address: str, keys: str) -> None:
    desk.machine.wait_for_unit("multi-user.target")
    desk.machine.succeed(
        f"date --set '{FILLED} 12:00'",
        f"nix-env --profile {SYSTEM} --set $(readlink /run/current-system)",
    )
    for place in RELEASES:
        release(desk, place, "the first")
    desk.runs(
        "install -D --mode=0600 /etc/key ~/.ssh/id_ed25519"
        f" && cat /etc/makes >{FOLDER}/flake.nix"
    )
    desk.writes(LOCK, locks(desk))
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


def steal(desk: Pc, keys: dict[str, str]) -> None:
    desk.machine.succeed(f"date --set '{STOLEN} 12:00'")
    release(desk, RELEASES[0], "the newest")
    lock = json.loads(locks(desk, f"--override-input monad path:{RELEASES[1]}"))
    monad = lock["nodes"]["monad"]
    monad["original"] = {"path": RELEASES[0], "type": "path"}
    expect("the lock of lap", monad["locked"]["path"], RELEASES[1])
    person = f"people/{desk.person}/person.nix"
    theirs = written({**keys, "other": keys["lap"][:-4] + "AAAA"})
    for place, content in ((LOCK, json.dumps(lock)), (person, theirs)):
        desk.runs(f"printf %s {shlex.quote(content)} >~/{Path(place).name}.lap")
    add = " && ".join(
        f"git update-index --add --cacheinfo"
        f" 100644,$(git hash-object -w ~/{Path(place).name}.lap),{place}"
        for place in (LOCK, person)
    )
    sign = "-c gpg.format=ssh -c user.signingKey=$HOME/lap"
    change = desk.runs(
        f"cd {FOLDER} && export GIT_INDEX_FILE=$HOME/index"
        f" && git read-tree {GIVEN} && {add}"
        f" && git -c user.name=lap -c user.email=lap {sign}"
        f" commit-tree -S -p {GIVEN} -m 'by hand' $(git write-tree)"
    )
    desk.git(f"update-ref refs/devices/lap {change}")
    desk.looks()
    expect("what desk took", desk.git(f"rev-parse {GIVEN}"), change)


def types(desk: Pc, *steps: str) -> tuple[int, str]:
    code, said = desk.machine.execute(
        f"expect /etc/types {WORD} {STOLEN} {' '.join(steps)} 2>&1", timeout=400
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
    said = types(desk, "yes", "back")
    says(
        said,
        1,
        "lap is out.",
        NEWEST,
        "vader: ssh says: Host key verif",
        AGAIN,
    )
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
    person = f"people/{desk.person}/person.nix"
    for read in (f"git -C {FOLDER} show {GIVEN}:{{}}", f"cat {TREE}/{{}}"):
        kept = desk.runs(read.format(person))
        if "lap" in kept or "other" in kept or "desk" not in kept:
            message = f"the person is {kept}"
            raise AssertionError(message)
        lock = json.loads(desk.runs(read.format(LOCK)))
        expect(
            "the release",
            lock["nodes"]["monad"]["locked"]["path"],
            RELEASES[0],
        )
    desk.looks()
    if not any(text.startswith(WENT) for text in desk.says()):
        message = f"desk says {desk.says()}"
        raise AssertionError(message)


def fill_the_disk(server: QemuMachine) -> None:
    writes = f"while :; do cat /dev/zero >>{SEALED}/lap; sleep 1; done"
    server.succeed(
        f"echo old >{SEALED}/kept",
        "systemd-run --collect --unit=fills --uid=monad-folder"
        f" --setenv=PATH={PROGRAMS} {PROGRAMS}/sh -c {shlex.quote(writes)}",
    )
    server.wait_until_succeeds(
        "journalctl --unit=fills.service | grep 'No space left on device'",
        timeout=120,
    )


def enter_the_account(desk: Pc, address: str) -> int:
    command = (
        "sftp -b /dev/null -o StrictHostKeyChecking=no"
        f" -o UserKnownHostsFile=/dev/null monad-folder@{address}"
    )
    code, _ = desk.machine.execute(
        f"runuser --login {desk.person} --command {shlex.quote(command)}"
    )
    return code


def shut_a_server_whose_disk_is_full(
    desk: Pc, server: QemuMachine, address: str
) -> None:
    expect("sftp ends with", enter_the_account(desk, address), 0)
    fill_the_disk(server)
    says(types(desk, "full"), 1, OUT, SHUT, STOPPED, AGAIN)
    expect("sftp ends with", enter_the_account(desk, address), CLOSED)
    server.fail("systemctl is-active fills.service")
    held = server.succeed(f"ls {SEALED}").split()
    expect("the files that are left", held, ["kept", "lap"])
    server.succeed(f"rm {SEALED}/lap")


def update_the_server(
    desk: Pc, server: QemuMachine, keys: dict[str, str]
) -> None:
    says(types(desk, "update"), 0, OUT, SHUT, RUNS, LEFT, GOOD)
    expect("who enters", lets_in(server, desk.person, keys), {"desk"})
    runs, kept = server.succeed(
        f"readlink --canonicalize /run/current-system {SYSTEM}"
    ).split()
    expect("the version that vader keeps", kept, runs)
    says(
        types(desk, "never", "kept"),
        0,
        OUT,
        "lap wrote these itself",
        KEEPS,
        GOOD,
    )


def written(keys: dict[str, str]) -> str:
    each = " ".join(f'{name} = "{key}";' for name, key in keys.items())
    return f"{{ sshKeys = {{ {each} }}; }}"


def main(
    first: QemuMachine,
    server: QemuMachine,
    person: str,
    address: str,
    keys: dict[str, str],
) -> None:
    desk = Pc(first, person)
    start(desk, server)
    fill(desk, server, address, written(keys))
    steal(desk, keys)
    leave_a_server_that_is_another(desk, server, keys)
    lose_the_device(desk)
    shut_a_server_whose_disk_is_full(desk, server, address)
    update_the_server(desk, server, keys)
    server.succeed("systemd-tmpfiles --create --prefix=/var/lib/monad-folder")
    expect("sftp ends with", enter_the_account(desk, address), 0)
    for machine in (desk.machine, server):
        expect("failed", machine.succeed("systemctl --failed --quiet"), "")
