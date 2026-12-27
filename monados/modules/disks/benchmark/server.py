# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

import json
import statistics
from itertools import batched
from typing import TYPE_CHECKING, Any, Literal

import history
import measures
from history import Measure, Run

if TYPE_CHECKING:
    from collections.abc import Mapping, Sequence
    from pathlib import Path

    from test_driver.driver import Driver
    from test_driver.machine import BaseMachine, QemuMachine

type Table = dict[str, Any]
type Samples = dict[str, list[dict[str, float]]]

SYNCED = "synced write"
ALL_MEASURES: dict[str, tuple[str, str, Literal["less", "more"]]] = {
    **measures.MEASURES,
    SYNCED: ("4 KiB writes, each synced", "per second", "more"),
}
FREE = {"bytes": 0, "operations": 0}
MORE_MEASURES = 2

INTRODUCTION = """\
# Disks of a server benchmark

Written by `task bench:disks-server`. Each server is formatted by the disko
script of `modules/disks/server.nix`. "Plain NixOS" is disko with the same
encryption and copies, and no options; "One NVMe" and "One HDD" are disko with
LUKS and btrfs on that disk alone. The disks are simulated in a virtual machine:
the NVMe are in memory. While it is measured, not while it is formatted, each
HDD is held at {speed}.
Each encrypted volume has one quick key, as no real server has: a key only opens
its volume.
To empty the cache of a disk costs nothing here, and time on a real one: a
layout that does it more often looks better than it is, most of all in the
synced writes. Only the difference has a meaning. Each value is the median of 3
runs, which read the large file 3 times each, and a difference counts only when
it is at least 10% and the 3 runs of a layout are all better or all worse than
those of the other. When a table would fail, its two layouts are measured twice
more: a value is then the median of 9 runs, and a difference that of the 3
measures, shown beside it, where one not clear is none. The design wants, of one
disk, 90% of the reads, and 90% of the writes, or 45% where the journal of
dm-integrity writes each block twice.

"""

HALF = "the programs take about half the space"
REPAIR = "a bad block is repaired from the other copy"
JOIN = "a second disk of any kind joins with no reformat"
TWICE = f"the journal writes each block twice, and {REPAIR}"
REQUESTS = "a simulated HDD pays for each request, a real one for each seek"
CHECKSUMS = "longer checksums are read once: with time the loss goes"
NOISE = "a reading varies this much, and no setting of ours explains it"
PROCESSOR = "what a cipher and a checksum cost changes with the processor"
XEON = "three simulated HDDs cost more CPU on a Xeon, ours most: cause unknown"

LIMITS = [
    ("One NVMe", "programs written", 0.45, f"{HALF}, and {JOIN}"),
    ("One NVMe", "programs read", 0.45, JOIN),
    ("One NVMe", "large write", 0.25, JOIN),
    ("One NVMe", "large read", 0.7, JOIN),
    ("One NVMe", "write cpu", 0.3, JOIN),
    ("One NVMe", "read cpu", 0.75, JOIN),
    ("One NVMe", "random read", 0.75, JOIN),
    ("One NVMe", "random write", 0.75, JOIN),
    ("One NVMe", "latency", 0.4, JOIN),
    ("One NVMe", SYNCED, 0.75, JOIN),
    ("Two NVMe, the system", "programs written", 0.65, f"{HALF}, and {REPAIR}"),
    ("Two NVMe, the system", "programs read", 0.5, REPAIR),
    ("Two NVMe, the system", "large write", 0.5, REPAIR),
    ("Two NVMe, the system", "large read", 0.65, REPAIR),
    ("Two NVMe, the system", "write cpu", 0.55, REPAIR),
    ("Two NVMe, the system", "read cpu", 0.75, REPAIR),
    ("Two NVMe, the system", "random read", 0.8, REPAIR),
    ("Two NVMe, the system", "latency", 0.4, REPAIR),
    ("Two NVMe, the system", SYNCED, 0.5, REPAIR),
    ("Two NVMe, the fast data", "large read", 0.25, NOISE),
    ("Two NVMe, the fast data", "read cpu", 0.61, PROCESSOR),
    (
        "One NVMe and its partner, an HDD",
        "programs written",
        0.4,
        f"{HALF}, and {TWICE}",
    ),
    ("One NVMe and its partner, an HDD", "programs read", 0.55, REPAIR),
    ("One NVMe and its partner, an HDD", "large write", 0.25, TWICE),
    ("One NVMe and its partner, an HDD", "large read", 0.7, REPAIR),
    ("One NVMe and its partner, an HDD", "write cpu", 0.45, REPAIR),
    ("One NVMe and its partner, an HDD", "read cpu", 0.45, REPAIR),
    ("One NVMe and its partner, an HDD", "random read", 0.55, REPAIR),
    ("One NVMe and its partner, an HDD", "latency", 0.35, REPAIR),
    ("Three HDDs, the large data", "large write", 0.25, REQUESTS),
    ("Three HDDs, the large data", "write cpu", 0.61, XEON),
    ("Three HDDs, the large data", "read cpu", 0.61, PROCESSOR),
    ("Three HDDs, the large data", "random read", 0.55, CHECKSUMS),
]

MILAN = "25-1"
GENOA = "25-17"
TURIN = "26-2"
GRANITE_RAPIDS = "6-173"
EMERALD_RAPIDS = "6-207"
OWN_LIMITS: dict[str, dict[tuple[str, str], float]] = {
    MILAN: {},
    GENOA: {},
    TURIN: {},
    GRANITE_RAPIDS: {
        ("One NVMe", "read cpu"): 0.6,
        ("Two NVMe, the system", "programs written"): 0.5,
        ("Two NVMe, the system", "read cpu"): 0.5,
        ("Two NVMe, the system", SYNCED): 0.35,
    },
    EMERALD_RAPIDS: {
        ("One NVMe", SYNCED): 0.6,
        ("Two NVMe, the system", SYNCED): 0.25,
    },
}
NEEDED_RUNS = 3

