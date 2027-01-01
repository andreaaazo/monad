# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
from typing import TYPE_CHECKING, Any

import history
import measures
from clock import TRUE_CLOCK
from history import Measure, Run
from limits import ALL_MEASURES, COMPARED, NOTES, SYNCED
from losses import against_plain, losses, not_judged, speed_said

if TYPE_CHECKING:
    from collections.abc import Mapping, Sequence
    from pathlib import Path

    from losses import Table
    from test_driver.driver import Driver
    from test_driver.machine import BaseMachine, QemuMachine

type Samples = dict[str, list[dict[str, float]]]

FREE = {"bytes": 0, "operations": 0}
MORE_MEASURES = 2

INTRODUCTION = """\
# Disks of a server benchmark

Written by `task bench:disks-server`. Each server is formatted by the disko
script of `modules/disks/server.nix`. "Plain NixOS" is disko with the same
encryption and copies, and no options; "One NVMe" and "One HDD" are disko with
LUKS and btrfs on that disk alone. In every table ours encrypts by 4096 bytes,
for less CPU where the disk says 512; checks its data by xxhash, a longer
checksum; writes nothing when it reads; tells an NVMe which blocks are free; and
compresses the programs, for less space. The line under each title says what
else it adds.

The disks are simulated in a virtual machine: the NVMe are in memory. While it
is measured, not while it is formatted, each
HDD is held at {speed}.
What else differs from a real server:

- Each encrypted volume has one quick key: a key only opens its volume.
- To empty the cache of a disk costs nothing here, and time on a real one: a
  layout that does it more often looks better than it is, most of all in the
  synced writes.
- Each journal of dm-integrity has about 20 MiB, as its partition is small, and
  64 MiB on a real server.
- An NVMe says that its blocks are of 512 bytes, as many real ones do, and an
  HDD of 4096: plain NixOS encrypts by that size, the larger in a mirror of
  both.

Only the difference has a meaning. With no HDD, each layout runs once before the
runs that count: a disk in memory is slower when it is new. Each value is the
median of 3 runs, which read the large file 3 times each, and a difference
counts only when it is at least 10% and the 3 runs of a layout are all better or
all worse than those of the other. When a table would fail, its two layouts are
measured twice more: a value is then the median of 9 runs, and a difference that
of the 3 measures, shown beside it, where one not clear is none. The design
wants, of one disk, 90% of the reads, and 90% of the writes, or 45% where the
journal of dm-integrity writes each block twice.

"""

LOSSES = """\
What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, when the fast data
no longer take less CPU to write, and when the programs take more than 80% of
the space they take on plain NixOS. On a processor whose generation has too few
runs to set its limits, it fails only on that space."""


def measure_area(
    machine: BaseMachine, area: str, *, programs: bool
) -> dict[str, float]:
    found: dict[str, float] = {}
    if programs:
        found |= measures.measure_programs(machine)
        machine.succeed("rm --recursive /mnt/nix/files")
    directory = "/mnt/persist" + ("" if area == "system" else f"/{area}")
    found |= measures.measure_large_file(
        machine, directory, random_reads=area != "large"
    )
    synced, _ = measures.fio(
        machine,
        f"{directory}/synced",
        measures.RANDOM,
        "--rw=write --iodepth=1 --fdatasync=1 --fallocate=none",
    )
    machine.succeed(f"rm {directory}/synced")
    return {**found, SYNCED: synced["iops"]}


def wait_for_the_copies(machine: BaseMachine) -> None:
    machine.wait_until_succeeds(
        "shopt -s nullglob; for array in /sys/block/md*/md; do "
        "[[ $(<$array/degraded) == 0 && $(<$array/sync_action) == idle ]] "
        "|| exit 1; done"
    )


def hold(machine: QemuMachine, disks: Mapping[str, Mapping[str, int]]) -> None:
    for disk, speed in disks.items():
        command = (
            f"block_set_io_throttle /machine/peripheral/{disk}/virtio-backend"
            f" {speed['bytes']} 0 0 {speed['operations']} 0 0"
        )
        answer = machine.send_monitor_command(command)
        if "Error" in answer:
            message = f"QEMU refuses {command}: {answer}"
            raise AssertionError(message)


