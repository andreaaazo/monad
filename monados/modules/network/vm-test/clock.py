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
STEPPED = dt.timedelta(minutes=3)
ASKED = dt.timedelta(seconds=10)
RIGHT_SECONDS = 5
HOUR = 3600
STARTING = 3
SLEWN = dt.timedelta(seconds=36)
FORGED = 3
BELIEVED = dt.timedelta(minutes=1)
FASTEST_PPM = 500
TAUGHT_PPM = 10000
STEPS = (
    "journalctl --boot --unit=chronyd.service --output=cat"
    " | grep --count 'was stepped by' || true"
)
HELD_MIB = 16
NAME = "timeout 20 resolvectl query --legend=no any.example"
STATES = "chronyc -c -N selectdata"
ASKS = "chronyc burst 8/8"
UPDATED = "chronyc -c tracking | cut --delimiter=, --fields=4"
REFUSED = "chronyc ntpdata | grep --extended-regexp '^NTP tests +: 111 111 0'"
TOO_FAST = (
    "journalctl --boot --unit=chronyd.service --output=cat"
    " | grep --count 'ppm exceeds allowed maximum' || true"
)
PACE = "chronyc -c tracking | cut --delimiter=, --fields=8"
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


def behind(machine: QemuMachine, internet: QemuMachine) -> float:
    right, found = (
        float(each.succeed("date +%s.%N")) for each in (internet, machine)
    )
    return right - found


def outlives_its_start(machine: QemuMachine) -> None:
    updates: set[str] = set()
    ends = time.monotonic() + STEPPED.total_seconds()
    while len(updates) <= STARTING + 1:
        if time.monotonic() > ends:
            message = f"{machine.name} corrected its clock {len(updates)} times"
            raise AssertionError(message)
        machine.succeed(ASKS)
        updates.add(machine.succeed(UPDATED).strip())
        time.sleep(1)


def moves_by_no_one_alone(
    machines: list[QemuMachine], internet: QemuMachine, others: list[str]
) -> None:
    place(internet, "delete", others)
    internet.succeed("date --set '+1 hour'")
    for _ in range(ALONE // ASKED):
        for machine in machines:
            machine.succeed(ASKS)
        time.sleep(ASKED.total_seconds())
    for machine in machines:
        if abs(lost := behind(machine, internet) - HOUR) > RIGHT_SECONDS:
            message = f"one server alone moved {machine.name} by {-lost:.1f} s"
            raise AssertionError(message)
    place(internet, "add", others)


def catches_up(
    machine: QemuMachine, internet: QemuMachine, within: float = RIGHT_SECONDS
) -> None:
    ends = time.monotonic() + STEPPED.total_seconds()
    while (left := abs(behind(machine, internet))) > within:
        if time.monotonic() > ends:
            message = f"{machine.name} is still {left:.1f} s off while it runs"
            raise AssertionError(message)
        machine.succeed(ASKS)
        time.sleep(ASKED.total_seconds())


def slews(machine: QemuMachine, internet: QemuMachine) -> None:
    machine.wait_until_succeeds(
        f"{ASKS}; sleep 10; {CONFIRMED} | grep --line-regexp no",
        timeout=STEPPED,
    )
    before = behind(machine, internet)
    time.sleep(SLEWN.total_seconds())
    after = behind(machine, internet)
    won = SLEWN.total_seconds() / 12
    if after < HOUR / 2 or abs(before - after - won) > won / 2:
        message = f"{machine.name} went from {before:.1f} to {after:.1f} s off"
        raise AssertionError(message)


def slews_what_a_delay_forges(
    machine: QemuMachine, internet: QemuMachine
) -> None:
    before = int(machine.succeed(STEPS))
    internet.succeed(f"date --set '+{FORGED} seconds'")
    catches_up(machine, internet, within=1)
    if (after := int(machine.succeed(STEPS))) != before:
        message = f"{machine.name} stepped {after - before} times by {FORGED} s"
        raise AssertionError(message)


def believes_no_late_answer(
    machine: QemuMachine, internet: QemuMachine
) -> None:
    machine.wait_until_fails(f"{ASKS}; sleep 5; {REFUSED}", timeout=BELIEVED)
    internet.succeed("tc qdisc add dev eth1 root netem delay 1200ms")
    machine.wait_until_succeeds(f"{ASKS}; sleep 5; {REFUSED}", timeout=BELIEVED)
    internet.succeed("tc qdisc delete dev eth1 root")


def learns_no_false_pace(machine: QemuMachine, internet: QemuMachine) -> None:
    before = int(machine.succeed(TOO_FAST))
    internet.succeed(f"chronyc dfreq {TAUGHT_PPM}")
    machine.wait_until_succeeds(
        f"{ASKS}; sleep 5; test $({TOO_FAST}) -gt {before}", timeout=BELIEVED
    )
    if abs(pace := float(machine.succeed(PACE))) > FASTEST_PPM:
        message = f"{machine.name} runs its clock {pace:.0f} ppm faster"
        raise AssertionError(message)
    internet.succeed(f"chronyc dfreq -{TAUGHT_PPM}")


def loses_an_hour(
    server: QemuMachine,
    cloud: QemuMachine,
    internet: QemuMachine,
    others: list[str],
) -> None:
    for machine in (server, cloud):
        outlives_its_start(machine)
    slews_what_a_delay_forges(cloud, internet)
    moves_by_no_one_alone([server, cloud], internet, others)
    catches_up(cloud, internet)
    slews(server, internet)
    cloud.succeed("date --set '-1 hour'")
    catches_up(cloud, internet)
    believes_no_late_answer(cloud, internet)
    learns_no_false_pace(cloud, internet)


def main(
    server: QemuMachine,
    cloud: QemuMachine,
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
    cloud.start()
    mends(server, internet, RETRIED)
    holds_little(server)
    mends(cloud, internet, RETRIED)

    loses_an_hour(server, cloud, internet, away)
    cloud.crash()

    place(internet, "delete", second)
    loses_the_time(server, "2001-01-01")
    mends(server, internet, MENDED)

    place(internet, "add", [*second, *mute])
    server.succeed("ip -4 address flush dev eth1")
    loses_the_time(server, "2105-01-01")
    mends(server, internet, MENDED)
