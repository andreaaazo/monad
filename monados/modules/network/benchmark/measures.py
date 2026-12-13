# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import json
import time
from dataclasses import dataclass
from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from collections.abc import Iterable, Mapping, Sequence

    from test_driver.driver import Driver
    from test_driver.machine import BaseMachine

PINGS = 100
CONNECTIONS = 20
ABSENCE_SECONDS = 300
ALL_BACK_SECONDS = 1200
ONE_BACK_SECONDS = 600
AWAKE_MILLISECONDS = 10
FAST_BACK_SECONDS = 90

INTRODUCTION = """\
# Wi-Fi benchmark

Written by `task bench:wifi`. Two simulated radios (`mac80211_hwsim`)
in a virtual machine: the waits are those of the kernel and of iwd, the
speed and the range of a real card are not measured. The power saving is on
from the start, as the kernel asks of a real card; whether that card then
sleeps is up to its driver.

"""


@dataclass(frozen=True, kw_only=True)
class Result:
    asleep: bool
    latencies: list[float]
    addresses: list[float]
    hides_name: bool
    hides_mac: bool


@dataclass(kw_only=True)
class Reconnection:
    machine: BaseMachine
    searches: int
    back: float | None = None
    wait: float | None = None

    def follow(self) -> None:
        if self.back is None:
            if finished_searches(self.machine) > self.searches:
                self.machine.succeed("systemctl start access-point")
                self.back = time.monotonic()
        elif self.wait is None:
            again = connected(self.machine)
            elapsed = time.monotonic() - self.back
            if elapsed >= ONE_BACK_SECONDS:
                message = f"{self.machine.name} never reconnected"
                raise AssertionError(message)
            if again:
                self.wait = elapsed


def quantile(values: Sequence[float], part: float) -> float:
    return sorted(values)[int(len(values) * part)]


def connected(machine: BaseMachine) -> bool:
    return "Connected to" in machine.succeed("iw dev wlan0 link")


def finished_searches(machine: BaseMachine) -> int:
    return machine.succeed("cat /tmp/searches").count("scan finished")


def connect_first_time(machine: BaseMachine) -> None:
    machine.wait_for_unit("multi-user.target")
    machine.succeed(
        "modprobe mac80211_hwsim radios=2",
        "ip netns add ap",
        "udevadm settle",
        "iw phy phy1 set netns name ap",
        "ip -n ap link set lo up",
        "iw dev wlan0 set power_save on",
        "systemctl start iwd access-point",
    )
    machine.wait_until_succeeds("ip -n ap link show wlan1 | grep LOWER_UP")
    machine.succeed(
        "ip -n ap address add 10.1.0.1/24 dev wlan1",
        "ip -n ap address add fd01::1/64 dev wlan1",
        "systemctl start dhcp",
    )
    machine.wait_until_succeeds(
        "iwctl station wlan0 scan; sleep 5; "
        "iwctl station wlan0 get-networks | grep home"
    )
    machine.succeed(
        "iwctl --passphrase correct-horse station wlan0 connect home"
    )
    machine.wait_until_succeeds("ip -4 address show dev wlan0 | grep inet")
    machine.wait_until_succeeds("ip -6 address show dev wlan0 | grep fd01")


def latency(machine: BaseMachine) -> list[float]:
    link = json.loads(machine.succeed("ip -json -4 address show dev wlan0"))[0]
    address = link["addr_info"][0]["local"]
    replies = machine.succeed(
        f"ip netns exec ap ping -i 0.33 -c {PINGS} {address} | "
        r"sed -n 's/.*time=\([0-9.]*\) ms/\1/p'"
    )
    times = [float(reply) for reply in replies.split()]
    if len(times) != PINGS:
        message = f"{machine.name} answered {len(times)} packets of {PINGS}"
        raise AssertionError(message)
    return times


def address_times(machine: BaseMachine) -> list[float]:
    return [
        float(
            machine.succeed(
                "iwctl station wlan0 disconnect;"
                "while ip -4 address show dev wlan0 | grep -q inet; "
                "do sleep 0.2; done; sleep 1;"
                "start=$EPOCHREALTIME; iwctl station wlan0 connect home;"
                "until ip -4 address show dev wlan0 | grep -q inet; "
                "do sleep 0.01; done;"
                "end=$EPOCHREALTIME; "
                "echo $(( (${end/./} - ${start/./}) / 1000 ))",
                timeout=dt.timedelta(minutes=1),
            )
        )
        for _ in range(CONNECTIONS)
    ]


