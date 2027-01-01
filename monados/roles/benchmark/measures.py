# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
from dataclasses import dataclass
from itertools import pairwise
from time import sleep
from typing import TYPE_CHECKING

import history
from clock import TRUE_CLOCK
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Mapping, Sequence

    from test_driver.driver import Driver
    from test_driver.machine import QemuMachine

PLAIN, OURS = "Plain NixOS", "monados"
TITLE = "At rest"
PROCESSOR = "Processor, of one core"
MEMORY = "Memory in use"

SETTLES = 180
WINDOWS = 4
WINDOW = 30
READ = (
    "cat /proc/uptime /proc/schedstat /proc/meminfo;"
    " grep '^ *count:' /proc/zoneinfo"
)
PAGE = 4
JOURNALS = (
    "dmsetup table --target integrity"
    " | grep --only-matching 'journal_sectors:[0-9]*'"
)
SECTORS = 2048

PROCESSOR_LIMIT = 1
PROCESSOR_LEAST = 0.2
MEMORY_LIMIT = 105
ANY_MACHINE_LIMIT = 256
ZRAM_TABLES = 19.2 / 4096
THIS_ZRAM = 2048

INTRODUCTION = f"""\
# Server at rest benchmark

Written by `task bench:server`. A server of eight disks, installed and started
as the first one will be, with no service, beside a NixOS of the same version
with SSH alone, on one disk with no encryption and no copy. Both are virtual
machines of 4 processors and 2 GiB; the server alone starts by UEFI, which
keeps some of them, and has the cards of a real one. They rest for {SETTLES}
seconds after the server has started whole, then for {WINDOWS} windows of
{WINDOW} seconds, one sample each. The memory in use is what a program could
not have: the free pages that each processor keeps for itself are not in it,
though the kernel does not call them available. The journals of the disks, in
it, have the size of a real server. Both read the time from the
processor, as a real machine does: the clock of the other tests is slow to
read, and counts as work.

"""


@dataclass(frozen=True, kw_only=True)
class Reading:
    uptime: float
    worked: float
    memory: float


def reading(said: str) -> Reading:
    uptime, *lines = said.splitlines()
    fields = [line.split() for line in lines]
    kibibytes = {
        name.removesuffix(":"): int(value)
        for name, value, *_ in fields
        if name.endswith(":")
    }
    spare = PAGE * sum(int(line[1]) for line in fields if line[0] == "count:")
    return Reading(
        uptime=float(uptime.split()[0]),
        worked=sum(int(line[7]) for line in fields if line[0].startswith("cpu"))
        / 1e9,
        memory=(kibibytes["MemTotal"] - kibibytes["MemAvailable"] - spare)
        / 1024,
    )


def processor(readings: Sequence[Reading]) -> list[float]:
    return [
        100 * (after.worked - before.worked) / (after.uptime - before.uptime)
        for before, after in pairwise(readings)
    ]


def rest(machines: Mapping[str, QemuMachine]) -> dict[str, list[Reading]]:
    for machine in machines.values():
        machine.succeed(TRUE_CLOCK)
    sleep(SETTLES)
    readings: dict[str, list[Reading]] = {name: [] for name in machines}
    for window in range(WINDOWS + 1):
        if window:
            sleep(WINDOW)
        for name, machine in machines.items():
            readings[name].append(reading(machine.succeed(READ)))
    return readings


def measures_of(
    readings: Mapping[str, Sequence[Reading]],
) -> dict[str, Measure]:
    return {
        PROCESSOR: Measure(
            unit="%",
            better="less",
            least=PROCESSOR_LEAST,
            samples={
                name: processor(found) for name, found in readings.items()
            },
        ),
        MEMORY: Measure(
            unit="MiB",
            better="less",
            fixed=True,
            samples={
                name: [each.memory for each in found]
                for name, found in readings.items()
            },
        ),
    }


def table(measures: Mapping[str, Measure]) -> list[str]:
    return [
        f"## {TITLE}",
        "",
        f"| Measure | {PLAIN} | {OURS} |",
        "| --- | --- | --- |",
        *(
            f"| {label} | {history.shown(measure.median(PLAIN), measure.unit)}"
            f" | {history.shown(measure.median(OURS), measure.unit)} |"
            for label, measure in measures.items()
        ),
        "",
    ]


def report(measures: Mapping[str, Measure], versions: Mapping[str, str]) -> str:
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    return INTRODUCTION + "\n".join(
        [*table(measures), f"Versions: {tools}.", ""]
    )


def journals(machine: QemuMachine) -> float:
    sectors = [
        int(line.partition(":")[2])
        for line in machine.succeed(JOURNALS).splitlines()
    ]
    return sum(sectors) / SECTORS


def past_limits(
    measures: Mapping[str, Measure], most_zram: float, journals: float
) -> list[str]:
    worked, used = measures[PROCESSOR], measures[MEMORY]
    past = []
    if worked.median(OURS) > PROCESSOR_LIMIT:
        past.append(
            f"at rest the processor works {worked.median(OURS):.2f}% of one"
            f" core, past {PROCESSOR_LIMIT}%"
        )
    if worked.median(OURS) > worked.median(PLAIN) and history.clear(
        worked.samples[PLAIN], worked.samples[OURS], worked.least
    ):
        past.append(
            f"at rest the processor works {worked.median(OURS):.2f}% of one"
            f" core, and {worked.median(PLAIN):.2f}% on plain NixOS"
        )
    beyond = used.median(OURS) - used.median(PLAIN)
    if beyond - journals > MEMORY_LIMIT:
        past.append(
            f"at rest {beyond:.0f} MiB more than plain NixOS are in use,"
            f" {journals:.0f} of them the journals of the disks: the rest is"
            f" past {MEMORY_LIMIT}"
        )
    tables_grow = (most_zram - THIS_ZRAM) * ZRAM_TABLES
    if beyond + tables_grow > ANY_MACHINE_LIMIT:
        past.append(
            f"at rest {beyond:.0f} MiB more than plain NixOS are in use, and"
            f" {tables_grow:.0f} more on a machine with"
            f" {most_zram / 1024:.0f} GiB: past {ANY_MACHINE_LIMIT}"
        )
    return past


def at_rest(driver: Driver, plain: QemuMachine, ours: QemuMachine) -> None:
    described = json.loads(ours.succeed("cat /etc/benchmark.json"))
    measures = measures_of(rest({PLAIN: plain, OURS: ours}))
    history.record(
        driver.out_dir,
        "server",
        report(measures, described["versions"]),
        Run(
            versions=described["versions"],
            settings={TITLE: described["settings"]},
            results={TITLE: measures},
        ),
        past_limits(
            measures,
            described["settings"]["zramSwap"]["memoryMax"] / 2**20,
            journals(ours),
        ),
    )
