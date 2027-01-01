# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import json
import re
import time
from dataclasses import dataclass
from ipaddress import IPv6Interface
from itertools import pairwise
from typing import TYPE_CHECKING

from cable import UPLOAD_SECONDS

if TYPE_CHECKING:
    from collections.abc import Sequence

    from test_driver.machine import BaseMachine

PINGS = 100
PINGS_UNDER_LOAD = 40
LOST_UNDER_LOAD = 10
CONNECTIONS = 20
MOVES = 3
UPLOAD_STARTS = 3
MINUTE = 60
ABSENCE_SECONDS = 300
ALL_BACK_SECONDS = 1200
ONE_BACK_SECONDS = 600

STRONG = -50
WEAKER = -80
TOO_WEAK = -100

NEAR = "02:00:00:00:01:00"
UPSTAIRS = "02:00:00:00:02:00"
SERVER = "10.2.0.2"

ASKED = "ip netns exec ap nft"
DHCPV6_IDENTIFIER = r"DHCPSOLICIT\S* (\S+)"


@dataclass(frozen=True, kw_only=True)
class Identity:
    mac: str
    dhcp: set[str]
    link_local: set[str]

    def tells(self, mac: str) -> bool:
        first, *others = bytes.fromhex(mac.replace(":", ""))
        told = bytes([first ^ 2, *others[:2], 0xFF, 0xFE, *others[2:]])
        return any(
            IPv6Interface(address).packed.startswith(told, 8)
            for address in self.link_local
        )


@dataclass(frozen=True, kw_only=True)
class Connected:
    asleep: bool
    hides_name: bool
    hides_mac: bool
    hides_lookups: bool
    identity: Identity
    latencies: list[float]
    addresses: list[float]
    upload: float
    loaded: list[float]
    silences: list[float]


@dataclass(frozen=True, kw_only=True)
class Result:
    connected: Connected
    back_after_a_minute: float
    back_at_worst: float
    elsewhere: Identity


@dataclass(kw_only=True)
class Reconnection:
    machine: BaseMachine
    searches: int
    back: float | None = None
    wait: float | None = None

    def follow(self) -> None:
        if self.back is None:
            if finished_searches(self.machine) > self.searches:
                self.machine.succeed("systemctl start home")
                self.back = time.monotonic()
        elif self.wait is None:
            again = is_on(self.machine, NEAR)
            elapsed = time.monotonic() - self.back
            if elapsed >= ONE_BACK_SECONDS:
                message = f"{self.machine.name} never reconnected"
                raise AssertionError(message)
            if again:
                self.wait = elapsed


def is_on(machine: BaseMachine, access_point: str) -> bool:
    return access_point in machine.succeed("iw dev wlan0 link")


def finished_searches(machine: BaseMachine) -> int:
    return machine.succeed("cat /tmp/searches").count("scan finished")


def network_log(machine: BaseMachine) -> str:
    return machine.succeed(
        "journalctl --output=cat _SYSTEMD_INVOCATION_ID="
        "$(systemctl show --property=InvocationID --value dhcp)"
    )


def signal(machine: BaseMachine, radio: int, level: int) -> None:
    machine.succeed(
        f"echo {level % 2**64} > "
        f"/sys/kernel/debug/ieee80211/phy{radio}/hwsim/rx_rssi"
    )


def line(machine: BaseMachine, rule: str) -> None:
    machine.execute("ip netns exec ap tc qdisc delete dev line root")
    machine.succeed(f"ip netns exec ap tc qdisc add dev line root netem {rule}")


def names_in_clear(machine: BaseMachine) -> int:
    told = machine.succeed(f"{ASKED} list chain inet asked in_clear")
    [packets] = re.findall(r"counter packets (\d+) ", told)
    return int(packets)


def hides_lookups(machine: BaseMachine) -> bool:
    asked = names_in_clear(machine)
    machine.succeed(f"echo > /dev/udp/{SERVER}/53; sleep 1")
    if names_in_clear(machine) == asked:
        message = f"{machine.name}: a name asked of {SERVER} is not counted"
        raise AssertionError(message)
    return not asked