def measure(machine: BaseMachine) -> Result:
    connect_first_time(machine)
    requests = machine.succeed("journalctl --unit=dhcp --output=cat")
    real_mac = machine.succeed(
        "cat /sys/class/ieee80211/phy0/macaddress"
    ).strip()
    power_save = machine.succeed("iw dev wlan0 get power_save")
    return Result(
        asleep="Power save: on" in power_save,
        latencies=latency(machine),
        addresses=address_times(machine),
        hides_name=f"client provides name: {machine.name}" not in requests,
        hides_mac=real_mac not in requests,
    )


def reconnection_times(machines: Sequence[BaseMachine]) -> dict[str, float]:
    for machine in machines:
        machine.succeed(
            "systemctl start searches", "systemctl stop access-point"
        )
    time.sleep(ABSENCE_SECONDS)
    reconnections = [
        Reconnection(machine=machine, searches=finished_searches(machine))
        for machine in machines
    ]
    deadline = time.monotonic() + ALL_BACK_SECONDS
    while True:
        waits = {
            reconnection.machine.name: reconnection.wait
            for reconnection in reconnections
            if reconnection.wait is not None
        }
        if len(waits) == len(machines):
            return waits
        if time.monotonic() >= deadline:
            message = f"only {sorted(waits)} reconnected in 20 minutes"
            raise AssertionError(message)
        for reconnection in reconnections:
            reconnection.follow()
        time.sleep(0.5)


def row(title: str, cells: Iterable[str]) -> str:
    return "| " + " | ".join([title, *cells]) + " |"


def yes_or_no(*, value: bool) -> str:
    return "yes" if value else "no"


def report(
    results: Mapping[str, Result],
    waits: Mapping[str, float],
    versions: Mapping[str, str],
) -> str:
    measured = results.values()
    samples = f"{PINGS} packets, {CONNECTIONS} connections, 1 lost network"
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    return INTRODUCTION + "\n".join(
        [
            row("Measure", ["NixOS default", "`saving`", "`fast`"]),
            row("---", ["---"] * 3),
            row(
                "Wait of a packet, median",
                [f"{quantile(r.latencies, 0.5):.1f} ms" for r in measured],
            ),
            row(
                "Wait of a packet, 95 of 100 under",
                [f"{quantile(r.latencies, 0.95):.1f} ms" for r in measured],
            ),
            row(
                "Lost network found again, worst case",
                [f"{waits[name]:.0f} s" for name in results],
            ),
            row(
                "From connecting to an address, median",
                [f"{quantile(r.addresses, 0.5):.0f} ms" for r in measured],
            ),
            row(
                "Host name hidden from the network",
                [yes_or_no(value=r.hides_name) for r in measured],
            ),
            row(
                "Real MAC hidden from the network",
                [yes_or_no(value=r.hides_mac) for r in measured],
            ),
            "",
            f"Samples: {samples}.",
            f"Versions: {tools}.",
            "",
        ]
    )


def lost_effects(
    results: Mapping[str, Result], waits: Mapping[str, float]
) -> list[str]:
    asleep = {name: result.asleep for name, result in results.items()}
    lost = []
    if asleep != {"nixos": True, "saving": True, "fast": False}:
        lost.append(f"power save: {asleep}")
    if quantile(results["fast"].latencies, 0.95) >= AWAKE_MILLISECONDS:
        lost.append("fast no longer keeps the card awake")
    if waits["fast"] >= FAST_BACK_SECONDS:
        lost.append("fast no longer finds a lost network within 90 seconds")
    for name in ("saving", "fast"):
        if not results[name].hides_name:
            lost.append(f"{name} tells its host name to the network")
        if not results[name].hides_mac:
            lost.append(f"{name} shows its real MAC to the network")
    return lost


def main(driver: Driver, machines: Sequence[BaseMachine]) -> None:
    for machine in machines:
        machine.start()
    results = {machine.name: measure(machine) for machine in machines}
    waits = reconnection_times(machines)
    versions = json.loads(machines[-1].succeed("cat /etc/versions.json"))
    (driver.out_dir / "wifi.md").write_text(report(results, waits, versions))
    if lost := lost_effects(results, waits):
        raise AssertionError("; ".join(lost))
