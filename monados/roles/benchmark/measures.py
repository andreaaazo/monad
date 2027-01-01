# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
from dataclasses import dataclass
from itertools import pairwise
from time import sleep
from typing import TYPE_CHECKING

import history
from clock import CLOCK, TRUE_CLOCK
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Mapping, Sequence

    from test_driver.driver import Driver
    from test_driver.machine import QemuMachine

PLAIN, OURS = "Plain NixOS", "monados"
TITLE = "At rest"
PROCESSOR = "Processor, of one core"
MEMORY = "Memory in use"
TASKS = "Times a task ran"
BY_SSH = "By SSH"
FIRST = "A first command, from the start of the kernel"
WARM = "A command, once warm"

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
PROCESSOR_SLOW = 0.5
MEMORY_LIMIT = 105
ANY_MACHINE_LIMIT = 256
ZRAM_TABLES = 19.2 / 4096
THIS_ZRAM = 2048

BOOT = "/proc/sys/kernel/random/boot_id"
WAITED = "dmesg | grep --fixed-strings 'monad-disks: waiting up to'"
ANSWERS = 180
STALLS = 5
GIVES_UP = 30
STARTS = 3
LEFT_OUT = 2
COMMANDS = 20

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

Then a third machine enters both by SSH, with the same key: {COMMANDS} times in
turn for a command that does nothing, once the first {LEFT_OUT} are left out,
and after each of {STARTS} restarts, trying until it is in. The server opens its
disks by the key on its stick, so nobody is waited for, and asks for its
address, which the plain one has fixed. What its firmware and its menu take is
not counted: the plain one has neither. No limit holds these, nor how often a
task ran: they are kept until their spread is known.

"""


@dataclass(frozen=True, kw_only=True)
class Reading:
    uptime: float
    worked: float
    memory: float
    ran: int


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
        ran=sum(int(line[9]) for line in fields if line[0].startswith("cpu")),
    )


def processor(readings: Sequence[Reading]) -> list[float]:
    return [
        100 * (after.worked - before.worked) / (after.uptime - before.uptime)
        for before, after in pairwise(readings)
    ]


def tasks(readings: Sequence[Reading]) -> list[float]:
    return [
        60 * (after.ran - before.ran) / (after.uptime - before.uptime)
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
        TASKS: Measure(
            unit="a minute",
            better="less",
            samples={name: tasks(found) for name, found in readings.items()},
        ),
    }


def commands(
    client: QemuMachine, ssh: str, places: Mapping[str, str]
) -> dict[str, list[float]]:
    waits: dict[str, list[float]] = {name: [] for name in places}
    for turn in range(LEFT_OUT + COMMANDS):
        for name in list(places)[:: 1 if turn % 2 else -1]:
            begun, ended = map(
                float,
                client.succeed(
                    f"end=$((SECONDS + {ANSWERS})); begun=$EPOCHREALTIME; until"
                    f" timeout {GIVES_UP} {ssh} -n {places[name]} true; do"
                    " ((SECONDS < end)) || exit 1; sleep 1; done;"
                    " echo $begun $EPOCHREALTIME"
                ).split(),
            )
            if turn >= LEFT_OUT:
                waits[name].append(1000 * (ended - begun))
    return waits


def first_command(
    machine: QemuMachine, client: QemuMachine, ssh: str, place: str
) -> float:
    machine.wait_for_unit("multi-user.target")
    before = machine.succeed(f"cat {BOOT}").strip()
    machine.reboot()
    said = client.succeed(
        f"end=$((SECONDS + {ANSWERS})); said={before};"
        f" until [[ $said != {before}* ]]; do"
        " ((SECONDS < end)) || exit 1; sleep 0.1;"
        f" said=$(timeout {STALLS} {ssh} -n {place}"
        f" cat {BOOT} /proc/uptime {CLOCK} 2>/dev/null)"
        f" || said={before};"
        ' done; echo "$said"'
    )
    _, uptime, _, clock = said.split()
    if clock != "tsc":
        message = f"after a restart {place} reads the time from {clock}"
        raise AssertionError(message)
    machine.fail(WAITED)
    return float(uptime)


def starts(
    machines: Mapping[str, QemuMachine],
    client: QemuMachine,
    ssh: str,
    places: Mapping[str, str],
) -> dict[str, list[float]]:
    return {
        name: [
            first_command(machine, client, ssh, places[name])
            for _ in range(STARTS)
        ]
        for name, machine in machines.items()
    }


def by_ssh(
    waits: dict[str, list[float]], begun: dict[str, list[float]]
) -> dict[str, Measure]:
    return {
        FIRST: Measure(unit="s", better="less", samples=begun),
        WARM: Measure(unit="ms", better="less", samples=waits),
    }


def table(title: str, measures: Mapping[str, Measure]) -> list[str]:
    return [
        f"## {title}",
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


def report(
    results: Mapping[str, Mapping[str, Measure]], versions: Mapping[str, str]
) -> str:
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    tables = [
        line
        for title, measures in results.items()
        for line in table(title, measures)
    ]
    return INTRODUCTION + "\n".join([*tables, f"Versions: {tools}.", ""])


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
    if past and worked.median(PLAIN) > PROCESSOR_SLOW:
        past.insert(
            0,
            f"plain NixOS itself works {worked.median(PLAIN):.2f}% of one core,"
            f" past {PROCESSOR_SLOW}%: this runner is too slow to judge the"
            " processor, run the job again",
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


def at_rest(
    driver: Driver,
    machines: Mapping[str, QemuMachine],
    client: QemuMachine,
    ssh: str,
    places: Mapping[str, str],
) -> None:
    described = json.loads(machines[OURS].succeed("cat /etc/benchmark.json"))
    measures = measures_of(rest(machines))
    waits = commands(client, ssh, places)
    results = {
        TITLE: measures,
        BY_SSH: by_ssh(waits, starts(machines, client, ssh, places)),
    }
    history.record(
        driver.out_dir,
        "server",
        report(results, described["versions"]),
        Run(
            versions=described["versions"],
            settings={TITLE: described["settings"]},
            results=results,
        ),
        past_limits(
            measures,
            described["settings"]["zramSwap"]["memoryMax"] / 2**20,
            journals(machines[OURS]),
        ),
    )
