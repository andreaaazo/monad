# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import json
from typing import TYPE_CHECKING, TypedDict

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

WAIT = dt.timedelta(seconds=60)
PING = "ping -c 1 -W 2"
SITE = "2001:db8:f::1"
PC = "/run/booted-system/specialisation/pc/bin/switch-to-configuration test"
KERNEL = "/proc/sys/net/ipv6/conf"


class Card(TypedDict):
    model: str
    network: int
    mac: str
    told: str


def plug(server: QemuMachine, cards: dict[str, Card], *plugged: str) -> None:
    for name in sorted(cards, key=lambda name: name in plugged):
        command = f"set_link {name} {'on' if name in plugged else 'off'}"
        answer = server.send_monitor_command(command)
        if "Error" in answer:
            message = f"QEMU refuses {command}: {answer}"
            raise AssertionError(message)


def named(card: Card) -> str:
    return f"$(grep -l {card['mac']} /sys/class/net/*/address | cut -d/ -f5)"


def address_of(server: QemuMachine, card: Card) -> str:
    shown = f"ip -4 -oneline address show dev {named(card)} scope global"
    server.wait_until_succeeds(f"{shown} | grep -q inet", timeout=WAIT)
    return server.succeed(shown).split()[3].split("/")[0]


def expect_only_the_near(
    server: QemuMachine,
    other: QemuMachine,
    far: str,
    cards: dict[str, Card],
    *plugged: str,
) -> None:
    addresses = [address_of(server, cards[name]) for name in plugged]
    server.wait_until_succeeds(
        f"test $(ip -4 -oneline address show scope global | wc --lines)"
        f" -eq {len(plugged)}",
        timeout=WAIT,
    )
    server.wait_until_succeeds(f"{PING} {far}", timeout=WAIT)
    for name, address in zip(plugged, addresses, strict=True):
        wire = f"eth{cards[name]['network']}"
        other.wait_until_succeeds(f"{PING} -I {wire} {address}", timeout=WAIT)
        other.fail(f"{PING} -I {far} {address}")


def expect(name: str, found: object, expected: object) -> None:
    if found != expected:
        message = f"{name} is {found!r}, not {expected!r}"
        raise AssertionError(message)


def come_after_the_start(server: QemuMachine, card: Card) -> None:
    server.succeed(
        f"device=$(readlink --canonicalize /sys/class/net/{named(card)}/device)"
        " && driver=$(readlink --canonicalize $device/driver)"
        " && basename $device >$driver/unbind"
        " && basename $device >$driver/bind"
    )


def expect_a_site_to_see(
    server: QemuMachine, card: Card, *, temporary: bool
) -> None:
    held = f"ip -6 -json address show dev {named(card)} scope global"
    last = "temporary" if temporary else "mngtmpaddr"
    server.wait_until_succeeds(
        f"{held} | grep {last} && ! {held} | grep tentative", timeout=WAIT
    )
    (link,) = json.loads(server.succeed(held))
    found = {it["local"]: "temporary" in it for it in link["addr_info"] if it}
    kinds = [False, True] if temporary else [False]
    expect("the temporary addresses", sorted(found.values()), kinds)
    told = [address for address in found if card["told"] in address]
    expect("the addresses that hold the MAC", told, [])
    way = f"ip -6 -json route get {SITE} oif {named(card)}"
    (route,) = json.loads(server.succeed(way))
    expect("the address of a site", found[route["prefsrc"]], temporary)


def expect_the_wifi_to_hide(server: QemuMachine) -> None:
    server.succeed(
        f"echo 0 >{KERNEL}/default/use_tempaddr",
        "modprobe mac80211_hwsim radios=2",
    )
    server.wait_until_succeeds(
        f"test $(grep --line-regexp 2 {KERNEL}/wlan*/use_tempaddr | wc --lines)"
        " -eq 2",
        timeout=WAIT,
    )
    shown = server.succeed("basename --multiple /sys/class/net/wlan*")
    near, station = shown.split()
    server.succeed(
        f"iwctl device {near} set-property Mode ap",
        f"iwctl ap {near} start cafe correct-horse",
    )
    server.wait_until_succeeds(
        f"iwctl station {station} scan; sleep 2; iwctl --passphrase"
        f" correct-horse station {station} connect cafe",
        timeout=WAIT,
    )
    held = f"ip -6 -oneline address show dev {station} scope link"
    server.wait_until_succeeds(f"{held} | grep fe80", timeout=WAIT)
    server.fail(f"{held} | grep --invert-match stable-privacy")


def main(
    server: QemuMachine, other: QemuMachine, far: str, cards: dict[str, Card]
) -> None:
    other.start()
    other.wait_for_unit("multi-user.target", timeout=WAIT)
    server.start()
    plug(server, cards, "second")
    server.wait_for_unit("multi-user.target", timeout=WAIT)
    server.succeed("timeout 30 systemctl start network-online.target")
    expect_only_the_near(server, other, far, cards, "second")

    for plugged in (["first"], ["first", "third"], ["third"]):
        plug(server, cards, *plugged)
        expect_only_the_near(server, other, far, cards, *plugged)

    come_after_the_start(server, cards["third"])
    expect_a_site_to_see(server, cards["third"], temporary=False)
    plug(server, cards, "first")
    server.succeed(PC)
    expect_a_site_to_see(server, cards["first"], temporary=True)
    expect_the_wifi_to_hide(server)
