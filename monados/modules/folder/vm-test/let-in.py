# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import base64
import hashlib
import json
from typing import TYPE_CHECKING, TypedDict

from meet import (
    CAUGHT,
    FOLDER,
    GIVEN,
    LINK,
    SYSTEM,
    WAIT,
    Pc,
    alike,
    begin,
    caught,
    data,
    expect,
)

if TYPE_CHECKING:
    from meet import Wire
    from test_driver.machine import QemuMachine

LAP = "devices/lap.json"
LETS_IN = "monad-folder let-in 2>&1"
CAME = "lap came into your folder, let in by desk. "
IN = "This machine is in, and waits for the first visit of desk: "
OUT = "This machine is not in your folder yet. On desk, "
TWO = "more than one machine answers as the new one"


class Door(TypedDict):
    heard: str
    interface: str
    open: str
    port: int
    table: str


def keys_of(desk: Pc) -> tuple[str, str]:
    meets = json.loads(desk.runs(f"cat {FOLDER}/devices/desk.json"))["meets"]
    guest = hashlib.sha256(f"monad-folder guest of {meets}".encode()).digest()
    return meets, base64.b64encode(guest).decode()


def install(desk: Pc, lap: Pc, stranger: QemuMachine) -> None:
    for machine in (desk.machine, lap.machine, stranger):
        machine.start()
    begin(desk)
    desk.looks()
    begin(lap, desk=desk.runs(f"cat {FOLDER}/devices/desk.json"))
    lap.looks()
    lap.machine.wait_until_succeeds("ip link show monad-folder", timeout=WAIT)
    lap.machine.block()
    stranger.wait_for_unit("multi-user.target")
    stranger.succeed(
        f"tcpdump -i {LINK} -U -w {CAUGHT} >/dev/null 2>&1 &", "sleep 1"
    )


def pose(stranger: QemuMachine, desk: Pc, wire: Wire) -> None:
    meets, guest = keys_of(desk)
    stranger.succeed(
        f"umask 077 && echo {guest} >guest",
        "ip link add name guess type wireguard",
        f"wg set guess listen-port {wire['port']} private-key guest"
        f" peer {meets} allowed-ips {wire['network']}",
        "ip link set dev guess up",
    )


def ask(stranger: QemuMachine, pc: Pc, port: int, peer: str) -> None:
    mac = stranger.succeed(f"cat /sys/class/net/{LINK}/address").strip()
    told = f"ether dst {mac} and udp"
    before = len(caught(stranger, told))
    stranger.succeed(
        f"wg set guess peer {peer} persistent-keepalive 1"
        f" endpoint '[{pc.address()}%{LINK}]:{port}'",
        "sleep 7",
    )
    if not caught(stranger, f"ether src {mac} and udp dst port {port}"):
        message = f"the stranger asked {pc.name} nothing on port {port}"
        raise AssertionError(message)
    expect(f"{pc.name} to a stranger", len(caught(stranger, told)), before)


def answer_no_guest(
    desk: Pc, stranger: QemuMachine, wire: Wire, door: Door
) -> None:
    meets, _ = keys_of(desk)
    pose(stranger, desk, wire)
    for port in (wire["port"], door["port"]):
        ask(stranger, desk, port, meets)
    stranger.succeed("ip link delete dev guess")


def answer_nobody_who_is_out(
    desk: Pc, lap: Pc, stranger: QemuMachine, wire: Wire
) -> None:
    _, guest = keys_of(desk)
    public = stranger.succeed(f"echo {guest} | wg pubkey").strip()
    stranger.succeed(
        "umask 077 && wg genkey >own",
        "ip link add name guess type wireguard",
        f"wg set guess listen-port {wire['port']} private-key own"
        f" peer {public} allowed-ips {wire['network']}",
        "ip link set dev guess up",
    )
    lap.machine.unblock()
    ask(stranger, lap, wire["port"], public)
    lap.machine.block()
    stranger.succeed("ip link delete dev guess")


def find_nobody(desk: Pc) -> None:
    said = desk.machine.fail(f"echo yes | {LETS_IN}")
    if "no new machine answers" not in said or "cable" not in said:
        message = f"with nobody there desk says {said}"
        raise AssertionError(message)


