# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import shlex
from typing import TYPE_CHECKING, TypedDict

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

CAUGHT = "/root/caught.pcap"
AWAITS = (
    "The folder waits for the first visit of desk, and gives nothing before. "
    "If one is gone for good, type: sudo monad-folder put-out <name>"
)
CALLED = "/run/monad-folder-call/called.json"
CHOICES = "hosts/other/host.nix"
CHOOSE = "monad-folder choose"
FOLDER = "/persist/monad"
GIVEN = "refs/monad/folder"
LINK = "eth1"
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
NEVER = (
    "This machine has never heard lap. Turn it on, on the same network, and "
    "type here: sudo monad-folder let-in"
)
SYSTEM = "/nix/var/nix/profiles/system"
VISITS = "/var/lib/monad-folder"
WAIT = 150


def data(system: str) -> str:
    return f'{{ system = "{system}"; }}'


class Wire(TypedDict):
    interface: str
    network: str
    port: int


class Pc:
    def __init__(self, machine: QemuMachine, person: str) -> None:
        self.machine = machine
        self.name = machine.name
        self.person = person

    def address(self) -> str:
        shown = f"ip -6 -oneline address show dev {LINK} scope link -tentative"
        self.machine.wait_until_succeeds(f"{shown} | grep fe80", timeout=60)
        return self.machine.succeed(shown).split()[3].split("/")[0]

    def git(self, words: str) -> str:
        return self.runs(f"git -C {FOLDER} {words}")

    def looks(self) -> None:
        self.machine.succeed(*["systemctl start monad-folder.service"] * 2)

    def runs(self, command: str) -> str:
        return self.machine.succeed(
            f"runuser --login {self.person} --command {shlex.quote(command)}"
        ).strip()

    def says(self) -> list[str]:
        said = json.loads(self.machine.succeed(f"cat {VISITS}/notices.json"))
        return [notice["text"] for notice in said or []]

    def writes(self, place: str, content: str) -> None:
        self.runs(
            f"mkdir --parents $(dirname {FOLDER}/{place}) && "
            f"printf %s {shlex.quote(content)} >{FOLDER}/{place}"
        )


def alike(one: Pc, other: Pc, place: str, content: str) -> None:
    for pc in (one, other):
        pc.machine.wait_until_succeeds(
            f"grep --fixed-strings {shlex.quote(content)} {FOLDER}/{place}",
            timeout=WAIT,
        )
    reads = f"git -C {FOLDER} rev-parse --quiet --verify {GIVEN} || true"
    for _ in range(WAIT):
        given = {pc.runs(reads) for pc in (one, other)}
        if len(given) == 1 and "" not in given:
            break
        one.machine.sleep(1)
    else:
        message = f"with {place} on both, their histories stay {given}"
        raise AssertionError(message)
    for pc in (one, other):
        expect(f"left on {pc.name}", pc.git("status --porcelain"), "")


def begin(pc: Pc, **files: str) -> None:
    pc.machine.wait_for_unit("multi-user.target")
    pc.machine.succeed(
        f"nix-env --profile {SYSTEM} --set $(readlink /run/current-system)"
    )
    system = pc.machine.succeed("readlink /run/current-system").strip()
    for name, content in files.items():
        pc.writes(f"devices/{name}.json", content)
    pc.writes("flake.nix", MAKES)
    pc.writes(".gitignore", "*\n")
    pc.writes(f"people/{pc.person}/person.nix", "{ }")
    pc.writes(f"hosts/{pc.name}/host.nix", data(system))
    pc.looks()


def let_in(pc: Pc, other: Pc) -> None:
    place = f"devices/{other.name}.json"
    pc.writes(place, other.runs(f"cat {FOLDER}/{place}"))
    pc.git(f"add --force {place}")
    pc.git(
        f"-c user.name={pc.person} -c user.email={pc.person}@example.org"
        " commit --quiet --message 'a device of mine'"
    )
    other.runs("touch /run/monad-folder/let-in")


def caught(stranger: QemuMachine, what: str) -> list[str]:
    stranger.succeed("pkill -USR2 tcpdump", "sleep 0.5")
    return stranger.succeed(f"tcpdump -n -r {CAUGHT} {what!r}").splitlines()


def expect(what: str, found: object, wanted: object) -> None:
    if found != wanted:
        message = f"{what}: {found}, not {wanted}"
        raise AssertionError(message)


