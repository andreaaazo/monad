# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import base64
import json
import shlex
import zlib
from typing import TYPE_CHECKING, TypedDict

if TYPE_CHECKING:
    from pathlib import Path

    from test_driver.machine import QemuMachine

CAME = [
    f"{who} came into your folder, let in by desk. "
    for who in (
        "lap",
        "r2d2, a server,",
        "stick-0, a stick that opens its copies,",
    )
]
CARRIED = "/var/lib/monad-folder/sealed"
CHOICES = "hosts/other/host.nix"
CLEAR = ("the-first-clear-word", "the-second-clear-word")
CONTROL = "a-word-that-the-server-does-hold"
DEFLATED = 0x78
DISK = "empty0.qcow2"
ENTER = "/etc/ssh/authorized_keys.d/monad-folder"
FOLDER = "/persist/monad"
GIVEN = "refs/monad/folder"
HISTORY = "git --git-dir=/var/lib/monad-folder/history"
HOST_KEY = "/persist/keys/ssh_host_ed25519_key"
LET_IN = "/run/let-in"
MAKES = """{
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
MEBIBYTE = 1 << 20
PROGRAMS = "/run/current-system/sw/bin"
SEALED = "age-encryption.org/v1"
SHUT = (
    "r2d2 does not let this machine in yet, so it carries the folder for the "
    'others alone. From a machine that it lets in, update it: "Update a '
    'Server" of monados/README.md says how.'
)
STATE = "/var/lib/monad-folder"
SYSTEM = "/nix/var/nix/profiles/system"
STICK = "/persist/stick"
TYPED = "the words of the stick"
TRUSTING = (
    "-F none -o BatchMode=yes -o ConnectTimeout=5 -o IdentitiesOnly=yes"
    " -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null"
)
WAIT = 150


def data(system: str) -> str:
    return f'{{ system = "{system}"; }}'


class Places(TypedDict):
    desk: str
    greeted: str
    lap: str
    r2d2: str
    restore: str


class Pc:
    def __init__(self, machine: QemuMachine, person: str) -> None:
        self.machine = machine
        self.name = machine.name
        self.person = person

    def starts(self) -> None:
        self.machine.start()
        self.machine.wait_for_unit("multi-user.target")
        self.machine.succeed(
            f"nix-env --profile {SYSTEM} --set $(readlink /run/current-system)"
        )

    def begins(self, **devices: str) -> None:
        self.starts()
        system = self.machine.succeed("readlink /run/current-system").strip()
        for name, content in devices.items():
            self.writes(f"devices/{name}.json", content)
        self.writes("flake.nix", MAKES)
        self.writes(f"people/{self.person}/person.nix", "{ }")
        self.writes(f"hosts/{self.name}/host.nix", data(system))
        self.looks(f"ls {FOLDER}/devices/{self.name}.json")

    def gives(self) -> str:
        return self.runs(f"git -C {FOLDER} rev-parse {GIVEN}")

    def lets_in(self, name: str, content: str) -> None:
        place = f"devices/{name}.json"
        self.writes(place, content)
        self.runs(
            f"cd {FOLDER} && git add --force {place} && git -c user.name=me"
            " -c user.email=me@example.org commit --quiet --message mine"
        )

    def looks(self, until: str) -> None:
        self.machine.wait_until_succeeds(
            f"systemctl start monad-folder.service && {until}", timeout=WAIT
        )

    def runs(self, command: str) -> str:
        return self.machine.succeed(
            f"runuser --login {self.person} --command {shlex.quote(command)}"
        ).strip()

    def says(self) -> list[str]:
        said = json.loads(self.machine.succeed(f"cat {STATE}/notices.json"))
        return [notice["text"] for notice in said or []]

    def holds(self, word: str) -> None:
        self.machine.wait_until_succeeds(
            f"grep --fixed-strings {word} {FOLDER}/{CHOICES}", timeout=WAIT
        )

    def reads(self, place: str) -> str:
        return self.runs(f"cat {FOLDER}/{place}")

    def writes(self, place: str, content: str) -> None:
        self.runs(
            f"mkdir --parents $(dirname {FOLDER}/{place}) && "
            f"printf %s {shlex.quote(content)} >{FOLDER}/{place}"
        )


def expect(what: str, found: object, wanted: object) -> None:
    if found != wanted:
        message = f"{what}: {found}, not {wanted}"
        raise AssertionError(message)


def give_the_server_its_key(server: QemuMachine, person: str) -> None:
    server.start()
    server.wait_for_unit("multi-user.target")
    server.succeed(
        "mkdir --parents /persist/keys",
        f"ssh-keygen -q -t ed25519 -N '' -C '' -f {HOST_KEY}",
        "systemctl reset-failed sshd.service",
        "systemctl restart sshd.service",
        f"install --directory --owner={person} {FOLDER}/hosts/r2d2",
        f"echo of-a-stranger >{FOLDER}/hosts/r2d2/host.nix",
        f"echo age1pq1 >{FOLDER}/hosts/r2d2/key.pub",
        f"echo another >{FOLDER}/hosts/notes",
        f"cp {ENTER} {LET_IN}",
        f"mount --bind {LET_IN} {ENTER}",
    )
    server.wait_for_open_port(22)


def let_in(server: QemuMachine, pc: Pc) -> None:
    signs = json.loads(pc.reads(f"devices/{pc.name}.json"))["signs"]
    server.succeed(f"echo 'restrict {signs}' >>{LET_IN}")


def bring_its_files(desk: Pc, server: QemuMachine, address: str) -> None:
    desk.runs(
        f"cd {FOLDER} && ssh -n {TRUSTING} -i /etc/key {desk.person}@{address}"
        " monad-files | tar -x"
    )
    identity = server.succeed(f"cut -d ' ' -f 1,2 {HOST_KEY}.pub")
    expect(
        "the file of the server",
        json.loads(desk.reads("devices/r2d2.json")),
        {"address": address, "identity": identity.strip(), "version": 1},
    )
    expect(
        "the server gives",
        desk.runs(f"cd {FOLDER} && ls devices hosts hosts/r2d2").split(),
        [
            *("devices:", "desk.json", "r2d2.json"),
            *("hosts:", "desk", "r2d2"),
            *("hosts/r2d2:", "key.pub"),
        ],
    )
    desk.writes("hosts/r2d2/host.nix", data("r2d2"))


def typed(pc: Pc, command: str, *asked: tuple[str, str]) -> str:
    steps = "; ".join(
        f"expect {{{words}}}; send {{{answer}}}; send \\r"
        for words, answer in asked
    )
    return pc.runs(
        "expect -c 'set timeout 60; expect_after timeout {exit 9};"
        f" spawn -noecho {command}; {steps};"
        " expect eof; exit [lindex [wait] 3]'"
    )


def copy_on_a_stick(desk: Pc) -> None:
    desk.machine.succeed(f"install --directory --owner={desk.person} {STICK}")
    desk.runs("mkdir copy && age-keygen -pq >key 2>/dev/null")
    opens = desk.runs("age-keygen -y key")
    desk.lets_in("stick-0", json.dumps({"opens": opens, "version": 1}))
    desk.looks(f"{HISTORY} cat-file -e {GIVEN}:devices/stick-0.json")
    signs = json.loads(desk.reads("devices/desk.json"))["signs"]
    desk.runs(
        f"echo '# device {signs} desk' >>key"
        f' && echo "# list $(git -C {FOLDER} rev-parse {GIVEN})" >>key'
        f" && git -C {FOLDER} bundle create"
        f" --quiet ~/copy/.monad-folder-history {GIVEN} && tar --create"
        " --directory=copy .monad-folder-history | age --encrypt"
        f" --recipient {opens} --output {STICK}/machines-2026-12-31.age"
    )
    typed(
        desk,
        f"age --encrypt --passphrase --output {STICK}/machines.key.age key",
        *(("nter passphrase", TYPED), ("onfirm passphrase", TYPED)),
    )


def refuse_who_is_not_in_yet(lap: Pc) -> None:
    lap.machine.wait_until_succeeds(
        f"grep 'does not let this machine in' {STATE}/notices.json",
        timeout=WAIT,
    )
    if SHUT not in lap.says():
        message = f"lap says {lap.says()}"
        raise AssertionError(message)


def change(pc: Pc, word: str) -> None:
    pc.writes(CHOICES, data(word))
    pc.looks(f"{HISTORY} grep --quiet {word} {GIVEN}")
    after = pc.gives()
    pc.machine.wait_until_succeeds(
        f'grep \'"what":"{after} \' {STATE}/carried.json'
        " | grep '\"missed\":false'",
        timeout=WAIT,
    )


def lose_the_pcs(desk: Pc, restore: str) -> None:
    desk.runs("mkdir machines")
    said = typed(
        desk,
        'ssh-agent sh -c "ssh-add -q /etc/key && cd machines &&'
        f' {restore} {STICK}"',
        ("nter passphrase", TYPED),
        ("Anything else takes the copy of the stick: ", "no"),
    )
    if "Does someone else have a PC of yours, or may they" not in said:
        message = f"it does not ask who had one: {said}"
        raise AssertionError(message)
    if "left on a server." not in said or "may have a newer" in said:
        message = f"the newest folder is not of a server: {said}"
        raise AssertionError(message)
    expect("it holds", desk.runs(f"cat machines/{CHOICES}"), data(CLEAR[1]))


def leave_files_and_nothing_else(desk: Pc, address: str) -> None:
    account = f"monad-folder@{address}"
    ssh = f"ssh -n {TRUSTING} -i /etc/key"
    for words in (f"{account} id", f"-W 127.0.0.1:22 {account}"):
        code, said = desk.machine.execute(
            f"runuser --login {desk.person} --command '{ssh} {words}' 2>&1"
        )
        if code == 0 or "uid=" in said or "SSH-2.0" in said:
            message = f"{words} is answered: {said}"
            raise AssertionError(message)
    batch = r"-put /etc/hostname /x\n-mkdir z\n-symlink /etc/passwd w\n"
    batch += r"-chmod 777 .\nls -1 /sealed\n"
    said = desk.runs(
        f"printf %b '{batch}' | sftp -b - {TRUSTING} -i /etc/key {account} 2>&1"
    )
    for refused in ('"/x"', '"/sealed/z"', '"/sealed/w"', "setstat"):
        if not any(
            refused in line and "ermission denied" in line
            for line in said.splitlines()
        ):
            message = f"{refused} is not refused: {said}"
            raise AssertionError(message)


def visit_apart_with_no_login(
    desk: Pc, server: QemuMachine, places: Places
) -> None:
    desk.machine.succeed(
        f"systemd-run --unit=visit --uid={desk.person} {PROGRAMS}/sh -c"
        f" '{PROGRAMS}/sleep infinity | {PROGRAMS}/sftp -b - {TRUSTING}"
        f" -i /etc/key monad-folder@{places['r2d2']}'"
    )
    groups = server.wait_until_succeeds(
        "ps --user monad-folder --format cgroup=", timeout=WAIT
    ).split()
    desk.machine.succeed("systemctl stop visit.service")
    account, owner = (
        server.succeed(f"id --user {name}").strip()
        for name in ("monad-folder", desk.person)
    )
    managers = server.succeed("journalctl --field=UNIT | grep '^user@'")
    greeted = server.succeed(f"cat {places['greeted']}")
    opened = {
        "groups": {group.rpartition("/")[0] for group in groups},
        "greeted": set(greeted.split()),
        "managers": set(managers.split()),
    }
    wanted = {
        "groups": {f"0::/user.slice/user-{account}.slice"},
        "greeted": {desk.person},
        "managers": {f"user@{owner}.service"},
    }
    expect("a visit opens", opened, wanted)


def packed(bundle: bytes, word: str) -> bytes:
    content = f'"{word}"'.encode()
    for start, byte in enumerate(bundle):
        if byte != DEFLATED:
            continue
        stream = zlib.decompressobj()
        try:
            opened = stream.decompress(bundle[start:], MEBIBYTE)
        except zlib.error:
            continue
        if opened == content:
            return bundle[start : len(bundle) - len(stream.unused_data)]
    message = f"no plain bundle shows {word}"
    raise AssertionError(message)


def held(file: Path, words: dict[str, bytes]) -> set[str]:
    found = set()
    with file.open("rb") as opened:
        before = b""
        while piece := opened.read(64 * MEBIBYTE):
            whole = before + piece
            found |= {name for name, word in words.items() if word in whole}
            before = piece[-64:]
    return found


def read_nothing(desk: Pc, server: QemuMachine) -> None:
    files = server.succeed(f"ls -1 {CARRIED}").split()
    expect("the files of two devices", len(files), 2)
    for file in files:
        begins = server.succeed(f"head --bytes={len(SEALED)} {CARRIED}/{file}")
        expect(f"{file} begins", begins, SEALED)
    plain = base64.b64decode(
        desk.machine.succeed(
            f"{HISTORY} bundle create --quiet - {GIVEN} | base64 --wrap=0"
        )
    )
    words = {CONTROL: CONTROL.encode()}
    for word in CLEAR:
        words[word] = word.encode()
        words[f"{word}, as Git packs it"] = packed(plain, word)
    server.succeed(f"echo {CONTROL} >/persist/control", "sync")

    memory = server.state_dir / "memory"
    server.send_monitor_command(f"dump-guest-memory {memory}")
    expect("in the memory", held(memory, words), {CONTROL})
    memory.unlink()
    expect("on the disk", held(server.state_dir / DISK, words), {CONTROL})


def main(
    first: QemuMachine,
    second: QemuMachine,
    server: QemuMachine,
    person: str,
    places: Places,
) -> None:
    desk, lap = Pc(first, person), Pc(second, person)
    give_the_server_its_key(server, person)
    desk.begins()
    desk.looks(f"{HISTORY} rev-parse --verify {GIVEN}")
    let_in(server, desk)
    bring_its_files(desk, server, places["r2d2"])
    lap.begins(
        desk=desk.reads("devices/desk.json"),
        r2d2=desk.reads("devices/r2d2.json"),
    )
    copy_on_a_stick(desk)
    desk.lets_in("lap", lap.reads("devices/lap.json"))
    refuse_who_is_not_in_yet(lap)
    lap.machine.shutdown()
    change(desk, CLEAR[0])
    desk.machine.shutdown()

    let_in(server, lap)
    lap.starts()
    lap.holds(CLEAR[0])
    change(lap, CLEAR[1])
    lap.machine.shutdown()

    desk.starts()
    desk.holds(CLEAR[1])
    desk.looks(
        f"! grep '\"kind\"' {STATE}/notices.json"
        " | grep --invert-match '\"came\"' >&2"
    )
    said = [line.partition("If you")[0] for line in desk.says()]
    expect("desk says", said, CAME)
    leave_files_and_nothing_else(desk, places["r2d2"])
    visit_apart_with_no_login(desk, server, places)
    lose_the_pcs(desk, places["restore"])
    read_nothing(desk, server)
    for machine in (desk.machine, server):
        expect("failed", machine.succeed("systemctl --failed --quiet"), "")
