# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
from typing import TYPE_CHECKING, TypedDict

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

WAIT = dt.timedelta(seconds=60)
PING = "ping -c 1 -W 2"


class Card(TypedDict):
    model: str
    network: int
    mac: str


def plug(server: QemuMachine, cards: dict[str, Card], *plugged: str) -> None:
    for name in sorted(cards, key=lambda name: name in plugged):
        command = f"set_link {name} {'on' if name in plugged else 'off'}"
        answer = server.send_monitor_command(command)
        if "Error" in answer:
            message = f"QEMU refuses {command}: {answer}"
            raise AssertionError(message)


def address_of(server: QemuMachine, card: Card) -> str:
    shown = f"ip -4 -oneline address show dev $(grep -l {card['mac']}"
    shown += " /sys/class/net/*/address | cut -d/ -f5) scope global"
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
