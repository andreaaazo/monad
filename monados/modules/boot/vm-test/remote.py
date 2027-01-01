# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import re
import shlex
import shutil
from dataclasses import dataclass, replace
from pathlib import Path
from typing import TYPE_CHECKING

from steps import (
    ENROLLED,
    PERSISTED,
    PROFILE,
    SSH,
    TYPED,
    UNWRITTEN,
    account,
    back,
    goes_back,
    install_server,
    keep,
    starts,
)
from typed import (
    HELD,
    at_the_pc,
    holds_its_part,
    says_next,
    typed,
    written,
)

if TYPE_CHECKING:
    from collections.abc import Callable

    from steps import Server
    from test_driver.machine import QemuMachine

ACTIVATION = "nixos-rebuild-switch-to-configuration.service"
AGENT = "export SSH_AUTH_SOCK=~/agent"
BEGINS = 3
BRINGS_THE_LOCK = r"`(nix [^`]* flake lock [^`]*)`"
CARRIED = "/etc/monad/flake.lock"
DELETES_THE_LOCK = r"`(rm flake[^`]*)`"
FOLDER = "/home/owner/machines"
KEY = re.compile(r'^ +(\w+) = "(ssh-ed25519 \S+)";$', re.MULTILINE)
LOCK = f"{FOLDER}/flake.lock"
MAKES_THE_FOLDER = ("git add ", "mkdir ", "nix ", "rm --force ")
RELEASES = "github:andreaaazo/monad"
STABLE = "/srv/forge/repos/andreaaazo/monad/commits/stable"
STICK = "/srv/stick"


@dataclass(frozen=True)
class Remote:
    readme: str
    guide: str
    folder: str
    older: str
    newest: str
    tag: str
    key: str
    public: str
    second: str
    tools: str
    downloads: str


def make_folder(client: QemuMachine, remote: Remote) -> None:
    typed(
        client,
        TYPED,
        "cp --recursive --dereference --no-preserve=mode"
        f" {remote.folder} {FOLDER}",
        f"cd {FOLDER}",
        "git init --quiet",
        "nix --extra-experimental-features nix-command flake lock"
        f" --override-input monad '{RELEASES}/{remote.older}?dir=monados'"
        " path:.",
    )
    client.succeed(f"grep --quiet {remote.older} {LOCK}")


def read(readme: str, machine: QemuMachine, **kind: str) -> list[str]:
    person, address = account(machine).split("@")
    words = {
        "<folder>": FOLDER,
        "<host>": "monados",
        "<person>": person,
        "<address>": address,
        "<tag>": "TAG",
        "<version>": "VERSION",
    }
    return written(readme, "Update a Server", words, **kind)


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
    make_folder(client, remote)
    return read(remote.readme, machine)


def runs_the_newer(machine: QemuMachine) -> str:
    machine.succeed("grep --quiet newer /etc/newer")
    return machine.succeed("readlink /run/current-system").strip()


def carries(machine: QemuMachine, client: QemuMachine, *places: str) -> None:
    for place in places:
        carried = machine.succeed(f"cat /etc/monad/{place}")
        kept = client.succeed(f"cat {FOLDER}/{place}")
        if carried != kept:
            message = f"{place} is {carried} on the server, and {kept} here"
            raise AssertionError(message)


def tries_the_newest(
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
    commands: list[str],
) -> Server:
    identity = machine.succeed(
        "tail --lines=1 /run/issue.d/identity.issue"
    ).strip()
    said = typed(
        client,
        TYPED,
        *commands[:BEGINS],
        f"sed --in-place 's|/stable?|/{remote.newest}?|' flake.nix",
        *commands[BEGINS:],
    )
    says_next(said, "nh os switch", "sudo systemctl reboot")
    *_, second = re.findall(r"^>>> (/nix/store/\S+)$", said, re.MULTILINE)
    for shown in (
        f"→ '{RELEASES}/{remote.newest}?dir=monados&",
        f"key fingerprint is: {identity}\n",
        f"<<< {server.first}\n>>> {second}\n",
    ):
        if shown not in said:
            message = f"the PC does not show {shown}: {said}"
            raise AssertionError(message)
    return replace(server, second=second)


