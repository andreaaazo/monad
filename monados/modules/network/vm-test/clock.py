# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import time
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from test_driver.machine import QemuMachine

START = dt.timedelta(minutes=2)
HEARD = dt.timedelta(minutes=2)
ALONE = dt.timedelta(minutes=1)
RETRIED = dt.timedelta(minutes=5)
MENDED = dt.timedelta(minutes=2)
NAMED = dt.timedelta(minutes=2)
RIGHT_SECONDS = 5
HELD_MIB = 16
NAME = "timeout 20 resolvectl query --legend=no any.example"
STATES = "chronyc -c -N selectdata"
CONFIRMED = "timedatectl show --property=NTPSynchronized --value"
HELD = (
    "awk '/^Pss_Anon:/ {print int($2 / 1024)}'"
    " /proc/$(systemctl show --property=MainPID --value chronyd.service)"
    "/smaps_rollup"
)


def year(machine: QemuMachine) -> int:
    return int(machine.succeed("date --utc +%Y"))


def is_ipv6(address: str) -> bool:
    return ":" in address


def place(internet: QemuMachine, verb: str, addresses: list[str]) -> None:
    for address in addresses:
        length = 128 if is_ipv6(address) else 32
        internet.succeed(f"ip address {verb} {address}/{length} dev eth1")


def is_heard(server: QemuMachine, name: str) -> None:
    server.wait_until_succeeds(
        f"{STATES} | grep --extended-regexp '^[W*],{name},Y,'", timeout=HEARD
    )


def moves_nothing_alone(server: QemuMachine, name: str) -> None:
    time.sleep(ALONE.total_seconds())
    if (found := year(server)) != (lost := 2001):
        message = f"{name} alone moved the clock from {lost} to {found}"
        raise AssertionError(message)
    server.succeed(
        f"{STATES} | grep '^W,{name},Y,'",
        f"{CONFIRMED} | grep --line-regexp no",
    )
    server.fail(NAME)


def mends(
    server: QemuMachine, internet: QemuMachine, within: dt.timedelta
) -> None:
    server.wait_until_succeeds(
        f"{CONFIRMED} | grep --line-regexp yes", timeout=within
    )
    found, right = (
        int(machine.succeed("date +%s")) for machine in (server, internet)
    )
    if abs(found - right) > RIGHT_SECONDS:
        message = f"the clock mended to {found}, not to {right}"
        raise AssertionError(message)
    server.wait_until_succeeds(NAME, timeout=NAMED)


def holds_little(server: QemuMachine) -> None:
    if (held := int(server.succeed(HELD))) > HELD_MIB:
        message = (
            f"chronyd holds {held} MiB of its own, past {HELD_MIB}: does it"
            " read the authorities from more than one file?"
        )
        raise AssertionError(message)


def loses_the_time(server: QemuMachine, date: str) -> None:
    server.succeed(
        "systemctl stop chronyd.service",
        "rm /var/lib/chrony/*.nts",
        f"date --utc --set {date}",
        "systemctl restart systemd-resolved.service",
    )
    server.fail(NAME)
    server.succeed("systemctl start chronyd.service")


def main(
    server: QemuMachine,
    internet: QemuMachine,
    clocks: dict[str, list[str]],
    resolvers: list[str],
) -> None:
    alone, *others = clocks
    others_at = [it for name in others for it in clocks[name]]
    second = [it for it in clocks[alone] if is_ipv6(it)]
    mute = [it for it in (*resolvers, *others_at) if is_ipv6(it)]
    away = [it for it in others_at if not is_ipv6(it)]
    internet.start()
    internet.wait_for_unit("multi-user.target", timeout=START)
    internet.succeed("ip -6 route add blackhole default")
    place(internet, "delete", [*second, *mute, *away])
    server.start()
    server.wait_for_unit("chronyd.service", timeout=START)
    is_heard(server, alone)
    place(internet, "add", second)
    moves_nothing_alone(server, alone)

    place(internet, "add", away)
    mends(server, internet, RETRIED)
    holds_little(server)

    place(internet, "delete", second)
    loses_the_time(server, "2001-01-01")
    mends(server, internet, MENDED)

    place(internet, "add", [*second, *mute])
    server.succeed("ip -4 address flush dev eth1")
    loses_the_time(server, "2105-01-01")
    mends(server, internet, MENDED)
