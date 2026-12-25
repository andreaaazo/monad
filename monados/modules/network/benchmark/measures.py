# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import datetime as dt
import json
import re
import shlex
import statistics
import time
from dataclasses import dataclass
from itertools import pairwise
from typing import TYPE_CHECKING, Any, Literal

import history
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Callable, Iterable, Mapping, Sequence

    from test_driver.driver import Driver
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

PINGS = 100
PINGS_UNDER_LOAD = 40
LOST_UNDER_LOAD = 10
CONNECTIONS = 20
MOVES = 3
UPLOAD_SECONDS = 8
UPLOAD_STARTS = 3
MINUTE = 60
ABSENCE_SECONDS = 300
ALL_BACK_SECONDS = 1200
ONE_BACK_SECONDS = 600

CABLE_COLUMNS = {"cable-nixos": "NixOS default", "cable-monados": "monados"}
CLOCK = {"cable-nixos": "systemd-timesyncd", "cable-monados": "chronyd"}

COLUMNS = {"nixos": "NixOS default", "saving": "`saving`", "fast": "`fast`"}

STRONG = -50
WEAKER = -80
TOO_WEAK = -100

NEAR = "02:00:00:00:01:00"
UPSTAIRS = "02:00:00:00:02:00"
SERVER = "10.2.0.2"

NOT_YET_HIDDEN = {"Another IPv6 link-local address on another network"}

NAME_AFTER_SILENCE = (
    f"Name looked up after {PAUSE_SECONDS} s of silence, median"
)

LIMITS = (
    ("Cable", NAME_AFTER_SILENCE, 200, ("cable-monados",)),
    ("Cable", "Upload to a far server, median", 250, ("cable-monados",)),
    ("Speed", "Wait of a packet, 95 of 100 under", 10, ("fast",)),
    (
        "Speed",
        "Wait of a packet during an upload on the slow line, median",
        150,
        ("saving", "fast"),
    ),
    ("Speed", "Upload on the lossy line", 50, ("saving", "fast")),
    (
        "Speed",
        "From connecting to an address, median",
        350,
        ("saving", "fast"),
    ),
    (
        "Losing the network",
        "Lost network found again, worst case",
        90,
        ("fast",),
    ),
    (
        "Losing the network",
        "Silence while moving to another access point, median",
        600,
        ("saving", "fast"),
    ),
)

INTRODUCTION = """\
# Network benchmark

Written by `task bench:network`, in virtual machines without the Internet.

By cable, a machine of the same test answers as the Internet: the resolver, the
clocks and a server. The names cross a line with 20 ms of delay, and the far
server is behind one with 500 Mbit/s and 100 ms.

By Wi-Fi the radios are simulated (`mac80211_hwsim`): the waits are those of the
kernel and of iwd, the speed and the range of a real card are not measured. The
power saving is on from the start, as the kernel asks of a real card; whether
that card then sleeps is up to its driver. The uploads cross the radio and then
a simulated line. The lossy one has 100 Mbit/s, 20 ms of delay and loses 5
packets of 1000; the slow one has 20 Mbit/s, 10 ms of delay and a router that
queues 1000 packets.

"""

