# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
from dataclasses import dataclass
from typing import TYPE_CHECKING, Any

import history
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Mapping, Sequence

    from test_driver.driver import Driver
    from test_driver.machine import BaseMachine, QemuMachine

PROGRAM_UNIT = "program"
SHELL_TIMEOUT = 300
PROGRAM_MEBIBYTES = 2560
ACCESSES = 500000
SWAP_DISK = "/dev/disk/by-id/virtio-swap"
WRITTEN_LIMIT = 0.5
WRITTEN_LEAST = 500
SHRINKS = "shrinks to a third"
KERNEL = "Memory the kernel takes before the program starts"

CONTENTS = {
    SHRINKS: ("--buffer_compress_percentage=66 --buffer_compress_chunk=4k"),
    "does not shrink": "--buffer_compress_percentage=0",
}

MACHINES = {
    "disk": "With a swap disk, as with hibernation",
    "ram": "Without a swap disk",
}

INTRODUCTION = f"""\
# Memory benchmark

Written by `task bench:memory`. In a virtual machine with 2 GiB of RAM a
program keeps {PROGRAM_MEBIBYTES} MiB of data, and reads or changes 4 KiB
{ACCESSES} times, 9 out of 10 in the same fifth. The swap disk is held at
550 MiB/s, as a SATA SSD, but waits less than one. Each value is of one run: a
small difference between two waits has no meaning. The wait is that of the
slowest reads, not the time of the whole work, which changes less, and the
processor works more to compress. Data that shrink to a third only just fit in
what zswap may take: in some runs they do not, and hundreds of MiB are written.

"""


@dataclass(frozen=True, kw_only=True)
class Program:
    written: float | None
    wait: float | None


@dataclass(frozen=True, kw_only=True)
class Result:
    kernel: float
    runs: dict[str, Program]


def has_swap_disk(machine: BaseMachine) -> bool:
    status, _ = machine.execute(f"test -e {SWAP_DISK}")
    return status == 0


def written(machine: BaseMachine) -> float:
    fields = machine.succeed(
        f"cat /sys/block/$(basename $(readlink -f {SWAP_DISK}))/stat"
    )
    return int(fields.split()[6]) * 512 / 2**20


def kernel_tables(machine: BaseMachine) -> float:
    size = machine.succeed("awk '/^VmallocUsed:/{print $2}' /proc/meminfo")
    return int(size) / 1024


def kernel_faults(kernel_log: str, *, killed: bool) -> list[str]:
    group = f",task_memcg=/system.slice/{PROGRAM_UNIT}.service,"
    kills = [line for line in kernel_log.splitlines() if "oom-kill:" in line]
    faults = [
        f"the kernel killed more than the program: {line}"
        for line in kills
        if group not in line
    ]
    if killed and not any(group in line for line in kills):
        faults.append(
            "the program was killed, and the kernel log does not say so"
        )
    return faults


def run_program(machine: BaseMachine, content: str) -> Program:
    swap_disk = has_swap_disk(machine)
    before = written(machine) if swap_disk else 0
    status, messages = machine.execute(
        "systemd-run --wait --collect --property=OOMPolicy=kill "
        f"--unit={PROGRAM_UNIT} --property=OOMScoreAdjust=1000 "
        "--property=TemporaryFileSystem=/program:size=4G "
        "/run/current-system/sw/bin/fio --name=program "
        f"--filename=/program/data --size={PROGRAM_MEBIBYTES}M "
        "--rw=randrw --bs=4k --ioengine=psync --thread --invalidate=0 "
        "--random_distribution=zoned:90/20:10/80 --refill_buffers "
        f"--number_ios={ACCESSES} {content} "
        "--output-format=json --output=/tmp/program.json 2>&1"
    )
    killed = "result: oom-kill" in messages
    if faults := kernel_faults(machine.succeed("dmesg"), killed=killed):
        message = f"{machine.name}: {'; '.join(faults)}"
        raise AssertionError(message)
    wait = None
    if not killed:
        if status != 0:
            message = f"{machine.name}: the program failed: {messages}"
            raise AssertionError(message)
        output = json.loads(
            machine.succeed("sed -n '/^{/,$p' /tmp/program.json")
        )
        percentiles = output["jobs"][0]["read"]["clat_ns"]["percentile"]
        wait = percentiles["99.000000"] / 1000
    return Program(
        written=written(machine) - before if swap_disk else None,
        wait=wait,
    )


def bound_the_shell(machine: QemuMachine) -> None:
    if machine.shell is None:
        message = f"{machine.name}: the driver has no shell to bound"
        raise AssertionError(message)
    machine.shell.settimeout(SHELL_TIMEOUT)


