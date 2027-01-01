# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import statistics
from typing import TYPE_CHECKING, Any, Literal

import history
from cable import (
    CLOCKS,
    FAR_UPLOADS,
    NAMES_IN_A_ROW,
    PAUSE_SECONDS,
    PAUSES,
    measure_wired,
)
from history import Measure, Run
from radios import CONNECTIONS, PINGS, PINGS_UNDER_LOAD, measure_radios

if TYPE_CHECKING:
    from collections.abc import Callable, Iterable, Mapping, Sequence

    from cable import Wired
    from radios import Result
    from test_driver.driver import Driver
    from test_driver.machine import BaseMachine

CABLE_COLUMNS = {"cable-nixos": "NixOS default", "cable-monados": "monados"}

COLUMNS = {"nixos": "NixOS default", "saving": "`saving`", "fast": "`fast`"}

NOT_YET_HIDDEN = {"Another IPv6 link-local address on another network"}

NAME_AFTER_SILENCE = (
    f"Name looked up after {PAUSE_SECONDS} s of silence, median"
)

NEXT_NAME = "Name looked up right after another, median"
WRONG_CLOCK = "Clock one hour ahead, right after, median"

LIMITS = (
    ("Cable", NAME_AFTER_SILENCE, 200, ("cable-monados",)),
    ("Cable", NEXT_NAME, 60, ("cable-monados",)),
    ("Cable", WRONG_CLOCK, 11, ("cable-monados",)),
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

GUARD_NO_SETTING = {
    NAME_AFTER_SILENCE,
    NEXT_NAME,
    WRONG_CLOCK,
    "From connecting to an address, median",
    "Silence while moving to another access point, median",
}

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


def quantile(values: Sequence[float], part: float) -> float:
    return sorted(values)[int(len(values) * part)]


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
        NEXT_NAME: measure("ms", "less", lambda r: r.next_names, least=20),
        WRONG_CLOCK: measure("s", "less", lambda r: r.clocks, least=5),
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
            "MAC of the last network hidden in the IPv6 link-local "
            "address": hidden(
                lambda r: not r.elsewhere.tells(r.connected.identity.mac)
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


def within_limits(results: history.Results) -> list[str]:
    nixos = COLUMNS["nixos"]
    return [
        f"nixos: {label}: {measure.median(nixos):g} {measure.unit}, within the"
        " limit too: the probe read nothing, or NixOS has our setting now"
        for title, label, limit, _ in LIMITS
        if label not in GUARD_NO_SETTING
        and not past(measure := results[title][label], nixos, limit)
    ]


def lost_effects(
    wired: Mapping[str, Wired],
    radios: Mapping[str, Result],
    results: history.Results,
) -> list[str]:
    asleep = {name: r.connected.asleep for name, r in radios.items()}
    lost = []
    if wired["cable-nixos"].doubts_impostor:
        lost.append(
            "NixOS doubts the false clock too: nobody told one, or NixOS has"
            " our setting now"
        )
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
    lost += [
        f"nixos: {label}: yes too: the probe read nothing, or NixOS has our"
        " setting now"
        for label, measure in results["Privacy"].items()
        if measure.median(COLUMNS["nixos"])
    ]
    return lost + within_limits(results) + past_limits(results)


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
        lost_effects(by_cable, by_wifi, results),
    )