SMALLEST_GAINS = {
    "programs space": (1.25, "the programs are no longer compressed")
}

LOSSES = """\
What is 10% or more worse than plain NixOS, with what it buys. The benchmark
fails on a loss past its limit, on one that nobody accepted, and when the
programs take more than 80% of the space they take on plain NixOS. On a
processor whose generation has too few runs to set its limits, it fails only on
that space."""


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
    machine: QemuMachine,
    layouts: Mapping[str, Mapping[str, Any]],
    held: Mapping[str, Mapping[str, int]],
) -> Samples:
    runs: Samples = {
        f"{name}.{area}": []
        for name, layout in layouts.items()
        for area in layout["areas"]
    }
    for _ in range(measures.ROUNDS):
        for name, layout in layouts.items():
            for area, found in format_and_measure(
                machine, layout, held
            ).items():
                runs[f"{name}.{area}"].append(found)
    return runs


def measure_layouts(
    machine: QemuMachine, data: Mapping[str, Any], processor: str
) -> Samples:
    layouts, held = data["layouts"], data["held"]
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


def shares_of_plain(measure: Measure) -> list[float]:
    *_, before, after = (
        batched(samples, measures.ROUNDS, strict=True)
        for samples in measure.samples.values()
    )
    return [
        statistics.median(ours) / statistics.median(plain)
        if history.clear(plain, ours)
        else 1
        for plain, ours in zip(before, after, strict=True)
    ]


def against_plain(measure: Measure) -> str:
    shares = shares_of_plain(measure)
    judged, *each = [
        "not clear" if share == 1 else history.percent(1, share)
        for share in (statistics.median(shares), *shares)
    ]
    return f"{judged} (of {', '.join(each)})" if len(each) > 1 else judged


def kept(measure: Measure) -> float:
    share = statistics.median(shares_of_plain(measure))
    return share if measure.better == "more" else 1 / share


def not_judged(generation: str) -> list[str]:
    if generation in OWN_LIMITS:
        return []
    family, _, model = generation.partition("-")
    fewer = f"fewer than the {NEEDED_RUNS} runs that set its limits"
    return [
        f"Speed not judged: CPU family {family}, model {model}, has {fewer}"
    ]


def limit_used(
    cell: tuple[str, str], limit: float, generation: str
) -> tuple[float, str]:
    own = OWN_LIMITS.get(generation, {})
    if cell in own:
        return own[cell], ", that of its generation, which lost more"
    others = any(cell in own for own in OWN_LIMITS.values())
    return limit, ", the common one" if others else ""


def against_limit(share: float, limit: float, whose: str, common: float) -> str:
    side = "past" if share < limit else "within"
    speed = f"{100 * limit:.3g}% of the speed of plain NixOS"
    between = limit <= share < common
    beyond = f", and past the common one, {common:.0%}" if between else ""
    return f"{side} its limit, {speed}{whose}{beyond}"


def beside_common(share: float, common: float) -> str:
    beyond = f", past the common limit, {common:.0%}"
    return f"not judged{beyond if share < common < 1 else ''}"


def past_common(results: history.Results) -> bool:
    return any(
        kept(measure) < limit
        for name, key, limit, _ in LIMITS
        if (measure := results.get(name, {}).get(ALL_MEASURES[key][0]))
    )


def speed_said(generation: str, results: history.Results) -> str:
    if not_judged(generation):
        return f"not-judged-{generation}"
    return "judged-past-common" if past_common(results) else "judged"


def losses(
    table: Table, found: Mapping[str, Measure], generation: str
) -> list[tuple[str, bool]]:
    title = table["title"]
    unjudged = not_judged(generation)
    accepted = {
        ALL_MEASURES[key][0]: (
            *limit_used((name, key), limit, generation),
            limit,
            gain,
        )
        for name, key, limit, gain in LIMITS
        if name == title
    }
    listed = [
        (f"{title}: {label}, {against_plain(found[label])}: {lost}", True)
        for key, (least, lost) in SMALLEST_GAINS.items()
        if (label := ALL_MEASURES[key][0]) in found
        and kept(found[label]) < least
    ]
    for label, measure in found.items():
        if (share := kept(measure)) >= 1:
            continue
        limit, whose, common, reason = accepted.get(
            label, (1, "", 1, "nobody accepted it")
        )
        past = share < limit and not unjudged
        if unjudged:
            reason = f"{beside_common(share, common)}: {reason}"
        elif whose or (past and label in accepted):
            reason = f"{against_limit(share, limit, whose, common)}: {reason}"
        listed.append(
            (f"{title}: {label}, {against_plain(measure)}: {reason}", past)
        )
    return listed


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
    kept = directory / "disks-server.jsonl"
    entries = kept.read_text(encoding="utf-8").splitlines()
    if not entries:
        return f"{here}, with no result kept"
    last = history.read(entries[-1]).processor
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
    where = processors(run, driver.out_dir)
    history.record(
        driver.out_dir,
        "disks-server",
        server_page(results, [loss for loss, _ in lost], versions, held),
        run,
    )
    (driver.out_dir / "disks-server.speed").write_text(
        f"{speed_said(generation, results)}\n", encoding="utf-8"
    )
    if past := [loss for loss, is_past in lost if is_past]:
        raise AssertionError("; ".join([*past, where]))