def refuse(desk: Pc, lap: Pc, stranger: QemuMachine, wire: Wire) -> None:
    given = desk.git(f"rev-parse {GIVEN}")
    lap.machine.unblock()
    said = desk.machine.fail(f"echo no | {LETS_IN}")
    if "lap wants to come in, used by alice." not in said:
        message = f"desk says {said}"
        raise AssertionError(message)
    pose(stranger, desk, wire)
    said = desk.machine.fail(f"echo yes | {LETS_IN}")
    if TWO not in said:
        message = f"with two that answer desk says {said}"
        raise AssertionError(message)
    stranger.succeed("ip link delete dev guess")
    expect("the last change", desk.git(f"rev-parse {GIVEN}"), given)
    desk.machine.fail(f"ls {FOLDER}/{LAP}")


def terminal(pc: Pc, begins: str) -> str:
    read = pc.runs("bash -i -c exit 2>&1").splitlines()
    said = [line for line in read if line.startswith(begins)]
    if len(said) != 1:
        message = f"a terminal of {pc.name} says {read}, not {begins!r} once"
        raise AssertionError(message)
    return said[0]


def shut(desk: Pc, door: Door) -> None:
    desk.machine.fail(f"ss --listening --udp --numeric | grep {door['port']}")
    desk.machine.fail(f"ip link show {door['interface']}")
    desk.machine.fail(
        f"nft list set {door['table']} {door['open']} | grep elements"
    )


def let_the_new_one_in(desk: Pc, lap: Pc, door: Door) -> None:
    lap.looks()
    waits = terminal(lap, OUT)
    identity = waits.rsplit(" ", 1)[1]
    said = desk.machine.succeed(f"echo yes | {LETS_IN}")
    if f"\n  {identity}\n" not in said or "nh os switch" not in said:
        message = f"lap says {waits}, and desk {said}"
        raise AssertionError(message)
    expect(
        "desk holds",
        desk.git(f"show {GIVEN}:{LAP}"),
        lap.runs(f"cat {FOLDER}/{LAP}"),
    )
    shut(desk, door)
    lap.machine.wait_until_succeeds("ls /run/monad-folder/let-in", timeout=30)
    lap.looks()
    terminal(lap, IN)
    desk.looks()
    terminal(desk, CAME)


def become_alike(desk: Pc, lap: Pc) -> None:
    among = desk.machine.succeed(
        "readlink --canonicalize /run/current-system/specialisation/among"
    ).strip()
    desk.machine.succeed(
        "umask 077 && mkdir --parents /persist/passwords"
        f" && echo '$y$trial' >/persist/passwords/{desk.person}",
        f"{among}/bin/switch-to-configuration test",
        f"nix-env --profile {SYSTEM} --set {among}",
    )
    desk.writes("hosts/desk/host.nix", data(among))
    desk.looks()
    alike(desk, lap, "hosts/desk/host.nix", among)
    installed = lap.runs(f"cat {FOLDER}/hosts/lap/host.nix")
    alike(desk, lap, "hosts/lap/host.nix", installed)


def die_at_the_door(desk: Pc, lap: Pc, door: Door) -> None:
    lap.machine.block()
    desk.machine.succeed("monad-folder let-in >/dev/null 2>&1 &")
    listens = f"ss --listening --udp --numeric | grep {door['port']}"
    desk.machine.wait_until_succeeds(listens, timeout=30)
    desk.machine.succeed(
        "pkill --signal KILL --full '[m]onad-folder.json let-in'"
    )
    desk.machine.wait_until_fails(listens, timeout=10)
    desk.machine.wait_until_fails(
        f"nft list set {door['table']} {door['open']} | grep elements",
        timeout=70,
    )
    lap.machine.unblock()


def main(
    machines: tuple[QemuMachine, QemuMachine, QemuMachine],
    person: str,
    wire: Wire,
    door: Door,
) -> None:
    first, second, stranger = machines
    desk, lap = Pc(first, person), Pc(second, person)
    install(desk, lap, stranger)
    answer_no_guest(desk, stranger, wire, door)
    answer_nobody_who_is_out(desk, lap, stranger, wire)
    find_nobody(desk)
    refuse(desk, lap, stranger, wire)
    let_the_new_one_in(desk, lap, door)
    become_alike(desk, lap)
    die_at_the_door(desk, lap, door)
    answer_no_guest(desk, stranger, wire, door)
    for pc in (desk, lap):
        expect("failed", pc.machine.succeed("systemctl --failed --quiet"), "")