def introduce(desk: Pc, lap: Pc, stranger: QemuMachine) -> None:
    for machine in (desk.machine, lap.machine, stranger):
        machine.start()
    stranger.wait_for_unit("multi-user.target")
    stranger.succeed(
        f"tcpdump -i {LINK} -U -w {CAUGHT} >/dev/null 2>&1 &", "sleep 1"
    )
    begin(desk)
    desk.writes(CHOICES, data("one"))
    desk.looks()
    begin(lap, desk=desk.runs(f"cat {FOLDER}/devices/desk.json"))
    expect("lap says", lap.says()[:1], [AWAITS])
    for pc in (desk, lap):
        stranger.succeed(f"echo hello >/dev/udp/{pc.address()}%{LINK}/51820")
    lap.machine.block()
    let_in(desk, lap)


def call_where_nobody_answers(desk: Pc, stranger: QemuMachine) -> None:
    call = f"ip6 src {desk.address()} and udp port 51820"
    desk.looks()
    desk.machine.wait_until_succeeds(
        f"grep 'never heard' {VISITS}/notices.json", timeout=WAIT
    )
    expect("desk says", desk.says()[1:], [NEVER])
    desk.writes(CHOICES, data("two"))
    desk.looks()
    desk.machine.wait_until_succeeds(
        f"grep $(git --git-dir={VISITS}/history rev-parse {GIVEN})"
        f" {VISITS}/visits.json",
        timeout=WAIT,
    )
    expect("the packets", len(caught(stranger, call)), 5)
    desk.runs(f"cat {CALLED}")


def come(desk: Pc, lap: Pc) -> None:
    lap.machine.unblock()
    alike(desk, lap, CHOICES, data("two"))
    desk.machine.wait_until_fails(
        f"grep 'never heard' {VISITS}/notices.json", timeout=WAIT
    )


def fall_silent(desk: Pc, lap: Pc) -> None:
    def visits() -> list[int]:
        counted = "journalctl --unit monad-folder-visit --grep Finished"
        return [
            int(pc.machine.succeed(f"{counted} | wc --lines"))
            for pc in (desk, lap)
        ]

    desk.machine.sleep(190)
    before = visits()
    desk.machine.sleep(70)
    expect("the visits with nothing new", visits(), before)


def change_the_address(desk: Pc, lap: Pc) -> None:
    desk.writes(CHOICES, data("changed"))
    desk.looks()
    alike(desk, lap, CHOICES, data("changed"))
    before = lap.address()
    lap.machine.succeed(
        f"ip link set dev {LINK} down",
        f"ip link set dev {LINK} address 02:00:00:00:00:99",
        f"ip link set dev {LINK} up",
    )
    after = lap.address()
    if before == after:
        message = f"lap is still at {after}"
        raise AssertionError(message)
    lap.writes(CHOICES, data("three"))
    lap.looks()
    alike(desk, lap, CHOICES, data("three"))
    seen = desk.machine.succeed("wg show monad-folder endpoints")
    if after not in seen:
        message = f"desk sees lap at {seen}"
        raise AssertionError(message)


def choose_on_one(desk: Pc, lap: Pc) -> None:
    asks = f"grep '{CHOOSE}' {VISITS}/notices.txt"
    lap.machine.block()
    for pc in (desk, lap):
        pc.writes(CHOICES, data(pc.name))
        pc.looks()
    lap.machine.unblock()
    for pc in (desk, lap):
        pc.machine.wait_until_succeeds(asks, timeout=WAIT)
        holds = pc.runs(f"cat {FOLDER}/{CHOICES}")
        expect("each keeps its own", holds, data(pc.name))
    shown = lap.runs(f"echo 2 | {CHOOSE}")
    for part in (
        f"-{data('lap')}",
        f"+{data('desk')}",
        "  1) lap, on ",
        "  2) desk, on ",
        "Done. ",
    ):
        expect(f"{part} in {shown}", part in shown, wanted=True)
    alike(desk, lap, CHOICES, data("desk"))
    for pc in (desk, lap):
        pc.machine.wait_until_fails(asks, timeout=WAIT)
        expect("asked again", pc.runs(CHOOSE), "There is nothing to choose.")
    gone = shown.rsplit("folder: ", 1)[1]
    expect("what gave way", lap.runs(f"cd {FOLDER} && {gone}"), data("lap"))


def give_the_folder_alone(desk: Pc, lap: Pc, wire: Wire) -> None:
    signs = json.loads(lap.runs(f"cat {FOLDER}/devices/lap.json"))["signs"]
    address = desk.machine.succeed(
        f"ip -6 -oneline address show dev {wire['interface']}"
    ).split()[3]
    lap.runs(f"umask 077 && echo {signs} >own.pub")
    key = "monad-folder-key.service"
    said = lap.machine.succeed(
        f"systemd-run --collect --pipe --quiet --wait --uid={lap.person}"
        f" --property=Requires={key} --property=After={key}"
        " /run/current-system/sw/bin/ssh -n -F none -o BatchMode=yes"
        " -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null"
        f" -o IdentityFile=/home/{lap.person}/own.pub"
        " -o IdentityAgent=/run/monad-folder-key/agent"
        f" -p {wire['port']} {address.split('/')[0]} id 2>&1 || true"
    )
    if "it gives the folder alone" not in said or "uid=" in said:
        message = f"a device that asks for more reads {said}"
        raise AssertionError(message)