def by_the_steps(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> None:
    *tries, enter, confirm = set_up(installer, machine, client, server, remote)
    server = tries_the_newest(machine, client, server, remote, tries)
    back(machine, server, "second", "a trial")
    machine.succeed(
        f"test $(readlink --canonicalize {PROFILE}) = {server.second}"
    )
    account(machine)
    confirm = confirm.replace("VERSION", server.second)
    said = typed(client, TYPED, enter, confirm)
    says_next(said, confirm)
    if f"{server.second} is written for good" not in said:
        message = f"the update does not end: {said}"
        raise AssertionError(message)
    says_next(typed(client, TYPED, enter))
    carries(machine, client, "flake.lock")
    holds_its_part(machine.succeed(HELD), "monados", "trial.sops.json")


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
    client.succeed("sync")
    off()
    machine.succeed(f"{state}activating", ": >/run/off")
    machine.wait_until_succeeds(f"{state}inactive", timeout=150)
    machine.succeed(
        f"rm --recursive {folder} /run/off", "systemctl daemon-reload"
    )


def loses_the_lock(
    machine: QemuMachine, client: QemuMachine, remote: Remote, *lines: str
) -> None:
    client.succeed(f"grep --quiet {remote.newest} {LOCK}")
    kept = client.succeed(f"cat {LOCK}")
    client.succeed(f": >{LOCK}")
    refused = client.fail(at_the_pc(TYPED, *lines))
    if not re.search(r"Could not parse '\S+/flake\.lock'", refused):
        message = f"the PC does not say that its lock is empty: {refused}"
        raise AssertionError(message)
    [deletes] = read(remote.readme, machine, kind=DELETES_THE_LOCK)
    enters, *_ = lines
    typed(client, TYPED, enters, deletes)
    says_next(typed(client, TYPED, *lines), "nh os switch")
    if client.succeed(f"cat {LOCK}") != kept:
        message = "the first step does not write the lock of the newest again"
        raise AssertionError(message)


def takes_the_release_back(
    machine: QemuMachine, client: QemuMachine, remote: Remote, enters: str
) -> None:
    kept = client.succeed(f"cat {LOCK}")
    moves = f"sed s/{remote.newest}/{remote.older}/"
    client.succeed(f"{moves} --in-place {STABLE}")
    machine.succeed(
        f"{moves} {CARRIED} >/run/other.lock",
        f"mount --bind /run/other.lock {CARRIED}",
        f"grep --quiet {remote.older} {CARRIED}",
    )
    [brings] = read(remote.readme, machine, kind=BRINGS_THE_LOCK)
    moved = f"{moves} --in-place flake.lock"
    shown = f"grep {remote.older} flake.lock"
    brings = brings.replace("TAG", remote.tag)
    typed(client, TYPED, enters, moved, shown, brings)
    machine.succeed(f"umount {CARRIED}")
    if client.succeed(f"cat {LOCK}") != kept:
        message = "the release does not give the lock of its version back"
        raise AssertionError(message)


def stays_on_the_lock(
    machine: QemuMachine, client: QemuMachine, *lines: str
) -> None:
    runs, kept = runs_the_newer(machine), client.succeed(f"cat {LOCK}")
    typed(client, TYPED, *lines)
    if (runs_the_newer(machine), client.succeed(f"cat {LOCK}")) != (runs, kept):
        message = "without --update the server got another release"
        raise AssertionError(message)


def pc_off(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> None:
    *begins, test, switch, enter, _, _, _ = set_up(
        installer, machine, client, server, remote
    )
    off_while_it_builds(machine, client, *begins, test)
    machine.succeed(
        "monad-boot stays",
        f"test $(readlink /run/current-system) = {server.first}",
    )
    turned_on(machine, client)
    off_while_it_starts(machine, client, client.shutdown, *begins, test)
    second = runs_the_newer(machine)
    goes_back(machine, server, UNWRITTEN.format(second), "first")
    turned_on(machine, client)
    loses_the_lock(machine, client, remote, *begins, test)
    off_while_it_starts(machine, client, client.crash, *begins, switch)
    turned_on(machine, client)
    takes_the_release_back(machine, client, remote, begins[0])
    says_next(typed(client, TYPED, enter), "sudo systemctl reboot")
    again = test.replace(" --update", "")
    stays_on_the_lock(machine, client, *begins, again)


def read_guide(guide: str, machine: QemuMachine, title: str) -> list[str]:
    person, address = account(machine).split("@")
    words = {
        "<date>": "2026-12-31",
        "<stick>": STICK,
        "<file of the second key>": f"{STICK}/server-second",
        "<host>": "monados",
        "<PC>": "laptop",
        "<lost>": "laptop",
        "<person>": person,
        "<address>": address,
        "<version>": "VERSION",
    }
    return written(guide, title, words)


def lose_the_pc(client: QemuMachine, remote: Remote) -> None:
    client.succeed(
        f"install -D --mode=0644 {remote.second} {STICK}/server-second",
        f"mv {FOLDER} {STICK}/copy",
        f"rm {STICK}/copy/hosts/monados/key.pub",
        f"sed --in-place s:Zurich:Rome: {STICK}/copy/hosts/monados/host.nix",
    )
    take_a_pc(client)


def take_a_pc(client: QemuMachine) -> None:
    client.succeed(
        "rm --recursive /home/owner",
        "install --directory --mode=0700 --owner=owner /home/owner",
    )


def enters_by(machine: QemuMachine, client: QemuMachine, key: str) -> None:
    client.succeed(
        f"install --mode=0400 {key} /run/enters",
        f"{SSH.replace('/etc/key', '/run/enters')} -n {account(machine)} true",
    )


def shuts_out_the_lost(machine: QemuMachine, client: QemuMachine) -> None:
    refused = client.fail(f"{SSH} -n {account(machine)} true 2>&1")
    if "Permission denied (publickey)" not in refused:
        message = f"the lost key is not refused: {refused}"
        raise AssertionError(message)


def updates_alone(
    machine: QemuMachine, client: QemuMachine, server: Server, remote: Remote
) -> str:
    commands = read_guide(
        remote.guide, machine, "Update a Server without Your PC"
    )
    restarts = commands.index("sudo systemctl reboot") + 1
    said = typed(client, TYPED, *commands[:restarts])
    says_next(said, "nh os switch", "sudo systemctl reboot")
    *_, second = re.findall(r"^>>> (/nix/store/\S+)$", said, re.MULTILINE)
    back(machine, replace(server, second=second), "second", "a trial")
    left = [it.replace("VERSION", second) for it in commands[restarts:]]
    account(machine)
    said = typed(client, TYPED, *left)
    says_next(said, left[1])
    if f"{second} is written for good" not in said:
        message = f"the update without the PC does not end: {said}"
        raise AssertionError(message)
    client.fail("test -e /home/owner/server-second")
    return second


def is_alone(
    machine: QemuMachine, client: QemuMachine, second: str, remote: Remote
) -> None:
    machine.succeed(
        f"test $(readlink --canonicalize {PROFILE}) = {second}",
        f"test $(ls --directory {PROFILE}-*-link | wc --lines) = 1",
        "test ! -e /home/alice/monad && test ! -e /home/alice/.bashrc",
        f"grep --quiet {remote.newest} {CARRIED}",
    )
    keys = KEY.findall(
        machine.succeed("cat /etc/monad/people/alice/person.nix")
    )
    if [name for name, _ in keys] != ["second"]:
        message = f"the server keeps these keys: {keys}"
        raise AssertionError(message)
    enters_by(machine, client, remote.second)
    shuts_out_the_lost(machine, client)


def bring_the_keys(client: QemuMachine, said: str) -> None:
    new = " ".join(
        client.succeed("cat /home/owner/.ssh/id_ed25519.pub").split()[:2]
    )
    keys = (*KEY.findall(said), ("desk", new))
    lines = "".join(f'    {name} = "{key}";\n' for name, key in keys)
    file = f"{FOLDER}/people/alice/person.nix"
    whole = client.succeed(f"cat {file}")
    merged = re.sub(
        r"(sshKeys = \{\n)[^}]*", lambda it: it[1] + lines + "  ", whole
    )
    client.succeed(f"printf %s {shlex.quote(merged)} >{file}")


def after_the_folder(machine: QemuMachine, remote: Remote) -> list[str]:
    guide = read_guide(remote.guide, machine, "Start Again on a New PC")
    brings, _, _ = read_guide(
        remote.guide, machine, "Bring the Files of a Server into Your Folder"
    )
    steps = [it for it in guide if not it.startswith(MAKES_THE_FOLDER)]
    place = next(at for at, step in enumerate(steps, 1) if " stat " in step)
    return [*steps[:place], brings, *steps[place:]]


def starts_again(
    machine: QemuMachine, client: QemuMachine, remote: Remote
) -> None:
    *brings, prints, leaves = after_the_folder(machine, remote)
    *updates, enter, _, _, _ = read(remote.readme, machine)
    client.succeed(
        f"cp --recursive {STICK}/copy {FOLDER}",
        f"chown --recursive owner {FOLDER}",
        "su --login owner --command 'ssh-agent -a ~/agent' >&2",
    )
    host = "hosts/monados/host.nix"
    said = typed(
        client,
        TYPED,
        AGENT,
        f"cd {FOLDER}",
        *brings,
        f"test -w {host} && grep Rome {host}.~1~",
        f"cmp flake.lock {STICK}/copy/flake.lock",
    )
    if not re.search(r"^20\d\d-\d\d-\d\d \d\d:", said, re.MULTILINE):
        message = f"the server does not say the day of its version: {said}"
        raise AssertionError(message)
    carries(machine, client, host)
    bring_the_keys(client, said)
    said = typed(client, TYPED, AGENT, enter, prints)
    [public] = re.findall(r"^age1pq1\S+$", said, re.MULTILINE)
    client.succeed(f"echo {public} >{FOLDER}/hosts/monados/key.pub")
    typed(client, TYPED, AGENT, *updates)
    typed(client, TYPED, AGENT, leaves)


def is_whole_again(
    machine: QemuMachine, client: QemuMachine, remote: Remote
) -> None:
    client.succeed(
        f"cmp {remote.public} {FOLDER}/hosts/monados/key.pub",
        f"grep --quiet alice@example.org {FOLDER}/people/alice/person.nix",
        f"test -e {FOLDER}/hosts/other/host.nix",
        "test ! -e /home/owner/server-second",
    )
    carries(machine, client, "flake.lock", "hosts/monados/key.pub")
    client.succeed(
        "su --login owner --command"
        f" 'ssh -n -o BatchMode=yes {account(machine)} true'"
    )
    enters_by(machine, client, remote.second)
    shuts_out_the_lost(machine, client)


def pc_lost(
    installer: QemuMachine,
    machine: QemuMachine,
    client: QemuMachine,
    server: Server,
    remote: Remote,
) -> None:
    set_up(installer, machine, client, server, remote)
    machine.fail("test -e /etc/monad/hosts/monados/key.pub")
    machine.succeed(f"grep --quiet {remote.older} {CARRIED}")
    machine.succeed(f"nix-store --load-db <{remote.downloads}/registration")
    lose_the_pc(client, remote)
    machine.succeed("echo : >/home/alice/.bashrc")
    second = updates_alone(machine, client, server, remote)
    is_alone(machine, client, second, remote)
    take_a_pc(client)
    starts_again(machine, client, remote)
    is_whole_again(machine, client, remote)
