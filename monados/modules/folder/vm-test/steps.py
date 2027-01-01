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
AGENT = "/run/monad-folder-key/agent"
FOLDER = "/persist/monad"
KEY = "/persist/keys/folder_ed25519"
OTHER = "hosts/other/host.nix"
OWN = "hosts/monados/host.nix"
PROFILE = "/nix/var/nix/profiles/system"
PROGRAMS = "/run/current-system/sw/bin"
SHARED = "refs/monad/folder"
STARTS = 30
STARTERS = "monad-folder.timer monad-folder.path"
STATE = "/var/lib/monad-folder"
THIEF = "/run/monad-folder/thief"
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
        self.machine.wait_until_fails(
            f"systemctl show --property=ActiveState {UNIT} | grep activating",
            timeout=60,
        )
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
        f"systemctl stop {STARTERS}",
        f"nix-env --profile {PROFILE} --set $(readlink /run/current-system)",
        "umask 077 && mkdir --parents /persist/passwords"
        f" && echo '$y$trial' >/persist/passwords/{owner.person}",
    )
    system = owner.machine.succeed("readlink /run/current-system").strip()
    owner.write("flake.nix", FLAKE)
    owner.write(".gitignore", "*\n")
    owner.write(OWN, f'"{system}"')
    owner.write(OTHER, '"one"')
    owner.look()
    owner.look()
    owner.expect_given(OTHER, '"one"')


def expect_the_key_closed(owner: Owner) -> str:
    owner.machine.succeed(
        f'[ "$(stat --format="%U %a" {KEY})" = "root 600" ]',
        f'[ "$(stat --format="%U %a" {STATE})" = "{owner.person} 700" ]',
        "systemd-run --unit=holds --property=Requires=monad-folder-key.service"
        " --property=After=monad-folder-key.service sleep infinity",
    )
    agent = owner.machine.wait_until_succeeds(
        "pgrep --exact ssh-agent", timeout=30
    ).strip()
    owner.run(f"test -S {AGENT} && ! cat {KEY}")
    owner.run(
        f"test -d /proc/{agent} && ! head --bytes=1 /proc/{agent}/environ"
    )
    owner.machine.succeed("systemctl stop holds.service")
    owner.machine.wait_until_fails("pgrep --exact ssh-agent", timeout=30)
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
    return public


def steal_the_key(owner: Owner, moment: str) -> None:
    steal = f"while :; do {moment} ln --force {THIEF} {AGENT}; done 2>/dev/null"
    owner.machine.succeed(
        f"systemd-run --unit=thief --uid={owner.person} --property=Type=exec"
        f" --setenv=PATH={PROGRAMS} {PROGRAMS}/bash"
        f" -c {shlex.quote(f'ssh-agent -a {THIEF} && {steal}')}"
    )
    owner.machine.wait_until_succeeds(f"test -S {THIEF}", timeout=30)
    failed = [
        said
        for code, said in (
            owner.machine.execute(f"systemctl start {UNIT} 2>&1")
            for _ in range(STARTS)
        )
        if code
    ]
    owner.machine.succeed("systemctl is-active thief.service")
    held = owner.run(f"SSH_AUTH_SOCK={THIEF} ssh-add -L || true")
    if "ssh-ed25519" in held:
        message = f"a program of the person holds the key: {held}"
        raise AssertionError(message)
    owner.machine.succeed("systemctl stop thief.service", f"rm --force {THIEF}")
    if failed or owner.notices():
        message = f"beside a thief: {failed}, {owner.notices()}"
        raise AssertionError(message)


def keep_another_system(owner: Owner, system: str) -> None:
    owner.write(OWN, f'"{system}"')
    owner.look()
    owner.look()
    if owner.notices() != [WAITS]:
        message = f"it says {owner.notices()}"
        raise AssertionError(message)
    owner.machine.succeed(
        "systemctl start monad-folder.path",
        f"nix-env --profile {PROFILE} --set {system}",
    )
    owner.machine.wait_until_succeeds(
        f"git --git-dir={STATE}/history show {SHARED}:{OWN} | grep {system}",
        timeout=60,
    )
    owner.machine.succeed("systemctl stop monad-folder.path")


def look_by_itself(owner: Owner) -> None:
    owner.write(OTHER, '"two"')
    owner.machine.succeed("systemctl start monad-folder.timer")
    owner.machine.wait_until_succeeds(
        f"git --git-dir={STATE}/history show {SHARED}:{OTHER} | grep two",
        timeout=200,
    )


def fail_beside_a_switch(owner: Owner) -> None:
    device = f"{FOLDER}/devices/monados.json"
    owner.machine.succeed(
        f"cp {device} /root/device",
        f'sed --in-place \'s/"version": 1/"version": 2/\' {device}',
    )
    owner.look()
    if "update this machine first" not in " ".join(owner.notices()):
        message = f"it says {owner.notices()}"
        raise AssertionError(message)
    owner.machine.succeed(
        "/run/current-system/bin/switch-to-configuration test",
        '[ -z "$(systemctl --failed --quiet --plain)" ]',
        f"cp --no-preserve=all /root/device {device}",
        f"systemctl stop {STARTERS}",
    )
    owner.look()


def cut_the_power(owner: Owner, system: str) -> None:
    owner.machine.crash()
    owner.machine.start()
    owner.machine.wait_for_unit("multi-user.target")
    owner.machine.succeed(
        f"systemctl stop {STARTERS}",
        f"nix-env --profile {PROFILE} --set {system}",
    )


def cut_after_a_change(owner: Owner, system: str) -> None:
    owner.machine.succeed("systemctl stop monad-folder.timer")
    owner.write(OTHER, '"three"')
    owner.look()
    owner.look()
    owner.expect_given(OTHER, '"three"')
    cut_the_power(owner, system)
    for _ in range(3):
        held = owner.run(f"cat {FOLDER}/{OTHER}")
        if held != '"three"' or owner.git("status --porcelain"):
            message = f"the power cut took the folder back to {held}"
            raise AssertionError(message)
        owner.expect_given(OTHER, '"three"')
        owner.look()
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


def main(machine: QemuMachine, person: str, system: str) -> None:
    owner = Owner(machine, person)
    begin(owner)
    key = expect_the_key_closed(owner)
    machine.succeed("[ $(cat /proc/sys/kernel/yama/ptrace_scope) -ge 1 ]")
    steal_the_key(owner, f"[[ -S {AGENT} && ! {AGENT} -ef {THIEF} ]] &&")
    steal_the_key(owner, "")
    keep_another_system(owner, system)
    look_by_itself(owner)
    fail_beside_a_switch(owner)
    cut_after_a_change(owner, system)
    cut_with_git_at_work(owner, system)
    after = expect_the_key_closed(owner)
    if after != key:
        message = f"the machine signed with {key}, and signs with {after}"
        raise AssertionError(message)
