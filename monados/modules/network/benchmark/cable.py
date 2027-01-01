# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import shlex
import time
from dataclasses import dataclass
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Iterable, Sequence

    from test_driver.machine import BaseMachine

PAUSES = 5
PAUSE_SECONDS = 20
NAMES_IN_A_ROW = 10
CLOCKS = 3
RIGHT_SECONDS = 0.1
RIGHT_AGAIN_SECONDS = 120
IMPOSTOR_SECONDS = 60
HOUR = 3600
FAR_UPLOADS = 3
UPLOAD_SECONDS = 8

CLOCK = {"cable-nixos": "systemd-timesyncd", "cable-monados": "chronyd"}

ASK_NAMES = """\
import encodings.idna, socket, sys, time
for name in sys.argv[1:]:
    start = time.monotonic()
    socket.getaddrinfo(name, 443, socket.AF_INET)
    print((time.monotonic() - start) * 1000)
"""


@dataclass(frozen=True, kw_only=True)
class Wired:
    first_names: list[float]
    next_names: list[float]
    clocks: list[float]
    doubts_impostor: bool
    uploads: list[float]


def internet_line(
    internet: BaseMachine, *, milliseconds: int, rate: str
) -> None:
    internet.execute(
        "tc qdisc del dev eth1 root; tc qdisc del dev eth1 ingress; "
        "ip link del ifb0"
    )
    delay = f"netem delay {milliseconds // 2}ms rate {rate} limit 20000"
    internet.succeed(
        "ip link add ifb0 type ifb",
        "ip link set ifb0 up",
        "tc qdisc add dev eth1 handle ffff: ingress",
        "tc filter add dev eth1 parent ffff: protocol all u32 match u32 0 0 "
        "action mirred egress redirect dev ifb0",
        f"tc qdisc add dev eth1 root {delay}",
        f"tc qdisc add dev ifb0 root {delay}",
    )


def far_upload(machine: BaseMachine) -> float:
    result = machine.succeed(
        f"iperf3 --client 10.9.0.1 --json --omit 2 --time {UPLOAD_SECONDS}"
    )
    received = json.loads(result)["end"]["sum_received"]
    return received["bits_per_second"] / 1e6


def name_times(machine: BaseMachine, names: Iterable[str]) -> list[float]:
    command = f"python3 -c {shlex.quote(ASK_NAMES)} {' '.join(names)}"
    return [float(wait) for wait in machine.succeed(command).split()]


def seconds_ahead(machine: BaseMachine, internet: BaseMachine) -> float:
    before = time.monotonic()
    reference = float(internet.succeed("date +%s.%N"))
    found = float(machine.succeed("date +%s.%N"))
    return found - reference - (time.monotonic() - before) / 2


def clock_time(machine: BaseMachine, internet: BaseMachine) -> float:
    unit = CLOCK[machine.name]
    machine.succeed(f"systemctl stop {unit}", "date --set '+1 hour'")
    start = time.monotonic()
    machine.succeed(f"systemctl start --no-block {unit}")
    while abs(seconds_ahead(machine, internet)) >= RIGHT_SECONDS:
        if time.monotonic() - start >= RIGHT_AGAIN_SECONDS:
            message = f"{machine.name} never corrected its clock"
            raise AssertionError(message)
        time.sleep(0.2)
    return time.monotonic() - start


def believers(
    internet: BaseMachine, machines: Sequence[BaseMachine]
) -> set[str]:
    internet.succeed("systemctl start impostor", "date --set '+1 day'")
    for machine in machines:
        machine.succeed(f"systemctl restart {CLOCK[machine.name]}")
    time.sleep(IMPOSTOR_SECONDS)
    return {
        machine.name
        for machine in machines
        if abs(seconds_ahead(machine, internet)) < HOUR
    }


def wired_names(machine: BaseMachine) -> tuple[list[float], list[float]]:
    name_times(machine, ["before.example"])
    first_names = []
    for pause in range(PAUSES):
        time.sleep(PAUSE_SECONDS)
        first_names += name_times(machine, [f"pause{pause}.example"])
    return first_names, name_times(
        machine, [f"name{number}.example" for number in range(NAMES_IN_A_ROW)]
    )


def measure_wired(machines: Sequence[BaseMachine]) -> dict[str, Wired]:
    internet, *wired = machines
    for machine in machines:
        machine.start()
    for machine in machines:
        machine.wait_for_unit("multi-user.target")
    internet_line(internet, milliseconds=20, rate="1gbit")
    names = {machine.name: wired_names(machine) for machine in wired}
    clocks = {
        machine.name: [clock_time(machine, internet) for _ in range(CLOCKS)]
        for machine in wired
    }
    internet_line(internet, milliseconds=100, rate="500mbit")
    uploads = {
        machine.name: [far_upload(machine) for _ in range(FAR_UPLOADS)]
        for machine in wired
    }
    believing = believers(internet, wired)
    return {
        name: Wired(
            first_names=first_names,
            next_names=next_names,
            clocks=clocks[name],
            doubts_impostor=name not in believing,
            uploads=uploads[name],
        )
        for name, (first_names, next_names) in names.items()
    }
