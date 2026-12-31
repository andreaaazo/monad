# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import shlex
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

FLAKE = """{
  outputs = _: {
    nixosConfigurations = builtins.mapAttrs (name: _: {
      config.system.build.toplevel.outPath =
        import (./hosts + "/${name}/host.nix");
    }) (builtins.readDir ./hosts);
  };
}
"""
FOLDER = "/persist/monad"
KEY = "/persist/keys/folder_ed25519"
OTHER = "hosts/other/host.nix"
OWN = "hosts/monados/host.nix"
PROFILE = "/nix/var/nix/profiles/system"
SHARED = "refs/monad/folder"
STATE = "/var/lib/monad-folder"
UNIT = "monad-folder.service"
WAITS = (
    "A change of the folder waits here until this machine keeps it. "
    "Type: nh os switch"
)


class Owner:
    def __init__(self, machine: QemuMachine, person: str) -> None:
        self.machine = machine
        self.person = person

    def expect_given(self, place: str, content: str) -> None:
        given = self.git(f"show {SHARED}:{place}")
        if given != content:
            message = f"the others are given {given!r} in {place}"
            raise AssertionError(message)

    def git(self, words: str) -> str:
        return self.run(f"git -C {FOLDER} {words}")

    def look(self) -> None:
        self.machine.succeed(f"systemctl start {UNIT}")

    def notices(self) -> list[str]:
        said = json.loads(self.machine.succeed(f"cat {STATE}/notices.json"))
        return [notice["text"] for notice in said or []]

    def run(self, command: str) -> str:
        typed = shlex.quote(command)
        return self.machine.succeed(
            f"runuser --login {self.person} --command {typed}"
        ).strip()

    def write(self, place: str, content: str) -> None:
        self.run(
            f"mkdir --parents $(dirname {FOLDER}/{place}) && "
            f"printf %s {shlex.quote(content)} >{FOLDER}/{place}"
        )


def begin(owner: Owner) -> None:
    owner.machine.start()
    owner.machine.wait_for_unit("multi-user.target")
    owner.machine.succeed(
        "systemctl stop monad-folder.timer",
        f"nix-env --profile {PROFILE} --set $(readlink /run/current-system)",
    )
    system = owner.machine.succeed("readlink /run/current-system").strip()
    owner.write("flake.nix", FLAKE)
    owner.write(".gitignore", "*\n")
    owner.write(OWN, f'"{system}"')
    owner.write(OTHER, '"one"')
    owner.look()
    owner.look()
    owner.expect_given(OTHER, '"one"')


def expect_the_key_closed(owner: Owner) -> None:
    owner.machine.succeed(
        f'[ "$(stat --format="%U %a" {KEY})" = "root 600" ]',
        f'[ "$(stat --format="%U %a" {STATE})" = "{owner.person} 700" ]',
    )
    agent = owner.machine.succeed(
        "systemctl show --property=MainPID --value monad-folder-key.service"
    ).strip()
    owner.run(f"! cat {KEY} && ! head --bytes=1 /proc/{agent}/environ")
    signs = json.loads(owner.run(f"cat {FOLDER}/devices/monados.json"))["signs"]
    owner.run(
        f"echo 'monados namespaces=\"git\" {signs}' >known && "
        f"git -C {FOLDER} -c gpg.ssh.allowedSignersFile=$HOME/known "
        f"verify-commit {SHARED}"
    )
    public = owner.machine.succeed(f"ssh-keygen -y -f {KEY}").strip()
    if public != signs:
        message = f"the folder names {signs}, and the machine holds {public}"
        raise AssertionError(message)


def keep_another_system(owner: Owner, system: str) -> None:
    owner.write(OWN, f'"{system}"')
    owner.look()
    owner.look()
    if owner.notices() != [WAITS]:
        message = f"it says {owner.notices()}"
        raise AssertionError(message)
    owner.machine.succeed(f"nix-env --profile {PROFILE} --set {system}")
    owner.machine.wait_until_succeeds(
        f"git --git-dir={STATE}/history show {SHARED}:{OWN} | grep {system}",
        timeout=60,
    )


def look_by_itself(owner: Owner) -> None:
    owner.write(OTHER, '"two"')
    owner.machine.succeed("systemctl start monad-folder.timer")
    owner.machine.wait_until_succeeds(
        f"git --git-dir={STATE}/history show {SHARED}:{OTHER} | grep two",
        timeout=200,
    )


def cut_the_power(owner: Owner, system: str) -> None:
    owner.machine.crash()
    owner.machine.start()
    owner.machine.wait_for_unit("multi-user.target")
    owner.machine.succeed(
        "systemctl stop monad-folder.timer",
        f"nix-env --profile {PROFILE} --set {system}",
    )


def cut_after_a_change(owner: Owner, system: str) -> None:
    owner.machine.succeed("systemctl stop monad-folder.timer")
    owner.write(OTHER, '"three"')
    owner.look()
    owner.look()
    owner.expect_given(OTHER, '"three"')
    cut_the_power(owner, system)
    owner.expect_given(OTHER, '"three"')
    owner.git("fsck --strict")
    owner.notices()


def cut_with_git_at_work(owner: Owner, system: str) -> None:
    locks = f"{STATE}/history/index.lock {STATE}/history/{SHARED}.lock"
    owner.run(f"touch {locks}")
    owner.machine.succeed("sync")
    cut_the_power(owner, system)
    owner.write(OTHER, '"four"')
    owner.look()
    owner.look()
    owner.expect_given(OTHER, '"four"')
    expect_the_key_closed(owner)


def main(machine: QemuMachine, person: str, system: str) -> None:
    owner = Owner(machine, person)
    begin(owner)
    expect_the_key_closed(owner)
    keep_another_system(owner, system)
    look_by_itself(owner)
    cut_after_a_change(owner, system)
    cut_with_git_at_work(owner, system)