def build_networks(machine: BaseMachine) -> None:
    machine.wait_for_unit("multi-user.target")
    machine.succeed(
        "modprobe mac80211_hwsim radios=3",
        "ip netns add ap",
        "ip netns add server",
        "udevadm settle",
        "ip link set eth0 down",
        "iw phy phy1 set netns name ap",
        "iw phy phy2 set netns name ap",
        "ip -n ap link set lo up",
        "ip -n ap link add network type bridge",
        "ip -n ap link set network up",
        "ip -n ap address add 10.1.0.1/24 dev network",
        "ip -n ap address add fd01::1/64 dev network",
        "ip -n ap link add line type veth peer name line netns server",
        "ip -n ap address add 10.2.0.1/24 dev line",
        "ip -n ap link set line up",
        f"ip -n server address add {SERVER}/24 dev line",
        "ip -n server link set line up",
        "ip -n server route add default via 10.2.0.1",
        "ip netns exec ap sysctl --write net.ipv4.ip_forward=1",
        f"{ASKED} add table inet asked",
        f"{ASKED} add chain inet asked in_clear"
        " '{ type filter hook prerouting priority raw; }'",
        f"{ASKED} add rule inet asked in_clear"
        " meta l4proto '{ tcp, udp }' th dport 53 counter",
        "iw dev wlan0 set power_save on",
    )
    signal(machine, 2, WEAKER)
    machine.succeed("systemctl start dhcp home home-upstairs iwd server")


def join(machine: BaseMachine, network: str) -> None:
    machine.wait_until_succeeds(
        "iwctl station wlan0 scan; sleep 5; "
        f"iwctl station wlan0 get-networks | grep {network}"
    )
    machine.succeed(
        f"iwctl --passphrase correct-horse station wlan0 connect {network}"
    )
    wait_for_addresses(machine)


def wait_for_addresses(machine: BaseMachine) -> None:
    machine.wait_until_succeeds("ip -4 address show dev wlan0 | grep inet")
    machine.wait_until_succeeds("ip -6 address show dev wlan0 | grep fd01")


def identity(machine: BaseMachine) -> Identity:
    link_local = machine.succeed(
        "ip -6 -oneline address show dev wlan0 scope link"
    )
    if not (dhcp := set(re.findall(DHCPV6_IDENTIFIER, network_log(machine)))):
        message = f"{machine.name} asked no address by DHCPv6"
        raise AssertionError(message)
    return Identity(
        mac=machine.succeed("cat /sys/class/net/wlan0/address").strip(),
        dhcp=dhcp,
        link_local=set(re.findall(r"fe80::\S+", link_local)),
    )


def own_address(machine: BaseMachine) -> str:
    link = json.loads(machine.succeed("ip -json -4 address show dev wlan0"))[0]
    return link["addr_info"][0]["local"]


def longest_gap(start: str, moving: str, end: str) -> float:
    replies = re.findall(r"^\[([\d.]+)\] .*time=", moving, re.MULTILINE)
    moments = [float(moment) for moment in (start, *replies, end)]
    return max(after - before for before, after in pairwise(moments)) * 1000


def longest_silence(machine: BaseMachine) -> float:
    address = own_address(machine)
    start = machine.succeed(
        "echo $EPOCHREALTIME; "
        f"ip netns exec ap ping -D -i 0.02 {address} > /tmp/moving 2>&1 &"
    )
    signal(machine, 1, TOO_WEAK)
    machine.wait_until_succeeds(f"iw dev wlan0 link | grep {UPSTAIRS}")
    end = machine.succeed("sleep 4; echo $EPOCHREALTIME; pkill ping")
    return longest_gap(start, machine.succeed("cat /tmp/moving"), end)


def go_back(machine: BaseMachine) -> None:
    signal(machine, 1, STRONG)
    machine.succeed("systemctl restart home", "systemctl stop home-upstairs")
    machine.wait_until_succeeds(f"iw dev wlan0 link | grep {NEAR}")
    wait_for_addresses(machine)