def measure(machine: QemuMachine) -> Result:
    machine.start()
    bound_the_shell(machine)
    machine.wait_for_unit("multi-user.target")
    kernel = kernel_tables(machine)
    swap_disk = has_swap_disk(machine)
    runs = {
        name: run_program(machine, content)
        for name, content in CONTENTS.items()
        if swap_disk or name == SHRINKS
    }
    return Result(kernel=kernel, runs=runs)


def killed_or(value: float | None, unit: str) -> str:
    return "killed" if value is None else f"{value:.0f} {unit}"


def table(title: str, before: Result, after: Result) -> list[str]:
    lines = [
        f"## {title}",
        "",
        "| Measure | NixOS default | monados |",
        "| --- | --- | --- |",
    ]
    for content in before.runs:
        runs = (before.runs[content], after.runs[content])
        waits = [killed_or(run.wait, "\N{MICRO SIGN}s") for run in runs]
        lines.append(
            f"| Data that {content}, 99 reads of 100 under "
            f"| {waits[0]} | {waits[1]} |"
        )
        volumes = [
            f"{run.written:.0f} MiB" for run in runs if run.written is not None
        ]
        if volumes:
            lines.append(
                f"| Data that {content}, written to the disk "
                f"| {volumes[0]} | {volumes[1]} |"
            )
    return [
        *lines,
        (f"| {KERNEL} | {before.kernel:.0f} MiB | {after.kernel:.0f} MiB |"),
        "",
    ]


def report(results: Mapping[str, Result], versions: Mapping[str, str]) -> str:
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    tables = [
        line
        for name, title in MACHINES.items()
        for line in table(
            title, results[f"{name}_before"], results[f"{name}_after"]
        )
    ]
    return INTRODUCTION + "\n".join([*tables, f"Versions: {tools}.", ""])


def samples(before: float, after: float) -> dict[str, list[float]]:
    return {"NixOS default": [before], "monados": [after]}


def measures_of(before: Result, after: Result) -> dict[str, Measure]:
    measures = {
        KERNEL: Measure(
            unit="MiB",
            better="less",
            samples=samples(before.kernel, after.kernel),
        )
    }
    for content in before.runs:
        old, new = before.runs[content], after.runs[content]
        measures[f"Data that {content}, the program is not killed"] = Measure(
            unit="",
            better="more",
            fixed=True,
            samples=samples(old.wait is not None, new.wait is not None),
        )
        waits = {
            column: [program.wait]
            for column, program in (("NixOS default", old), ("monados", new))
            if program.wait is not None
        }
        if waits:
            measures[f"Data that {content}, 99 reads of 100 under"] = Measure(
                unit="\N{MICRO SIGN}s", better="less", samples=waits
            )
        if old.written is not None and new.written is not None:
            measures[f"Data that {content}, written to the disk"] = Measure(
                unit="MiB",
                better="less",
                fixed=content == SHRINKS,
                least=WRITTEN_LEAST if content == SHRINKS else 0,
                samples=samples(old.written, new.written),
            )
    return measures


def lost_effects(results: Mapping[str, Result]) -> list[str]:
    lost = []
    before = results["disk_before"].runs[SHRINKS].written
    after = results["disk_after"].runs[SHRINKS].written
    if before is None or before < WRITTEN_LEAST:
        lost.append(
            f"NixOS writes {before} MiB to the swap disk, at least"
            f" {WRITTEN_LEAST}: nothing filled the memory, or NixOS has our"
            " setting now"
        )
    if results["ram_before"].runs[SHRINKS].wait is not None:
        lost.append(
            "NixOS no longer kills the program without a swap disk: nothing"
            " filled the memory, or NixOS has our setting now"
        )
    if before is None or after is None or after > before * WRITTEN_LIMIT:
        lost.append(
            f"the swap disk is no longer spared: {after} MiB of {before}"
        )
    if results["disk_after"].runs[SHRINKS].wait is None:
        lost.append("the program is killed with a swap disk")
    if results["ram_after"].runs[SHRINKS].wait is None:
        lost.append("the program is killed again without a swap disk")
    return lost


def main(driver: Driver, machines: Sequence[QemuMachine]) -> None:
    results: dict[str, Result] = {}
    described: dict[str, dict[str, Any]] = {}
    for machine in machines:
        results[machine.name] = measure(machine)
        described[machine.name] = json.loads(
            machine.succeed("cat /etc/benchmark.json")
        )
        machine.shutdown()
    versions = described["disk_after"]["versions"]
    history.record(
        driver.out_dir,
        "memory",
        report(results, versions),
        Run(
            versions=versions,
            settings={
                title: described[f"{name}_after"]["settings"]
                for name, title in MACHINES.items()
            },
            results={
                title: measures_of(
                    results[f"{name}_before"], results[f"{name}_after"]
                )
                for name, title in MACHINES.items()
            },
        ),
    )
    if lost := lost_effects(results):
        raise AssertionError("; ".join(lost))
