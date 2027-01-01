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
      config.system.build.toplevel = let
        made = (import (./hosts + "/${name}/host.nix")).system;
      in if builtins.match "/nix/store/.*" made == null then made
        else builtins.appendContext made { ${made}.path = true; };
    }) (builtins.readDir ./hosts);
  };
}
"""
AGENT = "/run/monad-folder-key/agent"
COPIES = "find /nix/.rw-store/upper -name canary | grep canary"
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
STOPPED = (
    "The folder could not be looked at: it was stopped before its end: "
    "killed, KILL"
)
THIEF = "/run/monad-folder/thief"
UNIT = "monad-folder.service"
WAITS = (
    f"The change of {OWN} waits here until this machine keeps it. "
    "Type: nh os switch"
)
WITHOUT_KEY = (
    "The folder could not be looked at: the agent holds no key of this device,"
    " or more than one. To see why, type: journalctl --unit monad-folder-key"
)


def data(system: str) -> str:
    return f'{{ system = "{system}"; }}'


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
        self.machine.wait_until_fails(
            "systemctl is-active --quiet monad-folder-key.service", timeout=60
        )
        self.machine.succeed(f"systemctl start {UNIT}")

    def notices(self) -> list[str]:
        said = json.loads(self.machine.succeed(f"cat {STATE}/notices.json"))
        return [notice["text"] for notice in said or []]

    def reads(self) -> list[str]:
        return self.run("bash -i -c exit 2>&1").splitlines()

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
    owner.write(OWN, data(system))
    owner.write(OTHER, data("one"))
    owner.look()
    owner.look()
    owner.expect_given(OTHER, data("one"))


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


def expect_its_folder_alone(owner: Owner) -> None:
    home = f"/persist/home/{owner.person}"
    places = {"home": f"{home}/.ssh", "secrets": "/run/secrets.d/1"}
    owner.machine.succeed(
        f"mkdir --parents {' '.join(places.values())}",
        f"chown --recursive {owner.person} {home} {places['secrets']}",
        f"systemd-run --unit=beside --uid={owner.person} sleep infinity",
    )
    for name, place in places.items():
        owner.run(
            f"echo {name} >{place}/canary && git init --quiet {place} && "
            f"git -C {place} add canary && git -C {place} "
            "-c user.name=x -c user.email=x commit --quiet --message=x"
        )
    beside = owner.machine.succeed(
        "systemctl show --property=MainPID --value beside"
    ).strip()
    places["process"] = f"/proc/{beside}/root{places['home']}"
    settings = json.loads(owner.machine.succeed("cat /etc/monad-folder.json"))
    held = settings["enter"]["confined"]
    sees = f"systemd-run --quiet --wait --pipe {shlex.join(held)} {PROGRAMS}"
    hides = [
        line.split("=", 2)[2].removeprefix("-")
        for line in held
        if line.startswith("--property=InaccessiblePaths=")
    ]
    owner.machine.succeed(f"mkdir --parents {' '.join(hides)}")
    owner.machine.succeed(f"{sees}/test -w {FOLDER}/flake.nix")
    for place in (*places.values(), *hides, "/persist/passwords"):
        owner.machine.succeed(f"ls {place}")
        owner.machine.fail(f"{sees}/ls {place}")
    for name, place in places.items():
        change = owner.run(f"git -C {place} rev-parse HEAD")
        seen = f'inputs.seen = {{ url = "path:{place}"; flake = false; }};'
        refuse(owner, name, FLAKE.replace("outputs", f"{seen} outputs", 1))
        seen = f'{{ url = "file://{place}"; rev = "{change}"; }}'
        refuse(
            owner,
            name,
            FLAKE.replace(
                "import",
                f"builtins.seq (builtins.fetchGit {seen}).rev import",
                1,
            ),
        )
    owner.run(
        "nix --extra-experimental-features nix-command store add "
        f"{places['home']}"
    )
    owner.machine.succeed(COPIES)
    owner.machine.succeed("systemctl stop beside")
    owner.write("flake.nix", FLAKE)
    owner.look()
    owner.look()


def refuse(owner: Owner, name: str, flake: str) -> None:
    owner.write("flake.nix", flake)
    owner.look()
    owner.look()
    said = "\n".join(owner.notices())
    if "The change of flake.nix stays here: " not in said:
        message = f"a folder that reads what is in {name} says {said}"
        raise AssertionError(message)
    owner.machine.fail(COPIES)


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
    owner.write(OWN, data(system))
    owner.look()
    owner.look()
    if owner.notices() != [WAITS] or owner.reads().count(WAITS) != 1:
        message = f"it says {owner.notices()}, a terminal {owner.reads()}"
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
    owner.look()
    if WAITS in owner.reads():
        message = "a terminal says what waits no more"
        raise AssertionError(message)


def kill_a_look(owner: Owner) -> None:
    owner.machine.succeed(
        "systemd-run --setenv=PATH --unit=holds"
        f" flock {STATE}/held sleep infinity"
    )
    owner.machine.wait_until_fails(
        f"flock --nonblock {STATE}/held true", timeout=10
    )
    owner.machine.succeed(f"systemctl start --no-block {UNIT}")
    owner.machine.wait_until_succeeds(
        f"systemctl show --property=SubState {UNIT} | grep --word-regexp start",
        timeout=30,
    )
    owner.machine.succeed(f"systemctl kill --signal=KILL {UNIT}")
    owner.machine.wait_until_fails(
        f"systemctl show --property=ActiveState {UNIT} | grep activating",
        timeout=30,
    )
    if owner.reads().count(STOPPED) != 1:
        message = f"after a look that was killed a terminal {owner.reads()}"
        raise AssertionError(message)
    owner.machine.succeed("systemctl stop holds.service")
    owner.look()
    if STOPPED in owner.reads():
        message = "a terminal says a failure of before"
        raise AssertionError(message)


def look_without_the_key(owner: Owner) -> None:
    owner.machine.succeed(f"mv {KEY} {KEY}.away && echo no key >{KEY}")
    owner.look()
    if owner.reads().count(WITHOUT_KEY) != 1:
        message = f"without its key a terminal says {owner.reads()}"
        raise AssertionError(message)
    owner.machine.succeed(f"mv {KEY}.away {KEY}")
    owner.look()
    if WITHOUT_KEY in owner.reads():
        message = "a terminal says a failure of before"
        raise AssertionError(message)


def look_by_itself(owner: Owner) -> None:
    owner.write(OTHER, data("two"))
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


def expect_away(owner: Owner) -> None:
    held = owner.run(f"cat {FOLDER}/{OTHER}")
    if held != data("away") or owner.git("status --porcelain"):
        message = f"the folder holds {held}, and says {owner.notices()}"
        raise AssertionError(message)
    owner.expect_given(OTHER, data("away"))


def take_from_another(owner: Owner, system: str) -> None:
    owner.run(
        f"git config --global user.name {owner.person} && "
        f"git config --global user.email {owner.person}@example.org && "
        "ssh-keygen -q -t ed25519 -N '' -C '' -f away"
    )
    device = {"signs": owner.run("cat away.pub"), "version": 1}
    owner.write("devices/away.json", json.dumps(device))
    owner.git("add --force devices/away.json")
    owner.git("commit --quiet --message 'a device of mine'")
    owner.look()
    owner.look()
    owner.run(
        f"git clone --quiet --branch folder {STATE}/history elsewhere && "
        f"printf %s '{data('away')}' >elsewhere/{OTHER} && "
        "git -C elsewhere -c gpg.format=ssh -c user.signingKey=$HOME/away "
        "-c user.name=away -c user.email=away "
        "commit --quiet --all --gpg-sign --message 'from another device'"
    )
    owner.git("fetch --quiet $HOME/elsewhere folder:refs/devices/away")
    owner.machine.succeed("sync")
    owner.look()
    cut_the_power(owner, system)
    expect_away(owner)
    owner.look()
    owner.look()
    expect_away(owner)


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
    owner.write(OTHER, data("three"))
    owner.look()
    owner.look()
    owner.expect_given(OTHER, data("three"))
    cut_the_power(owner, system)
    for _ in range(3):
        held = owner.run(f"cat {FOLDER}/{OTHER}")
        if held != data("three") or owner.git("status --porcelain"):
            message = f"the power cut took the folder back to {held}"
            raise AssertionError(message)
        owner.expect_given(OTHER, data("three"))
        owner.look()
    owner.git("fsck --strict")
    owner.notices()


def cut_with_git_at_work(owner: Owner, system: str) -> None:
    locks = f"{STATE}/history/index.lock {STATE}/history/{SHARED}.lock"
    owner.run(f"touch {locks}")
    owner.machine.succeed("sync")
    cut_the_power(owner, system)
    owner.write(OTHER, data("four"))
    owner.look()
    owner.look()
    owner.expect_given(OTHER, data("four"))


def main(machine: QemuMachine, person: str, system: str) -> None:
    owner = Owner(machine, person)
    begin(owner)
    key = expect_the_key_closed(owner)
    expect_its_folder_alone(owner)
    machine.succeed("[ $(cat /proc/sys/kernel/yama/ptrace_scope) -ge 1 ]")
    steal_the_key(owner, f"[[ -S {AGENT} && ! {AGENT} -ef {THIEF} ]] &&")
    steal_the_key(owner, "")
    keep_another_system(owner, system)
    kill_a_look(owner)
    look_without_the_key(owner)
    look_by_itself(owner)
    take_from_another(owner, system)
    fail_beside_a_switch(owner)
    cut_after_a_change(owner, system)
    cut_with_git_at_work(owner, system)
    after = expect_the_key_closed(owner)
    if after != key:
        message = f"the machine signed with {key}, and signs with {after}"
        raise AssertionError(message)