def silences(machine: BaseMachine) -> list[float]:
    measured = []
    for _ in range(MOVES):
        machine.succeed("systemctl start home-upstairs")
        machine.wait_until_succeeds("ip -n ap link show wlan2 | grep LOWER_UP")
        measured.append(longest_silence(machine))
        go_back(machine)
    machine.log(f"silences: {[round(silence) for silence in measured]}")
    return measured


def ping(
    machine: BaseMachine, command: str, count: int, *, lost: int = 0
) -> list[float]:
    replies = machine.succeed(f"{command} -c {count}")
    times = [float(reply) for reply in re.findall(r"time=([\d.]+)", replies)]
    if len(times) < count - lost:
        message = f"{machine.name}: {len(times)} replies to {count} packets"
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


def upload(machine: BaseMachine) -> float:
    line(machine, "delay 20ms loss 0.5% rate 100mbit limit 10000")
    report = json.loads(
        machine.succeed(
            f"iperf3 --client {SERVER} --time {UPLOAD_SECONDS} --omit 2 --json"
        )
    )
    return report["end"]["sum_received"]["bits_per_second"] / 1e6


def start_upload(machine: BaseMachine) -> None:
    said = ""
    for _ in range(UPLOAD_STARTS):
        machine.succeed(
            f"iperf3 --client {SERVER} --time 14 --forceflush "
            "> /tmp/upload 2>&1 &"
        )
        time.sleep(4)
        said = machine.succeed("cat /tmp/upload")
        if re.search(r" 0\.00-1\.\d+ +sec ", said):
            return
        if "iperf3: error" not in said:
            break
    message = f"{machine.name} never uploaded: {said}"
    raise AssertionError(message)


def loaded_latencies(machine: BaseMachine) -> list[float]:
    line(machine, "delay 10ms rate 20mbit limit 1000")
    start_upload(machine)
    return ping(
        machine,
        f"ping -i 0.2 {SERVER}",
        PINGS_UNDER_LOAD,
        lost=LOST_UNDER_LOAD,
    )


def measure(machine: BaseMachine) -> Connected:
    build_networks(machine)
    join(machine, "home")
    machine.execute("getent hosts example.org")
    requests = network_log(machine)
    real_mac = machine.succeed(
        "cat /sys/class/ieee80211/phy0/macaddress"
    ).strip()
    power_save = machine.succeed("iw dev wlan0 get power_save")
    return Connected(
        asleep="Power save: on" in power_save,
        hides_name=f"client provides name: {machine.name}" not in requests,
        hides_mac=real_mac not in requests,
        hides_lookups=hides_lookups(machine),
        identity=identity(machine),
        latencies=ping(
            machine,
            f"ip netns exec ap ping -i 0.33 {own_address(machine)}",
            PINGS,
        ),
        addresses=address_times(machine),
        upload=upload(machine),
        loaded=loaded_latencies(machine),
        silences=silences(machine),
    )


def reconnection_times(
    machines: Sequence[BaseMachine], absence: int, *, after_a_search: bool
) -> dict[str, float]:
    for machine in machines:
        machine.succeed("systemctl restart searches", "systemctl stop home")
    time.sleep(absence)
    reconnections = [
        Reconnection(
            machine=machine,
            searches=finished_searches(machine) if after_a_search else -1,
        )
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


def on_another_network(machine: BaseMachine) -> Identity:
    wait_for_addresses(machine)
    machine.succeed(
        "systemctl stop home", "systemctl restart dhcp", "systemctl start cafe"
    )
    join(machine, "cafe")
    return identity(machine)


def measure_radios(machines: Sequence[BaseMachine]) -> dict[str, Result]:
    for machine in machines:
        machine.start()
    connected = {machine.name: measure(machine) for machine in machines}
    minute = reconnection_times(machines, MINUTE, after_a_search=False)
    worst = reconnection_times(machines, ABSENCE_SECONDS, after_a_search=True)
    return {
        machine.name: Result(
            connected=connected[machine.name],
            back_after_a_minute=minute[machine.name],
            back_at_worst=worst[machine.name],
            elsewhere=on_another_network(machine),
        )
        for machine in machines
    }