def answer_no_stranger(
    desk: Pc, lap: Pc, stranger: QemuMachine, wire: Wire
) -> None:
    meets = json.loads(desk.runs(f"cat {FOLDER}/devices/desk.json"))["meets"]
    port = wire["port"]
    mac = stranger.succeed(f"cat /sys/class/net/{LINK}/address").strip()
    stranger.succeed(
        "umask 077 && wg genkey >key",
        "ip link add name guess type wireguard",
        f"wg set guess listen-port {port} private-key key peer {meets}"
        f" allowed-ips {wire['network']} persistent-keepalive 1"
        f" endpoint '[{desk.address()}%{LINK}]:{port}'",
        "ip link set dev guess up",
        "sleep 2",
        "ip link delete dev guess",
    )
    looked = f"ip6 src {desk.address()} and ip6 dst ff02::1 and udp port {port}"
    stranger.succeed(f"tcpdump -r {CAUGHT} -w /root/old.pcap -c 1 '{looked}'")
    for pc in (desk, lap):
        stranger.succeed(
            f"tail --bytes=148 /root/old.pcap"
            f" >/dev/udp/{pc.address()}%{LINK}/{port}"
        )
        for door in (22, port):
            stranger.fail(
                f"timeout 2 bash -c '</dev/tcp/{pc.address()}%{LINK}/{door}'"
            )
    asked = caught(stranger, f"ether src {mac} and udp dst port {port}")
    if len(asked) < len(("a guess", "a packet to each PC", "again")):
        message = f"the stranger asked only {asked}"
        raise AssertionError(message)
    neighbours = "(icmp6 and (ip6[40] == 135 or ip6[40] == 136))"
    expect(
        "to the stranger",
        caught(stranger, f"ether dst {mac} and not arp and not {neighbours}"),
        [],
    )


def cut_the_cable(desk: Pc, lap: Pc) -> None:
    pack = f"{VISITS}/history/objects/pack/tmp_pack_"
    before = desk.git("rev-parse refs/devices/lap")
    lap.machine.succeed(
        f"tc qdisc add dev {LINK} root tbf rate 20mbit burst 64k latency 100ms"
    )
    lap.runs(f"head --bytes=40000000 /dev/urandom >{FOLDER}/noise")
    lap.looks()
    desk.machine.wait_until_succeeds(f"ls {pack}*", timeout=WAIT)
    desk.machine.block()
    desk.machine.wait_until_fails(
        "systemctl is-active monad-folder-visit.service | grep activating",
        timeout=60,
    )
    expect("after the cut", desk.git("rev-parse refs/devices/lap"), before)
    desk.git("fsck --strict")
    desk.machine.unblock()
    desk.machine.wait_until_succeeds(f"ls {FOLDER}/noise", timeout=WAIT)
    noise = {pc.runs(f"sha256sum <{FOLDER}/noise") for pc in (desk, lap)}
    expect("the kinds of noise", len(noise), 1)
    desk.machine.fail(f"ls {pack}*")


def ask_no_name(desk: Pc, stranger: QemuMachine) -> None:
    mac = stranger.succeed(f"cat /sys/class/net/{LINK}/address").strip()
    known = "icmp6 or ip6[6] == 0 or igmp or arp or udp port 51820"
    expect(
        "on the link",
        caught(stranger, f"not ether src {mac} and not ({known})"),
        [],
    )
    desk.machine.fail("timeout 5 resolvectl query example.org")
    if not caught(stranger, "ip dst host 9.9.9.9"):
        message = "the stranger would not see a name that is asked"
        raise AssertionError(message)


def main(
    first: QemuMachine,
    second: QemuMachine,
    stranger: QemuMachine,
    person: str,
    wire: Wire,
) -> None:
    desk, lap = Pc(first, person), Pc(second, person)
    introduce(desk, lap, stranger)
    call_where_nobody_answers(desk, stranger)
    come(desk, lap)
    fall_silent(desk, lap)
    change_the_address(desk, lap)
    choose_on_one(desk, lap)
    give_the_folder_alone(desk, lap, wire)
    cut_the_cable(desk, lap)
    answer_no_stranger(desk, lap, stranger, wire)
    ask_no_name(desk, stranger)
    for pc in (desk, lap):
        expect("failed", pc.machine.succeed("systemctl --failed --quiet"), "")