def check_held(
    machine: QemuMachine, held: Mapping[str, Mapping[str, int]]
) -> None:
    answer = machine.send_monitor_command("info block")
    limits = [set(line.split()) for line in answer.splitlines()]
    for disk, speed in held.items():
        limit = {
            f"bps={speed['bytes']}",
            f"iops={speed['operations']}",
            f"group=/machine/peripheral/{disk}/virtio-backend",
        }
        if not any(limit <= found for found in limits):
            message = (
                f"{disk} is not held at {speed} before a measure: {answer}"
            )
            raise AssertionError(message)


def close(machine: BaseMachine) -> None:
    machine.succeed(
        "findmnt --raw --noheadings --output TARGET | grep ^/mnt | "
        "sort --reverse | xargs umount",
        "dmsetup ls --target crypt | awk '/\\(/{print $1}' | "
        "xargs --max-args=1 cryptsetup close",
        "mdadm --stop --scan",
        "dmsetup ls --target integrity | awk '/\\(/{print $1}' | "
        "xargs --no-run-if-empty --max-args=1 integritysetup close",
        "for disk in /dev/disk/by-id/{nvme-[0-9],virtio-hdd-[0-9]}; do "
        "if [[ -e $disk ]]; then blkdiscard --force $disk; fi; done",
        "udevadm settle",
        "[[ -z $(ls /dev/mapper | grep --invert-match control) ]]",
        "[[ -z $(compgen -G '/sys/block/md*') ]]",
    )


def format_and_measure(
    machine: QemuMachine,
    layout: Mapping[str, Any],
    held: Mapping[str, Mapping[str, int]],
) -> dict[str, dict[str, float]]:
    hold(machine, dict.fromkeys(held, FREE))
    machine.succeed(f"IN_DISKO_TEST=1 {layout['script']} < /dev/null 2>&1")
    wait_for_the_copies(machine)
    hold(machine, held)
    found: dict[str, dict[str, float]] = {}
    for area, programs in layout["areas"].items():
        check_held(machine, held)
        found[area] = measure_area(machine, area, programs=programs)
    close(machine)
    return found


def start(machine: QemuMachine) -> dict[str, Any]:
    machine.start()
    machine.wait_for_unit("multi-user.target")
    machine.succeed(TRUE_CLOCK)
    data: dict[str, Any] = json.loads(
        machine.succeed("cat /etc/benchmark.json")
    )
    machine.succeed(
        f"printf benchmark > {data['passphrase']}",
        f"sgdisk --new=1:0:+1M --partition-guid=1:{data['stick']}"
        " /dev/disk/by-id/virtio-stick",
        "udevadm settle",
        f"dd if=/dev/urandom of=/dev/disk/by-partuuid/{data['stick']}"
        " bs=1M count=1",
        "mkdir /run/data",
        "mount -t tmpfs -o size=100% tmpfs /run/data",
        "dd if=/dev/zero of=/run/data/touched bs=1M"
        " count=$(awk '/^MemAvailable/{print int($2 / 1024) - 512}'"
        " /proc/meminfo); rm /run/data/touched",
        f"cp --archive {data['programs']} /run/data/programs",
    )
    return data


def run_layouts(
    machine: QemuMachine,
    layouts: Mapping[str, Mapping[str, Any]],
    held: Mapping[str, Mapping[str, int]],
    rounds: int = measures.ROUNDS,
) -> Samples:
    runs: Samples = {
        f"{name}.{area}": []
        for name, layout in layouts.items()
        for area in layout["areas"]
    }
    for turn in range(rounds):
        in_turn = list(layouts.items())
        for name, layout in reversed(in_turn) if turn % 2 else in_turn:
            for area, found in format_and_measure(
                machine, layout, held
            ).items():
                runs[f"{name}.{area}"].append(found)
    return runs


def measure_layouts(
    machine: QemuMachine, data: Mapping[str, Any], processor: str
) -> Samples:
    layouts, held = data["layouts"], data["held"]
    if not held:
        run_layouts(machine, layouts, held, rounds=1)
    runs = run_layouts(machine, layouts, held)
    doubted = {
        loss: table["columns"][-2:]
        for table in data["tables"]
        for loss, past in losses(
            table, measures_of(table, layouts, runs), processor
        )
        if past
    }
    for loss in doubted:
        machine.log(f"measured twice more: {loss}")
    names = {
        column.partition(".")[0] for pair in doubted.values() for column in pair
    }
    again = {name: layouts[name] for name in layouts if name in names}
    for _ in range(MORE_MEASURES):
        for column, found in run_layouts(machine, again, held).items():
            runs[column] += found
    return runs


