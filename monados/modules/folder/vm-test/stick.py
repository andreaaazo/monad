# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import shlex
from pathlib import Path
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

COPIED = "The folder of your machines is whole on the stick: take it out"
EDIT = "This folder holds an edit that is not in the copy: hosts/"
FLAKE = """{
  outputs = _: {
    lib.copy.state = builtins.hashFile "sha256" ./hosts/other/host.nix;
    nixosConfigurations = builtins.mapAttrs (name: _: {
      config.system.build.toplevel = let
        made = (import (./hosts + "/${name}/host.nix")).system;
      in if builtins.match "/nix/store/.*" made == null then made
        else builtins.appendContext made { ${made}.path = true; };
    }) (builtins.readDir ./hosts);
  };
}
"""
FOLDER = "/persist/monad"
PLANTED = "machines-2099-01-01-ffffffffffffffff.age"
OTHER = "hosts/other/host.nix"
OWN = "hosts/monados/host.nix"
KEYS = "/mnt/keys"
LINES = "/run/monad-folder-stick/*/line.txt"
PROFILE = "/nix/var/nix/profiles/system"
SIZE = 64 << 20
SKIPPED = "monad-folder-stick@sd[a-z]1.service: Skipped due to"
STATE = "/var/lib/monad-folder"
TYPED = "the words of the trial"
TYPES = """set timeout 120
spawn -noecho {command}
expect {{
  -re {{assphrase[^\\r\\n:]*:}} {{ send "{typed}\\r"; exp_continue }}
  eof
}}
exit [lindex [wait] 3]
"""


class Owner:
    def __init__(self, machine: QemuMachine, person: str) -> None:
        self.machine = machine
        self.person = person

    def run(self, command: str) -> str:
        typed = shlex.quote(command)
        return self.machine.succeed(
            f"runuser --login {self.person} --command {typed}"
        ).strip()

    def types(self, command: str, folder: str = FOLDER) -> str:
        script = TYPES.format(command=command, typed=TYPED)
        self.run(f"printf %s {shlex.quote(script)} >types")
        return self.run(f"cd {folder} && expect ~/types")

    def write(self, place: str, content: str) -> None:
        self.run(
            f"mkdir --parents $(dirname {FOLDER}/{place}) && "
            f"printf %s {shlex.quote(content)} >{FOLDER}/{place}"
        )

    def reads(self) -> str:
        return self.run("bash -i -c true 2>&1")


def data(system: str) -> str:
    return f'{{ system = "{system}"; }}'


def make_stick(name: str) -> Path:
    image = Path.cwd() / f"{name}.img"
    with image.open("wb") as file:
        file.truncate(SIZE)
    return image


def plug(owner: Owner, name: str) -> str:
    drive = f"if=none,id={name},format=raw,file={Path.cwd()}/{name}.img"
    for command in (
        f"drive_add 0 {drive}",
        f"device_add usb-storage,drive={name},serial={name},id={name}",
    ):
        answer = owner.machine.send_monitor_command(command)
        if "rror" in answer:
            message = f"QEMU does not plug the stick in: {answer}"
            raise AssertionError(message)
    link = f"/dev/disk/by-id/usb-QEMU_QEMU_HARDDISK_{name}-0:0"
    owner.machine.wait_until_succeeds(f"test -e {link}", timeout=30)
    owner.machine.succeed("udevadm settle")
    return link


def pull(owner: Owner, name: str) -> None:
    owner.machine.send_monitor_command(f"device_del {name}")
    owner.machine.wait_until_fails(
        f"test -e /dev/disk/by-id/usb-QEMU_QEMU_HARDDISK_{name}-0:0", timeout=30
    )
    owner.machine.wait_until_fails(f"ls {LINES}", timeout=30)


def begin(owner: Owner) -> None:
    owner.machine.start()
    owner.machine.wait_for_unit("multi-user.target")
    system = owner.machine.succeed("readlink /run/current-system").strip()
    owner.machine.succeed(f"nix-env --profile {PROFILE} --set {system}")
    owner.write("flake.nix", FLAKE)
    owner.write(OWN, data(system))
    give(owner, "of before")


def give(owner: Owner, words: str) -> None:
    owner.write(OTHER, data(words))
    owner.machine.wait_until_succeeds(
        "systemctl start monad-folder.service && "
        f"git --git-dir={STATE}/history show refs/monad/folder:{OTHER} "
        f"| grep '{words}'",
        timeout=120,
    )


def introduce(owner: Owner, name: str, makes: str, copy: str) -> None:
    make_stick(name)
    stick = plug(owner, name)
    owner.machine.succeed(
        f"{makes} {stick}",
        "udevadm settle",
        f"mkdir --parents {KEYS}",
        f"mount --options uid={owner.person} {stick} {KEYS}",
    )
    owner.types(f"{copy} {KEYS}")
    owner.machine.succeed(f"test -e {KEYS}/machines.key.age", f"umount {KEYS}")
    pull(owner, name)


