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
MENDED = dt.timedelta(minutes=5)
NAMED = dt.timedelta(minutes=1)
RIGHT_SECONDS = 5
NAME = "timeout 20 resolvectl query --legend=no any.example"
STATES = "chronyc -c -N selectdata"
CONFIRMED = "timedatectl show --property=NTPSynchronized --value"


def year(machine: QemuMachine) -> int:
    return int(machine.succeed("date --utc +%Y"))


def believes_nobody_alone(server: QemuMachine, name: str) -> None:
    server.wait_until_succeeds(
        f"{STATES} | grep --extended-regexp '^[W*],{name},Y,'", timeout=HEARD
    )
    time.sleep(ALONE.total_seconds())
    if (found := year(server)) != (lost := 2001):
        message = f"{name} alone moved the clock from {lost} to {found}"
        raise AssertionError(message)
    server.succeed(
        f"{STATES} | grep '^W,{name},Y,'",
        f"{CONFIRMED} | grep --line-regexp no",
    )
    server.fail(NAME)


def mends(server: QemuMachine, internet: QemuMachine) -> None:
    server.wait_until_succeeds(
        f"{CONFIRMED} | grep --line-regexp yes", timeout=MENDED
    )
    found, right = (
        int(machine.succeed("date +%s")) for machine in (server, internet)
    )
    if abs(found - right) > RIGHT_SECONDS:
        message = f"the clock mended to {found}, not to {right}"
        raise AssertionError(message)
    server.wait_until_succeeds(NAME, timeout=NAMED)


def goes_far_ahead(server: QemuMachine) -> None:
    server.succeed(
        "systemctl stop chronyd.service",
        "rm /var/lib/chrony/*.nts",
        "date --utc --set 2105-01-01",
        "systemctl restart systemd-resolved.service",
    )
    server.fail(NAME)
    server.succeed("systemctl start chronyd.service")


def main(
    server: QemuMachine, internet: QemuMachine, clocks: dict[str, list[str]]
) -> None:
    alone, *others = clocks
    away = [f"{address}/32" for name in others for address in clocks[name]]
    internet.start()
    internet.wait_for_unit("multi-user.target", timeout=START)
    internet.succeed(*(f"ip address delete {it} dev eth1" for it in away))
    server.start()
    server.wait_for_unit("chronyd.service", timeout=START)
    believes_nobody_alone(server, alone)

    internet.succeed(*(f"ip address add {it} dev eth1" for it in away))
    mends(server, internet)

    goes_far_ahead(server)
    mends(server, internet)