def measures_of(
    table: Table, layouts: Mapping[str, Mapping[str, Any]], runs: Samples
) -> dict[str, Measure]:
    columns = {
        layouts[column.partition(".")[0]]["name"]: runs[column]
        for column in table["columns"]
    }
    return {
        label: Measure(
            unit=unit,
            better=better,
            fixed=key in measures.SMALLEST_CHANGE,
            least=measures.SMALLEST_CHANGE.get(key, 0),
            samples={
                name: [run[key] for run in column]
                for name, column in columns.items()
            },
        )
        for key, (label, unit, better) in ALL_MEASURES.items()
        if all(key in run for column in columns.values() for run in column)
    }


def share_of_one_disk(measure: Measure) -> float:
    one, *_, after = measure.samples
    return measure.median(after) / measure.median(one)


def shown(title: str, found: Mapping[str, Measure]) -> list[str]:
    names = list(next(iter(found.values())).samples)
    against = f"Against {names[-2]}"
    head = ["Measure", "Better", *names, against, "Share of one disk"]
    rows = [
        [
            label,
            measure.better,
            *(history.shown(measure.median(n), measure.unit) for n in names),
            against_plain(measure),
            f"{share_of_one_disk(measure):.0%}",
        ]
        for label, measure in found.items()
    ]
    table = [head, ["---"] * len(head), *rows]
    compared = [text for name, text in COMPARED if name == title]
    below = [f"- {text}" for name, text in NOTES if name == title]
    return [
        f"## {title}",
        "",
        *[*compared, ""] * bool(compared),
        *(f"| {' | '.join(row)} |" for row in table),
        "",
        *[*below, ""] * bool(below),
    ]


def server_page(
    results: history.Results,
    lost: Sequence[str],
    versions: Mapping[str, str],
    held: Mapping[str, Mapping[str, int]],
) -> str:
    speeds = {
        f"{speed['bytes'] // measures.MEBIBYTE} MiB/s and"
        f" {speed['operations']} operations per second"
        for speed in held.values()
    }
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    lines = [
        line for title, found in results.items() for line in shown(title, found)
    ]
    return INTRODUCTION.format(speed=" or ".join(sorted(speeds))) + "\n".join(
        [
            *lines,
            "## Losses",
            "",
            LOSSES,
            "",
            *(f"- {loss}" for loss in lost or ["None."]),
            "",
            f"Versions: {tools}.",
            "",
        ]
    )


def processors(run: Run, directory: Path) -> str:
    here = f"measured on {run.processor}"
    entries = history.within(
        history.entries_of(directory / "disks-server.jsonl")
    )
    if not entries:
        return f"{here}, with no result kept"
    last = entries[-1].processor
    if last == run.processor:
        return f"{here}, as the result kept"
    return f"{here}, and the result kept on {last}"


def measure_server(driver: Driver, machines: Sequence[QemuMachine]) -> None:
    results: history.Results = {}
    settings: dict[str, Any] = {}
    versions: dict[str, str] = {}
    held: dict[str, dict[str, int]] = {}
    generation = history.this_generation()
    lost = [(said, False) for said in not_judged(generation)]
    for machine in machines:
        data = start(machine)
        versions = data["versions"]
        held |= data["held"]
        runs = measure_layouts(machine, data, generation)
        machine.shutdown()
        for table in data["tables"]:
            results[table["title"]] = measures_of(table, data["layouts"], runs)
            settings[table["title"]] = {
                **table["settings"],
                "held": data["held"],
            }
            lost += losses(table, results[table["title"]], generation)
    run = Run(versions=versions, settings=settings, results=results)
    for loss, _ in lost:
        driver.logger.log(loss)
    driver.logger.log(processors(run, driver.out_dir))
    (driver.out_dir / "disks-server.speed").write_text(
        f"{speed_said(generation, results)}\n", encoding="utf-8"
    )
    history.record(
        driver.out_dir,
        "disks-server",
        server_page(results, [loss for loss, _ in lost], versions, held),
        run,
        [loss for loss, is_past in lost if is_past],
    )