def copy_by_itself(owner: Owner, name: str) -> None:
    give(owner, f"of {name}")
    owner.write(OTHER, "half an edit")
    stick = plug(owner, name)
    owner.machine.wait_until_succeeds(
        f"grep --fixed-strings '{COPIED}' {LINES}", timeout=120
    )
    for words in (COPIED, EDIT):
        if words not in owner.reads():
            message = f"a new terminal says {owner.reads()}"
            raise AssertionError(message)
    owner.machine.succeed('[ -z "$(findmnt --types vfat,exfat)" ]')
    owner.machine.succeed(
        f"mount --read-only --options uid={owner.person} {stick} {KEYS}"
    )
    owner.run(f"cp {KEYS}/machines-*.age copy && cp {KEYS}/*.key.age key")
    owner.machine.succeed(f"umount {KEYS}")
    owner.types("age --decrypt --identity key --output tar copy", "~")
    held = owner.run(f"tar --extract --to-stdout --file=tar ./{OTHER}")
    if held != data(f"of {name}"):
        message = f"the copy holds {held}"
        raise AssertionError(message)
    pull(owner, name)


def take_the_folder_back(owner: Owner, name: str) -> None:
    stick = plug(owner, name)
    owner.machine.wait_until_succeeds(
        f"grep --fixed-strings '{COPIED}' {LINES}", timeout=120
    )
    owner.machine.succeed(f"mount --options uid={owner.person} {stick} {KEYS}")
    uuid = owner.machine.succeed(
        f"lsblk --noheadings --nodeps --output UUID {stick}"
    )
    known = f"{FOLDER}/devices/stick-{uuid.strip().lower()}.json"
    opens = json.loads(owner.run(f"cat {known}"))["opens"]
    owner.run(
        "mkdir --parents planted/hosts/thief back && "
        "echo of a thief >planted/hosts/thief/host.nix && "
        "tar --create --directory=planted . | "
        f"age --encrypt --recipient {opens} --output {KEYS}/{PLANTED}"
    )
    said = owner.types(f"restore {KEYS}", "~/back")
    for words in (
        f"Not taken: {PLANTED}: it holds no history, by which to see",
        "Your folder is back, as monados changed it on ",
    ):
        if words not in said:
            message = f"the restore says {said}"
            raise AssertionError(message)
    held = owner.run(f"ls back/hosts && cat back/{OTHER}")
    if held.splitlines() != ["monados", "other", data(f"of {name}")]:
        message = f"the folder taken back holds {held}"
        raise AssertionError(message)
    owner.machine.succeed(f"rm {KEYS}/{PLANTED}", f"umount {KEYS}")
    pull(owner, name)


def leave_another_stick_alone(owner: Owner) -> None:
    make_stick("other")
    stick = plug(owner, "other")
    owner.machine.succeed(f"mkfs.vfat {stick}")
    pull(owner, "other")
    before = Path("other.img").read_bytes()
    said = owner.machine.succeed("journalctl --lines=0 --show-cursor")
    seen = said.partition("-- cursor: ")[2].strip()
    plug(owner, "other")
    owner.machine.wait_until_succeeds(
        f"journalctl --after-cursor={shlex.quote(seen)} | "
        f"grep {shlex.quote(SKIPPED)}",
        timeout=30,
    )
    owner.machine.fail(f"ls {LINES}")
    pull(owner, "other")
    if Path("other.img").read_bytes() != before:
        message = "a stick that the folder does not know was written"
        raise AssertionError(message)


def say_what_stops_the_copy(owner: Owner, name: str) -> None:
    owner.write("lost.txt", "AGE-SECRET-KEY-1TRIAL")
    plug(owner, name)
    owner.machine.wait_until_succeeds(
        f"grep 'was not copied on the stick: a key is in this folder' {LINES}",
        timeout=120,
    )
    if "./lost.txt" not in owner.reads():
        message = f"a new terminal says {owner.reads()}"
        raise AssertionError(message)
    pull(owner, name)
    owner.run(f"rm {FOLDER}/lost.txt")
    if "on the stick" in owner.reads():
        message = f"with no stick a terminal says {owner.reads()}"
        raise AssertionError(message)


def main(machine: QemuMachine, person: str, copy: str) -> None:
    owner = Owner(machine, person)
    begin(owner)
    for name, makes in (("fat", "mkfs.vfat"), ("exfat", "mkfs.exfat")):
        introduce(owner, name, makes, copy)
        copy_by_itself(owner, name)
    take_the_folder_back(owner, "exfat")
    leave_another_stick_alone(owner)
    say_what_stops_the_copy(owner, "fat")