ASK_NAMES = """\
import socket, sys, time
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


@dataclass(frozen=True, kw_only=True)
class Identity:
    mac: str
    dhcp: set[str]
    link_local: set[str]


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


def quantile(values: Sequence[float], part: float) -> float:
    return sorted(values)[int(len(values) * part)]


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
    return Identity(
        mac=machine.succeed("cat /sys/class/net/wlan0/address").strip(),
        dhcp=set(re.findall(r"DHCPSOLICIT\S* (\S+)", network_log(machine))),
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
        hides_lookups="query[" not in requests,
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


def wired_measures(measured: Mapping[str, Wired]) -> dict[str, Measure]:
    def measure(
        unit: str,
        better: Literal["less", "more"],
        samples: Callable[[Wired], list[float]],
        *,
        least: float = 0,
        fixed: bool = True,
    ) -> Measure:
        return Measure(
            unit=unit,
            better=better,
            fixed=fixed,
            least=least,
            samples={
                CABLE_COLUMNS[name]: samples(result)
                for name, result in measured.items()
            },
        )

    return {
        NAME_AFTER_SILENCE: measure(
            "ms", "less", lambda r: r.first_names, least=20
        ),
        "Name looked up right after another, median": measure(
            "ms", "less", lambda r: r.next_names, least=20
        ),
        "Clock one hour ahead, right after, median": measure(
            "s", "less", lambda r: r.clocks, least=5
        ),
        "False clock on the network refused": measure(
            "", "more", lambda r: [r.doubts_impostor]
        ),
        "Upload to a far server, median": measure(
            "Mbit/s", "more", lambda r: r.uploads, least=0.5, fixed=False
        ),
    }


def measures_of(measured: Mapping[str, Result]) -> history.Results:
    def measure(
        unit: str,
        better: Literal["less", "more"],
        value: Callable[[Result], float],
        *,
        least: float = 0,
        fixed: bool = True,
    ) -> Measure:
        return Measure(
            unit=unit,
            better=better,
            fixed=fixed,
            least=least,
            samples={
                COLUMNS[name]: [value(result)]
                for name, result in measured.items()
            },
        )

    def hidden(value: Callable[[Result], bool]) -> Measure:
        return measure("", "more", value)

    return {
        "Speed": {
            "Wait of a packet, median": measure(
                "ms",
                "less",
                lambda r: statistics.median(r.connected.latencies),
                least=20,
            ),
            "Wait of a packet, 95 of 100 under": measure(
                "ms",
                "less",
                lambda r: quantile(r.connected.latencies, 0.95),
                least=20,
            ),
            "Wait of a packet during an upload on the slow line, median": (
                measure(
                    "ms",
                    "less",
                    lambda r: statistics.median(r.connected.loaded),
                    least=100,
                )
            ),
            "Upload on the lossy line": measure(
                "Mbit/s",
                "more",
                lambda r: r.connected.upload,
                least=2,
                fixed=False,
            ),
            "From connecting to an address, median": measure(
                "ms",
                "less",
                lambda r: statistics.median(r.connected.addresses),
                fixed=False,
            ),
        },
        "Losing the network": {
            "Network away for a minute, found again after": measure(
                "s", "less", lambda r: r.back_after_a_minute, least=10
            ),
            "Lost network found again, worst case": measure(
                "s", "less", lambda r: r.back_at_worst, least=10
            ),
            "Silence while moving to another access point, median": Measure(
                unit="ms",
                better="less",
                fixed=True,
                least=150,
                samples={
                    COLUMNS[name]: result.connected.silences
                    for name, result in measured.items()
                },
            ),
        },
        "Privacy": {
            "Host name hidden from the network": hidden(
                lambda r: r.connected.hides_name
            ),
            "Real MAC hidden from the network": hidden(
                lambda r: r.connected.hides_mac
            ),
            "Names looked up hidden from the network": hidden(
                lambda r: r.connected.hides_lookups
            ),
            "Another MAC on another network": hidden(
                lambda r: r.elsewhere.mac != r.connected.identity.mac
            ),
            "Another DHCPv6 identifier on another network": hidden(
                lambda r: r.elsewhere.dhcp.isdisjoint(r.connected.identity.dhcp)
            ),
            "Another IPv6 link-local address on another network": hidden(
                lambda r: r.elsewhere.link_local.isdisjoint(
                    r.connected.identity.link_local
                )
            ),
        },
    }


def row(cells: Iterable[str]) -> str:
    return f"| {' | '.join(cells)} |"


def table(measures: Mapping[str, Measure]) -> list[str]:
    columns = next(iter(measures.values())).samples
    return [
        row(["Measure", *columns]),
        row(["---"] * (len(columns) + 1)),
        *(
            row(
                [
                    label,
                    *(
                        history.shown(measure.median(column), measure.unit)
                        for column in columns
                    ),
                ]
            )
            for label, measure in measures.items()
        ),
        "",
    ]


def page(
    wired: Mapping[str, Measure],
    radios: history.Results,
    versions: Mapping[str, str],
) -> str:
    by_cable = (
        f"{PAUSES} silences, {NAMES_IN_A_ROW} names in a row, {CLOCKS} clocks, "
        f"{FAR_UPLOADS} uploads, 1 false clock"
    )
    by_wifi = (
        f"{PINGS} packets, {PINGS_UNDER_LOAD} during an upload, "
        f"{CONNECTIONS} connections, 3 moves, 1 of everything else"
    )
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    return INTRODUCTION + "\n".join(
        [
            "## Cable",
            "",
            *table(wired),
            "## Wi-Fi",
            "",
            *(
                line
                for title, measures in radios.items()
                for line in (f"### {title}", "", *table(measures))
            ),
            f"Samples by cable: {by_cable}.",
            f"Samples by Wi-Fi: {by_wifi}.",
            f"Versions: {tools}.",
            "",
        ]
    )


def past(measure: Measure, column: str, limit: float) -> bool:
    if measure.better == "less":
        return measure.median(column) > limit
    return measure.median(column) < limit


def past_limits(results: history.Results) -> list[str]:
    columns = CABLE_COLUMNS | COLUMNS
    return [
        f"{name}: {label}: {measure.median(columns[name]):g} {measure.unit}, "
        f"limit {limit} {measure.unit}"
        for title, label, limit, names in LIMITS
        for name in names
        if past(measure := results[title][label], columns[name], limit)
    ]


def lost_effects(
    wired: Mapping[str, Wired],
    radios: Mapping[str, Result],
    results: history.Results,
) -> list[str]:
    asleep = {name: r.connected.asleep for name, r in radios.items()}
    lost = []
    if not wired["cable-monados"].doubts_impostor:
        lost.append("monados believes a clock without authentication")
    if asleep != {"nixos": True, "saving": True, "fast": False}:
        lost.append(f"power save: {asleep}")
    lost += [
        f"{name}: {label}: no"
        for name in ("saving", "fast")
        for label, measure in results["Privacy"].items()
        if label not in NOT_YET_HIDDEN and not measure.median(COLUMNS[name])
    ]
    return lost + past_limits(results)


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


def described(machine: BaseMachine) -> dict[str, dict[str, Any]]:
    found: dict[str, dict[str, Any]] = json.loads(
        machine.succeed("cat /etc/benchmark.json")
    )
    return found


def main(
    driver: Driver,
    wired: Sequence[BaseMachine],
    radios: Sequence[BaseMachine],
) -> None:
    by_cable = measure_wired(wired)
    cable = described(wired[-1])
    for machine in wired:
        machine.shutdown()
    by_wifi = measure_radios(radios)
    saving, fast = (described(machine) for machine in radios[1:])
    versions = fast["versions"] | cable["versions"]
    cable_results = wired_measures(by_cable)
    wifi_results = measures_of(by_wifi)
    results = {"Cable": cable_results, **wifi_results}
    history.record(
        driver.out_dir,
        "network",
        page(cable_results, wifi_results, versions),
        Run(
            versions=versions,
            settings={
                "cable": cable["settings"],
                "saving": saving["settings"],
                "fast": fast["settings"],
            },
            results=results,
        ),
    )
    if lost := lost_effects(by_cable, by_wifi, results):
        raise AssertionError("; ".join(lost))
