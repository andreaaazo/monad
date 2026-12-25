# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
from typing import TYPE_CHECKING, Any, Literal

import history
import measures
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Mapping, Sequence

    from test_driver.driver import Driver
    from test_driver.machine import BaseMachine

type Table = dict[str, Any]
type Samples = dict[str, list[dict[str, float]]]

SYNCED = "synced write"
ALL_MEASURES: dict[str, tuple[str, str, Literal["less", "more"]]] = {
    **measures.MEASURES,
    SYNCED: ("4 KiB writes, each synced", "per second", "more"),
}
READS = {
    ALL_MEASURES[key][0]
    for key in ("programs read", "large read", "random read")
}
WRITES = {
    ALL_MEASURES[key][0]
    for key in ("programs written", "large write", "random write", SYNCED)
}
SHARE_OF_ONE_DISK = 0.9

INTRODUCTION = """\
# Disks of a server benchmark

Written by `task bench:disks-server`. Each server is formatted by the disko
script of `modules/disks/server.nix`. "Plain NixOS" is disko with the same
encryption and copies, and no options; "One NVMe" and "One HDD" are disko with
LUKS and btrfs on that disk alone. The disks are simulated in a virtual machine:
the NVMe are in memory, each HDD is held at 200 MiB/s and 120 operations per
second. To empty the cache of a disk costs nothing here, and time on a real one:
a layout that does it more often looks better than it is, most of all in the
synced writes. Only the difference has a meaning. Each value is the median of 3
runs, and a difference counts only when it is at least 10% and the 3 runs of a
layout are all better or all worse than those of the other.

"""

LOSSES = """\
What is 10% or more worse than plain NixOS, and what is below its share of the
speed of one disk: 90% of its reads, and 90% of its writes, or 45% where the
journal of dm-integrity writes each block twice. Space, CPU and waits have no
share."""


def measure_area(
    machine: BaseMachine, area: str, *, programs: bool
) -> dict[str, float]:
    found: dict[str, float] = {}
    if programs:
        found |= measures.measure_programs(machine)
        machine.succeed("rm --recursive /mnt/nix/files")
    directory = "/mnt/persist" + ("" if area == "system" else f"/{area}")
    found |= measures.measure_large_file(machine, directory)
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
    machine: BaseMachine, layout: Mapping[str, Any]
) -> dict[str, dict[str, float]]:
    machine.succeed(f"IN_DISKO_TEST=1 {layout['script']} < /dev/null 2>&1")
    wait_for_the_copies(machine)
    found = {
        area: measure_area(machine, area, programs=programs)
        for area, programs in layout["areas"].items()
    }
    close(machine)
    return found


def start(machine: BaseMachine) -> dict[str, Any]:
    machine.start()
    machine.wait_for_unit("multi-user.target")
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
        "mount -t tmpfs -o size=1G tmpfs /run/data",
        f"cp --archive {data['programs']} /run/data/programs",
    )
    return data


def run_layouts(
    machine: BaseMachine, layouts: Mapping[str, Mapping[str, Any]]
) -> Samples:
    runs: Samples = {
        f"{name}.{area}": []
        for name, layout in layouts.items()
        for area in layout["areas"]
    }
    for _ in range(measures.ROUNDS):
        for name, layout in layouts.items():
            for area, found in format_and_measure(machine, layout).items():
                runs[f"{name}.{area}"].append(found)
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


def below(measure: Measure, least: float) -> bool:
    one, *_, after = measure.samples.values()
    return share_of_one_disk(measure) < least and history.clear(one, after)


def against_plain(measure: Measure) -> str:
    *_, before, after = measure.samples
    samples = measure.samples
    if not history.clear(samples[before], samples[after]):
        return "not clear"
    return history.percent(measure.median(before), measure.median(after))


def slower(measure: Measure) -> bool:
    *_, before, after = measure.samples
    more = measure.median(after) > measure.median(before)
    return against_plain(measure) != "not clear" and more != (
        measure.better == "more"
    )


def target(label: str, writes: int) -> float:
    if label in READS:
        return SHARE_OF_ONE_DISK
    return SHARE_OF_ONE_DISK / writes if label in WRITES else 0


def losses(table: Table, found: Mapping[str, Measure]) -> list[str]:
    title, writes = table["title"], table["writes"]
    if writes is None:
        return []
    return [
        f"{title}: {label}, {against_plain(measure)} against plain NixOS"
        for label, measure in found.items()
        if slower(measure)
    ] + [
        f"{title}: {label}, {share_of_one_disk(measure):.0%} of one disk,"
        f" below {least:.0%}"
        for label, measure in found.items()
        if below(measure, least := target(label, writes))
    ]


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
    return [f"## {title}", "", *(f"| {' | '.join(r)} |" for r in table), ""]


def server_page(
    results: history.Results, lost: Sequence[str], versions: Mapping[str, str]
) -> str:
    tools = ", ".join(f"{tool} {version}" for tool, version in versions.items())
    lines = [
        line for title, found in results.items() for line in shown(title, found)
    ]
    return INTRODUCTION + "\n".join(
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


def measure_server(driver: Driver, machines: Sequence[BaseMachine]) -> None:
    results: history.Results = {}
    settings: dict[str, Any] = {}
    versions: dict[str, str] = {}
    lost: list[str] = []
    for machine in machines:
        data = start(machine)
        versions = data["versions"]
        runs = run_layouts(machine, data["layouts"])
        machine.shutdown()
        for table in data["tables"]:
            title = table["title"]
            results[title] = measures_of(table, data["layouts"], runs)
            settings[title] = table["settings"]
            lost += losses(table, results[title])
    history.record(
        driver.out_dir,
        "disks-server",
        server_page(results, lost, versions),
        Run(versions=versions, settings=settings, results=results),
    )
